package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

const (
	// atOnce is how many cancels are sent to the broker at the same time, for each
	// account.
	atOnce = 8
	// dbPatience is how long a halt waits for the database where it can do without.
	dbPatience = 2 * time.Second
)

// killTries is how often a kill tries to be recorded, since a connection may just have
// broken. Nothing tries again once the call is over: the owner is told, and may have
// killed and cleared the scope through another replica since.
const killTries = 2

// Kill kills the scope (BudgetLedger.KillEach) and has every order of the fiefs
// in it cancelled that is open by now: those the ledger lists, and those the broker
// lists with a reference of theirs. What it does to the owner's own sales is
// killSales' to say. The broker is asked at once, on every account by itself,
// whatever the ledger knows and without waiting for it. So the kill cancels while
// the ledger, the outbox or the whole database fails or hangs, and while another
// account's broker does (D-248). It returns once every order was asked to be
// cancelled, and Run asks again until the broker is done with each.
//
// An error says what failed, and which of two things the caller has to do:
//
//   - fiefsapp.ErrKillUnrecorded: the kill doesn't stand. What it could cancel is cancelled,
//     but agents go on. Give it again.
//   - Any other: it stands, and Run goes on, in any replica, with what isn't done: the
//     fiefs not stopped and the owner's sales not seen to yet (ResumeKills), and the
//     orders not cancelled yet (CancelOrders).
func (g *Gateway) Kill(ctx context.Context, scope fiefsapp.Scope) (map[fiefs.ID]Outcome, error) {
	if err := scope.Check(); err != nil {
		return nil, fmt.Errorf("killing: %w", err)
	}
	since := g.remember(scope)
	var (
		out      = map[fiefs.ID]Outcome{}
		recorded = make(chan error, killTries)
		shown    = make(chan []OrderKey, 1)
	)
	err := together(
		func() error { return g.killSales(ctx, &scope, recorded, shown) },
		func() error {
			var killed error
			for range killTries {
				killed = g.stopAsTold(ctx, func(tell Told) error {
					return g.ledger.killEach(ctx, scope, func(err error) { recorded <- err }, func(fief fiefs.ID, o Outcome) {
						out[fief] = o
						tell(fief, o)
					})
				})
				if !errors.Is(killed, fiefsapp.ErrKillUnrecorded) {
					// It stands, so ResumeKills and CancelOrders go on with it.
					g.forget(scope, since)
					break
				}
			}
			return killed
		},
		func() error {
			open, bad := g.sweep(ctx, scope)
			shown <- open
			return bad
		},
	)
	// Once more, for what was placed before the kill stood.
	return out, errors.Join(err, g.cancelScope(ctx, scope), g.book(ctx))
}

// killSales has the owner's sales cancelled that were open when a kill was given: a
// kill of scope just asked for, or, with none, every kill that stands. Whether a kill
// is to reach them isn't decided. This is the only place that says it does: for a kill
// that spares them it only returns.
//
// The kill never waits for them. That they aren't seen to yet is stored with it, as
// long as the step that says they are is missing (StandingKill.SalesDone), so another
// replica goes on with them after a crash. Those of a kill the owner cleared meanwhile
// are left alone.
//
// A sale the owner confirms after the kill isn't cancelled by it: only those submitted
// before it was recorded are (Placements.Working). What the ledger can't say, since the
// kill isn't recorded within dbPatience or the sales can't be listed, the broker does at
// once: then those go that it had open by then, which come on shown.
func (g *Gateway) killSales(ctx context.Context, scope *fiefsapp.Scope, recorded <-chan error, shown <-chan []OrderKey) error {
	if scope == nil {
		left, err := g.salesLeft(ctx, func(fiefsapp.Scope) bool { return true })
		return errors.Join(err, g.endSales(ctx, left))
	}
	select {
	case err := <-recorded:
		if err != nil {
			return g.stopAll(ctx, <-shown, execution.EventKill)
		}
	case <-time.After(dbPatience):
		return g.stopAll(ctx, <-shown, execution.EventKill)
	}
	left, err := g.salesLeft(ctx, func(of fiefsapp.Scope) bool { return of == *scope })
	if err != nil {
		return errors.Join(err, g.stopAll(ctx, <-shown, execution.EventKill))
	}
	return g.endSales(ctx, left)
}

// killedSales are the owner's sales that a kill found open.
type killedSales struct {
	kill  fiefsapp.KillID
	found openOrders
}

// salesLeft returns the owner's sales that the standing kills of the scopes picked have
// yet to see to.
func (g *Gateway) salesLeft(ctx context.Context, picked func(fiefsapp.Scope) bool) ([]killedSales, error) {
	var out []killedSales
	err := g.quickly(ctx, func(ctx context.Context) error {
		kills, err := g.fiefs.StandingKills(ctx)
		if err != nil {
			return fmt.Errorf("listing the kills: %w", err)
		}
		for i := range kills {
			k := &kills[i]
			if k.SalesDone || !picked(k.Scope) {
				continue
			}
			ids, err := g.fiefs.InScope(ctx, k.Scope)
			if err != nil {
				return fmt.Errorf("listing the fiefs: %w", err)
			}
			found, err := g.working(ctx, ids, execution.OriginSellAll, k.At)
			if err != nil {
				return fmt.Errorf("listing the owner's sales: %w", err)
			}
			out = append(out, killedSales{kill: k.ID, found: found})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("looking for the owner's sales to cancel: %w", err)
	}
	return out, nil
}

// endSales cancels the sales, and records that a kill's are seen to once it is stored
// of each that it is to be cancelled.
func (g *Gateway) endSales(ctx context.Context, left []killedSales) error {
	failed := make([]error, 0, len(left))
	for i := range left {
		var unstored, unsent error
		sales := &left[i].found
		lost := together(
			func() error { unstored = g.request(ctx, sales.sent, execution.EventKill); return nil },
			func() error { unsent = g.stopRouted(ctx, sales.unsent); return nil },
			func() error { return g.cancelAll(ctx, sales.sent) },
		)
		done := errors.Join(unstored, unsent)
		if done == nil {
			done = g.quickly(ctx, func(ctx context.Context) error { return g.fiefs.FinishSales(ctx, left[i].kill) })
		}
		failed = append(failed, lost, done)
	}
	return errors.Join(failed...)
}

// quickly runs fn in a transaction on the connections kills stop fiefs on, which no
// change that waits can take, for dbPatience at most.
func (g *Gateway) quickly(ctx context.Context, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	return g.fiefs.InTxWithin(ctx, dbPatience, dbPatience, fn) //nolint:wrapcheck // the caller says what failed
}

// ResumeKills goes on with the kills that stand and didn't stop every fief yet
// (BudgetLedger.ResumeKills), and has the orders cancelled of those it stops, and the
// owner's sales that no kill saw to yet (killSales).
func (g *Gateway) ResumeKills(ctx context.Context) error {
	return together(
		func() error {
			return g.stopAsTold(ctx, func(tell Told) error { return g.ledger.ResumeKills(ctx, tell) })
		},
		func() error { return g.killSales(ctx, nil, nil, nil) },
	)
}

// stopAsTold runs kill, and has the orders of the agent of each fief it tells
// cancelled at once, while it goes on with the other fiefs.
func (g *Gateway) stopAsTold(ctx context.Context, kill func(Told) error) error {
	var (
		mu      sync.Mutex
		failed  []error
		running sync.WaitGroup
		free    = make(chan struct{}, atOnce)
	)
	err := kill(func(fief fiefs.ID, _ Outcome) {
		running.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			if bad := g.stopKilled(ctx, fief); bad != nil {
				mu.Lock()
				defer mu.Unlock()
				failed = append(failed, bad)
			}
		})
	})
	running.Wait()
	return errors.Join(append(failed, err)...)
}

// openOrders are orders the ledger has open: those sent, and the intents none was sent
// for yet.
type openOrders struct {
	sent   []OrderKey
	unsent []Routed
}

// working returns the fiefs' orders of the origin that the ledger has open, of intents
// submitted before then unless that is zero. What it can't read of one fief or order
// keeps it from none of the others.
func (g *Gateway) working(ctx context.Context, ids []fiefs.ID, origin execution.Origin, before time.Time) (openOrders, error) {
	var (
		out    openOrders
		failed []error
	)
	for _, fief := range ids {
		found, err := g.store.Working(ctx, fief, origin, before)
		if err != nil {
			failed = append(failed, fmt.Errorf("listing the fief's orders: %w", err))
		}
		for _, id := range found {
			p, err := g.store.Placement(ctx, id)
			switch {
			case errors.Is(err, ErrNoPlacement):
				out.unsent = append(out.unsent, Routed{Intent: id, Fief: fief})
			case err != nil:
				failed = append(failed, fmt.Errorf("reading the placement of intent %q: %w", id, err))
			case p.State != PlacementWithdrawn:
				out.sent = append(out.sent, p.order())
			}
		}
	}
	return out, errors.Join(failed...)
}

// sweep has every order of an agent's cancelled that the broker lists for the
// scope, and returns the owner's sales it lists.
func (g *Gateway) sweep(ctx context.Context, scope fiefsapp.Scope) ([]OrderKey, error) {
	var (
		mu    sync.Mutex
		sales []OrderKey
	)
	_, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool {
		if !inScope(o.Ref, scope) {
			return false
		}
		if o.Ref.OwnersSale() {
			mu.Lock()
			defer mu.Unlock()
			sales = append(sales, OrderKey{Account: o.Account, Ref: o.Ref})
			return false
		}
		return true
	})
	return sales, err
}

// cancelScope has every order of an agent's cancelled that the broker lists for
// the scope.
func (g *Gateway) cancelScope(ctx context.Context, scope fiefsapp.Scope) error {
	_, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool { return !o.Ref.OwnersSale() && inScope(o.Ref, scope) })
	return err
}

// Revoke revokes the fief (BudgetLedger.Revoke) and has its agent's orders
// cancelled.
func (g *Gateway) Revoke(ctx context.Context, fief fiefs.ID, ownerSession fiefsapp.OwnerSessionID) (Outcome, error) {
	out, err := g.ledger.Revoke(ctx, fief, ownerSession)
	if err != nil {
		return Outcome{}, err
	}
	return out, errors.Join(g.stopFiefs(ctx, []fiefs.ID{fief}), g.book(ctx))
}

// Cancel has the order of one intent cancelled, on the agent's request or at its
// expiry. An order the broker hasn't taken yet can only expire (D-249), so the
// agent's request fails with ErrNoOrder until it has. An intent that expires
// before it was routed is released.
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
	case p.Intent.Route == execution.RouteByHand:
		return fmt.Errorf("cancelling an order: %w", ErrNoConnection)
	}
	return errors.Join(g.stopIntent(ctx, id, event), g.book(ctx))
}

// CancelOrders cancels what is to be cancelled and the broker isn't done with:
// what was asked for before, the orders of every fief that is halted, whatever
// halted it, and those of a kill that couldn't be stored. None of the three waits
// for another, nor one account for another. The owner's sales are left alone.
func (g *Gateway) CancelOrders(ctx context.Context) error {
	return together(
		func() error { return g.stopUnstored(ctx) },
		func() error { return g.stopHalted(ctx) },
		func() error {
			asked, err := g.store.Asked(ctx)
			if err != nil {
				return fmt.Errorf("listing the cancels asked for: %w", err)
			}
			return perAccount(asked, func(o OrderKey) error { return g.pursue(ctx, o) })
		},
	)
}

// stopHalted has the orders cancelled of every fief that is halted.
func (g *Gateway) stopHalted(ctx context.Context) error {
	halted, err := g.fiefs.Halted(ctx, "")
	if err != nil {
		return fmt.Errorf("listing the halted fiefs: %w", err)
	}
	ids := make([]fiefs.ID, 0, len(halted))
	for i := range halted {
		ids = append(ids, halted[i].Fief)
	}
	return g.stopFiefs(ctx, ids)
}

// stopFiefs has the orders of the fiefs' agents cancelled: those the ledger lists,
// and those the broker does.
func (g *Gateway) stopFiefs(ctx context.Context, ids []fiefs.ID) error {
	if len(ids) == 0 {
		return nil
	}
	return together(func() error { return g.stopWorking(ctx, ids) }, func() error { return g.stopStray(ctx, ids) })
}

// stopWorking has the orders cancelled that the ledger lists for the fiefs'
// agents.
func (g *Gateway) stopWorking(ctx context.Context, ids []fiefs.ID) error {
	open, err := g.working(ctx, ids, execution.OriginAgent, time.Time{})
	return errors.Join(err, g.stopOpen(ctx, open))
}

// stopKilled is stopWorking for a fief that a kill just stopped. It lists the orders on
// the kills' own connections, since changes that wait may hold all the others, and on
// one of those only if that fails.
func (g *Gateway) stopKilled(ctx context.Context, fief fiefs.ID) error {
	var open openOrders
	err := g.quickly(ctx, func(ctx context.Context) error {
		var bad error
		open, bad = g.working(ctx, []fiefs.ID{fief}, execution.OriginAgent, time.Time{})
		return bad
	})
	if err != nil {
		return errors.Join(g.stopOpen(ctx, open), g.stopWorking(ctx, []fiefs.ID{fief}))
	}
	return g.stopOpen(ctx, open)
}

// stopOpen has the orders cancelled for a kill.
func (g *Gateway) stopOpen(ctx context.Context, open openOrders) error {
	return together(
		func() error { return g.stopAll(ctx, open.sent, execution.EventKill) },
		func() error { return g.stopRouted(ctx, open.unsent) },
	)
}

// stopRouted has the orders of the intents cancelled for a kill, each account's
// by themselves.
func (g *Gateway) stopRouted(ctx context.Context, intents []Routed) error {
	var failed []error
	on := map[ledger.AccountID][]Routed{}
	for _, r := range intents {
		// One whose account isn't known is tried all the same.
		account, err := g.accounts.Account(ctx, r.Fief)
		if err != nil {
			failed = append(failed, fmt.Errorf("finding the account of fief %q: %w", r.Fief, err))
		}
		on[account] = append(on[account], r)
	}
	return errors.Join(append(failed, all(slices.Collect(maps.Values(on)), func(of []Routed) error {
		return each(of, func(r Routed) error { return g.stopIntent(ctx, r.Intent, execution.EventKill) })
	}))...)
}

// stopStray has the orders cancelled that the broker lists under a reference of
// one of the fiefs' agents: orders the ledger can't read, or lost.
func (g *Gateway) stopStray(ctx context.Context, ids []fiefs.ID) error {
	_, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool {
		return !o.Ref.OwnersSale() && slices.ContainsFunc(ids, o.Ref.OfFief)
	})
	return err
}

// stopIntent has the intent's order cancelled on event, or sees to it that none
// is ever placed when none was tried.
func (g *Gateway) stopIntent(ctx context.Context, id execution.IntentID, event execution.Event) error {
	p, err := g.store.Placement(ctx, id)
	if errors.Is(err, ErrNoPlacement) {
		p, err = g.forestall(ctx, id, event)
	}
	if errors.Is(err, ErrReferenceTaken) {
		return g.giveUp(ctx, id)
	}
	if err != nil {
		return fmt.Errorf("stopping the order of intent %q: %w", id, err)
	}
	if p.State == PlacementWithdrawn || p.Ref == "" {
		return nil
	}
	return g.stopAll(ctx, []OrderKey{p.order()}, event)
}

// forestall withdraws an intent no order was placed for. Its row is the one an
// attempt to place it adds first, so only one of the two takes place: with the
// other's there already it returns that. An intent that isn't routed has nothing
// to withdraw: its expiry releases it, any other event leaves it as it is, and
// there is no placement to return.
func (g *Gateway) forestall(ctx context.Context, id execution.IntentID, event execution.Event) (Placement, error) {
	fief, err := g.intents.Fief(ctx, id)
	if err != nil {
		return Placement{}, fmt.Errorf("finding the intent: %w", err)
	}
	account, err := g.accounts.Account(ctx, fief)
	if err != nil {
		return Placement{}, fmt.Errorf("finding the fief's account: %w", err)
	}
	var p Placement
	err = g.inTx(ctx, func(ctx context.Context) error {
		var bad error
		p, bad = g.withdrawLocked(ctx, fief, id, account, event)
		return bad
	})
	if err != nil {
		return Placement{}, fmt.Errorf("withdrawing the intent: %w", err)
	}
	return p, nil
}

// withdrawLocked does what forestall does under the fief's lock, which it takes. It
// gives no authority, so it asks for no kill.
func (g *Gateway) withdrawLocked(
	ctx context.Context, fief fiefs.ID, id execution.IntentID, account ledger.AccountID, event execution.Event,
) (Placement, error) {
	rec, err := g.fiefs.Lock(ctx, fief)
	if err != nil {
		return Placement{}, fmt.Errorf("locking the fief: %w", err)
	}
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return Placement{}, fmt.Errorf("reading the intent: %w", err)
	}
	i := &p.Intent
	switch {
	case i.State == execution.StateRouted && i.Route == execution.RouteBroker:
		return g.withdrawFirst(ctx, i, refOf(&rec, i), account, event)
	case event == execution.EventExpire && (i.State == execution.StateReserved || i.State == execution.StateAwaitingApproval):
		_, err = g.ledger.Expire(ctx, id)
		return Placement{}, err
	}
	return Placement{}, nil
}

// withdrawFirst stores that the order of the routed intent i is withdrawn before
// any attempt at it, or returns the placement an attempt has stored.
func (g *Gateway) withdrawFirst(
	ctx context.Context, i *execution.Intent, ref execution.ClientRef, account ledger.AccountID, event execution.Event,
) (Placement, error) {
	at := g.now().UTC()
	p := Placement{
		Intent: i.ID, Fief: i.Fief, Account: account, Ref: ref, State: PlacementWithdrawn, Attempt: 1, Began: at, Deadline: at,
	}
	mine, err := g.store.Begin(ctx, &p, at)
	if err != nil {
		return Placement{}, err //nolint:wrapcheck // the caller says what failed
	}
	if !mine {
		return g.store.Placement(ctx, i.ID) //nolint:wrapcheck // the caller says what failed
	}
	return p, errors.Join(g.store.Request(ctx, p.order(), event, at), g.store.Finish(ctx, p.order(), at),
		g.store.Receive(ctx, account, &Reading{Events: []BrokerEvent{*notSent(ref, i)}}, at))
}

// stopAll asks the broker at once to cancel the orders, and stores that they are
// to be cancelled, so that Run goes on asking until the broker is done with them.
// Neither waits for the other.
func (g *Gateway) stopAll(ctx context.Context, orders []OrderKey, event execution.Event) error {
	return together(
		func() error { return g.request(ctx, orders, event) },
		func() error { return g.cancelAll(ctx, orders) },
	)
}

// request stores that the orders are to be cancelled. The database is given only so
// long.
func (g *Gateway) request(ctx context.Context, orders []OrderKey, event execution.Event) error {
	quick, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	return each(orders, func(o OrderKey) error { return g.store.Request(quick, o, event, g.now().UTC()) })
}

// cancelAll asks the broker to cancel the orders.
func (g *Gateway) cancelAll(ctx context.Context, orders []OrderKey) error {
	return perAccount(orders, func(o OrderKey) error { return g.cancel(ctx, o) })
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
// more. One whose latest attempt has no answer yet still can, until the attempt is
// settled (Place), which finds the cancel and places nothing again.
func (g *Gateway) neverPlaced(ctx context.Context, o OrderKey) (bool, error) {
	p, err := g.store.PlacementOf(ctx, o.Ref)
	if errors.Is(err, ErrNoPlacement) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	return p.State != PlacementSending && !g.now().Before(p.Deadline.Add(g.params.Settle)), nil
}

// remember keeps the scope of a kill until it is stored, for this process to go
// on cancelling its orders when nothing could be. It returns since when.
func (g *Gateway) remember(scope fiefsapp.Scope) time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	at := g.now()
	g.stops[scope] = at
	return at
}

// stopUnstored cancels the agents' open orders of the kills that aren't stored,
// by the broker's list alone, until there is none and none can still turn up. It
// kills nothing again: the owner may have cleared the kill since, elsewhere.
func (g *Gateway) stopUnstored(ctx context.Context) error {
	g.mu.Lock()
	stops := maps.Clone(g.stops)
	g.mu.Unlock()
	return all(slices.Collect(maps.Keys(stops)), func(scope fiefsapp.Scope) error {
		since := stops[scope]
		open, err := g.cancelOpen(ctx, func(o *execution.ReportedOrder) bool { return !o.Ref.OwnersSale() && inScope(o.Ref, scope) })
		if err != nil {
			return err
		}
		if open == 0 && g.now().After(since.Add(g.params.CallTimeout+g.params.Settle)) {
			g.forget(scope, since)
		}
		return nil
	})
}

// forget ends the memory of the kill given at since, unless there is a later one.
func (g *Gateway) forget(scope fiefsapp.Scope, since time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stops[scope].Equal(since) {
		delete(g.stops, scope)
	}
}

// cancelOpen has every open order of ours cancelled that wanted picks, on every
// account by itself, and returns how many there were. wanted is called from
// several goroutines.
func (g *Gateway) cancelOpen(ctx context.Context, wanted func(*execution.ReportedOrder) bool) (int, error) {
	var count atomic.Int64
	err := all(g.accounts.Trading(), func(account ledger.AccountID) error {
		open, err := g.listOpen(ctx, account)
		if err != nil {
			return err
		}
		var found []OrderKey
		for i := range open {
			o := &open[i]
			o.Account = account
			if o.Ref.Ours() && wanted(o) {
				found = append(found, OrderKey{Account: account, Ref: o.Ref})
			}
		}
		count.Add(int64(len(found)))
		return g.stopAll(ctx, found, execution.EventKill)
	})
	return int(count.Load()), err
}

// listOpen returns the account's open orders at the broker.
func (g *Gateway) listOpen(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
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

// each runs do on every one of items, atOnce at the same time, and returns what
// failed.
func each[T any](items []T, do func(T) error) error { return some(items, atOnce, do) }

// all runs do on every one of items at the same time, so that none waits for
// another, and returns what failed.
func all[T any](items []T, do func(T) error) error { return some(items, len(items), do) }

// some runs do on every one of items, n at the same time.
func some[T any](items []T, n int, do func(T) error) error {
	failed := make([]error, len(items))
	free := make(chan struct{}, n)
	var running sync.WaitGroup
	for i := range items {
		free <- struct{}{}
		running.Go(func() {
			defer func() { <-free }()
			failed[i] = do(items[i])
		})
	}
	running.Wait()
	return errors.Join(failed...)
}

// perAccount runs do on every one of orders, atOnce at the same time for each
// account, so that a broker that hangs holds up none of the others.
func perAccount(orders []OrderKey, do func(OrderKey) error) error {
	on := map[ledger.AccountID][]OrderKey{}
	for _, o := range orders {
		on[o.Account] = append(on[o.Account], o)
	}
	return all(slices.Collect(maps.Values(on)), func(of []OrderKey) error { return each(of, do) })
}

// together runs all of them at the same time and returns what failed.
func together(do ...func() error) error {
	return all(do, func(one func() error) error { return one() })
}
