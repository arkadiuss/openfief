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
	return inRow[app.Failing](ctx, s, "listing the agents that keep failing",
		"(w.state = 'timed_out' OR (w.state = 'failed' AND w.failure = 'agent'))", "d.state = 'done'", inARow)
}

// UnreachedFiefs reads the fiefs with that many wakes that reached no agent
// (orchestration.Unheard) since the last one that did.
func (s *Store) UnreachedFiefs(ctx context.Context, inARow int) ([]app.Unreached, error) {
	return inRow[app.Unreached](ctx, s, "listing the agents that couldn't be woken",
		"w.awake_at IS NULL AND (w.failure IN ('not_started', 'core_lost', 'core_stopped') OR w.block = 'unknown')", "d.awake_at IS NOT NULL", inARow)
}

// inRow reads the fiefs with that many wakes that ended so since the last one that puts an end
// to them, with when the first of them ended. A row has the fief and that time.
func inRow[T app.Failing | app.Unreached](ctx context.Context, s *Store, doing, so, end string, n int) ([]T, error) {
	rows, err := s.db.Query(ctx, `
		SELECT w.fief_id, min(w.ended_at) AT TIME ZONE 'UTC' FROM orchestration.wake w
		WHERE `+so+` AND w.wake_id > coalesce((SELECT max(d.wake_id) FROM orchestration.wake d WHERE d.fief_id = w.fief_id AND `+end+`), 0)
		GROUP BY w.fief_id HAVING count(*) >= $1 ORDER BY w.fief_id`, n)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", doing, err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", doing, err)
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
