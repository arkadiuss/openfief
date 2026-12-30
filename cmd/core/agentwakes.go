package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/fiefs"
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
	// history says whether a demo's past is complete: no agent is woken before. Nil never waits.
	history func(ctx context.Context) (bool, error)
	log     *slog.Logger
}

// newAgentWakes returns the wakes over d's database: f are the fiefs there, trades their market
// and gate says whether agents may run.
func newAgentWakes(d *tradingDeps, f *fiefsapp.Fiefs, trades *demoMarket, gate agentGate) (*agentWakes, error) {
	runner := d.runner
	if runner == nil {
		runner = startsNobody{}
	}
	db := joined(d.pool)
	store, theses := fiefspg.New(db), thesispg.New(db)
	market := &fiefMarkets{fiefs: store, prices: trades.prices, venue: trades.venue}
	wakes, err := orchestrationapp.New(&orchestrationapp.Setup{
		Store: orchestrationpg.New(db, orchestrationpg.WithClock(d.played)), Kills: f, Switches: gate, Calendar: market, Prices: market, Runner: runner,
		Fiefs: &followedFiefs{fiefs: store, theses: theses, agents: f, rights: identityapp.FiefRights(d.access.authorizer)},
		Queue: jobs.Queued{Client: d.changes.insert, Tx: func(ctx context.Context) (pgx.Tx, bool) {
			tx, ok := txOf(ctx)
			return tx.Tx, ok
		}},
		Auditor: &tradingAudit{queue: d.changes, fiefs: store, theses: theses}, Limits: orchestration.DefaultLimits(), Location: d.loc, Now: d.now,
	})
	if err != nil {
		return nil, fmt.Errorf("the agents' wakes: %w", err)
	}
	return &agentWakes{Wakes: wakes, stopping: d.stopping, history: d.history, log: d.log}, nil
}

// Consider looks at the fief, unless a demo's past isn't complete: then only a wake that runs is
// looked after, and whatever calls for another is still there at a later look.
func (w *agentWakes) Consider(ctx context.Context, fief fiefs.ID) error {
	waits, err := w.waits(ctx)
	if err != nil {
		return err
	}
	if waits {
		open, unread := w.Store.OpenWake(ctx, fief)
		if unread != nil {
			return fmt.Errorf("looking for a wake that runs: %w", unread)
		}
		if open == nil || open.State != orchestration.WakeRunning {
			return nil
		}
	}
	return w.Wakes.Consider(ctx, fief) //nolint:wrapcheck // the job says what failed
}

// Unwoken returns the agents that nothing woke, none while a demo's past isn't complete.
func (w *agentWakes) Unwoken(ctx context.Context) ([]orchestrationapp.Unwoken, error) {
	if waits, err := w.waits(ctx); waits || err != nil {
		return nil, err
	}
	return w.Wakes.Unwoken(ctx) //nolint:wrapcheck // the check says what failed
}

// Run runs the wake, and ends it as cut short once the core begins to stop: a wake may take
// longer than the core has for that. While a demo's past isn't complete it leaves the wake
// recorded, which a look asks for again once it is overdue.
func (w *agentWakes) Run(ctx context.Context, id orchestrationapp.WakeID) (orchestrationapp.Wake, error) {
	if waits, err := w.waits(ctx); waits || err != nil {
		return orchestrationapp.Wake{}, err
	}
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

// waits says whether no agent is woken yet, since a demo's past isn't complete.
func (w *agentWakes) waits(ctx context.Context) (bool, error) {
	if w.history == nil {
		return false, nil
	}
	complete, err := w.history(ctx)
	return !complete, err
}

const (
	// wakeLooks is how many fiefs a core looks at together.
	wakeLooks = 1
	// agentsAwake is how many agents are awake at once.
	agentsAwake = 2
	// wakeStops is how many agents are stopped at once.
	wakeStops = 2
)

// jobs are the River jobs of the trading: those that wake its agents, none without trading.
func (t *trading) jobs() []valuationpg.Job {
	if t == nil {
		return nil
	}
	w := t.wakes
	none := func(*river.Workers) error { return nil }
	return []valuationpg.Job{
		{
			Queue: jobs.Queue, MaxWorkers: wakeLooks, Periodic: jobs.Periodic(),
			Register: func(all *river.Workers) error { return jobs.Register(all, w, w.Limits, w.log) },
		},
		{Queue: jobs.WakeQueue, MaxWorkers: agentsAwake, Register: none},
		{Queue: jobs.StopQueue, MaxWorkers: wakeStops, Register: none},
	}
}
