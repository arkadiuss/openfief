package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// comparisonLock is the class of the advisory locks that let one comparison of
// an account be stored at a time.
const comparisonLock int32 = 0x7265636f

// Compared stores c and what it found, unless one was stored after before.
func (s *Store) Compared(ctx context.Context, c *app.Comparison, before int64, at time.Time) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1, hashtext($2))", comparisonLock, string(c.Account)); err != nil {
			return fmt.Errorf("locking the account's comparisons: %w", err)
		}
		err := tx.QueryRow(ctx, `
			INSERT INTO execution.reconciliation (account_id, started_at, finished_at, failed)
			SELECT $1, $2, $3, $4 WHERE $5 = COALESCE((SELECT max(reconciliation_id) FROM execution.reconciliation WHERE account_id = $1), 0)
			RETURNING reconciliation_id`, string(c.Account), c.Started, at, string(c.Failed), before).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("adding the comparison: %w", err)
		}
		for i := range c.Findings {
			if err := insertFinding(ctx, tx, id, i+1, &c.Findings[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("storing the comparison: %w", err)
	}
	return id, nil
}

// insertFinding stores one finding of the comparison id.
func insertFinding(ctx context.Context, tx pgx.Tx, id int64, seq int, f *execution.Finding) error {
	n, err := nums(f.Ledger, f.Broker)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO execution.difference (
			reconciliation_id, seq, kind, fief_id, intent_id, client_ref, isin, symbol, currency, ledger_has, broker_has, since, confirmed, broker_order_id, masked)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6, NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), $10, $11, $12, $13, $14, $15)`,
		id, seq, string(f.Kind), string(f.Fief), string(f.Intent), string(f.Ref), f.Instrument.ISIN.String(), f.Instrument.Symbol,
		f.Currency.String(), n[0], n[1], f.Since, f.Confirmed, string(f.Order), f.Masked)
	if err != nil {
		return fmt.Errorf("adding a difference: %w", err)
	}
	return nil
}

// Latest returns the account's latest comparison and its latest complete one.
func (s *Store) Latest(ctx context.Context, account ledger.AccountID) (app.Latest, error) {
	last, err := s.comparison(ctx, account, false)
	if err != nil || last.Failed == "" {
		return app.Latest{Last: last, Complete: last}, err
	}
	complete, err := s.comparison(ctx, account, true)
	return app.Latest{Last: last, Complete: complete}, err
}

// comparison returns the account's latest comparison, or its latest that didn't
// fail, zero when there is none.
func (s *Store) comparison(ctx context.Context, account ledger.AccountID, complete bool) (app.Comparison, error) {
	c, only := app.Comparison{Account: account}, "TRUE"
	if complete {
		only = "failed = ''"
	}
	err := s.db.QueryRow(ctx, `
		SELECT reconciliation_id, started_at, failed FROM execution.reconciliation
		WHERE account_id = $1 AND `+only+` ORDER BY reconciliation_id DESC LIMIT 1`, string(account)).
		Scan(&c.ID, &c.Started, &c.Failed)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return app.Comparison{}, fmt.Errorf("reading a comparison: %w", err)
	}
	rows, err := s.db.Query(ctx, `
		SELECT kind, COALESCE(fief_id, ''), COALESCE(intent_id, ''), client_ref, COALESCE(isin, ''), COALESCE(symbol, ''), COALESCE(currency, ''),
			ledger_has::text, broker_has::text, since, confirmed, broker_order_id, masked
		FROM execution.difference WHERE reconciliation_id = $1 ORDER BY seq`, c.ID)
	if err != nil {
		return app.Comparison{}, fmt.Errorf("reading the differences: %w", err)
	}
	if c.Findings, err = pgx.CollectRows(rows, scanFinding); err != nil {
		return app.Comparison{}, fmt.Errorf("reading the differences: %w", err)
	}
	return c, nil
}

// scanFinding reads one difference.
func scanFinding(row pgx.CollectableRow) (execution.Finding, error) {
	var (
		f                              execution.Finding
		isin, currency, booked, broker string
	)
	err := row.Scan(&f.Kind, &f.Fief, &f.Intent, &f.Ref, &isin, &f.Instrument.Symbol, &currency, &booked, &broker, &f.Since, &f.Confirmed, &f.Order, &f.Masked)
	if err != nil {
		return execution.Finding{}, fmt.Errorf("scanning a difference: %w", err)
	}
	d := &decoder{}
	if isin != "" {
		f.Instrument.ISIN = decode(d, isin, ledger.ParseISIN)
	}
	if currency != "" {
		f.Currency = decode(d, currency, kernel.ParseCurrency)
	}
	f.Ledger, f.Broker = decode(d, booked, kernel.ParseDecimal), decode(d, broker, kernel.ParseDecimal)
	if d.err != nil {
		return execution.Finding{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return f, nil
}

// FilledSince says whether a fill of the account's was booked at since or after, to an
// order of ours or outside any fief.
func (s *Store) FilledSince(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	var filled bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM execution.fill WHERE account_id = $1 AND booked_at >= $2)
			OR EXISTS (SELECT FROM execution.outside_fill WHERE account_id = $1 AND booked_at >= $2)`, string(account), since).Scan(&filled)
	if err != nil {
		return false, fmt.Errorf("looking for a fill: %w", err)
	}
	return filled, nil
}

// LateFills returns the account's fills booked at since or after, by intent: the
// units, and their value net of the fees, less them for a sale and with them for
// a buy.
func (s *Store) LateFills(ctx context.Context, account ledger.AccountID, since time.Time) (map[execution.IntentID]app.LateFills, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.intent_id, sum(f.units)::text, sum(f.units * f.price + CASE i.side WHEN 'sell' THEN -f.fee ELSE f.fee END)::text
		FROM execution.fill f JOIN execution.intent i USING (intent_id) WHERE f.account_id = $1 AND f.booked_at >= $2 GROUP BY f.intent_id`,
		string(account), since)
	if err != nil {
		return nil, fmt.Errorf("reading the late fills: %w", err)
	}
	var (
		out                  = map[execution.IntentID]app.LateFills{}
		d                    = &decoder{}
		intent, units, value string
	)
	_, err = pgx.ForEachRow(rows, []any{&intent, &units, &value}, func() error {
		out[execution.IntentID(intent)] = app.LateFills{Units: decode(d, units, kernel.ParseQuantity), Value: decode(d, value, kernel.ParseDecimal)}
		return d.err
	})
	if err != nil {
		return nil, fmt.Errorf("reading the late fills: %w", err)
	}
	return out, nil
}
