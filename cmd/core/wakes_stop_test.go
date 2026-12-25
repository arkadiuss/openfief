package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
)

// queued counts the jobs of the kind that wait.
func (f *wakesFixture) queued(t *testing.T, kind string) int {
	t.Helper()
	return one[int](t, f.ledgerFixture, "SELECT count(*) FROM river.river_job WHERE state = 'available' AND kind = '"+kind+"'")
}

// events counts the fief's events in the state.
func (f *wakesFixture) events(t *testing.T, state string) int {
	t.Helper()
	return one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.event WHERE state = '"+state+"'")
}

// recorded has an event cause a wake that nobody has run yet.
func (f *wakesFixture) recorded(t *testing.T, ref string) orchestrationapp.Wake {
	t.Helper()
	f.receive(t, orchestration.EventFill, ref)
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	w, err := orchestrationpg.New(joined(f.pool)).OpenWake(t.Context(), "fief-1")
	noErr(t, "finding the wake", err)
	return *w
}

// TestRunningWakeIsStopped has something get in the way while the agent runs: the switch
// and the permissions stop it (D-212, D-261), and so does a kill (D-275), a suspension
// doesn't.
func TestRunningWakeIsStopped(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set   func(ctx context.Context, f *wakesFixture) error
		stops bool
		want  string
	}{
		"agents off": {func(_ context.Context, f *wakesFixture) error { f.sources.off = true; return nil }, true, "event failed blockedagents_off exec-1"},
		"no SpiceDB": {func(_ context.Context, f *wakesFixture) error { f.sources.noSpiceDB = true; return nil }, true, "event failed blockedno_permissions exec-1"},
		"a kill": {func(ctx context.Context, f *wakesFixture) error {
			_, err := f.ledger.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"})
			return err //nolint:wrapcheck // the test reads it
		}, true, "event failed blockedkill exec-1"},
		"a kill cleared at once": {func(ctx context.Context, f *wakesFixture) error {
			// The kill's event comes with it, whoever sends it.
			_, err := f.ledger.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"})
			err = errors.Join(err, f.wakes.Receive(ctx, orchestration.Event{Fief: "fief-1", Kind: orchestration.EventKill, Ref: "kill-1"}))
			return errors.Join(err, f.ledger.ClearKill(ctx, fiefsapp.Scope{Agent: "agent-1"}, one[fiefsapp.KillID](t, f.ledgerFixture, "SELECT max(kill_id) FROM fiefs.kill"), newApproval()))
		}, true, "event failed blockedkill exec-1"},
		"a suspension": {func(ctx context.Context, f *wakesFixture) error {
			_, err := f.ledger.Suspend(ctx, "fief-1", fiefs.SuspensionReconciliation)
			return err //nolint:wrapcheck // the test reads it
		}, false, "event done exec-1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			worked := make(chan error, 1)
			f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
				// What another replica does meanwhile. It goes on though the wake is stopped.
				other := context.WithoutCancel(ctx)
				err := errors.Join(tt.set(other, f), f.wakes.Consider(other, w.Fief))
				if tt.stops {
					err = errors.Join(err, f.wakes.Stop(other, w.ID))
				}
				worked <- err
				return err
			})
			w := f.recorded(t, "exec-1")
			if _, err := f.wakes.Run(t.Context(), w.ID); errors.Is(err, orchestrationapp.ErrWakeStopped) != tt.stops {
				t.Errorf("running it: %v, want it stopped: %t", err, tt.stops)
			}
			noErr(t, "the other replica", <-worked)
			if n := f.queued(t, jobs.Stop{}.Kind()); (n == 1) != tt.stops {
				t.Errorf("%d stops were asked for", n)
			}
			noErr(t, "working the queue", f.drain(t))
			f.want(t, tt.want)
		})
	}
}

// TestStopIsAskedForUntilItWorks has the switch go off while an agent runs that can't be
// stopped, and on again: it is still stopped, for what it was first asked for.
func TestStopIsAskedForUntilItWorks(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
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
	f.sources.off = false
	noErr(t, "looking again at once", f.look(t)) // the last stop is left to finish
	f.want(t, "event running exec-1")
	f.runner.FailStop(nil)
	f.tick(t, "2026-03-02 10:01")
	f.want(t, "event failed blockedagents_off exec-1")
}

// TestStopHasAJobOfItsOwn checks that nothing but the job of a stop waits for the runner,
// and that looks and stops don't pile up.
func TestStopHasAJobOfItsOwn(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	w := f.recorded(t, "exec-1")
	if _, err := orchestrationpg.New(joined(f.pool)).Start(t.Context(), w.ID, f.at, f.at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	noErr(t, "working the queue", f.drain(t))
	f.runner.OnStop(func() { t.Error("a look stopped the agent itself") })
	f.setTime(t, "2026-03-02 11:00")
	for range 3 {
		noErr(t, "looking", f.wakes.Tick(t.Context()))
	}
	if n := f.queued(t, jobs.Consider{}.Kind()); n != 1 {
		t.Errorf("%d looks at one fief wait, want 1", n)
	}
	for range 3 {
		noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	}
	if n := f.queued(t, jobs.Stop{}.Kind()); n != 1 {
		t.Errorf("%d stops of one wake wait, want 1", n)
	}
	f.runner.OnStop(nil)
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed core_lost exec-1")
}

// TestPausedCoreStartsNoAgent pauses a core at each point between a wake's record and its
// agent, while the switch goes off or the wake's time passes.
func TestPausedCoreStartsNoAgent(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		pause func(f *wakesFixture)
		want  string
	}{
		"the switch goes off after the first answer": {func(f *wakesFixture) {
			f.sources.onSwitch = func() { f.sources.onSwitch = func() { f.sources.off = true } }
		}, "event failed blockedagents_off exec-1"},
		"the switch can't be read any more": {func(f *wakesFixture) {
			f.sources.onSwitch = func() { f.sources.onSwitch = func() { f.sources.down = true } }
		}, "event failed blockedunknown exec-1"},
		"its time to start passes": {func(f *wakesFixture) {
			f.sources.onSwitch = func() { f.at = f.at.Add(time.Hour) }
		}, "event recorded exec-1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			w := f.recorded(t, "exec-1")
			tt.pause(f)
			if _, err := f.wakes.Run(t.Context(), w.ID); err != nil && !errors.Is(err, errSourceDown) {
				t.Errorf("running it: %v", err)
			}
			f.want(t, tt.want)
			if n := len(f.runner.Ran()); n != 0 {
				t.Errorf("%d agents ran, want none", n)
			}
		})
	}
}

// TestFloodIsOneWake denies many intents at once, with a word of the owner's among them:
// one look, one wake with as many events as one takes, and the rest with the next.
func TestFloodIsOneWake(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	const flood, full = 110, 50 // orchestration.MaxEventsPerWake
	for i := range flood {
		f.receive(t, orchestration.EventPolicyDenied, fmt.Sprintf("intent-%d", i))
	}
	f.receive(t, orchestration.EventOwnerFeedback, "words")
	if n := f.queued(t, jobs.Consider{}.Kind()); n != 1 {
		t.Errorf("%d looks wait, want 1", n)
	}
	noErr(t, "working the queue", f.drain(t))
	ran := f.runner.Ran()
	if len(ran) != 1 || len(ran[0].Events) != full || f.told()["words"] != 1 {
		t.Fatalf("%d wakes, the owner's words told %d times; want one full wake with them", len(ran), f.told()["words"])
	}
	for _, at := range []string{"2026-03-02 17:00", "2026-03-03 17:00"} {
		f.tick(t, at)
	}
	told := f.told()
	if len(told) != flood+2 || len(f.runner.Ran()) != 3 {
		t.Errorf("told of %d things in %d wakes, want %d in 3", len(told), len(f.runner.Ran()), flood+2)
	}
}

// TestEventThatBreaksTheAgentIsSetAside has the agent fail with one event each time: after
// three wakes it is told of no more, and the fief goes on.
func TestEventThatBreaksTheAgentIsSetAside(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(_ context.Context, w *orchestrationapp.Wake) error {
		for _, e := range w.Events {
			if e.Ref == "bad" {
				return errAgent
			}
		}
		return nil
	})
	f.receive(t, orchestration.EventFill, "bad")
	for _, at := range []string{"2026-03-02 11:00", "2026-03-02 17:00", "2026-03-03 17:00"} {
		f.setTime(t, at)
		if err := f.look(t); !errors.Is(err, errAgent) {
			t.Errorf("at %s: %v, want the agent's error", at, err)
		}
	}
	if n := f.events(t, "set_aside"); n != 1 {
		t.Errorf("%d events are set aside, want 1", n)
	}
	f.tick(t, "2026-03-04 17:00")
	f.want(t, "event failed agent bad", "schedule failed agent bad", "schedule failed agent bad", "schedule done")
}

// TestFeedbackAfterANoIsntHeld has the owner's words arrive just as the switch is read as
// off, and the switch go on: the next look wakes the agent for them.
func TestFeedbackAfterANoIsntHeld(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventFill, "exec-1")
	f.sources.off = true
	f.sources.onSwitch = func() { f.receive(t, orchestration.EventOwnerFeedback, "words") }
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	f.sources.off = false
	f.tick(t, "2026-03-02 11:01")
	f.want(t, "owner_feedback done exec-1 words")
}

// TestOddReferenceLeavesTheSenderItsChange sends a reference that can't be stored in the
// sender's transaction, which goes on.
func TestOddReferenceLeavesTheSenderItsChange(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	noErr(t, "the sender's change", orchestrationpg.New(joined(f.pool)).InTx(t.Context(), func(ctx context.Context) error {
		if err := f.wakes.Receive(ctx, orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: "a\x00b"}); !errors.Is(err, orchestration.ErrInvalidEvent) {
			t.Errorf("an odd reference: %v, want ErrInvalidEvent", err)
		}
		return f.wakes.Receive(ctx, orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: orchestration.RefOf("a\x00b")})
	}))
	noErr(t, "working the queue", f.drain(t))
	if n := len(f.runner.Ran()); n != 1 {
		t.Errorf("%d wakes ran, want the one of the event named by its hash", n)
	}
}

// TestNewScheduleKeepsTheWakeThatWaits changes the schedule while a scheduled wake is due
// and another one runs: it starts once that ended, also after a second change.
func TestNewScheduleKeepsTheWakeThatWaits(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	w := f.recorded(t, "exec-1")
	f.setTime(t, "2026-03-02 17:00")
	for _, day := range []time.Weekday{time.Friday, time.Friday, time.Thursday} {
		weekly := orchestration.Schedule{Cadence: orchestration.CadenceWeekly, Weekday: day}
		noErr(t, "setting the schedule", f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", weekly))
	}
	if n := len(f.sources.changes); n != 3 { // with the wake's record
		t.Errorf("%d changes are recorded, want 3", n)
	}
	f.at = w.Recorded
	noErr(t, "running the first wake", f.runOpen(t.Context()))
	f.tick(t, "2026-03-02 17:01")
	f.tick(t, "2026-03-04 17:00")
	f.want(t, "event done exec-1", "schedule done")
	if due := f.runner.Ran()[1].Due; !due.Equal(time.Date(2026, 3, 2, 17, 0, 0, 0, time.UTC)) {
		t.Errorf("it was due %s", due)
	}
	f.sources.noCalendar = true
	daily := orchestration.Schedule{Cadence: orchestration.CadenceTradingDay}
	if err := f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", daily); !errors.Is(err, errSourceDown) || !errors.Is(err, orchestrationapp.ErrNoCalendar) {
		t.Errorf("while it isn't known what is due: %v, want it refused, saying that the calendar can't be read", err)
	}
}

// TestWhatTheRunnerPromises checks the scripted runner itself: it breaks the promise it is
// told to and keeps the others, so the tests below show the use of one at a time.
func TestWhatTheRunnerPromises(t *testing.T) {
	t.Parallel()
	first, second := &orchestrationapp.Wake{ID: 1, Fief: "fief-1"}, &orchestrationapp.Wake{ID: 2, Fief: "fief-1"}
	for _, broken := range []runnertest.Promise{"", runnertest.StoppedNeverStarts, runnertest.StopsTheWakeOnly, runnertest.ReturnsWithItsContext} {
		r := &runnertest.Runner{}
		r.Break(broken)
		noErr(t, "stopping the first wake", r.Stop(t.Context(), first))
		if err := r.Run(t.Context(), first, func() {}); errors.Is(err, orchestrationapp.ErrWakeStopped) == (broken == runnertest.StoppedNeverStarts) {
			t.Errorf("with %q broken, starting a stopped wake: %v", broken, err)
		}
		var ended error
		r.OnRun(func(ctx context.Context, _ *orchestrationapp.Wake) error {
			ended = errors.Join(r.Stop(context.WithoutCancel(ctx), first), ctx.Err())
			return nil
		})
		if err := r.Run(t.Context(), second, func() {}); err != nil && broken != runnertest.StopsTheWakeOnly {
			t.Errorf("with %q broken, the second wake: %v", broken, err)
		} else if err == nil && (ended != nil) != (broken == runnertest.StopsTheWakeOnly) {
			t.Errorf("with %q broken, stopping the first wake while the second runs: %v", broken, ended)
		}
	}
}

// TestStoppedWakeNeverStarts has a core pause after its last question, and shows that the runner's
// promise not to start a stopped wake is all that keeps its agent from starting.
func TestStoppedWakeNeverStarts(t *testing.T) {
	t.Parallel()
	for _, broken := range []runnertest.Promise{"", runnertest.StoppedNeverStarts} {
		f := newWakesFixture(t)
		f.runner.Break(broken)
		w := f.recorded(t, "exec-1")
		// The core is paused after its last question, past the wake's time, and another
		// one takes the wake for lost.
		f.sources.onSwitch = func() {
			f.sources.onSwitch = func() { f.tick(t, "2026-03-02 11:00") }
		}
		ended, err := f.wakes.Run(t.Context(), w.ID)
		if ended.Failure != orchestration.FailureCoreLost {
			t.Errorf("the wake is %s %s, %v; want its core lost", ended.State, ended.Failure, err)
		}
		if got, want := len(f.runner.Ran()), len(broken); (got == 0) != (want == 0) {
			t.Errorf("with %q broken %d agents ran for a wake that had ended", broken, got)
		}
	}
}

// TestLateStopLeavesTheNextWakeAlone has a stop come after its wake ended, and the runner keep and break the
// promise to stop that wake only.
func TestLateStopLeavesTheNextWakeAlone(t *testing.T) {
	t.Parallel()
	for broken, want := range map[runnertest.Promise]string{"": "event done exec-2", runnertest.StopsTheWakeOnly: "event failed agent exec-2"} {
		f := newWakesFixture(t)
		first := f.recorded(t, "exec-1")
		noErr(t, "the first wake", f.drain(t))
		f.runner.Break(broken)
		f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
			if w.ID == first.ID {
				return nil
			}
			// The first one's stop comes late, from a core that was paused.
			return errors.Join(f.runner.Stop(context.WithoutCancel(ctx), &first), ctx.Err())
		})
		second := f.recorded(t, "exec-2")
		if _, err := f.wakes.Run(t.Context(), second.ID); (err != nil) != (broken != "") {
			t.Errorf("with %q broken the second wake: %v", broken, err)
		}
		f.want(t, "event done exec-1", want)
	}
}

// TestRunEndsWithItsContext has an agent go on after its time, and the runner keep and break the promise
// to return then.
func TestRunEndsWithItsContext(t *testing.T) {
	t.Parallel()
	for _, broken := range []runnertest.Promise{"", runnertest.ReturnsWithItsContext} {
		f := newWakesFixture(t)
		f.runner.Break(broken)
		agentEnds, returned := make(chan struct{}), make(chan struct{})
		f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { <-agentEnds; return errAgent })
		quick := *f.wakes
		quick.Limits.Run = time.Millisecond
		w := f.recorded(t, "exec-1")
		go func() {
			defer close(returned)
			_, _ = quick.Run(t.Context(), w.ID) //nolint:errcheck // how it ends is read from the store
		}()
		if broken == "" {
			<-returned // though the agent goes on
			f.want(t, "event timed_out exec-1")
			close(agentEnds)
			continue
		}
		select {
		case <-returned:
			t.Error("it returned while the agent went on")
		case <-time.After(200 * time.Millisecond): // its place is taken as long as the agent likes
		}
		close(agentEnds)
		<-returned
	}
}

// TestCoreKilledWhileItStopsAnAgent kills a core before the grace period app.Runner asks for is over:
// the fief waits for the wake's whole time.
func TestCoreKilledWhileItStopsAnAgent(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { return errAgent })
	f.runner.OnStop(func() { panic("the core is killed before its time") })
	w := f.recorded(t, "exec-1")
	func() {
		defer func() { _ = recover() }()      //nolint:errcheck // the kill is the test's own
		_, _ = f.wakes.Run(t.Context(), w.ID) //nolint:errcheck // it never returns
	}()
	f.runner.OnStop(nil)
	f.tick(t, "2026-03-02 10:31")
	f.want(t, "event running exec-1") // the fief waits for the wake's whole time
	f.tick(t, "2026-03-02 10:32")
	f.want(t, "event failed core_lost exec-1")
}
