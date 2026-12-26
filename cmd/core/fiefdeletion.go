package main

import (
	"context"
	"fmt"

	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// fiefAccounts says which accounts approved fiefs named; *fiefs/postgres.Store implements
// it.
type fiefAccounts interface {
	// LockAccount holds the account against an approval of a fief on it until the
	// transaction ends.
	LockAccount(ctx context.Context, account ledger.AccountID) error
	EverApprovedOn(ctx context.Context, account ledger.AccountID) (bool, error)
}

// unlessFiefs deletes accounts as AccountDeletions does, but none that an approved fief
// ever named: an account may be made again with the same ID, and whoever may see that one
// would then see the old fief's figures, and its thesis with a thesis grant.
type unlessFiefs struct {
	ingestapp.AccountDeletions

	fiefs fiefAccounts
}

// DeleteAccount implements ingestapp.AccountDeletions. In the transaction of the change
// no fief is approved on the account between the question and the deletion.
func (d unlessFiefs) DeleteAccount(ctx context.Context, id ledger.AccountID) error {
	if err := d.fiefs.LockAccount(ctx, id); err != nil {
		return fmt.Errorf("deleting an account: %w", err)
	}
	ever, err := d.fiefs.EverApprovedOn(ctx, id)
	if err != nil {
		return fmt.Errorf("deleting an account: %w", err)
	}
	if ever {
		return ingestapp.ErrAccountHadFief
	}
	return d.AccountDeletions.DeleteAccount(ctx, id) //nolint:wrapcheck // the ledger says why not
}
