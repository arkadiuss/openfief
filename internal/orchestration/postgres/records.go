package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

// The figures of review_unknown's rows.
const (
	figureValue    = "value"
	figureFall     = "fall"
	figureLimit    = "drawdown_limit"
	figureHoldings = "holdings"
)

// unknowns returns the figures of r that may be unknown, by the word the store has for each.
func unknowns(r *app.ReviewRecords) map[string]*app.Unknown {
	return map[string]*app.Unknown{figureValue: &r.ValueUnknown, figureFall: &r.FallUnknown, figureLimit: &r.LimitUnknown, figureHoldings: &r.HoldingsUnknown}
}

// addRecords stores the records kept with the wake's review, in the transaction ctx carries.
func (s *Store) addRecords(ctx context.Context, id app.WakeID, r *app.ReviewRecords) error {
	// A value left nil is stored as null.
	var value, peak, currency, fall, pricedOn, limit any
	var old bool
	if v := r.Value; v != nil {
		value, peak, currency, old = v.Value.Amount().String(), v.Peak.Amount().String(), v.Value.Currency().String(), v.ByOldPrices
		if !v.PricedOn.IsZero() {
			pricedOn = v.PricedOn.String()
		}
	}
	if r.Fall != nil {
		fall = r.Fall.String()
	}
	if !r.DrawdownLimit.IsZero() {
		limit = r.DrawdownLimit.String()
	}
	err := s.exec(ctx, "storing a review's records", `INSERT INTO orchestration.review_record (wake_id, value, peak, currency, fall_percent,
			priced_on, by_old_prices, drawdown_limit)
		VALUES ($1, $2::numeric, $3::numeric, $4, $5::numeric, $6::date, $7, $8::numeric)`,
		id, value, peak, currency, fall, pricedOn, old, limit)
	if err != nil {
		return err
	}
	if err := s.addUnknowns(ctx, id, r); err != nil {
		return err
	}
	return s.addHoldings(ctx, id, r.Holdings)
}

// addUnknowns stores why each figure of r that isn't known isn't.
func (s *Store) addUnknowns(ctx context.Context, id app.WakeID, r *app.ReviewRecords) error {
	for figure, why := range unknowns(r) {
		if why.Why == "" {
			continue
		}
		var isin, symbol, day any
		if why.Instrument != (app.Instrument{}) {
			isin, symbol = why.Instrument.ISIN, why.Instrument.Symbol
		}
		if !why.Day.IsZero() {
			day = why.Day.String()
		}
		err := s.exec(ctx, "storing why a review's figure is unknown", `INSERT INTO orchestration.review_unknown (wake_id, figure, why, isin, symbol, day)
			VALUES ($1, $2, $3, $4, $5, $6::date)`, id, figure, why.Why, isin, symbol, day)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) addHoldings(ctx context.Context, id app.WakeID, holdings []app.RecordedHolding) error {
	for i := range holdings {
		h := &holdings[i]
		err := s.exec(ctx, "storing a review's holding", `INSERT INTO orchestration.review_holding (wake_id, isin, symbol, units, cost, currency)
			VALUES ($1, $2, $3, $4::numeric, $5::numeric, $6)`,
			id, h.Instrument.ISIN, h.Instrument.Symbol, h.Units.String(), h.Cost.Amount().String(), h.Cost.Currency().String())
		if err != nil {
			return err
		}
	}
	return nil
}

// RecordsOf returns the records kept with the wake's review, nil when none were.
func (s *Store) RecordsOf(ctx context.Context, id app.WakeID) (*app.ReviewRecords, error) {
	var (
		out                                    app.ReviewRecords
		value, peak, currency, fall, limit, on *string
		old                                    bool
	)
	err := s.db.QueryRow(ctx, `SELECT value::text, peak::text, currency, fall_percent::text, to_char(priced_on, 'YYYY-MM-DD'), by_old_prices,
			drawdown_limit::text
		FROM orchestration.review_record WHERE wake_id = $1`, id).Scan(&value, &peak, &currency, &fall, &on, &old, &limit)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // a review from before they were kept has none
	}
	if err != nil {
		return nil, fmt.Errorf("reading a review's records: %w", err)
	}
	d := &reading{}
	if value != nil {
		c := d.currency(*currency)
		v := &app.RecordedValue{Value: d.money(*value, c), Peak: d.money(*peak, c), ByOldPrices: old}
		if on != nil {
			v.PricedOn = d.date(*on)
		}
		out.Value = v
	}
	if fall != nil {
		f := d.decimal(*fall)
		out.Fall = &f
	}
	if limit != nil {
		out.DrawdownLimit = d.decimal(*limit)
	}
	if err := s.readUnknowns(ctx, id, d, &out); err != nil {
		return nil, err
	}
	if err := s.readHoldings(ctx, id, d, &out); err != nil {
		return nil, err
	}
	if d.err != nil {
		return nil, fmt.Errorf("reading a review's records: %w", d.err)
	}
	return &out, nil
}

// readUnknowns reads why each figure of out that isn't known isn't.
func (s *Store) readUnknowns(ctx context.Context, id app.WakeID, d *reading, out *app.ReviewRecords) error {
	rows, err := s.db.Query(ctx, `SELECT figure, why, isin, symbol, to_char(day, 'YYYY-MM-DD') FROM orchestration.review_unknown WHERE wake_id = $1`, id)
	if err != nil {
		return fmt.Errorf("reading why a review's figures are unknown: %w", err)
	}
	var figure, why string
	var isin, symbol, day *string
	of := unknowns(out)
	if _, err := pgx.ForEachRow(rows, []any{&figure, &why, &isin, &symbol, &day}, func() error {
		u := app.Unknown{Why: why}
		if isin != nil {
			u.Instrument = app.Instrument{ISIN: *isin, Symbol: *symbol}
		}
		if day != nil {
			u.Day = d.date(*day)
		}
		if to := of[figure]; to != nil {
			*to = u
		}
		return nil
	}); err != nil {
		return fmt.Errorf("reading why a review's figures are unknown: %w", err)
	}
	return nil
}

// readHoldings reads what the fief held into out.
func (s *Store) readHoldings(ctx context.Context, id app.WakeID, d *reading, out *app.ReviewRecords) error {
	rows, err := s.db.Query(ctx, `SELECT isin, symbol, units::text, cost::text, currency FROM orchestration.review_holding
		WHERE wake_id = $1 ORDER BY isin, symbol`, id)
	if err != nil {
		return fmt.Errorf("reading a review's holdings: %w", err)
	}
	var isin, symbol, units, cost, of string
	if _, err := pgx.ForEachRow(rows, []any{&isin, &symbol, &units, &cost, &of}, func() error {
		out.Holdings = append(out.Holdings, app.RecordedHolding{Instrument: app.Instrument{ISIN: isin, Symbol: symbol}, Units: d.quantity(units), Cost: d.money(cost, d.currency(of))})
		return nil
	}); err != nil {
		return fmt.Errorf("reading a review's holdings: %w", err)
	}
	return nil
}

// reading decodes stored values, keeping the first that can't be.
type reading struct{ err error }

func (d *reading) note(err error) {
	if err != nil && d.err == nil {
		d.err = err
	}
}

func (d *reading) currency(s string) kernel.Currency {
	v, err := kernel.ParseCurrency(s)
	d.note(err)
	return v
}

func (d *reading) decimal(s string) kernel.Decimal {
	v, err := kernel.ParseDecimal(s)
	d.note(err)
	return v
}

func (d *reading) date(s string) kernel.Date {
	v, err := kernel.ParseDate(s)
	d.note(err)
	return v
}

func (d *reading) quantity(s string) kernel.Quantity {
	v, err := kernel.ParseQuantity(s)
	d.note(err)
	return v
}

func (d *reading) money(s string, c kernel.Currency) kernel.Money {
	return kernel.NewMoney(d.decimal(s), c)
}
