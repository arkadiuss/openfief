package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// ErrOrderOpen reports an order that can't be settled by the owner's word, since
// the broker still has it open, or it is still being placed.
var ErrOrderOpen = errors.New("the order may still be open at the broker")

// SettleOrder settles an order the broker says nothing more of, on the word of the
// owner, who looked it up there: one whose placing was never answered and that the
// broker may have forgotten since (PlacementUnknown), and one it no longer knows
// though it is open here. It ends at what is booked, and what its reservation still
// holds is released. An order whose cancel is confirmed and that lacks fills is
// settled as BudgetLedger.SettleAtBooked does.
//
// It asks the broker first. It fails with ErrOrderOpen while an order may be open,
// and goes by what the broker says of one it knows after all. ownerSession is the
// ID of the owner's session, which the caller authenticated, and it fails with
// fiefs.ErrOwnerNeeded without. A fill that comes after all is still booked.
func (g *Gateway) SettleOrder(ctx context.Context, id execution.IntentID, ownerSession fiefsapp.OwnerSessionID) error {
	if _, err := ownerSession.Actor(); err != nil {
		return fmt.Errorf("settling an order: %w", err)
	}
	if err := g.settleOrder(ctx, id, ownerSession); err != nil {
		return fmt.Errorf("settling an order: %w", err)
	}
	return g.book(ctx)
}

// settleOrder stores what SettleOrder has to, to be booked.
func (g *Gateway) settleOrder(ctx context.Context, id execution.IntentID, ownerSession fiefsapp.OwnerSessionID) error {
	pl, err := g.store.Placement(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the placement: %w", err)
	}
	if pl.State == PlacementSending {
		return ErrOrderOpen
	}
	known, err := g.doneOrder(ctx, &pl)
	if err != nil {
		return err
	}
	if known != nil && pl.State == PlacementUnknown {
		// The broker's answer, after all.
		_, err = g.lookUp(ctx, &pl)
		return err
	}
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if p.Order != nil && p.Order.Confirmed() {
		_, err = g.ledger.SettleAtBooked(ctx, id, ownerSession)
		return err
	}
	return g.endUnreported(ctx, &pl, &p, known, ownerSession)
}

// doneOrder returns the placement's order as the broker has it, nil when it knows
// none, and fails with ErrOrderOpen when it is open.
func (g *Gateway) doneOrder(ctx context.Context, pl *Placement) (*execution.ReportedOrder, error) {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	orders, err := g.broker.Orders(call, pl.Account, []execution.ClientRef{pl.Ref})
	if err != nil {
		return nil, fmt.Errorf("asking the broker about the order: %w", err)
	}
	for i := range orders {
		if orders[i].State == execution.ReportedOpen {
			return nil, ErrOrderOpen
		}
	}
	if len(orders) == 0 {
		return nil, nil //nolint:nilnil // the broker knows none, which is no error
	}
	return &orders[0], nil
}

// endUnreported stores the end of the order the owner settles: at what the broker
// says of it, at what is booked when it knows it no more, or, when nobody ever
// heard of one, as never placed.
func (g *Gateway) endUnreported(
	ctx context.Context, pl *Placement, p *Placed, known *execution.ReportedOrder, ownerSession fiefsapp.OwnerSessionID,
) error {
	at := g.now().UTC()
	return g.inTx(ctx, func(ctx context.Context) error {
		e := notSent(pl.Ref, &p.Intent)
		if o := p.Order; o != nil {
			if known == nil {
				known = &execution.ReportedOrder{BrokerID: o.BrokerID}
			}
			e = doneWith(&execution.Sent{Ref: pl.Ref, Quantity: p.Intent.Quantity, Limit: p.Intent.Limit, Filled: o.Filled()}, known)
			e.Reference = "openfief:owner"
		} else if ended, err := g.store.End(ctx, pl, PlacementWithdrawn, at); err != nil || !ended {
			return errors.Join(err, notEnded(ended))
		}
		if err := g.store.Receive(ctx, pl.Account, &Reading{Events: []BrokerEvent{*e}}, at); err != nil {
			return fmt.Errorf("storing the end of the order: %w", err)
		}
		return g.publish(ctx, &fiefsapp.Event{
			Kind: "order.settled_by_owner", Fief: pl.Fief, Intent: string(pl.Intent), Session: ownerSession, At: at,
		})
	})
}

// notEnded is ErrOrderOpen unless the placement ended.
func notEnded(ended bool) error {
	if ended {
		return nil
	}
	return ErrOrderOpen
}
