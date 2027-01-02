package operator_test

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"

	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// unsignedImage is a synthetic image no test verifier accepts.
const unsignedImage = "registry.example.com/openfief/sample-connector@sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"

// TestUpToDate checks the one condition that says whether the version a
// Plugin asks for is the one that runs (D-308 item 8): the old version stays
// Ready while a new one is refused or waits.
func TestUpToDate(t *testing.T) {
	t.Parallel()
	tc := startCluster(t)
	signed := tc.reconciler(signedImages{imageA, imageB})
	t.Run("rolling out, then stalled, then running, then refused upgrades", func(t *testing.T) {
		t.Parallel()
		testUpToDateUpgrade(t, tc, signed)
	})
	t.Run("nothing runs", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		create(ctx, t, tc.client, samplePlugin("nogrant-utd", imageA))
		tc.reconcile(ctx, t, signed, "nogrant-utd")
		tc.wantUpToDate(t, "nogrant-utd", "False/"+operator.ReasonNoGrant)
		create(ctx, t, tc.client, samplePlugin("unsigned-utd", imageA))
		create(ctx, t, tc.client, sampleGrant("unsigned-utd"))
		tc.reconcile(ctx, t, tc.reconciler(signedImages{}), "unsigned-utd")
		tc.wantUpToDate(t, "unsigned-utd", "False/Unsigned")
	})
}

// wantUpToDate checks the named Plugin's UpToDate condition, which is about
// the generation it is at.
func (tc *testCluster) wantUpToDate(t *testing.T, name, want string) {
	t.Helper()
	var p v1alpha1.Plugin
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: name}, &p); err != nil {
		t.Fatalf("get: %v", err)
	}
	c := meta.FindStatusCondition(p.Status.Conditions, v1alpha1.ConditionUpToDate)
	if c == nil {
		t.Fatalf("%s: no UpToDate condition, want %s", name, want)
	}
	if got := string(c.Status) + "/" + c.Reason; got != want || c.ObservedGeneration != p.Generation {
		t.Errorf("%s: UpToDate %s of generation %d, want %s of %d", name, got, c.ObservedGeneration, want, p.Generation)
	}
}

// deploymentReports sets what the Deployment controller, which envtest
// doesn't run, would report of the named plugin's Deployment.
func (tc *testCluster) deploymentReports(t *testing.T, name string, status appsv1.DeploymentStatus) {
	t.Helper()
	var d appsv1.Deployment
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: "plugin-" + name}, &d); err != nil {
		t.Fatalf("get deployment: %v", err)
	}
	status.ObservedGeneration = d.Generation
	d.Status = status
	if err := tc.client.Status().Update(t.Context(), &d); err != nil {
		t.Fatalf("deployment status: %v", err)
	}
}

// ask changes what the named Plugin asks for.
func (tc *testCluster) ask(t *testing.T, name string, change func(*v1alpha1.PluginSpec)) {
	t.Helper()
	var p v1alpha1.Plugin
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: name}, &p); err != nil {
		t.Fatalf("get: %v", err)
	}
	change(&p.Spec)
	if err := tc.client.Update(t.Context(), &p); err != nil {
		t.Fatalf("update: %v", err)
	}
}

func testUpToDateUpgrade(t *testing.T, tc *testCluster, signed *operator.PluginReconciler) {
	t.Helper()
	ctx := t.Context()
	const name = "utd"
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	create(ctx, t, tc.client, sampleGrant(name))
	tc.reconcile(ctx, t, signed, name)
	tc.wantUpToDate(t, name, "False/"+operator.ReasonRollingOut)
	tc.deploymentReports(t, name, appsv1.DeploymentStatus{Conditions: []appsv1.DeploymentCondition{
		{Type: appsv1.DeploymentProgressing, Status: corev1.ConditionFalse, Reason: "ProgressDeadlineExceeded"},
	}})
	tc.reconcile(ctx, t, signed, name)
	tc.wantUpToDate(t, name, "False/"+operator.ReasonProgressDeadline)
	available := appsv1.DeploymentStatus{Replicas: 1, UpdatedReplicas: 1, ReadyReplicas: 1, AvailableReplicas: 1}
	tc.deploymentReports(t, name, available)
	tc.reconcile(ctx, t, signed, name)
	tc.wantUpToDate(t, name, "True/"+operator.ReasonRunning)
	// Each refused change keeps the old version Ready.
	refused := []struct {
		change func(*v1alpha1.PluginSpec)
		want   string
	}{
		{func(s *v1alpha1.PluginSpec) { s.Image = imageB; s.Manifest.Egress = []string{"new.example.net:443"} }, operator.ReasonAwaitingApproval},
		{func(s *v1alpha1.PluginSpec) {
			s.Image, s.Manifest.Egress = imageA, nil
			s.Config.Raw = []byte(`{"interval":1}`)
		}, operator.ReasonInvalidConfig},
		{func(s *v1alpha1.PluginSpec) { s.Image, s.Config.Raw = unsignedImage, []byte(`{"interval":"1h"}`) }, "Unsigned"},
	}
	for _, r := range refused {
		tc.ask(t, name, r.change)
		tc.reconcile(ctx, t, signed, name)
		tc.wantUpToDate(t, name, "False/"+r.want)
		if got := tc.state(ctx, t, name); got.Image != imageA || got.Conditions["Ready"] != "True/"+operator.ReasonRunningPrevious {
			t.Errorf("%s: runs %s, Ready %s; want the old version ready", r.want, got.Image, got.Conditions["Ready"])
		}
	}
}
