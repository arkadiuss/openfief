package cli_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/app"
	"github.com/arkadiuss/openfief/internal/plugins/cli"
)

// Synthetic versions of a plugin with settings: the second adds and removes
// some, and requires one more.
const (
	settingsV1 = "registry.example.com/example/settings@sha256:c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1"
	settingsV2 = "registry.example.com/example/settings@sha256:c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2"
	schemaV1   = `{"properties":{"theme":{"type":"string","default":"light"},"old":{"type":"integer"},"token":{"type":"string","writeOnly":true}}}`
	schemaV2   = `{"properties":{"theme":{"type":"string","default":"dark"},"currency":{"type":"string"},"token":{"type":"string","writeOnly":true}},"required":["currency"]}`
)

// settingsImages signs settingsV1 and settingsV2, each with its schema, and
// anything else as fakeImages does.
type settingsImages struct{ unreadable string }

func (i settingsImages) Inspect(ctx context.Context, image plugins.ImageRef) (plugins.SignedImage, error) {
	schemas := map[string]string{settingsV1: schemaV1, settingsV2: schemaV2}
	schema, ok := schemas[image.String()]
	switch {
	case image.String() == i.unreadable:
		return plugins.SignedImage{}, errNoCluster
	case !ok:
		return fakeImages{}.Inspect(ctx, image)
	}
	return plugins.SignedImage{
		Image: image, Signatures: []plugins.SignerIdentity{plugins.OpenFiefCI().Identity},
		Manifest: plugins.Manifest{Capabilities: []plugins.Capability{plugins.CapabilityView}, ConfigSchema: []byte(schema)},
	}, nil
}

// onSettings is a cluster that runs settingsV1 with config.
func onSettings(config string) *fakeCluster {
	c := installed("sample")
	c.plugins = map[string]plugins.Plugin{"sample": {
		Name: "sample", Image: settingsV1, Config: []byte(config),
		Manifest: plugins.Manifest{Capabilities: []plugins.Capability{plugins.CapabilityView}},
	}}
	c.grants = map[string]plugins.Grant{"sample": {Plugin: "sample"}}
	return c
}

// runSettings runs the command line against c with settingsImages.
// errRejected stands in for a validator's error, which quotes the value.
var errRejected = errors.New("at /token: 'bad-synthetic' is wrong")

// ran is what one run wrote to Out and to Err, and its error.
type ran struct {
	out, errOut string
	err         error
}

// runSettings runs the command line against c.
func runSettings(c *fakeCluster, images settingsImages, args ...string) ran {
	return runWith(c, images, "", args...)
}

// runAnswering is runSettings with the owner's answers.
func runAnswering(c *fakeCluster, answers string, args ...string) ran {
	return runWith(c, settingsImages{}, answers, args...)
}

func runWith(c *fakeCluster, images settingsImages, answers string, args ...string) ran {
	var stdout, stderr bytes.Buffer
	e := env(c, answers, &stdout, &stderr)
	e.Images = func(*plugins.TrustPolicy) (app.ImageInspector, error) { return images, nil }
	e.ValidateConfig = func(_, config []byte) error {
		if bytes.Contains(config, []byte("bad-")) {
			return errRejected
		}
		return nil
	}
	err := cli.Run(context.Background(), args, e)
	return ran{out: stdout.String(), errOut: stderr.String(), err: err}
}

// TestRunExportUpgrade checks that upgrade --export writes the new resources
// to Out and the permissions' and settings' changes to Err, and writes
// nothing to the cluster (D-308).
func TestRunExportUpgrade(t *testing.T) {
	t.Parallel()
	c := onSettings(`{"theme":"dark","currency":"PLN"}`)
	before := c.plugins["sample"]
	r := runSettings(c, settingsImages{}, "plugin", "upgrade", "sample", settingsV2, "--export")
	out, errOut, err := r.out, r.errOut, r.err
	if err != nil {
		t.Fatalf("export: %v\n%s", err, errOut)
	}
	if out != "kind: Plugin\nname: sample\n" {
		t.Errorf("out = %q, want the resources alone", out)
	}
	want := `
Its settings change:
  + currency             string, required
  - old                  integer
  ~ theme                string, default "light" -> string, default "dark"
`
	if !strings.Contains(errOut, want) || !strings.Contains(errOut, "From:         "+settingsV1) || strings.Contains(errOut, "[y/N]") {
		t.Errorf("err lacks the settings change, or asks:\n%s", errOut)
	}
	if diff := cmp.Diff(before, c.plugins["sample"]); diff != "" {
		t.Errorf("--export changed the cluster (-before +after):\n%s", diff)
	}
}

// TestRunUpgradeShowsSettings checks that an ordinary upgrade shows the
// settings' change, and what the new grant approves again, before it asks.
func TestRunUpgradeShowsSettings(t *testing.T) {
	t.Parallel()
	c := onSettings(`{"currency":"PLN"}`)
	// The installed version requests view, which the owner took from the grant.
	r := runSettings(c, settingsImages{}, "plugin", "upgrade", "sample", settingsV2)
	out, err := r.out, r.err
	if !errors.Is(err, cli.ErrAborted) {
		t.Fatalf("error = %v, want %v\n%s", err, cli.ErrAborted, out)
	}
	for _, s := range []string{
		"also approves what the installed one doesn't:\n  + capability    view\n",
		"  + currency             string, required\n", "Upgrade sample? [y/N] ",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("out lacks %q:\n%s", s, out)
		}
	}
	r = runSettings(c, settingsImages{unreadable: settingsV1}, "plugin", "upgrade", "sample", settingsV2)
	out, err = r.out, r.err
	if !errors.Is(err, cli.ErrAborted) {
		t.Fatalf("unreadable installed version: %v", err)
	}
	if !strings.Contains(out, "Settings:     can't compare, since the installed version's can't be read") {
		t.Errorf("unreadable installed version:\n%s", out)
	}
}

// TestRunUpgradeNamesAMissingSetting checks that a new required setting
// without a value fails by name before anything is written.
func TestRunUpgradeNamesAMissingSetting(t *testing.T) {
	t.Parallel()
	for _, flags := range [][]string{{"--export"}, {"--yes"}} {
		c := onSettings(`{}`)
		r := runSettings(c, settingsImages{}, append([]string{"plugin", "upgrade", "sample", settingsV2}, flags...)...)
		out, err := r.out, r.err
		if !errors.Is(err, app.ErrSettingMissing) || !strings.HasSuffix(err.Error(), ": currency") {
			t.Errorf("%v: error = %v, want %v naming currency", flags, err, app.ErrSettingMissing)
		}
		if out != "" || c.plugins["sample"].Image != settingsV1 {
			t.Errorf("%v: wrote %q, image %s", flags, out, c.plugins["sample"].Image)
		}
	}
}

// TestRunHidesSecretSettings checks that a value the schema marks as secret
// is in no summary, no message and no exported file.
func TestRunHidesSecretSettings(t *testing.T) {
	t.Parallel()
	const marked = `{"currency":"PLN","token":"synthetic-value"}`
	tests := []struct {
		name, config string
		args         []string
		wantErr      error
	}{
		{name: "upgrade", config: marked, args: []string{"plugin", "upgrade", "sample", settingsV2}, wantErr: cli.ErrAborted},
		{name: "upgrade --export", config: marked, args: []string{"plugin", "upgrade", "sample", settingsV2, "--export"}, wantErr: cli.ErrSecretInConfig},
		{
			name: "a config the schema rejects", config: `{"currency":"PLN","token":"bad-synthetic"}`,
			args: []string{"plugin", "upgrade", "sample", settingsV2}, wantErr: app.ErrConfig,
		},
	}
	for _, tt := range tests {
		r := runSettings(onSettings(tt.config), settingsImages{}, tt.args...)
		out, errOut, err := r.out, r.errOut, r.err
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.wantErr)
			continue
		}
		if all := out + errOut + err.Error(); strings.Contains(all, "synthetic") {
			t.Errorf("%s: the secret value shows:\n%s", tt.name, all)
		}
	}
	c := installed()
	r := runSettings(c, settingsImages{}, "plugin", "install", settingsV1, "--config", "gf.json", "--export")
	if r.err != nil {
		t.Fatalf("a config without the secret: %v\n%s%s", r.err, r.out, r.errOut)
	}
}

// TestRunExportFlagNames checks that --export and --print, its older name,
// write the same, together too, and that unset has nothing to export.
func TestRunExportFlagNames(t *testing.T) {
	t.Parallel()
	var first string
	for _, flags := range [][]string{{"--export"}, {"--print"}, {"--export", "--print"}} {
		r := runSettings(nil, settingsImages{}, append([]string{"plugin", "install", sampleImage}, flags...)...)
		out, errOut, err := r.out, r.errOut, r.err
		if first == "" {
			first = out + errOut
		}
		if err != nil || out+errOut != first || !strings.Contains(out, "kind: Plugin") {
			t.Errorf("%v: %v\n%s%s", flags, err, out, errOut)
		}
	}
	c := installed("sample")
	if err := runSettings(c, settingsImages{}, "plugin", "ca-bundle", "unset", "sample", "--print", "--yes").err; !errors.Is(err, cli.ErrUsage) {
		t.Errorf("ca-bundle unset --print: %v, want %v", err, cli.ErrUsage)
	}
	if len(c.caWrites) != 0 {
		t.Errorf("ca-bundle unset --print wrote %v", c.caWrites)
	}
}
