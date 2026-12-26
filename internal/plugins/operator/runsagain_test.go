package operator_test

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// unreachableRegistry answers for no image, as while a registry is down.
type unreachableRegistry struct{}

func (unreachableRegistry) VerifyImage(context.Context, plugins.ImageRef, *plugins.Manifest) operator.Verification {
	return operator.Verification{Status: metav1.ConditionUnknown, Reason: operator.ReasonRegistryUnavailable}
}

// testRunsAgain stops a plugin whose upgrade waits for its approval in each way that passes on
// its own. Meanwhile the status says that nothing runs and which version ran, however often it
// is tried; then that version runs again, and not the upgrade. A grant that is taken back
// meanwhile leaves no version to go back to.
func testRunsAgain(t *testing.T, tc *testCluster, r *operator.PluginReconciler) {
	t.Helper()
	ctx, name := t.Context(), "outage"
	create(ctx, t, tc.client, sampleGrant(name))
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	tc.reconcile(ctx, t, r, name)
	key := client.ObjectKey{Namespace: "openfief", Name: name}
	var p v1alpha1.Plugin
	if err := tc.client.Get(ctx, key, &p); err != nil {
		t.Fatal(err)
	}
	p.Spec = samplePlugin(name, imageB, "new.example.net:8443").Spec
	if err := tc.client.Update(ctx, &p); err != nil {
		t.Fatal(err)
	}
	tc.reconcile(ctx, t, r, name)
	tc.lastRan(ctx, t, key, imageA, "")

	noCore, noRegistry := tc.reconciler(signedImages{imageA, imageB}), tc.reconciler(unreachableRegistry{})
	noCore.Settings.CoreService = "elsewhere"
	for _, down := range []*operator.PluginReconciler{noCore, noRegistry} {
		for range 2 {
			tc.reconcile(ctx, t, down, name)
			tc.lastRan(ctx, t, key, "", imageA)
		}
		tc.reconcile(ctx, t, r, name)
		tc.lastRan(ctx, t, key, imageA, "")
	}

	if err := tc.client.Delete(ctx, &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "plugin-" + name, Namespace: "openfief"}}); err != nil {
		t.Fatal(err)
	}
	foreign := foreignDeployment(name)
	create(ctx, t, tc.client, foreign)
	for range 2 {
		tc.blocked(ctx, t, r, name, "Deployment openfief/plugin-"+name)
		tc.lastRan(ctx, t, key, "", imageA)
	}
	if err := tc.client.Delete(ctx, foreign); err != nil {
		t.Fatal(err)
	}
	tc.reconcile(ctx, t, r, name)
	tc.lastRan(ctx, t, key, imageA, "")

	tc.reconcile(ctx, t, noCore, name)
	if err := tc.client.Delete(ctx, sampleGrant(name)); err != nil {
		t.Fatal(err)
	}
	tc.reconcile(ctx, t, noCore, name)
	create(ctx, t, tc.client, sampleGrant(name))
	tc.reconcile(ctx, t, r, name)
	tc.lastRan(ctx, t, key, "", "")
}

// lastRan checks which image the status says runs, and which it says ran last while none does.
func (tc *testCluster) lastRan(ctx context.Context, t *testing.T, key client.ObjectKey, runs, ran string) {
	t.Helper()
	var p v1alpha1.Plugin
	if err := tc.client.Get(ctx, key, &p); err != nil {
		t.Fatal(err)
	}
	imageOf := func(s *v1alpha1.PluginSpec) string {
		if s == nil {
			return ""
		}
		return s.Image
	}
	if now, last := imageOf(p.Status.Deployed), imageOf(p.Status.LastDeployed); now != runs || last != ran {
		t.Errorf("the status says that %q runs and %q ran last, want %q and %q", now, last, runs, ran)
	}
}
