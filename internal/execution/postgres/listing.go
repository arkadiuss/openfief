package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// List returns at most limit of the fief's intents, the latest first, after the
// intent after, or from the latest when it is empty; with awaiting, only those that
// wait for the owner. It reads only what names an intent. It fails with
// app.ErrUnknownIntent when after names no intent of the fief.
func (s *Store) List(ctx context.Context, fief fiefs.ID, awaiting bool, after execution.IntentID, limit int) ([]app.ListedIntent, error) {
	if after != "" {
		var known bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM execution.intent WHERE fief_id = $1 AND intent_id = $2)",
			string(fief), string(after)).Scan(&known); err != nil {
			return nil, fmt.Errorf("finding an intent: %w", err)
		}
		if !known {
			return nil, app.ErrUnknownIntent
		}
	}
	rows, err := s.db.Query(ctx, `
		SELECT i.intent_id, i.state, i.submitted_at FROM execution.intent i LEFT JOIN execution.intent last ON last.intent_id = $2
		WHERE i.fief_id = $1 AND (NOT $3 OR i.state = 'awaiting_approval')
			AND (last.intent_id IS NULL OR (i.submitted_at, i.intent_id) < (last.submitted_at, last.intent_id))
		ORDER BY i.submitted_at DESC, i.intent_id DESC LIMIT $4`, string(fief), string(after), awaiting, limit)
	if err != nil {
		return nil, fmt.Errorf("listing the fief's intents: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.ListedIntent, error) {
		var l app.ListedIntent
		if scanErr := row.Scan(&l.ID, &l.State, &l.SubmittedAt); scanErr != nil {
			return app.ListedIntent{}, fmt.Errorf("scanning an intent: %w", scanErr)
		}
		l.SubmittedAt = l.SubmittedAt.UTC()
		return l, nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the fief's intents: %w", err)
	}
	return out, nil
}
