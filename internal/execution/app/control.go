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
// transaction (execution.ChangeMode, D-268, D-269). account says whether the fief's
// account has a trading connection now, which decides the modes it can have.
// Moving out of manual fails with execution.ErrIntentWaits while an intent
// awaits the owner; the fief's lock keeps one from being reserved meanwhile.
func (l *BudgetLedger) ChangeMode(ctx context.Context, fief fiefs.ID, to fiefs.Mode, account fiefs.Connection, by fiefs.Approval) (Outcome, error) {
	return l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		next, moved, err := execution.ChangeMode(&s.was.Fief, to, account, by, intentsOf(open))
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.next = next
		s.decide(&fiefsapp.Decision{Event: fiefs.EventChangeMode, Approval: by, Connection: account})
		for i := range moved {
			// Only an intent not yet routed moves, so it has no order.
			s.changed = append(s.changed, Placed{Intent: moved[i]})
		}
		return nil
	})
}

// ChangeSettings changes a fief's gains setting, ceiling and drawdown limit, on
// the owner's approval by when it loosens one (fiefs.Fief.ChangeSettings,
// D-265). A narrowed drawdown limit needs the fief's peak and value, which are
// read here: a fief already past it is suspended at once, and the check says to
// raise an attention item.
func (l *BudgetLedger) ChangeSettings(ctx context.Context, fief fiefs.ID, to *fiefs.Settings, by fiefs.Approval) (Outcome, fiefs.DrawdownCheck, error) {
	var check fiefs.DrawdownCheck
	out, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		// Without them the domain still takes every change that doesn't need them.
		var now *fiefs.Valuation
		v, unvalued := l.money.Valuation(ctx, s.was)
		if unvalued == nil {
			now = &v
		}
		next, found, err := s.was.Fief.ChangeSettings(to, by, now)
		if err != nil {
			return fmt.Errorf("the fief: %w", errors.Join(err, unvalued))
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

// ErrKillNotStored reports a kill that couldn't be stored, so it doesn't stand,
// whatever fiefs it suspended.
var ErrKillNotStored = errors.New("the kill isn't stored")

// Kill suspends every active fief in scope and says, for each fief in it, which
// orders to cancel (D-245). It sells nothing. Each fief is a transaction of its
// own, so one that fails, as one whose rows can't be read does, keeps none of the
// others going: the error names those that failed. Their orders are in the
// outcomes all the same, read apart from the fief, so the caller has every
// outcome's orders cancelled whatever the error. Killing again is safe.
//
// The kill is stored first, in a transaction of its own, and stands until
// ClearKill, whatever its scope (P-86): no fief in it is approved, activated or
// reapproved, no intent of one is reserved and none of an agent's is routed
// meanwhile, so a fief that this doesn't find active can't become so. A scope of
// an agent and a sleeve at once fails with fiefsapp.ErrInvalidScope. One that
// isn't stored fails with ErrKillNotStored, and has to be repeated.
func (l *BudgetLedger) Kill(ctx context.Context, scope fiefsapp.Scope) (map[fiefs.ID]Outcome, error) {
	if err := scope.Check(); err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	var failed []error
	// One that can't be stored still suspends the fiefs it finds.
	if err := l.setKill(ctx, &fiefsapp.KillChange{Scope: scope, Stands: true, At: l.now().UTC()}); err != nil {
		failed = append(failed, fmt.Errorf("%w: %w", ErrKillNotStored, err))
	}
	ids, err := l.fiefs.InScope(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("killing: %w", errors.Join(append(failed, err)...))
	}
	out := make(map[fiefs.ID]Outcome, len(ids))
	for _, id := range ids {
		killed, err := l.Suspend(ctx, id, fiefs.SuspensionKill)
		if err != nil {
			var unlisted error
			killed.OpenOrders, unlisted = l.openOrders(ctx, id)
			failed = append(failed, fmt.Errorf("killing fief %s: %w", id, errors.Join(err, unlisted)))
		}
		out[id] = killed
	}
	return out, errors.Join(failed...)
}

// openOrders returns the orders of a fief that couldn't be suspended. The kill
// stands by then, so its agent gets no other.
func (l *BudgetLedger) openOrders(ctx context.Context, fief fiefs.ID) (OpenOrders, error) {
	open, err := l.store.OpenOrders(ctx, fief)
	if err != nil {
		return OpenOrders{NotListed: []OpenOrder{{}}}, fmt.Errorf("reading its open orders: %w", err)
	}
	return open, nil
}

// ClearKill ends the kill of the scope on the owner's approval by, and no other:
// a fief under two stays killed until both are cleared. It activates no fief: each
// stays suspended until the owner approves it again (Reapprove), which is another
// approval. It fails with fiefsapp.ErrFiefActive while a fief in the scope is still
// active, which a kill that failed for it leaves behind. With no such kill it
// changes nothing.
func (l *BudgetLedger) ClearKill(ctx context.Context, scope fiefsapp.Scope, by fiefs.Approval) error {
	if by == "" {
		return fmt.Errorf("clearing a kill: %w", fiefs.ErrApprovalNeeded)
	}
	if err := scope.Check(); err != nil {
		return fmt.Errorf("clearing a kill: %w", err)
	}
	if err := l.setKill(ctx, &fiefsapp.KillChange{Scope: scope, Approval: by, At: l.now().UTC()}); err != nil {
		return fmt.Errorf("clearing a kill: %w", err)
	}
	return nil
}

// Revoke withdraws a fief's authority for good (fiefs.Fief.Revoke). Its
// holdings pass to the owner once its orders are done and settled (HandOver).
// Only the owner revokes one: ownerSession is the ID of their session, which the
// caller authenticated (fiefsapp.OwnerSessionID), and it fails with
// fiefs.ErrOwnerNeeded without.
func (l *BudgetLedger) Revoke(ctx context.Context, fief fiefs.ID, ownerSession fiefsapp.OwnerSessionID) (Outcome, error) {
	by, err := ownerSession.Actor()
	if err != nil {
		return Outcome{}, fmt.Errorf("revoking a fief: %w", err)
	}
	return l.change(ctx, fief, func(_ context.Context, s *step) error {
		next, err := s.was.Fief.Revoke(by)
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.next, s.event, s.session = next, string(fiefs.EventRevoke), ownerSession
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
// what of a top-up stays in the sleeve, and fails with fiefsapp.ErrSleeveCash
// for one while the sleeve's leases are more than its cash (D-238). The mode and settings r carries are kept
// with its approval as one decision (D-267, D-270). The fief's peak and value are
// read here, so r.Now is ignored, and a drawdown limit the domain doesn't find
// wide enough for them fails with fiefs.ErrLimitNotWider.
//
// No intent waits then: what suspended the fief released its agent's, and a
// sell-all's still open fails it with fiefs.ErrNotSettled. While a kill stands over
// the fief it fails with fiefsapp.ErrKilled (P-86).
func (l *BudgetLedger) Reapprove(ctx context.Context, fief fiefs.ID, r *fiefs.Reactivation) (kernel.Money, error) {
	var rest kernel.Money
	_, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		now, err := l.money.Valuation(ctx, s.was)
		if err != nil {
			return fmt.Errorf("valuing the fief: %w", err)
		}
		asked := *r
		asked.Now = &now
		next, did, err := s.was.Fief.ReapproveWith(&asked, ordersOf(open))
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		if r.TopUp.Sign() > 0 {
			if err := l.money.CheckTopUp(ctx, s.was); err != nil {
				return fmt.Errorf("topping up: %w", err)
			}
		}
		s.next, rest, s.value = next, did.Rest, fiefsapp.ValueAround(&now, &did.Now)
		s.decide(&fiefsapp.Decision{Event: fiefs.EventReapprove, Approval: r.Approval, Connection: r.Account})
		return nil
	})
	if err != nil {
		return kernel.Money{}, err
	}
	return rest, nil
}

// setKill stores k with its event, unless the kill is so already.
func (l *BudgetLedger) setKill(ctx context.Context, k *fiefsapp.KillChange) error {
	return l.fiefs.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the caller says what failed
		changed, err := l.fiefs.SetKill(ctx, k)
		if err != nil || !changed {
			return err //nolint:wrapcheck // the caller says what failed
		}
		kind := "kill.cleared"
		if k.Stands {
			kind = "kill.stands"
		}
		return l.publish(ctx, []fiefsapp.Event{{Kind: kind, Scope: k.Scope, Approval: k.Approval, At: k.At}})
	})
}
