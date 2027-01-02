package main

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	"github.com/arkadiuss/openfief/internal/portfolio"
	portfolioapp "github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
)

// testCash is what the core tells of the accounts, its parts asked as one.
type testCash struct{ parts *accountsCash }

func (c *testCash) SleeveAccounts(ctx context.Context, sleeve fiefsapp.SleeveID) ([]fiefs.SleeveAccount, error) {
	return c.parts.accounts.SleeveAccounts(ctx, sleeve) //nolint:wrapcheck // it stands in for the use case
}

func (c *testCash) AccountCash(ctx context.Context, account ledger.AccountID, in kernel.Currency) (kernel.Money, error) {
	return c.parts.figures.AccountCash(ctx, account, in) //nolint:wrapcheck // it stands in for the use case
}

func (c *testCash) SleeveCash(ctx context.Context, sleeve fiefsapp.SleeveID, in kernel.Currency) (kernel.Money, error) {
	return c.parts.sleeve.SleeveCash(ctx, sleeve, in) //nolint:wrapcheck // it stands in for the use case
}

func (c *testCash) BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	return c.parts.figures.BesidesFills(ctx, account) //nolint:wrapcheck // it stands in for the use case
}

// cashFixture is the gateway's fixture whose accounts are the portfolio's own: account-1
// with a trading connection and a manual one in the offensive sleeve-1, and another account
// in a sleeve that isn't offensive.
type cashFixture struct {
	*gatewayFixture

	books *ledgerapp.Ledger
	cash  *testCash
}

func newCashFixture(t *testing.T) *cashFixture {
	t.Helper()
	f := &cashFixture{gatewayFixture: newGatewayFixture(t)}
	db := joined(f.pool)
	f.books = ledgerapp.New(ledgerpg.New(db))
	sleeves := portfolioapp.NewRegistry(portfoliopg.New(db), f.books)
	noErr(t, "the default sleeves", sleeves.EnsureDefaults(t.Context()))
	place := func(id portfolio.SleeveID, kind portfolio.KindKey, role portfolio.Role, accounts ...ledger.AccountID) {
		noErr(t, "a sleeve", sleeves.SaveSleeve(t.Context(), portfolio.Sleeve{ID: id, Name: string(id), Kind: kind, Role: role}))
		for _, a := range accounts {
			noErr(t, "an account", f.books.SaveAccount(t.Context(), ledger.Account{ID: a, Institution: "simulated", Name: string(a)}))
			noErr(t, "placing it", sleeves.PlaceAccount(t.Context(), a, id))
		}
	}
	place("sleeve-1", portfolio.KindAgentPool, portfolio.RoleOffensive, manualAccount, gatewayAccount)
	place("sleeve-2", portfolio.KindCore, portfolio.RoleDefensive, "account-core")
	f.cash = f.cashOver(t, tradingConnections{{account: gatewayAccount}})
	f.sources.real = f.cash
	return f
}

// cashOver is what the core tells of the accounts with these trading connections.
func (f *cashFixture) cashOver(t *testing.T, connections tradingConnections) *testCash {
	t.Helper()
	db := joined(f.pool)
	return &testCash{newAccountsCash(f.books, executionpg.New(db), fiefspg.New(db), portfoliopg.New(db), connections,
		func() kernel.Date { return f.date(t, 0) })}
}

// date is the fixture's day and so many after.
func (f *cashFixture) date(t *testing.T, after int) kernel.Date {
	t.Helper()
	at := f.at
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	noErr(t, "the day", err)
	return d.AddDays(after)
}

// header is one of a transaction so many days after the fixture's.
func (f *cashFixture) header(t *testing.T, account ledger.AccountID, id string, after int) ledger.TransactionHeader {
	t.Helper()
	return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "test-" + string(account), ExternalID: id}, Account: account, Date: f.date(t, after)}
}

// opens seeds the account with cash and units it had before anybody traded there.
func (f *cashFixture) opens(t *testing.T, account ledger.AccountID, cash string, units int64) {
	t.Helper()
	opening, err := ledger.NewOpeningCash(f.header(t, account, ledger.OpeningCashID(zloty(t, cash).Currency(), f.date(t, -9)), -9), zloty(t, cash))
	noErr(t, "opening cash", err)
	txs := []ledger.Transaction{opening}
	if units > 0 {
		lot, lotErr := ledger.NewOpeningLot(f.header(t, account, "lot", -9), f.in, quantity(units), zloty(t, "300"), f.date(t, -30))
		noErr(t, "an opening lot", lotErr)
		txs = append(txs, lot)
	}
	_, err = f.books.Seed(t.Context(), txs, nil)
	noErr(t, "seeding", err)
}

// adds stores a transaction in the ledger.
func (f *cashFixture) adds(t *testing.T, tx ledger.Transaction, err error) { //nolint:gocritic // it takes what a constructor returns
	t.Helper()
	noErr(t, "a transaction", err)
	_, err = f.books.Import(t.Context(), []ledger.Transaction{tx}, nil)
	noErr(t, "importing it", err)
}

// wantCash checks the account's cash and the sleeve's.
func (f *cashFixture) wantCash(t *testing.T, account ledger.AccountID, cash, sleeve string) {
	t.Helper()
	pln := zloty(t, "1").Currency()
	if got, err := f.cash.AccountCash(t.Context(), account, pln); err != nil || !got.Equal(zloty(t, cash)) {
		t.Errorf("the cash of %s is %v, %v, want %s", account, got, err, cash)
	}
	if got, err := f.cash.SleeveCash(t.Context(), "sleeve-1", pln); err != nil || !got.Equal(zloty(t, sleeve)) {
		t.Errorf("the sleeve's cash is %v, %v, want %s", got, err, sleeve)
	}
}

// TestCashOfAnAccountWithAnOpeningBalance has a fief trade on an account that had cash before
// and got a deposit since: the broker's figures match the ledger's with the booked fills, and
// a sleeve's cash counts what its fief spent on holdings and lacks what it lost (D-238, D-280).
func TestCashOfAnAccountWithAnOpeningBalance(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, gatewayAccount, "40000", 0)
	f.opens(t, manualAccount, "2000", 7)
	deposit, err := ledger.NewDeposit(f.header(t, gatewayAccount, "in", -1), zloty(t, "60000"))
	f.adds(t, deposit, err)
	later, err := ledger.NewDeposit(f.header(t, gatewayAccount, "tomorrow", 1), zloty(t, "5"))
	f.adds(t, later, err)
	bought, err := ledger.NewBuy(f.header(t, manualAccount, "buy", -1), f.in, quantity(5), zloty(t, "499"), zloty(t, "1"))
	f.adds(t, bought, err)
	f.trading(t, "fief-1")
	f.wantCash(t, manualAccount, "1500", "101500")

	f.routed(t, "fief-1", "buy", execution.SideBuy, 10)
	f.run(t)
	f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy")), 10)
	f.run(t)
	f.wantCash(t, gatewayAccount, "98999", "101499") // the fee is gone
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	if err != nil || len(c.Findings) != 0 {
		t.Errorf("the comparison finds %v, %v; want nothing", c.Findings, err)
	}
	f.clock.pass(past)
	f.routed(t, "fief-1", "sell", execution.SideSell, 10)
	f.run(t)
	f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "sell")), 10)
	f.run(t)
	f.wantCash(t, gatewayAccount, "99998", "101498") // the two fees are gone

	accounts, err := f.cash.SleeveAccounts(t.Context(), "sleeve-1")
	noErr(t, "the sleeve's accounts", err)
	want := []fiefs.SleeveAccount{{ID: gatewayAccount, Connection: fiefs.ConnectionTrading}, {ID: manualAccount, Connection: fiefs.ConnectionNone}}
	if diff := cmp.Diff(want, accounts); diff != "" {
		t.Errorf("the sleeve's accounts (-want +got):\n%s", diff)
	}
	for _, sleeve := range []fiefsapp.SleeveID{"sleeve-2", "sleeve-9"} {
		if got, noneErr := f.cash.SleeveAccounts(t.Context(), sleeve); noneErr != nil || len(got) != 0 {
			t.Errorf("accounts of %s: %v, %v; want none", sleeve, got, noneErr)
		}
	}
	has, err := f.cash.BesidesFills(t.Context(), manualAccount)
	if err != nil || !has.Units[f.in].Equal(quantity(12)) {
		t.Errorf("the manual account has %v, %v; want 12 units", has.Units, err)
	}
}

// TestLeaseAboveTheRealCashIsRefused approves a lease that the sleeve's cash and the account's
// allow, and one that neither does.
func TestLeaseAboveTheRealCashIsRefused(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, gatewayAccount, "6000", 0)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.propose(t, "fief-2", "1001")
	if err := f.fiefs.ApproveWithRules(t.Context(), "fief-2", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("a lease above the cash: %v, want ErrSleeveCash", err)
	}
}

// TestCashThatCantBeTold has the ledger of an account with a trading connection get a trade,
// which may be a fill booked under another ID, and an account with booked fills lose its connection.
func TestCashThatCantBeTold(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, gatewayAccount, "100000", 0)
	f.trading(t, "fief-1")
	f.routed(t, "fief-1", "buy", execution.SideBuy, 10)
	f.run(t)
	f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy")), 10)
	f.run(t)
	alone := f.cashOver(t, nil)
	if _, err := alone.AccountCash(t.Context(), gatewayAccount, zloty(t, "1").Currency()); !errors.Is(err, executionapp.ErrFillsUnconnected) {
		t.Errorf("without its connection: %v, want ErrFillsUnconnected", err)
	}
	bought, err := ledger.NewBuy(f.header(t, gatewayAccount, "buy", 0), f.in, quantity(10), zloty(t, "1000"), zloty(t, "1"))
	f.adds(t, bought, err)
	if _, err := f.cash.SleeveCash(t.Context(), "sleeve-1", zloty(t, "1").Currency()); !errors.Is(err, execution.ErrTradeNotBooked) {
		t.Errorf("with a trade in the ledger: %v, want execution.ErrTradeNotBooked", err)
	}
	if c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount); err == nil || c.Failed != executionapp.FailedLedger {
		t.Errorf("comparing it: failed %q with %v, want the ledger's side to fail", c.Failed, err)
	}
}

// TestCashAfterAnOrderPlacedByHand has the import bring what the owner bought for a fief on the
// account without a trading connection: the purchase counts once, by the ledger alone, and the
// sleeve's cash stays known.
func TestCashAfterAnOrderPlacedByHand(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, manualAccount, "10000", 0)
	f.open(t, "fief-1", "5000", fiefs.ModeManual)
	by := &handFixture{ledgerFixture: f.ledgerFixture, imports: f.books}
	by.hand = by.newHand()
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	by.mark(t, "buy-1")
	by.bought(t, "7", 2, 10, "1000")
	by.match(t)
	by.want(t, "buy-1", "routed committed 10 at 100 fee 1")
	f.wantCash(t, manualAccount, "8999", "9999")
}
