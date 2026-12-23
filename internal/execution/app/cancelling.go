package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// atOnce is how many cancels are sent to the broker at the same time.
const atOnce = 8

// Kill kills the scope (BudgetLedger.Kill) and has every order of the fiefs in it
// cancelled, the owner's sales too: those the ledger lists, and those the broker
// lists with a reference of theirs, whatever the ledger knows and without waiting
// for it. So it cancels while the ledger, the outbox or the whole database fails
// or hangs (D-248). It returns
// once every order was asked to be cancelled, and Run asks again until the broker
// is done with each.
//
// An error says what failed. A kill that wasn't stored doesn't stand, and has to
// be repeated.
func (g *Gateway) Kill(ctx context.Context, scope fiefsapp.Scope) (map[fiefs.ID]Outcome, error) {
	if err := scope.Check(); err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	var (
		out  map[fiefs.ID]Outcome
		kill = func() error {
			killed, err := g.ledger.Kill(ctx, scope)
			if out = killed; err != nil {
				g.remember(scope)
			}
			return err
		}
	)
	failed := []error{together(kill, func() error { return g.cancelScope(ctx, scope) })}
	for fief := range out {
		failed = append(failed, g.stopWorking(ctx, fief, true))
	}
	// Once more, for what was placed before the kill stood.
	return out, errors.Join(append(failed, g.cancelScope(ctx, scope), g.book(ctx))...)
}

// cancelScope has every order cancelled that the broker lists for the scope.
func (g *Gateway) cancelScope(ctx context.Context, scope fiefsapp.Scope) error {
	_, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool { return inScope(o.Ref, scope) })
	return err
}

// Revoke revokes the fief (BudgetLedger.Revoke) and has its agent's orders
// cancelled.
func (g *Gateway) Revoke(ctx context.Context, fief fiefs.ID, ownerSession fiefsapp.OwnerSessionID) (Outcome, error) {
	out, err := g.ledger.Revoke(ctx, fief, ownerSession)
	if err != nil {
		return Outcome{}, err
	}
	return out, errors.Join(g.stopFief(ctx, fief, false), g.book(ctx))
}

// Cancel has the order of one intent cancelled, on the agent's request or at its
// expiry. An order the broker hasn't taken yet can only expire (D-249), so the
// agent's request fails with ErrNoOrder until it has.
func (g *Gateway) Cancel(ctx context.Context, id execution.IntentID, event execution.Event) error {
	if event != execution.EventCancel && event != execution.EventExpire {
		return fmt.Errorf("cancelling an order: %w", &execution.OrderTransitionError{Event: event})
	}
	p, err := g.intents.Intent(ctx, id)
	switch {
	case err != nil:
		return fmt.Errorf("cancelling an order: %w", err)
	case p.Order == nil && event == execution.EventCancel:
		return fmt.Errorf("cancelling an order: %w", ErrNoOrder)
	case p.Order != nil && p.Order.Confirmed():
		return nil
	}
	return errors.Join(g.stopIntent(ctx, id, event), g.book(ctx))
}

// CancelOrders cancels what is to be cancelled and the broker isn't done with:
// what was asked for before, the orders of every fief that is halted, whatever
// halted it, and those of a kill that couldn't be stored.
func (g *Gateway) CancelOrders(ctx context.Context) error {
	failed := []error{g.stopUnstored(ctx)}
	halted, err := g.fiefs.Halted(ctx, "")
	failed = append(failed, err)
	for i := range halted {
		failed = append(failed, g.stopWorking(ctx, halted[i].Fief, false))
	}
	if len(halted) > 0 {
		failed = append(failed, g.stopStray(ctx, halted))
	}
	asked, err := g.store.Asked(ctx)
	failed = append(failed, err)
	return errors.Join(append(failed, each(asked, func(o OrderKey) error { return g.pursue(ctx, o) }))...)
}

// stopFief has the fief's orders cancelled: those the ledger lists, and those
// the broker does.
func (g *Gateway) stopFief(ctx context.Context, fief fiefs.ID, all bool) error {
	return errors.Join(g.stopWorking(ctx, fief, all), g.stopStray(ctx, []fiefsapp.Owned{{Fief: fief}}))
}

// stopWorking has the orders cancelled that the ledger lists for the fief: its
// agent's, or with all the owner's sales too.
func (g *Gateway) stopWorking(ctx context.Context, fief fiefs.ID, all bool) error {
	ids, err := g.store.Working(ctx, fief, all)
	if err != nil {
		return fmt.Errorf("listing the fief's orders: %w", err)
	}
	return each(ids, func(id execution.IntentID) error { return g.stopIntent(ctx, id, execution.EventKill) })
}

// stopStray has the orders cancelled that the broker lists under a reference of
// one of the fiefs, but for the owner's sales: orders the ledger can't read, or
// lost.
func (g *Gateway) stopStray(ctx context.Context, of []fiefsapp.Owned) error {
	_, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool {
		for i := range of {
			if o.Ref.OfFief(of[i].Fief) {
				return !g.ownersSale(ctx, o.Ref)
			}
		}
		return false
	})
	return err
}

// ownersSale says whether the order is known to be one of the owner's sale.
func (g *Gateway) ownersSale(ctx context.Context, ref execution.ClientRef) bool {
	pl, err := g.store.PlacementOf(ctx, ref)
	if err != nil {
		return false
	}
	p, err := g.intents.Intent(ctx, pl.Intent)
	return err == nil && p.Intent.Origin == execution.OriginSellAll
}

// stopIntent has the intent's order cancelled on event, or sees to it that none
// is ever placed when none was tried.
func (g *Gateway) stopIntent(ctx context.Context, id execution.IntentID, event execution.Event) error {
	p, err := g.store.Placement(ctx, id)
	if errors.Is(err, ErrNoPlacement) {
		p, err = g.forestall(ctx, id, event)
	}
	if err != nil {
		return fmt.Errorf("stopping the order of intent %s: %w", id, err)
	}
	if p.State == PlacementWithdrawn {
		return nil
	}
	return g.stop(ctx, p.order(), event)
}

// forestall withdraws an intent no order was placed for. Its row is the one an
// attempt to place it adds first, so only one of the two takes place: with the
// other's there already it returns that.
func (g *Gateway) forestall(ctx context.Context, id execution.IntentID, event execution.Event) (Placement, error) {
	was, err := g.intents.Intent(ctx, id)
	if err != nil {
		return Placement{}, fmt.Errorf("reading the intent: %w", err)
	}
	fief := was.Intent.Fief
	rec, err := g.fiefs.Read(ctx, fief)
	if err != nil {
		return Placement{}, fmt.Errorf("reading the fief: %w", err)
	}
	account, err := g.accounts.Account(ctx, fief)
	if err != nil {
		return Placement{}, fmt.Errorf("finding the fief's account: %w", err)
	}
	at := g.now().UTC()
	p := Placement{
		Intent: id, Fief: fief, Account: account, State: PlacementWithdrawn, Attempt: 1, Deadline: at,
		Ref: execution.NewClientRef(string(rec.Agent), string(rec.Sleeve), fief, id),
	}
	e := notSent()
	e.Ref, e.Quantity, e.Limit = p.Ref, was.Intent.Quantity, was.Intent.Limit
	err = g.inTx(ctx, func(ctx context.Context) error {
		mine, bad := g.store.Begin(ctx, &p, at)
		if bad == nil && !mine {
			p, bad = g.store.Placement(ctx, id)
			return bad //nolint:wrapcheck // wrapped below
		}
		return errors.Join(bad, g.store.Request(ctx, p.order(), event, at), g.store.Finish(ctx, p.order(), at),
			g.store.Receive(ctx, account, []BrokerEvent{*e}, "", "", at))
	})
	if err != nil {
		return Placement{}, fmt.Errorf("withdrawing the intent: %w", err)
	}
	return p, nil
}

// stop asks the broker at once to cancel the order, and stores that it is to be
// cancelled, so that Run goes on asking until the broker is done with it. Neither
// waits for the other.
func (g *Gateway) stop(ctx context.Context, o OrderKey, event execution.Event) error {
	return together(
		func() error { return g.store.Request(ctx, o, event, g.now().UTC()) },
		func() error { return g.cancel(ctx, o) },
	)
}

// cancel asks the broker to cancel the order.
func (g *Gateway) cancel(ctx context.Context, o OrderKey) error {
	call, done := context.WithTimeout(ctx, g.params.CallTimeout)
	defer done()
	if err := g.broker.Cancel(call, o.Account, o.Ref); err != nil {
		return fmt.Errorf("asking the broker to cancel: %w", err)
	}
	return nil
}

// pursue goes on with a cancel that was asked for: it is finished once the broker
// says that the order isn't open, or, for one the broker doesn't know, once it is
// sure that none will turn up. It asks again otherwise.
func (g *Gateway) pursue(ctx context.Context, o OrderKey) error {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	orders, err := g.broker.Orders(call, o.Account, []execution.ClientRef{o.Ref})
	if err != nil {
		return errors.Join(fmt.Errorf("asking the broker about an order: %w", err), g.cancel(ctx, o))
	}
	if len(orders) == 0 {
		gone, bad := g.neverPlaced(ctx, o)
		if bad != nil || !gone {
			return bad
		}
	}
	for i := range orders {
		if orders[i].State == execution.ReportedOpen {
			// Nothing to do about an error: it is asked again.
			return g.cancel(ctx, o)
		}
	}
	if err := g.store.Finish(ctx, o, g.now().UTC()); err != nil {
		return fmt.Errorf("finishing a cancel: %w", err)
	}
	return nil
}

// neverPlaced says whether an order the broker doesn't know can't turn up any
// more: its latest attempt is over for long enough, and another finds the cancel
// first and places nothing.
func (g *Gateway) neverPlaced(ctx context.Context, o OrderKey) (bool, error) {
	p, err := g.store.PlacementOf(ctx, o.Ref)
	if errors.Is(err, ErrNoPlacement) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	return !g.now().Before(p.Deadline.Add(g.params.Settle)), nil
}

// remember keeps the scope of a kill that failed, for this process to go on
// cancelling its orders when nothing could be stored.
func (g *Gateway) remember(scope fiefsapp.Scope) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stops[scope] = g.now()
}

// stopUnstored cancels the open orders of the kills that failed, by the broker's
// list alone, until there is none and none can still turn up. It kills nothing
// again: the owner may have cleared the kill since, elsewhere.
func (g *Gateway) stopUnstored(ctx context.Context) error {
	g.mu.Lock()
	stops := maps.Clone(g.stops)
	g.mu.Unlock()
	var failed []error
	for scope, since := range stops {
		open, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool { return inScope(o.Ref, scope) })
		if err != nil {
			failed = append(failed, err)
			continue
		}
		if open == 0 && g.now().After(since.Add(g.params.CallTimeout+g.params.Settle)) {
			g.forget(scope, since)
		}
	}
	return errors.Join(failed...)
}

// forget ends the memory of the kill that failed at since, unless it failed again.
func (g *Gateway) forget(scope fiefsapp.Scope, since time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stops[scope].Equal(since) {
		delete(g.stops, scope)
	}
}

// cancelOpen has every open order of ours cancelled that wanted picks, on every
// account, and returns how many there were.
func (g *Gateway) cancelOpen(ctx context.Context, wanted func(*execution.ReportedOrder) bool) (int, error) {
	var (
		found  []OrderKey
		failed []error
	)
	for _, account := range g.accounts.Trading() {
		open, err := g.openOrders(ctx, account)
		if err != nil {
			failed = append(failed, err)
			continue
		}
		for i := range open {
			if o := &open[i]; o.Ref.Ours() && wanted(o) {
				found = append(found, OrderKey{Account: account, Ref: o.Ref})
			}
		}
	}
	failed = append(failed, each(found, func(o OrderKey) error { return g.stop(ctx, o, execution.EventKill) }))
	return len(found), errors.Join(failed...)
}

// openOrders returns the account's open orders at the broker.
func (g *Gateway) openOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	open, err := g.broker.OpenOrders(call, account)
	if err != nil {
		return nil, fmt.Errorf("asking the broker for the open orders: %w", err)
	}
	return open, nil
}

// inScope says whether the reference is of an order the kill's scope reaches.
func inScope(ref execution.ClientRef, scope fiefsapp.Scope) bool {
	switch scope.Kind() {
	case fiefsapp.ScopeAgent:
		return ref.OfAgent(string(scope.Agent))
	case fiefsapp.ScopeSleeve:
		return ref.OfSleeve(string(scope.Sleeve))
	case fiefsapp.ScopeGlobal:
		return ref.Ours()
	}
	return false
}

// each runs do on every one of items, some at the same time so that a slow
// broker holds up no cancel for long, and returns what failed.
func each[T any](items []T, do func(T) error) error {
	failed := make([]error, len(items))
	free := make(chan struct{}, atOnce)
	var all sync.WaitGroup
	for i := range items {
		free <- struct{}{}
		all.Go(func() {
			defer func() { <-free }()
			failed[i] = do(items[i])
		})
	}
	all.Wait()
	return errors.Join(failed...)
}

// together runs both at the same time and returns what failed.
func together(a, b func() error) error {
	return each([]func() error{a, b}, func(do func() error) error { return do() })
}
