package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.Store = (*Store)(nil)

// Store keeps the fiefs in the fiefs schema. It implements app.Store.
type Store struct {
	db DB
	// recording is what the transaction that records a kill begins on, and stopping
	// what a kill's others do, db unless WithKillPools.
	recording, stopping DB
	// clock is the clock of a past that is played, nil unless WithClock: the database's counts.
	clock func() time.Time
}

// Option sets up a Store.
type Option func(*Store)

// WithKillPools has the transactions of a kill begin on two pools that nothing else
// uses, the one that records it (InTxToRecord) on recording and the others
// (InTxWithin) on stopping. Then neither changes that wait and hold every connection
// of the others', nor other kills that wait for stuck fiefs, keep a kill from being
// recorded. Its statements join them as they join db's.
func WithKillPools(recording, stopping DB) Option {
	return func(s *Store) { s.recording, s.stopping = recording, stopping }
}

// WithClock has the store go by now in place of the database's clock, for a past that is played
// day by day. A nil now keeps the database's, which every core that serves goes by: its replicas
// have no other clock in common.
func WithClock(now func() time.Time) Option {
	return func(s *Store) { s.clock = now }
}

// DB is what Store runs its statements on: a pool that joins the transaction a
// context carries, as the core's does. A bare *pgxpool.Pool isn't one, since a
// reservation would then not be in its intent's transaction (D-241).
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	// Join returns ctx carrying tx, which the statements run with it join.
	Join(ctx context.Context, tx pgx.Tx) context.Context
}

// New returns the store over db. Run Migrate first.
func New(db DB, opts ...Option) *Store {
	s := &Store{db: db, recording: db, stopping: db}
	for _, set := range opts {
		set(s)
	}
	return s
}

// lockWait is how long a change waits for a lock before it fails with
// app.ErrBusy: until then it holds a connection of the pool, and any lock it has.
const lockWait = 10 * time.Second

// lockNotAvailable is the SQLSTATE of a statement that waited for a lock too long.
const lockNotAvailable = "55P03"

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

// InTx runs fn in one transaction, which every store on the same DB joins
// through the context it hands on. Inside another one it is a savepoint. No
// statement waits longer than lockWait for a lock, unless the connection or the
// transaction around it says how long already.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.inTx(ctx, s.db, func(ctx context.Context) error {
		_, err := s.db.Exec(ctx, "SELECT set_config('lock_timeout', $1, true) WHERE current_setting('lock_timeout') = '0'", milliseconds(lockWait))
		if err != nil {
			return fmt.Errorf("setting the timeout: %w", err)
		}
		return fn(ctx)
	})
}

// InTxWaiting is InTx with no wait for any one lock longer than wait, whatever the
// connection or the transaction around it says. After fn succeeds that holds until the
// transaction ends, which is the caller's when ctx carries one.
func (s *Store) InTxWaiting(ctx context.Context, wait time.Duration, fn func(ctx context.Context) error) error {
	return s.inTx(ctx, s.db, func(ctx context.Context) error {
		if _, err := s.db.Exec(ctx, "SELECT set_config('lock_timeout', $1, true)", milliseconds(wait)); err != nil {
			return fmt.Errorf("setting the timeout: %w", err)
		}
		return fn(ctx)
	})
}

// milliseconds returns d as PostgreSQL's timeouts take it.
func milliseconds(d time.Duration) string { return strconv.FormatInt(d.Milliseconds(), 10) }

// InTxWithin is InTx with no statement waiting longer than wait for a lock, and
// none taking longer than all, whatever the connection's own timeouts say. It
// begins on the pool that kills stop fiefs on (WithKillPools).
func (s *Store) InTxWithin(ctx context.Context, wait, all time.Duration, fn func(ctx context.Context) error) error {
	return s.inTxWithin(ctx, s.stopping, wait, all, fn)
}

// InTxToRecord is InTxWithin on the pool that kills are recorded on.
func (s *Store) InTxToRecord(ctx context.Context, wait, all time.Duration, fn func(ctx context.Context) error) error {
	return s.inTxWithin(ctx, s.recording, wait, all, fn)
}

// Now returns the database's clock, which goes on within a transaction, or that of a past that is
// played (WithClock).
func (s *Store) Now(ctx context.Context) (time.Time, error) {
	if s.clock != nil {
		return s.clock().UTC(), nil
	}
	var at time.Time
	if err := s.db.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("asking the database for its time: %w", err)
	}
	return at.UTC(), nil
}

// Names returns whose the fief id is, or fails with app.ErrUnknownFief. It reads nothing
// else of the fief, so it answers for one whose other columns can't be read too.
func (s *Store) Names(ctx context.Context, id fiefs.ID) (app.Names, error) {
	var (
		n      app.Names
		number *int
		sum    *string
	)
	err := s.db.QueryRow(ctx, "SELECT agent_id, thesis_id, thesis_version, thesis_sha256 FROM fiefs.fief WHERE fief_id = $1", string(id)).
		Scan(&n.Agent, &n.Thesis, &number, &sum)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return app.Names{}, app.ErrUnknownFief
	case err != nil:
		return app.Names{}, fmt.Errorf("reading whose the fief is: %w", err)
	}
	if number != nil && sum != nil {
		n.Version = fiefs.ThesisVersion{Number: *number, SHA256: *sum}
	}
	return n, nil
}

// Insert stores a new fief, or fails with app.ErrFiefExists.
func (s *Store) Insert(ctx context.Context, r *app.Record, at time.Time) error {
	c, err := fiefColumns(&r.Fief)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO fiefs.fief (
			fief_id, agent_id, sleeve_id, thesis_id, version, state, mode, suspension, drawdown_limit, currency, lease, gains, ceiling,
			reserved, cost, exit_reserve, shortfall, voided, created_at, changed_at, account_id)
		VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $18, $19)`,
		string(r.Fief.ID), string(r.Agent), string(r.Sleeve), r.Thesis, string(r.Fief.State), string(r.Fief.Mode), string(r.Fief.Suspension),
		c.drawdown, c.currency, c.lease, string(r.Fief.Budget.Record().Gains), c.ceiling, c.reserved, c.cost, c.exit, c.shortfall, string(r.Fief.Voided), at,
		string(r.Fief.Account))
	switch {
	case violates(err, "fief_pkey"):
		return app.ErrFiefExists
	case err != nil:
		return fmt.Errorf("inserting the fief: %w", err)
	}
	return nil
}

// Lock locks the fief's row until the transaction ends, then reads it.
func (s *Store) Lock(ctx context.Context, id fiefs.ID) (app.Record, error) {
	// A statement of its own: one that waited for the lock would still read the
	// other tables as they were before it waited.
	if _, err := s.db.Exec(ctx, "SELECT FROM fiefs.fief WHERE fief_id = $1 FOR UPDATE", string(id)); err != nil {
		return app.Record{}, fmt.Errorf("locking the fief: %w", err)
	}
	return s.Read(ctx, id)
}

// LockSleeve takes the sleeve's advisory lock until the transaction ends.
func (s *Store) LockSleeve(ctx context.Context, sleeve app.SleeveID) error {
	if _, err := s.db.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('fiefs sleeve ' || $1, 0))", string(sleeve)); err != nil {
		return fmt.Errorf("locking the sleeve: %w", err)
	}
	return nil
}

// LockAccount takes the account's advisory lock until the transaction ends.
func (s *Store) LockAccount(ctx context.Context, account ledger.AccountID) error {
	if _, err := s.db.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('fiefs account ' || $1, 0))", string(account)); err != nil {
		return fmt.Errorf("locking the account: %w", err)
	}
	return nil
}

// Account reads the fief's account and its mode alone.
func (s *Store) Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error) {
	var (
		account ledger.AccountID
		mode    fiefs.Mode
	)
	err := s.db.QueryRow(ctx, "SELECT account_id, mode FROM fiefs.fief WHERE fief_id = $1", string(id)).Scan(&account, &mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", app.ErrUnknownFief
	}
	if err != nil {
		return "", "", fmt.Errorf("reading the fief's account: %w", err)
	}
	return account, mode, nil
}

// LeftToSpend adds up what fiefs.Budget.LeftToSpend says of each of the account's fiefs
// in currency c but except.
func (s *Store) LeftToSpend(ctx context.Context, account ledger.AccountID, c kernel.Currency, except fiefs.ID) (app.Leases, error) {
	return s.total(ctx, c, `
		SELECT COALESCE(sum(GREATEST(lease - cost - shortfall, 0)) FILTER (WHERE currency = $2 AND fief_id <> $3 AND `+leaseIsOut+`), 0)::text,
			COALESCE(sum(version), 0)::text
		FROM fiefs.fief WHERE account_id = $1`, string(account), c.String(), string(except))
}

// leaseIsOut is the condition on a fief's row that its lease counts: it is approved, and
// neither closed nor handed over.
const leaseIsOut = "(state IN ('approved', 'active', 'suspended') OR (state = 'revoked' AND handed_over_at IS NULL))"

// Leased adds up the leases of the sleeve's fiefs in currency c but except's. The
// fiefs' versions only ever rise, so their sum says whether any fief changed.
func (s *Store) Leased(ctx context.Context, sleeve app.SleeveID, c kernel.Currency, except fiefs.ID) (app.Leases, error) {
	return s.total(ctx, c, `
		SELECT COALESCE(sum(lease) FILTER (WHERE currency = $2 AND fief_id <> $3 AND `+leaseIsOut+`), 0)::text,
			COALESCE(sum(version), 0)::text
		FROM fiefs.fief WHERE sleeve_id = $1`, string(sleeve), c.String(), string(except))
}

// Cost adds up what the holdings cost in currency c of the sleeve's fiefs on the accounts
// whose lease is out: what those have already spent of the sleeve's cash.
func (s *Store) Cost(ctx context.Context, sleeve app.SleeveID, accounts []ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	on := make([]string, len(accounts))
	for i, a := range accounts {
		on[i] = string(a)
	}
	t, err := s.total(ctx, c, `
		SELECT COALESCE(sum(cost) FILTER (WHERE currency = $2 AND `+leaseIsOut+`), 0)::text, COALESCE(sum(version), 0)::text
		FROM fiefs.fief WHERE sleeve_id = $1 AND account_id = ANY($3)`, string(sleeve), c.String(), on)
	return t.Total, err
}

// Active reads the fief's state alone.
func (s *Store) Active(ctx context.Context, id fiefs.ID) (bool, error) {
	var active bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM fiefs.fief WHERE fief_id = $1 AND state = 'active')", string(id)).Scan(&active); err != nil {
		return false, fmt.Errorf("reading the fief's state: %w", err)
	}
	return active, nil
}

// Stop reads the fief's state alone, so nothing else its rows say keeps it from
// being stopped. An approval is voided as fiefs.Fief.VoidApproval does.
func (s *Store) Stop(ctx context.Context, id fiefs.ID, why fiefs.Suspension, at time.Time) (fiefs.State, bool, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE fiefs.fief SET version = version + 1, state = 'suspended', suspension = $2, changed_at = $3 WHERE fief_id = $1 AND state = 'active'`,
		string(id), string(why), at)
	if err != nil {
		return "", false, fmt.Errorf("suspending the fief: %w", err)
	}
	changed := tag.RowsAffected() == 1
	if !changed && why == fiefs.SuspensionKill {
		tag, err = s.db.Exec(ctx, `
			UPDATE fiefs.fief SET version = version + 1, state = 'proposed', voided = $2, mode = '', gains = '', ceiling = NULL, drawdown_limit = 0,
				thesis_version = NULL, thesis_sha256 = NULL, changed_at = $3
			WHERE fief_id = $1 AND state = 'approved'`, string(id), string(fiefs.VoidingKill), at)
		if err != nil {
			return "", false, fmt.Errorf("voiding the fief's approval: %w", err)
		}
		changed = tag.RowsAffected() == 1
	}
	var state fiefs.State
	err = s.db.QueryRow(ctx, "SELECT state FROM fiefs.fief WHERE fief_id = $1", string(id)).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, app.ErrUnknownFief
	}
	if err != nil {
		return "", false, fmt.Errorf("reading the fief's state: %w", err)
	}
	return state, changed, nil
}

// InScope returns the fiefs a kill of scope reaches, by ID: those approved, whose
// approval it voids, those active, and those suspended or revoked that may still
// have an order working.
func (s *Store) InScope(ctx context.Context, scope app.Scope) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT fief_id FROM fiefs.fief
		WHERE state IN ('approved', 'active', 'suspended', 'revoked') AND handed_over_at IS NULL
			AND ($1 = '' OR agent_id = $1) AND ($2 = '' OR sleeve_id = $2)
		ORDER BY fief_id`, string(scope.Agent), string(scope.Sleeve))
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs in scope: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs in scope: %w", err)
	}
	return ids, nil
}

// Proposed returns the fiefs of scope that are only proposed, by ID.
func (s *Store) Proposed(ctx context.Context, scope app.Scope) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT fief_id FROM fiefs.fief WHERE state = 'proposed' AND ($1 = '' OR agent_id = $1) AND ($2 = '' OR sleeve_id = $2)
		ORDER BY fief_id`, string(scope.Agent), string(scope.Sleeve))
	if err != nil {
		return nil, fmt.Errorf("listing the proposed fiefs: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the proposed fiefs: %w", err)
	}
	return ids, nil
}

// total reads an amount in currency c and the changes of the fiefs it adds up.
func (s *Store) total(ctx context.Context, c kernel.Currency, sql string, args ...any) (app.Leases, error) {
	var (
		total string
		out   app.Leases
	)
	err := s.db.QueryRow(ctx, sql, args...).Scan(&total, &out.Changes)
	if err != nil {
		return app.Leases{}, fmt.Errorf("adding up the leases: %w", err)
	}
	if out.Total, err = kernel.ParseMoney(total, c); err != nil {
		return app.Leases{}, fmt.Errorf("%w: %w", app.ErrCorrupt, err)
	}
	return out, nil
}

// inTx runs fn in one transaction begun on db, or a savepoint of the one ctx
// carries.
func (s *Store) inTx(ctx context.Context, db DB, fn func(ctx context.Context) error) error {
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return fn(db.Join(ctx, tx)) })
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == lockNotAvailable && !errors.Is(err, app.ErrBusy) {
		err = fmt.Errorf("%w: %w", app.ErrBusy, err)
	}
	if err != nil {
		return fmt.Errorf("in one transaction: %w", err)
	}
	return nil
}

// inTxWithin is inTx with no statement waiting longer than wait for a lock, and none
// taking longer than all.
func (s *Store) inTxWithin(ctx context.Context, db DB, wait, all time.Duration, fn func(ctx context.Context) error) error {
	return s.inTx(ctx, db, func(ctx context.Context) error {
		_, err := s.db.Exec(ctx, "SELECT set_config('lock_timeout', $1, true), set_config('statement_timeout', $2, true)",
			milliseconds(wait), milliseconds(all))
		if err != nil {
			return fmt.Errorf("setting the timeouts: %w", err)
		}
		return fn(ctx)
	})
}

// played returns the time of a past that is played, or nil, for which a statement takes the
// database's clock.
func (s *Store) played() *time.Time {
	if s.clock == nil {
		return nil
	}
	at := s.clock().UTC()
	return &at
}
