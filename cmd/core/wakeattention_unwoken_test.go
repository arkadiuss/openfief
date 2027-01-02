package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// TestOwnerIsToldOfAnAgentThatIsNeverWoken has each thing keep an agent asleep that nobody
// decided: the owner is told once the planned wake is later than a wake may be, here at 19:42,
// and no more once the agent has woken.
func TestOwnerIsToldOfAnAgentThatIsNeverWoken(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	look := func(t *testing.T, f *wakesFixture) {
		t.Helper()
		if err := f.look(t); !errors.Is(err, errSourceDown) && !errors.Is(err, errAgent) {
			t.Errorf("looking: %v, want what is down", err)
		}
	}
	for name, tt := range map[string]struct {
		breaks, mends func(f *wakesFixture)
		look          func(t *testing.T, f *wakesFixture)
	}{
		"no worker":             {func(*wakesFixture) {}, func(*wakesFixture) {}, func(*testing.T, *wakesFixture) {}},
		"the switch is unknown": {func(f *wakesFixture) { f.sources.down = true }, func(f *wakesFixture) { f.sources.down = false }, look},
		"no calendar":           {func(f *wakesFixture) { f.sources.noCalendar = true }, func(f *wakesFixture) { f.sources.noCalendar = false }, look},
		"no agent starts":       {func(f *wakesFixture) { f.runner.FailStart(errAgent) }, func(f *wakesFixture) { f.runner.FailStart(nil) }, look},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, told := newToldWakes(t)
			f.tick(t, "2026-03-02 11:00")
			f.tick(t, "2026-03-02 11:01") // plans the wake of 17:00
			tt.breaks(f)
			f.setTime(t, "2026-03-02 17:00")
			tt.look(t, f)
			f.setTime(t, "2026-03-02 19:41")
			told.wantOpen(t)
			f.setTime(t, "2026-03-02 19:42")
			says(t, told.wantOpen(t, item), item, "should have woken at 2026-03-02 17:00 UTC")
			tt.mends(f)
			f.tick(t, "2026-03-03 17:00")
			told.wantOpen(t)
			f.want(t, wokenAgain(name)...)
		})
	}
}

// unknownAgents are wakes that can't tell whether a fief's agent is still installed.
type unknownAgents struct{ noWakes }

func (unknownAgents) Unwoken(context.Context) ([]orchestrationapp.Unwoken, error) {
	return nil, fmt.Errorf("a fief's agent: %w", fiefsapp.ErrAgentUnknown)
}

// TestARestartSaysNothingOfUnwokenAgents starts a core that hasn't read the installed plugins:
// it can't say which agents weren't woken, so their items stay. Later that is a failure.
func TestARestartSaysNothingOfUnwokenAgents(t *testing.T) {
	t.Parallel()
	started := time.Date(2026, time.March, 2, 11, 0, 0, 0, time.UTC)
	now := started
	core := fiefAttention{wakes: unknownAgents{}, now: func() time.Time { return now }, started: started}.records()
	if _, err := core.UnwokenAgents(t.Context()); !errors.Is(err, attentionapp.ErrUndecided) {
		t.Errorf("as it starts: %v, want ErrUndecided", err)
	}
	now = started.Add(pluginsWithin)
	if _, err := core.UnwokenAgents(t.Context()); err == nil || errors.Is(err, attentionapp.ErrUndecided) {
		t.Errorf("minutes later: %v, want a failure", err)
	}
}

// wokenAgain are the wakes there are once what is broken is mended.
func wokenAgain(name string) []string {
	if name == "no agent starts" {
		return []string{"schedule failed not_started", "schedule done"}
	}
	return []string{"schedule done"}
}

// TestOwnerIsToldOnceOfAnAgentThatCannotStart has no agent start for an event, in any of its
// three tries, and then for the planned wakes of two days either: one item says so from the third
// on, hours before a planned wake would be late. It stays the same, so nobody is told again with
// each wake, and it closes once an agent has woken.
func TestOwnerIsToldOnceOfAnAgentThatCannotStart(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01") // plans the wake of 17:00
	f.runner.FailStart(errAgent)
	fails := func(at string) {
		t.Helper()
		f.setTime(t, at)
		if err := f.look(t); !errors.Is(err, errAgent) {
			t.Errorf("at %s: %v, want no agent to start", at, err)
		}
	}
	f.receive(t, orchestration.EventFill, "fill-1")
	fails("2026-03-02 11:05")
	fails("2026-03-02 11:10")
	told.wantOpen(t)
	fails("2026-03-02 11:25")
	says(t, told.wantOpen(t, item), item, "every try since 2026-03-02 11:05 UTC failed")
	for _, at := range []string{"2026-03-02 17:00", "2026-03-02 17:05", "2026-03-02 17:20", "2026-03-03 17:00", "2026-03-03 17:05", "2026-03-03 17:20"} {
		fails(at)
		told.wantOpen(t, item)
	}
	f.setTime(t, "2026-03-03 19:42")
	if n := len(told.wantOpen(t, item)[item].Changes); n != 1 {
		t.Errorf("the owner was told %d times, want once", n)
	}
	f.runner.FailStart(nil)
	f.tick(t, "2026-03-04 17:00")
	told.wantOpen(t)
	event, planned := "event failed not_started fill-1", "schedule failed not_started fill-1"
	f.want(t, event, event, event, planned, planned, planned, planned, planned, planned, "schedule done fill-1")
}

// TestNobodyIsToldOfATryThatWasGivenUp has no agent start for the planned wake, and a kill
// before its next try: once the owner clears it, nothing is late.
func TestNobodyIsToldOfATryThatWasGivenUp(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.runner.FailStart(errAgent)
	f.setTime(t, "2026-03-02 17:00")
	if err := f.look(t); !errors.Is(err, errAgent) {
		t.Errorf("looking: %v, want no agent to start", err)
	}
	f.kill(t)
	f.tick(t, "2026-03-02 17:02")
	scope := fiefsapp.Scope{Agent: "agent-1"}
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	noErr(t, "reapproving", reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f.ledgerFixture, "fief-1", newApproval()))
	f.runner.FailStart(nil)
	f.tick(t, "2026-03-02 17:30")
	f.setTime(t, "2026-03-02 21:00")
	told.wantOpen(t)
	f.want(t, "schedule failed not_started")
}

// TestOwnerIsToldOfAFiefNobodyLooksAt has a fief become active while the switch can't be read,
// so that no wake of it is ever planned.
func TestOwnerIsToldOfAFiefNobodyLooksAt(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	f, told := newToldWakes(t) // active since 10:00
	f.sources.down = true
	f.setTime(t, "2026-03-02 12:41")
	told.wantOpen(t)
	f.setTime(t, "2026-03-02 12:42")
	says(t, told.wantOpen(t, item), item, "since 2026-03-02 10:00 UTC")
	f.sources.down = false
	f.tick(t, "2026-03-02 12:43")
	f.tick(t, "2026-03-02 12:44")
	told.wantOpen(t)
}

// TestNobodyIsToldOfAnAgentThatShouldSleep has agents switched off, and a kill, for days: that
// is the owner's own doing, and after it the next wake is planned anew.
func TestNobodyIsToldOfAnAgentThatShouldSleep(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.sources.off = true
	f.setTime(t, "2026-03-02 19:50")
	told.wantOpen(t) // before any look
	for _, at := range []string{"2026-03-02 19:50", "2026-03-04 12:00"} {
		f.tick(t, at)
		told.wantOpen(t)
	}
	f.sources.off = false
	told.wantOpen(t) // before any look
	f.tick(t, "2026-03-04 12:01")
	told.wantOpen(t)
	f.kill(t)
	f.tick(t, "2026-03-06 12:00")
	told.wantOpen(t)
	scope := fiefsapp.Scope{Agent: "agent-1"}
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	f.tick(t, "2026-03-06 12:01")
	told.wantOpen(t)
	f.want(t)
}

// TestOwnerIsToldOfAWakeADeployStopped has the core stop before the agent of the planned wake was
// awake, and no core look after that: nobody heard of the wake, so the owner is told.
func TestOwnerIsToldOfAWakeADeployStopped(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.setTime(t, "2026-03-02 17:00")
	f.shutDown(t)
	f.want(t, "schedule failed core_stopped")
	f.setTime(t, "2026-03-02 19:42")
	says(t, told.wantOpen(t, item), item, "should have woken at 2026-03-02 17:00 UTC")
	f.tick(t, "2026-03-02 19:43")
	told.wantOpen(t)
}

// TestNewScheduleMakesUpForNoWake has the agent not start at the close, and the owner set another
// schedule before the next try, which no core makes: the owner is still told.
func TestNewScheduleMakesUpForNoWake(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.runner.FailStart(errAgent)
	f.setTime(t, "2026-03-02 17:00")
	if err := f.look(t); !errors.Is(err, errAgent) {
		t.Errorf("looking: %v, want no agent to start", err)
	}
	weekly := orchestration.Schedule{Cadence: orchestration.CadenceWeekly, Weekday: time.Friday}
	noErr(t, "setting the schedule", f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", weekly))
	f.setTime(t, "2026-03-02 19:42")
	says(t, told.wantOpen(t, item), item, "should have woken at 2026-03-02 17:00 UTC")
	f.runner.FailStart(nil)
	f.tick(t, "2026-03-06 17:00")
	told.wantOpen(t)
}

// TestNobodyIsToldOfACloseThatNeverWas has a holiday come into the calendar after a wake was
// planned for that day: no look finds the close any more, so nothing is late.
func TestNobodyIsToldOfACloseThatNeverWas(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01") // plans the wake of 17:00
	f.sources.closed = map[string]bool{"2026-03-02": true}
	f.tick(t, "2026-03-02 17:01")
	f.setTime(t, "2026-03-02 21:00")
	told.wantOpen(t)
	f.tick(t, "2026-03-03 17:00")
	f.want(t, "schedule done")
}

// TestAFiefWithAnotherAgentHidesNoOther has a fief whose agent was replaced beside one nobody
// wakes: the owner is told of that one here, and of the first by its own item. One that SpiceDB
// doesn't give its agent waits like any other, so it is told of too.
func TestAFiefWithAnotherAgentHidesNoOther(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	f.open(t, "fief-0", "500", fiefs.ModeAutotrade)
	f.sources.other, f.sources.lost = "fief-0", "fief-0"
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.setTime(t, "2026-03-02 21:42")
	told.wantOpen(t, "agent-not-woken fief-1")
	f.sources.lost, f.sources.early = "", "fief-0"
	told.wantOpen(t, "agent-not-woken fief-0", "agent-not-woken fief-1")
}

// TestAnUnreadableFiefHidesNoOther has one fief whose records make no sense beside one nobody
// wakes: the owner is told of both. While that fief can't be read for another reason, the
// items stay as they are, since nobody can say what became of it.
func TestAnUnreadableFiefHidesNoOther(t *testing.T) {
	t.Parallel()
	f, told := newToldWakes(t)
	f.tick(t, "2026-03-02 11:00")
	f.tick(t, "2026-03-02 11:01")
	f.sources.other, f.sources.unread = "fief-0", orchestrationapp.ErrUnreadable
	f.setTime(t, "2026-03-02 12:00")
	says(t, told.wantOpen(t, "agent-not-woken fief-0"), "agent-not-woken fief-0", "can't read its own records")
	f.setTime(t, "2026-03-02 19:42")
	f.sources.unread = errSourceDown
	if err := told.items.Sweep(t.Context()); !errors.Is(err, errSourceDown) {
		t.Errorf("a fief that can't be read now: %v, want what is down", err)
	}
	f.sources.unread = orchestrationapp.ErrUnreadable
	items := told.wantOpen(t, "agent-not-woken fief-0", "agent-not-woken fief-1")
	says(t, items, "agent-not-woken fief-1", "should have woken at 2026-03-02 17:00 UTC")
	if n := len(items["agent-not-woken fief-0"].Changes); n != 1 {
		t.Errorf("the unreadable fief was told of %d times, want once", n)
	}
	f.sources.other = ""
	f.tick(t, "2026-03-02 19:43")
	told.wantOpen(t)
}
