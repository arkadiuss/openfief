package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var (
	// ErrOrderOpen reports an order that can't be settled by the owner's word, since
	// the broker still has it open, or may have: it is still being placed, or no
	// comparison has shown for long enough that the broker doesn't know it.
	ErrOrderOpen = errors.New("the order may still be open at the broker")
	// ErrFillMayBeMissing reports orders that can't be settled by the owner's word since
	// the account isn't what the ledger says without a fill of theirs that nobody
	// reported (execution.Books.AddsUp): the money may be spent, not free.
	ErrFillMayBeMissing = errors.New("the account doesn't add up without a fill that wasn't reported")
	// ErrSettleTogether reports orders that can only be settled together with others of
	// the same instrument on the account that nobody can account for either
	// (execution.Books.Beside).
	ErrSettleTogether = errors.New("other orders of the instrument that nobody can account for have to be settled in the same step")
	// ErrSettleApart reports orders that aren't of one instrument on one account.
	ErrSettleApart = errors.New("only orders of one instrument on one account can be settled together")
)

// settling is an order the owner settles: how it was placed, what the ledger has of it and
// what the broker's list has under its reference, all of it done.
type settling struct {
	pl    Placement
	p     Placed
	found []execution.ReportedOrder
}

// refsOf returns the references of the orders.
func refsOf(orders []settling) []execution.ClientRef {
	out := make([]execution.ClientRef, 0, len(orders))
	for i := range orders {
		out = append(out, orders[i].pl.Ref)
	}
	return out
}

// SettleOrders settles orders the broker says nothing more of, on the word of the owner,
// who looked each of them up there and states that it didn't fill further than is booked
// (D-279, D-292). They are of one instrument on one account, and settled in one step: one
// whose placing was never answered and that the broker may have forgotten since
// (PlacementUnknown), one it no longer knows though it is open here, and one whose cancel is
// confirmed and that lacks fills. Each ends at what is booked, and what its reservation
// still holds is released. The word is kept, for the approval that makes the fief active
// again to name (ByHand), and a fief of theirs that is still active is suspended in the
// same step, its agent's orders to be cancelled by the next run. session is the ID of the
// owner's session, which the caller authenticated.
//
// Money is released only for orders that can neither be open nor have been filled
// further. So it first books what the broker reported of the account, and it fails, with
// nothing settled,
//
//   - with ErrOrderOpen while one may be open: while its call is under way, while the
//     broker lists it as open, and until the comparisons have confirmed, over
//     GatewayParams.Patience and up to the latest, that the broker doesn't know it or that
//     its fills are missing. That it isn't on the list now says nothing, since the list
//     lags;
//   - with ErrSettleTogether while the ledger has another order of the instrument on the
//     account that nobody can account for: a buy and a sale could each hide the other's
//     fill;
//   - with ErrFillMayBeMissing while the account's units of the instrument and its cash in
//     the currency aren't what the ledger says, the orders taken as unfilled, or while the
//     broker's list says more is filled;
//   - with ErrFillKept while a fill reported for one is kept.
//
// The broker is asked to cancel each order all the same before anything is released.
// One the broker's list shows done after all ends by what the list says of it, not by the
// owner's word, and nothing that was filled is released. It ends only once nothing keeps
// the others from being settled. Where the list has several orders under its reference, it
// is the owner's word that they count together, and it is kept.
//
// It fails with fiefs.ErrOwnerNeeded without the owner's session. A fill that comes
// after all is still booked.
func (g *Gateway) SettleOrders(ctx context.Context, ids []execution.IntentID, session fiefsapp.OwnerSessionID) error {
	if _, err := session.Actor(); err != nil {
		return fmt.Errorf("settling orders: %w", err)
	}
	ids = slices.Clone(ids)
	slices.Sort(ids)
	if ids = slices.Compact(ids); len(ids) == 0 {
		return nil
	}
	if err := g.settleAll(ctx, ids, session); err != nil {
		return fmt.Errorf("settling orders: %w", err)
	}
	return g.bookAccount(ctx, ids[0])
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

// settleAll stores what SettleOrders has to, to be booked.
func (g *Gateway) settleAll(ctx context.Context, ids []execution.IntentID, session fiefsapp.OwnerSessionID) error {
	if err := g.hear(ctx, ids[0]); err != nil {
		return err
	}
	all, err := g.toSettle(ctx, ids)
	if err != nil {
		return err
	}
	var unknown, listed []settling
	for i := range all {
		o := &all[i]
		if len(o.found) == 0 || o.p.confirmed() {
			unknown = append(unknown, *o)
		} else {
			listed = append(listed, *o)
		}
	}
	if notOver := g.checkOver(ctx, unknown); notOver != nil {
		return notOver
	}
	if listed, err = g.checkListed(ctx, listed, refsOf(all)); err != nil {
		return err
	}
	return g.endAll(ctx, append(unknown, listed...), session)
}

// hear books all that the broker reported by now of the account of the intent's order.
func (g *Gateway) hear(ctx context.Context, id execution.IntentID) error {
	pl, err := g.store.Placement(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the placement: %w", err)
	}
	if _, err := g.receive(ctx, pl.Account); err != nil {
		return fmt.Errorf("reading the events: %w", err)
	}
	return g.bookAccount(ctx, id)
}

// ofOrder says whose order err is about.
func ofOrder(o *settling, err error) error {
	return fmt.Errorf("the order of intent %q: %w", o.pl.Intent, err)
}

// toSettle reads the orders of the intents, once all that the broker reported by now is
// booked, and what the broker's list has of them.
func (g *Gateway) toSettle(ctx context.Context, ids []execution.IntentID) ([]settling, error) {
	out := make([]settling, 0, len(ids))
	for _, id := range ids {
		var o settling
		var err error
		if o.pl, err = g.store.Placement(ctx, id); err != nil {
			return nil, fmt.Errorf("reading the placement of intent %q: %w", id, err)
		}
		if o.p, err = g.intents.Intent(ctx, id); err != nil {
			return nil, fmt.Errorf("reading intent %q: %w", id, err)
		}
		if len(out) > 0 && (o.pl.Account != out[0].pl.Account || o.p.Intent.Instrument != out[0].p.Intent.Instrument) {
			return nil, ErrSettleApart
		}
		out = append(out, o)
	}
	for i := range out {
		var err error
		if out[i].found, err = g.doneOrders(ctx, &out[i].pl); err != nil {
			return nil, ofOrder(&out[i], err)
		}
	}
	return out, nil
}

// checkListed fails unless the orders, which the broker's list has after all, can end by
// what the list says, and returns those that still have to. One whose placing was never
// answered has its answer now, and ends by itself. More than one order under a reference
// means that a request landed later than the broker promises: what they filled counts
// together, and has to add up with what the account holds, refs being the references of
// every order that is settled in this step.
func (g *Gateway) checkListed(ctx context.Context, orders []settling, refs []execution.ClientRef) ([]settling, error) {
	var left []settling
	for i := range orders {
		o := &orders[i]
		if o.pl.State == PlacementUnknown {
			continue
		}
		if len(o.found) > 1 {
			if err := g.checkSeveral(ctx, o, o.p.asOne(o.found), refs); err != nil {
				return nil, ofOrder(o, err)
			}
		}
		left = append(left, *o)
	}
	for i := range orders {
		if o := &orders[i]; o.pl.State == PlacementUnknown {
			if _, err := g.lookUp(ctx, &o.pl); err != nil {
				return nil, ofOrder(o, err)
			}
		}
	}
	return left, nil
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

// checkSeveral fails with ErrFillMayBeMissing unless what several orders under o's
// reference filled, known, fits its intent, and explains what the account holds.
func (g *Gateway) checkSeveral(ctx context.Context, o *settling, known *execution.ReportedOrder, all []execution.ClientRef) error {
	unbooked := known.Filled.Sub(o.p.filled())
	if known.Filled.Cmp(o.p.Intent.Quantity) > 0 || unbooked.Sign() < 0 {
		return ErrFillMayBeMissing
	}
	return g.checkAccount(ctx, &o.pl, all, unbooked)
}

// filled returns how many units of p's order are booked.
func (p *Placed) filled() kernel.Quantity {
	if p.Order == nil {
		return kernel.Quantity{}
	}
	return p.Order.Filled()
}

// checkOver fails unless none of the orders can be open or have been filled past what is
// booked (SettleOrders). It asks the broker to cancel each once more, and fails if that
// does.
func (g *Gateway) checkOver(ctx context.Context, orders []settling) error {
	if len(orders) == 0 {
		return nil
	}
	latest, err := g.store.Latest(ctx, orders[0].pl.Account)
	if err != nil {
		return fmt.Errorf("reading the latest comparison: %w", err)
	}
	for i := range orders {
		if err := g.checkOne(ctx, &orders[i], &latest.Last); err != nil {
			return ofOrder(&orders[i], err)
		}
	}
	for i := range orders {
		if err := g.cancel(ctx, orders[i].pl.order()); err != nil {
			return ofOrder(&orders[i], err)
		}
	}
	return g.checkAccount(ctx, &orders[0].pl, refsOf(orders), kernel.Quantity{})
}

// checkOne is checkOver for what one order says by itself, latest being the latest
// comparison of its account.
func (g *Gateway) checkOne(ctx context.Context, o *settling, latest *Comparison) error {
	if o.p.Order != nil && o.p.Order.Confirmed() && o.p.Order.Pending().Sign() <= 0 {
		return execution.ErrNothingMissing
	}
	if err := g.ledger.noneKept(ctx, o.pl.Fief, o.p.names); err != nil {
		return err
	}
	if known := o.p.asOne(o.found); known != nil && known.Filled.Cmp(o.p.filled()) > 0 {
		return ErrFillMayBeMissing
	}
	// One that may have begun before the order last changed, or read lists that didn't show
	// that yet, may have found what was so of an earlier attempt.
	since := o.pl.Changed.Add(g.params.Lag + g.params.Settle)
	if latest.Failed != "" || latest.Started.Before(since) || !foundOver(latest.Findings, o.pl.Intent) {
		return ErrOrderOpen
	}
	return nil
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

// checkAccount fails unless the account is what the ledger says without a fill of the
// orders of refs, of which one is placed as pl, but those booked and the unbooked units.
func (g *Gateway) checkAccount(ctx context.Context, pl *Placement, refs []execution.ClientRef, unbooked kernel.Quantity) error {
	at := g.now().UTC()
	books, err := g.books(ctx, pl.Account, at)
	if err != nil {
		return err
	}
	figures, err := g.figures(ctx, pl.Account, books, at)
	if err != nil {
		return err
	}
	if others := books.Beside(refs, figures); len(others) > 0 {
		return fmt.Errorf("%w: %q", ErrSettleTogether, others)
	}
	if !books.AddsUp(refs, figures, unbooked) {
		return ErrFillMayBeMissing
	}
	return nil
}

// endAll stores the ends of all the orders in one step, with the owner's word for those
// that end by it.
func (g *Gateway) endAll(ctx context.Context, orders []settling, session fiefsapp.OwnerSessionID) error {
	slices.SortFunc(orders, func(a, b settling) int {
		return cmp.Or(cmp.Compare(a.pl.Fief, b.pl.Fief), cmp.Compare(a.pl.Intent, b.pl.Intent))
	})
	return g.inTx(ctx, func(ctx context.Context) error {
		// The fiefs come first, in one order, as an attempt takes the two (lose).
		for i := range orders {
			if o := &orders[i]; o.byWord() {
				if _, err := g.ledger.Suspend(ctx, o.pl.Fief, fiefs.SuspensionReconciliation); err != nil {
					return ofOrder(o, fmt.Errorf("suspending the fief: %w", err))
				}
			}
		}
		for i := range orders {
			if err := g.endOne(ctx, &orders[i], session); err != nil {
				return ofOrder(&orders[i], err)
			}
		}
		return nil
	})
}

// byWord says whether the order ends on the owner's word: the broker's list doesn't have
// it, its cancel's confirmation lacks fills, or the list has several under its reference.
func (o *settling) byWord() bool { return len(o.found) != 1 || o.p.confirmed() }

// endOne stores the end of one of the orders, in the transaction ctx carries.
func (g *Gateway) endOne(ctx context.Context, o *settling, session fiefsapp.OwnerSessionID) error {
	if o.p.confirmed() {
		_, err := g.ledger.SettleAtBooked(ctx, o.pl.Intent, session)
		return err
	}
	if err := g.endUnreported(ctx, o, session); err != nil {
		return err
	}
	if !o.byWord() {
		return nil
	}
	return g.ledger.keepWord(ctx, &o.p, session)
}

// confirmed says whether the broker confirmed the cancel of p's order.
func (p *Placed) confirmed() bool { return p.Order != nil && p.Order.Confirmed() }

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

// endUnreported stores the end of an order that the owner settles and that nobody
// reported: at what the broker's list says of it, at what is booked when the broker knows
// it no more, or, when nobody ever heard of one, as never placed.
func (g *Gateway) endUnreported(ctx context.Context, o *settling, session fiefsapp.OwnerSessionID) error {
	at, i, known := g.now().UTC(), &o.p.Intent, o.p.asOne(o.found)
	e := notSent(o.pl.Ref, i)
	if order := o.p.Order; order != nil {
		if known == nil {
			known = &execution.ReportedOrder{BrokerID: order.BrokerID}
		}
		e = doneWith(&execution.Sent{Ref: o.pl.Ref, Quantity: i.Quantity, Limit: i.Limit, Filled: order.Filled()}, known)
		if o.byWord() {
			e.Reference = ownersWord
		}
	} else if ended, err := g.store.End(ctx, &o.pl, PlacementWithdrawn, at); err != nil || !ended {
		return errors.Join(err, notEnded(ended))
	}
	kind := fiefsapp.KindOrderEndedByList
	if o.byWord() {
		kind = fiefsapp.KindOrderSettledByOwner
	}
	if err := g.store.Receive(ctx, o.pl.Account, &Reading{Events: []BrokerEvent{*e}}, at); err != nil {
		return fmt.Errorf("storing the end of the order: %w", err)
	}
	told := &fiefsapp.Event{Kind: kind, Fief: o.pl.Fief, Intent: string(o.pl.Intent), Session: session, At: at}
	told.OwnersAnswer = ownersAnswer(&o.p, told)
	return g.publish(ctx, told)
}

// ownersWord is the reference of the end of an order that nobody reported and the owner
// settled.
const ownersWord = "openfief:owner"

// notEnded is ErrOrderOpen unless the placement ended.
func notEnded(ended bool) error {
	if ended {
		return nil
	}
	return ErrOrderOpen
}
