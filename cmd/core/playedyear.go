//go:build demohistory

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	thesisapp "github.com/arkadiuss/openfief/internal/thesis/app"
	"github.com/arkadiuss/openfief/internal/views"
)

// The times of a played day, in the demo's time zone.
const (
	// ownerAt is when the owner looks at the demo: the orders that wait, and the step of the day.
	ownerAt = 10 * time.Hour
	// wokenAfter is how long after a trading day's close the agent is woken.
	wokenAfter = 10 * time.Minute
)

// Why a history stops.
var (
	errNotPlayedOut = errors.New("the year ended before every step of the demo's history had its turn")
	errWakeFailed   = errors.New("a wake of the agent didn't end as done")
	errWakesOn      = errors.New("the agent is woken again and again")
)

// playedYear plays the demo's history (demo.HistoryProgress) through the parts serve makes.
type playedYear struct {
	*trading

	// simulated is the broker the trading is over, as itself.
	simulated *simulatedConnection

	pool    *pgxpool.Pool
	changes *outbox
	clock   *playedClock
	loc     *time.Location
	owner   *playedOwner
	asking  *fiefsapp.Asking
	theses  *thesisapp.Theses
	store   *fiefspg.Store
	items   *attentionapp.Items
	audit   *auditWriter
	agent   *playedAgent
	imports *simulatedImport
	log     *slog.Logger

	// until is when the run began: nothing is played after it, since what the core writes from then on
	// has to come later.
	until time.Time

	terms    demo.FiefTerms
	fief     fiefs.ID
	progress demo.HistoryProgress
	// suspendedOn is the trading day on which the fief was found suspended.
	suspendedOn int
}

// newPlayedYear makes the parts over the demo's database, with the agent's install, to play until the time until.
func newPlayedYear(ctx context.Context, past *pastConfig, install *views.PluginRecord, today kernel.Date, until time.Time, loc *time.Location, log *slog.Logger) (*playedYear, func(), error) {
	from := demo.GoLive(today)
	clock := &playedClock{at: time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)}
	cfg := &serveConfig{Trading: tradingConfig{Mode: tradingSimulated, Scripted: past.Scripted}}
	cfg.EndOfDay.Location = loc
	cfg.offerApprovals()
	pool, err := newCorePool(ctx, past.DSN, len(cfg.Auth.ApprovalKinds)+1)
	if err != nil {
		return nil, nil, err
	}
	if openErr := cfg.Trading.open(ctx, past.DSN); openErr != nil {
		return nil, nil, openErr
	}
	closeAll := func() { cfg.Trading.Pools.Close(); pool.Close() }
	y, err := playedOver(ctx, pool, cfg, clock, playedPlugins{*install}, today, log)
	if err != nil {
		closeAll()
		return nil, nil, err
	}
	y.until = until
	return y, closeAll, nil
}

func playedOver(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, clock *playedClock, plugins playedPlugins, today kernel.Date, log *slog.Logger) (*playedYear, error) {
	origins, err := identity.NewOrigins([]string{playedOrigin})
	if err != nil {
		return nil, fmt.Errorf("the owner's origin: %w", err)
	}
	cfg.Auth.Origins, cfg.Auth.Sessions = origins, identity.DefaultSessionPolicy()
	auth, changes, err := newAuthWithOutbox(pool, &cfg.Auth, clock.now, nil, log)
	if err != nil {
		return nil, err
	}
	loc := cfg.EndOfDay.Location
	acc := &access{authorization: authorization{authorizer: playedAgents{}}, fiefs: newFiefAccess(pool, nil, log)}
	acc.fiefs.agents, acc.fiefs.live = plugins, plugins
	vstore, err := joinedStore(pool)
	if err != nil {
		return nil, err
	}
	books, _ := ingestDeps(pool, vstore) // what the agent traded has the account valued again
	if openErr := cfg.Trading.Approvals.opened(pool, &cfg.Auth, clock.now); openErr != nil {
		return nil, openErr
	}
	deps := &tradingDeps{
		approvals: cfg.Trading.Approvals, scripted: cfg.Trading.Scripted, pool: pool, pools: cfg.Trading.Pools, books: books, changes: changes, access: acc,
		params: tradingParams(), loc: loc, now: clock.now, played: clock.now, log: log,
	}
	t, simulated, err := newDemoTrading(deps)
	if err != nil {
		return nil, err
	}
	terms, err := demo.HistoryTerms(today)
	if err != nil {
		return nil, fmt.Errorf("the fief's terms: %w", err)
	}
	owner, err := enrolls(ctx, pool, auth, origins, clock.now())
	if err != nil {
		return nil, err
	}
	install := playedInstall{Agent: fiefsapp.AgentID(plugins[0].Instance), Install: plugins[0].UID}
	agent := newPlayedAgent(t, install, log)
	t.wakes.Runner = agent
	if err := owner.switchesAgentsOn(ctx, pool, changes, clock.now); err != nil {
		return nil, err
	}
	owners := attentionOwners(auth, origins)
	checks := append(tradingChecks(pool, books, t, tradingParams(), clock.now), attentionapp.NewPasskeys(newPasskeys{auth: auth}))
	theses := newThesisGrants(identitypg.New(pool), demoMarker{pool: pool}, &grantDirectory{accounts: books}, authorization{}, clock.now)
	if _, err := theses.Create(ctx, identity.Actor{Kind: identity.ActorOwner, ID: string(owner.id)}, identity.DemoSessions(),
		identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: string(demo.AgentsAccount)}); err != nil {
		return nil, fmt.Errorf("giving the demo's visitors the theses: %w", err)
	}
	return &playedYear{
		trading: t, simulated: simulated, pool: pool, changes: changes, clock: clock, loc: loc, owner: owner, asking: cfg.Trading.Approvals.fiefs.asking,
		theses: newTheses(pool, changes, acc, auth, origins, clock.now), store: fiefspg.New(joined(pool), fiefspg.WithClock(clock.now)),
		items: attentionapp.New(attentionpg.New(joined(pool)), owners, clock.now, checks...).WithAudit(owners).WithNewPasskeyNotices(newPasskeys{auth: auth}),
		audit: newAuditWriter(identitypg.New(pool), vstore, log), agent: agent,
		imports: newSimulatedImport(simulated, demo.AgentsAccount, books, loc, clock.now), log: log, terms: terms,
	}, nil
}

// play plays every trading day from go-live to today, and today only once the owner's time of day has
// passed: a demo loaded in the night opens with yesterday as the last day of its history.
func (y *playedYear) play(ctx context.Context, today kernel.Date) error {
	n := 0
	for day := demo.GoLive(today); !day.After(today); day = day.AddDays(1) {
		if !execution.SimulatedTradingDay(day) || y.at(day, ownerAt).After(y.until) {
			continue
		}
		if err := y.day(ctx, n, day, today); err != nil {
			return fmt.Errorf("the demo's history stopped on %s, trading day %d: %w", day, n, err)
		}
		n++
	}
	if !y.progress.Done() {
		return errNotPlayedOut
	}
	if _, err := y.imports.run(ctx); err != nil {
		return fmt.Errorf("importing what the simulated broker filled: %w", err)
	}
	return y.leaves(ctx)
}

// at returns the time of day on the day, in the demo's time zone.
func (y *playedYear) at(day kernel.Date, clock time.Duration) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, y.loc).Add(clock)
}

// day plays one trading day and the wake after its close, unless that is after today or still to come.
func (y *playedYear) day(ctx context.Context, n int, day, today kernel.Date) error {
	y.clock.goOn(y.at(day, ownerAt))
	y.agent.day = n
	if err := y.round(ctx); err != nil {
		return err
	}
	if err := y.approvesOrders(ctx); err != nil {
		return fmt.Errorf("the owner approving orders: %w", err)
	}
	if err := y.step(ctx, n, day); err != nil {
		return err
	}
	if err := y.round(ctx); err != nil {
		return err
	}
	if closed := y.at(day.AddDays(1), wokenAfter); day.Before(today) && !closed.After(y.until) {
		y.clock.goOn(closed)
		if err := y.round(ctx); err != nil {
			return err
		}
	}
	if err := y.items.Sweep(ctx); err != nil {
		return fmt.Errorf("the checks of what needs the owner: %w", err)
	}
	return y.audit.drain(ctx, 0)
}

// step does what the script has the owner do on the day, if anything.
func (y *playedYear) step(ctx context.Context, n int, day kernel.Date) error {
	f, err := y.standing(ctx, n)
	if err != nil {
		return err
	}
	step, next, err := y.progress.Next(n, f)
	if err != nil {
		return fmt.Errorf("the owner's next step: %w", err)
	}
	if step != nil {
		y.log.LogAttrs(ctx, slog.LevelInfo, "the owner's step", slog.String("day", day.String()), slog.Int("trading_day", n), slog.String("act", string(step.Act)))
		if err := y.act(ctx, step); err != nil {
			return fmt.Errorf("the owner's step %s: %w", step.Act, err)
		}
	}
	y.progress = next
	return nil
}

// round does once what the loops of a serving core do all the time.
func (y *playedYear) round(ctx context.Context) error {
	for range 2 {
		if err := y.gateway.Run(ctx); err != nil {
			return fmt.Errorf("the order gateway: %w", err)
		}
		y.limits.round(ctx)
		y.activation.round(ctx)
		// Before the wakes: an agent sends nothing for an instrument while an order that lapsed still
		// counts.
		y.driver.round(ctx)
		if err := y.wakesAgent(ctx); err != nil {
			return fmt.Errorf("the agent's wakes: %w", err)
		}
	}
	// What filled as the last pass placed it is booked on its own day, as a serving core does.
	if err := y.gateway.ReceiveEvents(ctx); err != nil {
		return fmt.Errorf("the last fills: %w", err)
	}
	return nil
}

// wakesAgent looks at the fief until nothing wakes its agent any more.
func (y *playedYear) wakesAgent(ctx context.Context) error {
	if y.fief == "" {
		return nil
	}
	const most = 10
	for range most {
		if err := y.wakes.Consider(ctx, y.fief); err != nil {
			return fmt.Errorf("looking at the fief: %w", err)
		}
		w, err := y.wakes.Store.OpenWake(ctx, y.fief)
		if err != nil {
			return fmt.Errorf("the wake that waits: %w", err)
		}
		if w == nil {
			return nil
		}
		ended, err := y.wakes.Run(ctx, w.ID)
		if err != nil {
			return err
		}
		if ended.State != orchestration.WakeDone {
			return fmt.Errorf("%w: %s %s %s", errWakeFailed, ended.State, ended.Failure, ended.Block)
		}
	}
	return errWakesOn
}

// approvesOrders has the owner sign every order that waits for them.
func (y *playedYear) approvesOrders(ctx context.Context) error {
	if err := y.owner.signsIn(ctx); err != nil {
		return err
	}
	page, err := y.owner.auth.ListApprovals(ctx, playedOrigin, y.owner.session, identity.ApprovalCursor{}, 0)
	if err != nil {
		return fmt.Errorf("what waits for approval: %w", err)
	}
	for i := range page.Approvals {
		if err := y.owner.approves(ctx, page.Approvals[i].ID); err != nil {
			return err
		}
	}
	return nil
}

// standing returns the fief as the history has to know it on the trading day n.
func (y *playedYear) standing(ctx context.Context, n int) (*demo.HistoryFief, error) {
	if y.fief == "" {
		return &demo.HistoryFief{}, nil
	}
	r, err := y.store.Read(ctx, y.fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	if r.Fief.State != fiefs.StateSuspended {
		y.suspendedOn = 0
		return &demo.HistoryFief{State: r.Fief.State}, nil
	}
	if y.suspendedOn == 0 {
		y.suspendedOn = n
	}
	return &demo.HistoryFief{State: r.Fief.State, Suspension: r.Fief.Suspension, SuspendedOn: y.suspendedOn}, nil
}
