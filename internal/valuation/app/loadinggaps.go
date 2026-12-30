package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// LoadingStore is what LoadingGaps reads and enqueues.
type LoadingStore interface {
	SourceOf(ctx context.Context, series valuation.Series) (valuation.SeriesSource, bool, error)
	Statuses(ctx context.Context) ([]ValuationStatus, error)
	Enqueue(ctx context.Context, revals []valuation.Revaluation) error
}

// LoadingGaps ends the gap items that say data is still loading once it
// isn't. A source stops catching up in ways that revalue nothing: its syncs
// fail, its last one brings nothing new, it is uninstalled or takes too long.
// So Check, run every minute or so, has the account revalued then, which
// changes the item to the gap or clears it (raiseGaps).
type LoadingGaps struct {
	items    AttentionRaiser
	store    LoadingStore
	catchUps CatchUps
	today    func() kernel.Date
}

// NewLoadingGaps returns the check over its ports.
func NewLoadingGaps(items AttentionRaiser, store LoadingStore, c CatchUps, today func() kernel.Date) *LoadingGaps {
	return &LoadingGaps{items: items, store: store, catchUps: c, today: today}
}

// Check has every account revalued on today that has an item saying its data
// is still loading, though the item's source is no longer catching up, unless
// a revaluation of it is pending or running. A failure of one item doesn't
// stop the others.
func (g *LoadingGaps) Check(ctx context.Context) error {
	items, err := g.items.Standing(ctx, GapKind)
	if err != nil {
		return fmt.Errorf("loading the gap items: %w", err)
	}
	var revals []valuation.Revaluation
	var errs []error
	for _, it := range items {
		if !it.Loading {
			continue
		}
		account, series := gapOfSubject(it.Subject)
		loading, err := g.loading(ctx, series)
		if err != nil {
			errs = append(errs, err)
		} else if !loading {
			revals = append(revals, valuation.Revaluation{Account: account, From: g.today()})
		}
	}
	return errors.Join(append(errs, g.revalue(ctx, revals))...)
}

// revalue enqueues those of revals whose account has no revaluation pending
// or running.
func (g *LoadingGaps) revalue(ctx context.Context, revals []valuation.Revaluation) error {
	if len(revals) == 0 {
		return nil
	}
	statuses, err := g.store.Statuses(ctx)
	if err != nil {
		return fmt.Errorf("loading valuation statuses: %w", err)
	}
	revals = slices.DeleteFunc(revals, func(r valuation.Revaluation) bool {
		return slices.ContainsFunc(statuses, func(s ValuationStatus) bool { return s.Account == r.Account && (s.Pending || s.Running) })
	})
	if len(revals) == 0 {
		return nil
	}
	if err := g.store.Enqueue(ctx, revals); err != nil {
		return fmt.Errorf("enqueueing revaluations after a source stopped catching up: %w", err)
	}
	return nil
}

// loading reports whether the source of series is catching up; a series
// without a source has none that is.
func (g *LoadingGaps) loading(ctx context.Context, series valuation.Series) (bool, error) {
	src, ok, err := g.store.SourceOf(ctx, series)
	if err != nil {
		return false, fmt.Errorf("loading the source of %s: %w", series, err)
	}
	if !ok {
		return false, nil
	}
	loading, err := g.catchUps.CatchingUp(ctx, src.Source)
	if err != nil {
		return false, fmt.Errorf("whether the source of %s is catching up: %w", series, err)
	}
	return loading, nil
}

// gapOfSubject reads the account and the series of a gap item's subject
// (gapSubject). A kind it doesn't know gives a series that has no source.
func gapOfSubject(subject string) (ledger.AccountID, valuation.Series) {
	account, series, _ := strings.Cut(subject, "/")
	kind, key, _ := strings.Cut(series, "/")
	for _, k := range []valuation.MarketDataKind{valuation.KindPrices, valuation.KindFXRates, valuation.KindIndexReadings} {
		if k.String() == kind {
			return ledger.AccountID(account), valuation.Series{Kind: k, Key: key}
		}
	}
	return ledger.AccountID(account), valuation.Series{Key: key}
}
