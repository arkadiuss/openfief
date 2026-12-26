package main

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// TestScheduledWakeWaitsForThePrices has the day's prices come after the close, not at all,
// or from a source that is down: a wake is late then, and never left out.
func TestScheduledWakeWaitsForThePrices(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.sources.noPrices = true
	f.tick(t, "2026-03-02 16:00")
	f.tick(t, "2026-03-02 17:00")
	f.want(t)
	f.happen(t, orchestration.EventFill, "exec-1") // events don't wait
	f.want(t, "event done exec-1")
	f.sources.noPrices = false
	f.tick(t, "2026-03-02 17:30")
	f.want(t, "event done exec-1", "schedule done")

	f.sources.noPrices = true
	f.tick(t, "2026-03-03 18:59")
	f.want(t, "event done exec-1", "schedule done")
	f.tick(t, "2026-03-03 19:00")
	f.want(t, "event done exec-1", "schedule done", "schedule done")

	f.sources.pricesDown = true
	f.setTime(t, "2026-03-04 18:59")
	if err := f.look(t); !errors.Is(err, errSourceDown) {
		t.Errorf("prices that can't be read: %v, want their error", err)
	}
	f.want(t, "event done exec-1", "schedule done", "schedule done")
	f.setTime(t, "2026-03-04 19:00")
	if err := f.look(t); !errors.Is(err, errSourceDown) {
		t.Errorf("prices that can't be read: %v, want their error", err)
	}

	ran := f.runner.Ran()
	missing := make([]bool, 0, len(ran)) // what each agent is told
	for _, w := range ran {
		missing = append(missing, w.NoPrices)
	}
	if diff := cmp.Diff([]bool{false, false, true, true}, missing); diff != "" {
		t.Errorf("the wakes without prices (-want +got):\n%s", diff)
	}
}

// TestOwnerLearnsOfAnAgentThatKeepsFailing fails wake after wake: three in a row count, from
// the first, and one that is done ends them. One the core cut short is neither.
func TestOwnerLearnsOfAnAgentThatKeepsFailing(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 16:00")
	fails := func(at string) {
		t.Helper()
		f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { return errAgent })
		f.setTime(t, at)
		if err := f.look(t); !errors.Is(err, errAgent) {
			t.Errorf("at %s: %v, want the agent's error", at, err)
		}
	}
	since := func(want ...string) {
		t.Helper()
		found, err := f.wakes.Failing(t.Context())
		noErr(t, "looking for failing agents", err)
		got := make([]string, 0, len(found))
		for _, a := range found {
			got = append(got, string(a.Fief)+" "+a.Since.Format("2006-01-02 15:04"))
		}
		if diff := cmp.Diff(append([]string{}, want...), got); diff != "" {
			t.Errorf("the failing agents (-want +got):\n%s", diff)
		}
	}
	fails("2026-03-02 17:00")
	fails("2026-03-03 17:00")
	f.runner.OnRun(nil)
	f.sources.off = true
	f.tick(t, "2026-03-04 17:00") // skipped, so no failure
	f.sources.off = false
	since()
	fails("2026-03-05 17:00")
	since("fief-1 2026-03-02 17:00")
	fails("2026-03-06 17:00")
	since("fief-1 2026-03-02 17:00")
	f.runner.OnRun(nil)
	f.tick(t, "2026-03-09 17:00")
	since()

	fails("2026-03-10 17:00")
	fails("2026-03-11 17:00")
	fails("2026-03-12 17:00")
	since("fief-1 2026-03-10 17:00")
	f.sources.over = true
	since() // nobody wakes the agent of a fief that is over
}
