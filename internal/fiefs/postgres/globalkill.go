package postgres

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// The global kill's lock is an advisory one, not its row's: PostgreSQL grants a
// waiting exclusive advisory lock before the shared ones asked for after it,
// while a row shared again and again could keep a kill waiting.
const (
	shareGlobalKill = "SELECT pg_advisory_xact_lock_shared(hashtextextended('fiefs global kill', 0))"
	lockGlobalKill  = "SELECT pg_advisory_xact_lock(hashtextextended('fiefs global kill', 0))"
)

// GlobalKillStands takes the global kill's lock, shared, and reads it.
func (s *Store) GlobalKillStands(ctx context.Context) (bool, error) {
	// A statement of its own, as in Lock.
	if _, err := s.db.Exec(ctx, shareGlobalKill); err != nil {
		return false, fmt.Errorf("sharing the global kill's lock: %w", err)
	}
	return s.stands(ctx)
}

// SetGlobalKill takes the global kill's lock alone and adds a row for g.
func (s *Store) SetGlobalKill(ctx context.Context, g *app.GlobalKill) (bool, error) {
	if _, err := s.db.Exec(ctx, lockGlobalKill); err != nil {
		return false, fmt.Errorf("taking the global kill's lock: %w", err)
	}
	stands, err := s.stands(ctx)
	if err != nil || stands == g.Stands {
		return false, err
	}
	if !g.Stands {
		if bad := s.noneActive(ctx); bad != nil {
			return false, bad
		}
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO fiefs.global_kill (generation, stands, approval_ref, at)
		SELECT COALESCE(max(generation), 0) + 1, $1, $2, $3 FROM fiefs.global_kill`, g.Stands, string(g.Approval), g.At)
	if err != nil {
		return false, fmt.Errorf("storing the global kill: %w", err)
	}
	return true, nil
}

// stands reads whether a global kill stands: what its last change says.
func (s *Store) stands(ctx context.Context) (bool, error) {
	var stands bool
	err := s.db.QueryRow(ctx, "SELECT COALESCE((SELECT stands FROM fiefs.global_kill ORDER BY generation DESC LIMIT 1), false)").Scan(&stands)
	if err != nil {
		return false, fmt.Errorf("reading the global kill: %w", err)
	}
	return stands, nil
}

// noneActive fails with app.ErrFiefActive while a fief is active.
func (s *Store) noneActive(ctx context.Context) error {
	var active bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM fiefs.fief WHERE state = 'active')").Scan(&active); err != nil {
		return fmt.Errorf("looking for an active fief: %w", err)
	}
	if active {
		return app.ErrFiefActive
	}
	return nil
}
