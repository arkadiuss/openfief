package main

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
)

// TestManifest checks that manifest.json, which the image carries as its signed label
// (D-42), asks for the agent capability and nothing else (D-240), and that its schema
// allows exactly the scripts there are and no other field. internal/plugins checks what
// a manifest may ask for.
func TestManifest(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("manifest.json")
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var fields map[string]json.RawMessage
	var m struct {
		Capabilities []string `json:"capabilities"`
		ConfigSchema struct {
			Properties struct {
				Script struct {
					Enum []script.Name `json:"enum"`
				} `json:"script"`
			} `json:"properties"`
			Required             []string `json:"required"`
			AdditionalProperties *bool    `json:"additionalProperties"`
		} `json:"configSchema"`
	}
	if err := errors.Join(json.Unmarshal(data, &fields), json.Unmarshal(data, &m)); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if len(fields) != 2 || !cmp.Equal(m.Capabilities, []string{"agent"}) {
		t.Errorf("the manifest has %d fields and capabilities %v, want agent and a config schema alone", len(fields), m.Capabilities)
	}
	if diff := cmp.Diff(script.Names(), m.ConfigSchema.Properties.Script.Enum); diff != "" {
		t.Errorf("the schema's scripts (-there are +schema):\n%s", diff)
	}
	if !cmp.Equal(m.ConfigSchema.Required, []string{"script"}) || m.ConfigSchema.AdditionalProperties == nil || *m.ConfigSchema.AdditionalProperties {
		t.Error("the schema should need a script and allow no other field")
	}
}

// TestParseConfig checks what the config takes.
func TestParseConfig(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		raw  string
		want error
	}{
		"each part":            {`{"script":"refusals","lowTurnoverIsin":"XX0000000002","unlisted":{"isin":"XX0000000009","symbol":"SYN9","limitPrice":"20.50"}}`, nil},
		"a script alone":       {`{"script":"trade"}`, nil},
		"no script":            {`{}`, errBadScript},
		"another script":       {`{"script":"Trade"}`, errBadScript},
		"no price":             {`{"script":"refusals","unlisted":{"isin":"XX0000000009","symbol":"SYN9"}}`, errBadUnlisted},
		"no symbol":            {`{"script":"refusals","unlisted":{"isin":"XX0000000009","limitPrice":"1"}}`, errBadUnlisted},
		"a price with a comma": {`{"script":"refusals","unlisted":{"isin":"XX0000000009","symbol":"SYN9","limitPrice":"1,5"}}`, errBadUnlisted},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var raw rawConfig
			if err := json.Unmarshal([]byte(tt.raw), &raw); err != nil {
				t.Fatal(err)
			}
			cfg, err := raw.parse()
			if !errors.Is(err, tt.want) {
				t.Fatalf("parse = %v, want %v", err, tt.want)
			}
			if err == nil && (string(cfg.Script) != raw.Script || cfg.LowTurnoverISIN != raw.LowTurnoverISIN || (cfg.Unlisted == nil) != (raw.Unlisted == nil)) {
				t.Errorf("parse = %+v of %s", cfg, tt.raw)
			}
		})
	}
}
