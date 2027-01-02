package plugins_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/plugins"
)

// Synthetic settings of two versions of a plugin.
const (
	oldSettings = `{"type":"object","properties":{
		"start":{"type":"string"},"gone":{"type":"integer"},
		"mode":{"type":"string","enum":["a","b"]},"size":{"type":"integer","default":10},
		"retention":{"type":"object","properties":{"days":{"type":"integer"}}}},
		"required":["start"]}`
	newSettings = `{"type":"object","properties":{
		"start":{"type":"string"},"region":{"type":"string","default":"eu"},
		"mode":{"type":"string","enum":["a","c"]},"size":{"type":"integer","default":20},
		"retention":{"type":"object","properties":{"days":{"type":"string"}},"required":["days"]}},
		"required":["start","mode"]}`
)

func TestDiffSettings(t *testing.T) {
	t.Parallel()
	required := func(s plugins.Setting) plugins.Setting { s.Required = true; return s }
	var (
		mode   = plugins.Setting{Name: "mode", Type: "one of a, b"}
		mode2  = plugins.Setting{Name: "mode", Type: "one of a, c", Required: true}
		days   = plugins.Setting{Name: "retention.days", Type: "integer"}
		days2  = plugins.Setting{Name: "retention.days", Type: "string", Required: true}
		size   = plugins.Setting{Name: "size", Type: "integer", Default: "10"}
		size2  = plugins.Setting{Name: "size", Type: "integer", Default: "20"}
		listed = plugins.Setting{Name: "models[].id", Type: "string"}
	)
	tests := []struct {
		name, from, to string
		want           plugins.SettingsDiff
	}{
		{name: "the same value", from: oldSettings, to: oldSettings},
		{name: "neither has a schema"},
		{
			name: "added, removed, changed and newly required", from: oldSettings, to: newSettings,
			want: plugins.SettingsDiff{
				Added:         []plugins.Setting{{Name: "region", Type: "string", Default: `"eu"`}},
				Removed:       []plugins.Setting{{Name: "gone", Type: "integer"}},
				Changed:       []plugins.SettingChange{{From: mode, To: mode2}, {From: days, To: days2}, {From: size, To: size2}},
				NewlyRequired: []plugins.Setting{required(mode2), days2},
			},
		},
		{
			name: "a setting inside a list", from: `{}`,
			to:   `{"properties":{"models":{"type":"array","items":{"properties":{"id":{"type":"string"}}}}}}`,
			want: plugins.SettingsDiff{Added: []plugins.Setting{{Name: "models", Type: "array"}, listed}},
		},
		{
			name: "only a limit differs", from: `{"properties":{"a":{"type":"string"}}}`,
			to:   `{"properties":{"a":{"type":"string","maxLength":3}}}`,
			want: plugins.SettingsDiff{Other: true},
		},
	}
	for _, tt := range tests {
		got := plugins.DiffSettings([]byte(tt.from), []byte(tt.to))
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.name, diff)
		}
		if got.IsEmpty() != cmp.Equal(tt.want, plugins.SettingsDiff{}) {
			t.Errorf("%s: IsEmpty() = %v", tt.name, got.IsEmpty())
		}
	}
}

func TestMissingSettings(t *testing.T) {
	t.Parallel()
	const schema = `{"required":["currency"],"properties":{"currency":{},
		"retention":{"required":["days"]},"models":{"items":{"required":["id"]}}}}`
	tests := []struct {
		name, config string
		want         []string
	}{
		{name: "no config", want: []string{"currency"}},
		{name: "all given", config: `{"currency":"PLN"}`},
		{name: "inside what is given", config: `{"retention":{},"models":[{},{}]}`, want: []string{"currency", "models[].id", "retention.days"}},
		{name: "not JSON", config: `{`},
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, plugins.MissingSettings([]byte(schema), []byte(tt.config))); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.name, diff)
		}
	}
}

func TestSecretSettings(t *testing.T) {
	t.Parallel()
	const config = `{"key":"synthetic","nested":{"pass":"synthetic"},"list":["synthetic"],"open":"shown"}`
	tests := []struct {
		name, schema, want string
		found              []string
	}{
		{name: "no schema", want: config},
		{name: "no mark", schema: `{"properties":{"key":{"type":"string"}}}`, want: config},
		{
			name: "writeOnly, a password and a mark on a list's items",
			schema: `{"properties":{"key":{"writeOnly":true},"nested":{"properties":{"pass":{"format":"password"}}},
				"list":{"items":{"x-secret":true}},"open":{"type":"string"}}}`,
			want:  `{"key":"(secret)","list":"(secret)","nested":{"pass":"(secret)"},"open":"shown"}`,
			found: []string{"key", "list", "pass"},
		},
		{
			name: "a mark outside any property hides all", schema: `{"additionalProperties":{"writeOnly":true}}`,
			want:  `{"key":"(secret)","list":"(secret)","nested":"(secret)","open":"(secret)"}`,
			found: []string{"key", "list", "nested", "open"},
		},
	}
	for _, tt := range tests {
		secrecy := plugins.SecretSettings([]byte(tt.schema))
		got, found := secrecy.Redact([]byte(config)), secrecy.Found([]byte(config))
		if diff := cmp.Diff(tt.want, string(got)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.name, diff)
		}
		if diff := cmp.Diff(tt.found, found, cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("%s: names (-want +got):\n%s", tt.name, diff)
		}
	}
}
