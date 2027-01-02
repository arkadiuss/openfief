package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionjobs "github.com/arkadiuss/openfief/internal/execution/jobs"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// gatewayEvery is how long each of the gateway's loops waits after a pass.
const gatewayEvery = time.Second

// sameFailureEvery is how often a failure that goes on is logged again.
const sameFailureEvery = 5 * time.Minute

// run has the gateway work, the waiting intents moved on, the approved fiefs made active, what revoked ones hold handed over and the drawdown limits checked until ctx ends, and returns once
// every call they made has. What they left is stored, so the next core goes on with it.
func (t *trading) run(ctx context.Context, log *slog.Logger) {
	quiet := newQuietFailures(log, time.Now)
	whileComplete(ctx, t.history, historyEvery, quiet, func(ctx context.Context) { t.runLoops(ctx, quiet) })
}

// runLoops runs the loops until ctx ends.
func (t *trading) runLoops(ctx context.Context, quiet *quietFailures) {
	var loops sync.WaitGroup
	loops.Go(func() { t.limits.Run(ctx) })
	loops.Go(func() {
		t.gateway.Serve(ctx, gatewayEvery, func(err error) { quiet.failed(ctx, "the order gateway failed and tries again", err) })
	})
	loops.Go(func() { t.driver.Run(ctx) })
	loops.Go(func() { t.activation.run(ctx) })
	loops.Go(func() { t.handOver.run(ctx) })
	loops.Wait()
}

// startTrading runs the trading's loops in the background. With trading off it says what that
// leaves open at a broker, and closes the approved fiefs whose time is over and goes on with the
// owner's kills all the same. The closing goes by the time, so it waits until history says that a
// demo's past is complete; nil waits for nothing.
func (c *core) startTrading(ctx context.Context, pool *pgxpool.Pool, history func(context.Context) (bool, error), log *slog.Logger) {
	if c.trading == nil {
		warnOfOpenOrders(ctx, executionpg.New(joined(pool)), log)
		c.runTrading(func() {
			var loops sync.WaitGroup
			lapsing := newFiefLapsing(pool, c.deps.outbox, &c.access, c.deps.now, log)
			loops.Go(func() { whileComplete(ctx, history, historyEvery, lapsing.log, lapsing.run) })
			loops.Go(func() { c.kills.resume(ctx) })
			loops.Wait()
		})
		return
	}
	log.Info("trading at the simulated broker")
	for _, conflict := range c.trading.gateway.Conflicts() {
		log.Error("the order gateway's settings conflict, so no new order is taken or sent", slog.String("setting", conflict.String()))
	}
	c.runTrading(func() { c.trading.run(ctx, log) })
}

// runTrading has loops run in the background, and closes tradingDone once they return.
func (c *core) runTrading(loops func()) {
	c.tradingDone = make(chan struct{})
	go func() {
		defer close(c.tradingDone)
		loops()
	}()
}

// warnOfOpenOrders logs the orders that may be open at a broker while trading is off. It
// never fails the start: the owner needs the core to see what is there. The attention item
// orders-unwatched tells the owner of the same.
func warnOfOpenOrders(ctx context.Context, orders executionapp.NeedsOwner, log *slog.Logger) {
	open, err := orders.OpenOrdersByAccount(ctx)
	if err != nil {
		log.Warn("trading is off, and whether orders are still open couldn't be read", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
		return
	}
	if n := executionapp.OrdersLeftOpen(open); n > 0 {
		log.Warn("trading is off while orders may still be open at the broker: nothing cancels them or books what fills",
			slog.Int("orders", n), slog.Int("accounts", len(open)))
	}
}

// tradingChecks are the attention checks of agent trading, also while it is off: what is
// stored of it still needs the owner. Without the agents' wakes nothing is said of those.
func tradingChecks(pool *pgxpool.Pool, books accountLister, t *trading, params executionapp.GatewayParams, now func() time.Time) []attentionapp.Check {
	fitting, _ := params.Fit()
	db := joined(pool)
	wakes := wakeTroubles(noWakes{})
	if t.wakes != nil {
		wakes = t.wakes
	}
	return attentionapp.TradingChecks(fiefAttention{
		fiefs: fiefspg.New(db), orders: executionpg.New(db), wakes: wakes, limits: t.limits, driver: t.driver, activation: t.activation, gateway: t.gateway, books: books, trading: t.connections,
		stale: fitting.Stale, now: now, started: now(),
	}.records())
}

// noWakes are the wakes of a core that wakes no agent.
type noWakes struct{}

var _ wakeTroubles = noWakes{}

// Unstopped returns none.
func (noWakes) Unstopped(context.Context) ([]orchestrationapp.Unstopped, error) { return nil, nil }

// SetAside returns none.
func (noWakes) SetAside(context.Context) ([]orchestrationapp.SetAside, error) { return nil, nil }

// Failing returns none.
func (noWakes) Failing(context.Context) ([]orchestrationapp.Failing, error) { return nil, nil }

// Unwoken returns none.
func (noWakes) Unwoken(context.Context) ([]orchestrationapp.Unwoken, error) { return nil, nil }

// newIntentDriver returns the driver of the waiting intents, logging its failures in quiet.
func newIntentDriver(with *executionjobs.Driving, quiet *quietFailures) *intentDriver {
	with.Log = executionjobs.Failures{Failed: quiet.failed, Say: quiet.say}
	return &intentDriver{executionjobs.NewIntentDriver(with)}
}

// quietFailures logs failures of loops that try again within seconds: one that goes on is logged
// when it starts and then every sameFailureEvery.
type quietFailures struct {
	log *slog.Logger
	now func() time.Time

	mu sync.Mutex
	// last is when each kind of failure was last logged.
	last map[string]time.Time
}

func newQuietFailures(log *slog.Logger, now func() time.Time) *quietFailures {
	return &quietFailures{log: log, now: now, last: map[string]time.Time{}}
}

// failed logs that what failed by the failure's kinds only, never its text, which may name an
// ISIN or an amount (GR-12).
func (r *quietFailures) failed(ctx context.Context, what string, err error) {
	why := kernel.LogSafe(err, simbrokerpg.ErrNotDemo, fiefsapp.ErrCorrupt, executionapp.ErrSettings, executionapp.ErrUnavailable, fiefsapp.ErrBusy,
		ledgerapp.ErrUnknownAccount, context.DeadlineExceeded)
	r.say(ctx, what, why, slog.String("why", why))
}

// say logs what, with attrs, unless it was said of the same subject within sameFailureEvery.
func (r *quietFailures) say(ctx context.Context, what, subject string, attrs ...slog.Attr) {
	r.mu.Lock()
	defer r.mu.Unlock()
	at, key := r.now(), what+"/"+subject
	if before, there := r.last[key]; there && at.Sub(before) < sameFailureEvery {
		return
	}
	r.last[key] = at
	r.log.LogAttrs(ctx, slog.LevelWarn, what, attrs...)
}
