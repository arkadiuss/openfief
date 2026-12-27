package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/portfolio"
)

var (
	// errTradesInLedger reports an account with a trading connection whose ledger has
	// trades, which may be fills the gateway booked as well: counting both would show cash
	// and units twice. Once an import brings an account's fills, those that are booked have
	// to be left out by their execution IDs instead.
	errTradesInLedger = errors.New("the ledger of an account with a trading connection has trades, which may be fills booked already")
	// errFillsUnconnected reports fills a broker reported on an account that has no trading
	// connection any more, so that nothing says which of them its ledger has too.
	errFillsUnconnected = errors.New("the account has booked fills and no trading connection")
)

// accountTransactions reads the current transactions of an account: *ledgerapp.Ledger.
type accountTransactions interface {
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
}

// bookedFills reads what the fills changed that a broker reported on an account, which those of
// orders placed by hand are no part of: *executionpg.Store.
type bookedFills interface {
	Traded(ctx context.Context, account ledger.AccountID) (executionapp.Traded, error)
}

// spentOnHoldings adds up what the holdings of a sleeve's fiefs cost: *fiefspg.Store.
type spentOnHoldings interface {
	Cost(ctx context.Context, sleeve fiefsapp.SleeveID, accounts []ledger.AccountID, c kernel.Currency) (kernel.Money, error)
}

// sleeveRegistry reads the sleeves and the accounts in them: *portfoliopg.Store.
type sleeveRegistry interface {
	Sleeves(ctx context.Context) ([]portfolio.Sleeve, error)
	AccountSleeves(ctx context.Context) (map[ledger.AccountID]portfolio.SleeveID, error)
}

// fiefCash tells the fiefs and the gateway what the accounts have, from the portfolio's
// records and the fills that are booked (D-238, D-280, D-285). Everything it reads joins the
// transaction it is asked in, and it makes no network call.
type fiefCash struct {
	ledger      accountTransactions
	fills       bookedFills
	spent       spentOnHoldings
	sleeves     sleeveRegistry
	connections tradingConnections
	// today is the date of a question, in the install's time zone.
	today func() kernel.Date
}

var (
	_ fiefsapp.SleeveCash        = (*fiefCash)(nil)
	_ fiefsapp.Accounts          = (*fiefCash)(nil)
	_ executionapp.AccountLedger = (*fiefCash)(nil)
)

// SleeveAccounts returns the accounts of the sleeve, in ID order, when its role is
// offensive, and none otherwise.
func (f *fiefCash) SleeveAccounts(ctx context.Context, sleeve fiefsapp.SleeveID) ([]fiefs.SleeveAccount, error) {
	sleeves, err := f.sleeves.Sleeves(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the sleeves: %w", err)
	}
	if !slices.ContainsFunc(sleeves, func(s portfolio.Sleeve) bool {
		return string(s.ID) == string(sleeve) && s.Role == portfolio.RoleOffensive
	}) {
		return nil, nil
	}
	in, err := f.sleeves.AccountSleeves(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the sleeve's accounts: %w", err)
	}
	var out []fiefs.SleeveAccount
	for account, s := range in {
		if string(s) != string(sleeve) {
			continue
		}
		a := fiefs.SleeveAccount{ID: account, Connection: fiefs.ConnectionNone}
		if f.connections.has(account) {
			a.Connection = fiefs.ConnectionTrading
		}
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b fiefs.SleeveAccount) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

// AccountCash returns the account's cash in c. On an account with a trading connection it is
// what the ledger has besides fills and what the booked ones changed. On another the owner
// trades by hand and the ledger alone has the cash.
func (f *fiefCash) AccountCash(ctx context.Context, account ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	has, err := f.held(ctx, account)
	if err != nil {
		return kernel.Money{}, err
	}
	return kernel.NewMoney(has[c], c), nil
}

// SleeveCash returns the cash of the sleeve's accounts with what their fiefs spent on the
// holdings they have.
func (f *fiefCash) SleeveCash(ctx context.Context, sleeve fiefsapp.SleeveID, c kernel.Currency) (kernel.Money, error) {
	accounts, err := f.SleeveAccounts(ctx, sleeve)
	if err != nil {
		return kernel.Money{}, err
	}
	ids := make([]ledger.AccountID, len(accounts))
	total := kernel.Decimal{}
	for i, a := range accounts {
		cash, cashErr := f.AccountCash(ctx, a.ID, c)
		if cashErr != nil {
			return kernel.Money{}, fmt.Errorf("the cash of account %s: %w", a.ID, cashErr)
		}
		ids[i], total = a.ID, total.Add(cash.Amount())
	}
	spent, err := f.spent.Cost(ctx, sleeve, ids, c)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("what the fiefs spent: %w", err)
	}
	return kernel.NewMoney(total.Add(spent.Amount()), c), nil
}

// BesidesFills returns the cash and units the account's ledger has today: what it opened with
// and everything since but trades. It fails with errTradesInLedger when there is a trade.
func (f *fiefCash) BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	return f.booked(ctx, account)
}

// held returns the account's cash in every currency, as AccountCash has it.
func (f *fiefCash) held(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Decimal, error) {
	traded, err := f.fills.Traded(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading the booked fills: %w", err)
	}
	if !f.connections.has(account) && traded.Fills > 0 {
		return nil, errFillsUnconnected
	}
	has, err := f.booked(ctx, account)
	if err != nil {
		return nil, err
	}
	has.Add(&traded.Amounts)
	return has.Cash, nil
}

// booked adds up the account's ledger until today, which has no trades if the account has a
// trading connection.
func (f *fiefCash) booked(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	txs, err := f.ledger.CurrentTransactions(ctx, account)
	if err != nil {
		return execution.Amounts{}, fmt.Errorf("reading the account's ledger: %w", err)
	}
	var (
		out       execution.Amounts
		today     = f.today()
		connected = f.connections.has(account)
	)
	for i := range txs {
		t := &txs[i]
		if connected && (t.Kind == ledger.KindBuy || t.Kind == ledger.KindSell) {
			return execution.Amounts{}, errTradesInLedger
		}
		if !t.Date.After(today) {
			out.Add(postedTo(t))
		}
	}
	return out, nil
}

// postedTo returns what the transaction changes in the account's cash and units.
func postedTo(t *ledger.Transaction) *execution.Amounts {
	out := execution.Amounts{Units: map[ledger.Instrument]kernel.Quantity{}, Cash: map[kernel.Currency]kernel.Decimal{}}
	for i := range t.Postings {
		p := &t.Postings[i]
		switch p.Book.Kind { //nolint:exhaustive // the other books are no part of what an account has
		case ledger.BookCash:
			out.Cash[p.Book.Currency] = out.Cash[p.Book.Currency].Add(p.Amount.Amount())
		case ledger.BookHolding:
			out.Units[p.Book.Instrument] = out.Units[p.Book.Instrument].Add(p.Quantity)
		}
	}
	return &out
}
