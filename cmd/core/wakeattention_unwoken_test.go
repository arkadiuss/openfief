package main

import (
	"errors"
	"testing"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestOwnerIsToldOfAnAgentThatIsNeverWoken has each thing keep an agent asleep that nobody
// decided: the owner is told once the planned wake is later than a wake may be, here at 19:41,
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
			f.setTime(t, "2026-03-02 19:40")
			told.wantOpen(t)
			f.setTime(t, "2026-03-02 19:41")
			says(t, told.wantOpen(t, item), item, "should have woken at 2026-03-02 17:00 UTC")
			tt.mends(f)
			f.tick(t, "2026-03-03 17:00")
			told.wantOpen(t)
			f.want(t, wokenAgain(name)...)
		})
	}
}

// wokenAgain are the wakes there are once what is broken is mended.
func wokenAgain(name string) []string {
	if name == "no agent starts" {
		return []string{"schedule failed not_started", "schedule done"}
	}
	return []string{"schedule done"}
}

// TestOwnerIsToldOfAFiefNobodyLooksAt has a fief become active while the switch can't be read,
// so that no wake of it is ever planned.
func TestOwnerIsToldOfAFiefNobodyLooksAt(t *testing.T) {
	t.Parallel()
	const item = "agent-not-woken fief-1"
	f, told := newToldWakes(t) // active since 10:00
	f.sources.down = true
	f.setTime(t, "2026-03-02 12:40")
	told.wantOpen(t)
	f.setTime(t, "2026-03-02 12:41")
	says(t, told.wantOpen(t, item), item, "since 2026-03-02 10:00 UTC")
	f.sources.down = false
	f.tick(t, "2026-03-02 12:42")
	f.tick(t, "2026-03-02 12:43")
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
