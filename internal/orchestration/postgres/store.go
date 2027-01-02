package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

var _ app.Store = (*Store)(nil)

// DB is what Store runs its statements on: a pool that joins the transaction a
// context carries, as the core's does, so that an event is stored in the transaction
// of what it tells of.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	// Join returns ctx carrying tx, which the statements run with it join.
	Join(ctx context.Context, tx pgx.Tx) context.Context
}

// Store keeps wakes in the orchestration schema. It implements app.Store.
type Store struct {
	db DB
	// clock is the clock of a past that is played, nil unless WithClock: the database's counts.
	clock func() time.Time
}

// Option sets up a Store.
type Option func(*Store)

// WithClock has the store go by now in place of the database's clock, for a past that is played
// day by day. A nil now keeps the database's, which every core that serves goes by.
func WithClock(now func() time.Time) Option {
	return func(s *Store) { s.clock = now }
}

// New returns the store over db. Run Migrate first.
func New(db DB, opts ...Option) *Store {
	s := &Store{db: db}
	for _, set := range opts {
		set(s)
	}
	return s
}

// InTx runs fn in one transaction, or in a savepoint of the one ctx carries.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return fn(s.db.Join(ctx, tx)) })
	if err != nil {
		return fmt.Errorf("in one transaction: %w", err)
	}
	return nil
}

// Now returns the database's clock, or that of a past that is played (WithClock).
func (s *Store) Now(ctx context.Context) (time.Time, error) {
	if s.clock != nil {
		return s.clock().UTC(), nil
	}
	var at time.Time
	if err := s.db.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("reading the database's clock: %w", err)
	}
	return at.UTC(), nil
}

// Follow returns the fief as orchestration keeps it, storing it first if it is new.
func (s *Store) Follow(ctx context.Context, fief fiefs.ID) (app.Followed, error) {
	return s.readFief(ctx, fief, "")
}

// Lock is Follow, holding the fief's row until the transaction ends. The lock lets
// events of the fief be stored meanwhile.
func (s *Store) Lock(ctx context.Context, fief fiefs.ID) (app.Followed, error) {
	return s.readFief(ctx, fief, " FOR NO KEY UPDATE")
}

// Begin stores that the fief's agent can be woken since at.
func (s *Store) Begin(ctx context.Context, fief fiefs.ID, at time.Time) error {
	return s.exec(ctx, "storing when a fief began",
		"UPDATE orchestration.fief SET began_at = $2, due_through = $2 WHERE fief_id = $1 AND began_at IS NULL", string(fief), at)
}

// SetSchedule stores the schedule the owner set, and the wake still owed under the last
// one. A wake planned for before now that reached no agent stays planned: another schedule
// doesn't make up for it, and the owner is still to be told.
func (s *Store) SetSchedule(ctx context.Context, fief fiefs.ID, schedule orchestration.Schedule, owed, now time.Time) error {
	var weekday *int
	if schedule.Cadence == orchestration.CadenceWeekly {
		day := int(schedule.Weekday)
		weekday = &day
	}
	var at *time.Time
	if !owed.IsZero() {
		at = &owed
	}
	return s.exec(ctx, "storing a schedule", `
		UPDATE orchestration.fief SET cadence = $2, weekday = $3, owed_at = $4, planned_at = CASE WHEN planned_at <= $5 THEN planned_at ELSE $4 END
		WHERE fief_id = $1`, string(fief), string(schedule.Cadence), weekday, at, now)
}

// SetEventWakes stores the cap the owner set.
func (s *Store) SetEventWakes(ctx context.Context, fief fiefs.ID, eventWakes int) error {
	return s.exec(ctx, "storing a cap", "UPDATE orchestration.fief SET event_wakes = $2 WHERE fief_id = $1", string(fief), eventWakes)
}

// SetPriceMove stores the price move the owner set, and the days of the closes it passes over.
func (s *Store) SetPriceMove(ctx context.Context, fief fiefs.ID, percent *kernel.Decimal, passed map[app.Instrument]kernel.Date) error {
	var value *string
	if percent != nil {
		text := percent.String()
		value = &text
	}
	return s.InTx(ctx, func(ctx context.Context) error {
		if err := s.exec(ctx, "storing a price move", "UPDATE orchestration.fief SET price_move = $2::numeric WHERE fief_id = $1", string(fief), value); err != nil {
			return err
		}
		if err := s.exec(ctx, "forgetting passed closes", "DELETE FROM orchestration.price_passed WHERE fief_id = $1", string(fief)); err != nil {
			return err
		}
		for in, day := range passed {
			if err := s.exec(ctx, "storing a passed close", "INSERT INTO orchestration.price_passed (fief_id, isin, symbol, day) VALUES ($1, $2, $3, $4)",
				string(fief), in.ISIN, in.Symbol, day.String()); err != nil {
				return err
			}
		}
		return nil
	})
}

// Passed returns the days of the closes that the fief's price move passes over.
func (s *Store) Passed(ctx context.Context, fief fiefs.ID) (map[app.Instrument]kernel.Date, error) {
	rows, err := s.db.Query(ctx, "SELECT isin, symbol, day::text FROM orchestration.price_passed WHERE fief_id = $1", string(fief))
	if err != nil {
		return nil, fmt.Errorf("reading the passed closes: %w", err)
	}
	out := map[app.Instrument]kernel.Date{}
	var (
		in  app.Instrument
		day string
	)
	_, err = pgx.ForEachRow(rows, []any{&in.ISIN, &in.Symbol, &day}, func() error {
		d, parsed := kernel.ParseDate(day)
		out[in] = d
		return parsed //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("reading the passed closes: %w", err)
	}
	return out, nil
}

// PassDue stores until when the fief's scheduled wakes are dealt with. It never goes
// back, as with a replica whose clock is behind. Nothing is owed from before any more.
func (s *Store) PassDue(ctx context.Context, fief fiefs.ID, through time.Time) error {
	return s.exec(ctx, "storing which scheduled wakes are dealt with",
		"UPDATE orchestration.fief SET due_through = greatest(due_through, $2), owed_at = CASE WHEN owed_at > $2 THEN owed_at END WHERE fief_id = $1 AND due_through IS NOT NULL", string(fief), through)
}

// Plan stores when the fief's next scheduled wake is due.
func (s *Store) Plan(ctx context.Context, fief fiefs.ID, at time.Time) error {
	return s.exec(ctx, "storing which wake is planned", "UPDATE orchestration.fief SET planned_at = $2 WHERE fief_id = $1", string(fief), at)
}

// Reached stores that a wake planned until then is done with.
func (s *Store) Reached(ctx context.Context, fief fiefs.ID, until time.Time) error {
	return s.exec(ctx, "storing that a planned wake is done with",
		"UPDATE orchestration.fief SET planned_at = NULL WHERE fief_id = $1 AND planned_at <= $2", string(fief), until)
}

// readFief reads the fief's row, with lock as the query's locking clause.
func (s *Store) readFief(ctx context.Context, fief fiefs.ID, lock string) (app.Followed, error) {
	const read = "SELECT cadence, weekday, event_wakes, price_move::text, began_at, due_through, owed_at, planned_at FROM orchestration.fief WHERE fief_id = $1"
	out := app.Followed{Fief: fief}
	var (
		cadence              *string
		weekday              *int
		began, through, owed *time.Time
		planned              *time.Time
		move                 *string
	)
	scan := func() error {
		return s.db.QueryRow(ctx, read+lock, string(fief)).Scan(&cadence, &weekday, &out.EventWakes, &move, &began, &through, &owed, &planned)
	}
	err := scan()
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err = s.db.Exec(ctx, "INSERT INTO orchestration.fief (fief_id) VALUES ($1) ON CONFLICT DO NOTHING", string(fief)); err == nil {
			err = scan()
		}
	}
	if err != nil {
		return app.Followed{}, fmt.Errorf("reading a fief's schedule: %w", err)
	}
	if cadence != nil {
		out.Schedule = &orchestration.Schedule{Cadence: orchestration.Cadence(*cadence)}
		if weekday != nil {
			out.Schedule.Weekday = time.Weekday(*weekday)
		}
	}
	if move != nil {
		percent, err := kernel.ParseDecimal(*move)
		if err != nil {
			return app.Followed{}, fmt.Errorf("reading a fief's price move: %w", err)
		}
		out.PriceMove = &percent
	}
	out.Began, out.Through, out.Owed, out.Planned = utc(began), utc(through), utc(owed), utc(planned)
	return out, nil
}

// exec runs a statement and says what it was doing when it fails.
func (s *Store) exec(ctx context.Context, doing, sql string, args ...any) error {
	if _, err := s.db.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}
	return nil
}

// changed runs a statement that changes one row or none, and says whether it did.
func (s *Store) changed(ctx context.Context, doing, sql string, args ...any) (bool, error) {
	tag, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("%s: %w", doing, err)
	}
	return tag.RowsAffected() > 0, nil
}

// utc returns t in UTC, zero for none.
func utc(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.UTC()
}
