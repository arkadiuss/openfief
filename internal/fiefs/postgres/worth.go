package postgres

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.ValueStore = (*Store)(nil)

// queueBook queues what the fief has after c, if c changed it.
func queueBook(b *pgx.Batch, c *app.Change) error {
	book := c.Booked()
	if book == nil {
		return nil
	}
	cash, err := num(book.Cash.Amount())
	if err != nil {
		return err
	}
	held := slices.SortedFunc(maps.Keys(book.Units), func(x, y ledger.Instrument) int { return cmp.Compare(x.String(), y.String()) })
	isins, symbols, units := make([]string, 0, len(held)), make([]string, 0, len(held)), make([]string, 0, len(held))
	for _, in := range held {
		n, err := num(book.Units[in].Decimal())
		if err != nil {
			return err
		}
		isins, symbols, units = append(isins, in.ISIN.String()), append(symbols, in.Symbol), append(units, n)
	}
	b.Queue(`
		INSERT INTO fiefs.book (fief_id, version, at, execution_id, cash, isins, symbols, units)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8::text[]::numeric[]::fiefs.units[])`,
		string(c.Next.ID), c.Was.Version+1, book.At, string(book.Fill), cash, isins, symbols, units)
	return nil
}

// readValueHistory reads all that a fief's peak follows from in one statement, so it is all of
// one moment.
const readValueHistory = `
	SELECT f.currency, o.amount::text, o.at,
		GREATEST(o.at, (SELECT max(d.decided_at) FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event = 'reapprove')),
		(SELECT COALESCE(json_agg(json_build_object('at', b.at, 'fill', COALESCE(b.execution_id, ''), 'cash', b.cash::text,
				'isins', b.isins, 'symbols', b.symbols, 'units', b.units::text[]) ORDER BY b.version), '[]')
			FROM fiefs.book b WHERE b.fief_id = f.fief_id),
		(SELECT COALESCE(json_agg(json_build_object('id', c.flow_id, 'at', c.at, 'before', v.value_before::text,
				'after', v.value_after::text, 'peak', v.peak_after::text) ORDER BY c.flow_id), '[]')
			FROM fiefs.cash_flow c LEFT JOIN fiefs.flow_value v USING (flow_id) WHERE c.fief_id = f.fief_id AND c.moves_value),
		(SELECT COALESCE(json_agg(json_build_object('day', d.day::text, 'value', d.value::text) ORDER BY d.day), '[]')
			FROM fiefs.day_value d WHERE d.fief_id = f.fief_id)
	FROM fiefs.fief f LEFT JOIN fiefs.cash_flow o ON o.fief_id = f.fief_id AND o.kind = 'opened'
	WHERE f.fief_id = $1`

type bookRow struct {
	At      time.Time `json:"at"`
	Fill    string    `json:"fill"`
	Cash    string    `json:"cash"`
	ISINs   []string  `json:"isins"`
	Symbols []string  `json:"symbols"`
	Units   []string  `json:"units"`
}

type flowRow struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	Before *string   `json:"before"`
	After  string    `json:"after"`
	Peak   string    `json:"peak"`
}

type dayRow struct {
	Day   string `json:"day"`
	Value string `json:"value"`
}

// ValueHistory reads the fief's, or fails with app.ErrUnknownFief when there is none and with
// app.ErrCorrupt when its rows make none.
func (s *Store) ValueHistory(ctx context.Context, id fiefs.ID) (app.ValueHistory, error) {
	var (
		currency            string
		opened              *string
		openedAt, activeFor *time.Time
		books               []bookRow
		flows               []flowRow
		days                []dayRow
	)
	err := s.db.QueryRow(ctx, readValueHistory, string(id)).Scan(&currency, &opened, &openedAt, &activeFor, &books, &flows, &days)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ValueHistory{}, app.ErrUnknownFief
	}
	if err != nil {
		return app.ValueHistory{}, fmt.Errorf("reading the fief's history: %w", asCorrupt(err))
	}
	if opened == nil {
		return app.ValueHistory{}, nil
	}
	d := &decoder{}
	d.currency = decode(d, currency, kernel.ParseCurrency)
	out := app.ValueHistory{Opened: d.money(*opened), OpenedAt: openedAt.UTC(), ActiveSince: activeFor.UTC()}
	for i := range books {
		out.Books = append(out.Books, books[i].book(d))
	}
	for i := range flows {
		out.Flows = append(out.Flows, flows[i].flow(d))
	}
	for _, r := range days {
		out.Days = append(out.Days, app.DayValue{Day: decode(d, r.Day, kernel.ParseDate), Value: d.money(r.Value)})
	}
	if d.err != nil {
		return app.ValueHistory{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return out, nil
}

// book decodes the row. The table sees to it that its lists are as long as each other.
func (r *bookRow) book(d *decoder) app.StoredBook {
	out := app.StoredBook{At: r.At.UTC(), Fill: fiefs.FillID(r.Fill), Book: fiefs.Book{Cash: d.money(r.Cash), Units: map[ledger.Instrument]kernel.Quantity{}}}
	for i := range r.ISINs {
		out.Units[d.instrument(r.ISINs[i], r.Symbols[i])] = d.units(r.Units[i])
	}
	return out
}

// flow decodes the row, without a value for one that waits for it.
func (r *flowRow) flow(d *decoder) app.ValuedFlow {
	out := app.ValuedFlow{ID: app.FlowID(r.ID), At: r.At.UTC()}
	if r.Before != nil {
		out.Value = &app.FlowValue{Before: d.money(*r.Before), After: d.money(r.After), Peak: d.money(r.Peak)}
	}
	return out
}

// SaveDayValues adds a row for each day. One for a day that has a value fails: the caller
// holds the fief, so nothing else gave it one.
func (s *Store) SaveDayValues(ctx context.Context, fief fiefs.ID, days []app.DayValue, at time.Time) error {
	b := &pgx.Batch{}
	for i := range days {
		n, err := num(days[i].Value.Amount())
		if err != nil {
			return err
		}
		b.Queue("INSERT INTO fiefs.day_value (fief_id, day, value, valued_at) VALUES ($1, $2, $3, $4)", string(fief), days[i].Day.String(), n, at)
	}
	return s.send(ctx, b)
}
