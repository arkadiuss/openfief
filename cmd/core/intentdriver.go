package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionjobs "github.com/arkadiuss/openfief/internal/execution/jobs"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// driveEvery is how long the intents' driver waits after each round. One that needs no
// approval is routed when it is submitted, so a round finds what a stopped core or a failure
// left, and what is past its time.
const driveEvery = 5 * time.Second

// waitingRounds goes over the waiting intents: *executionapp.Router.
type waitingRounds interface {
	RouteWaiting(ctx context.Context) error
}

// askingRounds asks the owner about the orders that wait for their approval:
// *executionapp.OrderAsking.
type askingRounds interface {
	AskWaiting(ctx context.Context) error
}

// waitingIntents lists the intents that hold a reservation and are no order yet:
// *executionapp.BudgetLedger.
type waitingIntents interface {
	Waiting(ctx context.Context) ([]executionapp.Waiting, error)
}

// errNotDriven reports intents that weren't looked at for long enough to say what is stuck.
var errNotDriven = fmt.Errorf("%w: the waiting intents weren't looked at for long enough yet", attentionapp.ErrUndecided)

// intentDriver has the intents that wait routed or ended (executionapp.Router.RouteWaiting),
// or put before the owner, and says which nothing can.
type intentDriver struct {
	rounds  waitingRounds
	asking  askingRounds
	waiting waitingIntents
	fiefs   executionjobs.WatchedFiefs
	now     func() time.Time
	log     *quietFailures

	mu sync.Mutex
	// seen are the stuck fiefs of the last round that could list them, nil before one did.
	seen map[string]stuckFief
}

// stuckFief is a fief whose intents nothing can route or end, since a round first saw so.
type stuckFief struct {
	attentionapp.StuckIntents

	since time.Time
}

// run makes a round at once and then every driveEvery, until ctx ends.
func (d *intentDriver) run(ctx context.Context) {
	tick := time.NewTicker(driveEvery)
	defer tick.Stop()
	for ctx.Err() == nil {
		d.round(ctx)
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
}

// round goes over the intents once. What fails is tried again by a later one.
func (d *intentDriver) round(ctx context.Context) {
	if err := d.rounds.RouteWaiting(ctx); err != nil && ctx.Err() == nil {
		d.log.failed(ctx, "intents that wait couldn't all be routed or ended; they are tried again", err)
	}
	// After the round, so that the owner isn't asked about one that just ended.
	if err := d.asking.AskWaiting(ctx); err != nil && ctx.Err() == nil {
		d.log.failed(ctx, "the owner couldn't be asked about every order that waits for their approval; it is tried again", err)
	}
	stuck, err := d.stuck(ctx)
	if err != nil {
		if ctx.Err() == nil {
			d.log.failed(ctx, "the intents that nothing can end couldn't be listed", err)
		}
		return
	}
	for _, s := range stuck {
		d.log.say(ctx, "a fief's rules can't be read, so nothing routes its agent's waiting intents, and one without an expiry of its own never ends", s.Fief,
			slog.String("fief", s.Fief), slog.Int("intents", s.Intents))
	}
	d.keep(stuck)
}

// keep keeps what the round found, with since when each fief is stuck.
func (d *intentDriver) keep(stuck []attentionapp.StuckIntents) {
	d.mu.Lock()
	defer d.mu.Unlock()
	next := make(map[string]stuckFief, len(stuck))
	for _, s := range stuck {
		since := d.now()
		if before, there := d.seen[s.Fief]; there {
			since = before.since
		}
		next[s.Fief] = stuckFief{StuckIntents: s, since: since}
	}
	d.seen = next
}

// stuckLong returns the fiefs that are stuck for longer than executionapp.UncheckedAfter: rules that can't
// be read for a moment are nothing to tell the owner of. It fails before the first round and
// while one is stuck for less, since what an earlier core found of it still stands.
func (d *intentDriver) stuckLong() ([]attentionapp.StuckIntents, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.seen == nil {
		return nil, errNotDriven
	}
	out := make([]attentionapp.StuckIntents, 0, len(d.seen))
	for _, s := range d.seen {
		if d.now().Sub(s.since) < executionapp.UncheckedAfter {
			return nil, fmt.Errorf("%w: %s", errNotDriven, s.Fief)
		}
		out = append(out, s.StuckIntents)
	}
	return out, nil
}

// stuck returns the fiefs whose agents' intents wait while their rules can't be read, by the
// time their scope ends, which only such a fief's intents lack (executionapp.Waiting).
func (d *intentDriver) stuck(ctx context.Context) ([]attentionapp.StuckIntents, error) {
	waiting, err := d.waiting.Waiting(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting intents: %w", err)
	}
	of := map[fiefs.ID]int{}
	for i := range waiting {
		if w := &waiting[i]; w.Origin == execution.OriginAgent && w.ScopeEndsAt.IsZero() {
			of[w.Fief]++
		}
	}
	out := make([]attentionapp.StuckIntents, 0, len(of))
	for id, n := range of {
		account, _, err := d.fiefs.Account(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("reading a fief's account: %w", err)
		}
		out = append(out, attentionapp.StuckIntents{Account: account, Fief: string(id), Intents: n})
	}
	slices.SortFunc(out, func(a, b attentionapp.StuckIntents) int { return cmp.Compare(a.Fief, b.Fief) })
	return out, nil
}
