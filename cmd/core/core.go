package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	askapp "github.com/arkadiuss/openfief/internal/ask/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	portfolioapp "github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// deps holds a database pool for one command.
type deps struct {
	pool *pgxpool.Pool
}

// withPool connects to dsn (newPool), runs fn and closes the pool.
func withPool(ctx context.Context, dsn string, fn func(d *deps) error) error {
	pool, err := newPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	return fn(&deps{pool: pool})
}

// migrate applies every context's migrations: the ledger's, valuation's with
// River's, identity's, ingest's, portfolio's, attention's, the models', the theses', the fiefs' and execution's. Each
// takes its own advisory lock, so replicas starting at once apply each migration once.
func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	for _, one := range []func(context.Context, *pgxpool.Pool) error{
		ledgerpg.Migrate, valuationpg.Migrate, identitypg.Migrate, ingestpg.Migrate, portfoliopg.Migrate, attentionpg.Migrate, modelspg.Migrate, thesispg.Migrate,
		fiefspg.Migrate, executionpg.Migrate, orchestrationpg.Migrate,
	} {
		if err := one(ctx, pool); err != nil {
			return fmt.Errorf("migrating: %w", err)
		}
	}
	return nil
}

// newTokens returns the script token use cases over pool, for the core's own
// token commands: what they change is recorded in the audit log as the
// core's (D-211). With SpiceDB configured, a grant they make or end is passed
// on to it; the returned closer closes that connection, and does nothing
// otherwise.
func newTokens(pool *pgxpool.Pool, authz *authzConfig, wait time.Duration, now func() time.Time) (tokenAdmin, io.Closer, error) {
	az, err := newAuthorization(authz)
	if err != nil {
		return tokenAdmin{}, nil, err
	}
	store := identitypg.New(pool)
	tokens := identityapp.NewTokens(store, now, nil)
	closer := az.closer
	if closer == nil {
		closer = nothingToClose{}
	}
	grants := newGrants(store, tokens, householdOnly{}, az, now).WithTheses(newThesisGrants(store, demoMarker{pool: pool}, householdOnly{}, az, now))
	return tokenAdmin{
		store: store, tokens: tokens, grants: grants,
		ping: az.ping, wait: wait, pollEvery: spicedbPollEvery,
	}, closer, nil
}

// nothingToClose is the io.Closer of a command that holds no connection.
type nothingToClose struct{}

func (nothingToClose) Close() error { return nil }

// core is the wired core service: what each of its ports serves (D-115),
// the River client that runs the revaluation workers, and what the
// connector scheduler is built from.
type core struct {
	// browserPort serves the read API and, in a cluster, the front door
	// (D-81); the health endpoints are the server's own.
	browserPort http.Handler
	// pluginPort serves the read API, the AuthService and the owner
	// services, which only plugins call.
	pluginPort http.Handler
	river      *river.Client[pgx.Tx]
	// audit writes the outbox's audit entries to the log (D-211).
	audit *auditWriter
	deps  *connectorDeps
	// connectors is closed when the connector scheduler has stopped; nil
	// when it doesn't run.
	connectors chan struct{}
	// tradingDone is closed when the trading's loops have stopped; nil when none runs.
	tradingDone chan struct{}
	// plugins reads the installed plugins for the read API (D-46, D-58);
	// nil outside a cluster.
	plugins *viewskube.Plugins
	// browser reads the view plugins that serve browsers through the
	// core's front door (D-81); nil outside a cluster.
	browser *viewskube.Browser
	// attention runs the checks that raise attention items and publishes
	// the outbox's events (D-130).
	attention *attention
	// agents holds the models settings and the model router (D-205, D-212).
	agents *agentModels
	// trading are the parts of the agents' trading; nil while --trading is off.
	trading *trading
	// kills are the owner's, whether trading is on or not (withKills).
	kills *killSwitch
	// authz is the connection to SpiceDB, closed on shutdown; nil with the
	// authorization policy.
	authz io.Closer
	// access is what start settles about grants once the plugins are read.
	access access
	// auth writes some audit entries after their answers, which shutdown waits for.
	auth *identityapp.Auth
}

// ingestDeps returns the ledger, with valuation's import hook (D-36), and
// valuation's input use cases over pool.
func ingestDeps(pool *pgxpool.Pool, vstore *valuationpg.Store) (*ledgerapp.Ledger, *valuationapp.InputRecorder) {
	store := ledgerpg.New(joined(pool))
	l := ledgerapp.New(store, vstore.ImportHook())
	return l, valuationapp.NewInputRecorder(valuationapp.NewPlanner(l, store), vstore, jurisdictionPack())
}

// ledgerNames returns the instruments' display names (D-197) over the ledger l,
// the owner's renames checked by owners and entered in the audit log.
func ledgerNames(pool *pgxpool.Pool, l *ledgerapp.Ledger, owners *ownerSessions) *ledgerapp.Names {
	return &ledgerapp.Names{Store: ledgerpg.New(joined(pool)), Owners: owners, Postings: l, Audit: owners}
}

// jurisdictionPack returns the jurisdiction pack (D-70): the Polish one,
// the only pack there is.
func jurisdictionPack() *pl.Pack { return pl.NewPack() }

// valuationSettings records the version of the jurisdiction pack's rules,
// which revalues everything when it changed (D-36), and returns the
// cross-check use cases (D-22, D-110..D-112), with the owner's sessions
// checked by owners.
func valuationSettings(ctx context.Context, recorder *valuationapp.InputRecorder, vstore *valuationpg.Store, owners *ownerSessions) (*valuationapp.CrossChecks, error) {
	if _, err := recorder.ApplyRules(ctx); err != nil {
		return nil, fmt.Errorf("rules version: %w", err)
	}
	return valuationapp.NewCrossChecks(vstore, owners).WithAudit(owners), nil
}

// historyOptions has the views read the connectors' sync history and import
// batches from the ingest store, the coupons and corrections from the
// ledger store and instruments' prices from vstore, for the owner's pages
// (D-193, D-195, D-196).
func historyOptions(pool *pgxpool.Pool, vstore *valuationpg.Store) viewsapp.Option {
	opts := []viewsapp.Option{
		viewsapp.WithSyncHistory(ingestpg.New(joined(pool))), viewsapp.WithRecordedChanges(ledgerpg.New(joined(pool))),
		viewsapp.WithInstrumentPrices(vstore),
		viewsapp.WithBondTerms(vstore),
	}
	return func(v *viewsapp.Views) {
		for _, o := range opts {
			o(v)
		}
	}
}

// newCore wires the core over a migrated database: the ledger with
// valuation's import hook (D-36), the River revaluation workers, the views
// and the read API with sessions, script tokens and the view plugins callers
// accepts as its verifier (readTokens, D-27). It stores
// the built-in sleeve kinds and sleeves when cfg asks, and records the
// jurisdiction pack's rules version, which revalues everything when it
// changed. The browser port serves the read API alone; the plugin port
// serves it with the AuthService, the ModelPortfolioService (D-52), the
// BondLotService (D-9, D-49), the StatementService (D-7, D-49), the
// MarketDataService (D-94), the PriceCheckService (D-110, D-112), the
// onboarding services, the SettingsService (D-78, D-113), the
// TransferService (D-105), the AttentionService (D-130) and the
// CashCheckpointService (D-158), to the view
// plugins callers accepts (D-69, D-79, D-115), and the AskModelService
// (D-203), the ApprovalService (D-244) and the FiefService to the plugins
// askCallers accepts, the one that serves browsers alone. The read API
// lists the installed plugins from installed, and without it, outside a
// cluster, answers that they are unknown. Start the River client to run
// the workers.
func newCore(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, now func() time.Time, log *slog.Logger,
	callers, askCallers identityconnect.Callers, installed *viewskube.Plugins,
) (*core, error) {
	vstore, err := joinedStore(pool)
	if err != nil {
		return nil, err
	}
	l, recorder := ingestDeps(pool, vstore)
	// authz, below, is the one authorizer every read path asks (D-163).
	acc, err := newAccess(ctx, pool, cfg, l, installed, now, log)
	if err != nil {
		return nil, err
	}
	authz := acc.authorizer
	auth, changes, err := newAuthWithOutbox(pool, &cfg.Auth, now, acc.grants, log)
	if err != nil {
		return nil, err
	}
	changes.deliveryTimeout = cfg.Sync.DeliveryTimeout
	checks, err := valuationSettings(ctx, recorder, vstore, valuationOwners(auth, cfg.Auth.Origins))
	if err != nil {
		return nil, err
	}
	agentTrading, tradingItems, tradingErr := buildTrading(ctx, pool, cfg, l, changes, &acc, now, log)
	agents, attn, err := newAgentsAndAttention(pool, changes, auth, cfg.Auth.Origins, l, vstore, checks, now, log,
		modelGuardSetup{cfg: &cfg.Guards, zone: cfg.EndOfDay.Location, demo: cfg.Auth.DemoSessions}, append(append(tradingItems, syncChecks(ingestpg.New(joined(pool)), installed)...), ungrantedViewPluginsIn(installed, acc.grants))...)
	if failed := errors.Join(tradingErr, err); failed != nil {
		return nil, failed
	}
	rv, err := newRevaluation(pool, vstore, cfg, valuationAttention{items: attn.items}, now, log, append(acc.fiefJobs(), agentTrading.jobs()...)...)
	if err != nil {
		return nil, err
	}
	models, err := newModels(pool, vstore, auth, cfg.Auth.Origins, cfg.Reporting)
	if err != nil {
		return nil, err
	}
	names, entries := ledgerNames(pool, l, ledgerOwners(auth, cfg.Auth.Origins, authz)), &entryCaller{}
	opts := append(viewOptions(models, checks, installed), viewsapp.WithConnections(ingestpg.New(joined(pool))), viewsapp.WithInstrumentNames(names), viewsapp.WithCatchUps(catchUps{store: ingestpg.New(joined(pool)), now: now}),
		viewsapp.WithJurisdiction(jurisdictionPack(), vstore), viewsapp.WithAttention(attn.items), viewsapp.WithAuthorizer(authz),
		viewsapp.WithPortfolio(acc.sleeves), viewsapp.WithPayoutSettings(ingestpg.New(joined(pool))), viewsapp.WithChartStarts(vstore), historyOptions(pool, vstore), marketQuoteOption(cfg, entries, vstore, now))
	views, apis, err := newViews(l, vstore, cfg, auth, acc.swept.keepOut(callers), log, opts, agents.ask)
	if err != nil {
		return nil, err
	}
	deps := &connectorDeps{
		pool: pool, outbox: changes, ledger: l, sleeves: acc.sleeves, recorder: recorder, crossChecks: checks, now: now, log: log,
		today:   valuationpg.TodayIn(cfg.EndOfDay.Location, now),
		entries: entries, syncs: &syncTrigger{}, bonds: vstore, terms: vstore, closes: pricedCloses{prices: vstore}, fiefs: newPricedForFiefs(pool, now, log), model: models, wrappers: vstore,
		rankings:  newRankings(pool, l, vstore, valuationOwners(auth, cfg.Auth.Origins)),
		attention: attn.items, names: names, rekeyers: rekeyers(vstore, portfoliopg.New(joined(pool)), names, l),
		providers: agents.providers,
	}
	plugin, owners := withPortfolioServices(withApprovalService(withAuthService(apis.plugin, auth, callers, log), auth, askCallers, log), models, newMaintainer(pool, rv, agents, attn, views, auth, cfg.Auth.Origins, l, authz, now), callers, log), ingestOwners(auth, cfg.Auth.Origins, authz)
	plugin = withIngestServices(plugin, deps, owners, callers, log)
	plugin = withOnboardingServices(plugin, newSleeves(acc.sleeves, auth, cfg.Auth.Origins), newAccounts(deps, owners, accountTerms{recorder, vstore}), auth, callers, log)
	plugin = withSettingsService(withAskModelService(withModelSettingsService(plugin, agents.settings, callers, log), apis.asker, askCallers, log),
		newSettings(recorder, vstore, valuationOwners(auth, cfg.Auth.Origins), cfg),
		newChartStarts(auth, cfg.Auth.Origins, authz, vstore, l), callers, log)
	plugin = withPluginMetricsFromEnv(withThesisService(withLedgerEntries(plugin, l, ledgerOwners(auth, cfg.Auth.Origins, authz), attn.items, names, callers, log),
		newTheses(pool, changes, &acc, auth, cfg.Auth.Origins, now), callers, log), callers, log)
	return withFiefsOwner(&core{auth: auth, agents: agents, browserPort: apis.browser, pluginPort: withFiefService(plugin, newFiefPages(deps, agentTrading, acc.fiefs.installs()), auth, cfg.Auth.Origins, authz, askCallers, log), river: rv.client, audit: rv.audit, deps: deps, plugins: installed, attention: attn.waitingWhile(untilComplete(demoHistory(pool, &cfg.Auth))), authz: acc.closer, access: acc, trading: agentTrading}, pool, cfg, auth, askCallers, now, log)
}

// newViews returns the views over the ledger l and vstore with opts, and the
// read APIs they serve, with sessions checked by auth, and the Ask box's loop,
// which reads there and reaches the model router through door (D-231).
func newViews(l *ledgerapp.Ledger, vstore *valuationpg.Store, cfg *serveConfig, auth *identityapp.Auth, callers identityconnect.Callers,
	log *slog.Logger, opts []viewsapp.Option, door askapp.Router,
) (*viewsapp.Views, portAPIs, error) {
	views, err := viewsapp.New(l, vstore, vstore, vstore, jurisdictionPack().ReportingCurrency(), cfg.Reporting, opts...)
	if err != nil {
		return nil, portAPIs{}, fmt.Errorf("views: %w", err)
	}
	apis, err := readAPIs(views, auth, callers, log)
	if err != nil {
		return nil, portAPIs{}, err
	}
	if apis.asker, err = newAsker(door, apis.browser, cfg.Guards.Question, log); err != nil {
		return nil, portAPIs{}, err
	}
	return views, apis, nil
}

// withIngestServices returns h with the services that feed the ledger and
// its prices mounted next to it: the BondLotService (D-9, D-49), the
// StatementService (D-7, D-49), the MarketDataService (D-94) and the
// PriceCheckService (D-110, D-112).
func withIngestServices(h http.Handler, deps *connectorDeps, owners *ownerSessions, callers identityconnect.Callers, log *slog.Logger) http.Handler {
	h = withBondLotService(h, newBondLots(deps, owners), callers, log)
	h = withStatementService(h, newUploads(deps, owners), newTickers(deps, owners), newRetries(deps, owners), callers, log)
	h = withMarketDataService(h, deps.rankings, callers, log)
	return withPriceCheckService(h, deps.crossChecks, callers, log)
}

// access is the core's authorization wiring: the authorizer and syncer
// --authz chooses (D-163, D-164), the sleeve registry, and the owner's grants
// (D-209), which the authorization model projects.
type access struct {
	authorization

	sleeves *portfolioapp.Registry
	grants  *identityapp.Grants
	// theses are the grants of the fiefs' theses, which are repaired with the others (repairTheses).
	theses *identityapp.ThesisGrants
	// reconcile makes SpiceDB hold what the core owns; nil with the policy.
	reconcile func(context.Context) error
	// fiefs says whose each fief is.
	fiefs fiefAccess
	// swept keeps view plugins out until the start has swept their grants.
	swept *grantsSwept
}

// newAccess returns the authorizer cfg chooses (D-163, D-164), the sleeve
// registry, which tells SpiceDB, when it answers, of every placement of an
// account, and the grants. It stores the default sleeves when cfg asks and,
// with SpiceDB, reconciles its relationships with the accounts, sleeves and
// grants stored. The grants' directory reads the installed plugins, which are
// nil outside a cluster. The deletion of an account or a sleeve ends its
// grants, and the deletion of a plugin instance ends its and takes its fiefs,
// when installed reports it.
func newAccess(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, l *ledgerapp.Ledger, installed *viewskube.Plugins, now func() time.Time, log *slog.Logger) (access, error) {
	az, err := serveAuthorization(ctx, &cfg.Authz, log)
	if err != nil {
		return access{}, err
	}
	if az.syncer != nil {
		// While SpiceDB doesn't answer, readiness and the log say why: its role or database missing, or SpiceDB down.
		az.start.diagnose = spicedbDiagnosis(pool, cfg.Authz.Endpoint)
	}
	store := identitypg.New(pool)
	dir := &grantDirectory{accounts: l}
	if installed != nil {
		dir.plugins = installed
	}
	grants, theses := newGrants(store, identityapp.NewTokens(store, now, nil), dir, az, now), newThesisGrants(store, demoMarker{pool: pool}, dir, az, now)
	grants.WithTheses(theses)
	placements := portfoliopg.New(joined(pool))
	opts := append(az.registryOptions(placements.AccountSleeves), portfolioapp.WithPlacementObserver(grantCleanup{grants}), portfolioapp.WithPlacementObserver(grantCleanup{theses}))
	sleeves := portfolioapp.NewRegistry(placements, l, opts...)
	dir.sleeves = sleeves
	fiefsAccess := newFiefAccess(pool, installed, log)
	if az.syncer == nil {
		// Under the policy a viewer views what their grants cover (D-65, D-209); SpiceDB decides that when it answers.
		az.authorizer = identityapp.NewGrantPolicy(store, targetCover{accounts: l, sleeves: sleeves}).WithFiefs(fiefsAccess, heldTheses{store})
	}
	if defErr := ensureDefaults(ctx, sleeves, cfg); defErr != nil {
		return access{}, defErr
	}
	acc := access{authorization: az, sleeves: sleeves, grants: grants, theses: theses, fiefs: fiefsAccess, swept: new(grantsSwept)}
	acc.follow(ctx, desiredAccess(l, sleeves, grants, cfg.Auth.DemoSessions), cfg.Auth.DemoSessions, log)
	if err := errors.Join(endOnUninstall(ctx, installed, log, grants, theses), acc.followFiefs(ctx, installed)); err != nil {
		return access{}, err
	}
	return acc, nil
}

// follow has the grants of what is gone ended again when that failed (repair) and, with
// SpiceDB, reconciles it with what load says, at start and from then on. With the policy the
// tables are all there is, so only the sweep is left to do.
func (a *access) follow(ctx context.Context, load func(context.Context) (spicedb.Desired, error), demo bool, log *slog.Logger) {
	if a.syncer != nil {
		a.reconcile = a.startReconcile(ctx, load, log)
	}
	r := a.repairTheses(repair{start: a.start, sweep: sweepGone(a.grants, log), reconcile: a.reconcile}, log)
	if demo {
		// The demo's loader reseeds the ledger next to a running core, past the start's reconcile.
		go a.followDemo(ctx, load, r, demoPollEvery, reconcileEvery, log)
		return
	}
	go a.followTables(ctx, r, reconcileEvery, reconcileAfter, log)
}

// ensureDefaults stores the built-in sleeve kinds and sleeves when cfg
// asks.
func ensureDefaults(ctx context.Context, sleeves *portfolioapp.Registry, cfg *serveConfig) error {
	if !cfg.EnsureDefaults {
		return nil
	}
	if err := sleeves.EnsureDefaults(ctx); err != nil {
		return fmt.Errorf("storing the default sleeves: %w", err)
	}
	return nil
}

// viewOptions configures the views with the model portfolio's reports, the
// price checks (D-22) and, when installed is not nil, the installed plugins
// (D-46, D-58).
func viewOptions(models viewsapp.ModelReports, checks viewsapp.PriceChecks, installed *viewskube.Plugins) []viewsapp.Option {
	opts := []viewsapp.Option{viewsapp.WithModel(models), viewsapp.WithPriceChecks(checks)}
	if installed != nil {
		opts = append(opts, viewsapp.WithPlugins(installed))
	}
	return opts
}

// tokenAuthenticator checks the owner's bearer tokens;
// *identityapp.Auth implements it.
type tokenAuthenticator interface {
	Authenticate(ctx context.Context, token string) (identityapp.Principal, error)
}

// readTokens is the read API's token verifier: the owner's session, of any
// scope, or a read-scoped script token, both through
// identityapp.Auth.Authenticate; otherwise a view plugin's projected
// ServiceAccount token with audience openfief-core (D-27), the same callers
// the AuthService serves. The read API only reads, so a view plugin can
// only read. It returns the caller the token stands for, whom the views
// ask the authorizer about (D-163).
type readTokens struct {
	auth    tokenAuthenticator
	plugins identityconnect.Callers
}

// readAPIs returns the read API for each port. The browser port's takes
// only sessions and script tokens; view plugins' tokens, the only ones a
// TokenReview checks, are taken on the plugin port alone, which only plugin
// pods reach (D-115, D-184).
func readAPIs(views *viewsapp.Views, auth tokenAuthenticator, callers identityconnect.Callers, log *slog.Logger) (portAPIs, error) {
	browser, err := connectapi.New(views, browserReadTokens(auth), connectapi.WithLogger(log))
	if err != nil {
		return portAPIs{}, fmt.Errorf("read API: %w", err)
	}
	plugin, err := connectapi.New(views, readTokens{auth: auth, plugins: callers}, connectapi.WithLogger(log))
	if err != nil {
		return portAPIs{}, fmt.Errorf("read API: %w", err)
	}
	return portAPIs{browser: browser, plugin: plugin}, nil
}

// portAPIs are the read API of the browser port and of the plugin port.
type portAPIs struct {
	browser, plugin http.Handler
	// asker is the Ask box's conversation loop over the browser port's read API.
	asker *askapp.Asker
}

// browserReadTokens is the browser port's read API verifier: the owner's
// sessions and script tokens alone. A view plugin calls the read API on the
// plugin port, so a token on the browser port never reaches a TokenReview,
// and nothing that reaches the browser port can make the core ask the API
// server (D-115, D-184).
func browserReadTokens(auth tokenAuthenticator) readTokens {
	return readTokens{auth: auth}
}

// VerifyToken accepts a session, a read-scoped script token or a view
// plugin's token, returning its caller (identityapp.Principal.Caller, or the
// view plugin by name); an invalid one fails with an error wrapping
// viewsapp.ErrInvalidToken.
func (r readTokens) VerifyToken(ctx context.Context, token string) (identity.Caller, error) {
	p, err := r.auth.Authenticate(ctx, token)
	switch {
	case err == nil:
		return p.Caller(), nil
	case !errors.Is(err, identityapp.ErrInvalidToken):
		return identity.Caller{}, fmt.Errorf("verifying a token: %w", err)
	case r.plugins == nil:
		return identity.Caller{}, fmt.Errorf("%w: %w", viewsapp.ErrInvalidToken, err)
	}
	plugin, perr := r.plugins.VerifyCaller(ctx, token)
	switch {
	case perr == nil:
		return identity.Caller{Holder: identity.HolderViewPlugin, ID: plugin}, nil
	case errors.Is(perr, identityconnect.ErrCallerRefused):
		return identity.Caller{}, fmt.Errorf("%w: %w", viewsapp.ErrInvalidToken, err)
	}
	return identity.Caller{}, fmt.Errorf("verifying a plugin token: %w", perr)
}
