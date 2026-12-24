package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// FiefAccounts tells which account a fief names, as the fiefs' store has it.
type FiefAccounts interface {
	// Account returns the account, empty for a fief that names none yet.
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, error)
}

// StoredAccounts are the gateway's Accounts, by the account stored with each fief, which
// the owner signed (D-285).
type StoredAccounts struct {
	fiefs   FiefAccounts
	trading func() []ledger.AccountID
}

// NewStoredAccounts returns the accounts of the fiefs, of which those trading returns
// have a trading connection. trading reads no database (Accounts.Trading).
func NewStoredAccounts(of FiefAccounts, trading func() []ledger.AccountID) (*StoredAccounts, error) {
	if of == nil || trading == nil {
		return nil, errNoAccounts
	}
	return &StoredAccounts{fiefs: of, trading: trading}, nil
}

// errNoAccounts reports accounts without a source.
var errNoAccounts = errors.New("the gateway's accounts need the fiefs and the trading connections")

// Account returns the account the fief names. It fails with ErrNoConnection when that has
// no trading connection, and for a fief that names none yet, which trades nowhere.
func (a *StoredAccounts) Account(ctx context.Context, fief fiefs.ID) (ledger.AccountID, error) {
	account, err := a.fiefs.Account(ctx, fief)
	if err != nil {
		return "", fmt.Errorf("reading the fief's account: %w", err)
	}
	if account == "" || !slices.Contains(a.trading(), account) {
		return "", ErrNoConnection
	}
	return account, nil
}

// Trading returns every account with a trading connection.
func (a *StoredAccounts) Trading() []ledger.AccountID { return a.trading() }
