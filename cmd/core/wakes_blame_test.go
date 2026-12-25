package main

import (
	"context"
	"errors"
	"testing"
	"time"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// What a wake that failed is held against, and what an agent is stopped for.

// TestNothingIsBlamedForAWakeNoAgentHeard has three wakes in a row end before the runner said
// that the agent was awake, as it starts none or as the core crashes: no event is set aside,
// the agent doesn't count as failing, and the next wake tells it of everything.
func TestNothingIsBlamedForAWakeNoAgentHeard(t *testing.T) {
	t.Parallel()
	times := []string{"2026-03-02 11:00", "2026-03-02 17:00", "2026-03-03 17:00"}
	for name, tt := range map[string]struct {
		fail func(t *testing.T, f *wakesFixture)
		want string
	}{
		"not started": {func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.runner.FailStart(errAgent)
			if err := f.look(t); !errors.Is(err, errAgent) {
				t.Errorf("no agent starts: %v, want the runner's error", err)
			}
			f.runner.FailStart(nil)
		}, "failed not_started"},
		"core lost": {func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.wakes.Runner = lateRunner{Runner: f.runner, before: func() { panic("the core crashes") }}
			func() {
				defer func() { _ = recover() }() //nolint:errcheck // the crash is the test's own
				_ = f.look(t)                    //nolint:errcheck // it never returns
			}()
			f.wakes.Runner = f.runner
			f.at = f.at.Add(time.Hour)
			noErr(t, "looking an hour later", f.look(t))
		}, "failed core_lost"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			f.tick(t, "2026-03-02 10:59")
			f.receive(t, orchestration.EventFill, "exec-1")
			f.receive(t, orchestration.EventOwnerFeedback, "words")
			for _, at := range times {
				f.setTime(t, at)
				tt.fail(t, f)
			}
			failing, err := f.wakes.Failing(t.Context())
			noErr(t, "looking for agents that fail", err)
			if len(failing) != 0 {
				t.Errorf("%v is said to fail, though it never ran", failing)
			}
			f.tick(t, "2026-03-04 17:00")
			f.want(t, "owner_feedback "+tt.want+" exec-1 words", "schedule "+tt.want+" exec-1 words", "schedule "+tt.want+" exec-1 words", "schedule done exec-1 words")
		})
	}
}

// TestFeedbackIsNeverSetAside has an agent fail with the owner's words and a fill in wake
// after wake: the fill is set aside, and the words go with each wake until one is done.
func TestFeedbackIsNeverSetAside(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 10:59")
	f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { return errAgent })
	f.receive(t, orchestration.EventFill, "exec-1")
	f.receive(t, orchestration.EventOwnerFeedback, "words")
	for _, at := range []string{"2026-03-02 11:00", "2026-03-02 17:00", "2026-03-03 17:00", "2026-03-04 17:00"} {
		f.setTime(t, at)
		if err := f.look(t); !errors.Is(err, errAgent) {
			t.Errorf("at %s: %v, want the agent's error", at, err)
		}
	}
	f.runner.OnRun(nil)
	f.tick(t, "2026-03-05 17:00")
	f.want(t, "owner_feedback failed agent exec-1 words", "schedule failed agent exec-1 words", "schedule failed agent exec-1 words",
		"schedule failed agent words", "schedule done words")
	if n := f.events(t, "set_aside"); n != 1 {
		t.Errorf("%d events are set aside, want the fill alone", n)
	}
}

// clearedKill kills the fief's agent, clears that and approves the fief again, with the kill's
// event as whoever wires it sends it.
func (f *wakesFixture) clearedKill(t *testing.T, ref string) {
	t.Helper()
	scope := fiefsapp.Scope{Agent: "agent-1"}
	f.kill(t)
	f.receive(t, orchestration.EventKill, ref)
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	_, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET state = 'active', suspension = '' WHERE fief_id = 'fief-1'")
	noErr(t, "approving again", err)
}

// TestKillClearedSinceStillRefusesCalls raises a kill and clears it before any look: the
// agent's next call is refused, and the look then stops it.
func TestKillClearedSinceStillRefusesCalls(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	id := f.running(t, "fief-1", "exec-1")
	f.clearedKill(t, "kill-1")
	call := func(context.Context) error { t.Error("the call was made"); return nil }
	if err := f.wakes.Call(t.Context(), id, call); !errors.Is(err, orchestrationapp.ErrCallRefused) {
		t.Errorf("a call after the kill: %v, want ErrCallRefused", err)
	}
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed blockedkill exec-1")
}

// TestKillFromBeforeTheWakeStopsNothing raises a kill, clears it and approves the fief again
// between a wake's record and its start: the agent that starts then may work.
func TestKillFromBeforeTheWakeStopsNothing(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	w := f.recorded(t, "exec-1")
	f.clearedKill(t, "kill-1")
	called := false
	f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		return errors.Join(f.wakes.Consider(ctx, w.Fief), f.wakes.Call(ctx, w.ID, func(context.Context) error { called = true; return nil }))
	})
	_, err := f.wakes.Run(t.Context(), w.ID)
	noErr(t, "running it", err)
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event done exec-1")
	if !called {
		t.Error("the agent's call wasn't made")
	}
}

// TestAgentOfAFiefThatIsOverIsStopped revokes the fief while its agent runs: its calls are
// refused at once, and it is stopped.
func TestAgentOfAFiefThatIsOverIsStopped(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	id := f.running(t, "fief-1", "exec-1")
	_, err := f.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
	noErr(t, "revoking", err)
	if err := f.wakes.Call(t.Context(), id, func(context.Context) error { return nil }); !errors.Is(err, orchestrationapp.ErrCallRefused) {
		t.Errorf("a call after its fief was revoked: %v, want ErrCallRefused", err)
	}
	noErr(t, "looking", f.look(t))
	f.want(t, "event failed blockedfief_over exec-1")
}

// TestAgentThatEndsWhileItIsStopped has the agent end its wake itself after its stop was
// stored: the wake ends for what it was stopped for.
func TestAgentThatEndsWhileItIsStopped(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		f.sources.off = true
		return f.wakes.Consider(ctx, w.Fief)
	})
	w := f.recorded(t, "exec-1")
	ended, err := f.wakes.Run(t.Context(), w.ID)
	if err != nil || ended.Block != orchestration.BlockAgentsOff {
		t.Errorf("it ended %s for %q, %v; want it blocked by the switch", ended.State, ended.Block, err)
	}
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed blockedagents_off exec-1")
}

// TestStopThatFailsKeepsItsReason has an agent whose time is up not be stopped at first: the
// next looks ask again, and the wake ends as timed out, which its core did find.
func TestStopThatFailsKeepsItsReason(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(ctx context.Context, _ *orchestrationapp.Wake) error { <-ctx.Done(); return ctx.Err() })
	f.runner.FailStop(errAgent)
	quick := *f.wakes
	quick.Limits.Run = time.Millisecond
	w := f.recorded(t, "exec-1")
	if _, err := quick.Run(t.Context(), w.ID); !errors.Is(err, errAgent) {
		t.Errorf("running it: %v, want the error of the stop", err)
	}
	f.want(t, "event running exec-1")
	f.runner.FailStop(nil)
	f.runner.OnRun(nil)
	f.tick(t, "2026-03-02 10:05")
	f.want(t, "event timed_out exec-1")
}
