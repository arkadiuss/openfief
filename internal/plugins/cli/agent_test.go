package cli_test

import (
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/app"
	"github.com/arkadiuss/openfief/internal/plugins/cli"
)

// TestRenderAgent checks that the install and an upgrade say what an agent may do
// and learns, and say it of no other plugin (D-240, D-253).
func TestRenderAgent(t *testing.T) {
	t.Parallel()
	for _, c := range plugins.Capabilities() {
		agent := c == plugins.CapabilityAgent
		p := app.Proposal{
			Plugin: plugins.Plugin{Name: "sample", Image: sampleImage, Manifest: plugins.Manifest{
				Capabilities: []plugins.Capability{c},
			}},
			Decision: plugins.TrustDecision{Trust: plugins.Unverified, Signer: plugins.OpenFiefCI()},
		}
		if got := cli.RenderProposal(&p); strings.Contains(got, "it is told that fief's thesis, lease,\n") != agent {
			t.Errorf("%s: summary\n%s", c, got)
		}
		up := &app.UpgradeProposal{Proposal: p, From: p.Plugin, Diff: plugins.PermissionsDiff{Added: plugins.Permissions{Capabilities: p.Plugin.Manifest.Capabilities}}}
		if got := cli.RenderUpgrade(up); strings.Contains(got, "  + capability    agent: it trades for a fief you lease to it, within the fief's rules (D-240)") != agent {
			t.Errorf("%s: upgrade\n%s", c, got)
		}
	}
}
