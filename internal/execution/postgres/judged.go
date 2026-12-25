package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// AnsweredReports reads the reports behind the answers that no approval has named, each
// that says something else once, in the order of their bytes.
func (s *Store) AnsweredReports(ctx context.Context, fief fiefs.ID) ([]app.UnbookedFill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT execution_id COLLATE "C", account_id COLLATE "C", u.broker_order_id COLLATE "C", trim_scale(u.units)::text, trim_scale(u.price)::text, u.currency,
			COALESCE(u.said_side, ''), COALESCE(u.said_isin, ''), COALESCE(u.said_symbol, '') COLLATE "C"
		FROM execution.kept_fill_answer a JOIN execution.unbooked_fill u USING (account_id, execution_id, intent_id, why)
		WHERE a.fief_id = $1 AND a.approval_id IS NULL ORDER BY 1, 2, 3, 4, 5, 6, 7, 8, 9`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the answered fills: %w", err)
	}
	var (
		out                                  []app.UnbookedFill
		d                                    = &decoder{}
		u                                    app.UnbookedFill
		units, price, currency, isin, symbol string
	)
	_, err = pgx.ForEachRow(rows, []any{
		&u.Fill.ID, &u.Order.Account, &u.Order.BrokerID, &units, &price, &currency, &u.Order.Side, &isin, &symbol,
	}, func() error {
		u.Order.Instrument = d.instrument(isin, symbol)
		u.Fill = execution.Fill{ID: u.Fill.ID, Quantity: decode(d, units, kernel.ParseQuantity), Price: d.moneyIn(price, currency)}
		out = append(out, u)
		return d.err
	})
	if err != nil {
		return nil, fmt.Errorf("reading the answered fills: %w", err)
	}
	return out, nil
}

// Differences counts the fief's differences that a comparison confirmed. The time one has
// been there since tells it from a later one of the same kind, and a fill that is missing
// is the same difference before its order ended and after (execution.Difference).
func (s *Store) Differences(ctx context.Context, fief fiefs.ID) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, `
		SELECT count(*) FROM (
			SELECT DISTINCT CASE kind WHEN 'missing_fill' THEN 'unreported_fill' ELSE kind END, intent_id, client_ref, broker_order_id, isin, symbol, currency, since
			FROM execution.difference WHERE fief_id = $1 AND confirmed) d`, string(fief)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting the differences: %w", err)
	}
	return n, nil
}

// StandingDifferences reads the fief's confirmed differences of the latest complete
// comparison of each account, in the order of their bytes.
func (s *Store) StandingDifferences(ctx context.Context, fief fiefs.ID) ([]execution.Difference, error) {
	rows, err := s.db.Query(ctx, `
		SELECT kind, COALESCE(fief_id, ''), COALESCE(intent_id, ''), client_ref, COALESCE(isin, ''), COALESCE(symbol, ''), COALESCE(currency, ''),
			ledger_has::text, broker_has::text, since, confirmed, broker_order_id
		FROM execution.difference d JOIN execution.reconciliation r USING (reconciliation_id)
		WHERE d.fief_id = $1 AND d.confirmed AND NOT EXISTS (
			SELECT FROM execution.reconciliation later
			WHERE later.account_id = r.account_id AND later.failed = '' AND later.reconciliation_id > r.reconciliation_id)
		ORDER BY kind COLLATE "C", intent_id COLLATE "C" NULLS FIRST, client_ref COLLATE "C", broker_order_id COLLATE "C",
			isin COLLATE "C" NULLS FIRST, symbol COLLATE "C" NULLS FIRST, currency COLLATE "C" NULLS FIRST, seq`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the differences that stand: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanFinding)
	if err != nil {
		return nil, fmt.Errorf("reading the differences that stand: %w", err)
	}
	out := make([]execution.Difference, 0, len(found))
	for i := range found {
		out = append(out, found[i].Difference)
	}
	return out, nil
}
