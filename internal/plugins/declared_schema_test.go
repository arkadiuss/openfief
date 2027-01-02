package plugins_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/plugins"
)

// TestDecideDeclaredSchema checks that a declared manifest may leave the
// signed config schema out, and that one it holds must be the signed one
// (D-42, D-308).
func TestDecideDeclaredSchema(t *testing.T) {
	t.Parallel()
	policy, err := plugins.NewTrustPolicy(plugins.Catalog{}, nil)
	if err != nil {
		t.Fatalf("policy: %v", err)
	}
	manifest := func(schema string) plugins.Manifest {
		return plugins.Manifest{Capabilities: []plugins.Capability{plugins.CapabilityView}, ConfigSchema: []byte(schema)}
	}
	tests := []struct {
		name, signed, declared string
		want                   error
	}{
		{name: "left out", signed: `{"type":"object"}`},
		{name: "repeated", signed: `{"type":"object"}`, declared: `{ "type": "object" }`},
		{name: "differs", signed: `{"type":"object"}`, declared: `{"type":"array"}`, want: plugins.ErrManifestMismatch},
		{name: "empty in place of the signed one", signed: `{"type":"object"}`, declared: `{}`, want: plugins.ErrManifestMismatch},
		{name: "one the label has none of", declared: `{}`, want: plugins.ErrManifestMismatch},
	}
	for _, tt := range tests {
		img := plugins.SignedImage{Signatures: []plugins.SignerIdentity{plugins.OpenFiefCI().Identity}, Manifest: manifest(tt.signed)}
		declared := manifest(tt.declared)
		if _, err := policy.Decide(&img, &declared); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.want)
		}
	}
}
