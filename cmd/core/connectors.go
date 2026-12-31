package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identitykube "github.com/arkadiuss/openfief/internal/identity/kube"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	modelsrpc "github.com/arkadiuss/openfief/internal/modelrouter/connectrpc"
	"github.com/arkadiuss/openfief/internal/plugins"
	portfolioapp "github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

const (
	// schedulerTick is how often the scheduler looks for due syncs.
	schedulerTick = time.Minute
	// discoveryResync is how often the instance caches relist.
	discoveryResync = 10 * time.Minute
	// discoveryTimeout bounds connector sync's wait for the instance caches.
	discoveryTimeout = 30 * time.Second
	// batchIDBytes is the random bytes in an import batch ID.
	batchIDBytes = 8
)

// errNoCluster reports a command that needs the Kubernetes API outside a
// cluster.
var errNoCluster = errors.New("not in a Kubernetes cluster: no in-cluster configuration")

// cluster is the Kubernetes API, as the core's ServiceAccount, in the
// openfief namespace.
type cluster struct {
	client    kubernetes.Interface
	dynamic   dynamic.Interface
	namespace string
}

// inCluster returns the cluster the core runs in, or errNoCluster outside
// one.
func inCluster() (*cluster, error) {
	cfg, err := rest.InClusterConfig()
	if errors.Is(err, rest.ErrNotInCluster) {
		return nil, errNoCluster
	}
	if err != nil {
		return nil, fmt.Errorf("in-cluster configuration: %w", err)
	}
	// The cluster's API is never called inside a change's transaction
	// (ErrNetworkInChange).
	cfg.Wrap(func(next http.RoundTripper) http.RoundTripper { return noChangeTransport{next: next} })
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes client: %w", err)
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes client: %w", err)
	}
	return &cluster{client: client, dynamic: dyn, namespace: plugins.Namespace}, nil
}

// clusterOrNil returns the cluster the core runs in, or nil outside one or
// when its configuration is unusable, which it logs.
func clusterOrNil(log *slog.Logger) *cluster {
	cl, err := inCluster()
	if err != nil && !errors.Is(err, errNoCluster) {
		log.Warn("no Kubernetes access", "error", err)
	}
	return cl
}

// connectorDeps are what the connector scheduler is built from.
type connectorDeps struct {
	pool *pgxpool.Pool
	// outbox keeps what a sync writes, and the administrator's changes at the
	// command line, together with their audit entries (D-211).
	outbox *outbox
	ledger *ledgerapp.Ledger
	// sleeves keeps the sleeves and which account is in which, in the
	// portfolio context.
	sleeves  *portfolioapp.Registry
	recorder *valuationapp.InputRecorder
	// crossChecks records cross-check prices (D-22).
	crossChecks *valuationapp.CrossChecks
	// bonds tells treasury bonds apart, and model reads the model
	// portfolio's targets, for what market-data connectors price (D-93).
	bonds ingestapp.BondSeries
	// terms reads every stored series' terms, which a lot entered later may
	// replace (D-97).
	terms ingestapp.StoredTerms
	// closes tells whether a sold holding still waits for its last close.
	closes ingestapp.StoredCloses
	// fiefs reads what fiefs may trade, for the connectors approved for it.
	fiefs ingestapp.FiefInstruments
	model ingestapp.ModelTargets
	// wrappers reads accounts' tax wrappers, which a sync carries (D-117).
	wrappers ingestapp.TaxWrappers
	// rankings records the sources of market data (D-94).
	rankings *valuationapp.Rankings
	today    func() kernel.Date
	now      func() time.Time
	log      *slog.Logger
	// entries is the client the owner's manual entries go through; the
	// scheduler sets it once it has found the instances.
	entries *entryCaller
	// attention raises an attention item for a connector instance that
	// delivers bond terms or index levels it may not deliver (D-179), and
	// one for its undeclared cross-check prices (D-141).
	attention attentionItems
	// providers is the model router's client of the model-provider plugins;
	// runConnectors sets it once discovery has found the instances (D-205).
	providers *modelProviderInstances
	// syncs is the scheduler the owner's sync retries go to (D-196);
	// runConnectors sets it once the scheduler runs.
	syncs *syncTrigger
	// names keeps the instruments' display names connectors deliver
	// (D-197).
	names *ledgerapp.Names
	// rekeyers re-key what each context stores under a provisional
	// instrument once a sync brings its registry ISIN (D-214), the
	// ledger last.
	rekeyers []ingestapp.InstrumentRekeyer
}

// withConnectorDeps connects to dsn, migrates, and runs fn with what the
// connector commands need; their batches start on today's date in UTC.
func withConnectorDeps(ctx context.Context, dsn string, log *slog.Logger, fn func(d *connectorDeps) error) error {
	return withPool(ctx, dsn, func(p *deps) error {
		if err := migrate(ctx, p.pool); err != nil {
			return err
		}
		vstore, err := joinedStore(p.pool)
		if err != nil {
			return err
		}
		ob, err := newOutbox(p.pool, time.Now)
		if err != nil {
			return err
		}
		l, recorder := ingestDeps(p.pool, vstore)
		// The connector commands record cross-check prices for no owner.
		checks := valuationapp.NewCrossChecks(vstore, nil)
		// The model's targets need no owner: no session is checked.
		pack := jurisdictionPack().ReportingCurrency()
		models, err := portfolioapp.New(portfoliopg.New(joined(p.pool)), vstore, nil, pack, pack)
		if err != nil {
			return fmt.Errorf("model portfolio: %w", err)
		}
		// The connector commands raise attention items for no owner; the
		// core's checks run in the core.
		// The connector commands rename no instrument for the owner: they
		// only carry names over when they re-key (D-214).
		names := &ledgerapp.Names{Store: ledgerpg.New(joined(p.pool)), Postings: l}
		return fn(&connectorDeps{
			pool: p.pool, outbox: ob, ledger: l, sleeves: portfolioapp.NewRegistry(portfoliopg.New(joined(p.pool)), l),
			recorder: recorder, crossChecks: checks, now: time.Now, log: log,
			today: valuationpg.TodayIn(time.UTC, time.Now), bonds: vstore, terms: vstore, closes: pricedCloses{prices: vstore}, fiefs: newPricedForFiefs(p.pool, time.Now, log), model: models, wrappers: vstore,
			rankings:  newRankings(p.pool, l, vstore, nil),
			attention: attentionapp.New(attentionpg.New(joined(p.pool)), nil, time.Now),
			names:     names, rekeyers: rekeyers(vstore, portfoliopg.New(joined(p.pool)), names, l),
		})
	})
}

// rekeyers returns the re-keys of a provisional instrument (D-214), in the
// order they run: the valuation inputs, the model portfolio's targets and
// the display names first, the ledger last, since its re-key is what takes
// the instrument off the next sync request (ingestapp.Connectors.Rekeyers).
func rekeyers(values, model, names, l ingestapp.InstrumentRekeyer) []ingestapp.InstrumentRekeyer {
	return []ingestapp.InstrumentRekeyer{values, model, names, l}
}

// newScheduler wires the connector scheduler (D-49) over d: the instances
// and their addresses come from discovery, the core's tokens for them from
// the TokenRequest API (D-59), the sync state, bindings and broker accounts
// (D-72) from the ingest schema, each account's seeding from the ledger
// (D-95), what market-data connectors price from the holdings, the bond
// terms and the model portfolio (D-93), what each instance's bound accounts
// hold (D-117) and post to under a provisional ISIN (D-214), with the
// re-keys of those a sync brings the registry's ISIN of, which instances may send
// cross-check prices from their manifests (D-112), and which may deliver
// bond terms and index levels, raising an attention item for those that
// deliver them undeclared (D-141, D-179).
func newScheduler(d *connectorDeps, c *cluster, discovery *ingestkube.Discovery, cfg *syncConfig) *ingestapp.Scheduler {
	tokens := identitykube.NewCoreTokens(c.client, c.namespace, cfg.ServiceAccount, d.now)
	store := ingestpg.New(joined(d.pool))
	caller := connectrpc.NewClient(pluginClient(), discovery.BaseURL, tokens)
	inputs := valuationInputs{recorder: d.recorder}
	held := &ingestapp.HoldingsScope{
		Ledger: d.ledger, Seeding: d.ledger, Bonds: d.bonds, Wrappers: d.wrappers, Payouts: store, Postings: d.ledger,
		Default: jurisdiction.DefaultWrapper(jurisdictionPack()), Today: d.today,
	}
	conns := &ingestapp.Connectors{
		Caller: caller, Bindings: store, Ledger: ledgerImporter{ledger: d.ledger},
		Prices: inputs, FXRates: inputs, Indices: inputs, Levels: inputs, Terms: inputs,
		CrossChecks: crossCheckInputs{checks: d.crossChecks}, Brokers: store, Today: d.today,
		Seeding: d.ledger, Starts: store, Sources: sourceInputs{rankings: d.rankings}, Declarations: discovery,
		Tickers: store, Lookup: caller, Instances: discovery, Attention: valuationAttention{items: d.attention},
		Names: d.names, Rekeyers: d.rekeyers,
	}
	if d.outbox != nil {
		// A sync's writes and its audit entry are one transaction (D-211).
		conns.Audit = d.outbox
	}
	return &ingestapp.Scheduler{
		Connectors:  conns,
		Instances:   discovery,
		Store:       store,
		Scope:       &ingestapp.PricingScope{Holdings: d.ledger, Bonds: d.bonds, Closes: d.closes, Model: d.model, Fiefs: d.fiefs, Today: d.today},
		Held:        held,
		Provisional: held,
		Policy:      cfg.Policy,
		Workers:     cfg.Workers,
		Timeout:     cfg.Timeout,
		Now:         d.now,
		NewBatchID:  newBatchID,
		Jitter:      jitter,
		Log:         d.log,
	}
}

// runConnectors starts discovery and runs the scheduler until ctx ends.
// Once discovery runs, the owner's manual entries can reach the instances
// too (d.entries), and the owner's sync retries the scheduler (d.syncs). Neither ever fails the core: a cluster that can't be
// reached is logged and leaves the read API serving.
func runConnectors(ctx context.Context, d *connectorDeps, c *cluster, cfg *syncConfig) {
	discovery := ingestkube.NewDiscovery(c.dynamic, c.client, c.namespace, discoveryResync)
	if err := discovery.Start(ctx); err != nil {
		d.log.Warn("connector discovery did not start; no syncs", "error", err)
		return
	}
	if d.entries != nil {
		tokens := identitykube.NewCoreTokens(c.client, c.namespace, cfg.ServiceAccount, d.now)
		d.entries.set(connectrpc.NewClient(pluginClient(), discovery.BaseURL, tokens))
		d.entries.setDiscovery(discovery)
	}
	if d.providers != nil {
		tokens := identitykube.NewCoreTokens(c.client, c.namespace, cfg.ServiceAccount, d.now)
		d.providers.set(modelsrpc.NewClient(pluginClient(), providerAddress(discovery.ModelProviderBaseURL), tokens))
		d.providers.setDirectory(discovery.ModelProviderInstances)
	}
	ticker := time.NewTicker(schedulerTick)
	defer ticker.Stop()
	d.log.Info("connector scheduler running", "every", cfg.Policy.Interval.String())
	scheduler := newScheduler(d, c, discovery, cfg)
	if d.syncs != nil {
		d.syncs.set(scheduler)
	}
	scheduler.Run(ctx, ticker.C)
}

// connectorCommand runs connector bind or connector sync over the
// database, writing what it did to out.
func connectorCommand(ctx context.Context, cmd *command, d *connectorDeps, c *cluster, out io.Writer) error {
	args := &cmd.Connector
	switch cmd.Name {
	case cmdBind:
		if err := bindAsAdmin(ctx, d, args); err != nil {
			return fmt.Errorf("connector bind: %w", err)
		}
		_, err := fmt.Fprintf(out, "bound connector instance %s to account %s\n", args.Instance, args.Account)
		return writeErr(err)
	case cmdSync:
		if c == nil {
			return fmt.Errorf("connector sync: %w", errNoCluster)
		}
		res, err := syncNow(ctx, d, c, args)
		if err != nil {
			return fmt.Errorf("connector sync: %w", err)
		}
		b := &res.Batch
		_, err = fmt.Fprintf(out, "batch %s (%s): %d transactions, %d new, %d new versions, %d unchanged, %d flagged assertions, %d problems\n",
			b.ID, b.Mode, b.Transactions, b.Imported.New, b.Imported.NewVersions, b.Imported.Unchanged, b.Imported.FailedAssertions, len(b.Problems))
		return writeErr(err)
	}
	return fmt.Errorf("%w: %q", errUsage, cmd.Name)
}

// adminActor is the administrator at the core's command line, as the audit
// log names them (D-67, D-211).
func adminActor() identity.Actor {
	return identity.Actor{Kind: identity.ActorAdmin, ID: identity.AdminActorID}
}

// bindAsAdmin binds the connector instance to the account for the administrator
// at the command line: the binding and its audit entry, account_bound by the
// admin actor, are one transaction (D-211).
func bindAsAdmin(ctx context.Context, d *connectorDeps, args *connectorArgs) error {
	at := d.now()
	entry, err := identity.NewAuditEntry(at, adminActor(), identity.ActionAccountBound, identity.OutcomeOK,
		identity.Ref{Kind: identity.RefAccount, ID: string(args.Account)}, identity.Ref{Kind: identity.RefPlugin, ID: args.Instance})
	if err != nil {
		return fmt.Errorf("the audit entry of the binding: %w", err)
	}
	return d.outbox.Within(ctx, &entry, func(ctx context.Context) error {
		return ingestapp.Bind(ctx, d.ledger, ingestpg.New(joined(d.pool)), args.Instance, args.Account, at)
	})
}

// syncNow syncs one instance at once, with the default sync settings.
func syncNow(ctx context.Context, d *connectorDeps, c *cluster, args *connectorArgs) (ingestapp.SyncResult, error) {
	dctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()
	discovery := ingestkube.NewDiscovery(c.dynamic, c.client, c.namespace, 0)
	if err := discovery.Start(dctx); err != nil {
		return ingestapp.SyncResult{}, fmt.Errorf("discovering instances: %w", err)
	}
	cfg := syncConfig{
		Policy:         ingest.SyncPolicy{Interval: defaultSyncEvery, Jitter: defaultSyncJitter, RetryFirst: defaultRetryFirst, RetryMax: defaultRetryMax},
		Timeout:        defaultSyncTimeout,
		Workers:        defaultSyncWorkers,
		ServiceAccount: defaultServiceAccount,
	}
	res, err := newScheduler(d, c, discovery, &cfg).SyncNow(ctx, args.Instance, args.Mode)
	if err != nil {
		return ingestapp.SyncResult{}, fmt.Errorf("syncing %s: %w", args.Instance, err)
	}
	return res, nil
}

// newBatchID returns a random import batch ID, such as "b-1a2b3c4d5e6f7a8b".
func newBatchID() ingest.BatchID {
	b := make([]byte, batchIDBytes)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	return ingest.BatchID("b-" + hex.EncodeToString(b))
}

// jitter returns a random duration in [0, limit).
func jitter(limit time.Duration) time.Duration {
	if limit <= 0 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(limit)))
	if err != nil {
		return 0
	}
	return time.Duration(n.Int64())
}

// ledgerImporter is the ledger as ingest's LedgerImporter: it turns the
// ledger's import summary into the ingest context's.
type ledgerImporter struct {
	ledger *ledgerapp.Ledger
}

// Import imports through the ledger.
func (i ledgerImporter) Import(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	sum, err := i.ledger.Import(ctx, txs, assertions)
	if err != nil {
		return ingest.ImportSummary{}, fmt.Errorf("ledger: %w", err)
	}
	return importSummary(&sum), nil
}

// CurrentTransactions returns account's current transactions, which a
// payout change reads (D-162).
func (i ledgerImporter) CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error) {
	txs, err := i.ledger.CurrentTransactions(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	return txs, nil
}

// AddOpeningLots adds opening lots one at a time through the ledger.
func (i ledgerImporter) AddOpeningLots(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	sum, err := i.ledger.AddOpeningLots(ctx, txs, assertions)
	if err != nil {
		return ingest.ImportSummary{}, fmt.Errorf("ledger: %w", err)
	}
	return importSummary(&sum), nil
}

// WithdrawAssertions withdraws holding assertions through the ledger, such
// as those a ticker correction replaces (D-153).
func (i ledgerImporter) WithdrawAssertions(ctx context.Context, assertions []ledger.BalanceAssertion) error {
	if err := i.ledger.WithdrawAssertions(ctx, assertions); err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	return nil
}

// Seed seeds through the ledger.
func (i ledgerImporter) Seed(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	sum, err := i.ledger.Seed(ctx, txs, assertions)
	if err != nil {
		return ingest.ImportSummary{}, fmt.Errorf("ledger: %w", err)
	}
	return importSummary(&sum), nil
}

// importSummary returns the ingest context's view of a ledger import
// summary.
func importSummary(s *ledgerapp.ImportSummary) ingest.ImportSummary {
	out := ingest.ImportSummary{
		New: s.New, NewVersions: s.NewVersions, Unchanged: s.Unchanged,
		FailedAssertions: len(s.Flagged()), AlreadySeeded: s.AlreadySeeded,
	}
	for _, a := range s.PerAccount() {
		out.Accounts = append(out.Accounts, ingest.AccountCounts{
			Account: a.Account, New: a.New, NewVersions: a.NewVersions, Unchanged: a.Unchanged, FailedAssertions: a.Flagged,
		})
	}
	return out
}

// valuationInputs records a delivery's prices, FX rates, index readings,
// index levels and bond terms through valuation's input use cases, each with the revaluations it causes
// (D-36). Recording one again replaces it, so a retried batch has no
// further effect.
type valuationInputs struct {
	recorder *valuationapp.InputRecorder
}

// StorePrices records prices.
func (v valuationInputs) StorePrices(ctx context.Context, _ ingest.BatchID, prices []valuation.Price) (int, error) {
	changed, err := v.recorder.RecordPricesChanged(ctx, prices)
	if err != nil {
		return 0, fmt.Errorf("valuation: %w", err)
	}
	return changed, nil
}

// StoreFXRates records FX rates.
func (v valuationInputs) StoreFXRates(ctx context.Context, _ ingest.BatchID, rates []valuation.FXRate) (int, error) {
	changed, err := v.recorder.RecordFXRatesChanged(ctx, rates)
	if err != nil {
		return 0, fmt.Errorf("valuation: %w", err)
	}
	return changed, nil
}

// StoreIndexReadings records index readings as valuation's monthly
// readings: each for the month of its date.
func (v valuationInputs) StoreIndexReadings(ctx context.Context, _ ingest.BatchID, readings []ingest.IndexReading) (int, error) {
	out := make([]valuation.IndexReading, 0, len(readings))
	for i := range readings {
		r, err := monthlyReading(&readings[i])
		if err != nil {
			return 0, err
		}
		out = append(out, r)
	}
	changed, err := v.recorder.RecordIndexReadingsChanged(ctx, out)
	if err != nil {
		return 0, fmt.Errorf("valuation: %w", err)
	}
	return changed, nil
}

// crossCheckInputs records a delivery's cross-check prices through
// valuation's cross-check use cases, apart from its prices (D-22).
type crossCheckInputs struct {
	checks *valuationapp.CrossChecks
}

// StoreCrossCheckPrices records cross-check prices.
func (c crossCheckInputs) StoreCrossCheckPrices(ctx context.Context, _ ingest.BatchID, prices []valuation.CrossCheckPrice) error {
	if err := c.checks.RecordCrossCheckPrices(ctx, prices); err != nil {
		return fmt.Errorf("valuation: %w", err)
	}
	return nil
}

// StoreIndexLevels records market index levels.
func (v valuationInputs) StoreIndexLevels(ctx context.Context, _ ingest.BatchID, levels []valuation.IndexLevel) (int, error) {
	changed, err := v.recorder.RecordIndexLevelsChanged(ctx, levels)
	if err != nil {
		return 0, fmt.Errorf("valuation: %w", err)
	}
	return changed, nil
}

// StoreBondTerms records treasury bond series terms (D-9), each for its
// instrument's ISIN with the instance that delivered them (D-179);
// holdings of it are then valued as bonds.
func (v valuationInputs) StoreBondTerms(ctx context.Context, _ ingest.BatchID, terms []ingest.BondTerms) (int, error) {
	changed := 0
	for i := range terms {
		c, err := v.recorder.RecordBondTermsChanged(ctx, terms[i].Instrument.ISIN, &terms[i].Terms, terms[i].Source)
		if err != nil {
			return 0, fmt.Errorf("valuation: %w", err)
		}
		if c {
			changed++
		}
	}
	return changed, nil
}

// errUnknownIndex reports an index reading of an index valuation doesn't
// know.
var errUnknownIndex = errors.New("unknown index")

// monthlyReading returns valuation's reading of r: the same index and value
// for the month of r's date. A reference rate that takes effect during a
// month becomes that month's reading.
func monthlyReading(r *ingest.IndexReading) (valuation.IndexReading, error) {
	var kind valuation.IndexKind
	switch r.Index {
	case ingest.IndexCPI:
		kind = valuation.CPI
	case ingest.IndexReferenceRate:
		kind = valuation.ReferenceRate
	default:
		return valuation.IndexReading{}, fmt.Errorf("%w: %s", errUnknownIndex, r.Index)
	}
	return valuation.IndexReading{Kind: kind, Year: r.Date.Year(), Month: r.Date.Month(), Value: r.Value, Source: r.Source}, nil
}
