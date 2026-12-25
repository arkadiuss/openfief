package app

import (
	"context"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// LatestRecord returns the day of account's latest transaction or balance assertion, zero when
// it has none: how far what was imported for it goes.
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
		see(txs[i].Date)
	}
	for i := range checks {
		see(checks[i].Assertion.Date)
	}
	return latest, nil
}
