package operator_test

import (
	"testing"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// TestReconcileMarketData checks that a connector whose manifest declares
// it a market-data connector waits for the PluginGrant to approve that,
// with marketData in status.pendingApproval, and once approved runs with
// marketData in status.effective, which is what the core reads before it
// tells the connector what the owner holds (D-123).
func TestReconcileMarketData(t *testing.T) {
	t.Parallel()
	tc := startCluster(t)
	r := tc.reconciler(signedImages{imageA})
	ctx := t.Context()
	p := samplePlugin("prices", imageA)
	p.Spec.Manifest.MarketData = true
	create(ctx, t, tc.client, p)
	g := sampleGrant("prices")
	create(ctx, t, tc.client, g)
	tc.reconcile(ctx, t, r, "prices")
	got := tc.state(ctx, t, "prices")
	if got.Pending == nil || !got.Pending.MarketData || got.Conditions["ApprovalRequired"] != "True/PermissionsPending" {
		t.Fatalf("unapproved market data: pending %+v, conditions %v; want marketData pending", got.Pending, got.Conditions)
	}
	if marketData(t, tc, "prices") {
		t.Error("status.effective.marketData is true before the grant approves it")
	}
	var stored v1alpha1.PluginGrant
	if err := tc.client.Get(ctx, types.NamespacedName{Namespace: "openfief", Name: "prices"}, &stored); err != nil {
		t.Fatalf("get grant: %v", err)
	}
	stored.Spec.MarketData = true
	if err := tc.client.Update(ctx, &stored); err != nil {
		t.Fatalf("approve market data: %v", err)
	}
	tc.reconcile(ctx, t, r, "prices")
	if got := tc.state(ctx, t, "prices"); got.Pending != nil || got.DeployedImage != imageA {
		t.Errorf("approved market data: pending %+v, deployed %q; want nothing pending and the image running", got.Pending, got.DeployedImage)
	}
	if !marketData(t, tc, "prices") {
		t.Error("status.effective.marketData is false once the grant approves it")
	}
}

// TestReconcileFiefInstruments checks that a new version that also asks for what fiefs may
// trade waits, under a grant from before that part, with fiefInstruments pending, while the
// version before it keeps running and is told no such thing (D-16, D-123).
func TestReconcileFiefInstruments(t *testing.T) {
	t.Parallel()
	tc := startCluster(t)
	r := tc.reconciler(signedImages{imageA, imageB})
	ctx := t.Context()
	p := samplePlugin("prices", imageA)
	p.Spec.Manifest.MarketData = true
	create(ctx, t, tc.client, p)
	g := sampleGrant("prices")
	g.Spec.MarketData = true
	create(ctx, t, tc.client, g)
	tc.reconcile(ctx, t, r, "prices")
	var stored v1alpha1.Plugin
	changed(t, tc, "prices", &stored, func() { stored.Spec.Image, stored.Spec.Manifest.FiefInstruments = imageB, true })
	tc.reconcile(ctx, t, r, "prices")
	got := tc.state(ctx, t, "prices")
	if got.Pending == nil || !got.Pending.FiefInstruments || got.Pending.MarketData || got.DeployedImage != imageA {
		t.Errorf("before the approval: pending %+v, deployed %q; want fiefInstruments alone pending and the old version running", got.Pending, got.DeployedImage)
	}
	if !marketData(t, tc, "prices") || fiefInstruments(t, tc, "prices") {
		t.Error("before the approval the running version isn't told what is held, or is told what fiefs may trade")
	}
	var grant v1alpha1.PluginGrant
	changed(t, tc, "prices", &grant, func() { grant.Spec.FiefInstruments = true })
	tc.reconcile(ctx, t, r, "prices")
	if got := tc.state(ctx, t, "prices"); got.Pending != nil || got.DeployedImage != imageB || !fiefInstruments(t, tc, "prices") {
		t.Errorf("once approved: pending %+v, deployed %q; want the new version running and told what fiefs may trade", got.Pending, got.DeployedImage)
	}
}

// changed reads the named resource into obj, has change edit it and stores it.
func changed(t *testing.T, tc *testCluster, name string, obj client.Object, change func()) {
	t.Helper()
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: name}, obj); err != nil {
		t.Fatalf("get %s: %v", name, err)
	}
	change()
	if err := tc.client.Update(t.Context(), obj); err != nil {
		t.Fatalf("update %s: %v", name, err)
	}
}

// fiefInstruments reads the named Plugin's status.effective.fiefInstruments.
func fiefInstruments(t *testing.T, tc *testCluster, name string) bool {
	t.Helper()
	var p v1alpha1.Plugin
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: name}, &p); err != nil {
		t.Fatalf("get plugin: %v", err)
	}
	return p.Status.Effective != nil && p.Status.Effective.FiefInstruments
}

// marketData reads the named Plugin's status.effective.marketData.
func marketData(t *testing.T, tc *testCluster, name string) bool {
	t.Helper()
	var p v1alpha1.Plugin
	if err := tc.client.Get(t.Context(), types.NamespacedName{Namespace: "openfief", Name: name}, &p); err != nil {
		t.Fatalf("get plugin: %v", err)
	}
	return p.Status.Effective != nil && p.Status.Effective.MarketData
}
