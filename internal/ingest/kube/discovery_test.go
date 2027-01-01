package kube_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/plugins/operator"
)

// plugin returns a Plugin resource named name with the effective
// capabilities caps and the Ready condition ready.
func plugin(name string, ready bool, caps ...string) *unstructured.Unstructured {
	status := "False"
	if ready {
		status = "True"
	}
	effective := make([]any, len(caps))
	for i, c := range caps {
		effective[i] = c
	}
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "openfief.io/v1alpha1",
		"kind":       "Plugin",
		"metadata":   map[string]any{"name": name, "namespace": "openfief"},
		"status": map[string]any{
			"conditions": []any{map[string]any{"type": "Ready", "status": status}},
			"effective":  map[string]any{"capabilities": effective},
		},
	}}
}

// service returns the operator's Service of plugin name at ip, port 8080.
func service(name, ip string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: "plugin-" + name, Namespace: "openfief",
			Labels: map[string]string{kube.LabelName: kube.PluginAppName, kube.LabelPlugin: name},
		},
		Spec: corev1.ServiceSpec{ClusterIP: ip, Ports: []corev1.ServicePort{{Name: kube.PortName, Port: 8080}}},
	}
}

func TestDiscovery(t *testing.T) {
	t.Parallel()
	deleting := plugin("old", true, "connector")
	deleting.SetDeletionTimestamp(&metav1.Time{Time: time.Date(2026, time.March, 2, 6, 0, 0, 0, time.UTC)})
	ibkr := deployed(t, plugin("ibkr-main", true, "connector"), map[string]any{"crossCheckPrices": true})
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{kube.PluginResource(): "PluginList"},
		ibkr,
		plugin("ui", true, "view"),
		plugin("xtb", false, "connector"),
		plugin("nbp", true, "connector", "view"),
		deleting,
	)
	client := fake.NewClientset(service("ibkr-main", "192.0.2.10"), service("xtb", "192.0.2.11"), service("old", "192.0.2.12"))
	d := kube.NewDiscovery(dyn, client, "openfief", 0)
	if _, err := d.ConnectorInstances(t.Context()); !errors.Is(err, kube.ErrNotStarted) {
		t.Errorf("before Start = %v, want ErrNotStarted", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := d.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	got, err := d.ConnectorInstances(ctx)
	if err != nil {
		t.Fatalf("ConnectorInstances: %v", err)
	}
	if diff := cmp.Diff([]string{"ibkr-main"}, got); diff != "" {
		t.Errorf("instances (-want +got):\n%s", diff)
	}
	if url, urlErr := d.BaseURL("ibkr-main"); urlErr != nil || url != "http://192.0.2.10:8080" {
		t.Errorf("BaseURL = %q, %v", url, urlErr)
	}
	if _, urlErr := d.BaseURL("nbp"); !errors.Is(urlErr, kube.ErrNoAddress) {
		t.Errorf("BaseURL of an instance without a Service = %v, want ErrNoAddress", urlErr)
	}
	checkWatch(t, d, client)
	checkDeclarations(t, d)
}

// deployed returns u with manifest as its running version's manifest.
func deployed(t *testing.T, u *unstructured.Unstructured, manifest map[string]any) *unstructured.Unstructured {
	t.Helper()
	if err := unstructured.SetNestedField(u.Object, manifest, "status", "deployed", "manifest"); err != nil {
		t.Fatalf("SetNestedField: %v", err)
	}
	return u
}

// checkDeclarations checks that ibkr-main declares cross-check prices
// only, and that an instance with no Plugin declares nothing (D-112).
func checkDeclarations(t *testing.T, d *kube.Discovery) {
	t.Helper()
	if decl, err := d.Declarations(t.Context(), "ibkr-main"); err != nil || !decl.CrossCheckPrices || decl.StatementFiles {
		t.Errorf("Declarations(ibkr-main) = %+v, %v; want cross-check prices only", decl, err)
	}
	if decl, err := d.Declarations(t.Context(), "absent"); err != nil || !cmp.Equal(decl, ingest.Declarations{}) {
		t.Errorf("Declarations of no Plugin = %+v, %v; want none", decl, err)
	}
}

// TestDeployedDeclarations checks that the declarations come from the
// running version's manifest, status.deployed.manifest, that a market-data
// connector is one only when status.effective says the grant approves it
// (D-123), not on its manifest's word alone, and that anything else
// declares nothing (D-112, D-109).
func TestDeployedDeclarations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		manifest map[string]any
		// granted are fields of status.effective, such as marketData.
		granted map[string]any
		want    ingest.Declarations
	}{
		{
			name: "bond terms and index levels approved (D-179)", manifest: map[string]any{"bondTerms": true, "indexLevels": true},
			granted: map[string]any{"bondTerms": true, "indexLevels": true}, want: ingest.Declarations{BondTerms: true, IndexLevels: true},
		},
		{
			name: "index readings approved (D-186)", manifest: map[string]any{"indexReadings": true},
			granted: map[string]any{"indexReadings": true}, want: ingest.Declarations{IndexReadings: true},
		},
		{name: "index readings declared, not approved", manifest: map[string]any{"indexReadings": true}},
		{name: "bond terms declared, not approved", manifest: map[string]any{"bondTerms": true, "indexLevels": true}, granted: map[string]any{"indexLevels": true}, want: ingest.Declarations{IndexLevels: true}},
		{name: "market data approved", manifest: map[string]any{"marketData": true}, granted: map[string]any{"marketData": true}, want: ingest.Declarations{MarketData: true}},
		{
			name: "what fiefs may trade approved", manifest: map[string]any{"marketData": true, "fiefInstruments": true},
			granted: map[string]any{"marketData": true, "fiefInstruments": true}, want: ingest.Declarations{MarketData: true, FiefInstruments: true},
		},
		{
			name: "what fiefs may trade not approved", manifest: map[string]any{"marketData": true, "fiefInstruments": true},
			granted: map[string]any{"marketData": true}, want: ingest.Declarations{MarketData: true},
		},
		{name: "market data declared, not approved", manifest: map[string]any{"marketData": true}},
		{name: "market data not a boolean", manifest: map[string]any{"marketData": true}, granted: map[string]any{"marketData": "true"}},
		{name: "both declared", manifest: map[string]any{"crossCheckPrices": true, "statementFiles": true}, want: ingest.Declarations{CrossCheckPrices: true, StatementFiles: true}},
		{name: "statement files only", manifest: map[string]any{"statementFiles": true}, want: ingest.Declarations{StatementFiles: true}},
		{name: "not a boolean", manifest: map[string]any{"crossCheckPrices": "yes"}},
		{
			name: "institutions declared and approved (D-185)", manifest: map[string]any{"institutions": []any{"ibkr", "ibkr-ie"}},
			granted: map[string]any{"institutions": []any{"ibkr", "ibkr-ie"}},
			want:    ingest.Declarations{Institutions: []ingest.InstitutionID{"ibkr", "ibkr-ie"}},
		},
		{
			name: "institutions declared, one approved", manifest: map[string]any{"institutions": []any{"ibkr", "ibkr-ie"}},
			granted: map[string]any{"institutions": []any{"ibkr"}}, want: ingest.Declarations{Institutions: []ingest.InstitutionID{"ibkr"}},
		},
		{
			name:     "the treasury bond registry's earlier ID, as a plugin not yet upgraded declares it",
			manifest: map[string]any{"institutions": []any{"treasury-bonds"}}, granted: map[string]any{"institutions": []any{"treasury-bonds"}},
			want: ingest.Declarations{Institutions: []ingest.InstitutionID{"pl-treasury-bonds"}},
		},
		{name: "institutions declared, none approved", manifest: map[string]any{"institutions": []any{"ibkr"}}},
		{name: "institutions not strings", manifest: map[string]any{"institutions": []any{"ibkr"}}, granted: map[string]any{"institutions": []any{int64(1)}}},
		{name: "nothing running"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u := plugin("ibkr-main", true, "connector")
			if tt.manifest != nil {
				u = deployed(t, u, tt.manifest)
			}
			for field, v := range tt.granted {
				if err := unstructured.SetNestedField(u.Object, v, "status", "effective", field); err != nil {
					t.Fatalf("setting status.effective.%s: %v", field, err)
				}
			}
			if diff := cmp.Diff(tt.want, kube.DeployedDeclarations(u)); diff != "" {
				t.Errorf("DeployedDeclarations() (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDeclarationsWhileAnotherImageStarts checks that a connector keeps what it declared while
// the operator starts another image of it, though none runs, and that what ran last declares
// nothing once nothing starts, or once the new version runs.
func TestDeclarationsWhileAnotherImageStarts(t *testing.T) {
	t.Parallel()
	declares := map[string]any{"manifest": map[string]any{"crossCheckPrices": true, "statementFiles": true}}
	effective := map[string]any{"capabilities": []any{"connector"}, "institutions": []any{"ibkr"}}
	ibkr := []ingest.InstitutionID{"ibkr"}
	for name, tt := range map[string]struct {
		status map[string]any
		want   ingest.Declarations
	}{
		"another image starts": {
			map[string]any{"lastDeployed": declares, "effective": effective},
			ingest.Declarations{CrossCheckPrices: true, StatementFiles: true, Institutions: ibkr},
		},
		"an outage stopped it": {map[string]any{"lastDeployed": declares}, ingest.Declarations{}},
		"the new version runs": {
			map[string]any{"lastDeployed": declares, "deployed": map[string]any{"image": "registry.invalid/broker:2"}, "effective": effective},
			ingest.Declarations{Runs: true, Institutions: ibkr},
		},
		"the first version starts": {map[string]any{"effective": effective}, ingest.Declarations{Institutions: ibkr}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := plugin("ibkr-main", false, "connector")
			u.Object["status"] = tt.status
			if diff := cmp.Diff(tt.want, kube.DeployedDeclarations(u)); diff != "" {
				t.Errorf("DeployedDeclarations() (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDeployedDeclarationsOrigin checks where a market-data connector's running image is
// said to come from: the signer only while the signature in the status is that image's.
func TestDeployedDeclarationsOrigin(t *testing.T) {
	t.Parallel()
	const digest = "@sha256:0000000000000000000000000000000000000000000000000000000000000000"
	for _, tt := range []struct {
		name, runs, requested string
		brokers               bool
		repository, signer    string
	}{
		{name: "by digest", runs: "registry.invalid/prices" + digest, repository: "registry.invalid/prices", signer: "OpenFiefCI/ci"},
		{name: "with a tag and a port", runs: "registry.invalid:5000/of/prices:1.2" + digest, repository: "registry.invalid:5000/of/prices", signer: "OpenFiefCI/ci"},
		{name: "a port and no tag", runs: "registry.invalid:5000/prices", repository: "registry.invalid:5000/prices", signer: "OpenFiefCI/ci"},
		{name: "an upgrade waits", runs: "registry.invalid/prices:1", requested: "registry.invalid/prices:2", repository: "registry.invalid/prices"},
		{name: "not a market-data connector", runs: "registry.invalid/broker:1", brokers: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.requested == "" {
				tt.requested = tt.runs
			}
			u := plugin("prices", true, "connector")
			for _, f := range []struct {
				value  any
				fields []string
			}{
				{value: tt.requested, fields: []string{"spec", "image"}},
				{value: tt.runs, fields: []string{"status", "deployed", "image"}},
				{value: "OpenFiefCI", fields: []string{"status", "signature", "signerKind"}},
				{value: "ci", fields: []string{"status", "signature", "signer"}},
				{value: !tt.brokers, fields: []string{"status", "effective", "marketData"}},
			} {
				if err := unstructured.SetNestedField(u.Object, f.value, f.fields...); err != nil {
					t.Fatalf("setting %v: %v", f.fields, err)
				}
			}
			if d := kube.DeployedDeclarations(u); !d.Runs || d.Repository != tt.repository || d.Signer != tt.signer {
				t.Errorf("runs %t from %q by %q, want it to run from %q by %q", d.Runs, d.Repository, d.Signer, tt.repository, tt.signer)
			}
		})
	}
}

// checkWatch creates nbp's Service, as the operator would, and checks that
// the watch picks it up.
func checkWatch(t *testing.T, d *kube.Discovery, client *fake.Clientset) {
	t.Helper()
	ctx := t.Context()
	if _, err := client.CoreV1().Services("openfief").Create(ctx, service("nbp", "192.0.2.13"), metav1.CreateOptions{}); err != nil {
		t.Fatalf("creating a Service: %v", err)
	}
	var got []string
	err := wait.PollUntilContextTimeout(ctx, time.Millisecond, 10*time.Second, true, func(ctx context.Context) (bool, error) {
		var listErr error
		got, listErr = d.ConnectorInstances(ctx)
		if listErr != nil {
			return false, fmt.Errorf("listing: %w", listErr)
		}
		return len(got) == 2, nil
	})
	if err != nil {
		t.Fatalf("waiting for nbp: %v (instances %v)", err, got)
	}
	if diff := cmp.Diff([]string{"ibkr-main", "nbp"}, got); diff != "" {
		t.Errorf("instances after the Service appeared (-want +got):\n%s", diff)
	}
}

func TestServiceAddress(t *testing.T) {
	t.Parallel()
	headless := service("a", corev1.ClusterIPNone)
	otherPort := service("a", "192.0.2.10")
	otherPort.Spec.Ports[0].Name = "metrics"
	v6 := service("a", "2001:db8::10")
	tests := []struct {
		name   string
		svc    *corev1.Service
		want   string
		wantOK bool
	}{
		{name: "IPv4", svc: service("a", "192.0.2.10"), want: "192.0.2.10:8080", wantOK: true},
		{name: "IPv6", svc: v6, want: "[2001:db8::10]:8080", wantOK: true},
		{name: "no ClusterIP", svc: service("a", "")},
		{name: "headless", svc: headless},
		{name: "no connect port", svc: otherPort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := kube.ServiceAddress(tt.svc)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ServiceAddress = %q, %v; want %q, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// TestOperatorContract checks that the names Discovery relies on are the
// operator's.
func TestOperatorContract(t *testing.T) {
	t.Parallel()
	if kube.LabelPlugin != operator.LabelPlugin || kube.PortName != operator.PortName {
		t.Errorf("label %q and port %q, operator's %q and %q", kube.LabelPlugin, kube.PortName, operator.LabelPlugin, operator.PortName)
	}
}
