package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/valuation/app"
)

// Queue is the River queue revaluation jobs run on.
const Queue = "valuation"

// revalueLockClass is the first key of the per-account advisory lock that
// orders enqueueing against a worker finishing: "re" in ASCII.
const revalueLockClass int32 = 0x7265

// ErrNoLedgerTx reports an import hook called with a ledger store that
// cannot hand over its database transaction.
var ErrNoLedgerTx = errors.New("ledger store has no database transaction to enqueue in")

// RevalueAccount is the job that revalues one account. Its args name only
// the account: River keeps at most one such job per account waiting or
// running (unique by args), and the date to revalue from is in
// valuation.dirty, where every enqueue lowers it to the earliest (D-36).
type RevalueAccount struct {
	Account string `json:"account" river:"unique"`
}

// Kind names the job kind.
func (RevalueAccount) Kind() string { return "valuation.revalue_account" }

// InsertOpts puts the job on Queue, unique per account among jobs waiting
// or running. Completed jobs don't count, so a change after a run enqueues a
// new one.
func (RevalueAccount) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: Queue,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
				rivertype.JobStateRetryable, rivertype.JobStateScheduled,
			},
		},
	}
}

// enqueueTx enqueues revals on tx: for each account, in account order, it
// takes the account's revaluation lock, lowers its pending from-date to the
// earliest (LEAST), and inserts a RevalueAccount job unless one is already
// waiting or running.
func (s *Store) enqueueTx(ctx context.Context, tx pgx.Tx, revals []valuation.Revaluation) error {
	coalesced := valuation.Coalesce(revals)
	params := make([]river.InsertManyParams, 0, len(coalesced))
	for _, r := range coalesced {
		if err := lockAccount(ctx, tx, r.Account); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO valuation.dirty (account_id, from_date) VALUES ($1, $2)
			ON CONFLICT (account_id) DO UPDATE SET from_date = LEAST(valuation.dirty.from_date, EXCLUDED.from_date)`,
			string(r.Account), r.From.String())
		if err != nil {
			return fmt.Errorf("enqueueing a revaluation of %s: %w", r.Account, err)
		}
		params = append(params, river.InsertManyParams{Args: RevalueAccount{Account: string(r.Account)}})
	}
	if len(params) == 0 {
		return nil
	}
	if _, err := s.insert.InsertManyTx(ctx, tx, params); err != nil {
		return fmt.Errorf("enqueueing revaluations: %w", err)
	}
	return nil
}

// lockAccount takes account's revaluation lock until tx ends.
func lockAccount(ctx context.Context, tx pgx.Tx, account ledger.AccountID) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1, hashtext($2))", revalueLockClass, string(account)); err != nil {
		return fmt.Errorf("locking the revaluations of %s: %w", account, err)
	}
	return nil
}

// inTx runs write and then enqueues revals, in one database transaction.
func (s *Store) inTx(ctx context.Context, revals []valuation.Revaluation, write func(tx pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := write(tx); err != nil {
			return err
		}
		return s.enqueueTx(ctx, tx, revals)
	})
	if err != nil {
		return fmt.Errorf("valuation transaction: %w", err)
	}
	return nil
}

// Enqueue enqueues revals in a database transaction of its own.
func (s *Store) Enqueue(ctx context.Context, revals []valuation.Revaluation) error {
	return s.inTx(ctx, revals, func(pgx.Tx) error { return nil })
}

// ImportHook returns the ledger import hook that enqueues a revaluation of
// every account an import changed, from its earliest affected date, in the
// import's own database transaction (D-36). The ledger store must hand that
// transaction over with WithTx, as ledger/postgres.Store does.
func (s *Store) ImportHook() ledgerapp.ImportHook {
	return func(ctx context.Context, tx ledgerapp.Store, sum *ledgerapp.ImportSummary) error {
		revals := app.ForImport(sum.EarliestAffected)
		if len(revals) == 0 {
			return nil
		}
		ledgerTx, ok := tx.(interface {
			WithTx(fn func(tx pgx.Tx) error) error
		})
		if !ok {
			return ErrNoLedgerTx
		}
		return ledgerTx.WithTx(func(ptx pgx.Tx) error { return s.enqueueTx(ctx, ptx, revals) })
	}
}

// SavePrices upserts prices and enqueues revals in one transaction, none when
// no price is new or has another close.
func (s *Store) SavePrices(ctx context.Context, prices []valuation.Price, revals []valuation.Revaluation) error {
	_, err := s.SavePricesChanged(ctx, prices, func(revalued []valuation.Price) []valuation.Revaluation {
		if len(revalued) == 0 {
			return nil
		}
		return revals
	})
	return err
}

// execBatch sends batch, whose n statements are upserts, and returns how many
// rows they inserted or actually changed: an upsert whose row already holds
// the incoming values changes nothing and counts for none.
func execBatch(ctx context.Context, tx pgx.Tx, batch *pgx.Batch, n int) (int, error) {
	results := tx.SendBatch(ctx, batch)
	changed := 0
	for range n {
		tag, err := results.Exec()
		if err != nil {
			return 0, errors.Join(fmt.Errorf("upserting: %w", err), results.Close())
		}
		changed += int(tag.RowsAffected())
	}
	if err := results.Close(); err != nil {
		return 0, fmt.Errorf("upserting: %w", err)
	}
	return changed, nil
}

// SavePricesChanged upserts prices and returns how many were new or differed
// from the stored one, in their volume too: prices sent again unchanged are
// none. A price sent again without a volume has none from then on, so that no
// volume stays beside a close it didn't come with. In the same transaction it
// enqueues what revals, nil for none, returns for the prices that were new or
// differed in their close or its currency: no value depends on a volume.
func (s *Store) SavePricesChanged(ctx context.Context, prices []valuation.Price, revals func(revalued []valuation.Price) []valuation.Revaluation) (int, error) {
	changed := 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		n, revalued, err := upsertPrices(ctx, tx, prices)
		if err != nil {
			return err
		}
		changed = n
		if revals == nil {
			return nil
		}
		return s.enqueueTx(ctx, tx, revals(revalued))
	})
	if err != nil {
		return 0, fmt.Errorf("saving prices: %w", err)
	}
	return changed, nil
}

// upsertPrices upserts prices in tx. It returns how many of them were new or
// differed from the stored one, and those of them whose close or currency did,
// in order. One instance's syncs run one at a time and only it writes its
// source's prices, so the row read before the upsert is the one it replaces.
func upsertPrices(ctx context.Context, tx pgx.Tx, prices []valuation.Price) (int, []valuation.Price, error) {
	batch := &pgx.Batch{}
	changed := 0
	var revalued []valuation.Price
	for i := range prices {
		p := &prices[i]
		batch.Queue(`
			WITH before AS (SELECT close, currency FROM valuation.prices WHERE instrument = $1 AND date = $2 AND source = $5)
			INSERT INTO valuation.prices AS t (instrument, date, close, currency, source, volume) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (instrument, date, source) DO UPDATE SET close = EXCLUDED.close, currency = EXCLUDED.currency,
			    volume = EXCLUDED.volume
			WHERE (t.close, t.currency, t.volume) IS DISTINCT FROM (EXCLUDED.close, EXCLUDED.currency, EXCLUDED.volume)
			RETURNING NOT EXISTS (SELECT 1 FROM before b WHERE b.close = t.close AND b.currency = t.currency)`,
			p.Instrument, p.Date.String(), p.Close.Amount().String(), p.Close.Currency().String(), p.Source, volumeColumn(p.Volume)).
			Query(func(rows pgx.Rows) error {
				var revalues bool
				_, err := pgx.ForEachRow(rows, []any{&revalues}, func() error {
					changed++
					if revalues {
						revalued = append(revalued, *p)
					}
					return nil
				})
				return err //nolint:wrapcheck // Close returns it, wrapped below
			})
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return 0, nil, fmt.Errorf("upserting: %w", err)
	}
	return changed, revalued, nil
}

// SaveFXRates upserts rates and enqueues revals in one transaction.
func (s *Store) SaveFXRates(ctx context.Context, rates []valuation.FXRate, revals []valuation.Revaluation) error {
	_, err := s.SaveFXRatesChanged(ctx, rates, revals)
	return err
}

// SaveFXRatesChanged is SaveFXRates that also returns how many rates were new
// or differed from the stored one.
func (s *Store) SaveFXRatesChanged(ctx context.Context, rates []valuation.FXRate, revals []valuation.Revaluation) (int, error) {
	changed := 0
	err := s.inTx(ctx, revals, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, r := range rates {
			batch.Queue(`
				INSERT INTO valuation.fx_rates AS t (currency, base, date, rate, source) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (currency, base, date, source) DO UPDATE SET rate = EXCLUDED.rate
				WHERE t.rate IS DISTINCT FROM EXCLUDED.rate`,
				r.Currency.String(), r.Base.String(), r.Date.String(), r.Rate.String(), r.Source)
		}
		var err error
		changed, err = execBatch(ctx, tx, batch, len(rates))
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("saving FX rates: %w", err)
	}
	return changed, nil
}

// SaveIndexLevels upserts market index levels in one transaction. They
// cause no revaluation.
func (s *Store) SaveIndexLevels(ctx context.Context, levels []valuation.IndexLevel) error {
	_, err := s.SaveIndexLevelsChanged(ctx, levels)
	return err
}

// SaveIndexLevelsChanged is SaveIndexLevels that also returns how many levels
// were new or differed, in their level or their source, from the stored one:
// levels sent again unchanged are none.
func (s *Store) SaveIndexLevelsChanged(ctx context.Context, levels []valuation.IndexLevel) (int, error) {
	changed := 0
	err := s.inTx(ctx, nil, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, l := range levels {
			batch.Queue(`
				INSERT INTO valuation.index_levels AS t (index, date, level, source) VALUES ($1, $2, $3, $4)
				ON CONFLICT (index, date) DO UPDATE SET level = EXCLUDED.level, source = EXCLUDED.source
				WHERE (t.level, t.source) IS DISTINCT FROM (EXCLUDED.level, EXCLUDED.source)`,
				l.Index, l.Date.String(), l.Level.String(), l.Source)
		}
		var err error
		changed, err = execBatch(ctx, tx, batch, len(levels))
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("saving index levels: %w", err)
	}
	return changed, nil
}

// SaveIndexReadings upserts readings and enqueues revals in one transaction.
func (s *Store) SaveIndexReadings(ctx context.Context, readings []valuation.IndexReading, revals []valuation.Revaluation) error {
	_, err := s.SaveIndexReadingsChanged(ctx, readings, revals)
	return err
}

// SaveIndexReadingsChanged is SaveIndexReadings that also returns how many
// readings were new or differed from the stored one.
func (s *Store) SaveIndexReadingsChanged(ctx context.Context, readings []valuation.IndexReading, revals []valuation.Revaluation) (int, error) {
	changed := 0
	err := s.inTx(ctx, revals, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, r := range readings {
			batch.Queue(`
				INSERT INTO valuation.index_readings AS t (kind, year, month, value, source) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (kind, year, month, source) DO UPDATE SET value = EXCLUDED.value
				WHERE t.value IS DISTINCT FROM EXCLUDED.value`,
				r.Kind.String(), r.Year, int(r.Month), r.Value.String(), r.Source)
		}
		var err error
		changed, err = execBatch(ctx, tx, batch, len(readings))
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("saving index readings: %w", err)
	}
	return changed, nil
}

// SaveBondTerms upserts the series terms of the bond with isin, with the
// connector instance source that delivered them (D-179) and their
// attribution, if any, and where their fee came from (D-97), and enqueues
// revals in one transaction. The latest terms replace the row whole, so
// terms the owner entered after published ones drop the attribution.
func (s *Store) SaveBondTerms(ctx context.Context, isin ledger.ISIN, terms *pl.Terms, source string, revals []valuation.Revaluation) error {
	_, err := s.SaveBondTermsChanged(ctx, isin, terms, source, revals)
	return err
}

// SaveBondTermsChanged is SaveBondTerms that also reports whether the terms
// were new or differed in anything from those stored: the same terms from the
// same source, sent again, change nothing.
func (s *Store) SaveBondTermsChanged(ctx context.Context, isin ledger.ISIN, terms *pl.Terms, source string, revals []valuation.Revaluation) (bool, error) {
	att := attributionColumns(terms.Attribution)
	changed := false
	err := s.inTx(ctx, revals, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO valuation.bond_terms AS t (isin, series, first_period_rate, margin, early_redemption_fee, source,
			    source_publisher, source_dataset, source_license, source_url, source_made, source_fetched, source_processing,
			    fee_source)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::date, $12, $13, $14)
			ON CONFLICT (isin) DO UPDATE SET series = EXCLUDED.series, first_period_rate = EXCLUDED.first_period_rate,
			    margin = EXCLUDED.margin, early_redemption_fee = EXCLUDED.early_redemption_fee, source = EXCLUDED.source,
			    fee_source = EXCLUDED.fee_source,
			    source_publisher = EXCLUDED.source_publisher, source_dataset = EXCLUDED.source_dataset,
			    source_license = EXCLUDED.source_license, source_url = EXCLUDED.source_url,
			    source_made = EXCLUDED.source_made, source_fetched = EXCLUDED.source_fetched,
			    source_processing = EXCLUDED.source_processing
			WHERE (t.series, t.first_period_rate, t.margin, t.early_redemption_fee, t.source, t.fee_source,
			    t.source_publisher, t.source_dataset, t.source_license, t.source_url, t.source_made, t.source_fetched,
			    t.source_processing) IS DISTINCT FROM (EXCLUDED.series, EXCLUDED.first_period_rate, EXCLUDED.margin,
			    EXCLUDED.early_redemption_fee, EXCLUDED.source, EXCLUDED.fee_source,
			    EXCLUDED.source_publisher, EXCLUDED.source_dataset, EXCLUDED.source_license, EXCLUDED.source_url,
			    EXCLUDED.source_made, EXCLUDED.source_fetched, EXCLUDED.source_processing)`,
			isin.String(), terms.Series.String(), terms.FirstPeriodRate.String(), terms.Margin.String(),
			terms.EarlyRedemptionFee.Amount().String(), source,
			att.publisher, att.dataset, att.license, att.url, att.made, att.fetched, att.processing,
			terms.FeeSource.String())
		if err != nil {
			return fmt.Errorf("upserting: %w", err)
		}
		changed = tag.RowsAffected() > 0
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("saving bond terms of %s: %w", isin, err)
	}
	return changed, nil
}

// SaveBondFee stores fee as the early-redemption fee of the bond with
// isin, from source, keeping its other terms, and enqueues revals in one
// transaction (D-97). Terms that are not stored fail with ErrNoBondTerms.
func (s *Store) SaveBondFee(ctx context.Context, isin ledger.ISIN, fee kernel.Money, source pl.FeeSource, revals []valuation.Revaluation) error {
	err := s.inTx(ctx, revals, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE valuation.bond_terms SET early_redemption_fee = $2, fee_source = $3 WHERE isin = $1`,
			isin.String(), fee.Amount().String(), source.String())
		if err != nil {
			return fmt.Errorf("updating: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNoBondTerms
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("saving the early-redemption fee of %s: %w", isin, err)
	}
	return nil
}

// attributionRow is an attribution as the bond_terms columns hold it: every
// part NULL for none.
type attributionRow struct {
	publisher, dataset, license, url, made, processing *string
	fetched                                            *time.Time
}

// attributionColumns returns a's columns; all NULL for nil.
func attributionColumns(a *pl.Attribution) attributionRow {
	if a == nil {
		return attributionRow{}
	}
	made, fetched := a.Made.String(), a.Fetched.UTC()
	return attributionRow{
		publisher: &a.Publisher, dataset: &a.Dataset, license: &a.License, url: &a.URL, made: &made,
		fetched: &fetched, processing: &a.Processing,
	}
}
