package main

import (
	"context"
	"errors"
	"testing"
	"time"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// The attention items of agents' wakes, from what orchestration really stores.

// newToldWakes is the wakes' fixture with attention over it. Nothing compares its account with
// a broker, so only the checks of the wakes run.
func newToldWakes(t *testing.T) (*wakesFixture, notices) {
	t.Helper()
	f := newWakesFixture(t)
	return f, noticesOf(t, f.ledgerFixture, func() []ledger.AccountID { return nil }, f.wakes, func() time.Time { return f.at },
		attentiondomain.KindAgentNotStopped, attentiondomain.KindAgentEventsSetAside, attentiondomain.KindAgentFailing, attentiondomain.KindAgentNotWoken)
}

// TestOwnerIsToldOfAnAgentThatIsNotStopped switches agents off while one runs that can't be
// stopped: the owner is told after some minutes, not at once, until it has ended.
func TestOwnerIsToldOfAnAgentThatIsNotStopped(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	w := f.recorded(t, "exec-1")
	if _, err := orchestrationpg.New(joined(f.pool)).Start(t.Context(), w.ID, f.at, f.at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	noErr(t, "working the queue", f.drain(t))
	f.runner.FailStop(errAgent)
	f.sources.off = true
	if err := f.look(t); !errors.Is(err, errAgent) {
		t.Errorf("a stop that fails: %v, want its error", err)
	}
	f.setTime(t, "2026-03-02 10:04")
	told.wantOpen(t)
	f.setTime(t, "2026-03-02 10:05")
	says(t, told.wantOpen(t, "agent-not-stopped fief-1"), "agent-not-stopped fief-1", "at 2026-03-02 10:00 UTC because agents are switched off")
	f.runner.FailStop(nil)
	f.tick(t, "2026-03-02 10:06")
	told.wantOpen(t)
}

// TestOwnerIsToldOfAnAgentThatFails has an agent fail with one event three times in a row:
// one item says that it fails, until it works again. Only then does another say what the
// agent isn't told of any more, which the owner resolves.
func TestOwnerIsToldOfAnAgentThatFails(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	const failing, aside = "agent-wakes-failing fief-1", "agent-events-set-aside fief-1"
	fails := func(ref string, times ...string) {
		t.Helper()
		f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { return errAgent })
		f.receive(t, orchestration.EventFill, ref)
		for _, at := range times {
			told.wantOpen(t)
			f.setTime(t, at)
			if err := f.look(t); !errors.Is(err, errAgent) {
				t.Errorf("at %s: %v, want the agent's error", at, err)
			}
		}
		told.wantOpen(t, failing)
		f.runner.OnRun(nil)
	}
	fails("bad", "2026-03-02 11:00", "2026-03-02 17:00", "2026-03-03 17:00")
	says(t, told.sweep(t), failing, "since 2026-03-02 11:00 UTC")
	f.tick(t, "2026-03-04 17:00")
	says(t, told.wantOpen(t, aside), aside, "one thing that happened")
	if _, err := told.items.Resolve(t.Context(), "origin", "session", told.sweep(t)[aside].ID); err != nil {
		t.Fatal(err)
	}
	fails("worse", "2026-03-05 11:00", "2026-03-05 17:00", "2026-03-06 17:00")
	f.tick(t, "2026-03-09 17:00")
	says(t, told.wantOpen(t, aside), aside, "2 things that happened")
}
