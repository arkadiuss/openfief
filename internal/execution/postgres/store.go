// Package postgres keeps the intents, their policy decisions, orders and fills
// in PostgreSQL, in the execution schema that Migrate creates (docs/DESIGN.md
// D-55, D-249). It locks nothing itself: a fief's intents change while the
// fief's row is held (internal/fiefs/postgres.Store.Lock) or with its version.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.Store = (*Store)(nil)

// Errors of the store.
var (
	// ErrCorrupt reports stored rows that make no intent.
	ErrCorrupt = errors.New("corrupt intent rows")
	// errTooLong reports a number longer than the kernel reads back.
	errTooLong = errors.New("a number too long to store")
)

// Store keeps the intents in the execution schema. It implements app.Store.
type Store struct {
	db DB
}

// DB is what Store runs its statements on: a pool that joins the transaction a
// context carries, as the core's does. A bare *pgxpool.Pool isn't one, since an
// intent would then not be in its reservation's transaction (D-241).
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	// Join returns ctx carrying tx, which the statements run with it join.
	Join(ctx context.Context, tx pgx.Tx) context.Context
}

// New returns the store over db. Run Migrate first.
func New(db DB) *Store { return &Store{db: db} }

// uniqueViolation is the SQLSTATE of a key that is taken.
const uniqueViolation = "23505"

// violates says whether err is a taken key of the constraint named.
func violates(err error, constraint string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == uniqueViolation && pgErr.ConstraintName == constraint
}

// nums returns ds as the store writes them. One the kernel would refuse to
// read back is refused here.
func nums(ds ...kernel.Decimal) ([]string, error) {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		s := d.String()
		if len(s) > kernel.MaxDecimalBytes {
			return nil, errTooLong
		}
		out = append(out, s)
	}
	return out, nil
}

// Insert stores the intent i with its decision.
func (s *Store) Insert(ctx context.Context, i *execution.Intent, at time.Time) error {
	n, err := nums(i.Quantity.Decimal(), i.Limit.Amount())
	if err != nil {
		return err
	}
	b := &pgx.Batch{}
	b.Queue(`
		INSERT INTO execution.intent (
			intent_id, fief_id, origin, side, isin, symbol, units, limit_price, currency, thesis_version, state, route, submitted_at, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)`,
		string(i.ID), string(i.Fief), string(i.Origin), string(i.Side), i.Instrument.ISIN.String(), i.Instrument.Symbol, n[0], n[1],
		i.Limit.Currency().String(), i.ThesisVersion, string(i.State), string(i.Route), at)
	rules := make([]string, 0, len(i.Decision.Rules))
	for _, r := range i.Decision.Rules {
		rules = append(rules, string(r))
	}
	b.Queue(`
		INSERT INTO execution.policy_decision (intent_id, outcome, rules, policy_version, reservation_id, decided_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)`,
		string(i.ID), string(i.Decision.Outcome), rules, i.Decision.PolicyVersion, string(i.Decision.Reservation), at)
	err = s.send(ctx, b)
	if violates(err, "intent_pkey") {
		return app.ErrIntentExists
	}
	return err
}

// Fief returns the fief of the intent id.
func (s *Store) Fief(ctx context.Context, id execution.IntentID) (fiefs.ID, error) {
	var fief string
	err := s.db.QueryRow(ctx, "SELECT fief_id FROM execution.intent WHERE intent_id = $1", string(id)).Scan(&fief)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrUnknownIntent
	}
	if err != nil {
		return "", fmt.Errorf("reading the intent's fief: %w", err)
	}
	return fiefs.ID(fief), nil
}

// SubmittedSince returns when the fief's agent submitted each intent since from.
func (s *Store) SubmittedSince(ctx context.Context, fief fiefs.ID, from time.Time) ([]time.Time, error) {
	rows, err := s.db.Query(ctx, `
		SELECT submitted_at FROM execution.intent WHERE fief_id = $1 AND submitted_at >= $2 AND origin = 'agent' ORDER BY submitted_at`,
		string(fief), from)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	return out, nil
}

// Save stores where p's intent and order are now, and the order's new fills.
func (s *Store) Save(ctx context.Context, p *app.Placed, at time.Time) error {
	b := &pgx.Batch{}
	b.Queue("UPDATE execution.intent SET state = $2, route = $3, changed_at = $4 WHERE intent_id = $1",
		string(p.Intent.ID), string(p.Intent.State), string(p.Intent.Route), at)
	if p.Order != nil {
		if err := s.queueOrder(ctx, b, p.Order, at); err != nil {
			return err
		}
	}
	err := s.send(ctx, b)
	if violates(err, "fill_pkey") {
		return fiefsapp.ErrFillElsewhere
	}
	return err
}

// KeepUnbooked adds u, unless its intent has a row of that fill.
func (s *Store) KeepUnbooked(ctx context.Context, u *app.UnbookedFill, at time.Time) (bool, error) {
	i, f := &u.Intent, &u.Fill
	n, err := nums(f.Quantity.Decimal(), f.Price.Amount(), f.Fee.Amount())
	if err != nil {
		return false, err
	}
	tag, err := s.db.Exec(ctx, `
		INSERT INTO execution.unbooked_fill (
			account_id, execution_id, intent_id, why, fief_id, broker_order_id, side, isin, symbol, units, price, fee, currency, filled_at, kept_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (account_id, execution_id, intent_id) DO NOTHING`,
		string(u.Account), string(f.ID), string(i.ID), string(u.Why), string(i.Fief), string(u.Order), string(i.Side),
		i.Instrument.ISIN.String(), i.Instrument.Symbol, n[0], n[1], n[2], f.Price.Currency().String(), f.At, at)
	if err != nil {
		return false, fmt.Errorf("writing the fill: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// readIntents reads intents with their decision, order and fills. Numbers are
// read as text: they are exact, and JSON's aren't.
const readIntents = `
	SELECT i.intent_id, i.fief_id, i.origin, i.side, i.isin, i.symbol, i.units::text, i.limit_price::text, i.currency, i.thesis_version, i.state, i.route,
		d.outcome, d.rules, d.policy_version, COALESCE(d.reservation_id, ''),
		(SELECT json_build_object('account', o.account_id, 'broker', o.broker_order_id, 'units', o.units::text, 'limit', o.limit_price::text,
				'state', o.state, 'confirmed', o.confirmed_filled::text, 'forReconciler', o.for_reconciler)
			FROM execution.broker_order o WHERE o.intent_id = i.intent_id),
		(SELECT COALESCE(json_agg(json_build_object('id', f.execution_id, 'units', f.units::text, 'price', f.price::text, 'fee', f.fee::text,
				'at', f.filled_at) ORDER BY f.seq), '[]')
			FROM execution.fill f WHERE f.intent_id = i.intent_id)
	FROM execution.intent i JOIN execution.policy_decision d USING (intent_id)`

// Intent returns the intent id.
func (s *Store) Intent(ctx context.Context, id execution.IntentID) (app.Placed, error) {
	out, err := s.read(ctx, readIntents+" WHERE i.intent_id = $1", string(id))
	if err != nil {
		return app.Placed{}, err
	}
	if len(out) == 0 {
		return app.Placed{}, app.ErrUnknownIntent
	}
	return out[0], nil
}

// Open returns the fief's intents that hold a reservation, oldest first.
func (s *Store) Open(ctx context.Context, fief fiefs.ID) ([]app.Placed, error) {
	return s.read(ctx, readIntents+`
		WHERE i.fief_id = $1 AND i.state IN ('reserved', 'awaiting_approval', 'routed')
			AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id AND o.state IN ('committed', 'reconciled'))
		ORDER BY i.submitted_at, i.intent_id`, string(fief))
}

// send runs the statements of b in the transaction ctx carries.
func (s *Store) send(ctx context.Context, b *pgx.Batch) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return fmt.Errorf("writing the intent: %w", err)
	}
	return nil
}

// queueOrder queues the order o and those of its fills that aren't stored yet.
func (s *Store) queueOrder(ctx context.Context, b *pgx.Batch, o *execution.Order, at time.Time) error {
	n, err := nums(o.Quantity.Decimal(), o.Limit.Amount(), o.ConfirmedFilled.Decimal())
	if err != nil {
		return err
	}
	b.Queue(`
		INSERT INTO execution.broker_order (
			intent_id, account_id, broker_order_id, units, limit_price, state, confirmed_filled, for_reconciler, created_at, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		ON CONFLICT (intent_id) DO UPDATE SET
			account_id = EXCLUDED.account_id, broker_order_id = EXCLUDED.broker_order_id,
			state = EXCLUDED.state, confirmed_filled = EXCLUDED.confirmed_filled, for_reconciler = EXCLUDED.for_reconciler, changed_at = EXCLUDED.changed_at`,
		string(o.Intent), string(o.Account), string(o.BrokerID), n[0], n[1], string(o.State), n[2], o.ForReconciler, at)
	var stored int
	if err := s.db.QueryRow(ctx, "SELECT count(*) FROM execution.fill WHERE intent_id = $1", string(o.Intent)).Scan(&stored); err != nil {
		return fmt.Errorf("counting the order's fills: %w", err)
	}
	for j := stored; j < len(o.Fills); j++ {
		f := &o.Fills[j]
		n, err := nums(f.Quantity.Decimal(), f.Price.Amount(), f.Fee.Amount())
		if err != nil {
			return err
		}
		b.Queue(`
			INSERT INTO execution.fill (account_id, execution_id, intent_id, seq, units, price, fee, filled_at, booked_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			string(o.Account), string(f.ID), string(o.Intent), j+1, n[0], n[1], n[2], f.At, at)
	}
	return nil
}

// read runs a query of readIntents.
func (s *Store) read(ctx context.Context, sql string, args ...any) ([]app.Placed, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("reading intents: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanIntent)
	if err != nil {
		return nil, fmt.Errorf("reading intents: %w", err)
	}
	out := make([]app.Placed, 0, len(found))
	for i := range found {
		p, err := found[i].placed()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrCorrupt, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// intentRow is an intent as readIntents returns it.
type intentRow struct {
	id, fief, origin, side, isin, symbol, units, limit, currency string
	thesisVersion                                                int
	state, route                                                 string
	outcome                                                      string
	rules                                                        []execution.RuleID
	policyVersion, reservation                                   string
	order                                                        *orderRow
	fills                                                        []fillRow
}

type orderRow struct {
	Account       string `json:"account"`
	Broker        string `json:"broker"`
	Units         string `json:"units"`
	Limit         string `json:"limit"`
	State         string `json:"state"`
	Confirmed     string `json:"confirmed"`
	ForReconciler bool   `json:"forReconciler"`
}

type fillRow struct {
	ID    string    `json:"id"`
	Units string    `json:"units"`
	Price string    `json:"price"`
	Fee   string    `json:"fee"`
	At    time.Time `json:"at"`
}

func scanIntent(row pgx.CollectableRow) (intentRow, error) {
	var r intentRow
	err := row.Scan(&r.id, &r.fief, &r.origin, &r.side, &r.isin, &r.symbol, &r.units, &r.limit, &r.currency, &r.thesisVersion, &r.state, &r.route,
		&r.outcome, &r.rules, &r.policyVersion, &r.reservation, &r.order, &r.fills)
	if err != nil {
		return intentRow{}, fmt.Errorf("scanning an intent: %w", err)
	}
	return r, nil
}

// placed decodes the row.
func (r *intentRow) placed() (app.Placed, error) {
	d := &decoder{}
	d.currency = decode(d, r.currency, kernel.ParseCurrency)
	p := app.Placed{Intent: execution.Intent{
		Request: execution.Request{
			ID: execution.IntentID(r.id), Fief: fiefs.ID(r.fief), Side: execution.Side(r.side), ThesisVersion: r.thesisVersion,
			Instrument: ledger.Instrument{ISIN: decode(d, r.isin, ledger.ParseISIN), Symbol: r.symbol},
			Quantity:   decode(d, r.units, kernel.ParseQuantity), Limit: d.money(r.limit),
		},
		Origin: execution.Origin(r.origin), State: execution.State(r.state), Route: execution.Route(r.route),
		Decision: execution.PolicyDecision{
			Outcome: execution.Outcome(r.outcome), Rules: r.rules, PolicyVersion: r.policyVersion, Reservation: fiefs.ReservationID(r.reservation),
		},
	}}
	if o := r.order; o != nil {
		p.Order = &execution.Order{
			Intent: p.Intent.ID, Side: p.Intent.Side, BrokerID: execution.BrokerOrderID(o.Broker), Account: ledger.AccountID(o.Account),
			Quantity: decode(d, o.Units, kernel.ParseQuantity), Limit: d.money(o.Limit), State: execution.OrderState(o.State),
			ConfirmedFilled: decode(d, o.Confirmed, kernel.ParseQuantity), ForReconciler: o.ForReconciler,
		}
		for _, f := range r.fills {
			p.Order.Fills = append(p.Order.Fills, execution.Fill{
				ID: fiefs.FillID(f.ID), Quantity: decode(d, f.Units, kernel.ParseQuantity), Price: d.money(f.Price), Fee: d.money(f.Fee), At: f.At.UTC(),
			})
		}
	}
	return p, d.err
}

// decoder decodes an intent's values and keeps the first error.
type decoder struct {
	currency kernel.Currency
	err      error
}

// decode returns parse of s, and keeps its error.
func decode[T any](d *decoder, s string, parse func(string) (T, error)) T { //nolint:ireturn // T is a value of the kernel or the domain, never an interface
	out, err := parse(s)
	if err != nil && d.err == nil {
		d.err = err
	}
	return out
}

// money returns s in the intent's currency.
func (d *decoder) money(s string) kernel.Money {
	return kernel.NewMoney(decode(d, s, kernel.ParseDecimal), d.currency)
}
