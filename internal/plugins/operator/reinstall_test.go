package operator_test

import (
	"context"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// testInstalledAgain deletes a plugin and installs another of its name before anything of the
// first is collected, which envtest never does: the second takes over neither the ServiceAccount
// nor the Deployment, so no token of the first passes any more. While the first's
// ServiceAccount can't go yet, the second doesn't run. Reconciled again, it keeps its own.
func testInstalledAgain(t *testing.T, tc *testCluster, r *operator.PluginReconciler) {
	t.Helper()
	ctx, name := t.Context(), "again"
	create(ctx, t, tc.client, sampleGrant(name))
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	tc.reconcile(ctx, t, r, name)
	first := tc.identityOf(ctx, t, name)
	// Another one than below: the API server remembers what it answered for ten seconds.
	token := tc.tokenOf(ctx, t, name)
	if !tc.accepts(ctx, t, tc.tokenOf(ctx, t, name)) {
		t.Fatal("the first install's token is refused while it is installed")
	}
	tc.holds(ctx, t, name, "openfief.io/test")
	if err := tc.client.Delete(ctx, samplePlugin(name, imageA)); err != nil {
		t.Fatalf("delete the first install: %v", err)
	}
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	for range 2 {
		if _, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "openfief", Name: name}}); err == nil {
			t.Error("the second install runs while the first's ServiceAccount is still there")
		}
	}
	if s := tc.state(ctx, t, name); s.DeployedImage != "" {
		t.Errorf("the status says that %s runs", s.DeployedImage)
	}
	tc.holds(ctx, t, name)
	tc.reconcile(ctx, t, r, name)
	second := tc.identityOf(ctx, t, name)
	if first.account == second.account || first.deployment == second.deployment {
		t.Errorf("the second install took over what the first left: %+v, then %+v", first, second)
	}
	if tc.accepts(ctx, t, token) {
		t.Error("the first install's token passes as the second's")
	}
	tc.reconcile(ctx, t, r, name)
	if got := tc.identityOf(ctx, t, name); got != second {
		t.Errorf("another reconcile replaced %+v with %+v", second, got)
	}
}

// testNameTaken installs a plugin whose name a ServiceAccount and a Deployment that the operator
// didn't make have already: both stay as they are, nothing of the plugin runs, the status names
// the object, and the plugin starts once they are gone.
func testNameTaken(t *testing.T, tc *testCluster, r *operator.PluginReconciler) {
	t.Helper()
	ctx, name := t.Context(), "taken"
	om := metav1.ObjectMeta{Name: "plugin-" + name, Namespace: "openfief"}
	sa := &corev1.ServiceAccount{ObjectMeta: om, ImagePullSecrets: []corev1.LocalObjectReference{{Name: "by-hand"}}}
	d := foreignDeployment(name)
	create(ctx, t, tc.client, sa)
	create(ctx, t, tc.client, d)
	before := tc.identityOf(ctx, t, name)
	create(ctx, t, tc.client, sampleGrant(name))
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	tc.blocked(ctx, t, r, name, "Deployment openfief/plugin-taken")
	if now := tc.identityOf(ctx, t, name); now != before {
		t.Errorf("the objects are %+v now, and were %+v", now, before)
	}
	if err := tc.client.Delete(ctx, d); err != nil {
		t.Fatal(err)
	}
	tc.blocked(ctx, t, r, name, "ServiceAccount openfief/plugin-taken")
	if err := tc.client.Delete(ctx, sa); err != nil {
		t.Fatal(err)
	}
	tc.reconcile(ctx, t, r, name)
	if s := tc.state(ctx, t, name); s.DeployedImage != imageA {
		t.Errorf("once nothing is in the way %q runs, want %s", s.DeployedImage, imageA)
	}
}

// foreignDeployment is a Deployment of the plugin's name that the operator didn't make.
func foreignDeployment(name string) *appsv1.Deployment {
	labels := map[string]string{"app": "elsewhere", "app.kubernetes.io/managed-by": "openfief-operator"}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "plugin-" + name, Namespace: "openfief", Labels: labels},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "main", Image: "registry.example/elsewhere:1"}}},
			},
		},
	}
}

// blocked reconciles the plugin and checks that nothing of it runs, since the object is in the
// way, and that it is tried again.
func (tc *testCluster) blocked(ctx context.Context, t *testing.T, r *operator.PluginReconciler, name, inTheWay string) {
	t.Helper()
	got, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "openfief", Name: name}})
	if err != nil || got.RequeueAfter == 0 {
		t.Fatalf("reconcile = %+v, %v; want it tried again later", got, err)
	}
	var p v1alpha1.Plugin
	if err := tc.client.Get(ctx, client.ObjectKey{Namespace: "openfief", Name: name}, &p); err != nil {
		t.Fatal(err)
	}
	ready := meta.FindStatusCondition(p.Status.Conditions, v1alpha1.ConditionReady)
	if ready == nil || ready.Reason != operator.ReasonNameTaken || !strings.Contains(ready.Message, inTheWay) || p.Status.Deployed != nil {
		t.Errorf("the status says %+v and that %v runs, want %s in the way", ready, p.Status.Deployed, inTheWay)
	}
}

// installed are the UIDs of what gives a plugin its identity.
type installed struct{ account, deployment types.UID }

// identityOf returns the UIDs of the plugin's ServiceAccount and Deployment.
func (tc *testCluster) identityOf(ctx context.Context, t *testing.T, name string) installed {
	t.Helper()
	key := types.NamespacedName{Namespace: "openfief", Name: "plugin-" + name}
	var (
		sa corev1.ServiceAccount
		d  appsv1.Deployment
	)
	if err := tc.client.Get(ctx, key, &sa); err != nil {
		t.Fatalf("get the ServiceAccount: %v", err)
	}
	if err := tc.client.Get(ctx, key, &d); err != nil {
		t.Fatalf("get the Deployment: %v", err)
	}
	return installed{account: sa.UID, deployment: d.UID}
}

// holds sets the finalizers of the plugin's ServiceAccount.
func (tc *testCluster) holds(ctx context.Context, t *testing.T, name string, finalizers ...string) {
	t.Helper()
	var sa corev1.ServiceAccount
	if err := tc.client.Get(ctx, types.NamespacedName{Namespace: "openfief", Name: "plugin-" + name}, &sa); err != nil {
		t.Fatalf("get the ServiceAccount: %v", err)
	}
	before := sa.DeepCopy()
	sa.Finalizers = finalizers
	if err := tc.client.Patch(ctx, &sa, client.MergeFrom(before)); err != nil {
		t.Fatalf("set the ServiceAccount's finalizers: %v", err)
	}
}

// tokenOf requests a token of the plugin's ServiceAccount.
func (tc *testCluster) tokenOf(ctx context.Context, t *testing.T, name string) string {
	t.Helper()
	req := &authenticationv1.TokenRequest{Spec: authenticationv1.TokenRequestSpec{Audiences: []string{"openfief-core"}}}
	sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Name: "plugin-" + name, Namespace: "openfief"}}
	if err := tc.client.SubResource("token").Create(ctx, sa, req); err != nil {
		t.Fatalf("request a token: %v", err)
	}
	return req.Status.Token
}

// accepts says whether the API server vouches for the token.
func (tc *testCluster) accepts(ctx context.Context, t *testing.T, token string) bool {
	t.Helper()
	review := &authenticationv1.TokenReview{Spec: authenticationv1.TokenReviewSpec{Token: token, Audiences: []string{"openfief-core"}}}
	if err := tc.client.Create(ctx, review); err != nil {
		t.Fatalf("review a token: %v", err)
	}
	return review.Status.Authenticated
}
