package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// prunedAtOnce is how many attempts too old to count one new attempt deletes. It is more
// than one, so what a busier time left goes too.
const prunedAtOnce = 100

// Attempt records an attempt and returns it with those before it, as app.Attempts has it.
// The lock lets one fief's attempts through one at a time. It isn't the fief's, which a
// kill needs.
func (s *Store) Attempt(ctx context.Context, a *app.Attempt) (app.Attempted, error) {
	var out app.Attempted
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('execution.attempt:' || $1, 0))", string(a.Fief)); err != nil {
			return fmt.Errorf("holding the fief's attempts: %w", err)
		}
		from := a.At.Add(-a.Window)
		err := tx.QueryRow(ctx, `
			SELECT count(*) >= $3 FROM (SELECT FROM execution.attempt WHERE fief_id = $1 AND attempted_at >= $2 LIMIT $3) sent`,
			string(a.Fief), from, a.Most).Scan(&out.Over)
		if err != nil {
			return fmt.Errorf("counting the fief's attempts: %w", err)
		}
		if out.Over {
			if shut := door(ctx, tx, a, from); shut != nil {
				return shut
			}
		}
		if out.Before, err = sentSince(ctx, tx, a, from); err != nil {
			return err
		}
		out.Number, err = record(ctx, tx, a, out.Over)
		return err
	})
	if err != nil {
		return app.Attempted{}, fmt.Errorf("recording the attempt: %w", err)
	}
	return out, nil
}

// door fails when a, which is over the limit of the window that begins at from, isn't to be
// recorded, as app.Attempts says. It reads no more of the attempts over the limit than
// app.OverTries, which shut it on their own.
func door(ctx context.Context, tx pgx.Tx, a *app.Attempt, from time.Time) error {
	var taken, sent, shut bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM execution.intent WHERE intent_id = $5),
			EXISTS (SELECT FROM execution.attempt WHERE fief_id = $1 AND intent_id = $5),
			(SELECT count(*) >= $4 OR COALESCE(bool_or(EXISTS (
					SELECT FROM execution.intent i JOIN execution.policy_decision d ON d.intent_id = i.intent_id
					WHERE i.intent_id = o.intent_id AND i.fief_id = o.fief_id AND $3 = ANY (d.rules) AND d.outcome = 'deny'
				)), false)
				FROM (SELECT fief_id, intent_id FROM execution.attempt WHERE fief_id = $1 AND attempted_at >= $2 AND over_limit LIMIT $4) o)`,
		string(a.Fief), from, string(execution.RuleRateLimit), app.OverTries, string(a.Intent)).Scan(&taken, &sent, &shut)
	switch {
	case err != nil:
		return fmt.Errorf("reading what the fief's limit refused: %w", err)
	case taken:
		return app.ErrIntentExists
	case shut && sent:
		return fmt.Errorf("%w: it was sent before, and may still be judged", app.ErrUnavailable)
	case shut:
		return app.ErrRateLimited
	case !a.Open:
		return app.ErrOverLimit
	}
	return nil
}

// sentSince returns the latest times the fief's agent sent an intent since from, at most
// one more than it may.
func sentSince(ctx context.Context, tx pgx.Tx, a *app.Attempt, from time.Time) ([]time.Time, error) {
	rows, err := tx.Query(ctx, `
		SELECT attempted_at FROM execution.attempt WHERE fief_id = $1 AND attempted_at >= $2 ORDER BY attempted_at DESC LIMIT $3`,
		string(a.Fief), from, int64(a.Most)+1)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	return out, nil
}

// record stores a and returns its number, and deletes attempts of the fief that are too old
// for any window (fiefs.MaxRateWindow), and so not only for the one that holds now.
func record(ctx context.Context, tx pgx.Tx, a *app.Attempt, over bool) (int64, error) {
	var number int64
	b := &pgx.Batch{}
	b.Queue("INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, over_limit) VALUES ($1, $2, $3, $4) RETURNING attempt_id",
		string(a.Fief), string(a.Intent), a.At, over).QueryRow(func(row pgx.Row) error { return row.Scan(&number) })
	b.Queue(`
		DELETE FROM execution.attempt WHERE attempt_id IN (
			SELECT attempt_id FROM execution.attempt WHERE fief_id = $1 AND attempted_at < $2 ORDER BY attempted_at LIMIT $3)`,
		string(a.Fief), a.At.Add(-fiefs.MaxRateWindow), prunedAtOnce)
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return 0, fmt.Errorf("storing the attempt: %w", err)
	}
	return number, nil
}

// Hold locks the attempt until the transaction ends. Others may hold it too.
func (s *Store) Hold(ctx context.Context, number int64) error {
	var held bool
	if err := s.db.QueryRow(ctx, "SELECT true FROM execution.attempt WHERE attempt_id = $1 FOR SHARE", number).Scan(&held); err != nil {
		return fmt.Errorf("locking the attempt: %w", err)
	}
	return nil
}

// GiveBack deletes an attempt over the limit that no intent came of. It locks the attempt
// first, in a statement of its own, so that the deletion sees the intent of a transaction
// that held it.
func (s *Store) GiveBack(ctx context.Context, number int64) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT FROM execution.attempt WHERE attempt_id = $1 FOR UPDATE", number); err != nil {
			return fmt.Errorf("locking the attempt: %w", err)
		}
		_, err := tx.Exec(ctx, `
			DELETE FROM execution.attempt a WHERE attempt_id = $1 AND over_limit
				AND NOT EXISTS (SELECT FROM execution.intent i WHERE i.intent_id = a.intent_id)`, number)
		return err //nolint:wrapcheck // GiveBack wraps it
	})
	if err != nil {
		return fmt.Errorf("deleting the attempt: %w", err)
	}
	return nil
}
