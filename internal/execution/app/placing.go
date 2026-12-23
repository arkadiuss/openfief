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

// PlaceOrders places the order of every routed intent that has none, each once.
func (g *Gateway) PlaceOrders(ctx context.Context) error {
	ids, err := g.store.Unplaced(ctx)
	if err != nil {
		return fmt.Errorf("listing the routed intents: %w", err)
	}
	var failed []error
	for _, id := range ids {
		if err := g.Place(ctx, id); err != nil {
			failed = append(failed, fmt.Errorf("placing the order of intent %s: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

// attempt is one attempt at placing an intent's order, which this call alone
// makes.
type attempt struct {
	Placement

	intent execution.Intent
	// again says an earlier attempt may have made the order.
	again bool
	// stopped says the order is to be placed no more, and held that it has to wait.
	stopped, held bool
}

// Place places the order of a routed intent, unless it was placed or stopped.
//
// The attempt is stored before the broker is called, under locks that a kill, a
// suspension and a revoke take too. So one that commits first is seen here, and
// no order is placed; and one that commits after finds the attempt, and has the
// order cancelled under its reference, now or when it turns up (stop). What
// commits between the attempt and the call is looked for once more just before
// the call, and again when the broker's acceptance is booked (haltedBy).
//
// An attempt without an answer isn't repeated: once its call is over and the
// broker has had the time to know the order (GatewayParams.Settle), the order is
// looked up by its reference, and placed again only when there is none.
func (g *Gateway) Place(ctx context.Context, id execution.IntentID) error {
	ends := g.now().Add(g.params.CallTimeout)
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	a, err := g.claim(ctx, id, ends)
	if err != nil || a == nil {
		return err
	}
	if a.again {
		found, bad := g.lookUp(call, a)
		if bad != nil || found {
			return errors.Join(bad, g.book(ctx))
		}
	}
	goes, err := g.goes(ctx, a)
	if err != nil || !goes {
		return err
	}
	if err := g.call(call, a); err != nil {
		return err
	}
	return g.book(ctx)
}

// goes says whether to call the broker, as things are just before. An order that
// was stopped is withdrawn, and one held waits for the next attempt.
func (g *Gateway) goes(ctx context.Context, a *attempt) (bool, error) {
	stopped, err := g.stoppedNow(ctx, a)
	if err != nil {
		return false, err
	}
	if stopped {
		return false, g.withdraw(ctx, a)
	}
	mine, err := g.stillMine(ctx, a)
	return mine && !a.held, err
}

// call places the order and stores the broker's answer. Without one the
// placement stays as it is, to be looked up.
func (g *Gateway) call(ctx context.Context, a *attempt) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("before calling the broker: %w", err)
	}
	i := &a.intent
	broker, err := g.broker.Place(ctx, &PlaceOrder{
		Ref: a.Ref, Account: a.Account, Instrument: i.Instrument, Side: i.Side, Quantity: i.Quantity, Limit: i.Limit,
	})
	switch {
	case errors.Is(err, ErrBrokerRejected):
		return g.answered(context.WithoutCancel(ctx), a, PlacementRejected, &BrokerEvent{Kind: EventRejected})
	case err != nil:
		return fmt.Errorf("the broker didn't say: %w", err)
	}
	return g.answered(context.WithoutCancel(ctx), a, PlacementPlaced, &BrokerEvent{Kind: EventAccepted, BrokerID: broker})
}

// answered stores the end of the attempt with e, what it means for the ledger,
// in one transaction.
func (g *Gateway) answered(ctx context.Context, a *attempt, state PlacementState, e *BrokerEvent) error {
	e.Ref, e.Quantity, e.Limit = a.Ref, a.intent.Quantity, a.intent.Limit
	at := g.now().UTC()
	return g.inTx(ctx, func(ctx context.Context) error {
		ended, err := g.store.End(ctx, &a.Placement, state, at)
		if err != nil {
			return fmt.Errorf("ending the attempt: %w", err)
		}
		if !ended && state != PlacementPlaced {
			// The broker's event ended it, or another replica took it over: that there
			// was no order then says nothing of now.
			return nil
		}
		if err := g.store.Receive(ctx, a.Account, []BrokerEvent{*e}, "", "", at); err != nil {
			return fmt.Errorf("storing the answer: %w", err)
		}
		return nil
	})
}

// claim stores an attempt at placing the intent's order that ends at ends, or
// returns nil when there is nothing to place now.
func (g *Gateway) claim(ctx context.Context, id execution.IntentID, ends time.Time) (*attempt, error) {
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reading the intent: %w", err)
	}
	fief := p.Intent.Fief
	held, err := g.held(ctx, &p.Intent)
	if err != nil {
		return nil, err
	}
	account, err := g.accounts.Account(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("finding the fief's account: %w", err)
	}
	var out *attempt
	err = g.inTx(ctx, func(ctx context.Context) error {
		a := &attempt{held: held, Placement: Placement{
			Intent: id, Fief: fief, Account: account, State: PlacementSending, Attempt: 1, Deadline: ends,
		}}
		mine, bad := g.begin(ctx, a)
		if bad == nil && mine {
			out = a
		}
		return bad
	})
	return out, err
}

// begin takes the fief's locks, and makes a the intent's placement if it has
// none, or its next attempt if the one before is over.
func (g *Gateway) begin(ctx context.Context, a *attempt) (bool, error) {
	kills, err := g.fiefs.KillsOver(ctx, a.Fief)
	if err != nil {
		return false, fmt.Errorf("reading the kills: %w", err)
	}
	rec, err := g.fiefs.Lock(ctx, a.Fief)
	if err != nil {
		return false, fmt.Errorf("locking the fief: %w", err)
	}
	p, err := g.intents.Intent(ctx, a.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the intent: %w", err)
	}
	a.intent = p.Intent
	a.Ref = execution.NewClientRef(string(rec.Agent), string(rec.Sleeve), a.Fief, a.Intent)
	a.stopped = p.Intent.Origin != execution.OriginSellAll && (rec.Fief.State != fiefs.StateActive || kills.Check() != nil)
	was, err := g.store.Placement(ctx, a.Intent)
	switch {
	case errors.Is(err, ErrNoPlacement) && p.Order != nil:
		return false, nil
	case errors.Is(err, ErrNoPlacement):
		return g.beginFirst(ctx, a)
	case err != nil:
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	return g.beginNext(ctx, a, &was)
}

// beginNext takes over the attempt before, once it is over and its order would
// be known to the broker. An intent the broker rejected by an event meanwhile
// isn't to be placed again.
func (g *Gateway) beginNext(ctx context.Context, a *attempt, was *Placement) (bool, error) {
	at := g.now().UTC()
	if was.State != PlacementSending || at.Before(was.Deadline.Add(g.params.Settle)) {
		return false, nil
	}
	mine, err := g.store.Retry(ctx, was, a.Deadline, at)
	if err != nil {
		return false, fmt.Errorf("taking the attempt over: %w", err)
	}
	a.stopped = a.stopped || a.intent.State != execution.StateRouted
	a.again, a.Account, a.Attempt = true, was.Account, was.Attempt+1
	return mine, nil
}

// beginFirst stores the first attempt, unless the order has to wait or has
// nothing to wait for.
func (g *Gateway) beginFirst(ctx context.Context, a *attempt) (bool, error) {
	if a.intent.State != execution.StateRouted || a.intent.Route != execution.RouteBroker {
		return false, nil
	}
	if a.held && !a.stopped {
		return false, nil
	}
	mine, err := g.store.Begin(ctx, &a.Placement, g.now().UTC())
	if err != nil {
		return false, fmt.Errorf("storing the attempt: %w", err)
	}
	return mine, nil
}

// held says whether the order has to wait, as an agent's does while its fief's
// account isn't reconciled: the intent was routed, and what it was checked
// against may not hold any more (D-248). The owner's own sale never waits.
func (g *Gateway) held(ctx context.Context, i *execution.Intent) (bool, error) {
	if i.Origin == execution.OriginSellAll {
		return false, nil
	}
	err := g.ledger.sources.Reconciled(ctx, i.Fief)
	if errors.Is(err, ErrNotReconciled) {
		return true, nil
	}
	if err != nil {
		return true, fmt.Errorf("%w: the reconciliation: %w", ErrUnavailable, err)
	}
	return false, nil
}

// lookUp asks the broker for the order of an earlier attempt, and stores that it
// is there if it is.
func (g *Gateway) lookUp(ctx context.Context, a *attempt) (bool, error) {
	orders, err := g.broker.Orders(ctx, a.Account, []execution.ClientRef{a.Ref})
	if err != nil {
		return false, fmt.Errorf("looking the order up: %w", err)
	}
	if len(orders) == 0 {
		return false, nil
	}
	if orders[0].State == execution.ReportedRejected {
		return true, g.answered(ctx, a, PlacementRejected, &BrokerEvent{Kind: EventRejected})
	}
	return true, g.answered(ctx, a, PlacementPlaced, &BrokerEvent{Kind: EventAccepted, BrokerID: orders[0].BrokerID})
}

// stoppedNow says whether the order is to be placed no more, as things are just
// before the call.
func (g *Gateway) stoppedNow(ctx context.Context, a *attempt) (bool, error) {
	if a.stopped {
		return true, nil
	}
	event, err := g.store.Requested(ctx, a.order())
	if err != nil {
		return false, fmt.Errorf("looking for a cancel: %w", err)
	}
	if event != "" {
		return true, nil
	}
	return g.halted(ctx, &a.intent)
}

// stillMine says whether no other replica took the attempt over: this one may
// have stood still for longer than it had.
func (g *Gateway) stillMine(ctx context.Context, a *attempt) (bool, error) {
	p, err := g.store.Placement(ctx, a.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	return p.State == PlacementSending && p.Attempt == a.Attempt, nil
}

// halted says whether the intent's fief has to have its orders cancelled now. The
// owner's sale isn't one of them.
func (g *Gateway) halted(ctx context.Context, i *execution.Intent) (bool, error) {
	if i.Origin == execution.OriginSellAll {
		return false, nil
	}
	found, err := g.fiefs.Halted(ctx, i.Fief)
	if err != nil {
		return false, fmt.Errorf("looking for a kill: %w", err)
	}
	return len(found) > 0, nil
}

// withdraw ends the attempt without an order: none was placed, and none will be.
func (g *Gateway) withdraw(ctx context.Context, a *attempt) error {
	if err := g.answered(ctx, a, PlacementWithdrawn, notSent()); err != nil {
		return err
	}
	return g.book(ctx)
}

// notSent is the event that an order was never placed.
func notSent() *BrokerEvent { return &BrokerEvent{Kind: eventNotSent, Reference: "openfief:not-sent"} }

// inTx runs fn in one transaction.
func (g *Gateway) inTx(ctx context.Context, fn func(context.Context) error) error {
	return g.fiefs.InTx(ctx, fn) //nolint:wrapcheck // the caller says what failed
}

// publish puts e in the outbox, in the transaction ctx carries.
func (g *Gateway) publish(ctx context.Context, e *fiefsapp.Event) error {
	if err := g.outbox.Enqueue(ctx, []fiefsapp.Event{*e}); err != nil {
		return fmt.Errorf("enqueuing the event: %w", err)
	}
	return nil
}
