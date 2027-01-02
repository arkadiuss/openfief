package operator_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/app"
	"github.com/arkadiuss/openfief/internal/plugins/kube"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// The field managers the handover tests write as: a Git controller, and the
// CLI of an earlier release, whose writes Kubernetes names after its binary.
const (
	gitController = "kustomize-controller"
	oldCLI        = "openfief-2026.11.0-alpha.4-linux-amd64"
	apiA, apiB    = "a.example.com:443", "b.example.com:443"
)

// handedPlugin is a synthetic install of a connector that asks to reach
// egress.
func handedPlugin(name string, egress ...string) (plugins.Plugin, plugins.Grant) {
	hosts := make([]plugins.EgressHost, 0, len(egress))
	for _, e := range egress {
		hosts = append(hosts, plugins.EgressHost{Host: strings.TrimSuffix(e, ":443"), Port: 443})
	}
	p := plugins.Plugin{
		Name: name, Image: imageA, Config: []byte(`{"interval":"1h"}`),
		Manifest: plugins.Manifest{
			Capabilities: []plugins.Capability{plugins.CapabilityConnector}, Egress: hosts,
			Secrets: []plugins.SecretMount{{Role: "token", MountPath: "/etc/openfief/token"}},
		},
	}
	g := plugins.Grant{Plugin: name, Permissions: plugins.Permissions{
		Capabilities: p.Manifest.Capabilities, Egress: hosts, Secrets: []string{name + "--token"},
	}}
	return p, g
}

// gitApplies applies what --export writes for p and g, as a Git controller
// with server-side apply does.
func gitApplies(t *testing.T, tc *testCluster, p *plugins.Plugin, g *plugins.Grant) {
	t.Helper()
	doc, err := kube.ResourcesYAML(p, g)
	if err != nil {
		t.Fatalf("yaml: %v", err)
	}
	for part := range strings.SplitSeq(string(doc), "---\n") {
		if strings.TrimSpace(part) != "" {
			apply(t, tc, part)
		}
	}
}

func apply(t *testing.T, tc *testCluster, doc string) {
	t.Helper()
	applyAs(t, tc, gitController, doc)
}

func applyAs(t *testing.T, tc *testCluster, manager, doc string) {
	t.Helper()
	u := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(doc), &u.Object); err != nil {
		t.Fatalf("parse: %v", err)
	}
	err := tc.client.Apply(t.Context(), client.ApplyConfigurationFromUnstructured(u), client.FieldOwner(manager), client.ForceOwnership)
	if err != nil {
		t.Fatalf("apply %s: %v", u.GetKind(), err)
	}
}

// cliStore is the CLI's store, whose client's writes Kubernetes names after
// binary.
func cliStore(t *testing.T, tc *testCluster, binary string) *kube.Instances {
	t.Helper()
	cfg := *tc.cfg.Config
	cfg.UserAgent = binary + "/v0 (linux/amd64)"
	c, err := client.New(&cfg, client.Options{Scheme: tc.scheme})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	return &kube.Instances{Client: c}
}

func (tc *testCluster) resources(t *testing.T, name string) (v1alpha1.Plugin, v1alpha1.PluginGrant) {
	t.Helper()
	var p v1alpha1.Plugin
	var g v1alpha1.PluginGrant
	key := types.NamespacedName{Namespace: "openfief", Name: name}
	if err := errors.Join(tc.client.Get(t.Context(), key, &p), tc.client.Get(t.Context(), key, &g)); err != nil {
		t.Fatalf("get %s: %v", name, err)
	}
	return p, g
}

// handover does what `openfief plugin handover` does once confirmed.
func handover(t *testing.T, store *kube.Instances, name string) app.Ownership {
	t.Helper()
	own, err := store.Ownership(t.Context(), name)
	if err != nil {
		t.Fatalf("ownership: %v", err)
	}
	if err := app.CheckHandover(&own); err != nil {
		t.Fatalf("check: %v", err)
	}
	if err := store.Release(t.Context(), name, &own); err != nil {
		t.Fatalf("release: %v", err)
	}
	return own
}

func removed(own *app.Ownership) []string {
	out := make([]string, 0, len(own.Removes))
	for _, f := range own.Removes {
		out = append(out, strings.TrimSpace(f.Resource+" "+strings.Join(f.Path, ".")+" "+f.Value))
	}
	return out
}

// TestHandover checks D-308 item 4 on a real API server.
func TestHandover(t *testing.T) {
	t.Parallel()
	tc := startCluster(t)
	t.Run("a permission deleted in Git goes, before the handover and after it", func(t *testing.T) {
		t.Parallel()
		testHandoverRemoves(t, tc)
	})
	t.Run("nothing differs: nothing changes and nothing restarts", func(t *testing.T) {
		t.Parallel()
		testHandoverSame(t, tc)
	})
	t.Run("Git must have applied both, and hold every required field", func(t *testing.T) {
		t.Parallel()
		testHandoverRefused(t, tc)
	})
	t.Run("what kubectl wrote stays, and an in-cluster service's access goes", func(t *testing.T) {
		t.Parallel()
		testHandoverService(t, tc)
	})
}

func testHandoverRemoves(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	p, g := handedPlugin("handed", apiA, apiB)
	g.Permissions.Institutions = []string{"synthetic-broker"}
	old := cliStore(t, tc, oldCLI).Client
	plugin, grant := kube.Resources(&p, &g)
	create(ctx, t, old, plugin)
	create(ctx, t, old, grant)
	// Git never had the second host, nor the institution.
	gitP, gitG := handedPlugin("handed", apiA)
	gitApplies(t, tc, &gitP, &gitG)
	if _, got := tc.resources(t, "handed"); !slices.Equal(got.Spec.Egress, []string{apiA, apiB}) || got.Spec.Institutions == nil {
		t.Fatalf("before the handover the grant is %+v, want what the CLI wrote kept", got.Spec)
	}
	store := cliStore(t, tc, "openfief")
	own := handover(t, store, "handed")
	want := []string{
		"PluginGrant egress " + apiB, "PluginGrant institutions synthetic-broker",
		"Plugin manifest.egress " + apiB,
	}
	if got := removed(&own); !slices.Equal(got, want) {
		t.Errorf("removes %q, want %q", got, want)
	}
	checkHanded(t, tc, store)
}

// checkHanded checks the handed instance right after the handover, and after
// Git drops a further host.
func checkHanded(t *testing.T, tc *testCluster, store *kube.Instances) {
	t.Helper()
	gotP, gotG := tc.resources(t, "handed")
	if !slices.Equal(gotG.Spec.Egress, []string{apiA}) || gotG.Spec.Institutions != nil || !slices.Equal(gotP.Spec.Manifest.Egress, []string{apiA}) {
		t.Errorf("after: grant %+v, plugin egress %v", gotG.Spec, gotP.Spec.Manifest.Egress)
	}
	if gotP.Spec.Image != imageA || gotP.Spec.Config == nil || len(gotP.Spec.Manifest.Secrets) != 1 || len(gotG.Spec.Secrets) != 1 {
		t.Errorf("after: %+v lost what Git applies", gotP.Spec)
	}
	checkDropped(t, tc, store)
}

// checkDropped checks that a host Git drops after the handover goes with
// that apply, and that the CLI holds nothing by then.
func checkDropped(t *testing.T, tc *testCluster, store *kube.Instances) {
	t.Helper()
	laterP, laterG := handedPlugin("handed")
	gitApplies(t, tc, &laterP, &laterG)
	if gotP, gotG := tc.resources(t, "handed"); len(gotG.Spec.Egress) != 0 || len(gotP.Spec.Manifest.Egress) != 0 {
		t.Errorf("after Git dropped the host: grant %v, plugin %v", gotG.Spec.Egress, gotP.Spec.Manifest.Egress)
	}
	again, err := store.Ownership(t.Context(), "handed")
	if err != nil || again.CLI {
		t.Errorf("ownership afterwards: %+v, %v; want the CLI holding nothing", again, err)
	}
}

func testHandoverSame(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	p, g := handedPlugin("same", apiA, apiB)
	store := cliStore(t, tc, "openfief")
	if err := store.Create(ctx, &p, &g); err != nil {
		t.Fatalf("install: %v", err)
	}
	gitApplies(t, tc, &p, &g)
	r := tc.reconciler(signedImages{imageA})
	tc.reconcile(ctx, t, r, "same")
	key := types.NamespacedName{Namespace: "openfief", Name: "plugin-same"}
	var before, after appsv1.Deployment
	if err := tc.client.Get(ctx, key, &before); err != nil {
		t.Fatalf("deployment: %v", err)
	}
	wasP, wasG := tc.resources(t, "same")
	own := handover(t, store, "same")
	if len(own.Removes) != 0 || !own.CLI {
		t.Errorf("ownership %+v, want the CLI holding only what Git applies", own)
	}
	tc.reconcile(ctx, t, r, "same")
	isP, isG := tc.resources(t, "same")
	if err := tc.client.Get(ctx, key, &after); err != nil {
		t.Fatalf("deployment: %v", err)
	}
	if isP.Generation != wasP.Generation || isG.Generation != wasG.Generation || after.Generation != before.Generation {
		t.Errorf("generations %d, %d, %d; were %d, %d, %d",
			isP.Generation, isG.Generation, after.Generation, wasP.Generation, wasG.Generation, before.Generation)
	}
	less, lessG := handedPlugin("same", apiA)
	gitApplies(t, tc, &less, &lessG)
	if _, got := tc.resources(t, "same"); !slices.Equal(got.Spec.Egress, []string{apiA}) {
		t.Errorf("after Git dropped a host the grant holds %v", got.Spec.Egress)
	}
}

func testHandoverRefused(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	p, g := handedPlugin("partial", apiA)
	store := cliStore(t, tc, "openfief")
	if err := store.Create(ctx, &p, &g); err != nil {
		t.Fatalf("install: %v", err)
	}
	check := func(want error, in ...string) {
		own, err := store.Ownership(ctx, "partial")
		if err != nil {
			t.Fatalf("ownership: %v", err)
		}
		got := app.CheckHandover(&own)
		if !errors.Is(got, want) {
			t.Errorf("check: %v, want %v", got, want)
		}
		for _, s := range in {
			if !strings.Contains(got.Error(), s) {
				t.Errorf("check: %v, without %q", got, s)
			}
		}
		if err := store.Release(ctx, "partial", &own); !errors.Is(err, want) {
			t.Errorf("release: %v, want %v", err, want)
		}
	}
	check(app.ErrNotInGit, "not the Plugin nor the PluginGrant")
	const head = "apiVersion: openfief.io/v1alpha1\nmetadata: {name: partial, namespace: openfief}\n"
	// kubectl applying a file by hand is not Git.
	applyAs(t, tc, "kubectl", head+"kind: Plugin\nspec: {config: {interval: 1h}}\n")
	applyAs(t, tc, "kubectl", head+"kind: PluginGrant\nspec: {capabilities: [connector]}\n")
	check(app.ErrNotInGit, "not the Plugin nor the PluginGrant")
	apply(t, tc, head+"kind: Plugin\nspec: {config: {interval: 1h}}\n")
	check(app.ErrNotInGit, "not the PluginGrant")
	apply(t, tc, head+"kind: PluginGrant\nspec: {capabilities: [connector]}\n")
	check(app.ErrRequiredByCLI, "spec.image", "spec.manifest.capabilities")
	apply(t, tc, head+"kind: Plugin\nspec:\n  image: "+imageA+"\n  manifest:\n    capabilities: [connector]\n"+
		"    secrets: [{role: token}]\n")
	check(app.ErrRequiredByCLI, "spec.manifest.secrets.mountPath")
	if _, got := tc.resources(t, "partial"); !slices.Equal(got.Spec.Egress, []string{apiA}) {
		t.Errorf("a refused handover changed the grant: %v", got.Spec.Egress)
	}
}

func testHandoverService(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	p, g := handedPlugin("svc", apiA)
	cs := plugins.ClusterService{Namespace: "default", Service: "synthetic", Port: 80}
	p.ClusterService, g.Permissions.ClusterServices = &cs, []plugins.ClusterService{cs}
	store := cliStore(t, tc, "openfief")
	if err := store.Create(ctx, &p, &g); err != nil {
		t.Fatalf("install: %v", err)
	}
	gitP, gitG := handedPlugin("svc", apiA)
	gitApplies(t, tc, &gitP, &gitG)
	// An edit by hand adds a host Git doesn't have.
	_, edited := tc.resources(t, "svc")
	edited.Spec.Egress = append(edited.Spec.Egress, apiB)
	if err := tc.client.Update(ctx, &edited, client.FieldOwner("kubectl-edit")); err != nil {
		t.Fatalf("edit: %v", err)
	}
	stale, err := store.Ownership(ctx, "svc")
	if err != nil {
		t.Fatalf("ownership: %v", err)
	}
	stale.Removes = stale.Removes[:1]
	if err := store.Release(ctx, "svc", &stale); !errors.Is(err, app.ErrOwnershipChanged) {
		t.Errorf("release of what wasn't shown: %v", err)
	}
	own := handover(t, store, "svc")
	if len(own.Stays) != 1 || own.Stays[0].Value != apiB || !slices.Equal(own.Stays[0].Managers, []string{"kubectl-edit"}) {
		t.Errorf("stays %+v, want the host added by hand", own.Stays)
	}
	if !slices.Contains(removed(&own), "PluginGrant clusterServices default/synthetic:80") {
		t.Errorf("removes %q, without the in-cluster service", removed(&own))
	}
	checkServiceGone(t, tc)
}

// checkServiceGone checks that the svc instance lost its in-cluster service
// and the operator's access to it, and kept the host added by hand.
func checkServiceGone(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	gotP, gotG := tc.resources(t, "svc")
	if gotP.Spec.ClusterService != nil || len(gotG.Spec.ClusterServices) != 0 || !slices.Equal(gotG.Spec.Egress, []string{apiA, apiB}) {
		t.Errorf("after: plugin %+v, grant %+v", gotP.Spec.ClusterService, gotG.Spec)
	}
	key := types.NamespacedName{Namespace: "default", Name: kube.ServiceAccessName("svc")}
	for _, obj := range []client.Object{&rbacv1.Role{}, &rbacv1.RoleBinding{}} {
		if err := tc.client.Get(ctx, key, obj); !apierrors.IsNotFound(err) {
			t.Errorf("%T: %v, want it deleted", obj, err)
		}
	}
}
