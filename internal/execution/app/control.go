package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// ChangeMode changes a fief's mode, on the owner's approval by when it is
// raised, and moves or releases the intents not yet routed in the same
// transaction (execution.ChangeMode, P-75). on says whether the fief's account
// has a trading connection. Which modes that allows, and that no intent may
// wait when a fief leaves manual, is execution.ChangeMode's to say, given the
// open intents under the fief's lock; until it does, on is only kept with the
// decision.
func (l *BudgetLedger) ChangeMode(ctx context.Context, fief fiefs.ID, to fiefs.Mode, by fiefs.Approval, on fiefsapp.Connection) (Outcome, error) {
	if err := on.Check(); err != nil {
		return Outcome{}, fmt.Errorf("changing the mode: %w", err)
	}
	return l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		next, moved, err := execution.ChangeMode(&s.was.Fief, to, by, intentsOf(open))
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.next = next
		s.decide(&fiefsapp.Decision{Event: fiefs.EventChangeMode, Approval: by, Connection: on})
		for i := range moved {
			// Only an intent not yet routed moves, so it has no order.
			s.changed = append(s.changed, Placed{Intent: moved[i]})
		}
		return nil
	})
}

// ChangeSettings changes a fief's gains setting, ceiling and drawdown limit, on
// the owner's approval by when it loosens one (fiefs.Fief.ChangeSettings,
// D-265). now is the fief's peak and value, which a narrowed drawdown limit
// needs: a fief already past it is suspended at once, and the check says to
// raise an attention item.
func (l *BudgetLedger) ChangeSettings(ctx context.Context, fief fiefs.ID, to *fiefs.Settings, by fiefs.Approval, now *fiefs.Valuation) (Outcome, fiefs.DrawdownCheck, error) {
	var check fiefs.DrawdownCheck
	out, err := l.change(ctx, fief, func(_ context.Context, s *step) error {
		next, found, err := s.was.Fief.ChangeSettings(to, by, now)
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		check = found
		s.next = next
		s.decide(&fiefsapp.Decision{Event: fiefs.EventChangeSettings, Approval: by})
		return nil
	})
	if err != nil {
		return Outcome{}, fiefs.DrawdownCheck{}, err
	}
	return out, check, nil
}

// Suspend suspends an active fief for the cause why, as the drawdown limit and
// reconciliation will ask. A fief that isn't active keeps its state and its
// cause.
func (l *BudgetLedger) Suspend(ctx context.Context, fief fiefs.ID, why fiefs.Suspension) (Outcome, error) {
	return l.change(ctx, fief, func(_ context.Context, s *step) error {
		if s.was.Fief.State != fiefs.StateActive {
			s.same = true
			return nil
		}
		next, err := s.was.Fief.Suspend(why)
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.next, s.event = next, string(fiefs.EventSuspend)
		return nil
	})
}

// Kill suspends every active fief in scope and says, for each fief in it, which
// orders to cancel (D-245). It sells nothing. Each fief is a transaction of its
// own, so one that fails keeps none of the others going: the error names those
// that failed, and the outcomes are those of the rest. Killing again is safe.
func (l *BudgetLedger) Kill(ctx context.Context, scope fiefsapp.Scope) (map[fiefs.ID]Outcome, error) {
	ids, err := l.fiefs.InScope(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	out := make(map[fiefs.ID]Outcome, len(ids))
	var failed []error
	for _, id := range ids {
		killed, err := l.Suspend(ctx, id, fiefs.SuspensionKill)
		if err != nil {
			failed = append(failed, fmt.Errorf("killing fief %s: %w", id, err))
			continue
		}
		out[id] = killed
	}
	return out, errors.Join(failed...)
}

// Revoke withdraws a fief's authority for good (fiefs.Fief.Revoke). Its
// holdings pass to the owner once its orders are done and settled (HandOver).
func (l *BudgetLedger) Revoke(ctx context.Context, fief fiefs.ID) (Outcome, error) {
	return l.change(ctx, fief, func(_ context.Context, s *step) error {
		next, err := s.was.Fief.Revoke()
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.next, s.event = next, string(fiefs.EventRevoke)
		return nil
	})
}

// HandOver passes a revoked fief's holdings to the owner and returns them
// (fiefs.Fief.HandOver). It fails with fiefs.ErrNotSettled while an order isn't
// confirmed done or a reservation is open. Handing over again returns the same.
func (l *BudgetLedger) HandOver(ctx context.Context, fief fiefs.ID) (fiefs.Holdings, error) {
	var held fiefs.Holdings
	_, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		s.same = !s.was.Fief.HandedOverAt.IsZero()
		if s.next, held, err = s.was.Fief.HandOver(l.now().UTC(), ordersOf(open)); err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.lots, s.event = nil, "hand_over"
		return nil
	})
	if err != nil {
		return fiefs.Holdings{}, err
	}
	return held, nil
}

// Reapprove makes a suspended fief active again on the owner's approval of r
// (fiefs.Fief.ReapproveWith), once its orders are done and settled. It returns
// what of a top-up stays in the sleeve. The mode and settings it carries are kept
// with its approval as one decision (D-267); on is as for ChangeMode.
func (l *BudgetLedger) Reapprove(ctx context.Context, fief fiefs.ID, r *fiefs.Reactivation, on fiefsapp.Connection) (kernel.Money, error) {
	if err := on.Check(); err != nil {
		return kernel.Money{}, fmt.Errorf("reapproving the fief: %w", err)
	}
	var rest kernel.Money
	_, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		if s.next, rest, err = s.was.Fief.ReapproveWith(r, ordersOf(open)); err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.decide(&fiefsapp.Decision{Event: fiefs.EventReapprove, Approval: r.Approval, Connection: on})
		return nil
	})
	if err != nil {
		return kernel.Money{}, err
	}
	return rest, nil
}
