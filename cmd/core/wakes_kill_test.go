package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// kill kills the fief's agent, whose events come with it.
func (f *wakesFixture) kill(t *testing.T) {
	t.Helper()
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	noErr(t, "killing", err)
}

// running has an event wake the fief's agent, on a replica that is gone since.
func (f *wakesFixture) running(t *testing.T, fief fiefs.ID, ref string) orchestrationapp.WakeID {
	t.Helper()
	store := orchestrationpg.New(joined(f.pool))
	noErr(t, "receiving "+ref, f.wakes.Receive(t.Context(), orchestration.Event{Fief: fief, Kind: orchestration.EventFill, Ref: ref}))
	noErr(t, "considering", f.wakes.Consider(t.Context(), fief))
	w, err := store.OpenWake(t.Context(), fief)
	noErr(t, "finding the wake", err)
	started, err := store.Start(t.Context(), w.ID, f.at, f.at.Add(time.Hour))
	if err != nil || !started {
		t.Fatalf("starting it: %t, %v", started, err)
	}
	noErr(t, "working the queue", f.drain(t))
	return w.ID
}

// lateRunner has something happen between the core's last question and the agent's start.
type lateRunner struct {
	orchestrationapp.Runner

	before func()
}

func (r lateRunner) Run(ctx context.Context, w *orchestrationapp.Wake, awake func()) error {
	r.before()
	return r.Runner.Run(ctx, w, awake) //nolint:wrapcheck // the runner's own error
}

// TestKillAgainstTheStartOfAWake has the owner kill just as the agent is started, after the
// core asked for the last time, and another replica see it: no agent starts.
func TestKillAgainstTheStartOfAWake(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	w := f.recorded(t, "exec-1")
	other := *f.wakes
	starting := *f.wakes
	starting.Runner = lateRunner{Runner: f.runner, before: func() {
		f.kill(t)
		noErr(t, "looking", other.Consider(t.Context(), "fief-1"))
		noErr(t, "stopping", other.Stop(t.Context(), w.ID))
	}}
	if _, err := starting.Run(t.Context(), w.ID); !errors.Is(err, orchestrationapp.ErrWakeStopped) {
		t.Errorf("running it: %v, want ErrWakeStopped", err)
	}
	if n := len(f.runner.Ran()); n != 0 {
		t.Errorf("%d agents started after the kill", n)
	}
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed blockedkill exec-1")
}

// TestKillWhileTheCoreRestarts kills while no core runs: the next one stops the agent that
// was left running with its first look, and leaves another agent's alone.
func TestKillWhileTheCoreRestarts(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	lease, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "opening fief-2", errors.Join(
		f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: "fief-2", Agent: "agent-2", Sleeve: "sleeve-1", Thesis: fiefThesis, Lease: lease}),
		f.fiefs.ApproveWithRules(t.Context(), "fief-2", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})), f.fiefs.Activate(t.Context(), "fief-2")))
	f.sources.other = "fief-2"
	killed, spared := f.running(t, "fief-1", "exec-1"), f.running(t, "fief-2", "exec-2")
	f.kill(t)
	f.wakes = f.service(t, f.wakes.Queue)
	noErr(t, "the new core's first look", f.look(t))
	f.want(t, "event failed blockedkill exec-1")
	if stopped := f.runner.Stopped(); len(stopped) != 1 || stopped[0] != killed {
		t.Errorf("wakes %v were stopped, want %d alone", stopped, killed)
	}
	called := false
	noErr(t, "a call of the other agent", f.wakes.Call(t.Context(), spared, func(context.Context) error { called = true; return nil }))
	if !called {
		t.Error("the other agent's call wasn't made")
	}
}

// TestCallsAreRefused has something get in the way before an agent's call, or while it is
// on its way, though nobody has stopped the agent yet.
func TestCallsAreRefused(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set  func(t *testing.T, f *wakesFixture)
		want error
	}{
		"nothing":                  {func(*testing.T, *wakesFixture) {}, nil},
		"a kill":                   {func(t *testing.T, f *wakesFixture) { t.Helper(); f.kill(t) }, orchestrationapp.ErrCallRefused},
		"agents off":               {func(_ *testing.T, f *wakesFixture) { f.sources.off = true }, orchestrationapp.ErrCallRefused},
		"the switch can't be read": {func(_ *testing.T, f *wakesFixture) { f.sources.down = true }, orchestrationapp.ErrNotKnown},
		"its time is up":           {func(_ *testing.T, f *wakesFixture) { f.at = f.at.Add(30 * time.Minute) }, orchestrationapp.ErrCallRefused},
		"it is being stopped": {func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.runner.FailStop(errAgent)
			f.sources.off = true
			if err := f.look(t); !errors.Is(err, errAgent) {
				t.Errorf("a stop that fails: %v, want its error", err)
			}
			f.sources.off = false
		}, orchestrationapp.ErrCallRefused},
		"a suspension": {func(t *testing.T, f *wakesFixture) {
			t.Helper()
			_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
			noErr(t, "suspending", err)
		}, orchestrationapp.ErrCallRefused},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			id := f.running(t, "fief-1", "exec-1")
			calls := 0
			call := func(meanwhile func()) error {
				return f.wakes.Call(t.Context(), id, func(context.Context) error { calls++; meanwhile(); return nil })
			}
			if err := call(func() { tt.set(t, f) }); !errors.Is(err, tt.want) {
				t.Errorf("a call on its way: %v, want %v", err, tt.want)
			}
			if err := call(func() {}); !errors.Is(err, tt.want) {
				t.Errorf("a later call: %v, want %v", err, tt.want)
			}
			if made := map[bool]int{true: 2, false: 1}[tt.want == nil]; calls != made {
				t.Errorf("%d calls were made, want %d", calls, made)
			}
		})
	}
}

// TestKilledAgentsIntentIsRefused checks the third kind of call where it is decided: the
// gateway takes no intent of a killed agent's.
func TestKilledAgentsIntentIsRefused(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	id := f.running(t, "fief-1", "exec-1")
	f.kill(t)
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", "buy", 1)); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("an intent under a kill: %v, want ErrKilled", err)
	}
	noErr(t, "looking", f.look(t))
	if err := f.wakes.Call(t.Context(), id, func(context.Context) error { return nil }); !errors.Is(err, orchestrationapp.ErrCallRefused) {
		t.Errorf("a call of a wake that is over: %v, want ErrCallRefused", err)
	}
}
