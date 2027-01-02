package cli_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/plugins/app"
	"github.com/arkadiuss/openfief/internal/plugins/cli"
)

// gitOwns is a synthetic ownership of an instance both of whose resources Git
// applies, with removes left to the CLI.
func gitOwns(removes ...app.Field) app.Ownership {
	return app.Ownership{
		PluginGit: []string{"kustomize-controller"}, GrantGit: []string{"kustomize-controller"},
		CLI: true, Removes: removes,
	}
}

func TestRunHandover(t *testing.T) {
	t.Parallel()
	leftovers := gitOwns(
		app.Field{Resource: app.ResourceGrant, Path: []string{"egress"}, Value: "b.example.com:443"},
		app.Field{Resource: app.ResourcePlugin, Path: []string{"config", "interval"}},
	)
	leftovers.Stays = []app.Field{
		{Resource: app.ResourceGrant, Path: []string{"egress"}, Value: "c.example.com:443", Managers: []string{"kubectl-edit"}},
	}
	noGrant := gitOwns()
	noGrant.GrantGit = nil
	required := gitOwns()
	required.Required = []string{"spec.image"}
	nothing := gitOwns()
	nothing.CLI = false
	tests := []struct {
		name, answer string
		own          app.Ownership
		flags        []string
		want         error
		released     bool
		out          []string
	}{
		{
			name: "confirmed", own: leftovers, answer: "y\n", released: true,
			out: []string{
				"applied by kustomize-controller", "Permissions taken away:\n  - reaching b.example.com:443",
				"the config setting interval", "reaching c.example.com:443 (held by kubectl-edit)", "Handed sample over.",
			},
		},
		{name: "declined", own: leftovers, answer: "n\n", want: cli.ErrAborted},
		{name: "no answer", own: leftovers, want: cli.ErrAborted},
		{name: "--yes", own: leftovers, flags: []string{"--yes"}, released: true},
		{name: "nothing differs", own: gitOwns(), answer: "y\n", released: true, out: []string{"Nothing is removed"}},
		{name: "Git has not applied the grant", own: noGrant, flags: []string{"--yes"}, want: app.ErrNotInGit},
		{name: "a required field", own: required, flags: []string{"--yes"}, want: app.ErrRequiredByCLI},
		{name: "the CLI holds nothing", own: nothing, out: []string{"holds nothing"}},
	}
	for _, tt := range tests {
		c := installed("sample")
		c.ownership = tt.own
		out, err := runOn(c, tt.answer, append([]string{"plugin", "handover", "sample"}, tt.flags...)...)
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.want)
		}
		if released := slices.Contains(c.released, "sample"); released != tt.released {
			t.Errorf("%s: released = %v, want %v\n%s", tt.name, released, tt.released, out)
		}
		for _, s := range tt.out {
			if !strings.Contains(out, s) {
				t.Errorf("%s: output without %q:\n%s", tt.name, s, out)
			}
		}
	}
}

// TestRunUpgradeInGit checks that an upgrade of an instance Git applies is
// confirmed apart, which --yes doesn't do (D-308).
func TestRunUpgradeInGit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, answer string
		inGit        bool
		flags        []string
		upgraded     bool
	}{
		{name: "--yes alone", inGit: true, flags: []string{"--yes"}},
		{name: "--yes and yes", inGit: true, flags: []string{"--yes"}, answer: "y\n", upgraded: true},
		{name: "asked twice", inGit: true, answer: "y\nyes\n", upgraded: true},
		{name: "not in Git", flags: []string{"--yes"}, upgraded: true},
	}
	for _, tt := range tests {
		c := onSettings(`{"currency":"PLN"}`)
		if tt.inGit {
			c.ownership = gitOwns()
		}
		r := runAnswering(c, tt.answer, append([]string{"plugin", "upgrade", "sample", settingsV2}, tt.flags...)...)
		upgraded := c.plugins["sample"].Image == settingsV2
		if upgraded != tt.upgraded || (!tt.upgraded && !errors.Is(r.err, cli.ErrAborted)) {
			t.Errorf("%s: upgraded = %v, error = %v\n%s", tt.name, upgraded, r.err, r.out)
		}
		if warned := strings.Contains(r.out, "Warning: Git applies sample"); warned != tt.inGit {
			t.Errorf("%s: warned = %v:\n%s", tt.name, warned, r.out)
		}
	}
}
