package app

import (
	"context"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// AttentionRaiser raises and clears attention items for the owner (D-130),
// the shape of the attention store's port, such as a gap in a series'
// market data (raiseGaps). Both are idempotent: raising an item that is
// open, or clearing one that isn't, changes nothing.
type AttentionRaiser interface {
	Raise(ctx context.Context, kind, subject, detail string) error
	// RaiseLoading raises an item about data that is still loading, which
	// clears by itself. It is the same item as Raise's of the kind and subject.
	RaiseLoading(ctx context.Context, kind, subject, detail string) error
	Clear(ctx context.Context, kind, subject string) error
	// Standing returns the open and acknowledged items of kind.
	Standing(ctx context.Context, kind string) ([]StandingItem, error)
}

// StandingItem is an open or acknowledged attention item: its subject and
// whether it says that its data is still loading.
type StandingItem struct {
	Subject string
	Loading bool
}

// CatchUps tells which sources are still delivering the history they
// already hold, such as a new instance that loads its index readings over
// several syncs. The ingest context's sync state answers it.
type CatchUps interface {
	CatchingUp(ctx context.Context, source string) (bool, error)
}

// WithCatchUps makes r say of a gap whose source c says is catching up that
// its data is still loading, and returns r. Without it, no source is.
func (r *Revaluer) WithCatchUps(c CatchUps) *Revaluer {
	r.catchUps = c
	return r
}

// WithAttention makes r raise and clear the attention items its
// revaluations find through a, and returns r.
func (r *Revaluer) WithAttention(a AttentionRaiser) *Revaluer {
	r.attention = a
	return r
}

// raiseGaps raises an attention item for each series a holding of account
// needs on today, the last day valued, whose source has had no value for
// longer than its kind's gap threshold, and clears the account's other
// gap items, so an item resolves when values resume or
// no holding needs the series any more (D-94, D-130). While the source is
// catching up, the item says that its data is still loading (WithCatchUps),
// and changes once that ends with the gap still there. Its subject names
// the account, so one account's revaluation never clears another's item.
func (r *Revaluer) raiseGaps(ctx context.Context, in *inputCache, account ledger.AccountID, rows []valuation.HoldingValuation, today kernel.Date) error {
	if r.attention == nil {
		return nil
	}
	gaps, err := r.gaps(ctx, in, NeededSeries(rows, today, in.reporting, in.indexation), today)
	if err != nil {
		return err
	}
	gapped := map[string]bool{}
	for i := range gaps {
		g := &gaps[i]
		subject := gapSubject(string(account), g.Series)
		gapped[subject] = true
		raise := r.attention.Raise
		if g.Loading {
			raise = r.attention.RaiseLoading
		}
		if err := raise(ctx, GapKind, subject, g.Detail()); err != nil {
			return fmt.Errorf("raising an attention item for %s: %w", g.Series, err)
		}
	}
	return r.clearGaps(ctx, account, gapped)
}

// clearGaps clears account's standing gap items but those whose subject is in
// gapped, also of a series no revaluation reads any more, such as that of
// lots all deleted.
func (r *Revaluer) clearGaps(ctx context.Context, account ledger.AccountID, gapped map[string]bool) error {
	standing, err := r.attention.Standing(ctx, GapKind)
	if err != nil {
		return fmt.Errorf("loading the gap items: %w", err)
	}
	for _, it := range standing {
		of, series := gapOfSubject(it.Subject)
		if of != account || gapped[it.Subject] {
			continue
		}
		if err := r.attention.Clear(ctx, GapKind, it.Subject); err != nil {
			return fmt.Errorf("clearing the attention item for %s: %w", series, err)
		}
	}
	return nil
}

// gaps returns the gaps of needed on today: each series whose source's
// latest value the revaluation loaded is older than its kind's threshold.
// A series with no source yet, because no source has a value of it, has no
// gap: its holdings are stored with the missing input.
func (r *Revaluer) gaps(ctx context.Context, in *inputCache, needed []valuation.Series, today kernel.Date) ([]valuation.SeriesGap, error) {
	thresholds, err := r.store.GapThresholds(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading gap thresholds: %w", err)
	}
	var out []valuation.SeriesGap
	for _, series := range needed {
		src, ok, err := r.store.SourceOf(ctx, series)
		if err != nil {
			return nil, fmt.Errorf("loading the source of %s: %w", series, err)
		}
		if !ok {
			continue
		}
		if g, gap := valuation.GapOf(series, src.Source, latestOnOrBefore(in.dates(series), today), today, thresholds.For(series.Kind)); gap {
			out = append(out, g)
		}
	}
	return out, r.markLoading(ctx, out)
}

// markLoading marks those of gaps whose source is catching up.
func (r *Revaluer) markLoading(ctx context.Context, gaps []valuation.SeriesGap) error {
	if r.catchUps == nil {
		return nil
	}
	for i := range gaps {
		loading, err := r.catchUps.CatchingUp(ctx, gaps[i].Source)
		if err != nil {
			return fmt.Errorf("whether the source of %s is catching up: %w", gaps[i].Series, err)
		}
		gaps[i].Loading = loading
	}
	return nil
}

// NeededSeries returns the series the holdings among rows valued on day
// take their values from, in order of first need without repeats: a
// holding at market needs its instrument's prices and, unless its price is
// in reporting, the pack's currency its valuation is stored in (D-180),
// its currency's FX rates; a bond needs the period index its type
// is indexed to, which indexation returns for its ISIN (pl.Fixed for none).
// A holding with no price yet needs no FX rate, since its currency is
// unknown.
func NeededSeries(rows []valuation.HoldingValuation, day kernel.Date, reporting kernel.Currency, indexation func(ledger.ISIN) pl.Indexation) []valuation.Series {
	var out []valuation.Series
	for i := range rows {
		v := &rows[i]
		if !v.Date.Equal(day) {
			continue
		}
		for _, s := range seriesOf(v, reporting, indexation) {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// seriesOf returns the series the holding valued in v needs (NeededSeries).
func seriesOf(v *valuation.HoldingValuation, reporting kernel.Currency, indexation func(ledger.ISIN) pl.Indexation) []valuation.Series {
	switch v.Basis {
	case valuation.Market:
		out := []valuation.Series{valuation.PriceSeries(v.Instrument.String())}
		if c := v.Value.Currency(); !c.IsZero() && !c.Equal(reporting) {
			out = append(out, valuation.FXSeries(c))
		}
		return out
	case valuation.GrossAccrued:
		switch indexation(v.Instrument.ISIN) {
		case pl.Inflation:
			return []valuation.Series{valuation.IndexSeries(valuation.CPI)}
		case pl.ReferenceRate:
			return []valuation.Series{valuation.IndexSeries(valuation.ReferenceRate)}
		case pl.Fixed:
		}
	}
	return nil
}

// indexation returns the period index the bond with isin is indexed to,
// from its series terms the revaluation loaded; pl.Fixed when it has none.
func (c *inputCache) indexation(isin ledger.ISIN) pl.Indexation {
	t := c.terms[isin]
	if t == nil {
		return pl.Fixed
	}
	st, err := t.Series.Type.Structure()
	if err != nil {
		return pl.Fixed
	}
	return st.Indexation
}

// dates returns the dates of the values of series the revaluation loaded:
// a reading is dated on its month's first day.
func (c *inputCache) dates(series valuation.Series) []kernel.Date {
	switch series.Kind {
	case valuation.KindPrices:
		return datesOf(c.pricesOf[series.Key], func(p *valuation.Price) kernel.Date { return p.Date })
	case valuation.KindFXRates:
		cur, err := kernel.ParseCurrency(series.Key)
		if err != nil {
			return nil
		}
		return datesOf(c.ratesOf[cur], func(r *valuation.FXRate) kernel.Date { return r.Date })
	case valuation.KindIndexReadings:
		var out []kernel.Date
		for i := range c.readings {
			if r := &c.readings[i]; r.Kind.String() == series.Key {
				if d, err := kernel.NewDate(r.Year, r.Month, 1); err == nil {
					out = append(out, d)
				}
			}
		}
		return out
	}
	return nil
}

// datesOf returns the date of each of values.
func datesOf[T any](values []T, date func(*T) kernel.Date) []kernel.Date {
	out := make([]kernel.Date, 0, len(values))
	for i := range values {
		out = append(out, date(&values[i]))
	}
	return out
}
