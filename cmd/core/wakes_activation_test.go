package main

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/orchestration"
)

// TestFiefThatBecomesActiveWakesItsAgent checks that a fief become active wakes its agent once
// and outside the cap, the same again after a kill, and never when a kill came first.
func TestFiefThatBecomesActiveWakesItsAgent(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	noErr(t, "a cap of none", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 0))
	f.tick(t, "2026-03-02 11:00")
	for range 2 { // delivered twice
		f.happen(t, orchestration.EventActivated, "approval-1")
	}
	f.want(t, "activation done approval-1")
	f.receive(t, orchestration.EventActivated, "approval-2")
	f.clearedKill(t, "kill-2")
	f.want(t, "activation done approval-1")
	f.happen(t, orchestration.EventActivated, "approval-3")
	f.want(t, "activation done approval-1", "activation done approval-2 kill-2 approval-3")
}

// TestKillBeforeTheFirstWake kills a fief that has just become active: its agent isn't woken,
// neither under the kill nor once the owner has cleared it.
func TestKillBeforeTheFirstWake(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventActivated, "approval-1")
	noErr(t, "looking at the fief", f.wakes.Consider(t.Context(), "fief-1"))
	f.want(t, "activation recorded approval-1")
	f.kill(t)
	noErr(t, "working the queue", f.drain(t))
	f.receive(t, orchestration.EventActivated, "approval-2")
	f.tick(t, "2026-03-02 11:01")
	f.want(t, "activation failed blockedkill approval-1")
	f.approveAgain(t)
	f.tick(t, "2026-03-02 11:02")
	f.want(t, "activation failed blockedkill approval-1")
	if ran := f.runner.Ran(); len(ran) != 0 {
		t.Errorf("%d wakes ran, want none", len(ran))
	}
}
