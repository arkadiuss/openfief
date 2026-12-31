package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ApprovedUntil returns the fiefs approved and not active whose latest approval was given at
// the time at or before.
func (s *Store) ApprovedUntil(ctx context.Context, at time.Time) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.fief_id FROM fiefs.fief f
		WHERE f.state = 'approved' AND NOT EXISTS (
			SELECT FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event = 'approve' AND d.decided_at > $1)
		ORDER BY f.fief_id`, at)
	if err != nil {
		return nil, fmt.Errorf("listing the approved fiefs: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the approved fiefs: %w", err)
	}
	return out, nil
}

// ApprovedAt returns when the owner last approved the fief.
func (s *Store) ApprovedAt(ctx context.Context, id fiefs.ID) (time.Time, error) {
	var at time.Time
	const last = "SELECT decided_at FROM fiefs.decision WHERE fief_id = $1 AND event = 'approve' ORDER BY decision_id DESC LIMIT 1"
	if err := s.db.QueryRow(ctx, last, string(id)).Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("reading the fief's approval: %w", err)
	}
	return at, nil
}

// FirstApprovedAt returns when the owner first approved the fief, the zero time when they never
// did. From then on it is in its account for whoever may view that (app.Access.SharedAccount).
func (s *Store) FirstApprovedAt(ctx context.Context, id fiefs.ID) (time.Time, error) {
	var at *time.Time
	const first = "SELECT min(decided_at) FROM fiefs.decision WHERE fief_id = $1 AND event IN ('approve', 'reapprove')"
	if err := s.db.QueryRow(ctx, first, string(id)).Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("reading the fief's first approval: %w", err)
	}
	if at == nil {
		return time.Time{}, nil
	}
	return at.UTC(), nil
}
