package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// asked is why an order is to be cancelled, and in which of the owner's sessions they
// asked for it, if they did. because is the cause in a word of an audit entry where the event
// doesn't say it.
type asked struct {
	event   execution.Event
	because string
	session fiefsapp.OwnerSessionID
}

// stopped is an order cancelled since its fief is stopped, by a kill or for another cause.
func stopped() asked { return asked{event: execution.EventKill} }

// voided is an order that was never tried and is withdrawn since its approval is void, by why:
// it ends as an expired one does.
func voided(why fiefs.Voiding) asked {
	return asked{event: execution.EventExpire, because: string(why)}
}

// why returns why e cancels its order.
func (e *ending) why() asked { return asked{event: e.event, session: e.session} }

// by returns who asked for the cancel, when the owner didn't: only an agent withdraws an
// order, and the core stops the orders of a fief and those that expire.
func (a asked) by() fiefsapp.Party {
	if a.event == execution.EventCancel && a.session == "" {
		return fiefsapp.PartyAgent
	}
	return fiefsapp.PartyCore
}

// cause is why in a word of an event: a kill's is a halt, since any other suspension stops
// a fief's orders the same way.
func (a asked) cause() string {
	if a.because != "" {
		return a.because
	}
	if a.event == execution.EventKill {
		return "halt"
	}
	return string(a.event)
}

// causeAgentLost says in an event that an order ends since its agent is gone or another one by now.
const causeAgentLost = "agent_lost"

// ask stores that the order is to be cancelled, with its event, unless it is stored
// already: both or neither. It asks the broker nothing.
func (g *Gateway) ask(ctx context.Context, o OrderKey, why asked, at time.Time) error {
	err := g.inTx(ctx, func(ctx context.Context) error {
		first, err := g.store.Request(ctx, o, why.event, at)
		if err != nil || !first {
			return err //nolint:wrapcheck // wrapped below
		}
		p, err := g.store.PlacementOf(ctx, o.Ref)
		if err != nil && !errors.Is(err, ErrNoPlacement) {
			return fmt.Errorf("reading the placement: %w", err)
		}
		e := &fiefsapp.Event{
			Kind: fiefsapp.KindOrderCancelRequested, Fief: p.Fief, Intent: string(p.Intent), Account: o.Account,
			Cause: why.cause(), Session: why.session, By: why.by(), At: at,
		}
		if e.Intent == "" {
			e.Order = string(o.Ref)
		}
		return g.publish(ctx, e)
	})
	if err != nil {
		return fmt.Errorf("asking for the cancel: %w", err)
	}
	return nil
}

// sending announces that the attempt a is about to go to the broker, in the transaction
// that stores it: no order goes out without its entry in the audit log (D-250). One that is
// stopped goes nowhere.
func (g *Gateway) sending(ctx context.Context, a *attempt) error {
	if a.stopped {
		return nil
	}
	return g.publish(ctx, &fiefsapp.Event{Kind: fiefsapp.KindOrderSending, Fief: a.Fief, Intent: string(a.Intent), At: a.Began})
}
