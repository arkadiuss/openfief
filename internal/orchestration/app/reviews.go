package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// WrittenReview is a review as the store keeps it, with what the core recorded of it.
type WrittenReview struct {
	Wake  WakeID
	Fief  fiefs.ID
	Agent fiefsapp.AgentID
	// Install is the UID of the install of the agent's plugin that wrote it: a reinstalled one
	// is another agent (D-307).
	Install string
	// ThesisVersion is the version of the thesis the fief followed when it was written (D-301).
	ThesisVersion int
	Written       time.Time
	Review        orchestration.Review
	// WakeCause, WakeBegan and WakeEvents are why and when the wake began, and the kinds of the
	// events it told the agent of, oldest first. The core takes them from the wake, never from the
	// agent, and the review keeps them: a wake and its events are forgotten (Wakes.Forget).
	WakeCause  orchestration.Cause
	WakeBegan  time.Time
	WakeEvents []orchestration.EventKind
	// Records are the core's figures of the fief as the review was written (D-320), nil for a review that
	// none were kept of. AddReview stores them; ReviewOf and LatestReview leave them out.
	Records *ReviewRecords
}

// ReviewStore keeps the agents' reviews, which are never changed or deleted (D-298).
type ReviewStore interface {
	// HoldRunning says whether the wake runs and isn't being stopped, and holds it until the
	// transaction ends, so that it doesn't end meanwhile and no other review of it is stored.
	HoldRunning(ctx context.Context, id WakeID) (bool, error)
	// AddReview stores the review of a wake that has none.
	AddReview(ctx context.Context, w *WrittenReview) error
	// ReviewOf returns the wake's review, nil when it has none.
	ReviewOf(ctx context.Context, id WakeID) (*WrittenReview, error)
	// LatestReview returns the latest review of the fief that the install wrote, nil when there
	// is none.
	LatestReview(ctx context.Context, fief fiefs.ID, install string) (*WrittenReview, error)
	// RecordsOf returns the records kept with the wake's review, nil when none were.
	RecordsOf(ctx context.Context, id WakeID) (*ReviewRecords, error)
}

// WriteReview stores the review that the agent of the running wake wrote, with the thesis
// version the fief follows, and enters it in the audit log (D-298). The caller has checked
// it (orchestration.Review.Check) and that the agent may call (Call). The same review again
// changes nothing, and another one fails with orchestration.ErrReviewWritten. A wake that
// doesn't run, or is being stopped, fails with a CallRefusedError.
func (s *Wakes) WriteReview(ctx context.Context, id WakeID, install string, thesisVersion int, r *orchestration.Review) error {
	return s.inTx(ctx, "writing a review", func(ctx context.Context) error {
		running, err := s.Store.HoldRunning(ctx, id)
		if err != nil {
			return fmt.Errorf("holding the wake: %w", err)
		}
		if !running {
			return &CallRefusedError{}
		}
		have, err := s.Store.ReviewOf(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the wake's review: %w", err)
		}
		if have != nil {
			if have.Review.Same(r) {
				return nil
			}
			return orchestration.ErrReviewWritten
		}
		return s.addReview(ctx, id, install, thesisVersion, r)
	})
}

// addReview stores the first review of a wake and enters it in the audit log, in the
// transaction ctx carries.
func (s *Wakes) addReview(ctx context.Context, id WakeID, install string, thesisVersion int, r *orchestration.Review) error {
	w, err := s.Store.Wake(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the wake: %w", err)
	}
	at, err := s.Store.Now(ctx)
	if err != nil {
		return fmt.Errorf("the time of a review: %w", err)
	}
	written := &WrittenReview{
		Wake: id, Fief: w.Fief, Agent: w.Agent, Install: install, ThesisVersion: thesisVersion, Written: at, Review: *r,
		WakeCause: w.Cause, WakeBegan: w.Started,
	}
	for _, e := range w.Events {
		written.WakeEvents = append(written.WakeEvents, e.Kind)
	}
	if written.Records, err = s.recordsOf(ctx, w.Fief); err != nil {
		return fmt.Errorf("the day it is: %w", err)
	}
	if err := s.Store.AddReview(ctx, written); err != nil {
		return fmt.Errorf("storing it: %w", err)
	}
	if err := s.Auditor.RecordChange(ctx, &Change{Kind: ChangeReview, Fief: w.Fief, Wake: id, ThesisVersion: thesisVersion, At: at}); err != nil {
		return fmt.Errorf("recording it in the audit log: %w", err)
	}
	return nil
}

// LatestReview returns the latest review of the fief that the install wrote, nil when there
// is none.
func (s *Wakes) LatestReview(ctx context.Context, fief fiefs.ID, install string) (*WrittenReview, error) {
	r, err := s.Store.LatestReview(ctx, fief, install)
	if err != nil {
		return nil, fmt.Errorf("reading the latest review: %w", err)
	}
	return r, nil
}
