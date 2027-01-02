package operator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// FieldOwner is the server-side apply field manager of everything the
// operator writes.
const FieldOwner = "openfief-operator"

// Settings name the core's and the egress proxy's Services and ports, the
// port plugins serve on, and the core's ServiceAccount, whose tokens plugins
// accept (D-59).
type Settings struct {
	CoreService        string
	CorePort           string
	EgressProxyService string
	EgressProxyPort    string
	PluginPort         uint16
	CoreServiceAccount string
}

// The operator's Role in the openfief namespace (D-15), generated into
// deploy/operator/role.yaml by `task gen`.
//
// +kubebuilder:rbac:groups=openfief.io,namespace=openfief,resources=plugins;plugingrants,verbs=get;list;watch
// +kubebuilder:rbac:groups=openfief.io,namespace=openfief,resources=plugins/status;plugingrants/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=openfief.io,namespace=openfief,resources=plugins/finalizers,verbs=update
// +kubebuilder:rbac:groups="",namespace=openfief,resources=serviceaccounts;configmaps;services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,namespace=openfief,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.k8s.io,namespace=openfief,resources=networkpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",namespace=openfief,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=events.k8s.io,namespace=openfief,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=coordination.k8s.io,namespace=openfief,resources=leases,verbs=get;list;watch;create;update;patch;delete

// PluginReconciler reconciles one Plugin: it decides which version runs
// (plugins.PlanRollout), applies or removes its objects, republishes the
// egress allow-list ConfigMap and writes the Plugin's status.
type PluginReconciler struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Verifier ImageVerifier
	Settings Settings
	// ServiceReader reads a plugin's granted in-cluster service in its own
	// namespace, outside the operator's namespaced cache (D-74), with the
	// read access the owner's install granted for that one Service; nil
	// reads through Client.
	ServiceReader client.Reader
	// Recorder records a refused image signature as a Warning event on the
	// Plugin; nil records none.
	Recorder events.EventRecorder
}

// Reconcile brings one Plugin's objects, the allow-list and its status in
// line with its spec, its PluginGrant and the cluster.
func (r *PluginReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if req.Namespace != plugins.Namespace {
		return ctrl.Result{}, nil
	}
	var p v1alpha1.Plugin
	if err := r.Client.Get(ctx, req.NamespacedName, &p); err != nil {
		if apierrors.IsNotFound(err) {
			// Garbage collection removes its objects; drop its allow-list entry.
			return ctrl.Result{}, r.publishAllowList(ctx, req.Name, nil)
		}
		return ctrl.Result{}, fmt.Errorf("get plugin %s: %w", req.Name, err)
	}
	o, err := r.observe(ctx, &p)
	if err != nil {
		return ctrl.Result{}, err
	}
	if o.running() {
		if o.deploymentReady, err = r.apply(ctx, &p, o); err != nil {
			return ctrl.Result{}, err
		}
	} else if err := r.teardown(ctx, &p); err != nil {
		return ctrl.Result{}, err
	}
	var lists []plugins.EgressAllowList
	if o.running() { // apply may have found the cluster unusable
		lists = []plugins.EgressAllowList{{Plugin: p.Name, Hosts: o.rollout.Run.Egress()}}
	}
	if err := r.publishAllowList(ctx, p.Name, lists); err != nil {
		return ctrl.Result{}, err
	}
	return o.result(), r.writeStatus(ctx, &p, o)
}

// verifyRetry is how soon an image whose signature could not be checked,
// such as while its registry is unreachable, is checked again.
const verifyRetry = time.Minute

// result asks for another reconcile when a signature could not be checked.
func (o *observation) result() ctrl.Result {
	unknown := o.signature.Status == metav1.ConditionUnknown ||
		(o.previousSignature != nil && o.previousSignature.Status == metav1.ConditionUnknown)
	// An in-cluster service in another namespace isn't watched (D-74), so a
	// cluster that couldn't be read is read again too. Nor is an object that
	// isn't the operator's, such as one in the way of a plugin.
	if unknown || o.clusterErr != nil || o.takenErr != nil {
		return ctrl.Result{RequeueAfter: verifyRetry}
	}
	return ctrl.Result{}
}

// observe reads the Plugin's grant, checks its current version and decides
// the rollout. Problems that are the owner's to fix are recorded in the
// observation; only API failures are returned.
func (r *PluginReconciler) observe(ctx context.Context, p *v1alpha1.Plugin) (*observation, error) {
	o := &observation{generation: p.Generation, instance: p.Name, lastRan: lastRan(p), caBundle: plugins.CABundleStateOf(p.Spec.ExtraCA, p.Spec.CABundleSHA256)}
	current, specErr := pluginFromSpec(p.Name, &p.Spec)
	o.specErr = specErr
	o.signature = r.verify(ctx, p.Spec.Image, declaredManifest(current))
	// The schema is the signed one: the Plugin need not repeat it (D-308).
	if current != nil && o.signature.Verified() {
		o.configErr = ValidateConfig(o.signature.ConfigSchema, current.Config)
	}
	grant, err := r.grant(ctx, p)
	if err != nil {
		return nil, err
	}
	o.grantErr = grant.err
	if o.grantErr == nil {
		r.plan(ctx, p, o, current, grant.grant)
		if err := r.oneBrowserView(ctx, p, o); err != nil {
			return nil, err
		}
		if err := r.ownSecrets(ctx, p, o); err != nil {
			return nil, err
		}
	}
	return o, nil
}

// oneBrowserView keeps the version that would run from running when it
// holds a browser path while another instance holds one (D-114), and
// records why: a plugin that holds none yet yields to any holder, and of
// two that both hold one the older Plugin keeps it.
func (r *PluginReconciler) oneBrowserView(ctx context.Context, p *v1alpha1.Plugin, o *observation) error {
	if o.runSpec == nil || o.rollout.Run == nil || o.rollout.Run.BrowserPath() == "" {
		return nil
	}
	var list v1alpha1.PluginList
	if err := r.Client.List(ctx, &list, client.InNamespace(plugins.Namespace)); err != nil {
		return fmt.Errorf("list plugins: %w", err)
	}
	var held []plugins.BrowserView
	for i := range list.Items {
		if v, ok := heldBrowserView(&list.Items[i]); ok {
			held = append(held, v)
		}
	}
	_, holding := heldBrowserView(p)
	self := plugins.BrowserView{Instance: p.Name, Path: o.rollout.Run.BrowserPath(), Created: p.CreationTimestamp.Time}
	if err := plugins.MayHoldBrowserPath(self, holding, held); err != nil {
		o.browserErr, o.runSpec = err, nil
	}
	return nil
}

// ownSecrets keeps the version that would run from running when it would
// mount a Secret another instance mounts (D-89, D-182), and records why: a
// plugin that doesn't mount it yet yields to any that does, and of two that
// both mount it the older Plugin keeps it. Without this a Plugin applied
// another way than the CLI, such as instance ibkr-flex with role token,
// would mount instance ibkr's flex-token Secret.
func (r *PluginReconciler) ownSecrets(ctx context.Context, p *v1alpha1.Plugin, o *observation) error {
	if o.runSpec == nil || o.rollout.Run == nil || len(o.rollout.Run.SecretNames()) == 0 {
		return nil
	}
	var list v1alpha1.PluginList
	if err := r.Client.List(ctx, &list, client.InNamespace(plugins.Namespace)); err != nil {
		return fmt.Errorf("list plugins: %w", err)
	}
	var held []plugins.SecretHolder
	for i := range list.Items {
		if h, ok := heldSecrets(&list.Items[i]); ok {
			held = append(held, h)
		}
	}
	mine, _ := heldSecrets(p)
	self := plugins.SecretHolder{Instance: p.Name, Created: p.CreationTimestamp.Time, Secrets: o.rollout.Run.SecretNames()}
	if err := plugins.MayMountSecrets(self, mine.Secrets, held); err != nil {
		o.secretErr, o.runSpec = err, nil
	}
	return nil
}

// heldSecrets returns the Secrets a Plugin mounts: those its status records
// as effective for the version that runs or starts, while it is not being deleted.
func heldSecrets(p *v1alpha1.Plugin) (plugins.SecretHolder, bool) {
	e := p.Status.Effective
	if p.DeletionTimestamp != nil || e == nil || len(e.Secrets) == 0 {
		return plugins.SecretHolder{}, false
	}
	return plugins.SecretHolder{Instance: p.Name, Created: p.CreationTimestamp.Time, Secrets: e.Secrets}, true
}

// heldBrowserView returns the browser path a Plugin holds: one its status
// records as effective for the version that runs or starts, while it is not
// being deleted.
func heldBrowserView(p *v1alpha1.Plugin) (plugins.BrowserView, bool) {
	e := p.Status.Effective
	if p.DeletionTimestamp != nil || e == nil || len(e.BrowserPaths) == 0 {
		return plugins.BrowserView{}, false
	}
	return plugins.BrowserView{Instance: p.Name, Path: e.BrowserPaths[0], Created: p.CreationTimestamp.Time}, true
}

// plan decides the rollout and which version's spec runs. The previous
// version runs only if its image is still verified.
func (r *PluginReconciler) plan(ctx context.Context, p *v1alpha1.Plugin, o *observation, current *plugins.Plugin, grant *plugins.Grant) {
	previous := previousVersion(p)
	o.rollout, o.planErr = plugins.PlanRollout(plugins.RolloutInput{
		Current:           current,
		CurrentDeployable: o.specErr == nil && o.configErr == nil && o.signature.Verified(),
		Previous:          previous,
		Grant:             grant,
	})
	switch {
	case o.planErr != nil || o.rollout.Run == nil:
	case o.rollout.Outcome == plugins.RolloutPrevious:
		if v := r.verify(ctx, o.lastRan.Image, declaredManifest(previous)); !v.Verified() {
			o.previousSignature = &v
			return
		}
		o.runSpec = o.lastRan
	default:
		o.runSpec = &p.Spec
	}
}

// lastRan is the version that runs now or, while nothing runs for a reason
// that may pass (observation.mayPass), the one that ran last, from the
// Plugin's status; nil when there is neither.
func lastRan(p *v1alpha1.Plugin) *v1alpha1.PluginSpec {
	return cmp.Or(p.Status.Deployed, p.Status.LastDeployed)
}

// previousVersion is the version to go back to (lastRan); nil when there is
// none or the record is unreadable.
func previousVersion(p *v1alpha1.Plugin) *plugins.Plugin {
	last := lastRan(p)
	if last == nil {
		return nil
	}
	previous, err := pluginFromSpec(p.Name, last)
	if err != nil {
		return nil
	}
	return previous
}

// verify checks an image reference's signature and, when declared is not
// nil, that its signed manifest label is declared (D-42); an unparsable
// reference is never verified.
func (r *PluginReconciler) verify(ctx context.Context, image string, declared *plugins.Manifest) Verification {
	ref, err := plugins.ParseImageRef(image)
	if err != nil {
		return Verification{Status: metav1.ConditionFalse, Reason: ReasonInvalidImage, Message: err.Error()}
	}
	return r.Verifier.VerifyImage(ctx, ref, declared)
}

// declaredManifest is a valid plugin version's manifest; nil when the
// version is invalid, which never runs.
func declaredManifest(p *plugins.Plugin) *plugins.Manifest {
	if p == nil {
		return nil
	}
	return &p.Manifest
}

type grantResult struct {
	grant *plugins.Grant
	err   error
}

// grant reads the PluginGrant of p's name; no grant is a nil grant. A grant
// that names no institutions approves none (D-185).
func (r *PluginReconciler) grant(ctx context.Context, p *v1alpha1.Plugin) (grantResult, error) {
	var g v1alpha1.PluginGrant
	err := r.Client.Get(ctx, types.NamespacedName{Namespace: plugins.Namespace, Name: p.Name}, &g)
	switch {
	case apierrors.IsNotFound(err):
		return grantResult{}, nil
	case err != nil:
		return grantResult{}, fmt.Errorf("get plugin grant %s: %w", p.Name, err)
	}
	grant, err := grantFromResource(&g)
	return grantResult{grant: grant, err: err}, nil
}

// cluster reads the core's and the egress proxy's Services.
func (r *PluginReconciler) cluster(ctx context.Context) (Cluster, error) {
	var core, proxy corev1.Service
	s := r.Settings
	if err := r.Client.Get(ctx, types.NamespacedName{Namespace: plugins.Namespace, Name: s.CoreService}, &core); err != nil {
		return Cluster{}, fmt.Errorf("core service %s: %w", s.CoreService, err)
	}
	if err := r.Client.Get(ctx, types.NamespacedName{Namespace: plugins.Namespace, Name: s.EgressProxyService}, &proxy); err != nil {
		return Cluster{}, fmt.Errorf("egress proxy service %s: %w", s.EgressProxyService, err)
	}
	c, err := ClusterFromServices(&core, &proxy, s.CorePort, s.EgressProxyPort, s.PluginPort)
	c.Topology.CoreServiceAccount = s.CoreServiceAccount
	return c, err
}

// apply compiles the running version's workload and applies its objects,
// the NetworkPolicy before the Deployment (deploy). It reports whether the
// Deployment is available. When the cluster cannot be read, nothing runs.
func (r *PluginReconciler) apply(ctx context.Context, p *v1alpha1.Plugin, o *observation) (bool, error) {
	c, err := r.cluster(ctx)
	if cs, ok := o.rollout.Run.ClusterService(); ok && err == nil {
		err = r.addClusterService(ctx, &c, cs)
	}
	var objs Objects
	if err == nil {
		var w plugins.Workload
		if w, err = plugins.Compile(o.rollout.Run, &c.Topology); err == nil {
			objs, err = BuildObjects(&w, &c)
		}
	}
	if err != nil {
		o.clusterErr, o.runSpec = err, nil
		return false, r.teardown(ctx, p)
	}
	err = r.applySurroundings(ctx, p, &objs)
	if errors.Is(err, errNameTaken) {
		o.takenErr, o.runSpec = err, nil
		return false, r.teardown(ctx, p)
	}
	if err != nil {
		return false, err
	}
	if _, mounted := o.rollout.Run.CABundleSecret(); mounted {
		StampCABundle(objs.Deployment, p.Spec.CABundleSHA256)
	}
	return r.deploy(ctx, p, o, objs.Deployment)
}

// deploy applies the running version's Deployment, once the status has stopped saying that another
// image runs (forget), and reports whether it is available. A version whose image is recorded
// already keeps its record; any other gets one once it has started.
func (r *PluginReconciler) deploy(ctx context.Context, p *v1alpha1.Plugin, o *observation, d *appsv1.Deployment) (bool, error) {
	if err := r.forget(ctx, p, o.runSpec.Image); err != nil {
		return false, err
	}
	if err := r.applyOwned(ctx, p, d); err != nil {
		return false, err
	}
	o.started = p.Status.Deployed != nil || deploymentStarted(d)
	o.stalled = deploymentStalled(d)
	return deploymentAvailable(d), nil
}

// forget has the status say that no version runs, and which one did, before a
// Deployment of the image next replaces it. So whatever fails afterwards, the
// status never names an image other than the one that runs: the core lets an
// agent trade by it (D-256). It does nothing while that image is recorded or none is.
func (r *PluginReconciler) forget(ctx context.Context, p *v1alpha1.Plugin, next string) error {
	if p.Status.Deployed == nil || p.Status.Deployed.Image == next {
		return nil
	}
	p.Status.LastDeployed, p.Status.Deployed = p.Status.Deployed, nil
	if err := r.Client.Status().Update(ctx, p); err != nil {
		return fmt.Errorf("status of plugin %s before its image changes: %w", p.Name, err)
	}
	return nil
}

// addClusterService reads the plugin's granted in-cluster service and adds
// it to c (D-74).
func (r *PluginReconciler) addClusterService(ctx context.Context, c *Cluster, cs plugins.ClusterService) error {
	reader := r.ServiceReader
	if reader == nil {
		reader = r.Client
	}
	var svc corev1.Service
	if err := reader.Get(ctx, types.NamespacedName{Namespace: cs.Namespace, Name: cs.Service}, &svc); err != nil {
		return fmt.Errorf("in-cluster service %s: %w", cs, err)
	}
	return c.AddClusterService(&svc, cs.Port)
}

// deploymentStarted reports whether a pod of d's current generation was made.
// The Deployment's strategy is Recreate, so no pod of an earlier one runs by then.
func deploymentStarted(d *appsv1.Deployment) bool {
	return d.Status.ObservedGeneration >= d.Generation && d.Status.UpdatedReplicas >= 1
}

// deploymentAvailable reports whether d's current generation has an
// available, updated replica.
func deploymentAvailable(d *appsv1.Deployment) bool {
	return deploymentStarted(d) && d.Status.AvailableReplicas >= 1
}

// deploymentStalled reports whether d's current generation made no progress
// within its deadline, as a pod that can't pull its image doesn't.
func deploymentStalled(d *appsv1.Deployment) bool {
	if d.Status.ObservedGeneration < d.Generation {
		return false
	}
	return slices.ContainsFunc(d.Status.Conditions, func(c appsv1.DeploymentCondition) bool {
		return c.Type == appsv1.DeploymentProgressing && c.Status == corev1.ConditionFalse && c.Reason == "ProgressDeadlineExceeded"
	})
}

// teardown removes a plugin that must not run: its NetworkPolicy becomes
// deny-all, then its Deployment, Service, config and ServiceAccount go,
// which also invalidates its tokens. An object of its name that the operator
// didn't make stays.
func (r *PluginReconciler) teardown(ctx context.Context, p *v1alpha1.Plugin) error {
	if err := r.applyOwned(ctx, p, DenyAllNetworkPolicy(p.Name)); err != nil {
		return err
	}
	name := plugins.ServiceAccountName(p.Name)
	om := metav1.ObjectMeta{Name: name, Namespace: plugins.Namespace}
	cm := metav1.ObjectMeta{Name: configMapName(p.Name), Namespace: plugins.Namespace}
	for _, obj := range []client.Object{
		&appsv1.Deployment{ObjectMeta: om}, &corev1.Service{ObjectMeta: om},
		&corev1.ConfigMap{ObjectMeta: cm}, &corev1.ServiceAccount{ObjectMeta: om},
	} {
		whose, err := r.whose(ctx, p, obj)
		if err != nil {
			return err
		}
		if whose == ownerNone || whose == ownerOther {
			continue
		}
		if err := r.remove(ctx, obj); err != nil {
			return err
		}
	}
	return nil
}

// applyOwned server-side applies obj, controlled by p, and reads the result
// back into obj.
func (r *PluginReconciler) applyOwned(ctx context.Context, p *v1alpha1.Plugin, obj client.Object) error {
	if err := controllerutil.SetControllerReference(p, obj, r.Scheme); err != nil {
		return fmt.Errorf("owner of %s: %w", obj.GetName(), err)
	}
	return r.applyObject(ctx, obj)
}

// applyObject server-side applies obj as FieldOwner.
func (r *PluginReconciler) applyObject(ctx context.Context, obj client.Object) error {
	return r.applyObjectAs(ctx, obj, FieldOwner)
}

// applyObjectAs server-side applies obj as the given field manager and reads
// the result back into obj.
func (r *PluginReconciler) applyObjectAs(ctx context.Context, obj client.Object, owner string) error {
	return applyAs(ctx, r.Client, obj, owner)
}

// applyAs server-side applies obj with c as the given field manager and
// reads the result back into obj.
func applyAs(ctx context.Context, c client.Client, obj client.Object, owner string) error {
	u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return fmt.Errorf("convert %s: %w", obj.GetName(), err)
	}
	// Fields a typed object always carries but never sets.
	unstructured.RemoveNestedField(u, "metadata", "creationTimestamp")
	unstructured.RemoveNestedField(u, "spec", "template", "metadata", "creationTimestamp")
	unstructured.RemoveNestedField(u, "status")
	applied := &unstructured.Unstructured{Object: u}
	if err := c.Apply(ctx, client.ApplyConfigurationFromUnstructured(applied), client.FieldOwner(owner), client.ForceOwnership); err != nil {
		return fmt.Errorf("apply %s %s: %w", obj.GetObjectKind().GroupVersionKind().Kind, obj.GetName(), err)
	}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(applied.Object, obj); err != nil {
		return fmt.Errorf("read back %s: %w", obj.GetName(), err)
	}
	return nil
}

// publishAllowList sets self's entry in the allow-list ConfigMap to lists,
// which holds self's allow-list while self runs, and is empty to remove the
// entry. Each plugin's entry has its own
// server-side apply field manager, so a reconcile changes only its own
// plugin's key and never acts on another plugin's possibly stale state.
func (r *PluginReconciler) publishAllowList(ctx context.Context, self string, lists []plugins.EgressAllowList) error {
	cm, err := AllowListConfigMap(lists)
	if err != nil {
		return err
	}
	return r.applyObjectAs(ctx, cm, allowListFieldOwner(self))
}

// allowListFieldOwner is the field manager of one plugin's allow-list entry.
func allowListFieldOwner(plugin string) string { return FieldOwner + "/allowlist/" + plugin }

// writeStatus records the observation, if it changed anything, and a
// signature it newly refuses as a Warning event.
func (r *PluginReconciler) writeStatus(ctx context.Context, p *v1alpha1.Plugin, o *observation) error {
	st := pluginStatus(o, p.Status.Conditions)
	if equality.Semantic.DeepEqual(st, p.Status) {
		return nil
	}
	refused := newlyRefused(meta.FindStatusCondition(p.Status.Conditions, v1alpha1.ConditionSignatureVerified), o)
	p.Status = st
	if err := r.Client.Status().Update(ctx, p); err != nil {
		return fmt.Errorf("update status of plugin %s: %w", p.Name, err)
	}
	if refused && r.Recorder != nil {
		r.Recorder.Eventf(p, nil, corev1.EventTypeWarning, o.signature.Reason, eventActionVerify, "%s", truncate(o.signature.Message))
	}
	return nil
}

// eventActionVerify is the action of a refused signature's event.
const eventActionVerify = "VerifySignature"

// newlyRefused reports whether the observation refuses the image's signature
// where the Plugin's recorded SignatureVerified condition, old, did not: it
// was missing, not False, False for another reason, or for an earlier
// generation. A refusal is recorded once, not on every reconcile.
func newlyRefused(old *metav1.Condition, o *observation) bool {
	if o.signature.Status != metav1.ConditionFalse {
		return false
	}
	return old == nil || old.Status != metav1.ConditionFalse || old.Reason != o.signature.Reason ||
		old.ObservedGeneration != o.generation
}
