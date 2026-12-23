package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var _ app.Store = (*Store)(nil)

// Store keeps the fiefs in the fiefs schema. It implements app.Store.
type Store struct {
	db DB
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

// InTx runs fn in one transaction, which every store on the same DB joins
// through the context it hands on. Inside another one it is a savepoint.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return fn(s.db.Join(ctx, tx)) })
	if err != nil {
		return fmt.Errorf("in one transaction: %w", err)
	}
	return nil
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
			reserved, cost, exit_reserve, shortfall, voided, created_at, changed_at)
		VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $18)`,
		string(r.Fief.ID), string(r.Agent), string(r.Sleeve), r.Thesis, string(r.Fief.State), string(r.Fief.Mode), string(r.Fief.Suspension),
		c.drawdown, c.currency, c.lease, string(r.Fief.Budget.Record().Gains), c.ceiling, c.reserved, c.cost, c.exit, c.shortfall, string(r.Fief.Voided), at)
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

// Leased adds up the leases of the sleeve's fiefs in currency c but except's.
func (s *Store) Leased(ctx context.Context, sleeve app.SleeveID, c kernel.Currency, except fiefs.ID) (kernel.Money, error) {
	var total string
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE(sum(lease), 0)::text FROM fiefs.fief
		WHERE sleeve_id = $1 AND currency = $2 AND fief_id <> $3
			AND (state IN ('approved', 'active', 'suspended') OR (state = 'revoked' AND handed_over_at IS NULL))`,
		string(sleeve), c.String(), string(except)).Scan(&total)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("adding up the leases: %w", err)
	}
	m, err := kernel.ParseMoney(total, c)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("%w: %w", app.ErrCorrupt, err)
	}
	return m, nil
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
