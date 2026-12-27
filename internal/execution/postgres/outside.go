package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// BookOutside adds f, unless its execution ID is booked on the account, or the broker's
// order it names is one of ours and the owner didn't answer that it isn't of it. A fill booked at the same moment to an order of ours
// fails it (execution.one_booking), and the caller books it again.
func (s *Store) BookOutside(ctx context.Context, f *app.OutsideFill, at time.Time) (bool, error) {
	n, err := nums(f.Fill.Quantity.Decimal(), f.Fill.Price.Amount(), f.Fill.Fee.Amount())
	if err != nil {
		return false, err
	}
	total, err := totalOf(&f.Fill)
	if err != nil {
		return false, err
	}
	feeIn := f.Fill.Fee.Currency()
	if feeIn.IsZero() {
		feeIn = f.Fill.Price.Currency()
	}
	booked, err := s.changed(ctx, "booking a fill outside any fief", `
		INSERT INTO execution.outside_fill (
			account_id, execution_id, broker_order_id, side, isin, symbol, units, price, currency, fee, fee_currency, filled_at, booked_at, total)
		SELECT $1, $2, $3, $4, $5, $6, $7::numeric, $8::numeric, $9, $10::numeric, $11, $12::timestamptz, $13::timestamptz, $15::numeric
		WHERE NOT EXISTS (SELECT FROM execution.fill WHERE account_id = $1 AND execution_id = $2)
			AND NOT EXISTS (SELECT FROM execution.broker_order WHERE account_id = $1 AND broker_order_id = $3 AND broker_order_id <> '' AND NOT $14)
		ON CONFLICT DO NOTHING`,
		string(f.Account), string(f.Fill.ID), string(f.BrokerID), string(f.Side), f.Instrument.ISIN.String(), f.Instrument.Symbol,
		n[0], n[1], f.Fill.Price.Currency().String(), n[2], feeIn.String(), f.Fill.At, at, f.Answered, total)
	if err != nil || booked {
		return booked, err
	}
	var same bool
	err = s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM execution.outside_fill WHERE account_id = $1 AND execution_id = $2 AND broker_order_id = $3)
			OR EXISTS (SELECT FROM execution.fill f JOIN execution.broker_order o USING (intent_id)
				WHERE f.account_id = $1 AND f.execution_id = $2 AND o.broker_order_id = $3)`,
		string(f.Account), string(f.Fill.ID), string(f.BrokerID)).Scan(&same)
	if err != nil {
		return false, fmt.Errorf("finding the fill: %w", err)
	}
	if !same {
		return false, fiefsapp.ErrFillElsewhere
	}
	return false, nil
}

// changes selects what each fill on the account $1 changed in it, those of our orders and
// those outside any fief, but not of an order the owner placed by hand, which the
// account's import brings: units of an instrument, and cash in the currency of the price
// and in that of the fee. ours is false for the latter.
const changes = `(
	SELECT f.execution_id, true AS ours, f.booked_at, i.isin, i.symbol, CASE i.side WHEN 'sell' THEN -f.units ELSE f.units END AS units,
		i.currency, COALESCE(f.total, f.units * f.price) * CASE i.side WHEN 'sell' THEN 1 ELSE -1 END AS cash, i.currency AS fee_currency, f.fee
	FROM execution.fill f JOIN execution.intent i USING (intent_id) WHERE f.account_id = $1 AND i.route <> 'by_hand'
	UNION ALL
	SELECT execution_id, false, booked_at, isin, symbol, CASE side WHEN 'sell' THEN -units ELSE units END,
		currency, COALESCE(total, units * price) * CASE side WHEN 'sell' THEN 1 ELSE -1 END, fee_currency, fee
	FROM execution.outside_fill WHERE account_id = $1)`

// Traded adds up the account's fills in one statement, so of one moment.
func (s *Store) Traded(ctx context.Context, account ledger.AccountID) (app.Traded, error) {
	rows, err := s.db.Query(ctx, `
		WITH c AS MATERIALIZED (SELECT isin, symbol, units, currency, cash, fee_currency, fee FROM `+changes+` t)
		SELECT 'fills', '', '', count(*)::text FROM c
		UNION ALL SELECT 'units', isin, symbol, sum(units)::text FROM c GROUP BY isin, symbol
		UNION ALL SELECT 'cash', currency, '', sum(cash)::text FROM c GROUP BY currency
		UNION ALL SELECT 'cash', fee_currency, '', sum(-fee)::text FROM c GROUP BY fee_currency`, string(account))
	if err != nil {
		return app.Traded{}, fmt.Errorf("adding up the fills: %w", err)
	}
	var (
		out                     app.Traded
		d                       = &decoder{}
		what, name, symbol, sum string
	)
	_, err = pgx.ForEachRow(rows, []any{&what, &name, &symbol, &sum}, func() error {
		n := decode(d, sum, kernel.ParseDecimal)
		switch what {
		case "units":
			in := ledger.Instrument{ISIN: decode(d, name, ledger.ParseISIN), Symbol: symbol}
			out.Add(&execution.Amounts{Units: map[ledger.Instrument]kernel.Quantity{in: kernel.NewQuantity(n)}})
		case "cash":
			out.Add(&execution.Amounts{Cash: map[kernel.Currency]kernel.Decimal{decode(d, name, kernel.ParseCurrency): n}})
		default:
			out.Fills = decode(d, sum, wholeNumber)
		}
		return d.err
	})
	if err != nil {
		return app.Traded{}, fmt.Errorf("adding up the fills: %w", err)
	}
	return out, nil
}

// LateOutside reads the fills outside any fief one by one.
func (s *Store) LateOutside(ctx context.Context, account ledger.AccountID, since time.Time) ([]execution.Amounts, error) {
	fills, err := s.changedBy(ctx, "NOT ours AND booked_at >= $2", string(account), since)
	if err != nil {
		return nil, fmt.Errorf("reading the late fills: %w", err)
	}
	var out []execution.Amounts
	for i := range fills {
		out = append(out, fills[i].Changed)
	}
	return out, nil
}

// BookedFills returns the fills that Traded adds up, each with its execution ID, in the order
// they were booked and read in one statement.
func (s *Store) BookedFills(ctx context.Context, account ledger.AccountID) ([]execution.BookedFill, error) {
	fills, err := s.changedBy(ctx, "true", string(account))
	if err != nil {
		return nil, fmt.Errorf("reading the booked fills: %w", err)
	}
	return fills, nil
}

// changedBy returns the changes on the account, the first of args, for which the condition holds.
func (s *Store) changedBy(ctx context.Context, condition string, args ...any) ([]execution.BookedFill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT execution_id, isin, symbol, units::text, currency, cash::text, fee_currency, (-fee)::text FROM `+changes+` t
		WHERE `+condition+` ORDER BY booked_at, execution_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("asking for the fills: %w", err)
	}
	var (
		out                                                 []execution.BookedFill
		d                                                   = &decoder{}
		id, isin, symbol, units, currency, cash, feeIn, fee string
	)
	_, err = pgx.ForEachRow(rows, []any{&id, &isin, &symbol, &units, &currency, &cash, &feeIn, &fee}, func() error {
		in := ledger.Instrument{ISIN: decode(d, isin, ledger.ParseISIN), Symbol: symbol}
		a := execution.Amounts{
			Units: map[ledger.Instrument]kernel.Quantity{in: decode(d, units, kernel.ParseQuantity)},
			Cash:  map[kernel.Currency]kernel.Decimal{decode(d, currency, kernel.ParseCurrency): decode(d, cash, kernel.ParseDecimal)},
		}
		a.Add(&execution.Amounts{Cash: map[kernel.Currency]kernel.Decimal{decode(d, feeIn, kernel.ParseCurrency): decode(d, fee, kernel.ParseDecimal)}})
		out = append(out, execution.BookedFill{ID: fiefs.FillID(id), Changed: a})
		return d.err
	})
	if err != nil {
		return nil, fmt.Errorf("reading the fills: %w", err)
	}
	return out, nil
}

// wholeNumber reads a count.
func wholeNumber(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscan(s, &n)
	return n, err //nolint:wrapcheck // the decoder says what failed
}
