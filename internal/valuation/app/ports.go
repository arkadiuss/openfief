package app

import (
	"context"

	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// TransactionLog reads an account's versioned transaction log, which the
// ledger owns. The ledger's store (ledger/app.TransactionLog) satisfies it.
type TransactionLog interface {
	// Log returns every stored version of every key that has a version in
	// account.
	Log(ctx context.Context, account ledger.AccountID) ([]ledger.VersionedTransaction, error)
}

// AccountLister lists the ledger's accounts; ledger/app.Ledger satisfies it.
type AccountLister interface {
	// Accounts returns every account, in ID order.
	Accounts(ctx context.Context) ([]ledger.Account, error)
}

// Inputs reads the stored inputs of a revaluation besides the log.
type Inputs interface {
	// Prices returns every price of instrument (ledger.Instrument.String())
	// dated on or before through from its one source (D-94).
	Prices(ctx context.Context, instrument string, through kernel.Date) ([]valuation.Price, error)
	// FXRates returns every rate of currency dated on or before through
	// from its one source (D-94).
	FXRates(ctx context.Context, currency kernel.Currency, through kernel.Date) ([]valuation.FXRate, error)
	// IndexReadings returns every period index reading.
	IndexReadings(ctx context.Context) ([]valuation.IndexReading, error)
	// SourceOf returns the one source series takes its values from
	// (D-94), choosing it from its kind's ranking when it has none yet,
	// and false when no source has a value of it.
	SourceOf(ctx context.Context, series valuation.Series) (valuation.SeriesSource, bool, error)
	// GapThresholds returns the owner's gap threshold of each kind that
	// has one (D-94).
	GapThresholds(ctx context.Context) (valuation.GapThresholds, error)
	// BondTerms returns the series terms of the retail treasury bond with
	// isin, and false when isin is not a bond with stored terms.
	BondTerms(ctx context.Context, isin ledger.ISIN) (pl.Terms, bool, error)
	AccountTermsReader
	SettingsReader
}

// AccountTermsReader reads what an account's values depend on besides its
// holdings (D-76, D-78).
type AccountTermsReader interface {
	// TaxWrapper returns account's recorded tax wrapper, and false when none
	// was recorded: the pack's default wrapper applies then.
	TaxWrapper(ctx context.Context, account ledger.AccountID) (jurisdiction.Wrapper, bool, error)
	// FeeRule returns account's fee rule, the zero rule and false unless one
	// was recorded.
	FeeRule(ctx context.Context, account ledger.AccountID) (jurisdiction.FeeRule, bool, error)
}

// SettingsReader reads the owner's settings.
type SettingsReader interface {
	// ValueSettings returns the owner's settings the values need (D-78):
	// the marginal income tax rate, unset until the owner enters it.
	ValueSettings(ctx context.Context) (jurisdiction.Settings, error)
	// NumberFormat returns the owner's number format (D-113), and false
	// when the owner has not chosen one: the pack's default applies then.
	NumberFormat(ctx context.Context) (jurisdiction.NumberFormat, bool, error)
	// ExemptionClasses returns the owner's class of each instrument they
	// classified for a yearly tax (D-132), by ISIN.
	ExemptionClasses(ctx context.Context) (map[string]jurisdiction.ExemptionClass, error)
}

// ValuationStore stores valuations and each account's valued-through date.
type ValuationStore interface {
	// ValuedThrough returns account's valued-through date, and false when
	// the account was never revalued.
	ValuedThrough(ctx context.Context, account ledger.AccountID) (kernel.Date, bool, error)
	// ReplaceValuations removes account's valuations dated on or after from,
	// stores rows and records through as its valued-through date, all in one
	// database transaction.
	ReplaceValuations(ctx context.Context, account ledger.AccountID, from kernel.Date, rows []valuation.HoldingValuation, through kernel.Date) error
}

// Store is what Revalue reads and writes.
type Store interface {
	Inputs
	ValuationStore
}

// Recorder stores changed inputs and enqueues the revaluations they cause
// in the same database transaction (D-36): both commit, or neither does.
// Upserting replaces a stored row with the same key.
type Recorder interface {
	// SavePricesChanged upserts prices, keyed by instrument, date and source,
	// and returns how many were new or differed from the stored one: prices
	// sent again unchanged are none. It enqueues what revals returns for the
	// prices that were new or differed in their close or its currency, which
	// it calls once, within the transaction: revals must only compute.
	SavePricesChanged(ctx context.Context, prices []valuation.Price, revals func(revalued []valuation.Price) []valuation.Revaluation) (int, error)
	// SaveFXRatesChanged upserts rates, keyed by currency, base, date and
	// source, and returns how many were new or differed from the stored one.
	SaveFXRatesChanged(ctx context.Context, rates []valuation.FXRate, revals []valuation.Revaluation) (int, error)
	// SaveIndexReadingsChanged upserts readings, keyed by kind, year, month
	// and source, and returns how many were new or differed from the stored
	// one.
	SaveIndexReadingsChanged(ctx context.Context, readings []valuation.IndexReading, revals []valuation.Revaluation) (int, error)
	// SaveIndexLevelsChanged upserts market index levels, keyed by index and
	// date, and returns how many were new or differed from the stored one.
	// No holding is valued from them, so they cause no revaluation.
	SaveIndexLevelsChanged(ctx context.Context, levels []valuation.IndexLevel) (int, error)
	// SaveBondTermsChanged upserts the series terms of the bond with isin,
	// with the connector instance that delivered them (D-179), and reports
	// whether they were new or differed from those stored.
	SaveBondTermsChanged(ctx context.Context, isin ledger.ISIN, terms *pl.Terms, source string, revals []valuation.Revaluation) (bool, error)
	// Enqueue enqueues revals.
	Enqueue(ctx context.Context, revals []valuation.Revaluation) error
	TermsRecorder
}

// TermsRecorder stores the accounts' terms, the owner's settings and the
// rules version, each with the revaluations it causes in one database
// transaction (D-36).
type TermsRecorder interface {
	// SaveTaxWrapper records account's tax wrapper.
	SaveTaxWrapper(ctx context.Context, account ledger.AccountID, wrapper jurisdiction.Wrapper, revals []valuation.Revaluation) error
	// SaveFeeRule records account's fee rule.
	SaveFeeRule(ctx context.Context, account ledger.AccountID, rule *jurisdiction.FeeRule, revals []valuation.Revaluation) error
	// SaveMarginalRate records the owner's marginal income tax rate.
	SaveMarginalRate(ctx context.Context, rate kernel.Decimal, revals []valuation.Revaluation) error
	// SaveNumberFormat records the owner's number format. No value depends
	// on it, so it causes no revaluation.
	SaveNumberFormat(ctx context.Context, format jurisdiction.NumberFormat) error
	// SaveExemptionClass records the owner's class of the instrument with isin
	// (D-132), replacing any earlier one. No stored value depends on it,
	// so it causes no revaluation.
	SaveExemptionClass(ctx context.Context, isin string, class jurisdiction.ExemptionClass) error
	// SaveAccountForm records account's form (D-147), replacing any earlier
	// one. No stored value depends on it, so it causes no revaluation.
	SaveAccountForm(ctx context.Context, account ledger.AccountID, form jurisdiction.AccountForm) error
	// SaveEarlierPayments records the total paid into account before its
	// history is known (D-149), replacing any earlier one. Totals are taxed
	// when read, so it causes no revaluation.
	SaveEarlierPayments(ctx context.Context, account ledger.AccountID, paid kernel.Money) error
	// SaveRulesVersion records the version of the jurisdiction pack's rules
	// the stored values were computed under and, only when it differs from
	// the one recorded before, enqueues revals. It reports whether it
	// enqueued them.
	SaveRulesVersion(ctx context.Context, version string, revals []valuation.Revaluation) (bool, error)
}
