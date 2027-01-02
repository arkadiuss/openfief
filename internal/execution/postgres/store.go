// Package postgres keeps the intents, their policy decisions, orders and fills
// in PostgreSQL, in the execution schema that Migrate creates (docs/DESIGN.md
// D-55, D-249). It locks nothing itself: a fief's intents change while the
// fief's row is held (internal/fiefs/postgres.Store.Lock) or with its version.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

var (
	_ app.Store          = (*Store)(nil)
	_ fiefsapp.KeptFills = (*Store)(nil)
)

// errTooLong reports a number longer than the kernel reads back.
var errTooLong = errors.New("a number too long to store")

// errConfirmed reports an order that doesn't say what its last confirmation does.
var errConfirmed = errors.New("the order and its last confirmation disagree")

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

// constraintClass is the class of the SQLSTATEs of a constraint or a trigger
// that refuses a row.
const constraintClass = "23"

// asCorrupt returns err as app.ErrCorrupt when it is the rows' fault, and not the
// database's: they don't fit the values they are read into, or a constraint
// refuses what the domain made of them.
func asCorrupt(err error) error {
	pgErr, refused := errors.AsType[*pgconn.PgError](err)
	_, unfit := errors.AsType[pgx.ScanArgError](err)
	if unfit || (refused && strings.HasPrefix(pgErr.Code, constraintClass)) {
		return fmt.Errorf("%w: %w", app.ErrCorrupt, err)
	}
	return err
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

// totalOf returns the total that the report of f says, nil when it gives the price.
func totalOf(f *execution.Fill) (*string, error) {
	if f.Total.Currency().IsZero() {
		return nil, nil //nolint:nilnil // the function says nil for none
	}
	n, err := nums(f.Total.Amount())
	if err != nil {
		return nil, err
	}
	return &n[0], nil
}

// names returns the IDs as the database takes them, never nil.
func names[T ~string](ids []T) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// nullTime returns at, or nil for none.
func nullTime(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}

// timeOf is the reverse of nullTime.
func timeOf(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return at.UTC()
}

// Insert stores the intent of added with its decision.
func (s *Store) Insert(ctx context.Context, added *app.NewIntent, at time.Time) error {
	i := &added.Intent
	var fee *string
	if !added.MaxFee.Currency().IsZero() {
		f, err := nums(added.MaxFee.Amount())
		if err != nil {
			return err
		}
		fee = &f[0]
	}
	n, err := nums(i.Quantity.Decimal(), i.Limit.Amount())
	if err != nil {
		return err
	}
	quote, err := bandOf(&i.Decision)
	if err != nil {
		return err
	}
	b := &pgx.Batch{}
	b.Queue(`
		INSERT INTO execution.intent (
			intent_id, fief_id, origin, side, isin, symbol, units, limit_price, currency, thesis_version, state, route, submitted_at, changed_at,
			expires_at, max_fee, install_uid, wake_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13, $14, $15, NULLIF($16, ''), NULLIF($17::bigint, 0))`,
		string(i.ID), string(i.Fief), string(i.Origin), string(i.Side), i.Instrument.ISIN.String(), i.Instrument.Symbol, n[0], n[1],
		i.Limit.Currency().String(), i.ThesisVersion, string(i.State), string(i.Route), at, nullTime(added.ExpiresAt), fee, added.Install, added.Wake)
	b.Queue(`
		INSERT INTO execution.policy_decision (
			intent_id, outcome, rules, policy_version, reservation_id, decided_at, band_price, band_currency, band_basis, band_age_days, band_tick)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9, $10, $11)`,
		string(i.ID), string(i.Decision.Outcome), names(i.Decision.Rules), i.Decision.PolicyVersion, string(i.Decision.Reservation), at,
		quote.price, quote.currency, quote.basis, quote.age, quote.tick)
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

// Save stores where p's intent and order are now, the intent's routing decision
// and the order's new fills and confirmations.
func (s *Store) Save(ctx context.Context, p *app.Placed, at time.Time) error {
	b := &pgx.Batch{}
	b.Queue("UPDATE execution.intent SET state = $2, route = $3, changed_at = $4 WHERE intent_id = $1",
		string(p.Intent.ID), string(p.Intent.State), string(p.Intent.Route), at)
	if err := queueRouting(b, p, at); err != nil {
		return err
	}
	if p.Order != nil {
		if err := s.queueOrder(ctx, b, p.Order, at); err != nil {
			return err
		}
	}
	err := s.send(ctx, b)
	switch {
	case violates(err, "routing_decision_approval"):
		return fiefsapp.ErrApprovalUsed
	case violates(err, "fill_pkey"):
		return fiefsapp.ErrFillElsewhere
	case violates(err, "broker_order_broker_id"):
		return fmt.Errorf("%w: the broker's order is another intent's", execution.ErrInvalidOrder)
	}
	return asCorrupt(err)
}

// queueRouting queues the intent's routing decision, if it has one that isn't
// stored yet.
func queueRouting(b *pgx.Batch, p *app.Placed, at time.Time) error {
	i, d := &p.Intent, &p.Intent.RoutingDecision
	if d.Outcome == "" {
		return nil
	}
	quote, err := bandOf(d)
	if err != nil {
		return err
	}
	b.Queue(`
		INSERT INTO execution.routing_decision (
			intent_id, outcome, rules, policy_version, decided_at, band_price, band_currency, band_basis, band_age_days, band_tick, approval_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, '')) ON CONFLICT (intent_id) DO NOTHING`,
		string(i.ID), string(d.Outcome), names(d.Rules), d.PolicyVersion, at, quote.price, quote.currency, quote.basis, quote.age, quote.tick,
		string(p.Approval))
	return nil
}

// band is the quote of a decision's price band as its columns have it, all nil
// when it judged none.
type band struct {
	price, currency, basis *string
	age                    *int
	tick                   *string
}

// bandOf returns the columns of d's quote.
func bandOf(d *execution.PolicyDecision) (band, error) {
	q := &d.BandQuote
	if q.Basis == "" {
		return band{}, nil
	}
	n, err := nums(q.Price.Amount(), q.Tick)
	if err != nil {
		return band{}, err
	}
	currency, basis := q.Price.Currency().String(), string(q.Basis)
	return band{price: &n[0], currency: &currency, basis: &basis, age: &q.AgeTradingDays, tick: &n[1]}, nil
}

// quote decodes the columns.
func (b *band) quote(d *decoder) fiefs.Quote {
	if b.price == nil || b.currency == nil || b.basis == nil || b.age == nil || b.tick == nil {
		return fiefs.Quote{}
	}
	return fiefs.Quote{
		Price: kernel.NewMoney(decode(d, *b.price, kernel.ParseDecimal), decode(d, *b.currency, kernel.ParseCurrency)),
		Basis: fiefs.QuoteBasis(*b.basis), AgeTradingDays: *b.age, Tick: decode(d, *b.tick, kernel.ParseDecimal),
	}
}

// KeepUnbooked adds u, unless its intent has a row of that fill. One that isn't
// of a fief that is over or of an intent never routed isn't added either when the
// fill is kept for its intent with another reason, but for one kept as unreadable that
// has a better reason now, or booked already: to whatever order, but for one whose ID
// is taken or whose intent is unknown, to the order it names or its intent's. Once a fill
// is booked outside any fief, another report of it that an order of ours could take is
// added as one whose ID is taken.
func (s *Store) KeepUnbooked(ctx context.Context, u *app.UnbookedFill, at time.Time) (bool, error) {
	i, f := &u.Intent, &u.Fill
	n, err := nums(f.Quantity.Decimal(), f.Price.Amount(), f.Fee.Amount())
	if err != nil {
		return false, err
	}
	order, err := orderNums(u)
	if err != nil {
		return false, err
	}
	// The instrument is unknown while its intent can't be read.
	var isin, symbol *string
	if i.Side != "" {
		code := i.Instrument.ISIN.String()
		isin, symbol = &code, &i.Instrument.Symbol
	}
	trade := said(u.Order.Side, u.Order.Instrument)
	total, err := totalOf(f)
	if err != nil {
		return false, err
	}
	tag, err := s.db.Exec(ctx, `
		INSERT INTO execution.unbooked_fill (
			account_id, execution_id, intent_id, why, fief_id, broker_order_id, side, isin, symbol,
			units, price, fee, order_units, order_limit, currency, filled_at, kept_at, fee_currency, said_side, said_isin, said_symbol, total)
		SELECT $1, $2, $3, $4, NULLIF($5, ''), $6, NULLIF($7, ''), $8, $9,
			$10::numeric, $11::numeric, $12::numeric, $13::numeric, $14::numeric, $15, $16::timestamptz, $17::timestamptz, NULLIF($18, ''), $19, $20, $21, $22::numeric
		WHERE $4 IN ('outside_fief', 'unexplained', 'other_figures') OR NOT EXISTS (
			SELECT FROM execution.fill f JOIN execution.broker_order o USING (intent_id) WHERE f.account_id = $1 AND f.execution_id = $2
				AND ($4 NOT IN ('execution_id_taken', 'unknown_intent') OR f.intent_id = $3 OR o.broker_order_id = $6)
			UNION ALL SELECT FROM execution.unbooked_fill
				WHERE account_id = $1 AND execution_id = $2 AND intent_id = $3 AND ($4 = 'unreadable' OR why <> 'unreadable')
					AND ($4 <> 'execution_id_taken' OR NOT EXISTS (SELECT FROM execution.outside_fill WHERE account_id = $1 AND execution_id = $2)))
		ON CONFLICT DO NOTHING`,
		string(u.Order.Account), string(f.ID), string(i.ID), string(u.Why), string(i.Fief), string(u.Order.BrokerID), string(i.Side),
		isin, symbol, n[0], n[1], n[2], order[0], order[1], f.Price.Currency().String(), storable(f.At), at, f.Fee.Currency().String(),
		trade[0], trade[1], trade[2], total)
	if err != nil {
		return false, fmt.Errorf("writing the fill: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return true, nil
	}
	var same bool
	err = s.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM execution.fill f JOIN execution.broker_order o USING (intent_id)
				WHERE f.account_id = $1 AND f.execution_id = $2 AND (f.intent_id = $3 OR o.broker_order_id = $4)
			UNION ALL SELECT FROM execution.unbooked_fill WHERE account_id = $1 AND execution_id = $2 AND intent_id = $3)`,
		string(u.Order.Account), string(f.ID), string(i.ID), string(u.Order.BrokerID)).Scan(&same)
	if err != nil {
		return false, fmt.Errorf("finding the fill: %w", err)
	}
	if !same {
		return false, fiefsapp.ErrFillElsewhere
	}
	return false, nil
}

// said returns the side, the ISIN and the symbol that a report names, each nil when it
// names none.
func said(side execution.Side, in ledger.Instrument) [3]*string {
	var out [3]*string
	if side == execution.SideBuy || side == execution.SideSell {
		text := string(side)
		out[0] = &text
	}
	if in.Validate() == nil {
		code := in.ISIN.String()
		out[1], out[2] = &code, &in.Symbol
	}
	return out
}

// lastYear is the last one a report's time is stored of: the four digits a date has.
const lastYear = 9999

// storable returns the time a broker reported, or nil for none and for one of no
// year there is, which is left out rather than losing the fill.
func storable(at time.Time) *time.Time {
	if y := at.UTC().Year(); y < 1 || y > lastYear {
		return nil
	}
	return nullTime(at)
}

// orderNums returns the quantity and the limit price that the report of u names,
// each nil when it is no amount in the fill's currency.
func orderNums(u *app.UnbookedFill) ([2]*string, error) {
	n, err := nums(u.Order.Quantity.Decimal(), u.Order.Limit.Amount())
	if err != nil {
		return [2]*string{}, err
	}
	out := [2]*string{&n[0], &n[1]}
	if u.Order.Quantity.Sign() < 0 {
		out[0] = nil
	}
	if l := u.Order.Limit; l.Sign() < 0 || (!l.IsZero() && !l.Currency().Equal(u.Fill.Price.Currency())) {
		out[1] = nil
	}
	return out, nil
}

// Unreadable returns the fief's fills still to book once its rows are read.
func (s *Store) Unreadable(ctx context.Context, fief fiefs.ID) ([]app.UnbookedFill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT u.intent_id, u.account_id, u.broker_order_id, u.order_units::text, u.order_limit::text, u.currency,
			u.execution_id, u.units::text, u.price::text, u.fee::text, u.filled_at,
			COALESCE(u.said_side, ''), COALESCE(u.said_isin, ''), COALESCE(u.said_symbol, ''), u.total::text
		FROM execution.unbooked_fill u
		WHERE u.fief_id = $1 AND u.why = 'unreadable'
			AND NOT EXISTS (SELECT FROM execution.fill f
				WHERE f.account_id = u.account_id AND f.execution_id = u.execution_id AND f.intent_id = u.intent_id)
			AND NOT EXISTS (SELECT FROM execution.unbooked_fill x
				WHERE x.account_id = u.account_id AND x.execution_id = u.execution_id AND x.intent_id = u.intent_id AND x.why <> 'unreadable')
		ORDER BY u.filled_at, u.kept_at, u.execution_id`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the kept fills: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanUnbooked)
	if err != nil {
		return nil, fmt.Errorf("listing the kept fills: %w", asCorrupt(err))
	}
	for i := range out {
		out[i].Intent.Fief = fief
	}
	return out, nil
}

// Owners finds the order by its key, or by its broker ID alone when it names no account.
func (s *Store) Owners(ctx context.Context, o *execution.Order) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT i.fief_id FROM execution.broker_order o JOIN execution.intent i USING (intent_id)
		WHERE o.broker_order_id = $1 AND o.broker_order_id <> '' AND $2 IN ('', o.account_id)`, string(o.BrokerID), string(o.Account))
	if err != nil {
		return nil, fmt.Errorf("finding the order: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("finding the order: %w", err)
	}
	return out, nil
}

// unresolvedOf selects the names of the kept fills that may be of fief, an SQL
// expression: those kept under it, and those kept elsewhere whose report named an order
// of its, on its account or on none, but for those of which the owner said that they aren't
// the fief's. A report is done once its execution ID is booked
// for its intent or to the broker's order it named, whatever else of it was wrong, but
// for one kept for other figures than the booked fill's, which only the owner's answer
// ends; one booked to any other order may be another fill. So may one booked to an order of the ID
// it named when it named no account and several have one: only its intent tells then.
func unresolvedOf(fief string) string {
	return `
		SELECT DISTINCT u.execution_id, u.intent_id, u.broker_order_id, u.account_id
		FROM (
			SELECT execution_id, intent_id, broker_order_id, account_id, why FROM execution.unbooked_fill WHERE fief_id = ` + fief + ` AND why <> 'outside_fief'
			UNION
			SELECT k.execution_id, k.intent_id, k.broker_order_id, k.account_id, k.why
			FROM execution.intent i JOIN execution.broker_order o USING (intent_id) JOIN execution.unbooked_fill k USING (broker_order_id)
			WHERE i.fief_id = ` + fief + ` AND o.broker_order_id <> '' AND k.account_id IN ('', o.account_id) AND k.fief_id IS DISTINCT FROM ` + fief + `) u
		WHERE NOT EXISTS (SELECT FROM execution.kept_fill_answer a WHERE a.account_id = u.account_id AND a.execution_id = u.execution_id
				AND a.intent_id = u.intent_id AND a.why = u.why AND a.fief_id = ` + fief + `)
			AND (u.why = 'other_figures' OR NOT EXISTS (SELECT FROM execution.fill f JOIN execution.broker_order o USING (intent_id)
				WHERE f.execution_id = u.execution_id AND (f.intent_id = u.intent_id
					OR (o.broker_order_id = u.broker_order_id AND o.broker_order_id <> '' AND (u.account_id = f.account_id
						OR (u.account_id = '' AND 1 = (SELECT count(*) FROM execution.broker_order n WHERE n.broker_order_id = u.broker_order_id)))))))`
}

// Unresolved reads the names of the kept fills that may be the fief's (unresolvedOf).
func (s *Store) Unresolved(ctx context.Context, fief fiefs.ID) ([]app.KeptName, error) {
	rows, err := s.db.Query(ctx, unresolvedOf("$1")+" ORDER BY execution_id, intent_id, broker_order_id, account_id", string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the kept fills: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.KeptName])
	if err != nil {
		return nil, fmt.Errorf("listing the kept fills: %w", err)
	}
	return out, nil
}

// KeptFills returns the execution IDs of the fief's fills that Unresolved finds.
func (s *Store) KeptFills(ctx context.Context, fief fiefs.ID) ([]fiefs.FillID, error) {
	kept, err := s.Unresolved(ctx, fief)
	if err != nil {
		return nil, err
	}
	out := make([]fiefs.FillID, 0, len(kept))
	for i := range kept {
		out = append(out, kept[i].Fill)
	}
	return out, nil
}

// scanUnbooked reads one kept fill, all but its fief.
func scanUnbooked(row pgx.CollectableRow) (app.UnbookedFill, error) {
	var (
		intent, currency   string
		side, isin, symbol string
		o                  orderRow
		f                  fillRow
	)
	if err := row.Scan(&intent, &o.Account, &o.Broker, &o.Units, &o.Limit, &currency, &f.ID, &f.Units, &f.Price, &f.Fee, &f.At,
		&side, &isin, &symbol, &f.Total); err != nil {
		return app.UnbookedFill{}, fmt.Errorf("scanning a kept fill: %w", err)
	}
	d := &decoder{}
	d.currency = decode(d, currency, kernel.ParseCurrency)
	u := app.UnbookedFill{
		Why: app.WhyUnreadable, Intent: execution.Intent{Request: execution.Request{ID: execution.IntentID(intent)}},
		Order: execution.Order{
			BrokerID: execution.BrokerOrderID(o.Broker), Account: ledger.AccountID(o.Account),
			Quantity: decode(d, o.Units, kernel.ParseQuantity), Limit: d.money(o.Limit),
			Side: execution.Side(side), Instrument: d.instrument(isin, symbol),
		},
		Fill: f.fill(d),
	}
	if d.err != nil {
		return app.UnbookedFill{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return u, nil
}

// waiting are the states of an intent that holds a reservation and is no order yet.
const waiting = "('reserved', 'awaiting_approval')"

// Waiting reads names, states and times only.
func (s *Store) Waiting(ctx context.Context) ([]app.Waiting, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, fief_id, origin, state, submitted_at, expires_at, COALESCE(install_uid, '') FROM execution.intent
		WHERE state IN `+waiting+` ORDER BY submitted_at, intent_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting intents: %w", err)
	}
	var (
		out     []app.Waiting
		w       app.Waiting
		expires *time.Time
	)
	_, err = pgx.ForEachRow(rows, []any{&w.Intent, &w.Fief, &w.Origin, &w.State, &w.SubmittedAt, &expires, &w.Install}, func() error {
		w.SubmittedAt, w.ExpiresAt = w.SubmittedAt.UTC(), timeOf(expires)
		out = append(out, w)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the waiting intents: %w", err)
	}
	return out, nil
}

// Unrouted reads names only.
func (s *Store) Unrouted(ctx context.Context, fief fiefs.ID) ([]execution.IntentID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id FROM execution.intent
		WHERE fief_id = $1 AND origin = 'agent' AND state IN `+waiting+` ORDER BY submitted_at, intent_id`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the fief's waiting intents: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[execution.IntentID])
	if err != nil {
		return nil, fmt.Errorf("listing the fief's waiting intents: %w", err)
	}
	return out, nil
}

// Unsent reads names only, and locks nothing. The routed intents are found by an index of
// their own, however many others there are.
func (s *Store) Unsent(ctx context.Context) ([]fiefs.Approval, error) {
	rows, err := s.db.Query(ctx, `
		SELECT d.approval_ref FROM execution.intent i JOIN execution.routing_decision d USING (intent_id)
		WHERE i.state = 'routed' AND d.approval_ref IS NOT NULL
			AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id)
		ORDER BY i.submitted_at, i.intent_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the approved intents without an order: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.Approval])
	if err != nil {
		return nil, fmt.Errorf("listing the approved intents without an order: %w", err)
	}
	return out, nil
}

// readIntents reads intents with their decision, order and fills. Numbers are
// read as text: they are exact, and JSON's aren't. An intent whose decision is
// gone isn't left out: it is read as damaged.
const readIntents = `
	SELECT i.intent_id, i.fief_id, i.origin, i.side, i.isin, i.symbol, i.units::text, i.limit_price::text, i.currency, i.thesis_version, i.state, i.route,
		d.outcome, d.rules, d.policy_version, COALESCE(d.reservation_id, ''),
		d.band_price::text, d.band_currency, d.band_basis, d.band_age_days, d.band_tick::text,
		COALESCE(r.outcome, ''), r.rules, COALESCE(r.policy_version, ''),
		r.band_price::text, r.band_currency, r.band_basis, r.band_age_days, r.band_tick::text,
		COALESCE(r.approval_ref, ''), i.expires_at, COALESCE(i.install_uid, ''), COALESCE(i.wake_id, 0),
		(SELECT json_build_object('account', o.account_id, 'broker', o.broker_order_id, 'units', o.units::text, 'limit', o.limit_price::text,
				'state', o.state, 'confirmed', o.confirmed_filled::text, 'settled', o.settled, 'forReconciler', o.for_reconciler)
			FROM execution.broker_order o WHERE o.intent_id = i.intent_id),
		(SELECT COALESCE(json_agg(json_build_object('id', f.execution_id, 'units', f.units::text, 'price', f.price::text, 'fee', f.fee::text, 'total', f.total::text,
				'at', f.filled_at) ORDER BY f.seq), '[]')
			FROM execution.fill f WHERE f.intent_id = i.intent_id),
		(SELECT COALESCE(json_agg(json_build_object('filled', c.filled::text, 'reference', c.reference, 'at', c.broker_at, 'received', c.received)
				ORDER BY c.seq), '[]')
			FROM execution.confirmation c WHERE c.intent_id = i.intent_id)
	FROM execution.intent i LEFT JOIN execution.policy_decision d USING (intent_id) LEFT JOIN execution.routing_decision r USING (intent_id)`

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

// OpenOrders reads names and states only, all of them text, so no other value of
// a row can keep an order out. An order counts by its own state, whatever its
// intent says, and an intent routed with no order yet as one on its way. A kill waits for
// this, so both are found by an index of the open ones alone, however many others there are.
func (s *Store) OpenOrders(ctx context.Context, fief fiefs.ID) (app.OpenOrders, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, broker_order_id, account_id, named, origin = $2 FROM (
			SELECT i.intent_id, '' AS broker_order_id, '' AS account_id, true AS named, i.origin, i.submitted_at
			FROM execution.intent i
			WHERE i.fief_id = $1 AND i.state = 'routed' AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id)
			UNION ALL
			SELECT i.intent_id, o.broker_order_id, o.account_id, o.broker_order_id <> '' AND o.account_id <> '', i.origin, i.submitted_at
			FROM execution.broker_order o JOIN execution.intent i USING (intent_id)
			WHERE i.fief_id = $1 AND o.state IN ('working', 'partially_filled')
		) AS open
		ORDER BY submitted_at, intent_id`, string(fief), string(execution.OriginSellAll))
	if err != nil {
		return app.OpenOrders{}, fmt.Errorf("listing the open orders: %w", err)
	}
	var (
		out   app.OpenOrders
		o     app.OpenOrder
		named bool
		sale  bool
	)
	_, err = pgx.ForEachRow(rows, []any{&o.Intent, &o.Broker, &o.Account, &named, &sale}, func() error {
		switch {
		case sale:
			out.Sales = append(out.Sales, o)
		case named:
			out.Cancel = append(out.Cancel, o)
		default:
			out.NotListed = append(out.NotListed, o)
		}
		return nil
	})
	if err != nil {
		return app.OpenOrders{}, fmt.Errorf("listing the open orders: %w", err)
	}
	return out, nil
}

// ToBeCancelled reads which of the fief's orders a cancel was asked for, those that are over
// by now included.
func (s *Store) ToBeCancelled(ctx context.Context, fief fiefs.ID) ([]execution.IntentID, error) {
	return listed(ctx, s, "the orders to be cancelled", `
		SELECT i.intent_id FROM execution.intent i JOIN execution.placement p USING (intent_id) JOIN execution.cancel_request c USING (account_id, client_ref)
		WHERE i.fief_id = $1`, pgx.RowTo[execution.IntentID], string(fief))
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

// queueOrder queues the order o and those of its fills and confirmations that
// aren't stored yet.
func (s *Store) queueOrder(ctx context.Context, b *pgx.Batch, o *execution.Order, at time.Time) error {
	n, err := nums(o.Quantity.Decimal(), o.Limit.Amount(), o.ConfirmedFilled.Decimal())
	if err != nil {
		return err
	}
	b.Queue(`
		INSERT INTO execution.broker_order (
			intent_id, account_id, broker_order_id, units, limit_price, state, confirmed_filled, settled, for_reconciler, created_at, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
		ON CONFLICT (intent_id) DO UPDATE SET
			account_id = EXCLUDED.account_id, broker_order_id = EXCLUDED.broker_order_id,
			state = EXCLUDED.state, confirmed_filled = EXCLUDED.confirmed_filled,
			settled = EXCLUDED.settled, for_reconciler = EXCLUDED.for_reconciler, changed_at = EXCLUDED.changed_at`,
		string(o.Intent), string(o.Account), string(o.BrokerID), n[0], n[1], string(o.State), n[2], o.Settled, o.ForReconciler, at)
	var fills, confirmations int
	err = s.db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM execution.fill WHERE intent_id = $1), (SELECT count(*) FROM execution.confirmation WHERE intent_id = $1)`,
		string(o.Intent)).Scan(&fills, &confirmations)
	if err != nil {
		return fmt.Errorf("counting the order's fills and confirmations: %w", err)
	}
	if err := queueConfirmations(b, o, confirmations, at); err != nil {
		return err
	}
	for j := fills; j < len(o.Fills); j++ {
		f := &o.Fills[j]
		n, err := nums(f.Quantity.Decimal(), f.Price.Amount(), f.Fee.Amount())
		if err != nil {
			return err
		}
		total, err := totalOf(f)
		if err != nil {
			return err
		}
		b.Queue(`
			INSERT INTO execution.fill (account_id, execution_id, intent_id, seq, units, price, fee, filled_at, booked_at, total)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			string(o.Account), string(f.ID), string(o.Intent), j+1, n[0], n[1], n[2], f.At, at, total)
	}
	return nil
}

// queueConfirmations queues the order's confirmations but the first stored ones.
func queueConfirmations(b *pgx.Batch, o *execution.Order, stored int, at time.Time) error {
	for j := stored; j < len(o.Confirmations); j++ {
		c := &o.Confirmations[j]
		n, err := nums(c.Filled.Decimal())
		if err != nil {
			return err
		}
		var brokerAt *time.Time
		if !c.At.IsZero() {
			brokerAt = &c.At
		}
		b.Queue(`
			INSERT INTO execution.confirmation (intent_id, seq, filled, reference, broker_at, received, recorded_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, string(o.Intent), j+1, n[0], c.Reference, brokerAt, c.Received, at)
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
		return nil, fmt.Errorf("reading intents: %w", asCorrupt(err))
	}
	out := make([]app.Placed, 0, len(found))
	for i := range found {
		p, err := found[i].placed()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", app.ErrCorrupt, err)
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
	band                                                         band
	routing                                                      routingRow
	approval                                                     string
	expires                                                      *time.Time
	install                                                      string
	wake                                                         int64
	order                                                        *orderRow
	fills                                                        []fillRow
	confirmations                                                []confirmationRow
}

// routingRow is an intent's routing decision, all empty when it has none.
type routingRow struct {
	outcome       string
	rules         []execution.RuleID
	policyVersion string
	band          band
}

type orderRow struct {
	Account       string `json:"account"`
	Broker        string `json:"broker"`
	Units         string `json:"units"`
	Limit         string `json:"limit"`
	State         string `json:"state"`
	Confirmed     string `json:"confirmed"`
	Settled       bool   `json:"settled"`
	ForReconciler bool   `json:"forReconciler"`
}

type confirmationRow struct {
	Filled    string     `json:"filled"`
	Reference string     `json:"reference"`
	At        *time.Time `json:"at"`
	Received  int64      `json:"received"`
}

type fillRow struct {
	ID    string    `json:"id"`
	Units string    `json:"units"`
	Price string    `json:"price"`
	Fee   string    `json:"fee"`
	Total *string   `json:"total"`
	At    time.Time `json:"at"`
}

func scanIntent(row pgx.CollectableRow) (intentRow, error) {
	var r intentRow
	err := row.Scan(&r.id, &r.fief, &r.origin, &r.side, &r.isin, &r.symbol, &r.units, &r.limit, &r.currency, &r.thesisVersion, &r.state, &r.route,
		&r.outcome, &r.rules, &r.policyVersion, &r.reservation,
		&r.band.price, &r.band.currency, &r.band.basis, &r.band.age, &r.band.tick,
		&r.routing.outcome, &r.routing.rules, &r.routing.policyVersion,
		&r.routing.band.price, &r.routing.band.currency, &r.routing.band.basis, &r.routing.band.age, &r.routing.band.tick,
		&r.approval, &r.expires, &r.install, &r.wake,
		&r.order, &r.fills, &r.confirmations)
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
			BandQuote: r.band.quote(d),
		},
		RoutingDecision: execution.PolicyDecision{
			Outcome: execution.Outcome(r.routing.outcome), Rules: r.routing.rules, PolicyVersion: r.routing.policyVersion, BandQuote: r.routing.band.quote(d),
		},
	}, ExpiresAt: timeOf(r.expires), Approval: fiefs.Approval(r.approval), Install: r.install, Wake: r.wake}
	if o := r.order; o != nil {
		p.Order = &execution.Order{
			Intent: p.Intent.ID, Side: p.Intent.Side, BrokerID: execution.BrokerOrderID(o.Broker), Account: ledger.AccountID(o.Account),
			Quantity: decode(d, o.Units, kernel.ParseQuantity), Limit: d.money(o.Limit), State: execution.OrderState(o.State),
			ConfirmedFilled: decode(d, o.Confirmed, kernel.ParseQuantity), Settled: o.Settled, ForReconciler: o.ForReconciler,
		}
		for i := range r.fills {
			p.Order.Fills = append(p.Order.Fills, r.fills[i].fill(d))
		}
		r.confirm(d, p.Order)
	}
	return p, d.err
}

// confirm gives the order its confirmations, the last of which has to say what
// the order does.
func (r *intentRow) confirm(d *decoder, o *execution.Order) {
	for i := range r.confirmations {
		row := &r.confirmations[i]
		c := execution.Confirmation{Filled: decode(d, row.Filled, kernel.ParseQuantity), Reference: row.Reference, Received: row.Received}
		if row.At != nil {
			c.At = row.At.UTC()
		}
		o.Confirmations = append(o.Confirmations, c)
	}
	if n := len(o.Confirmations); n > 0 && !o.Confirmations[n-1].Filled.Equal(o.ConfirmedFilled) && d.err == nil {
		d.err = errConfirmed
	}
}

// fill decodes the row.
func (r *fillRow) fill(d *decoder) execution.Fill {
	var total kernel.Money
	if r.Total != nil {
		total = d.money(*r.Total)
	}
	return execution.Fill{
		Total: total,
		ID:    fiefs.FillID(r.ID), Quantity: decode(d, r.Units, kernel.ParseQuantity), Price: d.money(r.Price), Fee: d.money(r.Fee), At: r.At.UTC(),
	}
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
