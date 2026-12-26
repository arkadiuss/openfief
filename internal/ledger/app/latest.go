package app

import (
	"context"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// LatestRecord returns the day of account's latest transaction or balance assertion that an import
// brought, zero when it has none: how far its imports go. What the owner entered, such as a cash
// checkpoint, says nothing of that.
func (l *Ledger) LatestRecord(ctx context.Context, account ledger.AccountID) (kernel.Date, error) {
	txs, err := l.CurrentTransactions(ctx, account)
	if err != nil {
		return kernel.Date{}, err
	}
	checks, err := l.AssertionChecks(ctx, account)
	if err != nil {
		return kernel.Date{}, err
	}
	var latest kernel.Date
	see := func(d kernel.Date) {
		if latest.IsZero() || d.After(latest) {
			latest = d
		}
	}
	for i := range txs {
		if !txs[i].Key.EnteredByOwner() {
			see(txs[i].Date)
		}
	}
	for i := range checks {
		if a := &checks[i].Assertion; !a.Entered {
			see(a.Date)
		}
	}
	return latest, nil
}
