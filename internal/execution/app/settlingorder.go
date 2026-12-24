package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var (
	// ErrOrderOpen reports an order that can't be settled by the owner's word, since
	// the broker still has it open, or may have: it is still being placed, or no
	// comparison has shown for long enough that the broker doesn't know it.
	ErrOrderOpen = errors.New("the order may still be open at the broker")
	// ErrFillMayBeMissing reports an order that can't be settled by the owner's word
	// since a fill of it that nobody reported would explain what the account holds
	// (execution.Books.MayHaveFilled): its money is spent, not free.
	ErrFillMayBeMissing = errors.New("the account doesn't add up without a fill of the order that wasn't reported")
	// ErrInvalidUnits reports a number of units below none.
	ErrInvalidUnits = errors.New("the owner's own units can't be fewer than none")
)

// OwnersWord is what the owner says to settle an order.
type OwnersWord struct {
	// Session is the ID of the owner's session, which the caller authenticated.
	Session fiefsapp.OwnerSessionID
	// OwnUnits are the units of the order's instrument that the owner holds in the
	// account outside any fief. The broker doesn't tell them from the fiefs'.
	OwnUnits kernel.Quantity
}

// SettleOrder settles an order the broker says nothing more of, on the word of the
// owner, who looked it up there: one whose placing was never answered and that the
// broker may have forgotten since (PlacementUnknown), one it no longer knows though
// it is open here, and one whose cancel is confirmed and that lacks fills. It ends
// at what is booked, and what its reservation still holds is released.
//
// Money is released only for an order that can neither be open nor have been filled
// further. So it first books what the broker reported of the account, and it fails
//
//   - with ErrOrderOpen while the order may be open: while its call is under way,
//     while the broker lists it as open, and until the comparisons have confirmed,
//     over GatewayParams.Patience and up to the latest, that the broker doesn't
//     know it or that its fills are missing. That it isn't on the list now says
//     nothing, since the list lags;
//   - with ErrFillMayBeMissing while a fill nobody reported would explain what the
//     account holds, or what the broker's list says is filled;
//   - with ErrFillKept while a fill reported for the order is kept.
//
// The broker is asked to cancel the order all the same before anything is released.
// One the broker's list shows done after all ends by what the list says of it, and
// nothing that was filled is released.
//
// It fails with fiefs.ErrOwnerNeeded without the owner's session. A fill that comes
// after all is still booked.
func (g *Gateway) SettleOrder(ctx context.Context, id execution.IntentID, word *OwnersWord) error {
	if _, err := word.Session.Actor(); err != nil {
		return fmt.Errorf("settling an order: %w", err)
	}
	if word.OwnUnits.Sign() < 0 {
		return fmt.Errorf("settling an order: %w", ErrInvalidUnits)
	}
	if err := g.settleOrder(ctx, id, word); err != nil {
		return fmt.Errorf("settling an order: %w", err)
	}
	return g.bookAccount(ctx, id)
}

// bookAccount books what waits of the account of the intent's order. An event of another
// account that can't be booked has nothing to do with the order, and neither has an order
// of a halted fief that can't be cancelled: the next run says so, and tries again.
func (g *Gateway) bookAccount(ctx context.Context, id execution.IntentID) error {
	pl, err := g.store.Placement(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the placement: %w", err)
	}
	return g.bookOf(ctx, func(r *Received) bool { return r.Account == pl.Account }).unbooked
}

// settleOrder stores what SettleOrder has to, to be booked.
func (g *Gateway) settleOrder(ctx context.Context, id execution.IntentID, word *OwnersWord) error {
	pl, err := g.heard(ctx, id)
	if err != nil {
		return err
	}
	found, err := g.doneOrders(ctx, &pl)
	if err != nil {
		return err
	}
	if len(found) > 0 && pl.State == PlacementUnknown {
		// The broker's answer, after all.
		_, err = g.lookUp(ctx, &pl)
		return err
	}
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	return g.settleAs(ctx, &pl, &p, found, word)
}

// settleAs settles the order of p, found being what the broker's list has under its
// reference, all of it done. More than one order there means that a request landed later
// than the broker promises: what they filled counts together, and has to add up with
// what the account holds.
func (g *Gateway) settleAs(ctx context.Context, pl *Placement, p *Placed, found []execution.ReportedOrder, word *OwnersWord) error {
	confirmed, known := p.Order != nil && p.Order.Confirmed(), p.asOne(found)
	if known != nil && !confirmed {
		if len(found) > 1 {
			if err := g.checkSeveral(ctx, pl, p, known, word.OwnUnits); err != nil {
				return err
			}
		}
		return g.endUnreported(ctx, pl, p, known, word.Session)
	}
	// One that lacks no fill is the ledger's to refuse.
	if !confirmed || p.Order.Pending().Sign() > 0 {
		if err := g.checkOver(ctx, pl, p, known, word.OwnUnits); err != nil {
			return err
		}
	}
	if confirmed {
		_, err := g.ledger.SettleAtBooked(ctx, p.Intent.ID, word.Session)
		return err
	}
	return g.endUnreported(ctx, pl, p, nil, word.Session)
}

// asOne returns the orders the broker has under the reference of p's as one, with all
// that they filled, nil for none.
func (p *Placed) asOne(found []execution.ReportedOrder) *execution.ReportedOrder {
	if len(found) == 0 {
		return nil
	}
	one := found[0]
	for i := range found[1:] {
		one.Filled = one.Filled.Add(found[1+i].Filled)
	}
	if len(found) > 1 && p.Order != nil && p.Order.BrokerID != "" {
		one.BrokerID = p.Order.BrokerID
	}
	return &one
}

// checkSeveral fails with ErrFillMayBeMissing unless what several orders under p's
// reference filled, known, fits its intent, and explains what the account holds.
func (g *Gateway) checkSeveral(ctx context.Context, pl *Placement, p *Placed, known *execution.ReportedOrder, own kernel.Quantity) error {
	unbooked := known.Filled
	if p.Order != nil {
		unbooked = unbooked.Sub(p.Order.Filled())
	}
	if known.Filled.Cmp(p.Intent.Quantity) > 0 || unbooked.Sign() < 0 {
		return ErrFillMayBeMissing
	}
	return g.checkUnits(ctx, pl.Account, pl.Ref, own, unbooked)
}

// heard returns the intent's placement once all that the broker reported by now is
// booked.
func (g *Gateway) heard(ctx context.Context, id execution.IntentID) (Placement, error) {
	pl, err := g.store.Placement(ctx, id)
	if err != nil {
		return Placement{}, fmt.Errorf("reading the placement: %w", err)
	}
	if _, err = g.receive(ctx, pl.Account); err != nil {
		return Placement{}, fmt.Errorf("reading the events: %w", err)
	}
	if bad := g.bookAccount(ctx, id); bad != nil {
		return Placement{}, bad
	}
	if pl, err = g.store.Placement(ctx, id); err != nil {
		return Placement{}, fmt.Errorf("reading the placement: %w", err)
	}
	return pl, nil
}

// checkOver fails unless the order can neither be open nor have been filled past
// what is booked (SettleOrder), known being what the broker's list has of it, if
// anything. Then it asks the broker to cancel it once more, and fails if that does.
func (g *Gateway) checkOver(ctx context.Context, pl *Placement, p *Placed, known *execution.ReportedOrder, own kernel.Quantity) error {
	if err := g.ledger.noneKept(ctx, pl.Fief, p.names); err != nil {
		return err
	}
	var filled kernel.Quantity
	if p.Order != nil {
		filled = p.Order.Filled()
	}
	if known != nil && known.Filled.Cmp(filled) > 0 {
		return ErrFillMayBeMissing
	}
	latest, err := g.store.Latest(ctx, pl.Account)
	if err != nil {
		return fmt.Errorf("reading the latest comparison: %w", err)
	}
	// One that may have begun before the order last changed, or read lists that didn't show
	// that yet, may have found what was so of an earlier attempt.
	since := pl.Changed.Add(g.params.Lag + g.params.Settle)
	if latest.Last.Failed != "" || latest.Last.Started.Before(since) || !foundOver(latest.Last.Findings, pl.Intent) {
		return ErrOrderOpen
	}
	if err := g.cancel(ctx, pl.order()); err != nil {
		return err
	}
	return g.checkUnits(ctx, pl.Account, pl.Ref, own, kernel.Quantity{})
}

// foundOver says whether the findings of a comparison confirm that the broker
// doesn't know the intent's order, or that a cancel left fills missing.
func foundOver(findings []execution.Finding, id execution.IntentID) bool {
	for i := range findings {
		f := &findings[i]
		over := f.Kind == execution.DiffUnknownOrder || f.Kind == execution.DiffMissingFill
		if f.Intent == id && over && f.Confirmed {
			return true
		}
	}
	return false
}

// checkUnits fails with ErrFillMayBeMissing unless the account's units add up
// without a fill of the order of ref but those booked and the unbooked units.
func (g *Gateway) checkUnits(ctx context.Context, account ledger.AccountID, ref execution.ClientRef, own, unbooked kernel.Quantity) error {
	at := g.now().UTC()
	books, err := g.books(ctx, account, at)
	if err != nil {
		return err
	}
	figures, err := g.figures(ctx, account, books, at)
	if err != nil {
		return err
	}
	if books.MayHaveFilled(ref, figures, own, unbooked) {
		return ErrFillMayBeMissing
	}
	return nil
}

// doneOrders returns every order the broker knows under the placement's reference, and
// fails with ErrOrderOpen when one is open or still being placed.
func (g *Gateway) doneOrders(ctx context.Context, pl *Placement) ([]execution.ReportedOrder, error) {
	if pl.State == PlacementSending {
		return nil, ErrOrderOpen
	}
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
	return orders, checkOrders(orders)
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
