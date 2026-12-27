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
	// dbPatience is how long a halt waits for the database where it can do without: any
	// longer only keeps orders open that the broker's own list can cancel.
	dbPatience = 2 * time.Second
	// bookPatience is how long a kill or a revoke books what the broker reported before it answers.
	bookPatience = 3 * time.Second
	// askPatience is how long storing that orders are to be cancelled may take: the broker is asked
	// meanwhile, and Run asks for what isn't stored again.
	askPatience = time.Second
	// sweepEvery is how often a kill asks the broker for the open orders while the ledger stops the fiefs.
	sweepEvery = time.Second
)

// killTries is how often a kill tries to be recorded, since a connection may just have
// broken. Nothing tries again once the call is over: the owner is told, and may have
// killed and cleared the scope through another replica since.
const killTries = 2

// Killed is what a kill did.
type Killed struct {
	// Fiefs are the outcomes of the fiefs in its scope.
	Fiefs map[fiefs.ID]Outcome
	// Sales are the owner's sales of those fiefs that stay open, for the kill's screen
	// to list: the kill cancels none of them.
	Sales []OpenSale
	// Unbooked says why what the broker reported meanwhile isn't booked yet, nil once it is. It is
	// nothing the kill has to do, and Run books it.
	Unbooked error
}

// OpenSale is an order of the owner's sell-all that may still be filled. Of one the
// ledger couldn't list only what the broker says is known: it names no fief and no
// intent.
type OpenSale struct {
	OpenOrder

	Fief fiefs.ID
	// Ref is the order's reference, once the broker lists it.
	Ref execution.ClientRef
}

// Kill kills k's scope (BudgetLedger.KillEach) and has every order of the agents
// in it cancelled that is open by now: those the ledger lists, and those the broker
// lists with a reference of theirs. The broker is asked at once, on every account by
// itself, whatever the ledger knows and without waiting for it. So the kill cancels
// while the ledger, the outbox or the whole database fails or hangs, and while another
// account's broker does (D-248). It returns once every order was asked to be
// cancelled, and Run asks again until the broker is done with each.
//
// The owner's own sale is never cancelled by a kill, whenever it was confirmed: the
// owner chose to shed that risk, and a cancel would put it back. The sales that stay
// open are returned, by the ledger's list and by the broker's (Killed.Sales).
//
// An error says what failed, and which of two things the caller has to do:
//
//   - fiefsapp.ErrKillUnrecorded: the kill doesn't stand. What it could cancel is cancelled,
//     but agents go on. Give it again.
//   - Any other: it stands, and Run goes on, in any replica, with what isn't done: the
//     fiefs not stopped (ResumeKills), and the orders not cancelled yet (CancelOrders).
//     Sales may be missing from the list.
//
// A kill the owner didn't sign fails with fiefsapp.ErrKillUnsigned, before the broker is asked for
// anything.
func (g *Gateway) Kill(ctx context.Context, k *fiefsapp.SignedKill) (Killed, error) {
	if err := k.Check(); err != nil {
		return Killed{}, fmt.Errorf("killing: %w", err)
	}
	scope := k.Scope
	since := g.remember(scope)
	var (
		out   = map[fiefs.ID]Outcome{}
		sales []execution.ReportedOrder
		over  = make(chan struct{})
	)
	err := together(
		func() error {
			var (
				killed error
				unsent []Routed
			)
			for range killTries {
				var found []Routed
				found, killed = g.stopAsTold(ctx, func(tell Told) error {
					return g.ledger.KillEach(ctx, k, func(fief fiefs.ID, o Outcome) {
						out[fief] = o
						tell(fief, o)
					})
				})
				unsent = append(unsent, found...)
				if !errors.Is(killed, fiefsapp.ErrKillUnrecorded) {
					// It stands, so ResumeKills and CancelOrders go on with it.
					g.forget(scope, since)
					break
				}
			}
			close(over)
			return errors.Join(killed, g.stopUnsent(ctx, unsent))
		},
		func() error {
			var bad error
			sales, bad = g.sweep(ctx, scope, over)
			return bad
		},
	)
	return Killed{Fiefs: out, Sales: openSales(out, sales), Unbooked: g.bookSoon(ctx)}, err
}

// bookSoon is book for a kill or a revoke, which is over by then and has only to say so: changes that wait may hold
// every connection there is, so it ends after bookPatience. Run books the rest.
func (g *Gateway) bookSoon(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, bookPatience)
	defer cancel()
	return g.book(ctx)
}

// openSales returns the owner's sales that the fiefs' outcomes list, and those the
// broker reports that none of them does, each once.
func openSales(out map[fiefs.ID]Outcome, reported []execution.ReportedOrder) []OpenSale {
	var sales []OpenSale
	for _, fief := range slices.Sorted(maps.Keys(out)) {
		for _, o := range out[fief].Sales {
			sales = append(sales, OpenSale{OpenOrder: o, Fief: fief})
		}
	}
	for i := range reported {
		o := &reported[i]
		at := slices.IndexFunc(sales, func(s OpenSale) bool {
			return s.Ref == o.Ref || s.Intent != "" && o.Ref.OfIntent(s.Fief, s.Intent)
		})
		if at < 0 {
			at, sales = len(sales), append(sales, OpenSale{})
		}
		sales[at].Ref, sales[at].Broker, sales[at].Account = o.Ref, o.BrokerID, o.Account
	}
	return sales
}

// quickly runs fn in a transaction on the connections kills stop fiefs on, which no
// change that waits can take, for dbPatience at most.
func (g *Gateway) quickly(ctx context.Context, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	return g.fiefs.InTxWithin(ctx, dbPatience, dbPatience, fn) //nolint:wrapcheck // the caller says what failed
}

// onDatabase runs steps on the database, each for as long as it says.
type onDatabase func(ctx context.Context, fn func(context.Context) error) error

// patiently runs fn as it is, each step waiting as long as it does by itself.
func patiently(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

// ResumeKills goes on with the kills that stand and didn't stop every fief yet
// (BudgetLedger.ResumeKills), and has the orders cancelled of the agents of those it
// stops.
func (g *Gateway) ResumeKills(ctx context.Context) error {
	unsent, err := g.stopAsTold(ctx, func(tell Told) error { return g.ledger.ResumeKills(ctx, tell) })
	return errors.Join(err, g.stopUnsent(ctx, unsent))
}

// stopAsTold runs kill, and has the orders of the agent of each fief it tells
// cancelled at once, while it goes on with the other fiefs. It returns their intents
// that no order was sent for: those can wait (stopUnsent), and must not take a
// connection that the others are stopped on.
func (g *Gateway) stopAsTold(ctx context.Context, kill func(Told) error) ([]Routed, error) {
	var (
		mu      sync.Mutex
		unsent  []Routed
		failed  []error
		running sync.WaitGroup
		free    = make(chan struct{}, atOnce)
	)
	err := kill(func(fief fiefs.ID, _ Outcome) {
		running.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			waiting, bad := g.stopKilled(ctx, fief)
			mu.Lock()
			defer mu.Unlock()
			unsent, failed = append(unsent, waiting...), append(failed, bad)
		})
	})
	running.Wait()
	return unsent, errors.Join(append(failed, err)...)
}

// openOrders are orders the ledger has open: those sent, and the intents none was sent
// for yet.
type openOrders struct {
	sent   []OrderKey
	unsent []Routed
}

// working returns the orders of the fiefs' agents that the ledger has open. What it
// can't read of one fief or order keeps it from none of the others.
func (g *Gateway) working(ctx context.Context, ids []fiefs.ID) (openOrders, error) {
	var (
		out    openOrders
		failed []error
	)
	for _, fief := range ids {
		found, err := g.store.Working(ctx, fief)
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

// sweep has every order of an agent's cancelled that the broker lists for the scope, and returns the
// owner's sales that it lists there and leaves. It asks each account's broker at once and then every
// sweepEvery, until a sweep that began after over was closed: an order that was on its way reaches the
// broker while the ledger still stops the fiefs, however long it waits for the database.
func (g *Gateway) sweep(ctx context.Context, scope fiefsapp.Scope, over <-chan struct{}) ([]execution.ReportedOrder, error) {
	var (
		mu    sync.Mutex
		sales []execution.ReportedOrder
	)
	err := all(g.accounts.Trading(), func(account ledger.AccountID) error {
		left, err := g.sweepAccount(ctx, account, scope, over)
		mu.Lock()
		defer mu.Unlock()
		sales = append(sales, left...)
		return err
	})
	return sales, err
}

// sweepAccount is sweep for one account.
func (g *Gateway) sweepAccount(ctx context.Context, account ledger.AccountID, scope fiefsapp.Scope, over <-chan struct{}) ([]execution.ReportedOrder, error) {
	var sales []execution.ReportedOrder
	for {
		last := isClosed(over)
		next := time.NewTimer(sweepEvery)
		var left []execution.ReportedOrder
		_, err := g.cancelOn(ctx, account, execution.EventKill, func(o *execution.ReportedOrder) bool {
			if !inScope(o.Ref, scope) {
				return false
			}
			if o.Ref.OwnersSale() {
				left = append(left, *o)
				return false
			}
			return true
		})
		if err == nil {
			// It has all that the ones before had and still is open.
			sales = left
		} else {
			sales = append(sales, left...)
		}
		if last || ctx.Err() != nil {
			next.Stop()
			return sales, err
		}
		select {
		case <-over:
		case <-ctx.Done():
		case <-next.C:
		}
		next.Stop()
	}
}

// isClosed says whether c is closed.
func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}

// Revoke revokes the fief (BudgetLedger.Revoke) and has its agent's orders
// cancelled.
func (g *Gateway) Revoke(ctx context.Context, signed *fiefsapp.SignedRevocation) (Outcome, error) {
	out, err := g.ledger.Revoke(ctx, signed)
	if err != nil {
		return Outcome{}, err
	}
	return out, errors.Join(g.stopFiefs(ctx, []fiefs.ID{signed.Fief}), g.bookSoon(ctx))
}

// CancelSale cancels one of the owner's own sales, as the owner asks: an action apart
// from the kill that left it open, which it works under as well. The gateway doesn't check
// who asks: that it is the owner, in a session of theirs, is the caller's to check, as
// the agent is with BudgetLedger.Submit. It needs no passkey. An agent's order is refused
// with ErrNotOwnersSale.
//
// It takes a sale as a kill lists it (Killed.Sales): by its intent, which ends as with
// Cancel, or by its account and reference when only the broker listed it. What the broker
// confirms unfilled goes back to the fief as units it may sell.
//
// It goes out whatever is unavailable, as Cancel does.
func (g *Gateway) CancelSale(ctx context.Context, s *OpenSale, ownerSession fiefsapp.OwnerSessionID) error {
	if _, err := ownerSession.Actor(); err != nil {
		return fmt.Errorf("cancelling an order: %w", err)
	}
	e := &ending{event: execution.EventCancel, sale: true, session: ownerSession}
	switch {
	case s.Intent != "":
		e.fief, e.intent = s.Fief, s.Intent
	case s.Ref.OwnersSale():
		e.order = OrderKey{Account: s.Account, Ref: s.Ref}
	default:
		return fmt.Errorf("cancelling an order: %w", ErrNotOwnersSale)
	}
	return g.end(ctx, e)
}

// Cancel ends one intent before it is filled, at its expiry (EventExpire) or since the
// agent that sent it withdraws it (EventCancel). The caller has checked that the fief is
// that agent's, and the owner's own sale is refused with ErrOwnersSale (CancelSale). One that is filled or
// over already is left as it is, and one the owner placed by hand is refused with
// ErrNoConnection.
//
// An intent not routed yet is released, at EventExpire only once it is over
// (BudgetLedger.Expire), and so is a routed one whose order was never
// tried. An order the broker has is cancelled, and what it confirms unfilled is
// released. While a call to the broker has no answer nothing is: the order is cancelled
// once it turns up, or the intent released once the broker has shown that it never took
// it (Place).
//
// A cancel goes out whatever is unavailable (D-248): the order of an intent that the
// ledger can't read, or takes too long to, is cancelled by the broker's own list. The
// error then says what failed, and is ErrOrderNotListed too when that list has no order of
// the intent: one may still be on its way. Run asks again in either case until the ledger
// has answered and the cancel is stored. Until then only this process knows of it, so one
// that ends before loses it.
func (g *Gateway) Cancel(ctx context.Context, fief fiefs.ID, id execution.IntentID, event execution.Event) error {
	if event != execution.EventCancel && event != execution.EventExpire {
		return fmt.Errorf("cancelling an order: %w", &execution.OrderTransitionError{Event: event})
	}
	return g.end(ctx, &ending{fief: fief, intent: id, event: event})
}

// ending is one intent to be ended before it is filled: of the fief, on event, and
// whether the owner ends it as a sale of theirs. A sale that only the broker listed is
// named by its order alone.
type ending struct {
	fief   fiefs.ID
	intent execution.IntentID
	order  OrderKey
	event  execution.Event
	sale   bool
	// session is the owner's, for the cancel of a sale.
	session fiefsapp.OwnerSessionID
}

// end does what Cancel and CancelSale do, and keeps what isn't done for Run to go on with
// (endWished).
func (g *Gateway) end(ctx context.Context, e *ending) error {
	read, err := g.tryEnd(ctx, e)
	g.keepWish(e, err != nil && !refusesEnd(err))
	if err != nil {
		err = fmt.Errorf("cancelling an order: %w", err)
	}
	if !read {
		return err
	}
	return errors.Join(err, g.book(ctx))
}

// tryEnd ends the intent, and says whether the ledger answered, so that there is a point
// in booking what came of it.
func (g *Gateway) tryEnd(ctx context.Context, e *ending) (bool, error) {
	if e.intent == "" {
		stored, asked := g.request(ctx, []OrderKey{e.order}, e.why()), g.cancelAll(ctx, []OrderKey{e.order})
		return stored == nil, errors.Join(stored, asked)
	}
	p, err := g.known(ctx, e.intent)
	if err != nil && !errors.Is(err, ErrUnknownIntent) {
		return false, errors.Join(err, g.endListed(ctx, e))
	}
	if err == nil {
		err = e.check(&p)
	}
	if err != nil {
		return true, err
	}
	if !p.over() {
		err = g.stopIntent(ctx, patiently, e.intent, e.why())
	}
	return true, err
}

// endListed cancels the intent's order by the broker's list, or fails with
// ErrOrderNotListed when that has none.
func (g *Gateway) endListed(ctx context.Context, e *ending) error {
	found, err := g.cancelOpen(ctx, e.event, func(o *execution.ReportedOrder) bool {
		return o.Ref.OfIntent(e.fief, e.intent) && o.Ref.OwnersSale() == e.sale
	})
	if err == nil && found == 0 {
		return ErrOrderNotListed
	}
	return err
}

// refusesEnd says whether err is the ledger's no to a cancel, which asking again
// doesn't change.
func refusesEnd(err error) bool {
	for _, no := range []error{ErrUnknownIntent, ErrOwnersSale, ErrNotOwnersSale, ErrNoConnection, ErrHeldForOwner, execution.ErrTransition} {
		if errors.Is(err, no) {
			return true
		}
	}
	return false
}

// keepWish keeps the cancel for endWished, or forgets it.
func (g *Gateway) keepWish(e *ending, keep bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if keep {
		g.wishes[*e] = true
		return
	}
	delete(g.wishes, *e)
}

// endWished goes on with the cancels that the ledger couldn't store, each by itself.
func (g *Gateway) endWished(ctx context.Context) error {
	g.mu.Lock()
	wishes := slices.Collect(maps.Keys(g.wishes))
	g.mu.Unlock()
	return each(wishes, func(e ending) error { return g.end(ctx, &e) })
}

// known returns the intent, once the ledger could read both it and what became of its
// order. The database is given only so long.
func (g *Gateway) known(ctx context.Context, id execution.IntentID) (Placed, error) {
	ctx, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	if _, err := g.store.Placement(ctx, id); err != nil && !errors.Is(err, ErrNoPlacement) {
		return Placed{}, fmt.Errorf("reading the placement: %w", err)
	}
	return p, nil
}

// check fails unless p is the intent that is to end, and whose it is said to be.
func (e *ending) check(p *Placed) error {
	sale := p.Intent.Origin == execution.OriginSellAll
	switch {
	case p.Intent.Fief != e.fief:
		return fmt.Errorf("%w: the fief has none of the ID", ErrUnknownIntent)
	case e.sale && !sale:
		return ErrNotOwnersSale
	case sale && !e.sale && e.event == execution.EventCancel:
		return ErrOwnersSale
	}
	return nil
}

// over says whether there is nothing of the intent left to cancel.
func (p *Placed) over() bool {
	if p.Order != nil {
		return p.Order.Confirmed()
	}
	return p.Intent.State == execution.StateReleased || p.Intent.State == execution.StateRejected
}

// CancelOrders cancels what is to be cancelled and the broker isn't done with:
// what was asked for before, the orders of every fief that is halted, whatever
// halted it, those of a kill or of a cancel that couldn't be stored, and those whose
// intent has expired (D-306), a sale of the owner's too. None of these waits for another,
// nor one account for another. Otherwise the owner's sales are left alone, but for those
// the owner cancels.
func (g *Gateway) CancelOrders(ctx context.Context) error {
	return together(
		func() error { return g.stopUnstored(ctx) },
		func() error { return g.endWished(ctx) },
		func() error { return g.stopHalted(ctx) },
		func() error { return g.stopLate(ctx) },
		func() error {
			asked, err := g.store.Asked(ctx)
			if err != nil {
				return fmt.Errorf("listing the cancels asked for: %w", err)
			}
			return perAccount(asked, func(o OrderKey) error { return g.pursue(ctx, o) })
		},
	)
}

// stopLate has the orders cancelled whose intents have expired. What of one filled stays, and
// the rest is released once the broker confirms the cancel.
func (g *Gateway) stopLate(ctx context.Context) error {
	at, err := g.fiefs.Now(ctx)
	if err != nil {
		return fmt.Errorf("reading the time: %w", err)
	}
	late, err := g.store.Late(ctx, at)
	if err != nil {
		return fmt.Errorf("listing the expired orders: %w", err)
	}
	return g.stopRouted(ctx, patiently, late, asked{event: execution.EventExpire})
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
	open, err := g.working(ctx, ids)
	return errors.Join(err, g.stopOpen(ctx, open))
}

// stopKilled has the orders cancelled of a fief that a kill just stopped, and returns
// its intents that no order was sent for. It lists them on
// the kills' own connections, since changes that wait may hold all the others, and on
// one of those only if that fails, for as long as a halt waits. Run goes on with what it misses.
func (g *Gateway) stopKilled(ctx context.Context, fief fiefs.ID) ([]Routed, error) {
	var open openOrders
	err := g.quickly(ctx, func(ctx context.Context) error {
		var bad error
		open, bad = g.working(ctx, []fiefs.ID{fief})
		return bad
	})
	stopped := g.stopSent(ctx, open.sent)
	if err == nil {
		return open.unsent, stopped
	}
	soon, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	again, err := g.working(soon, []fiefs.ID{fief})
	return append(open.unsent, again.unsent...), errors.Join(err, stopped, g.stopSent(ctx, again.sent))
}

// stopSent has the orders cancelled for a kill.
func (g *Gateway) stopSent(ctx context.Context, orders []OrderKey) error {
	return g.stopAll(ctx, orders, stopped())
}

// stopUnsent sees to it that no order is placed for the intents of the fiefs a kill stopped. Nothing
// hurries: the fiefs are suspended, which every attempt checks before it is sent. So all of it together
// waits for the database only as long as a halt does, and CancelOrders goes on with the rest.
func (g *Gateway) stopUnsent(ctx context.Context, intents []Routed) error {
	soon, cancel := context.WithTimeout(ctx, dbPatience)
	defer cancel()
	return g.stopRouted(ctx, func(_ context.Context, fn func(context.Context) error) error { return fn(soon) }, intents, stopped())
}

// stopOpen has the orders cancelled of fiefs that are halted.
func (g *Gateway) stopOpen(ctx context.Context, open openOrders) error {
	return together(
		func() error { return g.stopSent(ctx, open.sent) },
		func() error { return g.stopRouted(ctx, patiently, open.unsent, stopped()) },
	)
}

// stopRouted has the orders of the intents cancelled as why asks, each account's by
// themselves. What it asks the database it asks through db.
func (g *Gateway) stopRouted(ctx context.Context, db onDatabase, intents []Routed, why asked) error {
	var failed []error
	on := map[ledger.AccountID][]Routed{}
	for _, r := range intents {
		// One whose account isn't known is tried all the same, and so is one the broker
		// was to place for a fief that is manual by now.
		var account ledger.AccountID
		err := db(ctx, func(ctx context.Context) error {
			var bad error
			account, bad = g.accounts.Account(ctx, r.Fief)
			return bad //nolint:wrapcheck // wrapped below
		})
		if err != nil && !errors.Is(err, ErrNoConnection) {
			failed = append(failed, fmt.Errorf("finding the account of fief %q: %w", r.Fief, err))
		}
		on[account] = append(on[account], r)
	}
	return errors.Join(append(failed, all(slices.Collect(maps.Values(on)), func(of []Routed) error {
		return each(of, func(r Routed) error { return g.stopIntent(ctx, db, r.Intent, why) })
	}))...)
}

// stopStray has the orders cancelled that the broker lists under a reference of
// one of the fiefs' agents: orders the ledger can't read, or lost.
func (g *Gateway) stopStray(ctx context.Context, ids []fiefs.ID) error {
	_, err := g.cancelOpen(ctx, execution.EventKill, func(o *execution.ReportedOrder) bool {
		return !o.Ref.OwnersSale() && slices.ContainsFunc(ids, o.Ref.OfFief)
	})
	return err
}

// stopIntent has the intent's order cancelled as why asks, or sees to it that none
// is ever placed when none was tried. What it asks the database it asks through db.
func (g *Gateway) stopIntent(ctx context.Context, db onDatabase, id execution.IntentID, why asked) error {
	var p Placement
	err := db(ctx, func(ctx context.Context) error {
		var bad error
		p, bad = g.store.Placement(ctx, id)
		if errors.Is(bad, ErrNoPlacement) {
			p, bad = g.forestall(ctx, id, why)
		}
		return bad
	})
	if errors.Is(err, ErrReferenceTaken) {
		return db(ctx, func(ctx context.Context) error { return g.giveUp(ctx, id) })
	}
	if err != nil {
		return fmt.Errorf("stopping the order of intent %q: %w", id, err)
	}
	if p.State == PlacementWithdrawn || p.Ref == "" {
		return nil
	}
	return g.stopAll(ctx, []OrderKey{p.order()}, why)
}

// forestall withdraws an intent no order was placed for. Its row is the one an
// attempt to place it adds first, so only one of the two takes place: with the
// other's there already it returns that. An intent that isn't routed has nothing
// to withdraw: its expiry or its agent's withdrawal releases it, a kill leaves it
// to the ledger, and there is no placement to return. The broker isn't asked, so it takes
// no trading connection.
func (g *Gateway) forestall(ctx context.Context, id execution.IntentID, why asked) (Placement, error) {
	fief, err := g.intents.Fief(ctx, id)
	if err != nil {
		return Placement{}, fmt.Errorf("finding the intent: %w", err)
	}
	var p Placement
	err = g.inTx(ctx, func(ctx context.Context) error {
		var bad error
		p, bad = g.withdrawLocked(ctx, fief, id, why)
		return bad
	})
	if err != nil {
		return Placement{}, fmt.Errorf("withdrawing the intent: %w", err)
	}
	return p, nil
}

// withdrawLocked does what forestall does under the fief's lock, which it takes. It
// gives no authority, so it asks for no kill.
func (g *Gateway) withdrawLocked(ctx context.Context, fief fiefs.ID, id execution.IntentID, why asked) (Placement, error) {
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
		return g.withdrawFirst(ctx, i, refOf(&rec, i), rec.Fief.Account, why)
	case i.State == execution.StateRouted && why.event != execution.EventKill:
		// The owner placed it by hand, maybe just now.
		return Placement{}, ErrNoConnection
	case i.State == execution.StateReserved || i.State == execution.StateAwaitingApproval:
		return Placement{}, g.releaseUnrouted(ctx, id, why.event)
	}
	return Placement{}, nil
}

// releaseUnrouted releases an intent not routed yet, at its expiry or its agent's
// withdrawal. For a kill the ledger does it.
func (g *Gateway) releaseUnrouted(ctx context.Context, id execution.IntentID, event execution.Event) error {
	var err error
	switch event { //nolint:exhaustive // the two that end an intent here
	case execution.EventExpire:
		_, err = g.ledger.Expire(ctx, id)
	case execution.EventCancel:
		_, err = g.ledger.Withdraw(ctx, id)
	}
	return err
}

// withdrawFirst stores that the order of the routed intent i is withdrawn before
// any attempt at it, or returns the placement an attempt has stored.
func (g *Gateway) withdrawFirst(
	ctx context.Context, i *execution.Intent, ref execution.ClientRef, account ledger.AccountID, why asked,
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
	return p, errors.Join(g.ask(ctx, p.order(), why, at), g.store.Finish(ctx, p.order(), at),
		g.store.Receive(ctx, account, &Reading{Events: []BrokerEvent{*notSent(ref, i)}}, at))
}

// stopAll asks the broker at once to cancel the orders, and stores that they are
// to be cancelled, so that Run goes on asking until the broker is done with them.
// Neither waits for the other.
func (g *Gateway) stopAll(ctx context.Context, orders []OrderKey, why asked) error {
	return together(
		func() error { return g.request(ctx, orders, why) },
		func() error { return g.cancelAll(ctx, orders) },
	)
}

// request stores that the orders are to be cancelled. The database is given only so
// long.
func (g *Gateway) request(ctx context.Context, orders []OrderKey, why asked) error {
	quick, cancel := context.WithTimeout(ctx, askPatience)
	defer cancel()
	return each(orders, func(o OrderKey) error { return g.ask(quick, o, why, g.now().UTC()) })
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
		open, err := g.cancelOpen(ctx, execution.EventKill, func(o *execution.ReportedOrder) bool { return !o.Ref.OwnersSale() && inScope(o.Ref, scope) })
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

// cancelOpen has every open order of ours cancelled on event that wanted picks, on every
// account by itself, and returns how many there were. wanted is called from
// several goroutines.
func (g *Gateway) cancelOpen(ctx context.Context, event execution.Event, wanted func(*execution.ReportedOrder) bool) (int, error) {
	var count atomic.Int64
	err := all(g.accounts.Trading(), func(account ledger.AccountID) error {
		n, err := g.cancelOn(ctx, account, event, wanted)
		count.Add(int64(n))
		return err
	})
	return int(count.Load()), err
}

// cancelOn is cancelOpen on one account.
func (g *Gateway) cancelOn(ctx context.Context, account ledger.AccountID, event execution.Event, wanted func(*execution.ReportedOrder) bool) (int, error) {
	open, err := g.listOpen(ctx, account)
	if err != nil {
		return 0, err
	}
	var found []OrderKey
	for i := range open {
		o := &open[i]
		o.Account = account
		if o.Ref.Ours() && wanted(o) {
			found = append(found, OrderKey{Account: account, Ref: o.Ref})
		}
	}
	return len(found), g.stopAll(ctx, found, asked{event: event})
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
