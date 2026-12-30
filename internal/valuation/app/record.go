package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// ErrInvalidInput reports a price, FX rate, index reading, tax wrapper, fee
// rule or setting that cannot be stored.
var ErrInvalidInput error = &kernel.RefusalError{
	Text:   "invalid valuation input",
	Public: "One of the values can't be right, so nothing was saved. Check them and try again.",
}

// InputRecorder records the inputs of revaluations, each with the revaluations it
// causes (D-36): a Planner decides which, and a Recorder stores the input
// and enqueues them in one database transaction.
type InputRecorder struct {
	planner  *Planner
	recorder Recorder
	pack     jurisdiction.Pack
}

// NewInputRecorder returns the input use cases over planner and recorder,
// with the tax wrappers and rules of pack (D-70).
func NewInputRecorder(planner *Planner, recorder Recorder, pack jurisdiction.Pack) *InputRecorder {
	return &InputRecorder{planner: planner, recorder: recorder, pack: pack}
}

// RecordPrices stores end-of-day prices (D-21) and enqueues a revaluation of
// every account that held an instrument with a new or changed close, from the
// earliest such price's date. A price sent again as it is stored, or with
// another volume only, changes no value and enqueues none.
func (r *InputRecorder) RecordPrices(ctx context.Context, prices []valuation.Price) error {
	_, err := r.RecordPricesChanged(ctx, prices)
	return err
}

// RecordPricesChanged is RecordPrices that also returns how many prices were
// new or differed from the stored one: a sync that sends the same prices
// again changed none (D-211).
func (r *InputRecorder) RecordPricesChanged(ctx context.Context, prices []valuation.Price) (int, error) {
	instruments := map[string]bool{}
	for i := range prices {
		if err := checkPrice(&prices[i]); err != nil {
			return 0, err
		}
		instruments[prices[i].Instrument] = true
	}
	holders, err := r.planner.Holders(ctx, instruments)
	if err != nil {
		return 0, fmt.Errorf("recording prices: %w", err)
	}
	changed, err := r.recorder.SavePricesChanged(ctx, prices, func(revalued []valuation.Price) []valuation.Revaluation {
		return valuation.ForPrices(revalued, holders)
	})
	if err != nil {
		return 0, fmt.Errorf("recording prices: %w", err)
	}
	return changed, nil
}

// checkPrice returns ErrInvalidInput for a price without an instrument, a date or a
// positive close, or with a negative volume.
func checkPrice(p *valuation.Price) error {
	if p.Instrument == "" || p.Close.Sign() <= 0 || p.Date.IsZero() {
		return fmt.Errorf("%w: price of %q on %s", ErrInvalidInput, p.Instrument, p.Date)
	}
	if p.Volume != nil && p.Volume.Sign() < 0 {
		return fmt.Errorf("%w: volume of %q on %s", ErrInvalidInput, p.Instrument, p.Date)
	}
	return nil
}

// RecordFXRates stores FX rates (D-20), each naming its base currency
// (D-180), and enqueues a revaluation of every account from the earliest
// rate's date. A rate without a base, or of its own base, is refused.
func (r *InputRecorder) RecordFXRates(ctx context.Context, rates []valuation.FXRate) error {
	_, err := r.RecordFXRatesChanged(ctx, rates)
	return err
}

// RecordFXRatesChanged is RecordFXRates that also returns how many rates were
// new or differed from the stored one.
func (r *InputRecorder) RecordFXRatesChanged(ctx context.Context, rates []valuation.FXRate) (int, error) {
	var dates []kernel.Date
	for i := range rates {
		x := &rates[i]
		if x.Rate.Sign() <= 0 || x.Currency.IsZero() || x.Base.IsZero() || x.Currency.Equal(x.Base) || x.Date.IsZero() {
			return 0, fmt.Errorf("%w: %s rate to %q on %s", ErrInvalidInput, x.Currency, x.Base.String(), x.Date)
		}
		dates = append(dates, x.Date)
	}
	revals, err := r.forAllFrom(ctx, dates)
	if err != nil {
		return 0, fmt.Errorf("recording FX rates: %w", err)
	}
	changed, err := r.recorder.SaveFXRatesChanged(ctx, rates, revals)
	if err != nil {
		return 0, fmt.Errorf("recording FX rates: %w", err)
	}
	return changed, nil
}

// RecordIndexReadings stores period index readings and enqueues a
// revaluation of every account from the first day of the earliest
// reading's month. Every reading must name the connector instance that
// delivered it, which is stored with it (D-186), or nothing is stored.
func (r *InputRecorder) RecordIndexReadings(ctx context.Context, readings []valuation.IndexReading) error {
	_, err := r.RecordIndexReadingsChanged(ctx, readings)
	return err
}

// RecordIndexReadingsChanged is RecordIndexReadings that also returns how many
// readings were new or differed from the stored one (D-211).
func (r *InputRecorder) RecordIndexReadingsChanged(ctx context.Context, readings []valuation.IndexReading) (int, error) {
	var dates []kernel.Date
	for i := range readings {
		x := &readings[i]
		switch x.Kind {
		case valuation.CPI, valuation.ReferenceRate:
		default:
			return 0, fmt.Errorf("%w: %w: %s", ErrInvalidInput, valuation.ErrUnknownIndexKind, x.Kind)
		}
		if x.Source == "" {
			return 0, fmt.Errorf("%w: %s reading for %d-%02d names no source", ErrInvalidInput, x.Kind, x.Year, int(x.Month))
		}
		first, err := kernel.NewDate(x.Year, x.Month, 1)
		if err != nil {
			return 0, fmt.Errorf("%w: %s reading for %d-%02d: %w", ErrInvalidInput, x.Kind, x.Year, int(x.Month), err)
		}
		dates = append(dates, first)
	}
	revals, err := r.forAllFrom(ctx, dates)
	if err != nil {
		return 0, fmt.Errorf("recording index readings: %w", err)
	}
	changed, err := r.recorder.SaveIndexReadingsChanged(ctx, readings, revals)
	if err != nil {
		return 0, fmt.Errorf("recording index readings: %w", err)
	}
	return changed, nil
}

// RecordIndexLevels stores market index levels (D-51) for the model
// portfolio's index targets (D-53). No holding is valued from an index
// level, so they enqueue no revaluation. Every level must be valid and
// name the connector instance that delivered it, which is stored with it
// (D-179), or nothing is stored.
func (r *InputRecorder) RecordIndexLevels(ctx context.Context, levels []valuation.IndexLevel) error {
	_, err := r.RecordIndexLevelsChanged(ctx, levels)
	return err
}

// RecordIndexLevelsChanged is RecordIndexLevels that also returns how many
// levels were new or differed from the stored one (D-211).
func (r *InputRecorder) RecordIndexLevelsChanged(ctx context.Context, levels []valuation.IndexLevel) (int, error) {
	for i := range levels {
		if err := levels[i].Validate(); err != nil {
			return 0, fmt.Errorf("%w: %w", ErrInvalidInput, err)
		}
		if levels[i].Source == "" {
			return 0, fmt.Errorf("%w: %s level on %s names no source", ErrInvalidInput, levels[i].Index, levels[i].Date)
		}
	}
	changed, err := r.recorder.SaveIndexLevelsChanged(ctx, levels)
	if err != nil {
		return 0, fmt.Errorf("recording index levels: %w", err)
	}
	return changed, nil
}

// RecordBondTerms stores the series terms of the retail treasury bond with
// isin, delivered by the connector instance source, which is stored with
// them (D-179); that makes holdings of it valued as bonds, and enqueues a
// revaluation of every account that held it, from its first transaction.
// Polish retail treasury bonds have an ISIN per series (PL0000...), and the
// instrument's venue symbol is the series code, such as EDO0536: terms for
// any other ISIN are refused (D-179).
func (r *InputRecorder) RecordBondTerms(ctx context.Context, isin ledger.ISIN, terms *pl.Terms, source string) error {
	_, err := r.RecordBondTermsChanged(ctx, isin, terms, source)
	return err
}

// RecordBondTermsChanged is RecordBondTerms that also reports whether the
// terms were new or differed from those stored.
func (r *InputRecorder) RecordBondTermsChanged(ctx context.Context, isin ledger.ISIN, terms *pl.Terms, source string) (bool, error) {
	if isin.IsZero() {
		return false, fmt.Errorf("%w: bond terms without an ISIN", ErrInvalidInput)
	}
	if err := pl.CheckBondISIN(isin.String()); err != nil {
		return false, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	if source == "" {
		return false, fmt.Errorf("%w: terms of %s name no source", ErrInvalidInput, isin)
	}
	if _, err := terms.Series.Type.Structure(); err != nil {
		return false, fmt.Errorf("%w: terms of %s: %w", ErrInvalidInput, isin, err)
	}
	revals, err := r.planner.ForISIN(ctx, isin)
	if err != nil {
		return false, fmt.Errorf("recording bond terms: %w", err)
	}
	changed, err := r.recorder.SaveBondTermsChanged(ctx, isin, terms, source, revals)
	if err != nil {
		return false, fmt.Errorf("recording bond terms of %s: %w", isin, err)
	}
	return changed, nil
}

// RecordTaxWrapper records account's tax wrapper (D-76), one of the pack's,
// which sets the taxes and fees of its net and liquidation values, and
// enqueues a revaluation of the account from its first transaction.
func (r *InputRecorder) RecordTaxWrapper(ctx context.Context, account ledger.AccountID, wrapper jurisdiction.Wrapper) error {
	if !jurisdiction.HasWrapper(r.pack, wrapper) {
		return fmt.Errorf("%w: %w: %q", ErrInvalidInput, jurisdiction.ErrUnknownWrapper, wrapper)
	}
	revals, err := r.planner.FromStart(ctx, account)
	if err != nil {
		return fmt.Errorf("recording the tax wrapper of %s: %w", account, err)
	}
	if err := r.recorder.SaveTaxWrapper(ctx, account, wrapper, revals); err != nil {
		return fmt.Errorf("recording the tax wrapper of %s: %w", account, err)
	}
	return nil
}

// RecordFeeRule records account's fee rule (D-78), which sets the sale
// cost in its liquidation value, and enqueues a revaluation of the account
// from its first transaction. A rule breaking FeeRule.Validate is an error
// wrapping ErrInvalidInput.
func (r *InputRecorder) RecordFeeRule(ctx context.Context, account ledger.AccountID, rule *jurisdiction.FeeRule) error {
	if err := rule.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	revals, err := r.planner.FromStart(ctx, account)
	if err != nil {
		return fmt.Errorf("recording the fee rule of %s: %w", account, err)
	}
	if err := r.recorder.SaveFeeRule(ctx, account, rule, revals); err != nil {
		return fmt.Errorf("recording the fee rule of %s: %w", account, err)
	}
	return nil
}

// RecordMarginalRate records the owner's marginal income tax rate (D-78),
// which an IKZE's liquidation value needs, and enqueues a revaluation of
// every account from its first transaction. A rate that is not above 0 and
// below 1 is an error wrapping ErrInvalidInput.
func (r *InputRecorder) RecordMarginalRate(ctx context.Context, rate kernel.Decimal) error {
	if err := jurisdiction.ValidateMarginalRate(rate); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	revals, err := r.planner.FromStart(ctx, "")
	if err != nil {
		return fmt.Errorf("recording the marginal rate: %w", err)
	}
	if err := r.recorder.SaveMarginalRate(ctx, rate, revals); err != nil {
		return fmt.Errorf("recording the marginal rate: %w", err)
	}
	return nil
}

// RecordNumberFormat records the owner's number format (D-113). No value
// depends on it, so nothing is revalued. A format breaking
// NumberFormat.Validate is an error wrapping ErrInvalidInput.
func (r *InputRecorder) RecordNumberFormat(ctx context.Context, format jurisdiction.NumberFormat) error {
	if err := format.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	if err := r.recorder.SaveNumberFormat(ctx, format); err != nil {
		return fmt.Errorf("recording the number format: %w", err)
	}
	return nil
}

// RulesVersion returns the version of the rules the values are computed
// under: the pack's and the version of the rules by which a series takes
// its values from its sources (valuation.SourceRulesVersion), such as
// "pl/2 sources/2". Raising either revalues every account at start-up.
func (r *InputRecorder) RulesVersion() string {
	return r.pack.Version() + " sources/" + valuation.SourceRulesVersion
}

// ApplyRules records the version of the jurisdiction pack's rules
// (RulesVersion) and, when it differs from the recorded one, revalues every
// account from its first transaction, since a change of rules can change
// any stored value (D-36). It reports whether it did. Run it at start-up.
func (r *InputRecorder) ApplyRules(ctx context.Context) (bool, error) {
	revals, err := r.planner.FromStart(ctx, "")
	if err != nil {
		return false, fmt.Errorf("applying the rules: %w", err)
	}
	changed, err := r.recorder.SaveRulesVersion(ctx, r.RulesVersion(), revals)
	if err != nil {
		return false, fmt.Errorf("applying the rules %s: %w", r.RulesVersion(), err)
	}
	return changed, nil
}

// EndOfDay enqueues the end-of-day revaluation of every account from its
// valued-through date (Planner.EndOfDay).
func (r *InputRecorder) EndOfDay(ctx context.Context, store ValuationStore) error {
	revals, err := r.planner.EndOfDay(ctx, store)
	if err != nil {
		return fmt.Errorf("end of day: %w", err)
	}
	if err := r.recorder.Enqueue(ctx, revals); err != nil {
		return fmt.Errorf("end of day: %w", err)
	}
	return nil
}

// forAllFrom returns a revaluation of every account from the earliest of
// dates, or none when dates is empty.
func (r *InputRecorder) forAllFrom(ctx context.Context, dates []kernel.Date) ([]valuation.Revaluation, error) {
	if len(dates) == 0 {
		return nil, nil
	}
	from := dates[0]
	for _, d := range dates[1:] {
		if d.Before(from) {
			from = d
		}
	}
	return r.planner.ForAll(ctx, from)
}
