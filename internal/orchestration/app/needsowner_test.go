package app_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

// TestWhyAnAgentWasToldToStop is the block, or else the failure, and nothing when its time was up.
func TestWhyAnAgentWasToldToStop(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		end  app.End
		want string
	}{
		"its time was up": {},
		"blocked":         {end: app.End{Block: orchestration.BlockAgentLost, Failure: orchestration.Failure("failed")}, want: string(orchestration.BlockAgentLost)},
		"failed":          {end: app.End{Failure: orchestration.Failure("failed")}, want: "failed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := &app.Unstopped{For: tt.end}
			if got := u.Why(); got != tt.want {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}
