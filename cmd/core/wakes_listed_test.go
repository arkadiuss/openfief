package main

import (
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

func wakeDay(n int) time.Time { return time.Date(2026, 3, n, 17, 0, 0, 0, time.UTC) }

// aWake records the fief's wake of day n, for a news note, ends it as how says and returns it.
func listedWakeOf(t *testing.T, s *orchestrationpg.Store, fief fiefs.ID, n int, how orchestrationapp.End) orchestrationapp.ListedWake {
	t.Helper()
	ctx := t.Context()
	_, err := s.Follow(ctx, fief)
	noErr(t, "the fief", err)
	_, err = s.AddEvent(ctx, orchestration.Event{Fief: fief, Kind: orchestration.EventNewsTrigger, Ref: "note-" + strconv.Itoa(n)}, wakeDay(n))
	noErr(t, "an event", err)
	waiting, err := s.Untaken(ctx, fief)
	noErr(t, "its events", err)
	id, err := s.Record(ctx, &orchestrationapp.Wake{Fief: fief, Agent: "agent-1", Cause: orchestration.CauseEvent, Recorded: wakeDay(n), Overdue: wakeDay(n + 1), Try: 1, For: wakeDay(n)},
		[]orchestrationapp.EventID{waiting[len(waiting)-1].ID})
	noErr(t, "a wake", err)
	_, err = s.Start(ctx, id, wakeDay(n).Add(time.Minute), wakeDay(n+1))
	noErr(t, "starting it", err)
	noErr(t, "hearing it", s.Heard(ctx, id, wakeDay(n).Add(time.Minute)))
	if how.State != "" {
		_, err = s.EndWake(ctx, id, orchestration.WakeRunning, how, wakeDay(n).Add(time.Hour))
		noErr(t, "ending it", err)
	}
	got, err := s.WakesNumbered(ctx, fief, []orchestrationapp.WakeID{id})
	noErr(t, "reading it", err)
	return got[0]
}

// reviews stores the review the install wrote of the wake.
func listedReview(t *testing.T, s *orchestrationpg.Store, fief fiefs.ID, w *orchestrationapp.ListedWake, install string, n int) {
	t.Helper()
	noErr(t, "a review", s.AddReview(t.Context(), &orchestrationapp.WrittenReview{
		Wake: w.ID, Fief: fief, Agent: "agent-1", Install: install, ThesisVersion: 1, Written: wakeDay(n),
		Review:    orchestration.Review{Holds: orchestration.ThesisHoldsYes, Nearest: "Margins."},
		WakeCause: w.Cause, WakeBegan: w.Began, WakeEvents: w.Events,
	}))
}

func wakeIDs(in []orchestrationapp.ListedWake) []orchestrationapp.WakeID {
	out := make([]orchestrationapp.WakeID, 0, len(in))
	for i := range in {
		out = append(out, in[i].ID)
	}
	return out
}

// TestAFiefsWakesAreListed has three wakes of a fief, two of them reviewed by two installs, and one of
// another fief: the list has the fief's own, newest first, a page at a time, and those forgotten that left a
// review, under the names they had.
func TestAFiefsWakesAreListed(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	s := orchestrationpg.New(joined(f.pool))
	ctx := t.Context()
	done, late := orchestrationapp.End{State: orchestration.WakeDone}, orchestrationapp.End{State: orchestration.WakeTimedOut}
	first := listedWakeOf(t, s, "fief-1", 2, done)
	listedReview(t, s, "fief-1", &first, "install-1", 2)
	second := listedWakeOf(t, s, "fief-1", 3, late)
	other := listedWakeOf(t, s, "fief-2", 3, done)
	listedReview(t, s, "fief-2", &other, "install-1", 3)
	third := listedWakeOf(t, s, "fief-1", 4, done)
	listedReview(t, s, "fief-1", &third, "install-2", 4)

	all, err := s.ListedWakes(ctx, "fief-1", "", 10)
	noErr(t, "listing", err)
	news := []orchestration.EventKind{orchestration.EventNewsTrigger}
	want := []orchestrationapp.ListedWake{
		{ID: third.ID, Name: third.Name, Began: wakeDay(4).Add(time.Minute), Cause: orchestration.CauseEvent, Events: news, State: orchestration.WakeDone, Reviewed: true},
		{ID: second.ID, Name: second.Name, Began: wakeDay(3).Add(time.Minute), Cause: orchestration.CauseEvent, Events: news, State: orchestration.WakeTimedOut},
		{ID: first.ID, Name: first.Name, Began: wakeDay(2).Add(time.Minute), Cause: orchestration.CauseEvent, Events: news, State: orchestration.WakeDone, Reviewed: true},
	}
	if diff := cmp.Diff(want, all, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("the wakes (-want +got):\n%s", diff)
	}
	page, err := s.ListedWakes(ctx, "fief-1", third.Name, 1)
	noErr(t, "the next page", err)
	if !slices.Equal(wakeIDs(page), []orchestrationapp.WakeID{second.ID}) {
		t.Errorf("after the newest: %v", wakeIDs(page))
	}
	if _, err = s.ListedWakes(ctx, "fief-1", other.Name, 1); !errors.Is(err, orchestrationapp.ErrUnknownWake) {
		t.Errorf("after another fief's: %v", err)
	}
	for _, name := range []orchestrationapp.WakeName{other.Name, "none", "a\x00b"} {
		if _, err = s.ListedWake(ctx, "fief-1", name); !errors.Is(err, orchestrationapp.ErrUnknownWake) {
			t.Errorf("the wake %q: %v", name, err)
		}
	}

	_, err = s.ForgetEvents(ctx, wakeDay(20), 100)
	noErr(t, "forgetting events", err)
	_, err = s.ForgetWakes(ctx, wakeDay(20), 100)
	noErr(t, "forgetting wakes", err)
	left, err := s.ListedWakes(ctx, "fief-1", "", 10)
	noErr(t, "listing what is left", err)
	want = []orchestrationapp.ListedWake{
		{ID: third.ID, Name: third.Name, Began: wakeDay(4).Add(time.Minute), Cause: orchestration.CauseEvent, Events: news, Reviewed: true, Forgotten: true},
		{ID: first.ID, Name: first.Name, Began: wakeDay(2).Add(time.Minute), Cause: orchestration.CauseEvent, Events: news, Reviewed: true, Forgotten: true},
	}
	if diff := cmp.Diff(want, left); diff != "" {
		t.Errorf("once forgotten (-want +got):\n%s", diff)
	}
	page, err = s.ListedWakes(ctx, "fief-1", third.Name, 10)
	noErr(t, "after a forgotten one", err)
	if !slices.Equal(wakeIDs(page), []orchestrationapp.WakeID{first.ID}) {
		t.Errorf("after a forgotten one: %v", wakeIDs(page))
	}
}

// TestTheReviewBeforeIsAnyInstalls tells when the review before a wake was written, whichever install
// wrote it, and of the fief's own alone.
func TestTheReviewBeforeIsAnyInstalls(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	s := orchestrationpg.New(joined(f.pool))
	done := orchestrationapp.End{State: orchestration.WakeDone}
	first := listedWakeOf(t, s, "fief-1", 2, done)
	listedReview(t, s, "fief-1", &first, "install-1", 2)
	other := listedWakeOf(t, s, "fief-2", 3, done)
	listedReview(t, s, "fief-2", &other, "install-1", 3)
	silent := listedWakeOf(t, s, "fief-1", 4, done)
	last := listedWakeOf(t, s, "fief-1", 5, done)
	listedReview(t, s, "fief-1", &last, "install-2", 5)
	for id, want := range map[orchestrationapp.WakeID]time.Time{first.ID: {}, silent.ID: wakeDay(2), last.ID: wakeDay(2), last.ID + 1: wakeDay(5)} {
		got, err := s.ReviewWrittenBefore(t.Context(), "fief-1", id)
		noErr(t, "the review before", err)
		if !got.Equal(want) {
			t.Errorf("before %d: %v, want %v", id, got, want)
		}
	}
}
