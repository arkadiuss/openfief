package postgres

import (
	"context"
	"fmt"
	"time"
)

// ForgetEvents deletes events that a wake told the agent of long ago (app.OldStore).
func (s *Store) ForgetEvents(ctx context.Context, before time.Time, most int) (int, error) {
	return s.forget(ctx, "events", `
		WITH old AS (
			SELECT event_id FROM orchestration.event e WHERE state = 'taken' AND NOT EXISTS (
				SELECT FROM orchestration.wake_event t JOIN orchestration.wake w USING (wake_id)
				WHERE t.event_id = e.event_id AND (w.ended_at IS NULL OR w.ended_at >= $1))
			ORDER BY event_id LIMIT $2 FOR UPDATE SKIP LOCKED
		), told AS (
			DELETE FROM orchestration.wake_event t USING old WHERE t.event_id = old.event_id
		)
		DELETE FROM orchestration.event e USING old WHERE e.event_id = old.event_id`, before, most)
}

// ForgetWakes deletes wakes that ended long ago (app.OldStore).
func (s *Store) ForgetWakes(ctx context.Context, before time.Time, most int) (int, error) {
	return s.forget(ctx, "wakes", `
		WITH old AS (
			SELECT wake_id FROM orchestration.wake WHERE ended_at < $1 ORDER BY ended_at LIMIT $2 FOR UPDATE SKIP LOCKED
		), told AS (
			DELETE FROM orchestration.wake_event t USING old WHERE t.wake_id = old.wake_id
		)
		DELETE FROM orchestration.wake w USING old WHERE w.wake_id = old.wake_id`, before, most)
}

func (s *Store) forget(ctx context.Context, what, sql string, before time.Time, most int) (int, error) {
	tag, err := s.db.Exec(ctx, sql, before, most)
	if err != nil {
		return 0, fmt.Errorf("deleting old %s: %w", what, err)
	}
	return int(tag.RowsAffected()), nil
}
