package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// KeepSettled stores that the owner settled an order.
func (s *Store) KeepSettled(ctx context.Context, by *app.SettledByHand) error {
	_, err := s.db.Exec(ctx, "INSERT INTO execution.settled_by_owner (intent_id, fief_id, session_id, settled_at) VALUES ($1, $2, $3, $4)",
		string(by.Intent), string(by.Fief), string(by.Session), by.At)
	if err != nil {
		return fmt.Errorf("writing that the owner settled the order: %w", err)
	}
	return nil
}

// KeptReports reads the reports kept of a fill.
func (s *Store) KeptReports(ctx context.Context, account ledger.AccountID, fill fiefs.FillID) ([]app.UnbookedFill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT why, intent_id, COALESCE(fief_id, ''), broker_order_id, units::text, price::text, currency, fee::text, COALESCE(fee_currency, ''), filled_at,
			COALESCE(said_side, ''), COALESCE(said_isin, ''), COALESCE(said_symbol, ''), total::text
		FROM execution.unbooked_fill WHERE account_id = $1 AND execution_id = $2 AND why <> 'outside_fief' ORDER BY intent_id, why`,
		string(account), string(fill))
	if err != nil {
		return nil, fmt.Errorf("listing the reports: %w", err)
	}
	var (
		out                                              []app.UnbookedFill
		d                                                = &decoder{}
		u                                                app.UnbookedFill
		units, price, currency, fee, feeIn, isin, symbol string
		total                                            *string
		at                                               *time.Time
	)
	_, err = pgx.ForEachRow(rows, []any{
		&u.Why, &u.Intent.ID, &u.Intent.Fief, &u.Order.BrokerID, &units, &price, &currency, &fee, &feeIn, &at, &u.Order.Side, &isin, &symbol, &total,
	}, func() error {
		u.Order.Account, u.Order.Instrument = account, d.instrument(isin, symbol)
		u.Fill = execution.Fill{ID: fill, Quantity: decode(d, units, kernel.ParseQuantity), Price: d.moneyIn(price, currency), Fee: d.moneyIn(fee, feeIn), At: timeOf(at)}
		if total != nil {
			u.Fill.Total = d.moneyIn(*total, currency)
		}
		out = append(out, u)
		return d.err
	})
	if d.err != nil {
		return nil, fmt.Errorf("reading the reports: %w: %w", app.ErrCorrupt, d.err)
	}
	if err != nil {
		return nil, fmt.Errorf("reading the reports: %w", asCorrupt(err))
	}
	return out, nil
}

// KeepAnswer adds the answer for each reason the fill is kept for that has none.
func (s *Store) KeepAnswer(ctx context.Context, a *app.KeptAnswer) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO execution.kept_fill_answer (account_id, execution_id, intent_id, why, fief_id, answer, session_id, answered_at)
		SELECT account_id, execution_id, intent_id, why, $5, 'not_the_fiefs', $6, $7 FROM execution.unbooked_fill
		WHERE account_id = $1 AND execution_id = $2 AND intent_id = $3 AND broker_order_id = $4 AND why <> 'outside_fief'
		ON CONFLICT DO NOTHING`,
		string(a.Fill.Account), string(a.Fill.Fill), string(a.Fill.Intent), string(a.Fill.Order), string(a.Fief), string(a.Session), a.At)
	if err != nil {
		return fmt.Errorf("writing the answer: %w", err)
	}
	return nil
}

// HasAnswer looks the answer up by the fill's name.
func (s *Store) HasAnswer(ctx context.Context, fief fiefs.ID, fill *app.KeptName) (bool, error) {
	var has bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM execution.kept_fill_answer a JOIN execution.unbooked_fill u USING (account_id, execution_id, intent_id, why)
			WHERE a.account_id = $1 AND a.execution_id = $2 AND a.intent_id = $3 AND u.broker_order_id = $4 AND a.fief_id = $5)`,
		string(fill.Account), string(fill.Fill), string(fill.Intent), string(fill.Order), string(fief)).Scan(&has)
	if err != nil {
		return false, fmt.Errorf("finding the answer: %w", err)
	}
	return has, nil
}

// ByHand returns what the owner settled and answered of the fief that no approval has
// named.
func (s *Store) ByHand(ctx context.Context, fief fiefs.ID) (app.ByHand, error) {
	orders, err := unnamed[execution.IntentID](ctx, s, "settled_by_owner", "intent_id", fief)
	if err != nil {
		return app.ByHand{}, err
	}
	fills, err := unnamed[fiefs.FillID](ctx, s, "kept_fill_answer", "execution_id", fief)
	return app.ByHand{Orders: orders, Fills: fills}, err
}

// unnamed returns the column of the fief's rows of the table that no approval has named,
// each value once, in the order of their bytes.
func unnamed[T ~string](ctx context.Context, s *Store, table, column string, fief fiefs.ID) ([]T, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT `+column+` COLLATE "C" FROM execution.`+table+` WHERE fief_id = $1 AND approval_id IS NULL ORDER BY 1`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing what the owner did by hand: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[T])
	if err != nil {
		return nil, fmt.Errorf("listing what the owner did by hand: %w", err)
	}
	return out, nil
}

// NameByHand stores the approval that named what ByHand returns.
func (s *Store) NameByHand(ctx context.Context, fief fiefs.ID, by fiefs.Approval) error {
	for _, table := range []string{"settled_by_owner", "kept_fill_answer"} {
		_, err := s.db.Exec(ctx, "UPDATE execution."+table+" SET approval_id = $2 WHERE fief_id = $1 AND approval_id IS NULL", string(fief), string(by))
		if err != nil {
			return fmt.Errorf("writing the approval that names what the owner did by hand: %w", err)
		}
	}
	return nil
}
