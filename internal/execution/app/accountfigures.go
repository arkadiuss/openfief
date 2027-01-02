package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrFillsUnconnected reports fills a broker reported on an account that has no trading
// connection any more, so that nothing says which of them its ledger has too.
var ErrFillsUnconnected = errors.New("the account has booked fills and no trading connection")

// AccountTransactions reads the current transactions of an account. The ledger keeps them.
type AccountTransactions interface {
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
}

// BookedFills reads what the fills changed that a broker reported on an account, which those of
// orders placed by hand are no part of, added up and one by one.
type BookedFills interface {
	BookedFills(ctx context.Context, account ledger.AccountID) ([]execution.BookedFill, error)
	Traded(ctx context.Context, account ledger.AccountID) (Traded, error)
}

// AccountFigures tell what the accounts have, from their ledger and the fills that are booked
// (D-238, D-280, D-285). Everything they read joins the transaction they are asked in, and
// they make no network call.
type AccountFigures struct {
	ledger AccountTransactions
	fills  BookedFills
	// trading returns every account with a trading connection. It reads no database.
	trading func() []ledger.AccountID
	// today is the date of a question, in the install's time zone.
	today func() kernel.Date
}

var _ AccountLedger = (*AccountFigures)(nil)

// NewAccountFigures returns the figures of the accounts over their ledger and the booked
// fills, with those of trading having a trading connection and today the date.
func NewAccountFigures(of AccountTransactions, fills BookedFills, trading func() []ledger.AccountID, today func() kernel.Date) *AccountFigures {
	return &AccountFigures{ledger: of, fills: fills, trading: trading, today: today}
}

// AccountCash returns the account's cash in c. On an account with a trading connection it is
// what the ledger has besides fills and what the booked ones changed. On another the owner
// trades by hand and the ledger alone has the cash.
func (a *AccountFigures) AccountCash(ctx context.Context, account ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	has, err := a.Held(ctx, account)
	if err != nil {
		return kernel.Money{}, err
	}
	return kernel.NewMoney(has[c], c), nil
}

// BesidesFills returns the cash and units the account's ledger has today besides the booked
// fills. It fails while a trade there can't be told from them (execution.BesidesFills).
func (a *AccountFigures) BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error) {
	has, _, err := a.besides(ctx, account)
	return has, err
}

// Held returns the account's cash in every currency, as AccountCash has it.
func (a *AccountFigures) Held(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Decimal, error) {
	if !a.connected(account) {
		traded, err := a.fills.Traded(ctx, account)
		if err != nil {
			return nil, fmt.Errorf("reading the booked fills: %w", err)
		}
		if traded.Fills > 0 {
			return nil, ErrFillsUnconnected
		}
	}
	has, fills, err := a.besides(ctx, account)
	if err != nil {
		return nil, err
	}
	for i := range fills {
		has.Add(&fills[i].Changed)
	}
	return has.Cash, nil
}

// connected says whether the account has a trading connection.
func (a *AccountFigures) connected(account ledger.AccountID) bool {
	return slices.Contains(a.trading(), account)
}

// besides returns what the account's ledger has until today besides the booked fills, and
// these, of one moment. There are none to tell apart on an account without a trading
// connection. Both are read in the caller's transaction, and the ledger first: a fill in it
// is booked by then, or it is refused.
func (a *AccountFigures) besides(ctx context.Context, account ledger.AccountID) (execution.Amounts, []execution.BookedFill, error) {
	txs, err := a.ledger.CurrentTransactions(ctx, account)
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("reading the account's ledger: %w", err)
	}
	if !a.connected(account) {
		return a.posted(txs), nil, nil
	}
	fills, err := a.fills.BookedFills(ctx, account)
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("reading the booked fills: %w", err)
	}
	has, err := execution.BesidesFills(txs, fills, a.today())
	if err != nil {
		return execution.Amounts{}, nil, fmt.Errorf("telling the ledger's trades from the booked fills: %w", err)
	}
	return has, fills, nil
}

// posted adds up the transactions until today.
func (a *AccountFigures) posted(txs []ledger.Transaction) execution.Amounts {
	var out execution.Amounts
	today := a.today()
	for i := range txs {
		if !txs[i].Date.After(today) {
			out.Add(execution.PostedTo(&txs[i]))
		}
	}
	return out
}
