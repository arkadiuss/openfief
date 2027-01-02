package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/thesis"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// The budget ledger is tested here, over both contexts' stores, the core's
// joined pool and River's own tables: no context may import another's adapters.

var (
	errSourceDown = errors.New("the source is down")
	errOutboxDown = errors.New("the outbox is down")
)

// fiefThesis is the ID of the thesis of the fiefs under test.
const fiefThesis = "00000000000000a1"

// newApproval stands for one more passkey approval that the core verified: each
// is used once.
func newApproval() fiefs.Approval {
	var id [identity.IDBytes]byte
	_, _ = rand.Read(id[:]) // it never fails
	return fiefs.Approval(hex.EncodeToString(id[:]))
}

// ownerSessionID stands for the ID of the owner's session the core authenticated.
const ownerSessionID fiefsapp.OwnerSessionID = "0123456789abcdef"

// fiefEventArgs is a fief event as a River job.
type fiefEventArgs struct {
	Event fiefsapp.Event `json:"event"`
}

func (fiefEventArgs) Kind() string { return "fiefs.event" }

// fiefOutbox enqueues events as River jobs in the transaction ctx carries.
type fiefOutbox struct {
	insert *river.Client[pgx.Tx]
	// audit makes the events' audit entries, as the core's outbox does.
	audit *tradingAudit
	// before is called with each event's kind before it is enqueued, if set.
	before func(kind fiefsapp.EventKind)
	// fails is the kind of event it refuses, if any.
	fails fiefsapp.EventKind
	// saw is given the events once their entries are made, in their transaction, if set.
	saw func(context.Context, []fiefsapp.Event)
}

func (o *fiefOutbox) Enqueue(ctx context.Context, events []fiefsapp.Event) error {
	tx, ok := txOf(ctx)
	if !ok {
		return ErrNoChangeTx
	}
	for i := range events {
		if o.before != nil {
			o.before(events[i].Kind)
		}
		if events[i].Kind == o.fails {
			return errOutboxDown
		}
	}
	if err := o.audit.Enqueue(ctx, events); err != nil {
		return err
	}
	if o.saw != nil {
		o.saw(ctx, events)
	}
	for i := range events {
		if _, err := o.insert.InsertTx(ctx, tx.Tx, fiefEventArgs{Event: events[i]}, nil); err != nil {
			return fmt.Errorf("enqueuing: %w", err)
		}
	}
	return nil
}

// oneAccount has the fixture's sleeve cash in one account with nothing spent from it, so
// that the sleeve's cash is what the fixture says, whatever its accounts' cash is.
type oneAccount struct{ sources *ledgerSources }

func (o oneAccount) SleeveAccounts(context.Context, fiefsapp.SleeveID) ([]fiefs.SleeveAccount, error) {
	return []fiefs.SleeveAccount{{ID: "sleeve"}}, nil
}

func (o oneAccount) AccountCash(ctx context.Context, _ ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	return o.sources.SleeveCash(ctx, "sleeve-1", c)
}

func (o oneAccount) Cost(_ context.Context, _ fiefsapp.SleeveID, _ []ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	return kernel.NewMoney(kernel.Decimal{}, c), nil
}

// fixtureSleeveCash is the sleeves' cash of the fixture, worked out by the fiefs' own use case.
func fixtureSleeveCash(s *ledgerSources) *fiefsapp.SleeveCash {
	return fiefsapp.NewSleeveCash(oneAccount{s}, oneAccount{s})
}

// ledgerSources are the rules, market data, fees, accounts and cash of the tests.
type ledgerSources struct {
	// log answers for the audit log, as the core's does, if set.
	log    *auditStopped
	params map[execution.RuleID]execution.RuleParams
	market executionapp.Market
	// symbols are those known for each ISIN.
	symbols map[string][]string
	fee     kernel.Money
	cash    kernel.Money
	// accounts are those of every sleeve, and accountCash the cash of each.
	accounts    []fiefs.SleeveAccount
	accountCash map[ledger.AccountID]kernel.Money
	// real answers for the accounts and the cash from the portfolio's records, if it is set.
	real *testCash
	// besides is what every account's ledger has besides the fills.
	besides execution.Amounts
	// onBesides is called once, after it is read, if set. Two replicas may read at once.
	onBesides func()
	reading   sync.Mutex
	// down is the source that fails, if any: policy, market, fees, fee rule,
	// reconciliation, audit, cash, accounts, account cash, account ledger, calendar or value.
	down string
	// worth is what a fief is worth now, when it isn't its lease.
	worth map[fiefs.ID]kernel.Money
	// oldest is the day of the oldest price behind it.
	oldest kernel.Date
	// notReconciled is a fief whose account the gateway takes for not reconciled.
	notReconciled fiefs.ID
	// auditHangs has the audit log answer nothing.
	auditHangs bool
	// auditTakes is how long the audit log takes to answer.
	auditTakes time.Duration
	// marketHangs has the market data answer nothing.
	marketHangs bool
	// onAudit, if there is one, runs whenever the audit log is asked.
	onAudit func()
	// version is the version of the rules.
	version string
	// onMarket is called when the market data is read, if set, and onCash when the
	// sleeve's cash is, and onAccountCash when an account's is.
	onMarket, onCash, onAccountCash func()
	// signers tell whether the passkey behind an approval still works. Without them each
	// does, since these tests' approvals are nobody's.
	signers fiefsapp.Signers
	// requests are what waits for the owner. Without them nothing does.
	requests executionapp.Requests
	// latest is the latest version of every thesis, 0 when there is none.
	latest int
	// schedule is the broker's fee schedule, when it isn't fee for any execution.
	schedule fiefs.FeeSchedule
	// opens is when the next session opens. Without it one opens as soon as it is asked for.
	opens time.Time
	// agent is the install of every agent, when it isn't everyAgent's, zero for none.
	agent *fiefsapp.AgentInstall
	// drafts says that no version of an agent passed the agent eval.
	drafts bool
	// followed are the versions of its thesis that every fief follows or followed, 1 for none.
	followed []int
	// off is why agents may not run, nil while they may.
	off error
}

// ThesisVersions are those of followed.
func (s *ledgerSources) ThesisVersions(context.Context, fiefs.ID) ([]int, error) {
	if s.followed == nil {
		return []int{1}, s.check("versions")
	}
	return s.followed, s.check("versions")
}

// MayActivate says that agents may run, but for off.
func (s *ledgerSources) MayActivate(context.Context) error {
	return errors.Join(s.off, s.check("switch"))
}

// MayTrade says that every version may trade, but for drafts.
func (s *ledgerSources) MayTrade(context.Context, string, ledger.AccountID) (bool, error) {
	return !s.drafts, s.check("evals")
}

// AgentInstall is that of agent, or everyAgent's.
func (s *ledgerSources) AgentInstall(ctx context.Context, agent fiefsapp.AgentID) (fiefsapp.AgentInstall, error) {
	if s.agent != nil {
		return *s.agent, s.check("agents")
	}
	out, err := everyAgent{}.AgentInstall(ctx, agent)
	if err != nil {
		return fiefsapp.AgentInstall{}, err
	}
	return out, s.check("agents")
}

// SessionCloses is when the market closes.
func (s *ledgerSources) SessionCloses(context.Context, ledger.Instrument) (time.Time, error) {
	return s.market.Closes, s.check("calendar")
}

// SessionOpens is opens, or the time it is asked from.
func (s *ledgerSources) SessionOpens(_ context.Context, _ ledger.Instrument, from time.Time) (time.Time, error) {
	if s.opens.IsZero() {
		return from, s.check("calendar")
	}
	return s.opens, s.check("calendar")
}

func (s *ledgerSources) LatestVersion(context.Context, string) (int, error) {
	if s.latest == 0 {
		return 0, thesis.ErrNotFound
	}
	return s.latest, s.check("theses")
}

func (s *ledgerSources) VoidRequests(ctx context.Context, fief fiefs.ID) error {
	if s.requests == nil {
		return nil
	}
	return s.requests.VoidRequests(ctx, fief) //nolint:wrapcheck // the test reads the port's own error
}

func (s *ledgerSources) VoidOrders(ctx context.Context, intents []execution.IntentID) error {
	if s.requests == nil {
		return nil
	}
	return s.requests.VoidOrders(ctx, intents) //nolint:wrapcheck // the test reads the port's own error
}

func (s *ledgerSources) HoldSigner(ctx context.Context, by fiefs.Approval) error {
	if s.signers == nil {
		return nil
	}
	return s.signers.HoldSigner(ctx, by) //nolint:wrapcheck // the test reads the port's own error
}

func (s *ledgerSources) Policy(context.Context, fiefs.ID) (executionapp.Policy, error) {
	return executionapp.Policy{Version: s.version, Params: s.params}, s.check("policy")
}

func (s *ledgerSources) PolicyVersion(context.Context, fiefs.ID) (string, error) {
	return s.version, s.check("policy")
}

func (s *ledgerSources) Market(ctx context.Context, _ ledger.Instrument) (executionapp.Market, error) {
	if s.marketHangs {
		<-ctx.Done()
		return executionapp.Market{}, errSourceDown
	}
	if s.onMarket != nil {
		s.onMarket()
	}
	return s.market, s.check("market")
}

func (s *ledgerSources) Symbols(_ context.Context, isin ledger.ISIN) ([]string, error) {
	return s.symbols[isin.String()], s.check("symbols")
}

func (s *ledgerSources) Fees(context.Context, fiefs.ID) (fiefs.FeeSchedule, error) { //nolint:ireturn // the port's own type
	if why := map[string]error{"fief": errSourceDown, "fief gone": fiefsapp.ErrUnknownFief}[s.down]; why != nil {
		return nil, fmt.Errorf("%w: %w", executionapp.ErrFiefUnread, why)
	}
	if _, ok := s.schedule.(fiefs.OwnersRule); ok && s.down == "fees" {
		return nil, fmt.Errorf("%w: %w", executionapp.ErrOwnersFees, errSourceDown)
	}
	if s.schedule != nil {
		return s.schedule, s.check("fees")
	}
	return brokertest.FlatFee{Amount: s.fee}, s.check("fees")
}

// FeesKnown answers for the owner's fee rule on every account.
func (s *ledgerSources) FeesKnown(context.Context, ledger.AccountID, kernel.Currency) error {
	return s.check("fee rule")
}

func (s *ledgerSources) Reconciled(context.Context, fiefs.ID) error { return s.check("reconciliation") }

func (s *ledgerSources) AuditLog(ctx context.Context) error {
	if s.log != nil {
		return s.log.AuditLog(ctx)
	}
	if s.onAudit != nil {
		s.onAudit()
	}
	if s.auditHangs {
		<-ctx.Done()
		return errSourceDown
	}
	select {
	case <-time.After(s.auditTakes):
		return s.check("audit")
	case <-ctx.Done():
		return errSourceDown
	}
}

func (s *ledgerSources) SleeveCash(ctx context.Context, sleeve fiefsapp.SleeveID, c kernel.Currency) (kernel.Money, error) {
	if s.real != nil {
		return s.real.SleeveCash(ctx, sleeve, c)
	}
	if s.onCash != nil {
		s.onCash()
	}
	return s.cash, s.check("cash")
}

func (s *ledgerSources) SleeveAccounts(ctx context.Context, sleeve fiefsapp.SleeveID) ([]fiefs.SleeveAccount, error) {
	if s.real != nil {
		return s.real.SleeveAccounts(ctx, sleeve)
	}
	return s.accounts, s.check("accounts")
}

func (s *ledgerSources) AccountCash(ctx context.Context, account ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	if s.real != nil {
		return s.real.AccountCash(ctx, account, c)
	}
	if s.onAccountCash != nil {
		s.onAccountCash()
	}
	return s.accountCash[account], s.check("account cash")
}

func (s *ledgerSources) BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	if s.real != nil {
		return s.real.BesidesFills(ctx, account)
	}
	s.reading.Lock()
	out, do := s.besides, s.onBesides
	s.onBesides = nil
	s.reading.Unlock()
	if do != nil {
		do()
	}
	return out, s.check("account ledger")
}

// Valuation says the fief is worth its lease, and was worth an eighth more at
// its peak, so it has fallen by a ninth. The prices behind it are of the day oldest.
func (s *ledgerSources) Valuation(_ context.Context, r *fiefsapp.Record) (fiefsapp.Valued, error) {
	lease := r.Fief.Budget.Lease().Amount()
	out := fiefs.Valuation{Peak: lease.Mul(kernel.NewDecimal(1125, -3)), Value: lease}
	if worth, ok := s.worth[r.Fief.ID]; ok {
		out.Value = worth
	}
	return fiefsapp.Valued{Valuation: out, Oldest: s.oldest}, s.check("value")
}

func (s *ledgerSources) BeforeFlow(ctx context.Context, r *fiefsapp.Record, _ *fiefsapp.StoredFlow) (fiefs.Valuation, error) {
	now, err := s.Valuation(ctx, r)
	return now.Valuation, err
}

func (s *ledgerSources) check(name string) error {
	if s.down == name {
		return errSourceDown
	}
	return nil
}

// clockedStore is the fiefs' store with the test's clock for the database's.
type clockedStore struct {
	*fiefspg.Store

	now func() time.Time
	// listed, when it is set, is called once, after the kills are listed next.
	listed func()
	// locking, when it is set, is called before a fief is locked.
	locking func(id fiefs.ID)
	// passing, when it is set, is called before a kill waits for the changes under way.
	passing func(scope fiefsapp.Scope)
	// refusing, when it is set, is what recording a kill fails with.
	refusing error
}

// PassBarrier waits for the changes under way, and lets the test act before.
func (s *clockedStore) PassBarrier(ctx context.Context, scope fiefsapp.Scope) error {
	if s.passing != nil {
		s.passing(scope)
	}
	return s.Store.PassBarrier(ctx, scope) //nolint:wrapcheck // the store's own error
}

// RecordKill records a kill, unless the test has it fail.
func (s *clockedStore) RecordKill(ctx context.Context, k *fiefsapp.SignedKill) (fiefsapp.KillID, bool, error) {
	if s.refusing != nil {
		return 0, false, s.refusing
	}
	return s.Store.RecordKill(ctx, k) //nolint:wrapcheck // the store's own error
}

// Lock locks a fief, and lets the test act before.
func (s *clockedStore) Lock(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error) {
	if s.locking != nil {
		s.locking(id)
	}
	return s.Store.Lock(ctx, id) //nolint:wrapcheck // the store's own error
}

// StandingKills lists the kills, and lets the test act before they are used.
func (s *clockedStore) StandingKills(ctx context.Context) ([]fiefsapp.StandingKill, error) {
	out, err := s.Store.StandingKills(ctx)
	if then := s.listed; then != nil {
		s.listed = nil
		then()
	}
	return out, err //nolint:wrapcheck // the store's own error
}

func (s *clockedStore) Now(context.Context) (time.Time, error) { return s.now(), nil }

// ledgerFixture is a migrated database with the budget ledger over it, and a
// clock that stands still. Its broker charges 1 PLN for any execution, and its
// instrument is quoted at 100 PLN.
type ledgerFixture struct {
	pool    *pgxpool.Pool
	kills   *killPools
	store   *clockedStore
	fiefs   *fiefsapp.Fiefs
	ledger  *executionapp.BudgetLedger
	sources *ledgerSources
	outbox  *fiefOutbox
	in      ledger.Instrument
	at      time.Time
	// on are the accounts that open opens fiefs on, account-1 for one it doesn't name.
	on map[fiefs.ID]ledger.AccountID
	// byHand says that the test wrote what no use case did, so the audit log can't say what
	// is stored.
	byHand bool
	// unread is a fief that a kill has to stop without reading its rows, if any. The entry of
	// its voided approval names no version of the thesis: nothing more is read of it.
	unread fiefs.ID
}

// ledgerConns is how many connections the fixture's pool opens, so that many
// changes really run at once. With the kills' own, four tests at once stay well below
// the 100 that PostgreSQL takes by default.
const ledgerConns = 16

func newLedgerFixture(t *testing.T) *ledgerFixture {
	t.Helper()
	return newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.MaxConns = ledgerConns })
}

// newLedgerFixtureOf is newLedgerFixture with the core's pool as set leaves it.
func newLedgerFixtureOf(t *testing.T, set func(*pgxpool.Config)) *ledgerFixture {
	t.Helper()
	dsn := emptyDatabase(t)
	pool, err := newPoolOf(t.Context(), dsn, set)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	kills, err := newKillPools(t.Context(), dsn)
	noErr(t, "connecting for the kills", err)
	t.Cleanup(kills.Close)
	if err = errors.Join(migrate(t.Context(), pool), fiefspg.Migrate(t.Context(), pool), executionpg.Migrate(t.Context(), pool)); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: valuationpg.RiverSchema})
	if err != nil {
		t.Fatalf("river: %v", err)
	}
	ins, err := brokertest.Instruments(2)
	if err != nil {
		t.Fatalf("instruments: %v", err)
	}
	f := &ledgerFixture{pool: pool, kills: kills, outbox: &fiefOutbox{insert: client}, in: ins[0], at: time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC), on: map[fiefs.ID]ledger.AccountID{}}
	f.sources = &ledgerSources{
		version: "test-1", latest: thesisText().Number,
		symbols: map[string][]string{ins[0].ISIN.String(): {ins[0].Symbol}, ins[1].ISIN.String(): {ins[1].Symbol}},
		fee:     zloty(t, "1"), cash: zloty(t, "1000000"),
		accounts: []fiefs.SleeveAccount{
			{ID: "account-1", Connection: fiefs.ConnectionTrading},
			{ID: "account-2", Connection: fiefs.ConnectionTrading},
			{ID: manualAccount, Connection: fiefs.ConnectionNone},
		},
		accountCash: map[ledger.AccountID]kernel.Money{
			"account-1": zloty(t, "1000000"), "account-2": zloty(t, "1000000"), manualAccount: zloty(t, "1000000"),
		},
		besides: execution.Amounts{Cash: map[kernel.Currency]kernel.Decimal{zloty(t, "1").Currency(): zloty(t, "100000").Amount()}},
		market: executionapp.Market{
			Quote:    &fiefs.Quote{Price: zloty(t, "100"), Basis: fiefs.QuoteSession},
			Turnover: tradedDaily(t, f.at, 10000),
			// Later than any test goes, but the ones of the close.
			Closes: time.Date(2037, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		params: map[execution.RuleID]execution.RuleParams{
			execution.RuleScopeSide:        {execution.ParamSides: "buy,sell"},
			execution.RuleScopeNotional:    {execution.ParamMaxNotional: "1000000", execution.ParamCurrency: "PLN"},
			execution.RuleScopeExpiry:      {execution.ParamExpires: "2036-01-01T00:00:00Z"},
			execution.RuleAllowList:        {execution.ParamInstruments: ins[0].String()},
			execution.RuleLimitOnly:        {},
			execution.RulePriceBand:        {execution.ParamWidthPercent: "10"},
			execution.RuleRateLimit:        {execution.ParamMaxIntents: "1000", execution.ParamWindow: "1h"},
			execution.RuleNoLeverage:       {},
			execution.RuleMinimumLiquidity: {execution.ParamMinTurnover: "1000", execution.ParamCurrency: "PLN"},
		},
	}
	store := &clockedStore{Store: fiefspg.New(joined(pool), fiefspg.WithKillPools(joined(kills.recording), joined(kills.stopping))), now: func() time.Time { return f.at }}
	f.store = store
	entries, err := newOutbox(pool, store.now)
	noErr(t, "the audit outbox", err)
	f.outbox.audit = &tradingAudit{queue: entries, fiefs: store, theses: f.sources}
	f.checkLater(t, dsn)
	intents := executionpg.New(joined(pool))
	f.fiefs = fiefsapp.New(store, fixtureSleeveCash(f.sources), f.sources, f.sources, intents, f.sources, f.outbox).
		WithAgentSwitch(f.sources).WithAgentInstalls(f.sources).WithAgentEvals(f.sources).WithFeeRules(f.sources).WithManualOrders()
	f.ledger = executionapp.New(store, intents, f.sources, f.fiefs, f.sources, f.outbox)
	return f
}

// tradedDaily is a turnover of units at 100 PLN on each of the 20 days before at.
func tradedDaily(t *testing.T, at time.Time, units int64) *execution.Turnover {
	t.Helper()
	const days = 20
	today, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	noErr(t, "the day", err)
	out := &execution.Turnover{}
	for i := range days {
		out.Days = append(out.Days, execution.TradingDay{Date: today.AddDays(-1 - i), Volume: quantity(units), Close: zloty(t, "100")})
	}
	return out
}

// zloty returns amount in PLN.
func zloty(t *testing.T, amount string) kernel.Money {
	t.Helper()
	c, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	m, err := kernel.ParseMoney(amount, c)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func quantity(n int64) kernel.Quantity { return kernel.NewQuantity(kernel.NewDecimal(n, 0)) }

// noErr fails the test on err.
func noErr(t *testing.T, doing string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", doing, err)
	}
}

// propose proposes the fief id with a lease of amount PLN of the sleeve.
func (f *ledgerFixture) propose(t *testing.T, id fiefs.ID, amount string) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, amount))
	noErr(t, "the lease", err)
	noErr(t, "proposing", f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: id, Agent: "agent-1", Sleeve: "sleeve-1", Thesis: fiefThesis, Lease: l}))
}

// manualAccount is the tests' account without a trading connection.
const manualAccount ledger.AccountID = "account-manual"

// terms are the owner's terms of a fief in mode, on an account whose trading
// connection allows it.
func terms(mode fiefs.Mode) *fiefs.Terms {
	account := ledger.AccountID("account-1")
	if mode == fiefs.ModeManual {
		account = manualAccount
	}
	return &fiefs.Terms{Approval: newApproval(), Account: account, Mode: mode, DrawdownLimit: kernel.NewDecimal(20, 0), Thesis: thesisText()}
}

// thesisText is the version of a thesis that the tests' fiefs are approved with.
func thesisText() fiefs.ThesisVersion {
	return fiefs.ThesisVersion{Number: 1, SHA256: strings.Repeat("0a", 32)}
}

// open opens the fief id with a lease of amount PLN in mode.
func (f *ledgerFixture) open(t *testing.T, id fiefs.ID, amount string, mode fiefs.Mode) {
	t.Helper()
	f.propose(t, id, amount)
	on := terms(mode)
	if account, ok := f.on[id]; ok {
		on.Account = account
	}
	noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), id, on, f.rules(t, func(*fiefs.RuleSpec) {})))
	noErr(t, "activating", f.fiefs.Activate(t.Context(), id))
}

// rules is a rule set for a fief of the fixture's instrument, with what the test changes
// of it. The fixture's sources have parameters of their own, unless a test reads these.
func (f *ledgerFixture) rules(t *testing.T, change func(*fiefs.RuleSpec)) *fiefs.RuleSet {
	t.Helper()
	spec := &fiefs.RuleSpec{
		Instruments: []ledger.Instrument{f.in}, Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: zloty(t, "2000"),
		Expires: f.at.Add(30 * 24 * time.Hour), BandPercent: kernel.NewDecimal(10, 0), MaxIntents: 100, Window: time.Hour, MinTurnover: zloty(t, "1000"),
	}
	change(spec)
	r, err := fiefs.NewRuleSet(spec, zloty(t, "0").Currency())
	noErr(t, "the rule set", err)
	return &r
}

// submission is an intent of n units at 100 PLN.
func (f *ledgerFixture) submission(t *testing.T, fief fiefs.ID, id string, side execution.Side, n int64) *executionapp.Submission {
	t.Helper()
	return &executionapp.Submission{
		Request: execution.Request{
			ID: execution.IntentID(id), Fief: fief, Instrument: f.in, Side: side, Quantity: quantity(n), Limit: zloty(t, "100"), ThesisVersion: 1,
		},
		Install: f.sender(t, fief), MaxFee: zloty(t, "1"),
	}
}

// sender is the install of its agent that the fief is leased to, and made up for a fief never
// leased.
func (f *ledgerFixture) sender(t *testing.T, fief fiefs.ID) string {
	t.Helper()
	of, err := f.store.AccessOf(t.Context(), fief)
	if errors.Is(err, fiefsapp.ErrUnknownFief) || (err == nil && of.AgentUID == "") {
		return "uid-of-nobody"
	}
	noErr(t, "whom the fief is leased to", err)
	return of.AgentUID
}

// submit submits an intent and fails the test unless it is reserved.
func (f *ledgerFixture) submit(t *testing.T, fief fiefs.ID, id string, side execution.Side, n int64) execution.Intent {
	t.Helper()
	i, err := f.ledger.Submit(t.Context(), f.submission(t, fief, id, side, n))
	noErr(t, "submitting", err)
	if i.State == execution.StateRejected {
		t.Fatalf("intent %s was rejected by %v", id, i.Decision.Rules)
	}
	return i
}

// place submits an intent of a fief in autotrade mode, routes it and has the
// broker accept its order.
func (f *ledgerFixture) place(t *testing.T, fief fiefs.ID, id string, side execution.Side, n int64) execution.IntentID {
	t.Helper()
	i := f.route(t, fief, id, side, n)
	_, err := f.ledger.Accept(t.Context(), i.ID, orderOf(&i))
	noErr(t, "accepting", err)
	return i.ID
}

// route submits an intent of a fief in autotrade mode and routes it.
func (f *ledgerFixture) route(t *testing.T, fief fiefs.ID, id string, side execution.Side, n int64) execution.Intent {
	t.Helper()
	i := f.submit(t, fief, id, side, n)
	_, err := f.ledger.Route(t.Context(), i.ID)
	noErr(t, "routing", err)
	return i
}

// orderOf is the order the broker made of the intent i on account-1.
func orderOf(i *execution.Intent) *execution.Order {
	return &execution.Order{BrokerID: "order-" + execution.BrokerOrderID(i.ID), Account: "account-1", Quantity: i.Quantity, Limit: i.Limit}
}

// cancelOf is the first confirmation of a cancel, with filled units filled.
func cancelOf(event execution.Event, filled int64) *executionapp.Cancellation {
	return &executionapp.Cancellation{Event: event, Confirmation: execution.Confirmation{Filled: quantity(filled), Reference: "cancel-1", Received: 1}}
}

// fill reports a fill of the intent id's order.
func (f *ledgerFixture) fill(t *testing.T, id execution.IntentID, fill *execution.Fill) (executionapp.Booked, error) {
	t.Helper()
	p, err := executionpg.New(joined(f.pool)).Intent(t.Context(), id)
	noErr(t, "reading the intent", err)
	return f.ledger.Fill(t.Context(), id, orderOf(&p.Intent), fill) //nolint:wrapcheck // the test reads the ledger's own error
}

// fillOf is a fill of n units at 100 PLN, charged 1 PLN.
func (f *ledgerFixture) fillOf(t *testing.T, id string, n int64) *execution.Fill {
	t.Helper()
	return &execution.Fill{ID: fiefs.FillID(id), Quantity: quantity(n), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at}
}

// buy places, fills in full and settles a buy of n units.
func (f *ledgerFixture) buy(t *testing.T, fief fiefs.ID, id string, n int64) {
	t.Helper()
	i := f.place(t, fief, id, execution.SideBuy, n)
	_, err := f.fill(t, i, f.fillOf(t, "exec-"+id, n))
	noErr(t, "filling", err)
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
}

// get returns the fief id, which the store checks adds up.
func (f *ledgerFixture) get(t *testing.T, id fiefs.ID) fiefsapp.Record {
	t.Helper()
	r, err := f.fiefs.Get(t.Context(), id)
	noErr(t, "reading the fief", err)
	return r
}

// one returns the single value sql selects.
func one[T any](t *testing.T, f *ledgerFixture, sql string, args ...any) T { //nolint:ireturn // T is a plain value the query selects
	t.Helper()
	var v T
	if err := f.pool.QueryRow(t.Context(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

// events returns the kinds of the fief's events in the outbox, in order.
func (f *ledgerFixture) events(t *testing.T, id fiefs.ID) []string {
	t.Helper()
	return one[[]string](t, f, `
		SELECT COALESCE(array_agg(args->'event'->>'Kind' ORDER BY id), '{}') FROM river.river_job
		WHERE kind = 'fiefs.event' AND args->'event'->>'Fief' = $1`, string(id))
}

// usage returns the fief's reserved, cost, exit-fee reserve and shortfall.
func (f *ledgerFixture) usage(t *testing.T, id fiefs.ID) string {
	t.Helper()
	r := f.get(t, id)
	u := r.Fief.Budget.Usage()
	return strings.Join([]string{u.Reserved.Amount().String(), u.Cost.Amount().String(), u.ExitReserve.Amount().String(), u.Shortfall.Amount().String()}, " ")
}

func TestBudgetLedgerTakesAFiefFromProposalToHandOver(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	buyPart(t, f)
	revokeAndHandOver(t, f)
	want := []string{
		"fief.propose", "fief.approve", "fief.change_rules", "fief.activate", "intent.awaiting_approval", "intent.routed", "order.working",
		"fill.booked", "order.partially_filled", "order.cancelled", "order.committed", "fief.revoke", "fief.hand_over",
	}
	if diff := cmp.Diff(want, f.events(t, "fief-1")); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

// buyPart has the owner approve a buy of 10 units, of which 6 are filled, the
// fill reported twice, and the rest cancelled.
func buyPart(t *testing.T, f *ledgerFixture) {
	t.Helper()
	ctx := t.Context()
	i := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if i.State != execution.StateAwaitingApproval || i.Decision.Reservation != "buy-1" {
		t.Fatalf("the intent is %s with reservation %q, want it awaiting the owner with its own", i.State, i.Decision.Reservation)
	}
	if got := f.usage(t, "fief-1"); got != "1002 0 0 0" {
		t.Errorf("reserved, usage is %s, want 1002 reserved: 1000 and a fee of 1 each way", got)
	}
	_, err := f.ledger.Approve(ctx, "buy-1", newApproval())
	noErr(t, "approving the intent", err)
	_, err = f.ledger.Accept(ctx, "buy-1", orderOf(&i))
	noErr(t, "accepting", err)
	for _, id := range []string{"exec-1", "exec-1"} {
		_, err = f.fill(t, "buy-1", f.fillOf(t, id, 6))
		noErr(t, "filling", err)
	}
	_, err = f.ledger.ConfirmCancel(ctx, "buy-1", cancelOf(execution.EventCancel, 6))
	noErr(t, "cancelling", err)
	_, err = f.ledger.Settle(ctx, "buy-1")
	noErr(t, "settling", err)
	r := f.get(t, "fief-1")
	if len(r.Lots) != 1 || !r.Lots[0].Quantity.Equal(quantity(6)) || len(r.Fief.Budget.Reservations()) != 0 {
		t.Errorf("the fief has %d lots and %d reservations, want one lot of the 6 units filled and none", len(r.Lots), len(r.Fief.Budget.Reservations()))
	}
}

// revokeAndHandOver revokes the fief and hands its 6 units over, twice.
func revokeAndHandOver(t *testing.T, f *ledgerFixture) {
	t.Helper()
	ctx := t.Context()
	out, err := f.ledger.Revoke(ctx, revoking("fief-1"))
	noErr(t, "revoking", err)
	if out.Fief != fiefs.StateRevoked || len(out.Cancel)+len(out.Released) != 0 {
		t.Errorf("revoking left %+v, want no order to cancel", out)
	}
	for range 2 {
		held, err := f.ledger.HandOver(ctx, "fief-1")
		noErr(t, "handing over", err)
		if !held.Units[f.in].Equal(quantity(6)) {
			t.Errorf("handed over %v, want the 6 units", held.Units)
		}
	}
	if got := f.usage(t, "fief-1"); got != "0 0 0 1" {
		t.Errorf("handed over, usage is %s, want the shortfall of its one fee alone", got)
	}
}

// TestOnlyTheOwnersSessionEndsAFief checks that a fief is revoked and closed only
// with the ID of a session, which the step's event names.
func TestOnlyTheOwnersSessionEndsAFief(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ends := map[fiefs.ID]func(fiefsapp.OwnerSessionID) error{
		"revoke": func(by fiefsapp.OwnerSessionID) error {
			signed := revoking("revoke")
			signed.Signature.Session = by
			_, err := f.ledger.Revoke(t.Context(), signed)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
		"close": func(by fiefsapp.OwnerSessionID) error { return f.fiefs.Close(t.Context(), "close", by) },
	}
	for id, end := range ends {
		f.open(t, id, "5000", fiefs.ModeAutotrade)
		for _, by := range []fiefsapp.OwnerSessionID{"", "agent-1"} {
			if err := end(by); !errors.Is(err, fiefs.ErrOwnerNeeded) {
				t.Errorf("%s by %q: %v, want ErrOwnerNeeded", id, by, err)
			}
		}
		if got := f.get(t, id).Fief.State; got != fiefs.StateActive {
			t.Errorf("refused, %s left the fief %s", id, got)
		}
		noErr(t, "ending the fief", end(ownerSessionID))
		got := one[string](t, f, "SELECT args->'event'->>'Session' FROM river.river_job WHERE args->'event'->>'Kind' = $1", "fief."+string(id))
		if got != string(ownerSessionID) {
			t.Errorf("the event of %s names the session %q, want the owner's", id, got)
		}
	}
}

// TestARevocationsSignatureRevokesOnceAndStaysAsKept revokes a second fief with the nonce of the
// first one's signature, which the database refuses, and changes the evidence, which it refuses too.
func TestARevocationsSignatureRevokesOnceAndStaysAsKept(t *testing.T) {
	t.Parallel()
	f, ctx := newLedgerFixture(t), t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	first := revoking("fief-1")
	_, err := f.ledger.Revoke(ctx, first)
	noErr(t, "revoking", err)
	kept, err := f.store.SignedRevocation(ctx, "fief-1")
	noErr(t, "reading the signature", err)

	again := revoking("fief-2")
	again.Signature.Nonce = first.Signature.Nonce
	_, err = f.ledger.Revoke(ctx, again)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "revocation_signature_once" {
		t.Errorf("revoking another fief with the same nonce: %v, want revocation_signature_once", err)
	}
	if got := f.get(t, "fief-2").Fief.State; got != fiefs.StateActive {
		t.Errorf("refused, the other fief is %s, want active", got)
	}

	for _, sql := range []string{
		"UPDATE fiefs.revocation_signature SET origin = 'https://other.example.org'",
		"DELETE FROM fiefs.revocation_signature", "TRUNCATE fiefs.revocation_signature",
	} {
		if _, err := f.pool.Exec(ctx, sql); err == nil {
			t.Errorf("%s was taken", sql)
		}
		after, err := f.store.SignedRevocation(ctx, "fief-1")
		noErr(t, "reading the signature again", err)
		if diff := cmp.Diff(kept, after); diff != "" {
			t.Errorf("the signature after %s (-want +got):\n%s", sql, diff)
		}
	}
}

func TestSaleBooksItsLotsAndReleasesItsExitFeeReserve(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 10)
	before := f.usage(t, "fief-1")
	i := f.place(t, "fief-1", "sell-1", execution.SideSell, 10)
	if r := f.get(t, "fief-1"); r.Fief.Budget.FreeUnits(f.in).Sign() != 0 {
		t.Error("units are free to sell again while a sale holds all of them")
	}
	_, err := f.fill(t, i, f.fillOf(t, "exec-s", 10))
	noErr(t, "filling the sale", err)
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling the sale", err)
	r := f.get(t, "fief-1")
	if len(r.Lots) != 0 || r.Fief.Budget.Usage().Cost.Sign() != 0 {
		t.Errorf("sold whole, the fief still has %d lots or a cost (usage was %s, is %s)", len(r.Lots), before, f.usage(t, "fief-1"))
	}
}

// TestOnlyACommittedOrderIsReconciled checks that an order is reconciled once its
// fills are committed, and that doing it again changes nothing.
func TestOnlyACommittedOrderIsReconciled(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	routed := f.route(t, "fief-1", "buy-1", execution.SideBuy, 1)
	if _, err := f.ledger.Reconcile(t.Context(), routed.ID); !errors.Is(err, executionapp.ErrNoOrder) {
		t.Errorf("without an order: %v, want ErrNoOrder", err)
	}
	open := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
	if _, err := f.ledger.Reconcile(t.Context(), open); !errors.Is(err, execution.ErrTransition) {
		t.Errorf("an open order: %v, want ErrTransition", err)
	}
	f.buy(t, "fief-1", "buy-3", 1)
	for range 2 {
		_, err := f.ledger.Reconcile(t.Context(), "buy-3")
		noErr(t, "reconciling", err)
	}
	events := f.events(t, "fief-1")
	if n := len(slices.DeleteFunc(events, func(k string) bool { return k != "order.reconciled" })); n != 1 {
		t.Errorf("%d events say that it is reconciled, want 1", n)
	}
}

func TestRejectedIntentIsStoredWithTheRuleAndReservesNothing(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "500", fiefs.ModeAutotrade)
	far := f.submission(t, "fief-1", "far", execution.SideBuy, 1)
	far.Request.Limit = zloty(t, "150")
	for _, tt := range []struct {
		submission *executionapp.Submission
		rule       execution.RuleID
	}{
		{far, execution.RulePriceBand},
		{f.submission(t, "fief-1", "big", execution.SideBuy, 5), executionapp.RuleLease},
		{f.submission(t, "fief-1", "unheld", execution.SideSell, 1), execution.RuleNoLeverage},
	} {
		id := string(tt.submission.Request.ID)
		i, err := f.ledger.Submit(t.Context(), tt.submission)
		noErr(t, id, err)
		if i.State != execution.StateRejected || !slices.Contains(i.Decision.Rules, tt.rule) {
			t.Errorf("%s is %s by %v, want rejected by %s", id, i.State, i.Decision.Rules, tt.rule)
		}
		if n := one[int](t, f, "SELECT count(*) FROM execution.policy_decision WHERE intent_id = $1 AND outcome = 'deny' AND $2 = ANY(rules)", id, string(tt.rule)); n != 1 {
			t.Errorf("%s: %d stored denials name the rule, want 1", id, n)
		}
	}
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("usage is %s, want none", got)
	}
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "big", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrIntentExists) {
		t.Errorf("sending a rejected intent's ID again: %v, want ErrIntentExists", err)
	}
	f.submit(t, "fief-1", "small", execution.SideBuy, 1)
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "small", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrIntentExists) {
		t.Errorf("sending a reserved intent's ID again: %v, want ErrIntentExists", err)
	}
}

func TestFailureAnywhereChangesNothing(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	placed := f.place(t, "fief-1", "placed", execution.SideBuy, 2)
	f.submit(t, "fief-1", "waiting", execution.SideBuy, 1)
	snapshot := func() string {
		return one[string](t, f, `
			SELECT (SELECT json_agg(f ORDER BY fief_id)::text FROM fiefs.fief f) || (SELECT json_agg(r ORDER BY made)::text FROM fiefs.reservation r)
				|| (SELECT json_agg(i ORDER BY intent_id)::text FROM execution.intent i) || (SELECT json_agg(o)::text FROM execution.broker_order o)
				|| (SELECT count(*) FROM execution.fill) || (SELECT count(*) FROM fiefs.booking) || (SELECT count(*) FROM river.river_job)`)
	}
	submit := func() error {
		_, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "new", execution.SideBuy, 1))
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	for name, tt := range map[string]struct {
		source string
		event  fiefsapp.EventKind
		do     func() error
		want   error
	}{
		"the rules can't be read":       {source: "policy", do: submit, want: executionapp.ErrUnavailable},
		"the symbols can't be read":     {source: "symbols", do: submit, want: executionapp.ErrUnavailable},
		"the market data can't be read": {source: "market", do: submit, want: executionapp.ErrUnavailable},
		"the fees can't be read":        {source: "fees", do: submit, want: executionapp.ErrUnavailable},
		"no good reconciliation":        {source: "reconciliation", do: submit, want: executionapp.ErrUnavailable},
		"the audit log takes no entry":  {source: "audit", do: submit, want: executionapp.ErrUnavailable},
		"a reservation's event":         {event: "intent.reserved", do: submit, want: errOutboxDown},
		"a fill's event": {event: "fill.booked", want: errOutboxDown, do: func() error {
			_, err := f.fill(t, placed, f.fillOf(t, "exec-1", 1))
			return err
		}},
		"a suspension's last event": {event: "fief.suspend", want: errOutboxDown, do: func() error {
			_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionKill)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		}},
		"a mode change's event": {event: "fief.change_mode", want: errOutboxDown, do: func() error {
			_, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, "")
			return err //nolint:wrapcheck // the test reads the ledger's own error
		}},
	} {
		before := snapshot()
		f.sources.down, f.outbox.fails = tt.source, tt.event
		if err := tt.do(); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
		f.sources.down, f.outbox.fails = "", ""
		if diff := cmp.Diff(before, snapshot()); diff != "" {
			t.Errorf("%s changed something (-before +after):\n%s", name, diff)
		}
	}
}

// TestExitsWorkWhileTheSourcesAreDown checks that what only releases, a
// confirmed cancel, a fill and a kill, asks nothing that may be down (D-248).
func TestExitsWorkWhileTheSourcesAreDown(t *testing.T) {
	t.Parallel()
	for _, down := range []string{"policy", "market", "symbols", "fees", "reconciliation", "cash", "value"} {
		t.Run(down, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 3)
			waiting := f.submit(t, "fief-1", "buy-2", execution.SideBuy, 3)
			f.sources.down = down
			_, err := f.fill(t, i, f.fillOf(t, "exec-1", 1))
			noErr(t, "filling", err)
			out, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{Sleeve: "sleeve-1"})
			noErr(t, "killing", err)
			want := map[fiefs.ID]executionapp.Outcome{"fief-1": {Fief: fiefs.StateSuspended, Released: []execution.IntentID{waiting.ID}, OpenOrders: executionapp.OpenOrders{
				Cancel: []executionapp.OpenOrder{{Intent: i, Broker: "order-buy-1", Account: "account-1"}},
			}}}
			if diff := cmp.Diff(want, out); diff != "" {
				t.Errorf("the kill (-want +got):\n%s", diff)
			}
			_, err = f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventKill, 1))
			noErr(t, "confirming the cancel", err)
			_, err = f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
			if r := f.get(t, "fief-1"); !r.Fief.Budget.Usage().Reserved.IsZero() {
				t.Error("something is still reserved")
			}
		})
	}
}

func TestBreachingFillSuspendsTheFiefAndReleasesItsWaitingIntents(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 1)
	fill := f.fillOf(t, "exec-1", 2)
	fill.Price = zloty(t, "120")
	out, err := f.fill(t, i, fill)
	noErr(t, "filling", err)
	if out.Fief != fiefs.StateSuspended || !slices.Equal(out.Released, []execution.IntentID{"buy-2"}) || len(out.Cancel) != 0 {
		t.Errorf("the breach left %+v, want the fief suspended, buy-2 released and nothing to cancel", out.Outcome)
	}
	r := f.get(t, "fief-1")
	if len(r.Fief.Breaches) == 0 || r.Fief.Breaches[0].Fill != "exec-1" {
		t.Errorf("the fief's breaches are %v, want the fill's", r.Fief.Breaches)
	}
	if got := f.events(t, "fief-1"); !slices.Contains(got, "breach.past_limit") || !slices.Contains(got, "fief.suspend") {
		t.Errorf("events are %v, want the breach and the suspension among them", got)
	}
}

func TestSuspendedFiefIsReapproved(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	_, err = ownerKills(t.Context(), f.ledger, fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	if got := f.get(t, "fief-1").Fief.Suspension; got != fiefs.SuspensionDrawdownLimit {
		t.Errorf("a kill changed the suspension's cause to %s", got)
	}
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	if _, err = f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)); !errors.Is(err, fiefs.ErrNotActive) {
		t.Errorf("submitting to a suspended fief: %v, want ErrNotActive", err)
	}
	if _, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{}); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("reapproving without the owner: %v, want ErrApprovalNeeded", err)
	}
	wider := &fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(30, 0)}
	_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Settings: wider})
	noErr(t, "reapproving", err)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
}

// TestReapprovalNeedsALimitWiderThanTheFall checks that a reactivation is judged
// on the fief's peak and value as they are then, whatever the caller says they
// are, and keeps the limit the owner set with their approval (D-267).
func TestReapprovalNeedsALimitWiderThanTheFall(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	noFall := &fiefs.Valuation{Peak: zloty(t, "5000"), Value: zloty(t, "5000")}
	reapprove := func(limit int64) error {
		to := &fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(limit, 0)}
		_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Settings: to, Now: noFall})
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	// The fixture's fief has fallen by a ninth, 11.1%.
	if err := reapprove(11); !errors.Is(err, fiefs.ErrLimitNotWider) {
		t.Errorf("reapproving at a limit of 11%%: %v, want ErrLimitNotWider", err)
	}
	f.sources.down = "value"
	if err := reapprove(30); !errors.Is(err, fiefsapp.ErrFlowUnvalued) {
		t.Errorf("reapproving a fief that can't be valued: %v, want ErrFlowUnvalued", err)
	}
	f.sources.down = ""
	if r := f.get(t, "fief-1"); r.Fief.State != fiefs.StateSuspended || !r.Fief.DrawdownLimit.Equal(kernel.NewDecimal(20, 0)) {
		t.Errorf("a refused reapproval left the fief %s", r.Fief.State)
	}
	noErr(t, "reapproving at a limit of 30%", reapprove(30))
	if got := one[string](t, f, "SELECT event || ' ' || drawdown_limit FROM fiefs.decision ORDER BY decision_id DESC LIMIT 1"); got != "reapprove 30" {
		t.Errorf("the last decision is %q, want the reapproval with its limit", got)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	to := fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "6000"), DrawdownLimit: kernel.NewDecimal(20, 0)}
	if _, _, err := f.ledger.ChangeSettings(t.Context(), "fief-1", &to, ""); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("loosening without the owner: %v, want ErrApprovalNeeded", err)
	}
	_, _, err := f.ledger.ChangeSettings(t.Context(), "fief-1", &to, newApproval())
	noErr(t, "changing the settings", err)
	r := f.get(t, "fief-1")
	if got := r.Fief.Settings(); got.Gains != to.Gains || !got.Ceiling.Equal(to.Ceiling) || !got.DrawdownLimit.Equal(to.DrawdownLimit) {
		t.Error("the settings read back differ from those stored")
	}
}

// TestDamagedFiefReservesNothing checks that rows that don't add up refuse
// every change (D-248).
func TestDamagedFiefReservesNothing(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if _, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET reserved = 0"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-2", execution.SideBuy, 1)); !errors.Is(err, fiefsapp.ErrCorrupt) {
		t.Errorf("submitting: %v, want ErrCorrupt", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.intent"); n != 1 {
		t.Errorf("%d intents are stored, want the first alone", n)
	}
}

// TestConstraintsRefuseWhatTheDomainNeverWrites checks the schemas' own guard.
func TestConstraintsRefuseWhatTheDomainNeverWrites(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.byHand = true
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 2)
	cancelled := f.place(t, "fief-1", "buy-3", execution.SideBuy, 1)
	_, err := f.ledger.ConfirmCancel(t.Context(), cancelled, cancelOf(execution.EventCancel, 0))
	noErr(t, "cancelling", err)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 1)
	unbooked := func(values string) string {
		return "INSERT INTO execution.unbooked_fill (account_id, execution_id, broker_order_id, units, price, fee, order_units, order_limit, currency, fee_currency, filled_at, kept_at, " +
			"why, fief_id, intent_id, side, isin, symbol) SELECT account_id, execution_id, 'order-1', 1, 1, 0, 1, 1, 'PLN', 'PLN', filled_at, booked_at, " + values + ", '' FROM execution.fill"
	}
	_, err = f.pool.Exec(t.Context(), unbooked("'unexplained', 'fief-1', intent_id, 'buy', ''"))
	noErr(t, "keeping a fill that is in order", err)
	for _, sql := range []string{
		"UPDATE fiefs.fief SET cost = -1",
		"UPDATE fiefs.fief SET lease = 'NaN'",
		"UPDATE fiefs.fief SET reserved = 'Infinity'",
		"UPDATE fiefs.fief SET state = 'closed'",
		"UPDATE fiefs.fief SET state = 'suspended'",
		"UPDATE fiefs.fief SET voided = 'kill'",
		"DELETE FROM fiefs.fief",
		"UPDATE fiefs.holding SET units = -1",
		"UPDATE fiefs.reservation SET released_at = NULL WHERE reservation_id = 'buy-1'",
		"DELETE FROM fiefs.reservation",
		"INSERT INTO fiefs.reservation (reservation_id, fief_id, side, isin, symbol, units, limit_price, notional, exit_reserve, unsold, claimed, claimed_units, made_at) " +
			"SELECT reservation_id, fief_id, side, isin, symbol, units, limit_price, notional, exit_reserve, unsold, claimed, claimed_units, made_at FROM fiefs.reservation",
		"UPDATE fiefs.booking SET unattributed_units = 1",
		"UPDATE fiefs.cash_flow SET amount = 1",
		"DELETE FROM fiefs.decision",
		"INSERT INTO fiefs.flow_value VALUES (1, 1, 1, 0, now())",
		"INSERT INTO fiefs.kill (scope, scope_id, at) VALUES ('global', 'agent-1', now())",
		"INSERT INTO fiefs.kill (scope, scope_id, at) VALUES ('sleeve', '', now())",
		"UPDATE fiefs.kill SET at = now()",
		"INSERT INTO fiefs.kill_step VALUES (1, 'finished', now())",
		"INSERT INTO fiefs.kill_clear VALUES (1, 1, 'approval-1', now())",
		"INSERT INTO fiefs.decision (fief_id, event, approval_ref, mode, gains, drawdown_limit, lease, decided_at) " +
			"SELECT fief_id, event, approval_ref, mode, gains, drawdown_limit, lease, decided_at FROM fiefs.decision",
		"DELETE FROM fiefs.booking",
		"UPDATE execution.fill SET units = 5",
		"INSERT INTO execution.fill SELECT account_id, execution_id, intent_id, 2, units, price, fee, filled_at, booked_at FROM execution.fill",
		unbooked("'lost', 'fief-1', intent_id, 'buy', ''"),
		unbooked("'unexplained', 'fief-1', intent_id, 'buy', NULL"),
		unbooked("'other_account', NULL, intent_id, 'buy', ''"),
		unbooked("'other_account', 'fief-1', 'buy-9', 'buy', ''"),
		"UPDATE execution.confirmation SET filled = 1",
		"INSERT INTO execution.confirmation SELECT intent_id, 2, filled, 'cancel-2', broker_at, received, recorded_at FROM execution.confirmation",
		"INSERT INTO execution.routing_decision (intent_id, outcome, rules, policy_version, decided_at) VALUES ('buy-1', 'deny', '{}', 'test-1', now())",
		"INSERT INTO execution.fill SELECT 'account-2', execution_id, intent_id, 2, units, price, fee, filled_at, booked_at FROM execution.fill",
		"UPDATE execution.policy_decision SET outcome = 'deny'",
		"UPDATE execution.intent SET units = 0",
		"DELETE FROM execution.intent",
		"INSERT INTO execution.routing_decision (intent_id, outcome, rules, policy_version, decided_at, band_price) VALUES ('buy-1', 'allow', '{}', 'test-1', now(), 1)",
	} {
		if _, err := f.pool.Exec(t.Context(), sql); err == nil {
			t.Errorf("the database took: %s", sql)
		}
	}
}

func TestSleeveLeasesStayWithinItsCash(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.cash = zloty(t, "8000")
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.propose(t, "fief-2", "3001")
	approve := func() error {
		return f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeManual))
	}
	if err := approve(); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("approving past the cash: %v, want ErrSleeveCash", err)
	}
	lease := func(amount string) fiefs.Lease {
		l, err := fiefs.NewLease(zloty(t, amount))
		noErr(t, "the lease", err)
		return l
	}
	noErr(t, "lowering the lease", f.fiefs.ChangeLease(t.Context(), "fief-1", lease("4999"), newApproval()))
	f.sources.down = "cash"
	if err := approve(); !errors.Is(err, errSourceDown) {
		t.Errorf("approving with the cash unknown: %v, want it refused", err)
	}
	f.sources.down = ""
	noErr(t, "approving what fits", approve())
	if err := f.fiefs.ChangeLease(t.Context(), "fief-1", lease("5000"), newApproval()); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("raising past the cash: %v, want ErrSleeveCash", err)
	}
	noErr(t, "expiring", f.fiefs.Expire(t.Context(), "fief-2"))
	noErr(t, "raising into what the closed fief gave back", f.fiefs.ChangeLease(t.Context(), "fief-1", lease("5000"), newApproval()))
}

// TestAClosedFiefFreesItsLease has a fief that was active keep its lease from another one of its
// sleeve, also while it is suspended, until the owner closes it (D-239).
func TestAClosedFiefFreesItsLease(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.cash = zloty(t, "8000")
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.propose(t, "fief-2", "8000")
	approve := func() error {
		return f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade))
	}
	if err := approve(); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("with the fief active: %v, want ErrSleeveCash", err)
	}
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	if err := approve(); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("with the fief suspended: %v, want ErrSleeveCash", err)
	}
	noErr(t, "closing", f.fiefs.Close(t.Context(), "fief-1", ownerSessionID))
	noErr(t, "approving on what the closed fief gave back", approve())
}

// TestTopUpStaysWithinTheSleevesCash checks that a reactivation's top-up is
// refused while the sleeve's leases are more than its cash, or that isn't known,
// and that a reactivation without one asks nothing of it (D-238).
func TestTopUpStaysWithinTheSleevesCash(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "3000", fiefs.ModeAutotrade)
	f.sellAt(t, "lost", "95")
	reapprove := func(topUp string) error {
		_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
		noErr(t, "suspending", err)
		_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), TopUp: zloty(t, topUp)})
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	before := f.usage(t, "fief-1")
	f.sources.cash = zloty(t, "7999")
	if err := reapprove("52"); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("topping up past the cash: %v, want ErrSleeveCash", err)
	}
	f.sources.down = "cash"
	if err := reapprove("52"); !errors.Is(err, errSourceDown) {
		t.Errorf("topping up with the cash unknown: %v, want it refused", err)
	}
	noErr(t, "reapproving without a top-up", reapprove("0"))
	if got := f.usage(t, "fief-1"); got != before {
		t.Errorf("with no top-up the usage went from %s to %s", before, got)
	}
	f.sources.down, f.sources.cash = "", zloty(t, "8000")
	noErr(t, "topping up", reapprove("52"))
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("topped up, usage is %s, want no shortfall", got)
	}
}

// TestReservationUpdateChecksEachGuard checks that the reservation's update
// refuses, whatever the version says, what the fief as stored has no room or no
// authority for.
func TestReservationUpdateChecksEachGuard(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	store := fiefspg.New(joined(f.pool))
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "held", 10)
	old := f.get(t, "fief-1")
	fees := brokertest.FlatFee{Amount: zloty(t, "1")}
	buy, err := old.Fief.Reserve("buy-2", &fiefs.BuyReservation{Instrument: f.in, Units: quantity(30), Limit: zloty(t, "100"), Fee: zloty(t, "1")}, fees)
	noErr(t, "reserving a buy", err)
	sale, err := old.Fief.ReserveSale("sell-2", &fiefs.SaleReservation{Instrument: f.in, Units: quantity(6), Limit: zloty(t, "100"), Fee: zloty(t, "1")}, fees)
	noErr(t, "reserving a sale", err)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 20)
	f.submit(t, "fief-1", "sell-1", execution.SideSell, 6)
	reserve := func(next fiefs.Fief, id fiefs.ReservationID, version int64) bool {
		t.Helper()
		was := old
		was.Version = version
		done, bad := store.Reserve(t.Context(), &fiefsapp.Change{Was: &was, Next: next, Lots: old.Lots, At: f.at}, id)
		noErr(t, "reserving", bad)
		return done
	}
	now := f.get(t, "fief-1").Version
	before := f.usage(t, "fief-1")
	if reserve(buy, "buy-2", now) {
		t.Error("a buy was reserved past the lease")
	}
	if reserve(sale, "sell-2", now) {
		t.Error("units another sale has were reserved")
	}
	if got := f.usage(t, "fief-1"); got != before {
		t.Errorf("a refused reservation took the usage from %s to %s", before, got)
	}
	small, err := old.Fief.Reserve("buy-3", &fiefs.BuyReservation{Instrument: f.in, Units: quantity(1), Limit: zloty(t, "100"), Fee: zloty(t, "1")}, fees)
	noErr(t, "reserving a small buy", err)
	if reserve(small, "buy-3", old.Version) {
		t.Error("a reservation judged on an earlier version was stored")
	}
	_, err = f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionKill)
	noErr(t, "suspending", err)
	if reserve(small, "buy-3", f.get(t, "fief-1").Version) {
		t.Error("a suspended fief reserved")
	}
}

// TestCashFlowsAndDecisionsAreKept checks that each change of a fief's lease,
// each gain and each top-up is a row of its own, and each decision on its mode,
// settings and lease is kept with its approval.
func TestCashFlowsAndDecisionsAreKept(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sellAt(t, "swept", "105")
	to := fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "6000"), DrawdownLimit: kernel.NewDecimal(20, 0)}
	_, _, err := f.ledger.ChangeSettings(ctx, "fief-1", &to, "00000000000000a2")
	noErr(t, "changing the settings", err)
	f.sellAt(t, "compounded", "105")
	for i, amount := range []string{"5500", "5200"} {
		l, bad := fiefs.NewLease(zloty(t, amount))
		noErr(t, "the lease", bad)
		noErr(t, "changing the lease", f.fiefs.ChangeLease(ctx, "fief-1", l, []fiefs.Approval{"00000000000000a3", "00000000000000a4"}[i]))
	}
	f.sellAt(t, "lost", "95")
	_, err = f.ledger.Suspend(ctx, "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	to.DrawdownLimit = kernel.NewDecimal(30, 0)
	_, err = f.ledger.Reapprove(ctx, "fief-1", &fiefs.Reactivation{Approval: "00000000000000a5", Mode: fiefs.ModeApproveEach, Settings: &to, TopUp: zloty(t, "1000")})
	noErr(t, "reapproving", err)

	flows := one[[]string](t, f, `
		SELECT array_agg(concat_ws(' ', kind, trim_scale(amount), trim_scale(value_before), trim_scale(value_after), trim_scale(peak_after), execution_id) ORDER BY flow_id)
		FROM fiefs.cash_flow LEFT JOIN fiefs.flow_value USING (flow_id)`)
	if diff := cmp.Diff(wantFlows(), flows); diff != "" {
		t.Errorf("cash flows (-want +got):\n%s", diff)
	}
	if !one[bool](t, f, `
		SELECT lease = (SELECT sum(CASE WHEN kind IN ('opened', 'raised', 'compounded') THEN amount WHEN kind = 'lowered' THEN -amount ELSE 0 END) FROM fiefs.cash_flow)
		FROM fiefs.fief`) {
		t.Error("the lease isn't what its flows add up to")
	}
	want := []string{
		"approve new true autotrade sweep 20", "change_settings 00000000000000a2 - autotrade compound 20", "change_lease 00000000000000a3 - autotrade compound 20",
		"change_lease 00000000000000a4 - autotrade compound 20", "reapprove 00000000000000a5 true approve_each compound 30",
	}
	got := one[[]string](t, f, `
		SELECT array_agg(concat_ws(' ', event, CASE WHEN approval_ref LIKE '00000000000000a_' THEN approval_ref ELSE 'new' END, COALESCE(trading_connection::text, '-'), mode, gains, drawdown_limit) ORDER BY decision_id)
		FROM fiefs.decision`)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("decisions (-want +got):\n%s", diff)
	}
}

// wantFlows are the flows of TestCashFlowsAndDecisionsAreKept.
// Each sale's gain is 50 PLN less the fees of 1 PLN on both sides, and the fief's
// peak stays an eighth above its value.
func wantFlows() []string {
	return []string{
		"opened 5000", "swept 48 5000 4952 5571 exec-sell-swept", "compounded 48 exec-sell-compounded",
		"raised 452 5048 5500 6187.5", "lowered 300 5500 5200 5850", "topped_up 52 5200 5252 5908.5",
	}
}

// sellAt buys 10 units for fief-1 at 100 PLN and sells them at price.
func (f *ledgerFixture) sellAt(t *testing.T, id, price string) {
	t.Helper()
	f.buy(t, "fief-1", "buy-"+id, 10)
	s := f.submission(t, "fief-1", "sell-"+id, execution.SideSell, 10)
	s.Request.Limit = zloty(t, price)
	i, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting the sale", err)
	_, err = f.ledger.Route(t.Context(), i.ID)
	noErr(t, "routing the sale", err)
	_, err = f.ledger.Accept(t.Context(), i.ID, orderOf(&i))
	noErr(t, "accepting the sale", err)
	fill := f.fillOf(t, "exec-sell-"+id, 10)
	fill.Price = zloty(t, price)
	_, err = f.fill(t, i.ID, fill)
	noErr(t, "filling the sale", err)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling the sale", err)
}

// TestModeFollowsTheAccountsConnection checks that each decision on a mode needs
// one the account's trading connection allows (D-269), and keeps none that isn't.
func TestModeFollowsTheAccountsConnection(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.propose(t, "fief-1", "5000")
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	f.open(t, "fief-3", "5000", fiefs.ModeApproveEach)
	_, err := f.ledger.Suspend(ctx, "fief-3", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	for _, tt := range []struct {
		account fiefs.Connection
		mode    fiefs.Mode
		want    error
	}{
		{account: "", mode: fiefs.ModeAutotrade, want: fiefs.ErrUnknownConnection},
		{account: fiefs.ConnectionNone, mode: fiefs.ModeAutotrade, want: fiefs.ErrModeConnection},
		{account: fiefs.ConnectionTrading, mode: fiefs.ModeManual, want: fiefs.ErrModeConnection},
	} {
		on := terms(tt.mode)
		f.sources.accounts = []fiefs.SleeveAccount{{ID: "account-1", Connection: tt.account}, {ID: manualAccount, Connection: tt.account}}
		if err := f.fiefs.Approve(ctx, "fief-1", on); !errors.Is(err, tt.want) {
			t.Errorf("approving in %s on %q: %v, want %v", tt.mode, tt.account, err, tt.want)
		}
		if _, err := f.ledger.ChangeMode(ctx, "fief-2", tt.mode, newApproval()); !errors.Is(err, tt.want) {
			t.Errorf("changing to %s on %q: %v, want %v", tt.mode, tt.account, err, tt.want)
		}
		if _, err := f.ledger.Reapprove(ctx, "fief-3", &fiefs.Reactivation{Approval: newApproval(), Mode: tt.mode}); !errors.Is(err, tt.want) {
			t.Errorf("reapproving in %s on %q: %v, want %v", tt.mode, tt.account, err, tt.want)
		}
	}
	// A kept mode is checked too: the account may have lost its connection.
	f.sources.accounts = []fiefs.SleeveAccount{{ID: "account-1", Connection: fiefs.ConnectionNone}}
	if _, err := f.ledger.Reapprove(ctx, "fief-3", &fiefs.Reactivation{Approval: newApproval()}); !errors.Is(err, fiefs.ErrModeConnection) {
		t.Errorf("reapproving in the kept mode: %v, want ErrModeConnection", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.decision"); n != 2 {
		t.Errorf("%d decisions are stored, want the two approvals", n)
	}
}

// TestManualIsLeftOnceNoIntentWaits checks that a fief leaves manual only after
// the owner dealt with every intent they may have placed by hand (D-269).
func TestManualIsLeftOnceNoIntentWaits(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeManual)
	// The account gains a connection.
	f.sources.accounts = []fiefs.SleeveAccount{{ID: manualAccount, Connection: fiefs.ConnectionTrading}}
	i := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	leave := func(to fiefs.Mode) error {
		_, err := f.ledger.ChangeMode(t.Context(), "fief-1", to, newApproval())
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	for _, to := range []fiefs.Mode{fiefs.ModeDraftOnly, fiefs.ModeAutotrade} {
		if err := leave(to); !errors.Is(err, execution.ErrIntentWaits) {
			t.Errorf("leaving manual for %s with an intent waiting: %v, want ErrIntentWaits", to, err)
		}
	}
	_, err := f.ledger.Deny(t.Context(), i.ID, ownerSessionID)
	noErr(t, "denying", err)
	noErr(t, "leaving manual", leave(fiefs.ModeAutotrade))
}

// TestUnvaluedFlowStopsAllButAFill checks that a change that needs the fief's
// peak is refused while it can't be valued, and a fill is booked and says its
// sweep has no value.
func TestUnvaluedFlowStopsAllButAFill(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sources.down = "value"
	f.sweep(t, "sale-1")
	if err := f.raise(t); !errors.Is(err, fiefsapp.ErrFlowUnvalued) {
		t.Errorf("raising the lease: %v, want ErrFlowUnvalued", err)
	}
	narrower := fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(15, 0)}
	if _, _, err := f.ledger.ChangeSettings(t.Context(), "fief-1", &narrower, ""); !errors.Is(err, fiefsapp.ErrFlowUnvalued) {
		t.Errorf("narrowing the drawdown limit: %v, want ErrFlowUnvalued", err)
	}
	f.sources.down = ""
	// It could be valued now, but its peak isn't moved for the sweep yet.
	if err := f.raise(t); !errors.Is(err, fiefsapp.ErrFlowUnvalued) {
		t.Errorf("raising the lease before the sweep is valued: %v, want ErrFlowUnvalued", err)
	}
	noErr(t, "valuing the flows", f.fiefs.ValueFlows(t.Context(), "fief-1"))
	noErr(t, "raising the lease", f.raise(t))
}

// TestFlowIsValuedOnceInOrder checks that the flows a fief couldn't be valued
// around are listed, and that each is given its value once, the oldest first,
// from a peak no lower than the last one.
func TestFlowIsValuedOnceInOrder(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sources.down = "value"
	f.sweep(t, "sale-1")
	f.sweep(t, "sale-2")
	flows, err := f.fiefs.UnvaluedFlows(ctx, "")
	noErr(t, "listing the flows", err)
	if len(flows) != 2 || flows[0].Fill != "exec-sale-1" || flows[0].Kind != fiefsapp.FlowSwept || flows[0].Amount.Sign() <= 0 {
		t.Fatalf("%d flows wait for their value, want the two sweeps, oldest first", len(flows))
	}
	before := &fiefs.Valuation{Peak: zloty(t, "6000"), Value: zloty(t, "5000")}
	if err = f.fiefs.ValueFlow(ctx, "fief-1", flows[1].ID, before); !errors.Is(err, fiefsapp.ErrFlowOrder) {
		t.Errorf("valuing the second first: %v, want ErrFlowOrder", err)
	}
	f.valueAtOnce(t, flows[0].ID, before)
	lower := &fiefs.Valuation{Peak: zloty(t, "4000"), Value: zloty(t, "4000")}
	if err = f.fiefs.ValueFlow(ctx, "fief-1", flows[1].ID, lower); !errors.Is(err, fiefsapp.ErrPeakLowered) {
		t.Errorf("valuing a flow from a lower peak: %v, want ErrPeakLowered", err)
	}
	noErr(t, "valuing the second", f.fiefs.ValueFlow(ctx, "fief-1", flows[1].ID, before))
	if flows, err = f.fiefs.UnvaluedFlows(ctx, "fief-1"); err != nil || len(flows) != 0 {
		t.Errorf("%d flows still wait for their value: %v", len(flows), err)
	}
}

// valueAtOnce has five callers value the flow at once, and checks that one does.
func (f *ledgerFixture) valueAtOnce(t *testing.T, id fiefsapp.FlowID, before *fiefs.Valuation) {
	t.Helper()
	errs := make([]error, 5)
	atOnce(len(errs), func(i int) { errs[i] = f.fiefs.ValueFlow(t.Context(), "fief-1", id, before) })
	valued := 0
	for _, err := range errs {
		if err == nil {
			valued++
		} else if !errors.Is(err, fiefsapp.ErrNoFlowWaits) {
			t.Errorf("valuing a flow again: %v, want ErrNoFlowWaits", err)
		}
	}
	if valued != 1 {
		t.Errorf("a flow was valued %d times", valued)
	}
}

// raise raises fief-1's lease to 6,000 PLN.
func (f *ledgerFixture) raise(t *testing.T) error {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "6000"))
	noErr(t, "the lease", err)
	return f.fiefs.ChangeLease(t.Context(), "fief-1", l, newApproval()) //nolint:wrapcheck // the test reads the ledger's own error
}

// sweep buys 10 units for fief-1 at 100 PLN and sells them at 120, which sweeps
// a gain that the fief can't be valued around.
func (f *ledgerFixture) sweep(t *testing.T, id string) {
	t.Helper()
	f.buy(t, "fief-1", "buy-"+id, 10)
	i := f.place(t, "fief-1", id, execution.SideSell, 10)
	fill := f.fillOf(t, "exec-"+id, 10)
	fill.Price = zloty(t, "120")
	booked, err := f.fill(t, i, fill)
	noErr(t, "filling", err)
	if !booked.Unvalued || booked.Booking.Swept.Sign() <= 0 {
		t.Error("the fill's sweep isn't said to have no value")
	}
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
}
