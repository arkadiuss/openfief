package kube_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"

	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app"
	"github.com/arkadiuss/openfief/internal/views/kube"
)

// testImage is a synthetic image reference; not of any real image.
const testImage = "registry.example.com/openfief/sample@sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"

// operatorPlugin is a Plugin as the operator writes it: a running
// connector its CI signed, converted to the unstructured data the adapter
// reads, so a renamed field in v1alpha1 fails the test.
func operatorPlugin(t *testing.T, name string) *unstructured.Unstructured {
	t.Helper()
	p := v1alpha1.Plugin{
		TypeMeta:   metav1.TypeMeta{APIVersion: "openfief.io/v1alpha1", Kind: "Plugin"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "openfief"},
		Spec: v1alpha1.PluginSpec{
			Image:    testImage,
			Manifest: v1alpha1.Manifest{Capabilities: []string{"connector", "view"}},
		},
		Status: v1alpha1.PluginStatus{
			Conditions: []metav1.Condition{
				{Type: v1alpha1.ConditionReady, Status: metav1.ConditionTrue, Reason: operator.ReasonRunning},
				{Type: v1alpha1.ConditionSignatureVerified, Status: metav1.ConditionTrue, Reason: operator.ReasonTrustedSigner},
				{Type: v1alpha1.ConditionApprovalRequired, Status: metav1.ConditionFalse, Reason: operator.ReasonApproved},
			},
			Effective: &v1alpha1.Permissions{Capabilities: []string{"connector"}},
			Signature: &v1alpha1.SignatureStatus{Trust: "Unverified", SignerKind: "OpenFiefCI", Signer: "openfief-ci"},
		},
	}
	obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&p)
	if err != nil {
		t.Fatalf("to unstructured: %v", err)
	}
	return &unstructured.Unstructured{Object: obj}
}

// signedRecord is what the adapter must read from operatorPlugin(name).
func signedRecord(name string) views.PluginRecord {
	return views.PluginRecord{
		Instance: name, Image: testImage,
		Requested: []string{"connector", "view"}, Effective: []string{"connector"},
		Ready:     views.Condition{Status: "True", Reason: "Running"},
		Signature: views.Condition{Status: "True", Reason: "SignedByTrustedSigner"},
		Trust:     "Unverified", SignerKind: "OpenFiefCI", Signer: "openfief-ci",
	}
}

// withFlags returns u with true at each of paths.
func withFlags(t *testing.T, u *unstructured.Unstructured, paths ...[]string) *unstructured.Unstructured {
	t.Helper()
	for _, path := range paths {
		if err := unstructured.SetNestedField(u.Object, true, path...); err != nil {
			t.Fatal(err)
		}
	}
	return u
}

func TestRecordOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		obj  func(t *testing.T) *unstructured.Unstructured
		want views.PluginRecord
	}{
		{"as the operator writes it", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			return operatorPlugin(t, "ibkr-main")
		}, signedRecord("ibkr-main")},
		{"a market-data connector the grant approves (D-123)", approvedPrices, func() views.PluginRecord {
			r := signedRecord("prices")
			r.RequestsMarketData, r.MarketData, r.Institutions = true, true, []string{"eodhd", "eodhd-eu"}
			r.ApprovedInstitutions = []string{"eodhd"}
			return r
		}()},
		{"a market-data connector waiting for approval", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			u := operatorPlugin(t, "prices")
			if err := unstructured.SetNestedField(u.Object, true, "spec", "manifest", "marketData"); err != nil {
				t.Fatal(err)
			}
			return u
		}, func() views.PluginRecord {
			r := signedRecord("prices")
			r.RequestsMarketData = true
			return r
		}()},
		{"what fiefs may trade asked for and approved (D-123)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			return withFlags(t, operatorPlugin(t, "prices"), []string{"spec", "manifest", "fiefInstruments"}, []string{"status", "effective", "fiefInstruments"})
		}, func() views.PluginRecord {
			r := signedRecord("prices")
			r.RequestsFiefInstruments, r.FiefInstruments = true, true
			return r
		}()},
		{"bond terms approved, index levels waiting for approval (D-179)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			return withFlags(t, operatorPlugin(t, "bonds"),
				[]string{"spec", "manifest", "bondTerms"}, []string{"spec", "manifest", "indexLevels"}, []string{"status", "effective", "bondTerms"})
		}, func() views.PluginRecord {
			r := signedRecord("bonds")
			r.RequestsBondTerms, r.BondTerms, r.RequestsIndexLevels = true, true, true
			return r
		}()},
		{"index readings approved (D-186)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			return withFlags(t, operatorPlugin(t, "bonds"), []string{"spec", "manifest", "indexReadings"}, []string{"status", "effective", "indexReadings"})
		}, func() views.PluginRecord {
			r := signedRecord("bonds")
			r.RequestsIndexReadings, r.IndexReadings = true, true
			return r
		}()},
		{"refused as signed by an untrusted signer (D-169)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			p := v1alpha1.Plugin{
				TypeMeta:   metav1.TypeMeta{APIVersion: "openfief.io/v1alpha1", Kind: "Plugin"},
				ObjectMeta: metav1.ObjectMeta{Name: "stranger", Namespace: "openfief"},
				Spec:       v1alpha1.PluginSpec{Image: testImage, Manifest: v1alpha1.Manifest{Capabilities: []string{"view"}}},
				Status: v1alpha1.PluginStatus{
					Conditions: []metav1.Condition{
						{Type: v1alpha1.ConditionSignatureVerified, Status: metav1.ConditionFalse, Reason: operator.ReasonUntrustedSigner},
					},
					UntrustedSigners: []string{"public key sha256:0a0a"},
				},
			}
			obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&p)
			if err != nil {
				t.Fatalf("to unstructured: %v", err)
			}
			return &unstructured.Unstructured{Object: obj}
		}, views.PluginRecord{
			Instance: "stranger", Image: testImage, Requested: []string{"view"},
			Signature:        views.Condition{Status: "False", Reason: "UntrustedSigner"},
			UntrustedSigners: []string{"public key sha256:0a0a"},
		}},
		{"the view the core proxies browsers to (D-81)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			u := operatorPlugin(t, "ui")
			if err := unstructured.SetNestedStringSlice(u.Object, []string{"/"}, "status", "effective", "browserPaths"); err != nil {
				t.Fatal(err)
			}
			return u
		}, func() views.PluginRecord {
			r := signedRecord("ui")
			r.BrowserPath = "/"
			return r
		}()},
		{"an upgrade that waits for its grant (D-307)", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			u := operatorPlugin(t, "agent")
			if err := unstructured.SetNestedField(u.Object, "ghcr.io/made-up/agent:1", "status", "deployed", "image"); err != nil {
				t.Fatal(err)
			}
			return u
		}, func() views.PluginRecord {
			r := signedRecord("agent")
			r.Running = "ghcr.io/made-up/agent:1"
			return r
		}()},
		{"not reconciled yet", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			u := operatorPlugin(t, "fresh")
			delete(u.Object, "status")
			return u
		}, views.PluginRecord{Instance: "fresh", Image: testImage, Requested: []string{"connector", "view"}}},
		{"malformed fields read as empty", func(t *testing.T) *unstructured.Unstructured {
			t.Helper()
			return &unstructured.Unstructured{Object: map[string]any{
				"metadata": map[string]any{"name": "odd"},
				"spec":     map[string]any{"image": 7},
				"status":   map[string]any{"conditions": []any{"Ready", map[string]any{"type": "Ready", "status": true}}},
			}}
		}, views.PluginRecord{Instance: "odd"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, kube.RecordOf(tt.obj(t))); diff != "" {
				t.Errorf("RecordOf (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlugins(t *testing.T) {
	t.Parallel()
	deleting := operatorPlugin(t, "old")
	deleting.SetDeletionTimestamp(&metav1.Time{Time: time.Date(2026, time.March, 2, 6, 0, 0, 0, time.UTC)})
	deleting.SetUID("uid-old")
	present, ibkr := operatorPlugin(t, "ibkr-main"), signedRecord("ibkr-main")
	present.SetUID("uid-ibkr")
	ibkr.UID = "uid-ibkr"
	other := operatorPlugin(t, "elsewhere")
	other.SetUID("uid-elsewhere")
	other.SetNamespace("default")
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"},
		present, deleting, other,
	)
	p := kube.NewPlugins(dyn, "openfief", 0)
	if _, err := p.InstalledPlugins(t.Context()); !errors.Is(err, app.ErrPluginsUnknown) {
		t.Errorf("before Start = %v, want ErrPluginsUnknown", err)
	}
	if uid := p.InstallUID("ibkr-main"); uid != "" {
		t.Errorf("InstallUID before Start = %q, want none", uid)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	old := signedRecord("old")
	old.Deleting, old.UID = true, "uid-old"
	if main, gone, none := p.InstallUID("ibkr-main"), p.InstallUID("old"), p.InstallUID("elsewhere"); main != "uid-ibkr" || gone+none != "" {
		t.Errorf("InstallUID = %q, %q, %q; want the first's alone, not of one being uninstalled or in another namespace", main, gone, none)
	}
	if diff := cmp.Diff([]views.PluginRecord{ibkr, old}, sorted(ctx, t, p)); diff != "" {
		t.Errorf("InstalledPlugins (-want +got):\n%s", diff)
	}

	if _, err := dyn.Resource(kube.PluginResource()).Namespace("openfief").Create(ctx, operatorPlugin(t, "ui"), metav1.CreateOptions{}); err != nil {
		t.Fatalf("create: %v", err)
	}
	err := wait.PollUntilContextTimeout(ctx, 10*time.Millisecond, 10*time.Second, true, func(ctx context.Context) (bool, error) {
		return len(sorted(ctx, t, p)) == 3, nil
	})
	if err != nil {
		t.Errorf("a Plugin added after Start was not listed: %v", err)
	}
}

// TestPluginsLive checks that the plugins at the API server are the namespace's, whether the watch
// runs or not, and that an API server that refuses is no empty list.
func TestPluginsLive(t *testing.T) {
	t.Parallel()
	other := operatorPlugin(t, "elsewhere")
	other.SetNamespace("default")
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"}, operatorPlugin(t, "agent"), other)
	live := kube.NewPlugins(dyn, "openfief", 0).Live()
	got, err := live.InstalledPlugins(t.Context())
	if diff := cmp.Diff([]views.PluginRecord{signedRecord("agent")}, got); diff != "" || err != nil {
		t.Errorf("at the API server: %v (-want +got):\n%s", err, diff)
	}
	dyn.PrependReactor("list", "plugins", func(clienttesting.Action) (bool, runtime.Object, error) { return true, nil, errRefused })
	if got, err := live.InstalledPlugins(t.Context()); !errors.Is(err, errRefused) {
		t.Errorf("refused = %v, %v; want the refusal", got, err)
	}
}

var errRefused = errors.New("refused")

// TestPluginsOnRemoved checks that the handler hears of the instance of every
// Plugin the watch sees deleted, and of none that is only added: the core ends
// a view plugin's grants when it is uninstalled (D-209).
func TestPluginsOnRemoved(t *testing.T) {
	t.Parallel()
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"}, operatorPlugin(t, "ui"), operatorPlugin(t, "ibkr-main"))
	p := kube.NewPlugins(dyn, "openfief", 0)
	removed := make(chan string, 4)
	if err := p.OnRemoved(func(instance string) { removed <- instance }); err != nil {
		t.Fatalf("OnRemoved: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	plugins := dyn.Resource(kube.PluginResource()).Namespace("openfief")
	if _, err := plugins.Create(ctx, operatorPlugin(t, "ghostfolio"), metav1.CreateOptions{}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := plugins.Delete(ctx, "ui", metav1.DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := plugins.Delete(ctx, "ghostfolio", metav1.DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var got []string
	for len(got) < 2 {
		select {
		case instance := <-removed:
			got = append(got, instance)
		case <-time.After(10 * time.Second):
			t.Fatalf("the handler heard of %v, want ui and ghostfolio, the two deleted", got)
		}
	}
	slices.Sort(got)
	if diff := cmp.Diff([]string{"ghostfolio", "ui"}, got); diff != "" {
		t.Errorf("the instances the handler heard of (-want +got):\n%s", diff)
	}
}

// TestPluginsOnRemovedHearsOfAReplacedPlugin checks that a Plugin that the watch finds with
// another UID, since it missed that the first was deleted, counts as removed once the new one
// is listed, and that a change of the same one doesn't.
func TestPluginsOnRemovedHearsOfAReplacedPlugin(t *testing.T) {
	t.Parallel()
	first, changed, second := operatorPlugin(t, "ghostfolio"), operatorPlugin(t, "ghostfolio"), operatorPlugin(t, "ghostfolio")
	first.SetUID("uid-one")
	changed.SetUID("uid-one")
	changed.SetGeneration(2)
	second.SetUID("uid-two")
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"}, first)
	p := kube.NewPlugins(dyn, "openfief", 0)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	uids := make(chan string, 4)
	if err := p.OnRemoved(func(string) { uids <- sorted(ctx, t, p)[0].UID }); err != nil {
		t.Fatalf("OnRemoved: %v", err)
	}
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	plugins := dyn.Resource(kube.PluginResource()).Namespace("openfief")
	for _, u := range []*unstructured.Unstructured{changed, second} {
		if _, err := plugins.Update(ctx, u, metav1.UpdateOptions{}); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
	select {
	case uid := <-uids:
		if uid != "uid-two" || len(uids) != 0 {
			t.Errorf("heard with %s listed, and %d more; want once, with uid-two", uid, len(uids))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the replaced plugin was never heard of")
	}
}

func TestStartGivesUp(t *testing.T) {
	t.Parallel()
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"})
	p := kube.NewPlugins(dyn, "openfief", 0)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := p.Start(ctx); err == nil {
		t.Error("Start with an ended context succeeded, want an error")
	}
}

// sorted returns p's records in name order.
func sorted(ctx context.Context, t *testing.T, p *kube.Plugins) []views.PluginRecord {
	t.Helper()
	got, err := p.InstalledPlugins(ctx)
	if err != nil {
		t.Fatalf("InstalledPlugins: %v", err)
	}
	slices.SortFunc(got, func(a, b views.PluginRecord) int { return strings.Compare(a.Instance, b.Instance) })
	return got
}

// approvedPrices is a market-data connector the grant approves (D-123)
// whose manifest declares two institutions, one of which the grant
// approves (D-185).
func approvedPrices(t *testing.T) *unstructured.Unstructured {
	t.Helper()
	u := operatorPlugin(t, "prices")
	if err := unstructured.SetNestedField(u.Object, true, "spec", "manifest", "marketData"); err != nil {
		t.Fatal(err)
	}
	if err := unstructured.SetNestedField(u.Object, true, "status", "effective", "marketData"); err != nil {
		t.Fatal(err)
	}
	if err := unstructured.SetNestedStringSlice(u.Object, []string{"eodhd", "eodhd-eu"}, "spec", "manifest", "institutions"); err != nil {
		t.Fatal(err)
	}
	if err := unstructured.SetNestedStringSlice(u.Object, []string{"eodhd"}, "status", "effective", "institutions"); err != nil {
		t.Fatal(err)
	}
	return u
}

// TestRecordOfEarlierInstitution checks that a plugin not yet upgraded,
// whose manifest and grant name the treasury bond registry by its earlier
// ID, is read as booking for the registry, so the pages keep offering it.
func TestRecordOfEarlierInstitution(t *testing.T) {
	t.Parallel()
	u := operatorPlugin(t, "bonds-main")
	for _, path := range [][]string{{"spec", "manifest", "institutions"}, {"status", "effective", "institutions"}} {
		if err := unstructured.SetNestedStringSlice(u.Object, []string{"treasury-bonds"}, path...); err != nil {
			t.Fatal(err)
		}
	}
	got := kube.RecordOf(u)
	want := []string{"pl-treasury-bonds"}
	if diff := cmp.Diff([][]string{want, want}, [][]string{got.Institutions, got.ApprovedInstitutions}); diff != "" {
		t.Errorf("institutions, declared and approved (-want +got):\n%s", diff)
	}
}
