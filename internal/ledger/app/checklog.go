package app

import (
	"context"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// CheckLog checks the whole transaction log, every stored version of every
// account's transactions, current or superseded (ledger.CheckLog, D-19,
// D-200 criterion 2). It reads each stored account's log; a version a
// correction moved between two accounts is in both logs and counts once. The
// history of the removed accounts (D-120) is checked too, and counted apart
// (ledger.LogCheck.SetApart).
func (l *Ledger) CheckLog(ctx context.Context) (ledger.LogCheck, error) {
	accounts, err := l.store.Accounts(ctx)
	if err != nil {
		return ledger.LogCheck{}, fmt.Errorf("loading accounts: %w", err)
	}
	removed, err := l.store.RemovedAccounts(ctx)
	if err != nil {
		return ledger.LogCheck{}, fmt.Errorf("loading accounts: %w", err)
	}
	ids := slices.Clone(removed)
	for i := range accounts {
		ids = append(ids, accounts[i].ID)
	}
	var all []ledger.VersionedTransaction
	for _, id := range ids {
		log, err := l.store.Log(ctx, id)
		if err != nil {
			return ledger.LogCheck{}, fmt.Errorf("loading the log of %s: %w", id, err)
		}
		all = append(all, log...)
	}
	check := ledger.CheckLog(all)
	check.SetApart(removed)
	return check, nil
}
