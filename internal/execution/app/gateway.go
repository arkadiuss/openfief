package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// ErrInvalidParams reports GatewayParams that can't be worked with.
var ErrInvalidParams = errors.New("the gateway's durations are positive, a difference is confirmed after any delay, and the broker remembers for longer than a call and its settling")

// GatewayParams are the gateway's durations. None is decided yet.
type GatewayParams struct {
	// CallTimeout is how long a call to the broker may take.
	CallTimeout time.Duration
	// Settle is how long after a call is over an order it made may still be unknown
	// to the broker, and how far the replicas' clocks may differ, together.
	Settle time.Duration
	// Memory is how long the broker still knows an order that is done. What
	// became of an attempt older than that can't be asked any more, so it is never
	// repeated, and is the owner's to settle.
	Memory time.Duration
	// Every is how often an account is compared with the broker, besides after each
	// fill.
	Every time.Duration
	// Lag is how long the broker's orders, holdings and cash may take to show what
	// it reported.
	Lag time.Duration
	// Patience is how long a difference stays before it suspends a fief.
	Patience execution.Patience
}

// check fails with ErrInvalidParams unless each duration is long enough for what
// the others may take.
func (p *GatewayParams) check() error {
	for _, d := range []time.Duration{p.CallTimeout, p.Settle, p.Every, p.Lag} {
		if d <= 0 {
			return ErrInvalidParams
		}
	}
	// What a call, the broker's lists and an order on its way can make look like a
	// difference has to be over before one is confirmed.
	late := p.CallTimeout + p.Settle + p.Lag
	if p.Patience.Confirm < late || p.Patience.InFlight < p.Patience.Confirm || p.Memory <= p.CallTimeout+2*p.Settle {
		return ErrInvalidParams
	}
	return nil
}

// Gateway is the broker side of the order gateway (D-234, D-240): it carries the
// intents the budget ledger routed to the broker, cancels what a kill or a
// suspension stops, books what the broker reports and compares the two.
//
// Everything it does is driven by what is stored, so Run can stop anywhere and
// another run, of this replica or another, goes on. Nothing calls it in the
// product yet.
type Gateway struct {
	ledger   *BudgetLedger
	fiefs    GatewayFiefs
	intents  Store
	store    GatewayStore
	broker   Broker
	accounts Accounts
	outbox   fiefsapp.Outbox
	params   GatewayParams
	now      func() time.Time

	// stops are the kills that aren't stored, or not yet, whose orders this process
	// has cancelled from the broker's own list until none is left (stopUnstored).
	mu    sync.Mutex
	stops map[fiefsapp.Scope]time.Time
}

// GatewayDeps are what a Gateway works with. Its stores join one transaction,
// which the ledger's do too.
type GatewayDeps struct {
	Ledger   *BudgetLedger
	Fiefs    GatewayFiefs
	Intents  Store
	Store    GatewayStore
	Broker   Broker
	Accounts Accounts
	Outbox   fiefsapp.Outbox
	Now      func() time.Time
}

// NewGateway returns the gateway over d.
func NewGateway(d *GatewayDeps, params GatewayParams) (*Gateway, error) {
	if err := params.check(); err != nil {
		return nil, err
	}
	return &Gateway{
		ledger: d.Ledger, fiefs: d.Fiefs, intents: d.Intents, store: d.Store, broker: d.Broker, accounts: d.Accounts, outbox: d.Outbox,
		params: params, now: d.Now, stops: map[fiefsapp.Scope]time.Time{},
	}, nil
}

// Run does all there is to do once: it goes on with the kills and cancels, books
// what the broker reported, places what is routed and compares the accounts that
// are due. A step that fails keeps none of the others from being tried, and is done again by the next run:
// what is asked of the gateway is done once some run has gone well. Serve calls it.
func (g *Gateway) Run(ctx context.Context) error {
	stopped := together(func() error { return g.CancelOrders(ctx) }, func() error { return g.ResumeKills(ctx) })
	return errors.Join(stopped, g.work(ctx))
}

// Serve does what there is to do every so often until ctx is done, from as many
// replicas as there are, and gives what fails to failed, from several goroutines.
// Cancelling has a loop of its own, so that no placing or comparing that takes
// long holds up a cancel, and so have what a kill left to cancel, which needs no
// database, and the kills that aren't finished, which may wait for a fief.
func (g *Gateway) Serve(ctx context.Context, every time.Duration, failed func(error)) {
	var loops sync.WaitGroup
	for _, do := range []func(context.Context) error{g.stopUnstored, g.CancelOrders, g.ResumeKills, g.work} {
		loops.Go(func() {
			tick := time.NewTicker(every)
			defer tick.Stop()
			for ctx.Err() == nil {
				if err := do(ctx); err != nil && ctx.Err() == nil {
					failed(err)
				}
				select {
				case <-tick.C:
				case <-ctx.Done():
				}
			}
		})
	}
	loops.Wait()
}

// work is what Run does besides stopping.
func (g *Gateway) work(ctx context.Context) error {
	return errors.Join(g.ReceiveEvents(ctx), g.PlaceOrders(ctx), g.reconcileDue(ctx))
}

// Freshness says whether a fief's account was reconciled lately, which
// Sources.Reconciled asks before an intent is taken (D-248).
type Freshness struct {
	accounts Accounts
	store    Comparisons
	limit    time.Duration
	now      func() time.Time
}

// NewFreshness returns the check of comparisons in store no older than limit.
func NewFreshness(accounts Accounts, store Comparisons, limit time.Duration, now func() time.Time) *Freshness {
	return &Freshness{accounts: accounts, store: store, limit: limit, now: now}
}

// Reconciled fails with ErrNotReconciled unless the latest comparison of the
// fief's account didn't fail, began no longer than the limit ago, and found
// nothing of the fief's that differs without an explanation. Another fief's
// difference is that fief's alone. An account with no trading connection has no
// broker to be compared with, and passes.
func (f *Freshness) Reconciled(ctx context.Context, fief fiefs.ID) error {
	account, err := f.accounts.Account(ctx, fief)
	if errors.Is(err, ErrNoConnection) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("finding the fief's account: %w", err)
	}
	latest, err := f.store.Latest(ctx, account)
	if err != nil {
		return fmt.Errorf("reading the latest comparison: %w", err)
	}
	return f.check(&latest.Last, fief)
}

// check fails with ErrNotReconciled unless the comparison is good enough for the
// fief.
func (f *Freshness) check(last *Comparison, fief fiefs.ID) error {
	switch {
	case last.ID == 0:
		return fmt.Errorf("%w: it never was", ErrNotReconciled)
	case last.Failed != "":
		return fmt.Errorf("%w: the latest comparison failed", ErrNotReconciled)
	case f.now().Sub(last.Started) > f.limit:
		return fmt.Errorf("%w: the latest comparison is too old", ErrNotReconciled)
	}
	for i := range last.Findings {
		d := &last.Findings[i]
		if d.Fief == fief && (d.Confirmed || !d.Kind.Explained()) {
			return fmt.Errorf("%w: the fief's share differs", ErrNotReconciled)
		}
	}
	return nil
}
