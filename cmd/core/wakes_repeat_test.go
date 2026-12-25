package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// What becomes of a wake that reached no agent.

// notStarted works what there is to do while no agent starts.
func (f *wakesFixture) notStarted(t *testing.T, at string) {
	t.Helper()
	f.runner.FailStart(errAgent)
	defer f.runner.FailStart(nil)
	f.setTime(t, at)
	if err := f.look(t); !errors.Is(err, errAgent) {
		t.Errorf("no agent starts at %s: %v, want the runner's error", at, err)
	}
}

// shutDown works what there is to do on a core that is told to stop before its agent is awake.
func (f *wakesFixture) shutDown(t *testing.T) {
	t.Helper()
	stopping, stop := context.WithCancel(t.Context())
	noErr(t, "looking", errors.Join(f.wakes.Tick(t.Context()), f.wakes.Consider(t.Context(), "fief-1")))
	closing := *f.wakes
	closing.Runner = neverAwake{Runner: f.runner, before: stop}
	w, err := f.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "finding the wake", err)
	if _, err := closing.Run(stopping, w.ID); !errors.Is(err, context.Canceled) {
		t.Errorf("running it as the core stops: %v, want its end", err)
	}
	noErr(t, "working the queue", f.drain(t))
}

// neverAwake is a runner whose agent isn't awake yet when before has happened.
type neverAwake struct {
	orchestrationapp.Runner

	before func()
}

func (r neverAwake) Run(ctx context.Context, _ *orchestrationapp.Wake, _ func()) error {
	r.before()
	return ctx.Err() //nolint:wrapcheck // the test reads it
}

// TestWakeNobodyHeardIsTriedAgain has a weekly wake reach no agent, since the runner starts none or the
// core is replaced at the close: it is tried again after five minutes, then after fifteen,
// with its events and as the wake it was. What happens in between waits for it.
func TestWakeNobodyHeardIsTriedAgain(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.sources.horizon = thesis.HorizonLongTerm // the fief began on a Monday
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventLeaseBreach, "breach-1")
	f.tick(t, "2026-03-02 11:01")
	f.setTime(t, "2026-03-02 17:00")
	f.shutDown(t)
	f.happen(t, orchestration.EventOwnerFeedback, "words")
	f.tick(t, "2026-03-02 17:04")
	const deploy, unstarted = "schedule failed core_stopped breach-1", "schedule failed not_started breach-1 words"
	f.want(t, deploy)
	f.notStarted(t, "2026-03-02 17:05")
	f.tick(t, "2026-03-02 17:19")
	f.want(t, deploy, unstarted)
	f.tick(t, "2026-03-02 17:20")
	f.tick(t, "2026-03-02 18:20")
	f.want(t, deploy, unstarted, "schedule done breach-1 words")
	ran := f.runner.Ran()
	if len(ran) != 1 || ran[0].Try != 3 || !ran[0].Due.Equal(time.Date(2026, 3, 2, 17, 0, 0, 0, time.UTC)) {
		t.Errorf("the agent woke %d times, in try %d of a wake due %s; want it once, in the third of the close's", len(ran), ran[0].Try, ran[0].Due)
	}
}

// TestWakeIsTriedThreeTimes has no agent start for the owner's words: after three tries nobody
// is woken for them again, the owner is to be told, and they go with the next wake.
func TestWakeIsTriedThreeTimes(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.sources.horizon = thesis.HorizonLongTerm
	f.tick(t, "2026-03-03 11:00") // a Tuesday
	unreached := func(want ...string) {
		t.Helper()
		found, err := f.wakes.Unreached(t.Context())
		noErr(t, "looking for agents that couldn't be woken", err)
		got := make([]string, 0, len(found))
		for _, u := range found {
			got = append(got, string(u.Fief)+" "+u.Since.Format("2006-01-02 15:04"))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("the agents that couldn't be woken: %v, want %v", got, want)
		}
	}
	f.receive(t, orchestration.EventOwnerFeedback, "words")
	const tried = "owner_feedback failed not_started words"
	f.notStarted(t, "2026-03-03 11:01")
	f.notStarted(t, "2026-03-03 11:06")
	unreached()
	f.notStarted(t, "2026-03-03 11:21")
	unreached("fief-1 2026-03-03 11:01")
	f.runner.FailStart(errAgent)
	f.tick(t, "2026-03-03 13:00")
	f.runner.FailStart(nil)
	f.want(t, tried, tried, tried)
	f.tick(t, "2026-03-10 17:00")
	f.want(t, tried, tried, tried, "schedule done words")
	unreached()
	f.notStartedThrice(t)
	unreached("fief-1 2026-03-11 11:00")
	f.sources.over = true
	unreached() // nobody wakes the agent of a fief that is over
}

// notStartedThrice has an event's wake reach no agent in any try.
func (f *wakesFixture) notStartedThrice(t *testing.T) {
	t.Helper()
	f.receive(t, orchestration.EventFill, "exec-9")
	for _, at := range []string{"2026-03-11 11:00", "2026-03-11 11:05", "2026-03-11 11:20"} {
		f.notStarted(t, at)
	}
}

// TestWakeIsGivenUpForWhatIsKnown has something get in the way in the pause before a next try,
// even if it is over by then: clearing it starts no agent.
func TestWakeIsGivenUpForWhatIsKnown(t *testing.T) {
	t.Parallel()
	for name, meanwhile := range map[string]func(t *testing.T, f *wakesFixture){
		"a kill, cleared before a look": func(t *testing.T, f *wakesFixture) { t.Helper(); f.clearedKill(t, "kill-1") },
		"a kill": func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.kill(t)
			f.tick(t, "2026-03-02 11:05")
			scope := fiefsapp.Scope{Agent: "agent-1"}
			noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
			_, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET state = 'active', suspension = '' WHERE fief_id = 'fief-1'")
			noErr(t, "approving again", err)
		},
		"agents off": func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.sources.off = true
			f.tick(t, "2026-03-02 11:05")
			f.sources.off = false
		},
		"no wakes for events any more": func(t *testing.T, f *wakesFixture) {
			t.Helper()
			noErr(t, "setting the cap", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 0))
			f.tick(t, "2026-03-02 11:05")
			noErr(t, "setting the cap", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 3))
		},
		"a day": func(t *testing.T, f *wakesFixture) {
			t.Helper()
			f.sources.closed = map[string]bool{"2026-03-02": true, "2026-03-03": true}
			f.setTime(t, "2026-03-03 11:00")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			f.tick(t, "2026-03-02 10:59")
			f.receive(t, orchestration.EventFill, "exec-1")
			f.notStarted(t, "2026-03-02 11:00")
			meanwhile(t, f)
			for _, after := range []time.Duration{0, 10 * time.Minute, time.Hour} {
				f.at = f.at.Add(after)
				noErr(t, "looking", f.look(t))
			}
			f.want(t, "event failed not_started exec-1")
		})
	}
}

// TestNextCloseTakesThePlaceOfARepeat has the core come back a day later: the wake of the new
// close starts, and the one of the last is over.
func TestNextCloseTakesThePlaceOfARepeat(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.sources.noPrices = true
	f.tick(t, "2026-03-02 17:00")
	f.notStarted(t, "2026-03-02 19:00") // the prices never came
	f.sources.noPrices = false
	f.tick(t, "2026-03-02 19:05")
	f.want(t, "schedule failed not_started", "schedule done")
	if f.runner.Ran()[0].NoPrices {
		t.Error("the agent was told that the prices are missing, and they came before the second try")
	}
	f.notStarted(t, "2026-03-03 17:00")
	f.tick(t, "2026-03-04 17:00")
	f.want(t, "schedule failed not_started", "schedule done", "schedule failed not_started", "schedule done")
	if w := f.runner.Ran()[1]; w.Try != 1 || w.Due.Day() != 4 {
		t.Errorf("try %d of the wake due %s, want the first of the last close's", w.Try, w.Due)
	}
}

// TestCapCountsWakesAnAgentHad has a wake reach nobody, which takes none of the day's three,
// and the day go by the database's clock, whatever the replica's says.
func TestCapCountsWakesAnAgentHad(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventFill, "a")
	f.notStarted(t, "2026-03-02 11:01")
	f.tick(t, "2026-03-02 11:06")
	for _, ref := range []string{"b", "c", "d"} {
		f.happen(t, orchestration.EventFill, ref)
	}
	want := []string{"event failed not_started a", "event done a", "event done b", "event done c"}
	f.want(t, want...)
	f.ahead = 14 * time.Hour // it is tomorrow for this replica alone
	f.setTime(t, "2026-03-03 01:30")
	f.sources.closed = map[string]bool{"2026-03-02": true}
	f.happen(t, orchestration.EventFill, "e")
	f.want(t, want...)
	clock, err := orchestrationpg.New(joined(f.pool)).Now(t.Context())
	if off := time.Since(clock); err != nil || off.Abs() > time.Minute {
		t.Errorf("the database's clock is %s off, %v", off, err)
	}
}

// TestSlowStopAtTheLimitIsNoCrash has stopping an agent whose time is up take all the time it
// may, while another replica looks: the wake timed out, and its core isn't lost.
func TestSlowStopAtTheLimitIsNoCrash(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(ctx context.Context, _ *orchestrationapp.Wake) error { <-ctx.Done(); return ctx.Err() })
	quick, other := *f.wakes, *f.wakes
	quick.Limits.Run = time.Millisecond
	w := f.recorded(t, "exec-1")
	f.runner.OnStop(func() {
		f.at = f.at.Add(quick.Limits.Run + quick.Limits.Stop + time.Second)
		noErr(t, "looking", other.Consider(t.Context(), "fief-1"))
	})
	if _, err := quick.Run(t.Context(), w.ID); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("running it: %v, want its time to be up", err)
	}
	f.want(t, "event timed_out exec-1")
}

// TestPileOfFeedbackLeavesPlaces has more of the owner's words wait than one wake takes, with
// some fills: the first wake tells the agent of the fills too.
func TestPileOfFeedbackLeavesPlaces(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	const words, fills = 60, 4
	for i := range words {
		f.receive(t, orchestration.EventOwnerFeedback, fmt.Sprintf("words-%d", i))
	}
	for i := range fills {
		f.receive(t, orchestration.EventFill, fmt.Sprintf("exec-%d", i))
	}
	noErr(t, "working the queue", f.drain(t))
	told := f.told()
	if n := told["exec-0"] + told["exec-3"]; n != 2 || len(told) != words+fills {
		t.Errorf("told of %d things, of the first and last fill %d times; want all %d, each once", len(told), n, words+fills)
	}
	if ran := f.runner.Ran(); len(ran) != 2 || len(ran[0].Events) != orchestration.MaxEventsPerWake || len(ran[1].Events) != words+fills-orchestration.MaxEventsPerWake {
		t.Errorf("%d wakes, want a full one and one with the rest", len(ran))
	}
}

// TestWakeBetweenAKillAndItsEvent has an agent start just as a kill is recorded, whose event
// comes in a later transaction: the gateway refuses the agent's intents from the recording
// on, and the event stops the wake, though the owner has cleared the kill by then.
func TestWakeBetweenAKillAndItsEvent(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	w := f.recorded(t, "exec-1")
	starting := *f.wakes
	starting.Runner = lateRunner{Runner: f.runner, before: func() { f.kill(t) }}
	f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		other := context.WithoutCancel(ctx)
		if _, err := f.ledger.Submit(other, f.submission(t, "fief-1", "buy-1", "buy", 1)); !errors.Is(err, fiefsapp.ErrKilled) {
			t.Errorf("an intent before the kill's event: %v, want ErrKilled", err)
		}
		if err := f.wakes.Call(other, w.ID, func(context.Context) error { return nil }); !errors.Is(err, orchestrationapp.ErrCallRefused) {
			t.Errorf("a call before the kill's event: %v, want ErrCallRefused", err)
		}
		noErr(t, "the kill's event, and clearing it", errors.Join(
			f.wakes.Receive(other, orchestration.Event{Fief: w.Fief, Kind: orchestration.EventKill, Ref: "kill-1"}),
			f.ledger.ClearKill(other, fiefsapp.Scope{Agent: "agent-1"}, one[fiefsapp.KillID](t, f.ledgerFixture, "SELECT max(kill_id) FROM fiefs.kill"), newApproval())))
		_, err := f.pool.Exec(other, "UPDATE fiefs.fief SET state = 'active', suspension = '' WHERE fief_id = 'fief-1'")
		noErr(t, "approving again", err)
		noErr(t, "looking and stopping", errors.Join(f.wakes.Consider(other, w.Fief), f.wakes.Stop(other, w.ID)))
		<-ctx.Done()
		return ctx.Err()
	})
	if _, err := starting.Run(t.Context(), w.ID); !errors.Is(err, orchestrationapp.ErrWakeStopped) {
		t.Errorf("running it: %v, want it stopped", err)
	}
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed blockedkill exec-1")
}
