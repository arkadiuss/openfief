package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// agentWakes wake the agents of the fiefs (D-260).
type agentWakes struct {
	*orchestrationapp.Wakes

	// stopping is closed once the core begins to stop; nil never is.
	stopping <-chan struct{}
	log      *slog.Logger
}

// newAgentWakes returns the wakes over d's database: f are the fiefs there and worth values them,
// venue and prices are their market's days and stored prices, and gate says whether agents may run.
func newAgentWakes(d *tradingDeps, f *fiefsapp.Fiefs, worth fiefValuer, venue venueCalendar, prices pricesBetween, closes *storedCloses, gate agentGate) (*agentWakes, error) {
	runner := d.runner
	if runner == nil {
		runner = startsNobody{}
	}
	db := joined(d.pool)
	store, theses := fiefspg.New(db), thesispg.New(db)
	market := &fiefMarkets{fiefs: store, prices: prices, venue: venue}
	wakes, err := orchestrationapp.New(&orchestrationapp.Setup{
		Store: orchestrationpg.New(db, orchestrationpg.WithClock(d.played)), Kills: f, Switches: gate, Calendar: market, Prices: market, Runner: runner,
		Lists: &fiefLists{fiefs: store}, Closes: &movedCloses{closes: closes.closePrices},
		Fiefs: &followedFiefs{fiefs: store, theses: theses, agents: f, rights: identityapp.FiefRights(d.access.authorizer)},
		Queue: jobs.Queued{Client: d.changes.insert, Tx: func(ctx context.Context) (pgx.Tx, bool) {
			tx, ok := txOf(ctx)
			return tx.Tx, ok
		}},
		Auditor: &tradingAudit{queue: d.changes, fiefs: store, theses: theses},
		Figures: reviewFigures{pages: &fiefPages{fiefs: store, values: worth, log: d.log}}, Limits: orchestration.DefaultLimits(), Location: d.loc, Now: d.now,
	})
	if err != nil {
		return nil, fmt.Errorf("the agents' wakes: %w", err)
	}
	return &agentWakes{Wakes: wakes, stopping: d.stopping, log: d.log}, nil
}

// Run runs the wake, and ends it as cut short once the core begins to stop: a wake may take
// longer than the core has for that.
func (w *agentWakes) Run(ctx context.Context, id orchestrationapp.WakeID) (orchestrationapp.Wake, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-w.stopping:
			cancel()
		case <-ctx.Done():
		}
	}()
	return w.Wakes.Run(ctx, id) //nolint:wrapcheck // the job says what failed
}

const (
	// wakeLooks is how many fiefs a core looks at together.
	wakeLooks = 1
	// agentsAwake is how many agents are awake at once.
	agentsAwake = 2
	// wakeStops is how many agents are stopped at once.
	wakeStops = 2
)

// jobs are the River jobs of the trading: those that wake its agents, none without trading. None
// does anything while a demo's past isn't complete, since the run that plays it works on the same
// fiefs at another time: to this core's clock each of their wakes is long overdue.
func (t *trading) jobs() []valuationpg.Job {
	if t == nil {
		return nil
	}
	w, waits := t.wakes, untilComplete(t.history)
	none := func(*river.Workers) error { return nil }
	return []valuationpg.Job{
		{
			Queue: jobs.Queue, MaxWorkers: wakeLooks, Waits: waits, Periodic: jobs.Periodic(),
			Register: func(all *river.Workers) error { return jobs.Register(all, w, w.Limits, w.log) },
		},
		{Queue: jobs.WakeQueue, MaxWorkers: agentsAwake, Waits: waits, Register: none},
		{Queue: jobs.StopQueue, MaxWorkers: wakeStops, Waits: waits, Register: none},
	}
}
