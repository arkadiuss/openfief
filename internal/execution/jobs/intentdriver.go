package jobs

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// DriveEvery is how long the intents' driver waits after each round. One that needs no
// approval is routed when it is submitted, so a round finds what a stopped core or a failure
// left, and what is past its time.
const DriveEvery = 5 * time.Second

// WaitingRounds goes over the waiting intents: *app.Router.
type WaitingRounds interface {
	RouteWaiting(ctx context.Context) error
}

// AskingRounds asks the owner about the orders that wait for their approval: *app.OrderAsking.
type AskingRounds interface {
	AskWaiting(ctx context.Context) error
}

// WaitingIntents lists the intents that hold a reservation and are no order yet:
// *app.BudgetLedger.
type WaitingIntents interface {
	Waiting(ctx context.Context) ([]app.Waiting, error)
}

// FiefAccounts reads the account of a fief.
type FiefAccounts interface {
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// Failures logs what fails in a loop that tries again within seconds, so that one that goes on
// isn't logged at every round, and no failure's text is (GR-12).
type Failures struct {
	// Failed logs that what failed by the failure's kinds.
	Failed func(ctx context.Context, what string, err error)
	// Say logs what, with attrs, unless it was said of the same subject lately.
	Say func(ctx context.Context, what, subject string, attrs ...slog.Attr)
}

// Driving is what a driver works with.
type Driving struct {
	Rounds  WaitingRounds
	Asking  AskingRounds
	Waiting WaitingIntents
	Fiefs   FiefAccounts
	Now     func() time.Time
	Log     Failures
}

// IntentDriver has the intents that wait routed or ended (app.Router.RouteWaiting), or put
// before the owner, and keeps which nothing can.
type IntentDriver struct {
	with Driving

	mu sync.Mutex
	// seen are the stuck fiefs of the last round that could list them, nil before one did.
	seen map[fiefs.ID]app.SeenStuck
}

// NewIntentDriver returns the driver of the waiting intents.
func NewIntentDriver(with *Driving) *IntentDriver { return &IntentDriver{with: *with} }

// Run makes a round at once and then every DriveEvery, until ctx ends.
func (d *IntentDriver) Run(ctx context.Context) {
	tick := time.NewTicker(DriveEvery)
	defer tick.Stop()
	for ctx.Err() == nil {
		d.Round(ctx)
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
}

// Round goes over the intents once. What fails is tried again by a later one.
func (d *IntentDriver) Round(ctx context.Context) {
	if err := d.with.Rounds.RouteWaiting(ctx); err != nil && ctx.Err() == nil {
		d.with.Log.Failed(ctx, "intents that wait couldn't all be routed or ended; they are tried again", err)
	}
	// After the round, so that the owner isn't asked about one that just ended.
	if err := d.with.Asking.AskWaiting(ctx); err != nil && ctx.Err() == nil {
		d.with.Log.Failed(ctx, "the owner couldn't be asked about every order that waits for their approval; it is tried again", err)
	}
	stuck, err := d.stuck(ctx)
	if err != nil {
		if ctx.Err() == nil {
			d.with.Log.Failed(ctx, "the intents that nothing can end couldn't be listed", err)
		}
		return
	}
	for _, s := range stuck {
		d.with.Log.Say(ctx, "a fief's rules can't be read, so nothing routes its agent's waiting intents, and one without an expiry of its own never ends", string(s.Fief),
			slog.String("fief", string(s.Fief)), slog.Int("intents", s.Intents))
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen = app.KeepStuck(d.seen, stuck, d.with.Now())
}

// StuckLong returns the fiefs that the driver saw stuck for long (app.StuckLong).
func (d *IntentDriver) StuckLong() ([]app.StuckFief, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return app.StuckLong(d.seen, d.with.Now()) //nolint:wrapcheck // the caller tells what it can't say
}

// stuck returns the fiefs with intents that nothing can end (app.Unendable), with their
// accounts, in the order of their IDs.
func (d *IntentDriver) stuck(ctx context.Context) ([]app.StuckFief, error) {
	waiting, err := d.with.Waiting.Waiting(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting intents: %w", err)
	}
	of := app.Unendable(waiting)
	out := make([]app.StuckFief, 0, len(of))
	for id, n := range of {
		account, _, err := d.with.Fiefs.Account(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("reading a fief's account: %w", err)
		}
		out = append(out, app.StuckFief{Account: account, Fief: id, Intents: n})
	}
	slices.SortFunc(out, func(a, b app.StuckFief) int { return cmp.Compare(a.Fief, b.Fief) })
	return out, nil
}
