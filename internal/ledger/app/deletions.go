package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// DeletionStore deletes accounts (D-120). Deleting one that isn't stored
// changes nothing.
type DeletionStore interface {
	// DeleteAccount deletes account id unless it has a current transaction,
	// which fails with a *ledger.AccountInUseError. The log keeps its
	// history (D-18): then it is a removed account, which Account and
	// Accounts no longer return and nothing can be written into. A
	// transaction another import books meanwhile is either counted or
	// refused, never lost or hidden.
	DeleteAccount(ctx context.Context, id ledger.AccountID) error
	// RemovedAccounts returns the IDs of the removed accounts, in ID order.
	RemovedAccounts(ctx context.Context) ([]ledger.AccountID, error)
	// HoldAccount keeps account id from being deleted until the database
	// transaction of ctx or of a Store that InTx passed in ends. It fails
	// with an error wrapping ErrNotFound for an account that is not stored.
	HoldAccount(ctx context.Context, id ledger.AccountID) error
	// HasTransactionsFrom reports whether any version of a transaction in
	// account has a key source starting with prefix; an empty prefix asks
	// for any transaction.
	HasTransactionsFrom(ctx context.Context, account ledger.AccountID, prefix string) (bool, error)
}

// DeleteAccount deletes account id when it has no current transaction
// (D-120, ledger.DecideRemoval); one that has any stays, with a
// *ledger.AccountInUseError. What the log holds of it stays there (D-18).
// Deleting an account not stored changes nothing.
func (l *Ledger) DeleteAccount(ctx context.Context, id ledger.AccountID) error {
	if err := l.store.DeleteAccount(ctx, id); err != nil {
		return fmt.Errorf("deleting account %s: %w", id, err)
	}
	return nil
}

// NewAccountID returns the ID of a new account whose name makes the ID
// named (ledger.NewAccountID): one no removed account had, so that nothing
// of a removed account shows in it.
func (l *Ledger) NewAccountID(ctx context.Context, named ledger.AccountID) (ledger.AccountID, error) {
	removed, err := l.store.RemovedAccounts(ctx)
	if err != nil {
		return "", fmt.Errorf("naming a new account: %w", err)
	}
	return ledger.NewAccountID(named, removed), nil
}

// HoldAccount keeps the stored account id from being deleted until the
// database transaction ctx carries ends, for what another context writes
// about it in that transaction, such as a connector binding. It fails with
// an error wrapping ErrUnknownAccount for an account that is not stored.
func (l *Ledger) HoldAccount(ctx context.Context, id ledger.AccountID) error {
	err := l.store.HoldAccount(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%w: %s", ErrUnknownAccount, id)
	}
	if err != nil {
		return fmt.Errorf("holding account %s: %w", id, err)
	}
	return nil
}

// HasTransactionsFrom reports whether account holds any transaction, of any
// version, whose key source starts with prefix, such as a connector
// instance's scoped sources; an empty prefix asks for any.
func (l *Ledger) HasTransactionsFrom(ctx context.Context, account ledger.AccountID, prefix string) (bool, error) {
	has, err := l.store.HasTransactionsFrom(ctx, account, prefix)
	if err != nil {
		return false, fmt.Errorf("transactions of %s: %w", account, err)
	}
	return has, nil
}
