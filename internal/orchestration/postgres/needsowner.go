package postgres

import (
	"context"
	"fmt"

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
