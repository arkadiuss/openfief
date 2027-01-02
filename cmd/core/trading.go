package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/demo"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// tradingMode is what serve's --trading says: which broker the core trades at.
type tradingMode string

const (
	// tradingOff has no trading connection: nothing changes a fief or reaches a broker.
	tradingOff tradingMode = "off"
	// tradingSimulated trades at the simulated broker, on a demo's database alone.
	tradingSimulated tradingMode = "simulated"
)

// errBadTrading reports a --trading that is no tradingMode.
var errBadTrading = errors.New("--trading must be off or simulated")

// validate fails with errBadTrading for a mode there isn't.
func (c *tradingConfig) validate() error {
	switch c.Mode {
	case tradingOff, tradingSimulated:
		return nil
	default:
		return fmt.Errorf("%w: %q", errBadTrading, c.Mode)
	}
}

// openServePools opens the pools over dsn that serve needs, sets those of the owner's side
// and the agents' trading in cfg, and returns the core's own and what closes them all.
func openServePools(ctx context.Context, dsn string, cfg *serveConfig) (*pgxpool.Pool, func(), error) {
	cfg.offerApprovals()
	pool, closePools, err := openPools(ctx, dsn, &cfg.Auth)
	if err != nil {
		return nil, nil, err
	}
	if err := cfg.Trading.open(ctx, dsn); err != nil {
		closePools()
		return nil, nil, err
	}
	return pool, func() { cfg.Trading.Pools.Close(); closePools() }, nil
}

// brokerConns is how many connections the simulated broker has to itself: a broker outside
// answers however busy the core's own pool is, so that a kill can cancel (D-275).
const brokerConns = 2

// open opens the pools of the trading, and while it is off those of the kills alone: the owner
// kills then too.
func (c *tradingConfig) open(ctx context.Context, dsn string) error {
	pools, err := newTradingPools(ctx, dsn, c.Mode)
	if err != nil {
		return fmt.Errorf("the agents' trading: %w", err)
	}
	c.Pools = pools
	return nil
}

// buildTrading returns the parts of the agents' trading, nil while it is off, and the
// attention checks of agent trading. It comes after the owner's side of cfg.Auth is made.
func buildTrading(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, books *ledgerapp.Ledger, changes *outbox, acc *access, now func() time.Time, log *slog.Logger) (*trading, []attentionapp.Check, error) {
	params := tradingParams()
	if cfg.Trading.Mode != tradingSimulated {
		return nil, tradingChecks(pool, books, &trading{}, params, now), nil
	}
	if err := cfg.Trading.Approvals.opened(pool, &cfg.Auth, now); err != nil {
		return nil, nil, err
	}
	t, err := newTrading(&tradingDeps{
		approvals: cfg.Trading.Approvals, scripted: cfg.Trading.Scripted,
		pool: pool, pools: cfg.Trading.Pools, books: books, changes: changes, access: acc, params: params, loc: cfg.EndOfDay.Location, now: now, log: log, stopping: ctx.Done(),
		runner: cfg.Trading.Runner, history: demoHistory(pool, &cfg.Auth),
	})
	if err != nil {
		return nil, nil, err
	}
	return t, append(tradingChecks(pool, books, t, params, now), attentionapp.OrdersNotAsked(cfg.Trading.Approvals.orders)), nil
}

// simulatedLag is how long the simulated broker's orders, holdings and cash take to show what
// it reported: none, since each of its answers is of one transaction.
const simulatedLag = 0

// tradingParams are the gateway's settings, which the attention checks need while trading is
// off too.
func tradingParams() executionapp.GatewayParams { return gatewayParamsFromEnv(os.Getenv, simulatedLag) }

// tradingPools are the connections of the agents' trading that nothing else uses.
type tradingPools struct {
	kills *killPools
	// broker is nil while trading is off.
	broker *pgxpool.Pool
}

// newTradingPools connects to dsn, with the pools that mode needs.
func newTradingPools(ctx context.Context, dsn string, mode tradingMode) (*tradingPools, error) {
	kills, err := newKillPools(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if mode != tradingSimulated {
		return &tradingPools{kills: kills}, nil
	}
	broker, err := newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) { cfg.MinConns, cfg.MaxConns = brokerConns, brokerConns })
	if err != nil {
		kills.Close()
		return nil, err
	}
	return &tradingPools{kills: kills, broker: broker}, nil
}

// Close closes them all, if there are any.
func (p *tradingPools) Close() {
	if p == nil {
		return
	}
	p.kills.Close()
	if p.broker != nil {
		p.broker.Close()
	}
}

// tradingDeps are what the core gives newTrading.
type tradingDeps struct {
	pool  *pgxpool.Pool
	pools *tradingPools
	books *ledgerapp.Ledger
	// changes takes the audit entries of what happens (D-250). There is no trading without
	// them: nobody could say afterwards what an agent did.
	changes *outbox
	// access says which agents are installed and may work, and tells SpiceDB of the fiefs.
	access *access
	// approvals puts what needs the owner's signature before them, and acts on their answer.
	approvals *tradingApprovals
	// scripted are the images of OpenFief's scripted agent (agentEvals).
	scripted digestList
	params   executionapp.GatewayParams
	loc      *time.Location
	now      func() time.Time
	log      *slog.Logger
	// stopping is closed once the core begins to stop; nil never is.
	stopping <-chan struct{}
	// runner wakes the agents; nil wakes none.
	runner orchestrationapp.Runner
	// played is the clock of a past that is played through the trading; nil, as in every core that
	// serves, has all of it go by the database's. The simulated broker goes by it and so do the
	// stores of the fiefs and of the wakes; now has to be the same clock then.
	played func() time.Time
	// history says whether a demo's past is complete, which the loops wait for; nil never waits.
	history func(ctx context.Context) (bool, error)
}

// trading are the parts of the agents' trading, made together over one set of stores. The
// architecture tests keep everything else from making a budget ledger or a gateway, so none
// trades without the audit log, the fiefs' rules or the accounts' comparison.
type trading struct {
	connections tradingConnections
	fiefs       *fiefsapp.Fiefs
	ledger      *executionapp.BudgetLedger
	// asking puts what gives an agent more before the owner, nil while the core serves no
	// approval of it. cash is what the accounts have for the leases.
	asking *fiefsapp.Asking
	cash   *fiefCash
	// intents is where an agent's intent goes in.
	intents intentTaker
	router  *executionapp.Router
	gateway *executionapp.Gateway
	broker  *simulatedConnection
	// worth values the fiefs, and limits checks them against their drawdown limits by it.
	worth  *fiefsapp.Worth
	limits *drawdownWatch
	// driver moves the intents on that wait.
	driver *intentDriver
	// activation makes the approved fiefs active.
	activation *fiefActivation
	// wakes wake the fiefs' agents, and tools are what an awake one may do.
	wakes *agentWakes
	tools *agenttools.Tools
	// history is tradingDeps' own.
	history func(ctx context.Context) (bool, error)
	// handOver passes the holdings of the revoked ones to the owner.
	handOver *fiefHandOver
}

// tradingSources are what the budget ledger asks before it takes or sends anything
// (executionapp.Sources): each fief's own rules, the market data, the fees, how lately the
// account was compared with the broker, the audit log, and the versions of the fief's thesis.
type tradingSources struct {
	*executionapp.FiefRules
	*executionapp.MarketData
	*fiefFees
	*executionapp.Freshness
	*auditStopped
	followedVersions
}

// followedVersions tell which versions of its thesis a fief follows or followed: fiefAccess.
type followedVersions interface {
	ThesisVersions(ctx context.Context, fief fiefs.ID) ([]int, error)
}

var _ executionapp.Sources = (*tradingSources)(nil)

// newTrading returns the parts over the simulated broker, the one there is.
func newTrading(d *tradingDeps) (*trading, error) {
	market, err := newDemoMarket(d)
	if err != nil {
		return nil, err
	}
	db := joined(d.pool)
	store := fiefspg.New(db, fiefspg.WithKillPools(joined(d.pools.kills.recording), joined(d.pools.kills.stopping)), fiefspg.WithClock(d.played))
	intents := executionpg.New(db)
	connections := tradingConnections{{account: market.terms.account, fees: simbroker.FlatFee{Amount: market.terms.fee}, simulated: true}}
	accounts, err := executionapp.NewStoredAccounts(store, connections.accounts)
	if err != nil {
		return nil, fmt.Errorf("the agents' trading: %w", err)
	}
	cash := &fiefCash{
		ledger: d.books, fills: intents, spent: store, sleeves: portfoliopg.New(db), connections: connections, today: valuationpg.TodayIn(d.loc, d.now),
	}
	theses := thesispg.New(db)
	told := &wakeEvents{fiefs: store, intents: intents, log: d.log}
	outbox := d.access.telling(&tradingAudit{queue: d.changes, fiefs: store, theses: theses, next: told}, d.changes.insert)
	worth := fiefsapp.NewWorth(store, market.closes, d.loc)
	signed := d.approvals.fiefs
	gate := newAgentGate(modelsapp.NewSettings(modelspg.New(db), nil), d.access.authorizer, d.access.fiefs.agents)
	rules := &ownersRules{store: market.prices, home: jurisdictionPack().ReportingCurrency()}
	f := fiefsapp.New(store, cash, cash, worth, intents, signed, outbox).WithAgentInstalls(d.access.fiefs).WithFeeRules(rules).
		WithAgentEvals(agentEvals{scripted: d.scripted, connections: connections}).WithAgentSwitch(gate)
	wakes, err := newAgentWakes(d, f, worth, market, gate)
	if err != nil {
		return nil, err
	}
	told.wakes = wakes
	l := executionapp.New(store, intents, &tradingSources{
		FiefRules: executionapp.NewFiefRules(store), MarketData: market.data, fiefFees: &fiefFees{fiefs: store, connections: connections, rules: rules},
		Freshness:    executionapp.NewFreshness(accounts, intents, d.params, d.now),
		auditStopped: &auditStopped{jobs: market.prices, log: identitypg.New(d.pool)}, followedVersions: d.access.fiefs,
	}, f, signed, outbox)
	router := executionapp.NewRouter(l, unrouted(d.log))
	broker := &simulatedConnection{pool: d.pools.broker, loaded: loadedDemo(d.pool), terms: market.terms, loc: d.loc, played: d.played}
	gateway := executionapp.NewGateway(&executionapp.GatewayDeps{
		Ledger: l, Fiefs: store, Intents: intents, Store: intents, Accounts: accounts, Books: cash, Signers: signed, Outbox: outbox, Now: d.now,
		Broker: broker,
	}, d.params)
	d.approvals.acts(f, theses, l, market.venue, gateway)
	taker, err := newIntentRefusals(&unnamedIntents{next: router, log: d.log}, otel.Meter(coreService))
	if err != nil {
		return nil, err
	}
	return &trading{
		worth:      worth,
		history:    d.history,
		wakes:      wakes,
		limits:     &drawdownWatch{fiefs: store, limits: executionapp.NewDrawdowns(l, worth), now: d.now, log: d.log},
		driver:     &intentDriver{rounds: router, asking: d.approvals.orders.asking, waiting: l, fiefs: store, now: d.now, log: newQuietFailures(d.log, d.now)},
		activation: &fiefActivation{fiefs: f, leased: store, live: d.access.fiefs.now(), mayRun: gate.MayRun, log: newQuietFailures(d.log, d.now)},
		handOver:   &fiefHandOver{revoked: store, ledger: l, log: newQuietFailures(d.log, d.now)},
		broker:     broker, connections: connections, cash: cash, fiefs: f, ledger: l, router: router, intents: taker,
		gateway: gateway, asking: d.approvals.fiefs.asking,
		tools: agenttools.New(&agenttools.Deps{
			Wakes: wakes, Fiefs: &agentFiefs{fiefs: store, theses: theses, leases: f}, Prices: &agentPrices{prices: market.prices, closes: market.closes},
			Intents: &agentIntents{taker: taker, ends: gateway, sent: intents, log: d.log}, Run: wakes.Limits.Run, Now: d.now,
		}),
	}, nil
}

// unrouted returns what logs that an intent was taken and not routed, by its fief: the
// intent's own ID is the agent's text, which may be an ISIN or an amount (GR-12).
func unrouted(log *slog.Logger) func(context.Context, fiefs.ID, error) {
	return func(ctx context.Context, fief fiefs.ID, err error) {
		log.LogAttrs(ctx, slog.LevelWarn, "an intent was taken and not routed; it is tried again",
			slog.String("fief", string(fief)), slog.String("why", kernel.LogSafe(err, executionapp.ErrUnavailable, context.DeadlineExceeded)))
	}
}

// demoMarket is the market of a demo's agents: the made-up instruments, which no market-data
// connector lists, at the prices that are stored, on the simulated venue's days (D-300).
type demoMarket struct {
	terms  simulatedTerms
	venue  *simulatedVenue
	data   *executionapp.MarketData
	closes *storedCloses
	prices *valuationpg.Store
}

// newDemoMarket returns the market over d's database.
func newDemoMarket(d *tradingDeps) (*demoMarket, error) {
	made, err := demo.Instruments()
	if err != nil {
		return nil, fmt.Errorf("the demo's instruments: %w", err)
	}
	trades := make([]ledger.Instrument, 0, len(made))
	for i := range made {
		trades = append(trades, made[i].Instrument)
	}
	cash, fee, err := demo.AgentsTerms()
	if err != nil {
		return nil, fmt.Errorf("the demo's account for agents: %w", err)
	}
	prices, err := joinedStore(d.pool)
	if err != nil {
		return nil, err
	}
	venue := &simulatedVenue{trades: trades, loc: d.loc}
	closes, err := newStoredCloses(d.pool, venue)
	if err != nil {
		return nil, err
	}
	today := valuationpg.TodayIn(d.loc, d.now)
	return &demoMarket{
		terms: simulatedTerms{account: demo.AgentsAccount, cash: cash, fee: fee}, venue: venue, closes: closes, prices: prices,
		data: executionapp.NewMarketData(&storedLatest{prices: prices, lists: trades, today: today}, venue,
			&storedTurnovers{prices: prices, days: venue, today: today}, fiefspg.New(joined(d.pool), fiefspg.WithClock(d.played))),
	}, nil
}
