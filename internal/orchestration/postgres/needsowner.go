package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

// FailingFiefs reads the fiefs with that many failed wakes (orchestration.BlamesEvents)
// since the last one that was done.
func (s *Store) FailingFiefs(ctx context.Context, inARow int) ([]app.Failing, error) {
	rows, err := s.db.Query(ctx, `
		SELECT w.fief_id, min(w.ended_at) FROM orchestration.wake w
		WHERE (w.state = 'timed_out' OR (w.state = 'failed' AND w.failure = 'agent'))
			AND w.wake_id > coalesce((SELECT max(d.wake_id) FROM orchestration.wake d WHERE d.fief_id = w.fief_id AND d.state = 'done'), 0)
		GROUP BY w.fief_id HAVING count(*) >= $1 ORDER BY w.fief_id`, inARow)
	if err != nil {
		return nil, fmt.Errorf("listing the agents that keep failing: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Failing, error) {
		f, scanErr := pgx.RowToStructByPos[app.Failing](row)
		f.Since = f.Since.UTC()
		return f, scanErr
	})
	if err != nil {
		return nil, fmt.Errorf("listing the agents that keep failing: %w", err)
	}
	return out, nil
}

// UnstoppedWakes reads the running wakes whose stop was first asked for by then.
func (s *Store) UnstoppedWakes(ctx context.Context, before time.Time) ([]app.Unstopped, error) {
	rows, err := s.db.Query(ctx, `
		SELECT fief_id, agent_id, stop_since, stop_state, stop_failure, stop_block FROM orchestration.wake
		WHERE ended_at IS NULL AND stop_since <= $1 ORDER BY fief_id`, before)
	if err != nil {
		return nil, fmt.Errorf("listing the agents that weren't stopped: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Unstopped, error) {
		var u app.Unstopped
		scanErr := row.Scan(&u.Fief, &u.Agent, &u.Since, &u.For.State, &u.For.Failure, &u.For.Block)
		return u, scanErr //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("listing the agents that weren't stopped: %w", err)
	}
	return out, nil
}

// SetAsideEvents reads the events set aside, by fief.
func (s *Store) SetAsideEvents(ctx context.Context) ([]app.SetAside, error) {
	rows, err := s.db.Query(ctx, `
		SELECT fief_id, count(*), max(received_at) FROM orchestration.event
		WHERE state = 'set_aside' GROUP BY fief_id ORDER BY fief_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the events that were set aside: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.SetAside])
	if err != nil {
		return nil, fmt.Errorf("listing the events that were set aside: %w", err)
	}
	return out, nil
}
