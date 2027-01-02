package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// storedWake records a wake of fief-1's agent and returns its ID.
func storedWake(t *testing.T, f *wakesFixture, s *orchestrationpg.Store) orchestrationapp.WakeID {
	t.Helper()
	_, err := s.Follow(t.Context(), "fief-1")
	noErr(t, "following the fief", err)
	id, err := s.Record(t.Context(), &orchestrationapp.Wake{
		Fief: "fief-1", Agent: "agent-1", Cause: orchestration.CauseActivation, Recorded: f.at, Overdue: f.at.Add(time.Hour), Try: 1, For: f.at,
	}, []orchestrationapp.EventID{})
	noErr(t, "recording a wake", err)
	return id
}

func writtenReview(t *testing.T, f *wakesFixture, wake orchestrationapp.WakeID, install, nearest string) *orchestrationapp.WrittenReview {
	t.Helper()
	day, err := kernel.ParseDate("2026-03-09")
	noErr(t, "the day", err)
	return &orchestrationapp.WrittenReview{
		Wake: wake, Fief: "fief-1", Agent: "agent-1", Install: install, ThesisVersion: 2, Written: f.at,
		WakeCause: orchestration.CauseEvent, WakeBegan: f.at.Add(-time.Minute), WakeEvents: []orchestration.EventKind{orchestration.EventFill, orchestration.EventPolicyDenied},
		Review: orchestration.Review{
			Holds: orchestration.ThesisHoldsYes, Nearest: nearest,
			Changes:    []orchestration.ReviewChange{{Change: "a change", Sources: []string{"one", "two"}}},
			Holdings:   []orchestration.ReviewHolding{{ISIN: "PL0000000011", Symbol: "AAA", Reason: "a reason"}},
			Intentions: []orchestration.ReviewIntention{{Intention: "an intention", WaitsFor: "a price"}},
			LooksAgain: day,
		},
	}
}

func TestReviewsAreKept(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	s := orchestrationpg.New(joined(f.pool))
	id := reviewedWake(t, f, s)
	// A wake without a review is told from one with it, and only the install's own is its latest.
	silent := storedWake(t, f, s)
	reviewed(t, s, silent, false)
	if n := one[orchestrationapp.WakeID](t, f.ledgerFixture, "SELECT w.wake_id FROM orchestration.wake w LEFT JOIN orchestration.review r USING (wake_id) WHERE r.wake_id IS NULL"); n != silent {
		t.Errorf("the wake without a review is %d, want %d", n, silent)
	}
	latestIs(t, s, "install-1", id)
	latestIs(t, s, "install-2", 0)
	refusesChanges(t, f)

	// A wake that is forgotten leaves its review.
	noErr(t, "ending the silent wake", endUnstarted(t.Context(), s, silent, f.at))
	n, err := s.ForgetWakes(t.Context(), f.at.Add(time.Hour), 10)
	if err != nil || n != 2 {
		t.Fatalf("forgetting the wakes: %d, %v", n, err)
	}
	latestIs(t, s, "install-1", id)
	// With the wake gone the review still says why and when it began.
	kept, err := s.ReviewOf(t.Context(), id)
	noErr(t, "reading the review of a forgotten wake", err)
	want := writtenReview(t, f, id, "install-1", "nearest")
	if kept.WakeCause != want.WakeCause || !kept.WakeBegan.Equal(want.WakeBegan) || !slices.Equal(kept.WakeEvents, want.WakeEvents) {
		t.Errorf("the forgotten wake is %s of %v, told of %v", kept.WakeCause, kept.WakeBegan, kept.WakeEvents)
	}
}

// reviewedWake runs a wake of fief-1 to its end, with a review that is stored while it runs, and
// checks what holds it meanwhile.
func reviewedWake(t *testing.T, f *wakesFixture, s *orchestrationpg.Store) orchestrationapp.WakeID {
	t.Helper()
	ctx := t.Context()
	id := storedWake(t, f, s)
	holds(t, s, id, false)
	started, err := s.Start(ctx, id, f.at, f.at.Add(time.Hour))
	if err != nil || !started {
		t.Fatalf("starting the wake: %v, %v", started, err)
	}
	holds(t, s, id, true)
	stored(t, f, s, id)
	noErr(t, "hearing the agent", s.Heard(ctx, id, f.at))
	_, err = s.AskStop(ctx, id, orchestrationapp.End{State: orchestration.WakeFailed, Failure: orchestration.FailureCoreStopped}, f.at, f.at)
	noErr(t, "asking to stop", err)
	holds(t, s, id, false)
	reviewed(t, s, id, true)
	ended, err := s.EndWake(ctx, id, orchestration.WakeRunning, orchestrationapp.End{State: orchestration.WakeDone}, f.at)
	if err != nil || !ended {
		t.Fatalf("ending the wake: %v, %v", ended, err)
	}
	holds(t, s, id, false)
	return id
}

// stored stores the review of a wake that has none, reads it back and checks that no second one is
// taken.
func stored(t *testing.T, f *wakesFixture, s *orchestrationpg.Store, id orchestrationapp.WakeID) {
	t.Helper()
	ctx := t.Context()
	if got, err := s.ReviewOf(ctx, id); err != nil || got != nil {
		t.Fatalf("a wake without a review has %+v, %v", got, err)
	}
	want := writtenReview(t, f, id, "install-1", "nearest")
	noErr(t, "storing the review", s.AddReview(ctx, want))
	got, err := s.ReviewOf(ctx, id)
	noErr(t, "reading the review", err)
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(kernel.Date{})); diff != "" {
		t.Errorf("the stored review (-want +got):\n%s", diff)
	}
	if err = s.AddReview(ctx, writtenReview(t, f, id, "install-1", "another")); err == nil {
		t.Error("a second review of one wake was stored")
	}
}

// holds checks whether the wake is held as one that runs.
func holds(t *testing.T, s *orchestrationpg.Store, id orchestrationapp.WakeID, want bool) {
	t.Helper()
	got, err := s.HoldRunning(t.Context(), id)
	noErr(t, "holding the wake", err)
	if got != want {
		t.Errorf("wake %d is held as running: %v, want %v", id, got, want)
	}
}

// latestIs checks the wake of the latest review that the install wrote of fief-1, 0 for none.
func latestIs(t *testing.T, s *orchestrationpg.Store, install string, want orchestrationapp.WakeID) {
	t.Helper()
	latest, err := s.LatestReview(t.Context(), "fief-1", install)
	noErr(t, "reading the latest review", err)
	var got orchestrationapp.WakeID
	if latest != nil {
		got = latest.Wake
	}
	if got != want {
		t.Errorf("the latest review of %s is of wake %d, want %d", install, got, want)
	}
}

// refusesChanges checks that the database neither changes nor deletes a review.
func refusesChanges(t *testing.T, f *wakesFixture) {
	t.Helper()
	for _, change := range []string{
		"UPDATE orchestration.review SET thesis_version = 3", "DELETE FROM orchestration.review", "TRUNCATE orchestration.review",
	} {
		if _, err := f.pool.Exec(t.Context(), change); err == nil || !strings.Contains(err.Error(), "permission denied") && !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: %v, want it refused", change, err)
		}
	}
}

// reviewed checks whether the wake, and the fief's list of wakes, say that it has a review.
func reviewed(t *testing.T, s *orchestrationpg.Store, id orchestrationapp.WakeID, want bool) {
	t.Helper()
	w, err := s.Wake(t.Context(), id)
	noErr(t, "reading the wake", err)
	if w.Reviewed != want {
		t.Errorf("wake %d says it has a review: %v, want %v", id, w.Reviewed, want)
	}
}

// endUnstarted ends a recorded wake as one that never started.
func endUnstarted(ctx context.Context, s *orchestrationpg.Store, id orchestrationapp.WakeID, at time.Time) error {
	_, err := s.EndWake(ctx, id, orchestration.WakeRecorded, orchestrationapp.End{State: orchestration.WakeFailed, Failure: orchestration.FailureBlocked, Block: orchestration.BlockKill}, at)
	return err //nolint:wrapcheck // the test reads it
}

// bodyWithoutProposal is the stored body of writtenReview's review, as it was before a review
// could propose a thesis.
const bodyWithoutProposal = `{"holds":"yes","nearest":"nearest","changes":[{"change":"a change","sources":["one","two"]}],` +
	`"holdings":[{"isin":"PL0000000011","symbol":"AAA","reason":"a reason"}],` +
	`"intentions":[{"intention":"an intention","waitsFor":"a price"}],"looksAgain":"2026-03-09"}`

// TestAReviewsProposalIsStored checks that a proposed thesis is kept with its review, and that
// a review without one is stored and read as it was before there were proposals (D-301).
func TestAReviewsProposalIsStored(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	s := orchestrationpg.New(joined(f.pool))
	plain := storedWake(t, f, s)
	noErr(t, "a review", s.AddReview(t.Context(), writtenReview(t, f, plain, "install-1", "nearest")))
	if !one[bool](t, f.ledgerFixture, "SELECT body::text = ($1::jsonb)::text FROM orchestration.review WHERE wake_id = $2", bodyWithoutProposal, plain) {
		t.Errorf("a review without a proposal is stored as %s", one[string](t, f.ledgerFixture, "SELECT body::text FROM orchestration.review"))
	}

	// A row as an earlier core wrote it.
	const old = 900
	_, err := f.pool.Exec(t.Context(), `INSERT INTO orchestration.review
		(wake_id, fief_id, agent_id, install_uid, thesis_version, written_at, body, wake_cause, wake_began_at, wake_event_kinds)
		VALUES ($1, 'fief-1', 'agent-1', 'install-1', 2, $2, $3, 'schedule', $2, '{}')`, old, f.at, bodyWithoutProposal)
	noErr(t, "storing an earlier review", err)
	got, err := s.ReviewOf(t.Context(), old)
	noErr(t, "reading it", err)
	if want := writtenReview(t, f, old, "install-1", "nearest").Review; got.Review.Proposal != nil || !got.Review.Same(&want) {
		t.Errorf("an earlier review reads as %+v", got.Review)
	}

	noErr(t, "ending the wake", endUnstarted(t.Context(), s, plain, f.at))
	next := storedWake(t, f, s)
	want := writtenReview(t, f, next, "install-1", "nearest")
	want.Review.Proposal = &orchestration.ThesisProposal{Why: "why", Draft: *draftSaying(t, "Demand widens.")}
	noErr(t, "a review with a proposal", s.AddReview(t.Context(), want))
	got, err = s.ReviewOf(t.Context(), next)
	noErr(t, "reading it", err)
	if diff := cmp.Diff(want.Review.Proposal, got.Review.Proposal); diff != "" {
		t.Errorf("the stored proposal (-want +got):\n%s", diff)
	}
}
