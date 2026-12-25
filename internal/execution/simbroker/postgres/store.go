package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ simbroker.Store = (*Store)(nil)

// ErrNotDemo reports a database without the demo's marker, in which the simulated
// broker does nothing (D-68).
var ErrNotDemo = errors.New("the database doesn't carry the demo's marker")

// ErrOtherSeed reports a demo loaded with another seed than the one the broker's prices
// are made with: it would fill orders at prices that the demo doesn't show.
var ErrOtherSeed = errors.New("the demo was loaded with another seed than the broker's prices")

// DB is what Store begins its transactions on, each its own: a *pgxpool.Pool.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Store keeps the simulated broker's accounts in the simbroker schema. It
// implements simbroker.Store.
type Store struct {
	db   DB
	seed uint64
}

// New returns the store over db for a broker whose prices are made with the seed. Run
// Migrate first.
func New(db DB, seed uint64) *Store { return &Store{db: db, seed: seed} }

// Now returns the database's clock (simbroker.Store).
func (s *Store) Now(ctx context.Context) (time.Time, error) {
	var at time.Time
	err := s.do(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil {
			return fmt.Errorf("asking the database for its time: %w", err)
		}
		return nil
	})
	return at.UTC(), err
}

// Open adds the account, unless it is there (simbroker.Store).
func (s *Store) Open(ctx context.Context, a *simbroker.State) (*simbroker.State, error) {
	var out *simbroker.State
	err := s.do(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO simbroker.account (account_id, currency, opening_cash, cash, fee, opened_at, clock_at, through)
			VALUES ($1, $2, $3::text::numeric, $4::text::numeric, $5::text::numeric, $6, $7, $8::text::date) ON CONFLICT (account_id) DO NOTHING`,
			string(a.Account), a.Cash.Currency().String(), a.Opening.Amount().String(), a.Cash.Amount().String(), a.Fee.Amount().String(),
			a.Opened, a.Clock, a.Through.String())
		if err != nil {
			return fmt.Errorf("adding the account: %w", err)
		}
		out, err = load(ctx, tx, a.Account)
		return err
	})
	return out, err
}

// Change has do change the account while its row is locked, and keeps what it changed
// (simbroker.Store).
func (s *Store) Change(ctx context.Context, account ledger.AccountID, do func(*simbroker.State) error) error {
	return s.do(ctx, func(tx pgx.Tx) error {
		a, err := load(ctx, tx, account)
		if err != nil {
			return err
		}
		if err := do(a); err != nil {
			return err
		}
		return save(ctx, tx, a)
	})
}

// Orders returns the account's orders under the references (simbroker.Store).
func (s *Store) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]simbroker.Order, error) {
	names := make([]string, 0, len(refs))
	for _, r := range refs {
		names = append(names, string(r))
	}
	var out []simbroker.Order
	err := s.do(ctx, func(tx pgx.Tx) error {
		var err error
		out, err = orders(ctx, tx, "o.account_id = $1 AND o.client_ref = ANY($2) AND o.client_ref <> ''", string(account), names)
		return err
	})
	return out, err
}

// Events returns the account's events after the first n (simbroker.Store).
func (s *Store) Events(ctx context.Context, account ledger.AccountID, n int64) ([]app.BrokerEvent, error) {
	var out []app.BrokerEvent
	err := s.do(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT e.kind, coalesce(e.order_id, ''), e.client_ref, e.units::text, e.limit_price::text, e.currency, e.filled::text, e.reference, e.at,
				f.fill_id, f.units::text, f.price::text, f.fee::text, f.filled_at,
				o.isin, o.symbol, o.side
			FROM simbroker.event e LEFT JOIN simbroker.broker_order o ON o.order_id = e.order_id LEFT JOIN simbroker.fill f ON f.order_id = e.order_id AND e.kind = 'fill'
			WHERE e.account_id = $1 AND e.seq > $2 ORDER BY e.seq`, string(account), n)
		if err != nil {
			return fmt.Errorf("reading events: %w", err)
		}
		if out, err = pgx.CollectRows(rows, scanEvent); err != nil {
			return fmt.Errorf("reading events: %w", err)
		}
		return nil
	})
	return out, err
}

// do runs f in a transaction of its own on a demo that was loaded with the store's seed.
func (s *Store) do(ctx context.Context, f func(tx pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		seed, err := onDemo(ctx, tx)
		if err != nil {
			return err
		}
		if seed != strconv.FormatUint(s.seed, 10) {
			return ErrOtherSeed
		}
		return f(tx)
	})
	if err != nil {
		return fmt.Errorf("the simulated broker's records: %w", err)
	}
	return nil
}

// onDemo returns the seed that the demo's marker names. The marker then stays as it is
// until tx ends. It fails with ErrNotDemo on a database without one.
func onDemo(ctx context.Context, tx pgx.Tx) (string, error) {
	var there bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('demo.marker') IS NOT NULL").Scan(&there); err != nil {
		return "", fmt.Errorf("looking for the demo marker: %w", err)
	}
	if !there {
		return "", ErrNotDemo
	}
	var seed string
	err := tx.QueryRow(ctx, "SELECT seed FROM demo.marker WHERE demo FOR SHARE").Scan(&seed)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotDemo
	}
	if err != nil {
		return "", fmt.Errorf("reading the demo marker: %w", err)
	}
	return seed, nil
}

// load returns the account with its holdings and working orders, locked until tx
// ends.
func load(ctx context.Context, tx pgx.Tx, account ledger.AccountID) (*simbroker.State, error) {
	var currency, opening, cash, fee, through string
	a := &simbroker.State{Account: account}
	err := tx.QueryRow(ctx, `
		SELECT stream, currency, opening_cash::text, cash::text, fee::text, opened_at, clock_at, through::text, orders, events
		FROM simbroker.account WHERE account_id = $1 FOR UPDATE`, string(account)).
		Scan(&a.Stream, &currency, &opening, &cash, &fee, &a.Opened, &a.Clock, &through, &a.Orders, &a.Events)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, simbroker.ErrNoAccount
	}
	if err != nil {
		return nil, fmt.Errorf("reading the account: %w", err)
	}
	d := &decoder{}
	a.Opening, a.Cash, a.Fee = d.money(opening, currency), d.money(cash, currency), d.money(fee, currency)
	a.Opened, a.Clock, a.Through = a.Opened.UTC(), a.Clock.UTC(), decode(d, through, kernel.ParseDate)
	if d.err != nil {
		return nil, d.err
	}
	if a.Units, err = holdings(ctx, tx, account); err != nil {
		return nil, err
	}
	if a.Working, err = orders(ctx, tx, "o.account_id = $1 AND o.state = 'open'", string(account)); err != nil {
		return nil, err
	}
	return a, nil
}

// holdings returns the units the account holds.
func holdings(ctx context.Context, tx pgx.Tx, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	rows, err := tx.Query(ctx, "SELECT isin, symbol, units::text FROM simbroker.holding WHERE account_id = $1", string(account))
	if err != nil {
		return nil, fmt.Errorf("reading the holdings: %w", err)
	}
	var isin, symbol, units string
	out, d := map[ledger.Instrument]kernel.Quantity{}, &decoder{}
	if _, err = pgx.ForEachRow(rows, []any{&isin, &symbol, &units}, func() error {
		out[ledger.Instrument{ISIN: decode(d, isin, ledger.ParseISIN), Symbol: symbol}] = decode(d, units, kernel.ParseQuantity)
		return d.err
	}); err != nil {
		return nil, fmt.Errorf("reading the holdings: %w", err)
	}
	return out, nil
}

// orders returns the orders that where picks, as they were placed.
func orders(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]simbroker.Order, error) {
	rows, err := tx.Query(ctx, `
		SELECT o.order_id, o.client_ref, o.isin, o.symbol, o.side, o.units::text, o.limit_price::text, a.currency, o.filled::text, o.state, o.placed_at
		FROM simbroker.broker_order o JOIN simbroker.account a USING (account_id) WHERE `+where+" ORDER BY o.number", args...)
	if err != nil {
		return nil, fmt.Errorf("reading orders: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanOrder)
	if err != nil {
		return nil, fmt.Errorf("reading orders: %w", err)
	}
	return out, nil
}

// scanOrder reads one row of orders.
func scanOrder(row pgx.CollectableRow) (simbroker.Order, error) {
	var (
		o                                    simbroker.Order
		isin, units, limit, currency, filled string
	)
	if err := row.Scan(&o.ID, &o.Ref, &isin, &o.Instrument.Symbol, &o.Side, &units, &limit, &currency, &filled, &o.State, &o.Placed); err != nil {
		return simbroker.Order{}, fmt.Errorf("scanning an order: %w", err)
	}
	d := &decoder{}
	o.Instrument.ISIN, o.Placed = decode(d, isin, ledger.ParseISIN), o.Placed.UTC()
	o.Quantity, o.Filled, o.Limit = decode(d, units, kernel.ParseQuantity), decode(d, filled, kernel.ParseQuantity), d.money(limit, currency)
	return o, d.err
}

// scanEvent reads one row of Events.
func scanEvent(row pgx.CollectableRow) (app.BrokerEvent, error) {
	var (
		e                              app.BrokerEvent
		units, limit, currency, filled string
		id, filledUnits, price, fee    *string
		isin, symbol, side             *string
		at                             *time.Time
	)
	if err := row.Scan(&e.Kind, &e.BrokerID, &e.Ref, &units, &limit, &currency, &filled, &e.Reference, &e.At, &id, &filledUnits, &price, &fee, &at, &isin, &symbol, &side); err != nil {
		return app.BrokerEvent{}, fmt.Errorf("scanning an event: %w", err)
	}
	d := &decoder{}
	e.Quantity, e.Limit, e.Filled, e.At = decode(d, units, kernel.ParseQuantity), d.money(limit, currency), decode(d, filled, kernel.ParseQuantity), e.At.UTC()
	if isin != nil {
		e.Instrument, e.Side = ledger.Instrument{ISIN: decode(d, *isin, ledger.ParseISIN), Symbol: *symbol}, execution.Side(*side)
	}
	if id != nil {
		e.Fill = execution.Fill{
			ID: fiefs.FillID(*id), Quantity: decode(d, *filledUnits, kernel.ParseQuantity), Price: d.money(*price, currency), Fee: d.money(*fee, currency), At: at.UTC(),
		}
	}
	return e, d.err
}

// save keeps the account, the orders that changed and what it reports, in one round
// trip.
func save(ctx context.Context, tx pgx.Tx, a *simbroker.State) error {
	b := &pgx.Batch{}
	b.Queue(`UPDATE simbroker.account SET cash = $2::text::numeric, clock_at = $3, through = $4::text::date, orders = $5, events = $6 WHERE account_id = $1`,
		string(a.Account), a.Cash.Amount().String(), a.Clock, a.Through.String(), a.Orders, a.Events+int64(len(a.News)))
	if len(a.Changed) > 0 {
		for in, units := range a.Units {
			b.Queue(`INSERT INTO simbroker.holding (account_id, isin, symbol, units) VALUES ($1, $2, $3, $4::text::numeric)
				ON CONFLICT (account_id, isin, symbol) DO UPDATE SET units = EXCLUDED.units`, string(a.Account), in.ISIN.String(), in.Symbol, units.String())
		}
	}
	for i := range a.Changed {
		o := &a.Changed[i]
		b.Queue(`INSERT INTO simbroker.broker_order (order_id, account_id, client_ref, isin, symbol, side, units, limit_price, filled, state, placed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7::text::numeric, $8::text::numeric, $9::text::numeric, $10, $11)
			ON CONFLICT (order_id) DO UPDATE SET filled = EXCLUDED.filled, state = EXCLUDED.state`,
			string(o.ID), string(a.Account), string(o.Ref), o.Instrument.ISIN.String(), o.Instrument.Symbol, string(o.Side),
			o.Quantity.String(), o.Limit.Amount().String(), o.Filled.String(), string(o.State), o.Placed)
	}
	for i := range a.News {
		queueEvent(b, a.Account, a.Events+int64(i)+1, &a.News[i])
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("keeping the account: %w", err)
	}
	return nil
}

// queueEvent has the event kept, with its fill.
func queueEvent(b *pgx.Batch, account ledger.AccountID, seq int64, e *app.BrokerEvent) {
	if e.Kind == app.EventFill {
		b.Queue(`INSERT INTO simbroker.fill (order_id, fill_id, units, price, fee, filled_at)
			VALUES ($1, $2, $3::text::numeric, $4::text::numeric, $5::text::numeric, $6)`,
			string(e.BrokerID), string(e.Fill.ID), e.Fill.Quantity.String(), e.Fill.Price.Amount().String(), e.Fill.Fee.Amount().String(), e.Fill.At)
	}
	b.Queue(`INSERT INTO simbroker.event (account_id, seq, kind, order_id, client_ref, units, limit_price, currency, filled, reference, at)
		VALUES ($1, $2, $3, nullif($4, ''), $5, $6::text::numeric, $7::text::numeric, $8, $9::text::numeric, $10, $11)`,
		string(account), seq, string(e.Kind), string(e.BrokerID), string(e.Ref), e.Quantity.String(), e.Limit.Amount().String(), e.Limit.Currency().String(),
		e.Filled.String(), e.Reference, e.At)
}

// decoder decodes stored values and keeps the first error.
type decoder struct {
	err error
}

// decode returns parse of s, and keeps its error.
func decode[T any](d *decoder, s string, parse func(string) (T, error)) T { //nolint:ireturn // T is a value of the kernel or the ledger, never an interface
	out, err := parse(s)
	if err != nil && d.err == nil {
		d.err = err
	}
	return out
}

// money returns the amount in the currency, which is empty for an order that named
// none.
func (d *decoder) money(amount, currency string) kernel.Money {
	var in kernel.Currency
	if currency != "" {
		in = decode(d, currency, kernel.ParseCurrency)
	}
	return kernel.NewMoney(decode(d, amount, kernel.ParseDecimal), in)
}
