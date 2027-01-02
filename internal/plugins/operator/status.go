package operator

import (
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// Reasons of the Ready and ApprovalRequired conditions.
const (
	ReasonRunning         = "Running"
	ReasonRunningPrevious = "RunningPreviousVersion"
	ReasonProgressing     = "Progressing"
	// ReasonRollingOut and ReasonProgressDeadline are reasons of the
	// UpToDate condition: the asked version's pod isn't available yet, or
	// has not become so within the Deployment's deadline.
	ReasonRollingOut           = "RollingOut"
	ReasonProgressDeadline     = "ProgressDeadlineExceeded"
	ReasonNoGrant              = "NoGrant"
	ReasonInvalidGrant         = "InvalidGrant"
	ReasonInvalidSpec          = "InvalidSpec"
	ReasonInvalidConfig        = "InvalidConfig"
	ReasonInvalidPrevious      = "InvalidPreviousVersion"
	ReasonSignatureNotVerified = "SignatureNotVerified"
	ReasonAwaitingApproval     = "AwaitingApproval"
	ReasonNothingGranted       = "NothingGranted"
	ReasonClusterUnavailable   = "ClusterUnavailable"
	ReasonPermissionsPending   = "PermissionsPending"
	ReasonApproved             = "Approved"
	ReasonInvalidImage         = "InvalidImage"
	ReasonBrowserPathHeld      = "BrowserPathHeld"
	ReasonSecretHeld           = "SecretHeld"
	ReasonNameTaken            = "NameTaken"
	// ReasonCABundleChecksumNotStamped and ReasonCABundleChecksumStamped
	// are the reasons of the CABundleMissing condition, which the operator
	// reads from the Plugin's spec alone.
	ReasonCABundleChecksumNotStamped = "ChecksumNotStamped"
	ReasonCABundleChecksumStamped    = "ChecksumStamped"
)

// maxMessageLen keeps condition messages short; the full error is logged by
// ID only, never with data.
const maxMessageLen = 1024

// observation is everything one reconcile found and decided for a Plugin.
type observation struct {
	generation int64
	// Problems with the current version, the grant, the plan and the cluster.
	specErr, configErr, grantErr, planErr, clusterErr error
	// browserErr says why a version that would run doesn't: another
	// instance holds a browser path (D-114).
	browserErr error
	// secretErr says why a version that would run doesn't: another
	// instance mounts a Secret it names (D-89, D-182).
	secretErr error
	// takenErr says why a version that would run doesn't: an object the
	// operator didn't make has the name of one of its own.
	takenErr error
	// signature is the verification of spec.image.
	signature Verification
	// previousSignature is the verification of the kept previous version's
	// image when it was refused; nil otherwise.
	previousSignature *Verification
	rollout           plugins.Rollout
	// instance is the Plugin's name, and caBundle what its spec says of
	// its extra CA bundle.
	instance string
	caBundle plugins.CABundleState
	// lastRan is the version that ran before this reconcile, nil when none
	// did (lastRan).
	lastRan *v1alpha1.PluginSpec
	// runSpec is the version that runs, nil when nothing does, and started
	// says that no pod of another image is left and one of its own was made.
	runSpec         *v1alpha1.PluginSpec
	started         bool
	deploymentReady bool
	// stalled says the running version's Deployment gave up waiting.
	stalled bool
}

// running reports whether a plugin version runs after this reconcile.
func (o *observation) running() bool { return o.runSpec != nil }

// mayPass reports whether what keeps a version from running may end without
// a change of the Plugin or its grant: the cluster couldn't be read, an
// object that isn't the operator's is in the way, or the signature of the
// version that ran couldn't be checked. A browser path or a Secret that
// another instance holds (browserErr, secretErr) may be let go of as well, but
// isn't counted: the other instance may keep it for good.
func (o *observation) mayPass() bool {
	return o.clusterErr != nil || o.takenErr != nil ||
		(o.previousSignature != nil && o.previousSignature.Status == metav1.ConditionUnknown)
}

// pluginStatus is the status the operator writes after a reconcile. It keeps
// the transition times of conditions that did not change.
func pluginStatus(o *observation, old []metav1.Condition) v1alpha1.PluginStatus {
	st := v1alpha1.PluginStatus{
		ObservedGeneration: o.generation,
		Conditions:         slices.Clone(old),
		PendingApproval:    permissionsToAPI(&o.rollout.Pending),
	}
	if o.running() {
		st.Effective = effectiveToAPI(o.rollout.Run)
	}
	switch {
	case o.running() && o.started:
		st.Deployed = o.runSpec.DeepCopy()
	case o.running(), o.mayPass():
		st.LastDeployed = o.lastRan.DeepCopy()
	}
	set := func(t string, s metav1.ConditionStatus, reason, msg string) {
		meta.SetStatusCondition(&st.Conditions, metav1.Condition{
			Type: t, Status: s, Reason: reason, Message: truncate(msg), ObservedGeneration: o.generation,
		})
	}
	ready, approval := readyCondition(o), approvalCondition(o)
	set(v1alpha1.ConditionReady, ready.status, ready.reason, ready.message)
	upToDate := upToDateCondition(o)
	set(v1alpha1.ConditionUpToDate, upToDate.status, upToDate.reason, upToDate.message)
	set(v1alpha1.ConditionApprovalRequired, approval.status, approval.reason, approval.message)
	set(v1alpha1.ConditionSignatureVerified, o.signature.Status, o.signature.Reason, o.signature.Message)
	if c, ok := caBundleCondition(o); ok {
		set(v1alpha1.ConditionCABundleMissing, c.status, c.reason, c.message)
	} else {
		meta.RemoveStatusCondition(&st.Conditions, v1alpha1.ConditionCABundleMissing)
	}
	if o.signature.Verified() && o.signature.Signature != nil {
		st.Signature = o.signature.Signature.DeepCopy()
	}
	if o.signature.Status == metav1.ConditionFalse && o.signature.Reason == ReasonUntrustedSigner {
		st.UntrustedSigners = untrustedSigners(o.signature.UntrustedSigners)
	}
	return st
}

// maxUntrustedSigners bounds status.untrustedSigners, as its schema does.
const maxUntrustedSigners = 32

// untrustedSigners is names as status.untrustedSigners holds them: at most
// maxUntrustedSigners, each truncated like a condition message.
func untrustedSigners(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, min(len(names), maxUntrustedSigners))
	for _, n := range names[:min(len(names), maxUntrustedSigners)] {
		out = append(out, truncate(n))
	}
	return out
}

// condition is the status, reason and message of one condition.
type condition struct {
	status  metav1.ConditionStatus
	reason  string
	message string
}

// caBundleCondition is the CABundleMissing condition, read from the
// Plugin's spec alone: the operator never reads the Secret, so it says
// whether a bundle's checksum is stamped and how to set one; false when the
// Plugin expects no bundle.
func caBundleCondition(o *observation) (condition, bool) {
	instance := o.instance
	secret := plugins.SecretName(instance, plugins.CABundleRole)
	switch o.caBundle {
	case plugins.CABundleNotStamped:
		return condition{metav1.ConditionTrue, ReasonCABundleChecksumNotStamped, fmt.Sprintf(
			"spec.extraCa expects a CA bundle in Secret %s, but no spec.caBundleSha256 is stamped, so none was set and the plugin likely trusts only the system's roots: "+
				"run `openfief plugin ca-bundle set %s <pem-file>`, which creates the Secret and stamps its checksum, or apply what its --export writes",
			secret, instance,
		)}, true
	case plugins.CABundleStamped:
		return condition{
			metav1.ConditionFalse, ReasonCABundleChecksumStamped,
			"spec.caBundleSha256 is stamped and restarts the plugin when it changes; the operator doesn't read Secret " + secret +
				", so a bundle that doesn't match shows only as the plugin's TLS failures",
		}, true
	case plugins.CABundleNotExpected:
	}
	return condition{}, false
}

// readyCondition explains whether the plugin runs and, if not, the first
// reason it does not.
func readyCondition(o *observation) condition {
	if o.running() {
		switch {
		case !o.deploymentReady:
			return condition{metav1.ConditionFalse, ReasonProgressing, "the plugin's Deployment is not available yet"}
		case o.rollout.Outcome == plugins.RolloutPrevious:
			return condition{metav1.ConditionTrue, ReasonRunningPrevious, "the previously deployed version keeps running: " + o.runSpec.Image}
		default:
			return condition{metav1.ConditionTrue, ReasonRunning, "running " + o.runSpec.Image}
		}
	}
	for _, p := range []struct {
		err    error
		reason string
	}{
		{o.grantErr, ReasonInvalidGrant},
		{o.planErr, ReasonInvalidPrevious},
		{o.browserErr, ReasonBrowserPathHeld},
		{o.secretErr, ReasonSecretHeld},
		{o.takenErr, ReasonNameTaken},
		{o.clusterErr, ReasonClusterUnavailable},
	} {
		if p.err != nil {
			return condition{metav1.ConditionFalse, p.reason, p.err.Error()}
		}
	}
	if o.previousSignature != nil {
		return condition{metav1.ConditionFalse, ReasonSignatureNotVerified, "previous version: " + o.previousSignature.Message}
	}
	return condition{metav1.ConditionFalse, outcomeReason(o), outcomeMessage(o)}
}

// upToDateCondition says whether the version the Plugin asks for is the one
// that runs, and if not, why (D-308).
func upToDateCondition(o *observation) condition {
	asked := o.running() && o.rollout.Outcome == plugins.RolloutCurrent
	switch {
	case asked && o.deploymentReady:
		return condition{metav1.ConditionTrue, ReasonRunning, "running " + o.runSpec.Image}
	case asked && o.stalled:
		return condition{
			metav1.ConditionFalse, ReasonProgressDeadline,
			"the pod of the version asked for is still not available; it may be unable to pull its image: see `kubectl describe pod`",
		}
	case asked:
		return condition{metav1.ConditionFalse, ReasonRollingOut, "the pod of the version asked for is not available yet"}
	}
	why := whyNotAsked(o)
	why.status = metav1.ConditionFalse
	return why
}

// whyNotAsked is the reason and message of what keeps the asked version from
// running, while an earlier one runs or nothing does.
func whyNotAsked(o *observation) condition {
	signature := condition{reason: o.signature.Reason, message: o.signature.Message}
	if !o.running() {
		ready := readyCondition(o)
		if ready.reason == ReasonSignatureNotVerified && !o.signature.Verified() {
			return signature
		}
		return ready
	}
	switch {
	case o.specErr != nil:
		return condition{reason: ReasonInvalidSpec, message: o.specErr.Error()}
	case !o.signature.Verified():
		return signature
	case o.configErr != nil:
		return condition{reason: ReasonInvalidConfig, message: o.configErr.Error()}
	case !o.rollout.Pending.IsEmpty():
		return condition{reason: ReasonAwaitingApproval, message: "the version asked for waits for approval; see status.pendingApproval"}
	}
	return condition{reason: ReasonRunningPrevious, message: "the previously deployed version keeps running"}
}

// outcomeReason names why the rollout runs nothing.
func outcomeReason(o *observation) string {
	switch o.rollout.Outcome {
	case plugins.RolloutNoGrant:
		return ReasonNoGrant
	case plugins.RolloutAwaitingApproval:
		return ReasonAwaitingApproval
	case plugins.RolloutNothingGranted:
		return ReasonNothingGranted
	case plugins.RolloutNotDeployable, plugins.RolloutCurrent, plugins.RolloutPrevious:
	}
	switch {
	case o.specErr != nil:
		return ReasonInvalidSpec
	case o.configErr != nil:
		return ReasonInvalidConfig
	default:
		return ReasonSignatureNotVerified
	}
}

func outcomeMessage(o *observation) string {
	switch outcomeReason(o) {
	case ReasonNoGrant:
		return "no PluginGrant of the same name approves this plugin"
	case ReasonAwaitingApproval:
		return "the plugin requests permissions its PluginGrant does not approve; see status.pendingApproval"
	case ReasonNothingGranted:
		return "the PluginGrant approves none of the plugin's capabilities"
	case ReasonInvalidSpec:
		return o.specErr.Error()
	case ReasonInvalidConfig:
		return o.configErr.Error()
	default:
		return o.signature.Message
	}
}

// approvalCondition says whether the current version waits for approval.
func approvalCondition(o *observation) condition {
	switch {
	case !o.rollout.Pending.IsEmpty():
		return condition{metav1.ConditionTrue, ReasonPermissionsPending, "add to the PluginGrant to approve: " + describe(&o.rollout.Pending)}
	case o.grantErr != nil:
		return condition{metav1.ConditionUnknown, ReasonInvalidGrant, o.grantErr.Error()}
	case o.specErr != nil:
		return condition{metav1.ConditionUnknown, ReasonInvalidSpec, o.specErr.Error()}
	default:
		return condition{metav1.ConditionFalse, ReasonApproved, "the PluginGrant approves everything the plugin requests"}
	}
}

// describe lists permissions for a condition message, such as
// "egress: api.example.com:443; secrets: sample-token".
func describe(p *plugins.Permissions) string {
	api := permissionsToAPI(p)
	if api == nil {
		return "nothing"
	}
	var parts []string
	for _, f := range []struct {
		name  string
		items []string
	}{
		{"capabilities", api.Capabilities},
		{"egress", api.Egress},
		{"secrets", api.Secrets},
		{"dataTiers", api.DataTiers},
		{"browserPaths", api.BrowserPaths},
		{"clusterServices", clusterServiceNames(api.ClusterServices)},
		{"marketData", marketDataItems(api.MarketData)},
		{"fiefInstruments", marketDataItems(api.FiefInstruments)},
		{"bondTerms", marketDataItems(api.BondTerms)},
		{"indexLevels", marketDataItems(api.IndexLevels)},
		{"indexReadings", marketDataItems(api.IndexReadings)},
		{"institutions", institutionItems(api.Institutions)},
	} {
		if len(f.items) > 0 {
			parts = append(parts, f.name+": "+strings.Join(f.items, ", "))
		}
	}
	return strings.Join(parts, "; ")
}

// marketDataItems writes a yes-or-no permission, the market-data one
// (D-123), bond terms or index levels (D-179) or index readings (D-186),
// as one item, "true", or none.
func marketDataItems(on bool) []string {
	if on {
		return []string{"true"}
	}
	return nil
}

// clusterServiceNames writes in-cluster services as namespace/service:port.
func clusterServiceNames(refs []v1alpha1.ClusterServiceRef) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, fmt.Sprintf("%s/%s:%d", r.Namespace, r.Service, r.Port))
	}
	return out
}

func truncate(s string) string {
	if len(s) <= maxMessageLen {
		return s
	}
	return s[:maxMessageLen-3] + "..."
}

// institutionItems lists the institutions of an API permission set, none
// when it names none.
func institutionItems(in *[]string) []string {
	if in == nil {
		return nil
	}
	return *in
}
