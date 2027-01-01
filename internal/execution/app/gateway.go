package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The defaults of the two durations that are the owner's to set (D-286). They are to be
// checked on a paper account before any live fief.
const (
	// DefaultStale is how old the last completed comparison may be.
	DefaultStale = 15 * time.Minute
	// DefaultConfirm is how long an unexplained difference lasts before it suspends.
	DefaultConfirm = 30 * time.Minute
)

// The defaults of the four durations that are the install's to set (D-286). They are
// placeholders: nothing has been measured yet.
const (
	DefaultCallTimeout = 10 * time.Second
	DefaultSettle      = 30 * time.Second
	DefaultEvery       = 5 * time.Minute
	DefaultInFlight    = 5 * time.Minute
)

// GatewayParams are the gateway's durations. Two are the owner's to set, Stale and
// Patience.Confirm, and Lag is the broker's connection's to state. The others are the
// install's. Fit says what each may be.
type GatewayParams struct {
	// CallTimeout is how long a call to the broker may take.
	CallTimeout time.Duration
	// Settle is how long after a call is over an order it made may still be unknown
	// to the broker, and how far the clocks of the replicas, the database and the
	// broker may differ, together.
	Settle time.Duration
	// Every is how often an account is compared with the broker, besides after each
	// fill. It is no longer than Stale.
	Every time.Duration
	// Lag is how long the broker's orders, holdings and cash may take to show what
	// it reported.
	Lag time.Duration
	// Stale is how old the last completed comparison of an account may be for its fiefs
	// to trade (Freshness).
	Stale time.Duration
	// Patience is how long a difference stays before it suspends a fief.
	Patience execution.Patience
	// Unread has the text of each setting that is no duration, whose default is above.
	Unread map[Setting]string
}

// DefaultGatewayParams returns the defaults, with the lag the broker's connection states.
func DefaultGatewayParams(lag time.Duration) GatewayParams {
	return GatewayParams{
		CallTimeout: DefaultCallTimeout, Settle: DefaultSettle, Every: DefaultEvery, Lag: lag, Stale: DefaultStale,
		Patience: execution.Patience{Confirm: DefaultConfirm, InFlight: DefaultInFlight},
	}
}

// late is how long what isn't there yet may look like a difference: a call, the time
// until the broker knows its order, and what its lists lag behind.
func (p GatewayParams) late() time.Duration { return p.CallTimeout + p.Settle + p.Lag }

// Gateway is the broker side of the order gateway (D-234, D-240): it carries the
// intents the budget ledger routed to the broker, cancels what a kill or a
// suspension stops, books what the broker reports and compares the two.
//
// Everything it does is driven by what is stored, so Run can stop anywhere and
// another run, of this replica or another, goes on.
type Gateway struct {
	ledger   *BudgetLedger
	fiefs    GatewayFiefs
	intents  Store
	store    GatewayStore
	broker   Broker
	accounts Accounts
	besides  AccountLedger
	signers  fiefsapp.Signers
	outbox   fiefsapp.Outbox
	params   GatewayParams
	// conflicts are the durations that had to be changed to fit (Conflicts).
	conflicts []Conflict
	now       func() time.Time

	// stops are the kills that aren't stored, or not yet, whose orders this process
	// has cancelled from the broker's own list until none is left (stopUnstored).
	mu    sync.Mutex
	stops map[fiefsapp.Scope]time.Time
	// wishes are the cancels of single intents that the ledger couldn't store (endWished).
	wishes map[ending]bool
	// tried are the accounts this process has tried to compare (Tried).
	tried map[ledger.AccountID]bool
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
	Books    AccountLedger
	// Signers tell whether the passkey behind the approval of an order still works.
	Signers fiefsapp.Signers
	Outbox  fiefsapp.Outbox
	Now     func() time.Time
}

// NewGateway returns the gateway over d. It works with the durations that fit
// (GatewayParams.Fit), and Conflicts says which of params don't.
func NewGateway(d *GatewayDeps, params GatewayParams) *Gateway {
	fitting, conflicts := params.Fit()
	return &Gateway{
		ledger: d.Ledger, fiefs: d.Fiefs, intents: d.Intents, store: d.Store, broker: shortIDs{d.Broker}, accounts: d.Accounts, besides: d.Books,
		signers: d.Signers, outbox: d.Outbox, params: fitting, conflicts: conflicts, now: d.Now, stops: map[fiefsapp.Scope]time.Time{}, wishes: map[ending]bool{}, tried: map[ledger.AccountID]bool{},
	}
}

// Conflicts returns the settings that conflict, for the owner to see. While there is one
// the gateway takes no new intent and sends no agent's order, and does all else.
func (g *Gateway) Conflicts() []Conflict { return slices.Clone(g.conflicts) }

// Tried says whether this process has tried to compare the account with the broker, whatever
// came of it, and kept what did. Until it has, an old comparison says only that nothing ran
// meanwhile. Ask before reading the comparisons, since one may be made in between.
func (g *Gateway) Tried(account ledger.AccountID) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.tried[account]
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
// long holds up a cancel, and so have what a kill left to cancel and the cancels the
// ledger couldn't store, which need no database, and the kills that aren't finished, which may wait for a fief.
// First it gives failed each setting that conflicts, as ErrSettings.
func (g *Gateway) Serve(ctx context.Context, every time.Duration, failed func(error)) {
	for i := range g.conflicts {
		failed(fmt.Errorf("%w, so no new order is taken or sent: %s", ErrSettings, &g.conflicts[i]))
	}
	var loops sync.WaitGroup
	for _, do := range []func(context.Context) error{g.stopUnstored, g.endWished, g.CancelOrders, g.ResumeKills, g.work} {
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

// triedTo notes that this process has tried to compare the account.
func (g *Gateway) triedTo(account ledger.AccountID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tried[account] = true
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
	patience execution.Patience
	// conflict says that the gateway's settings conflict.
	conflict bool
	now      func() time.Time
}

// NewFreshness returns the check of the comparisons in store, which the gateway makes
// with the same params.
func NewFreshness(accounts Accounts, store Comparisons, params GatewayParams, now func() time.Time) *Freshness {
	fitting, conflicts := params.Fit()
	return &Freshness{
		accounts: accounts, store: store, limit: fitting.Stale, patience: fitting.Patience, conflict: len(conflicts) > 0, now: now,
	}
}

// Reconciled fails with ErrNotReconciled unless the last completed comparison of the
// fief's account began no longer than GatewayParams.Stale ago, and found nothing of the
// fief's that differs without an explanation, or by now with none any more
// (execution.Patience.Explains). One that failed since changes nothing: it
// says no more than that none was completed. Another fief's difference is that fief's
// alone. A manual fief's account has no broker to be compared with, and passes. Any other
// fief's that has no trading connection now fails with ErrAccountMissing, however lately
// it was compared. While the gateway's settings conflict every fief but a manual one fails
// with ErrSettings: how lately is good enough isn't known then.
func (f *Freshness) Reconciled(ctx context.Context, fief fiefs.ID) error {
	account, err := f.accounts.Account(ctx, fief)
	if errors.Is(err, ErrNoConnection) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("finding the fief's account: %w", err)
	}
	if f.conflict {
		return ErrSettings
	}
	if !slices.Contains(f.accounts.Trading(), account) {
		return ErrAccountMissing
	}
	latest, err := f.store.Latest(ctx, account)
	if err != nil {
		return fmt.Errorf("reading the latest comparison: %w", err)
	}
	return f.check(&latest.Complete, fief)
}

// check fails with ErrNotReconciled unless the comparison is good enough for the
// fief.
func (f *Freshness) check(last *Comparison, fief fiefs.ID) error {
	switch {
	case last.ID == 0:
		return fmt.Errorf("%w: it never was", ErrNotReconciled)
	case f.now().Sub(last.Started) > f.limit:
		return fmt.Errorf("%w: the last completed comparison is too old", ErrNotReconciled)
	}
	for i := range last.Findings {
		d := &last.Findings[i]
		if d.Fief == fief && (d.Confirmed || !f.patience.Explains(d, f.now())) {
			return fmt.Errorf("%w: the fief's share differs", ErrNotReconciled)
		}
	}
	return nil
}
