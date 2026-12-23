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
	return l.change(ctx, fief, func(_ context.Context, s *step) error { return s.suspend(why) })
}

// suspend suspends the fief if it is active, and changes nothing otherwise.
func (s *step) suspend(why fiefs.Suspension) error {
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
}

// kill does to the fief what a kill does (D-245, D-275): it suspends an active
// one, whose agent's intents not yet routed halt then releases, and voids the
// approval of one not yet active. Any other has no authority left to take.
func (s *step) kill() error {
	if s.was.Fief.State != fiefs.StateApproved {
		return s.suspend(fiefs.SuspensionKill)
	}
	next, err := s.was.Fief.VoidApproval(fiefs.VoidingKill)
	if err != nil {
		return fmt.Errorf("the fief: %w", err)
	}
	s.next, s.event, s.voiding = next, string(fiefs.EventVoidApproval), fiefs.VoidingKill
	return nil
}

// Kill takes the authority of every fief in scope and says, for each, which orders
// to cancel (D-245, D-275): an active fief is suspended, its agent's intents not
// yet routed are released, those waiting for the owner included, and a fief
// approved and not yet active goes back to proposed. It sells nothing.
//
// All of it, and the kill itself, which stands until ClearKill whatever its scope,
// is one transaction, so nobody sees half a kill. No fief in it is approved,
// activated or reapproved, no intent of one is reserved and none of an agent's is
// routed meanwhile, so a fief that this doesn't find with authority can't get it. A
// scope of an agent and a sleeve at once fails with fiefsapp.ErrInvalidScope.
//
// Each fief is a savepoint in it, so one that fails, as one whose rows can't be
// read does, holds up none of the others: they are killed, and the error names
// those that failed, which have an outcome with no Fief. Their orders are in it all
// the same, read apart from the fief. When the whole transaction fails nothing is
// killed and no outcome has a Fief. So the caller has every outcome's orders
// cancelled whatever the error, and kills again after one, which is safe.
func (l *BudgetLedger) Kill(ctx context.Context, scope fiefsapp.Scope) (map[fiefs.ID]Outcome, error) {
	if err := scope.Check(); err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	var (
		out    = map[fiefs.ID]Outcome{}
		failed []error
	)
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		// One that can't be stored still stops the fiefs it finds.
		if err := l.setKill(ctx, &fiefsapp.KillChange{Scope: scope, Stands: true, At: l.now().UTC()}); err != nil {
			failed = append(failed, fmt.Errorf("storing the kill: %w", err))
		}
		ids, err := l.fiefs.InScope(ctx, scope)
		if err != nil {
			return err //nolint:wrapcheck // wrapped below
		}
		for _, id := range ids {
			if out[id], err = l.killOne(ctx, id); err != nil {
				failed = append(failed, fmt.Errorf("killing fief %s: %w", id, err))
			}
		}
		return nil
	})
	if err != nil {
		for id, o := range out {
			out[id] = Outcome{OpenOrders: o.OpenOrders}
		}
		return out, fmt.Errorf("killing: %w", errors.Join(append(failed, err)...))
	}
	return out, errors.Join(failed...)
}

// killOne kills one fief in the kill's transaction, which has the lock of its
// scope. It asks for no other scope's: a kill of one that overlaps would wait for
// this one's while this one waits for its. It needs none, since it gives nothing
// authority.
func (l *BudgetLedger) killOne(ctx context.Context, fief fiefs.ID) (Outcome, error) {
	unasked := func(context.Context, fiefs.ID) (fiefsapp.Standing, error) { return nil, nil }
	killed, err := l.changeUnder(ctx, fief, unasked, func(_ context.Context, s *step) error { return s.kill() })
	if err != nil {
		var unlisted error
		killed.OpenOrders, unlisted = l.openOrders(ctx, fief)
		return killed, errors.Join(err, unlisted)
	}
	return killed, nil
}

// openOrders returns the orders of a fief that couldn't be killed. The kill
// stands by then, so its agent gets no other. It is a savepoint too, so that a
// table it can't read doesn't undo the kill.
func (l *BudgetLedger) openOrders(ctx context.Context, fief fiefs.ID) (OpenOrders, error) {
	var open OpenOrders
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		var err error
		open, err = l.store.OpenOrders(ctx, fief)
		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return OpenOrders{NotListed: []OpenOrder{{}}}, fmt.Errorf("reading its open orders: %w", err)
	}
	return open, nil
}

// ClearKill ends the kill of the scope on the owner's approval by, and no other:
// a fief under two stays killed until both are cleared. It activates no fief: each
// stays suspended until the owner approves it again (Reapprove), which is another
// approval. It fails with fiefsapp.ErrFiefActive while a fief in the scope is still
// active or approved, which a kill that failed for it leaves behind. With no such kill it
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
// the fief it fails with fiefsapp.ErrKilled (D-275).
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
