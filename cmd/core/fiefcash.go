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

// errFillsUnconnected reports fills a broker reported on an account that has no trading
// connection any more, so that nothing says which of them its ledger has too.
var errFillsUnconnected = errors.New("the account has booked fills and no trading connection")

// accountTransactions reads the current transactions of an account: *ledgerapp.Ledger.
type accountTransactions interface {
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
}

// bookedFills reads what the fills changed that a broker reported on an account, which those of
// orders placed by hand are no part of, added up and one by one: *executionpg.Store.
type bookedFills interface {
	BookedFills(ctx context.Context, account ledger.AccountID) ([]execution.BookedFill, error)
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

// BesidesFills returns the cash and units the account's ledger has today besides the booked
// fills. It fails while a trade there can't be told from them (execution.BesidesFills).
func (f *fiefCash) BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	has, _, err := f.besides(ctx, account)
	return has, err
}

// held returns the account's cash in every currency, as AccountCash has it.
func (f *fiefCash) held(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Decimal, error) {
	if !f.connections.has(account) {
		traded, err := f.fills.Traded(ctx, account)
		if err != nil {
			return nil, fmt.Errorf("reading the booked fills: %w", err)
		}
		if traded.Fills > 0 {
			return nil, errFillsUnconnected
		}
	}
	has, fills, err := f.besides(ctx, account)
	if err != nil {
		return nil, err
	}
	for i := range fills {
		has.Add(&fills[i].Changed)
	}
	return has.Cash, nil
}

// besides returns what the account's ledger has until today besides the booked fills, and
// these, of one moment. There are none to tell apart on an account without a trading
// connection. The ledger is read first: a fill in it is booked by then, or it is refused.
func (f *fiefCash) besides(ctx context.Context, account ledger.AccountID) (execution.Amounts, []execution.BookedFill, error) {
	txs, err := f.ledger.CurrentTransactions(ctx, account)
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("reading the account's ledger: %w", err)
	}
	if !f.connections.has(account) {
		return f.posted(txs), nil, nil
	}
	fills, err := f.fills.BookedFills(ctx, account)
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("reading the booked fills: %w", err)
	}
	has, err := execution.BesidesFills(txs, fills, f.today())
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("telling the ledger's trades from the booked fills: %w", err)
	}
	return has, fills, nil
}

// posted adds up the transactions until today.
func (f *fiefCash) posted(txs []ledger.Transaction) execution.Amounts {
	var out execution.Amounts
	today := f.today()
	for i := range txs {
		if !txs[i].Date.After(today) {
			out.Add(execution.PostedTo(&txs[i]))
		}
	}
	return out
}
