package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
)

// pauses replaces s's pause between the syncs of an instance that is
// catching up with one that records its length and runs then, when set.
func pauses(s *app.Scheduler, then func()) *[]time.Duration {
	var got []time.Duration
	s.Pause = func(_ context.Context, d time.Duration) {
		got = append(got, d)
		if then != nil {
			then()
		}
	}
	return &got
}

// batches lists the batches caller saw, each with the watermark it asked
// from.
func batches(caller *scriptedCaller) []string {
	calls := caller.seen()
	out := make([]string, 0, len(calls))
	for _, c := range calls {
		out = append(out, fmt.Sprintf("%s from %q", c.ID, c.Watermark))
	}
	return out
}

// batchRow lists n batches as batches does, each asking from the watermark
// the one before it left.
func batchRow(n int) []string {
	out := []string{`b-1 from ""`}
	for i := 2; i <= n; i++ {
		out = append(out, fmt.Sprintf("b-%d from %q", i, fmt.Sprintf("after-b-%d", i-1)))
	}
	return out
}

// TestSchedulerCatchesUp checks what one tick does for an instance whose
// connector says it has more to deliver: the next syncs follow at once,
// each from the watermark before, until the connector has no more, a sync
// makes no progress, or ten have run in a row; the instance then waits for
// the usual interval.
func TestSchedulerCatchesUp(t *testing.T) {
	t.Parallel()
	interval := 6*time.Hour + 10*time.Minute
	tests := []struct {
		name     string
		more     int
		stuck    bool
		want     int
		catching bool
	}{
		{name: "a connector that never says more", want: 1},
		{name: "more twice", more: 2, want: 3},
		{name: "more, but the watermark stands still", more: 5, stuck: true, want: 1},
		{name: "more without end stops at ten", more: 100, want: 10, catching: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			caller, store := &scriptedCaller{more: tt.more, stuck: tt.stuck}, newMemStore()
			s, _ := scheduler(t, caller, store, "xtb-main")
			waited := pauses(s, nil)
			tick(t, s)
			if diff := cmp.Diff(batchRow(tt.want), batches(caller)); diff != "" {
				t.Errorf("syncs (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(slices.Repeat([]time.Duration{time.Second}, tt.want-1), *waited, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("pauses between them (-want +got):\n%s", diff)
			}
			if _, next := store.xtbState(); !next.Equal(t0().Add(interval)) {
				t.Errorf("next sync = %s, want %s", next, t0().Add(interval))
			}
			if last := store.attempts[len(store.attempts)-1]; last.CatchingUp != tt.catching {
				t.Errorf("the last attempt leaves the instance catching up = %v, want %v", last.CatchingUp, tt.catching)
			}
		})
	}
}

// TestSchedulerCatchUpFails checks that a sync that fails while an instance
// catches up ends the row: its batch is retried after the backoff, as any
// failed one, and catching up goes on from there.
func TestSchedulerCatchUpFails(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{more: 2, errs: []error{nil, errCaller}}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")
	pauses(s, nil)
	tick(t, s)
	if _, next := store.xtbState(); !next.Equal(t0().Add(5 * time.Minute)) {
		t.Errorf("next sync after the failure = %s, want 5 minutes later", next)
	}
	c.advance(5 * time.Minute)
	tick(t, s)
	want := []string{`b-1 from ""`, `b-2 from "after-b-1"`, `b-2 from "after-b-1"`, `b-3 from "after-b-2"`}
	if diff := cmp.Diff(want, batches(caller)); diff != "" {
		t.Errorf("syncs (-want +got):\n%s", diff)
	}
}

// TestSchedulerCatchUpYields checks that catching up stops without an error
// when something else, such as a bond lot deletion (D-154), claimed the
// instance between two syncs, and that the instance, still due, goes on at
// the next tick after that.
func TestSchedulerCatchUpYields(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{more: 1}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")
	until := t0().Add(time.Minute)
	pauses(s, func() {
		if _, err := store.ClaimSync(t.Context(), "xtb-main", t0(), until); err != nil {
			t.Errorf("claiming between two syncs: %v", err)
		}
	})
	if _, err := s.SyncNow(t.Context(), "xtb-main", 0); err != nil {
		t.Fatalf("SyncNow: %v", err)
	}
	if n := len(caller.seen()); n != 1 {
		t.Fatalf("%d syncs while the instance was claimed, want 1", n)
	}
	c.advance(time.Minute)
	tick(t, s)
	if diff := cmp.Diff([]string{`b-1 from ""`, `b-2 from "after-b-1"`}, batches(caller)); diff != "" {
		t.Errorf("syncs (-want +got):\n%s", diff)
	}
}

// TestSchedulerSyncNowCatchesUp checks that a sync asked for by hand goes on
// like a scheduled one and returns the last batch.
func TestSchedulerSyncNowCatchesUp(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{more: 2}, newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	pauses(s, nil)
	got, err := s.SyncNow(t.Context(), "xtb-main", ingest.ModeTransactions)
	if err != nil || got.Batch.ID != "b-3" || got.CatchingUp {
		t.Errorf("SyncNow = %+v, %v; want the third batch, the last", got, err)
	}
}

// TestSchedulerCatchUpStops checks that a core that stops starts no further
// sync, and leaves the instance due for the next core.
func TestSchedulerCatchUpStops(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{more: 5}, newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	ctx, cancel := context.WithCancel(t.Context())
	s.Pause = func(context.Context, time.Duration) { cancel() }
	_, err := s.SyncNow(ctx, "xtb-main", 0)
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("SyncNow: %v", err)
	}
	if n := len(caller.seen()); n != 1 {
		t.Errorf("%d syncs, want none after the stop", n)
	}
	if _, next := store.xtbState(); next.After(t0()) {
		t.Errorf("next sync = %s, want it due at once", next)
	}
}
