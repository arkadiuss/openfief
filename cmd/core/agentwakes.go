package main

import (
	"context"
	"errors"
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

// errNoAgentStarted is how every wake ends while nothing can start an agent.
var errNoAgentStarted = errors.New("this version of OpenFief can't start an agent")

// startsNobody is the runner of a core that can't start an agent yet: each wake ends as
// not_started, and the owner is told that the agent wasn't reached (Wakes.Unwoken).
type startsNobody struct{}

var _ orchestrationapp.Runner = startsNobody{}

// Run fails, and never says that the agent is awake.
func (startsNobody) Run(context.Context, *orchestrationapp.Wake, func()) error {
	return errNoAgentStarted
}

// Stop succeeds, since nothing of a wake ever runs.
func (startsNobody) Stop(context.Context, *orchestrationapp.Wake) error { return nil }

// agentWakes wake the agents of the fiefs (D-260).
type agentWakes struct {
	*orchestrationapp.Wakes

	// stopping is closed once the core begins to stop; nil never is.
	stopping <-chan struct{}
	log      *slog.Logger
}

// newAgentWakes returns the wakes over d's database: f are the fiefs there, trades their market
// and gate says whether agents may run.
func newAgentWakes(d *tradingDeps, f *fiefsapp.Fiefs, trades *demoMarket, gate agentGate) (*agentWakes, error) {
	db := joined(d.pool)
	store, theses := fiefspg.New(db), thesispg.New(db)
	market := &fiefMarkets{fiefs: store, prices: trades.prices, venue: trades.venue}
	wakes, err := orchestrationapp.New(&orchestrationapp.Setup{
		Store: orchestrationpg.New(db), Kills: f, Switches: gate, Calendar: market, Prices: market, Runner: startsNobody{},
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
