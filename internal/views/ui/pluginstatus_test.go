package ui

import (
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestPluginStatusOf checks that every phase a plugin can have reads as words, that one
// which doesn't end by itself comes with what the owner types, and that a phase the UI
// doesn't know is still shown (D-310).
func TestPluginStatusOf(t *testing.T) {
	t.Parallel()
	const (
		none    = ""
		approve = "openfief plugin upgrade xtb-main registry.example.com/xtb@sha256:a1"
		details = "kubectl -n openfief describe plugin.openfief.io/xtb-main"
		pod     = "kubectl -n openfief describe pods -l openfief.io/plugin=xtb-main"
	)
	tests := []struct{ phase, label, tone, command string }{
		{"Running", "Running", "ok", none},
		{"RunningPreviousVersion", "Running the version before", "warn", details},
		{"Progressing", "Starting", "neutral", pod},
		{"Pending", "Waiting to be checked", "neutral", none},
		{"Removing", "Being removed", "neutral", none},
		{"ClusterUnavailable", "Can't run now", "warn", details},
		{"AwaitingApproval", "Waits for approval", "warn", approve},
		{"NoGrant", "Waits for approval", "warn", details},
		{"NothingGranted", "Waits for approval", "warn", approve},
		{"SignatureNotVerified", "Blocked", "danger", details},
		{"InvalidConfig", "Config refused", "danger", details},
		{"InvalidSpec", "Can't run", "danger", details},
		{"InvalidGrant", "Can't run", "danger", details},
		{"InvalidPreviousVersion", "Can't run", "danger", details},
		{"BrowserPathHeld", "Can't run", "danger", details},
		{"SecretHeld", "Can't run", "danger", details},
		{"NameTaken", "Can't run", "danger", details},
		{"FromALaterOperator", "FromALaterOperator", "neutral", none},
	}
	for _, tt := range tests {
		t.Run(tt.phase, func(t *testing.T) {
			t.Parallel()
			got := pluginStatusOf(&viewsv1.Plugin{Instance: "xtb-main", Image: "registry.example.com/xtb@sha256:a1", Phase: tt.phase})
			if got.Label != tt.label || got.Tone != tt.tone || got.Command != tt.command {
				t.Errorf("pluginStatusOf(%s) = %+v, want %+v", tt.phase, got, tt)
			}
			if (got.Why == "") != (tt.label == "Running" || tt.label == tt.phase) {
				t.Errorf("pluginStatusOf(%s) says why %q", tt.phase, got.Why)
			}
		})
	}
}
