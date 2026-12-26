package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	"github.com/arkadiuss/openfief/internal/portfolio"
	portfolioapp "github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
)

// agentSleeve is the sleeve that the tests put the demo's account for agents in.
const agentSleeve = "agents"

// builtTrading is the agents' trading as serve makes it, on the machine's own time.
type builtTrading struct {
	*trading

	pool   *pgxpool.Pool
	books  *ledgerapp.Ledger
	access *access
	// model is what SpiceDB holds, and agents are the installed plugins.
	model  *heldModel
	agents *fakePlugins
	owner  *signingOwner
	// cfg and changes are what it was built with.
	cfg     *serveConfig
	changes *outbox
}

// buildTradingOn makes the parts over a database without the demo's marker.
func buildTradingOn(t *testing.T) *builtTrading {
	t.Helper()
	dsn := emptyDatabase(t)
	pool, err := pgxpool.New(t.Context(), dsn)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	cfg := &serveConfig{Trading: tradingConfig{Mode: tradingSimulated}}
	cfg.EndOfDay.Location = time.UTC
	noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
	t.Cleanup(cfg.Trading.Pools.Close)
	entries, err := newOutbox(pool, time.Now)
	noErr(t, "the audit outbox", err)
	books := ledgerapp.New(ledgerpg.New(joined(pool)))
	b := &builtTrading{cfg: cfg, changes: entries, pool: pool, books: books, model: &heldModel{}, agents: &fakePlugins{records: []views.PluginRecord{{Instance: "agent-1", UID: "uid-one"}}}}
	b.access = &access{
		authorization: authorization{authorizer: fiefKnower{}, syncer: spicedb.NewSyncer(b.model)},
		fiefs:         fiefAccess{store: fiefspg.New(joined(pool)), theses: thesispg.New(joined(pool)), agents: b.agents, log: quiet()},
	}
	b.trading, _, err = buildTrading(pool, cfg, books, entries, b.access, time.Now, quiet())
	noErr(t, "the trading", err)
	b.switches(t, true)
	b.owner = ownerOf(t, pool)
	return b
}

// signingOwner is the owner with a passkey, who signs approvals of nothing in particular.
type signingOwner struct {
	auth      *identityapp.Auth
	approvals *identityapp.Approvals
	dev       *virtual.Authenticator
	session   string
}

// anyApproval is the kind of approval the tests' owner signs, which changes nothing.
const anyApproval = "test.any"

// ownerOf enrolls the owner of the core over pool.
func ownerOf(t *testing.T, pool *pgxpool.Pool) *signingOwner {
	t.Helper()
	origins, err := identity.NewOrigins([]string{localUI})
	noErr(t, "the origins", err)
	kinds := identityapp.ApprovalKinds{anyApproval: {
		Lifetime: time.Hour, MaxContent: 100, RecheckAtApproval: true,
		Taker: takerFunc(func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return approve(ctx, &r.Item)
		}),
	}}
	cfg := &authConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy(), ApprovalKinds: kinds}
	auth, _, err := newAuthWithOutbox(pool, cfg, time.Now, nil, quiet())
	noErr(t, "the owner's side", err)
	approvals, err := newApprovals(pool, kinds, cfg.ApprovalCallbacks, time.Now)
	noErr(t, "the approvals", err)
	o := enrolled(t, pool, auth, time.Now(), origins)
	o.approvals = approvals
	return o
}

// signs returns an approval about the fief that the owner signed, and that is used.
func (o *signingOwner) signs(t *testing.T, about fiefs.ID) fiefs.Approval {
	t.Helper()
	r, err := o.approvals.Request(t.Context(), &identity.ApprovalItem{
		Kind: anyApproval, Subject: string(about), Content: identity.ApprovalContent{Format: "test.v1", Bytes: []byte("yes")},
	}, time.Time{})
	noErr(t, "asking", err)
	shown := r.ShownDigest()
	st, err := o.auth.BeginApproval(t.Context(), localUI, o.session, r.ID, shown[:])
	noErr(t, "beginning to approve", err)
	cred, err := o.dev.Get(st.Options, localUI)
	noErr(t, "signing", err)
	_, err = o.auth.FinishApproval(t.Context(), localUI, o.session, st.CeremonyID, cred)
	noErr(t, "approving", err)
	return fiefs.Approval(r.ID)
}

// switches has the owner switch agents on or off.
func (b *builtTrading) switches(t *testing.T, on bool) {
	t.Helper()
	models, within := modelspg.New(joined(b.pool)), func(context.Context) error { return nil }
	noErr(t, "the switch", models.SaveEnabled(t.Context(), on, within))
	noErr(t, "the agents' toggle", models.SaveToggle(t.Context(), modelrouter.FeatureAgents, on, within))
}

// loads puts the marker, the account for agents and three months of prices in the database.
func (b *builtTrading) loads(t *testing.T) {
	t.Helper()
	ctx, day := t.Context(), dateOf(t, time.Now().UTC())
	cash, _, err := demo.AgentsTerms()
	noErr(t, "the account's terms", err)
	noErr(t, "the account", b.books.SaveAccount(ctx, ledger.Account{ID: demo.AgentsAccount, Institution: "simulated", Name: "Demo agents"}))
	sleeves := portfolioapp.NewRegistry(portfoliopg.New(joined(b.pool)), b.books)
	noErr(t, "the sleeve", sleeves.SaveSleeve(ctx, portfolio.Sleeve{ID: agentSleeve, Name: "Agents", Kind: portfolio.KindAgentPool, Role: portfolio.RoleOffensive}))
	noErr(t, "placing the account", sleeves.PlaceAccount(ctx, demo.AgentsAccount, agentSleeve))
	opening, err := ledger.NewOpeningCash(ledger.TransactionHeader{
		Key: ledger.TransactionKey{Source: "test", ExternalID: ledger.OpeningCashID(cash.Currency(), day)}, Account: demo.AgentsAccount, Date: day,
	}, cash)
	noErr(t, "the opening cash", err)
	_, err = b.books.Seed(ctx, []ledger.Transaction{opening}, nil)
	noErr(t, "seeding", err)
	prices, err := demo.Prices(1, day.AddDays(-90), day)
	noErr(t, "the prices", err)
	vstore, err := joinedStore(b.pool)
	noErr(t, "the valuation store", err)
	_, recorder := ingestDeps(b.pool, vstore)
	noErr(t, "recording the prices", recorder.RecordPrices(ctx, prices))
	markDemo(t, b.pool, "1", day.String())
}

// dateOf returns the day of at.
func dateOf(t *testing.T, at time.Time) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	noErr(t, "the day", err)
	return d
}

// opens has the owner give an agent 5,000 PLN to buy and sell in with.
func (b *builtTrading) opens(t *testing.T, id fiefs.ID, in ledger.Instrument) {
	t.Helper()
	b.proposes(t, id)
	noErr(t, "approving", b.approves(t, id, in))
	noErr(t, "activating", b.fiefs.Activate(t.Context(), id))
}

// proposes has the owner propose a fief for agent-1.
func (b *builtTrading) proposes(t *testing.T, id fiefs.ID) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", b.fiefs.Propose(t.Context(), &fiefsapp.Proposal{
		ID: id, Agent: "agent-1", Sleeve: agentSleeve, Thesis: fiefThesis, Lease: l, Account: demo.AgentsAccount, Session: ownerSessionID,
	}))
}

// approves has the owner approve the fief with rules that let its agent trade in.
func (b *builtTrading) approves(t *testing.T, id fiefs.ID, in ledger.Instrument) error {
	t.Helper()
	rules, err := fiefs.NewRuleSet(&fiefs.RuleSpec{
		Instruments: []ledger.Instrument{in}, Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: zloty(t, "2000"),
		Expires: time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour), BandPercent: kernel.NewDecimal(10, 0), MaxIntents: 100, Window: time.Hour, MinTurnover: zloty(t, "1000"),
	}, zloty(t, "0").Currency())
	noErr(t, "the rules", err)
	return b.fiefs.ApproveWithRules(t.Context(), id, &fiefs.Terms{ //nolint:wrapcheck // the test matches the error itself
		Approval: b.owner.signs(t, id), Account: demo.AgentsAccount, Mode: fiefs.ModeAutotrade, DrawdownLimit: kernel.NewDecimal(20, 0), Thesis: thesisText(),
	}, &rules)
}

// asks is an intent of fief-1's agent for two units at the instrument's latest price.
func (b *builtTrading) asks(t *testing.T, id execution.IntentID, in ledger.Instrument) *executionapp.Submission {
	t.Helper()
	day := dateOf(t, time.Now().UTC())
	vstore, err := joinedStore(b.pool)
	noErr(t, "the valuation store", err)
	prices, err := vstore.PricesBetween(t.Context(), in.String(), day.AddDays(-10), day)
	noErr(t, "the prices", err)
	return &executionapp.Submission{
		Request: execution.Request{
			ID: id, Fief: "fief-1", Instrument: in, Side: execution.SideBuy, Quantity: quantity(2), Limit: prices[len(prices)-1].Close, ThesisVersion: 1,
		},
		MaxFee: zloty(t, "5"),
	}
}

// demoBank is the demo's Polish bank, which trades in PLN.
func demoBank(t *testing.T) ledger.Instrument {
	t.Helper()
	ins, err := demo.Instruments()
	noErr(t, "the demo's instruments", err)
	return ins[3].Instrument
}

// TestTradingAsServeMakesIt has an agent's intent go through every part that serve makes, to
// an order at the simulated broker, and a kill cancel it: no intent is taken before the
// account was compared with the broker, and the fief's own rules hold.
func TestTradingAsServeMakesIt(t *testing.T) {
	t.Parallel()
	b, ctx, in := buildTradingOn(t), t.Context(), demoBank(t)
	b.loads(t)
	b.opens(t, "fief-1", in)
	if _, err := b.intents.Submit(ctx, b.asks(t, "early", in)); !errors.Is(err, executionapp.ErrNotReconciled) {
		t.Fatalf("an intent before the account was compared: %v, want ErrNotReconciled", err)
	}
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	big := b.asks(t, "big", in)
	big.Request.Quantity = quantity(1000)
	refused, err := b.intents.Submit(ctx, big)
	noErr(t, "an intent over the order's limit", err)
	if refused.State != execution.StateRejected || !slices.Contains(refused.Decision.Rules, execution.RuleScopeNotional) {
		t.Errorf("an intent over the order's limit is %s by %v, want rejected by %s", refused.State, refused.Decision.Rules, execution.RuleScopeNotional)
	}
	taken, err := b.intents.Submit(ctx, b.asks(t, "buy", in))
	noErr(t, "an intent", err)
	if taken.State != execution.StateRouted {
		t.Fatalf("the intent is %s by %v, want routed", taken.State, taken.Decision.Rules)
	}
	noErr(t, "placing the order", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 1)
	killed, err := ownerKills(ctx, b.gateway, fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "the kill", err)
	b.wantOpenOrders(t, 0)
	if len(killed.Fiefs) != 1 {
		t.Errorf("the kill reached %d fiefs, want 1", len(killed.Fiefs))
	}
}

// wantOpenOrders checks how many orders are open at the simulated broker.
func (b *builtTrading) wantOpenOrders(t *testing.T, want int) {
	t.Helper()
	orders, err := b.broker.OpenOrders(t.Context(), demo.AgentsAccount)
	noErr(t, "the open orders", err)
	if len(orders) != want {
		t.Errorf("%d orders are open at the broker, want %d", len(orders), want)
	}
}

// TestTheSimulatedConnectionWaitsForTheDemo calls the broker before the demo is loaded, and
// after a reset dropped the broker's records and loaded another seed.
func TestTheSimulatedConnectionWaitsForTheDemo(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	order := &executionapp.PlaceOrder{
		Ref: "ref", Account: demo.AgentsAccount, Instrument: demoBank(t), Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "1"),
	}
	for name, err := range everyCall(ctx, b.broker, order) {
		if !errors.Is(err, simbrokerpg.ErrNotDemo) {
			t.Errorf("%s without the marker: %v, want ErrNotDemo", name, err)
		}
	}
	b.loads(t)
	_, err := b.broker.Place(ctx, order)
	noErr(t, "placing once the demo is there", err)
	b.wantOpenOrders(t, 1)
	_, err = b.pool.Exec(ctx, "DROP SCHEMA simbroker CASCADE")
	noErr(t, "dropping the broker's records", err)
	markDemo(t, b.pool, "2", "2026-03-02")
	if _, err = b.broker.OpenOrders(ctx, demo.AgentsAccount); err == nil {
		t.Error("the broker answers from the records that are gone")
	}
	b.wantOpenOrders(t, 0)
}
