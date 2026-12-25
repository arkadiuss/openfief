package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
)

// prunedAtOnce is how many attempts that no rate limit counts any more one new attempt
// deletes. It is more than one, so what is left of a longer window goes too.
const prunedAtOnce = 100

// Attempt records an attempt and returns those before it, as app.Attempts has it. The lock
// lets one fief's attempts through one at a time. It isn't the fief's, which a kill needs.
func (s *Store) Attempt(ctx context.Context, a *app.Attempt) ([]execution.Submission, error) {
	var before []execution.Submission
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('execution.attempt:' || $1, 0))", string(a.Fief)); err != nil {
			return fmt.Errorf("holding the fief's attempts: %w", err)
		}
		from := a.At.Add(-a.Window)
		var err error
		if before, err = sentSince(ctx, tx, a, from); err != nil {
			return err
		}
		over := len(before) >= a.Most
		if over {
			if refused := roomOver(ctx, tx, a, from); refused != nil {
				return refused
			}
		}
		return record(ctx, tx, a, from, over)
	})
	if err != nil {
		return nil, fmt.Errorf("recording the attempt: %w", err)
	}
	return before, nil
}

// sentSince returns the latest times the fief's agent sent an intent since from, at most
// one more than it may.
func sentSince(ctx context.Context, tx pgx.Tx, a *app.Attempt, from time.Time) ([]execution.Submission, error) {
	rows, err := tx.Query(ctx, `
		SELECT intent_id, attempted_at FROM execution.attempt WHERE fief_id = $1 AND attempted_at >= $2 ORDER BY attempted_at DESC LIMIT $3`,
		string(a.Fief), from, int64(a.Most)+1)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[execution.Submission])
	if err != nil {
		return nil, fmt.Errorf("reading the fief's activity: %w", err)
	}
	return out, nil
}

// roomOver fails with app.ErrRateLimited when a, which is over the limit, isn't to be an
// intent: since from, one was rejected for the limit, or enough were let through to be.
func roomOver(ctx context.Context, tx pgx.Tx, a *app.Attempt, from time.Time) error {
	var refused bool
	err := tx.QueryRow(ctx, `
		SELECT count(*) >= $4 OR COALESCE(bool_or(EXISTS (
			SELECT FROM execution.intent i JOIN execution.policy_decision d ON d.intent_id = i.intent_id
			WHERE i.intent_id = a.intent_id AND i.fief_id = a.fief_id AND $3 = ANY (d.rules) AND d.outcome = 'deny'
		)), false)
		FROM execution.attempt a WHERE fief_id = $1 AND attempted_at >= $2 AND over_limit`,
		string(a.Fief), from, string(execution.RuleRateLimit), app.OverTries).Scan(&refused)
	if err != nil {
		return fmt.Errorf("reading what the fief's limit refused: %w", err)
	}
	if refused {
		return app.ErrRateLimited
	}
	return nil
}

// record stores a, and deletes attempts of the fief that no rate limit counts any more:
// those from before the window that begins at from, once their own is over too.
func record(ctx context.Context, tx pgx.Tx, a *app.Attempt, from time.Time, over bool) error {
	b := &pgx.Batch{}
	b.Queue("INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, counts_until, over_limit) VALUES ($1, $2, $3, $4, $5)",
		string(a.Fief), string(a.Intent), a.At, a.At.Add(a.Window), over)
	b.Queue(`
		DELETE FROM execution.attempt WHERE attempt_id IN (
			SELECT attempt_id FROM execution.attempt WHERE fief_id = $1 AND attempted_at < $2 AND counts_until < $3 ORDER BY attempted_at LIMIT $4)`,
		string(a.Fief), from, a.At, prunedAtOnce)
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("storing the attempt: %w", err)
	}
	return nil
}
