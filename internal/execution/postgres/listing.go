package postgres

import (
	"context"
	"errors"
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
	return listedIntents(rows)
}

// Hashed returns the intent of the fief whose ID has the SHA-256 sum, or app.ErrUnknownIntent.
func (s *Store) Hashed(ctx context.Context, fief fiefs.ID, sum []byte) (execution.IntentID, error) {
	var id execution.IntentID
	err := s.db.QueryRow(ctx, "SELECT intent_id FROM execution.intent WHERE fief_id = $1 AND sha256(convert_to(intent_id, 'UTF8')) = $2",
		string(fief), sum).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrUnknownIntent
	}
	if err != nil {
		return "", fmt.Errorf("finding an intent: %w", err)
	}
	return id, nil
}

// Sent returns what q asks for, the latest first. It fails with app.ErrUnknownIntent when After is
// none of the install's.
func (s *Store) Sent(ctx context.Context, q *app.SentQuery) ([]app.ListedIntent, error) {
	if q.After != "" {
		var known bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM execution.intent WHERE fief_id = $1 AND install_uid = $2 AND intent_id = $3)",
			string(q.Fief), q.Install, string(q.After)).Scan(&known); err != nil {
			return nil, fmt.Errorf("finding an intent: %w", err)
		}
		if !known {
			return nil, app.ErrUnknownIntent
		}
	}
	rows, err := s.db.Query(ctx, `
		SELECT i.intent_id, i.state, i.submitted_at FROM execution.intent i LEFT JOIN execution.intent last ON last.intent_id = $5
		WHERE i.fief_id = $1 AND i.install_uid = $2 AND i.origin = 'agent' AND ($3 = '' OR i.intent_id = $3)
			AND (NOT $4 OR i.state IN `+waiting+` OR (i.state = 'routed' AND NOT EXISTS (
				SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id AND o.state NOT IN ('working', 'partially_filled'))))
			AND (last.intent_id IS NULL OR (i.submitted_at, i.intent_id) < (last.submitted_at, last.intent_id))
		ORDER BY i.submitted_at DESC, i.intent_id DESC LIMIT $6`, string(q.Fief), q.Install, string(q.Only), q.Open, string(q.After), q.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing an agent's intents: %w", err)
	}
	return listedIntents(rows)
}

// listedIntents reads the rows of a list.
func listedIntents(rows pgx.Rows) ([]app.ListedIntent, error) {
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.ListedIntent, error) {
		var l app.ListedIntent
		if scanErr := row.Scan(&l.ID, &l.State, &l.SubmittedAt); scanErr != nil {
			return app.ListedIntent{}, fmt.Errorf("scanning an intent: %w", scanErr)
		}
		l.SubmittedAt = l.SubmittedAt.UTC()
		return l, nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing intents: %w", err)
	}
	return out, nil
}
