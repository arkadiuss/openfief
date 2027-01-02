package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// Cancellation is a confirmation from the broker that the rest of an order is
// cancelled: on the agent's request, a kill or its expiry (Event), and how many
// units it had filled in all by then, with what tells it from another one.
type Cancellation struct {
	Event execution.Event
	// By is who says so: the broker, or the core for an order that never went out or that
	// the owner settled.
	By fiefsapp.Party

	Confirmation execution.Confirmation
}

// Confirmed is what a confirmation of a cancel did. Repeated says that it, or
// what it says, was recorded before, so nothing changed. Correction is set when it
// corrected the one before it.
type Confirmed struct {
	Outcome

	Repeated   bool
	Correction *execution.Correction
}

// ConfirmCancel records a confirmation from the broker of an order's cancel
// (D-249). Only what it confirms unfilled is released: units it says are filled
// and hasn't reported yet stay reserved for their fills. It asks no rule, no
// market data and no fees, so it goes through whatever else is down (D-248).
//
// The broker may confirm again, and otherwise (D-279): a newer confirmation
// corrects the one before it (execution.Order.Correct), and what it frees on top
// is released, each unit once, however often the figure goes down and up. The
// caller needn't know which of two comes first. One recorded before changes
// nothing, as does one of an order that was filled in full first; one that is
// older than the newest recorded fails with execution.ErrStaleConfirmation, and
// changes nothing either.
func (l *BudgetLedger) ConfirmCancel(ctx context.Context, id execution.IntentID, c *Cancellation) (Confirmed, error) {
	said := c.Confirmation
	// The database keeps microseconds, and the same confirmation has to be the same
	// when it is read back.
	said.At = said.At.Truncate(time.Microsecond)
	var out Confirmed
	outcome, err := l.onIntent(ctx, id, l.change, func(_ context.Context, s *step, p *Placed) error {
		s.by = c.By
		switch {
		case p.Order == nil, !p.Order.Confirmed():
			return s.cancel(p, c.Event, &said)
		case len(p.Order.Confirmations) == 0 && p.Order.Remaining().IsZero() && p.Order.Filled().Equal(said.Filled):
			// Filled before the cancel took hold.
			s.same, out.Repeated = true, true
			return nil
		}
		did, err := s.correct(p, &said)
		if err != nil {
			return err
		}
		if s.same, out.Repeated = did.Repeated, did.Repeated; !did.Repeated {
			out.Correction = &did.Correction
		}
		return nil
	})
	if err != nil {
		return Confirmed{}, err
	}
	out.Outcome = outcome
	return out, nil
}

// cancel books the first confirmation c of the cancel of p's order.
func (s *step) cancel(p *Placed, event execution.Event, c *execution.Confirmation) error {
	order, breaches, err := cancelled(p, event, c)
	if err != nil {
		return fmt.Errorf("cancelling the order: %w", err)
	}
	if s.next, err = s.next.Raise(breaches); err != nil {
		return fmt.Errorf("raising the breach: %w", err)
	}
	left := order.Unfilled()
	if s.next, _, err = s.next.ReleaseUnfilled(p.Intent.Decision.Reservation, &left); err != nil {
		return fmt.Errorf("releasing the unfilled part: %w", err)
	}
	s.changed = append(s.changed, p.with(&order))
	return nil
}

// cancelled returns p's order, cancelled.
func cancelled(p *Placed, event execution.Event, c *execution.Confirmation) (execution.Order, []fiefs.Breach, error) {
	if p.Order == nil {
		if c.Filled.Sign() > 0 {
			return execution.Order{}, nil, ErrNoOrder
		}
		o, err := p.Intent.CancelBeforeAccept(event, c)
		return o, nil, err //nolint:wrapcheck // the caller says what failed
	}
	switch event { //nolint:exhaustive // the three cancels; anything else is refused
	case execution.EventCancel:
		return p.Order.Cancel(c) //nolint:wrapcheck // the caller says what failed
	case execution.EventKill:
		return p.Order.Kill(c) //nolint:wrapcheck // the caller says what failed
	case execution.EventExpire:
		return p.Order.Expire(c) //nolint:wrapcheck // the caller says what failed
	default:
		return execution.Order{}, nil, &execution.OrderTransitionError{From: p.Order.State, Event: event}
	}
}

// correct books the later confirmation c of the cancel of p's order, and releases
// what it frees on top of what the ones before it did.
func (s *step) correct(p *Placed, c *execution.Confirmation) (execution.Corrected, error) {
	order, did, err := p.Order.Correct(c)
	if err != nil {
		return execution.Corrected{}, fmt.Errorf("correcting the order: %w", err)
	}
	if did.Repeated {
		return did, nil
	}
	if did.Release.Units.Sign() > 0 {
		if s.next, _, err = s.next.ReleaseUnfilled(p.Intent.Decision.Reservation, &did.Release); err != nil {
			return execution.Corrected{}, fmt.Errorf("releasing the unfilled part: %w", err)
		}
	}
	s.note, s.unmoved = fiefsapp.KindOrderCorrected, true
	s.changed = append(s.changed, p.with(&order))
	return did, nil
}

// Settle ends a filled or cancelled order once every fill the broker confirmed
// is booked, and releases what its reservation still holds, if the fief has it
// still: a rejection or an earlier settlement released it already. The order is
// committed (execution.Order.Commit), but for one cancelled with nothing filled,
// which stays as it is while its intent is released
// (execution.Intent.ReleaseCancelled); a late fill of it can be settled in turn.
// A fill reported afterwards is still booked, but as
// one the order had no room and the fief no reservation for, so it suspends the
// fief (D-247): when to settle is the caller's to decide. While a fill is kept whose
// report named the order or its intent, it fails with ErrFillKept: the units may be
// the order's.
//
// The order's fees are judged once more, against the units that filled, which may suspend an
// active fief (fiefs.Fief.SettleFees). A fee schedule that can't be read holds no order up and
// suspends nothing; a fief that can't be found fails, for the caller to try again.
func (l *BudgetLedger) Settle(ctx context.Context, id execution.IntentID) (Outcome, error) {
	fees, err := l.feesOfIntent(ctx, id)
	if err != nil {
		return Outcome{}, err
	}
	return l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		if p.Order == nil {
			return ErrNoOrder
		}
		next, err := p.settle()
		if err != nil {
			return fmt.Errorf("settling the order: %w", err)
		}
		if err = l.noneKept(ctx, s.was.Fief.ID, p.names); err != nil {
			return fmt.Errorf("settling the order: %w", err)
		}
		if bad := s.settleFees(p, fees); bad != nil {
			return bad
		}
		return s.close(&next)
	})
}

// Reconcile records that a committed order's fills are the broker's too
// (D-249), once the caller has compared them. One that is recorded already
// changes nothing.
func (l *BudgetLedger) Reconcile(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		if p.Order == nil {
			return ErrNoOrder
		}
		if p.Order.State == execution.OrderReconciled {
			s.same = true
			return nil
		}
		next, err := p.Order.Reconcile()
		if err != nil {
			return fmt.Errorf("reconciling the order: %w", err)
		}
		if err = l.noneKept(ctx, s.was.Fief.ID, p.names); err != nil {
			return fmt.Errorf("reconciling the order: %w", err)
		}
		s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &next})
		return nil
	})
}

// SettledAtBooked is what the owner's settling of an order did, and the units it
// found booked, confirmed and missing, for its audit entry and the screen.
type SettledAtBooked struct {
	Outcome

	Settlement execution.Settlement
}

// SettleAtBooked settles a cancelled order at what is booked though fills its
// cancel confirmed never came (execution.Order.SettleAtBooked, D-279): it ends as
// Settle ends one, and the rest of its reservation is released. Only the owner
// does: ownerSession is the ID of their session, which the caller authenticated,
// and it fails with fiefs.ErrOwnerNeeded without, and with
// execution.ErrNothingMissing for an order that awaits no fill. A missing fill
// that comes after all is still booked (Fill). The owner's word is kept, for the approval
// that makes the fief active again to name (ByHand), so a fief that is still active is
// suspended in the same step: its suspension may have failed. One that came and is kept isn't
// missing: it fails with ErrFillKept, as Settle does.
func (l *BudgetLedger) SettleAtBooked(ctx context.Context, id execution.IntentID, ownerSession fiefsapp.OwnerSessionID) (SettledAtBooked, error) {
	by, err := ownerSession.Actor()
	if err != nil {
		return SettledAtBooked{}, fmt.Errorf("settling an order: %w", err)
	}
	var out SettledAtBooked
	fees, err := l.feesOfIntent(ctx, id)
	if err != nil {
		return SettledAtBooked{}, err
	}
	out.Outcome, err = l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		if p.Order == nil {
			return ErrNoOrder
		}
		order, found, bad := p.Order.SettleAtBooked(by)
		if bad != nil {
			return fmt.Errorf("settling the order: %w", bad)
		}
		if refused := l.onWord(ctx, s, p, ownerSession); refused != nil {
			return refused
		}
		out.Settlement = found
		s.note, s.session = fiefsapp.KindOrderSettledAtBooked, ownerSession
		next := p.with(&order)
		if p.Intent.State == execution.StateReleased && order.Filled().IsZero() {
			// Released already, before the broker confirmed more: nothing is left to end.
			s.unmoved, s.changed = true, append(s.changed, next)
			return nil
		}
		return s.settled(p, &next, fees)
	})
	if err != nil {
		return SettledAtBooked{}, err
	}
	return out, nil
}

// settled ends the order of p, which is next by now: it is settled, its fees are judged once
// more, and the rest of its reservation is released.
func (s *step) settled(p, next *Placed, fees fiefs.FeeSchedule) error {
	ended, err := next.settle()
	if err != nil {
		return fmt.Errorf("settling the order: %w", err)
	}
	if err := s.settleFees(p, fees); err != nil {
		return err
	}
	return s.close(&ended)
}

// onWord keeps that the order is settled on the owner's word, and has its fief await their
// approval. It is refused while a fill of the fief's is kept.
func (l *BudgetLedger) onWord(ctx context.Context, s *step, p *Placed, session fiefsapp.OwnerSessionID) error {
	if err := l.noneKept(ctx, s.was.Fief.ID, p.names); err != nil {
		return fmt.Errorf("settling the order: %w", err)
	}
	if err := l.keepWord(ctx, p, session); err != nil {
		return err
	}
	return s.awaitOwner()
}

// awaitOwner suspends the fief of an order settled on the owner's word if it is active, so
// that nothing of its goes on before they approve it again and name the order.
func (s *step) awaitOwner() error {
	if s.next.State != fiefs.StateActive {
		return nil
	}
	next, err := s.next.Suspend(fiefs.SuspensionReconciliation)
	if err != nil {
		return fmt.Errorf("the fief: %w", err)
	}
	s.next, s.event = next, fiefsapp.KindFiefSuspend
	return nil
}

// close stores the settled order p and releases what its reservation still
// holds, if the fief has it still.
func (s *step) close(p *Placed) error {
	r := p.Intent.Decision.Reservation
	if _, held := s.next.Budget.Reservation(r); held {
		var err error
		if s.next, _, err = s.next.Release(r); err != nil {
			return fmt.Errorf("releasing the reservation: %w", err)
		}
	}
	s.changed = append(s.changed, *p)
	return nil
}

// settle returns p with its order committed, or its intent released when the
// order is cancelled with nothing filled and nothing to come.
func (p *Placed) settle() (Placed, error) {
	next := *p
	if p.Order.State == execution.OrderCancelled && p.Order.Filled().IsZero() && p.Order.Pending().IsZero() {
		intent, err := p.Intent.ReleaseCancelled(p.Order)
		next.Intent = intent
		return next, err //nolint:wrapcheck // the caller says what failed
	}
	order, err := p.Order.Commit()
	next.Order = &order
	return next, err //nolint:wrapcheck // the caller says what failed
}
