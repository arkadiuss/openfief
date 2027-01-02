package operator_test

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// testSignedSchema checks that the operator reads the config schema from the
// image's signed manifest (D-308): a Plugin that repeats it, as every one
// installed before does, runs as it did; one that leaves it out runs too, and
// removing the copy restarts nothing; a config the signed schema rejects and
// a copy that differs are refused.
func testSignedSchema(t *testing.T, tc *testCluster) {
	t.Helper()
	ctx := t.Context()
	label, err := plugins.ParseManifestLabel(`{"capabilities":["connector"],` +
		`"secrets":[{"role":"token","mountPath":"/etc/openfief/token"}],"configSchema":` + sampleSchema + `}`)
	if err != nil {
		t.Fatalf("label: %v", err)
	}
	src := &fakeSource{images: map[string]plugins.SignedImage{
		imageB: {Image: mustImage(t, imageB), Signatures: []plugins.SignerIdentity{ciSignature()}, Manifest: label},
	}}
	r := tc.reconciler(operator.NewPolicyVerifier(src, testPolicy(t)))
	tests := []struct {
		name, config, schema string
		wantReady            string
		wantSignature        string
	}{
		{name: "schema-copy", schema: sampleSchema, config: `{"interval":"1h"}`, wantReady: operator.ReasonProgressing, wantSignature: operator.ReasonTrustedSigner},
		{name: "schema-none", config: `{"interval":"1h"}`, wantReady: operator.ReasonProgressing, wantSignature: operator.ReasonTrustedSigner},
		{name: "schema-rejects", config: `{"interval":1}`, wantReady: operator.ReasonInvalidConfig, wantSignature: operator.ReasonTrustedSigner},
		{
			name: "schema-differs", schema: `{"type":"object"}`, config: `{"interval":"1h"}`,
			wantReady: operator.ReasonSignatureNotVerified, wantSignature: operator.ReasonManifestMismatch,
		},
	}
	for _, tt := range tests {
		p := samplePlugin(tt.name, imageB)
		p.Spec.Config = &runtime.RawExtension{Raw: []byte(tt.config)}
		p.Spec.Manifest.ConfigSchema = nil
		if tt.schema != "" {
			p.Spec.Manifest.ConfigSchema = &runtime.RawExtension{Raw: []byte(tt.schema)}
		}
		create(ctx, t, tc.client, p)
		create(ctx, t, tc.client, sampleGrant(tt.name))
		tc.reconcile(ctx, t, r, tt.name)
		var got v1alpha1.Plugin
		if err := tc.client.Get(ctx, types.NamespacedName{Namespace: "openfief", Name: tt.name}, &got); err != nil {
			t.Fatalf("get: %v", err)
		}
		ready := meta.FindStatusCondition(got.Status.Conditions, v1alpha1.ConditionReady)
		signature := meta.FindStatusCondition(got.Status.Conditions, v1alpha1.ConditionSignatureVerified)
		if ready.Reason != tt.wantReady || signature.Reason != tt.wantSignature {
			t.Errorf("%s: Ready %s, SignatureVerified %s; want %s and %s", tt.name, ready.Reason, signature.Reason, tt.wantReady, tt.wantSignature)
		}
	}
	checkCopyRemoved(t, tc, r, "schema-copy")
}

// checkCopyRemoved removes the schema from a running Plugin: its Deployment
// stays as it is.
func checkCopyRemoved(t *testing.T, tc *testCluster, r *operator.PluginReconciler, name string) {
	t.Helper()
	ctx := t.Context()
	key := types.NamespacedName{Namespace: "openfief", Name: name}
	deployment := types.NamespacedName{Namespace: "openfief", Name: "plugin-" + name}
	var before, after appsv1.Deployment
	var p v1alpha1.Plugin
	if err := tc.client.Get(ctx, deployment, &before); err != nil {
		t.Fatalf("get deployment: %v", err)
	}
	if err := tc.client.Get(ctx, key, &p); err != nil {
		t.Fatalf("get: %v", err)
	}
	p.Spec.Manifest.ConfigSchema = nil
	if err := tc.client.Update(ctx, &p); err != nil {
		t.Fatalf("update: %v", err)
	}
	tc.reconcile(ctx, t, r, name)
	if err := tc.client.Get(ctx, deployment, &after); err != nil {
		t.Fatalf("get deployment: %v", err)
	}
	if after.Generation != before.Generation {
		t.Errorf("removing the schema changed the Deployment: generation %d, then %d", before.Generation, after.Generation)
	}
}
