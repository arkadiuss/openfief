package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// suspensions are the suspended fiefs and the kills a test names, and what was read first.
type suspensions struct {
	fiefs []app.SuspendedFief
	kills []app.StandingKill
	asked []string
}

func (s *suspensions) SuspendedFiefs(context.Context) ([]app.SuspendedFief, error) {
	s.asked = append(s.asked, "fiefs")
	return s.fiefs, nil
}

func (s *suspensions) StandingKills(context.Context) ([]app.StandingKill, error) {
	s.asked = append(s.asked, "kills")
	return s.kills, nil
}

// TestAKilledFiefWaitsForItsKill leaves out a fief that a kill suspended while one over it
// stands, and none that is suspended for something else or under no kill.
func TestAKilledFiefWaitsForItsKill(t *testing.T) {
	t.Parallel()
	suspended := func(id fiefs.ID, agent app.AgentID, why fiefs.Suspension) app.SuspendedFief {
		return app.SuspendedFief{Owned: app.Owned{Fief: id, Agent: agent}, Why: why}
	}
	s := &suspensions{
		fiefs: []app.SuspendedFief{
			suspended("killed", "agent-1", fiefs.SuspensionKill),
			suspended("cleared", "agent-2", fiefs.SuspensionKill),
			suspended("fallen", "agent-1", fiefs.SuspensionDrawdownLimit),
		},
		kills: []app.StandingKill{{Scope: app.Scope{Agent: "agent-1"}}},
	}
	want := []app.SuspendedFief{s.fiefs[1], s.fiefs[2]}
	got, err := app.SuspendedForOwner(t.Context(), s)
	if err != nil {
		t.Fatalf("the suspended fiefs: %v", err)
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"fiefs", "kills"}, s.asked); diff != "" {
		t.Errorf("read (-want +got):\n%s", diff)
	}
}

// TestKillsOfAScopeAreOne keeps the first of each scope, finished once all of them are.
func TestKillsOfAScopeAreOne(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	agent := app.Scope{Agent: "agent-1"}
	got := app.KillPerScope([]app.StandingKill{
		{ID: 1, Scope: agent, At: at, Finished: true}, {ID: 2, At: at, Finished: true}, {ID: 3, Scope: agent, At: at.Add(time.Hour)},
	})
	want := []app.StandingKill{{ID: 1, Scope: agent, At: at}, {ID: 2, At: at, Finished: true}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
