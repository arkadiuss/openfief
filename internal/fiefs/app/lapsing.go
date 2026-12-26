package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// approvedLasts is how long a fief stays approved without becoming active, which is as long
// as a request for one lives (D-239, D-276).
const approvedLasts = 7 * 24 * time.Hour

// ErrApprovalLapsed reports a fief approved so long ago that it can't be activated any more:
// it is to be closed (Fiefs.ExpireDue).
var ErrApprovalLapsed = errors.New("the fief was approved too long ago")

// errNotLapsed reports a fief that still has time to become active.
var errNotLapsed = errors.New("the fief's approval still lasts")

// ApprovedFiefs tells which fiefs wait to become active, and since when.
type ApprovedFiefs interface {
	// ApprovedUntil returns the fiefs approved and not active whose latest approval was given
	// at the time at or before, by their IDs' order.
	ApprovedUntil(ctx context.Context, at time.Time) ([]fiefs.ID, error)
	// ApprovedAt returns when the owner last approved the fief. It fails when they never did.
	ApprovedAt(ctx context.Context, id fiefs.ID) (time.Time, error)
}

// ExpireDue closes each fief that was approved seven days ago or longer and isn't active
// (D-239), which gives its lease back to the sleeve, and returns those it closed. Each is a
// transaction of its own, so one that can't be closed keeps none of the others open: the error
// names it, and the next call tries it again. A fief activated or approved anew meanwhile stays.
func (s *Fiefs) ExpireDue(ctx context.Context) ([]fiefs.ID, error) {
	now, err := s.store.Now(ctx)
	if err != nil {
		return nil, fmt.Errorf("closing the fiefs that weren't activated: %w", err)
	}
	due, err := s.store.ApprovedUntil(ctx, now.Add(-approvedLasts))
	if err != nil {
		return nil, fmt.Errorf("closing the fiefs that weren't activated: %w", err)
	}
	var (
		closed []fiefs.ID
		failed []error
	)
	for _, id := range due {
		switch err := s.expireLapsed(ctx, id); {
		case err == nil:
			closed = append(closed, id)
		case !errors.Is(err, fiefs.ErrTransition) && !errors.Is(err, errNotLapsed):
			failed = append(failed, fmt.Errorf("fief %s: %w", id, err))
		}
	}
	return closed, errors.Join(failed...)
}

// expireLapsed is Expire for a fief whose approval lapsed, and fails with errNotLapsed for
// another one.
func (s *Fiefs) expireLapsed(ctx context.Context, id fiefs.ID) error {
	e := &Event{Kind: "fief." + string(fiefs.EventExpire)}
	return s.inTx(ctx, fiefs.EventExpire, func(ctx context.Context) error {
		return s.apply(ctx, id, e, nil, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := r.Fief.Expire()
			if err != nil {
				return fiefs.Fief{}, nil, err //nolint:wrapcheck // the caller says which change failed
			}
			switch err = s.stillLasts(ctx, id); {
			case err == nil:
				return fiefs.Fief{}, nil, errNotLapsed
			case !errors.Is(err, ErrApprovalLapsed):
				return fiefs.Fief{}, nil, err
			}
			return next, nil, nil
		})
	})
}

// stillLasts fails with ErrApprovalLapsed once the fief, which is approved, has been so for
// as long as it may. The caller holds the fief.
func (s *Fiefs) stillLasts(ctx context.Context, id fiefs.ID) error {
	since, err := s.store.ApprovedAt(ctx, id)
	if err != nil {
		return fmt.Errorf("reading when the fief was approved: %w", err)
	}
	now, err := s.store.Now(ctx)
	if err != nil {
		return fmt.Errorf("reading the time: %w", err)
	}
	if !now.Before(since.Add(approvedLasts)) {
		return ErrApprovalLapsed
	}
	return nil
}
