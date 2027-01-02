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

// OfWake returns at most limit of the fief's intents that were sent in the wake, in the order they were.
func (s *Store) OfWake(ctx context.Context, fief fiefs.ID, wake int64, limit int) ([]app.ListedIntent, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, state, submitted_at FROM execution.intent WHERE fief_id = $1 AND wake_id = $2
		ORDER BY submitted_at, intent_id LIMIT $3`, string(fief), wake, limit)
	if err != nil {
		return nil, fmt.Errorf("listing a wake's intents: %w", err)
	}
	return listedIntents(rows)
}

// Named returns those of the fief's intents with these IDs that there are, each once.
func (s *Store) Named(ctx context.Context, fief fiefs.ID, ids []execution.IntentID) ([]app.ListedIntent, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, state, submitted_at FROM execution.intent WHERE fief_id = $1 AND intent_id = ANY($2)
		ORDER BY submitted_at DESC, intent_id`, string(fief), ids)
	if err != nil {
		return nil, fmt.Errorf("reading intents by their IDs: %w", err)
	}
	return listedIntents(rows)
}

// CountsOfWakes counts what became of the intents of each of the fief's wakes, in one query. A wake that
// sent none has no counts. It reads no value of an intent, so a damaged one is counted all the same.
func (s *Store) CountsOfWakes(ctx context.Context, fief fiefs.ID, wakes []int64) ([]app.WakeCounts, error) {
	rows, err := s.db.Query(ctx, `
		SELECT i.wake_id,
			count(*) FILTER (WHERE d.outcome = 'allow' AND r.outcome IS DISTINCT FROM 'deny'),
			count(*) FILTER (WHERE d.outcome = 'deny' OR r.outcome = 'deny'),
			count(*) FILTER (WHERE d.outcome IS NULL AND r.outcome IS DISTINCT FROM 'deny')
		FROM execution.intent i LEFT JOIN execution.policy_decision d USING (intent_id) LEFT JOIN execution.routing_decision r USING (intent_id)
		WHERE i.fief_id = $1 AND i.wake_id = ANY($2)
		GROUP BY i.wake_id ORDER BY i.wake_id DESC`, string(fief), wakes)
	if err != nil {
		return nil, fmt.Errorf("counting the intents of wakes: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.WakeCounts, error) {
		var c app.WakeCounts
		scanErr := row.Scan(&c.Wake, &c.Allowed, &c.Denied, &c.Unreadable)
		return c, scanErr //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("counting the intents of wakes: %w", err)
	}
	return out, nil
}

// deniedInSpan, filledInSpan and endedInSpan are what Happened asks, each the latest first.
const (
	deniedInSpan = `
		SELECT i.intent_id FROM execution.intent i
		JOIN execution.policy_decision d USING (intent_id) LEFT JOIN execution.routing_decision r USING (intent_id)
		CROSS JOIN LATERAL (SELECT CASE WHEN d.outcome = 'deny' THEN d.decided_at WHEN r.outcome = 'deny' THEN r.decided_at END AS at) denied
		WHERE i.fief_id = $1 AND denied.at > $2 AND ($3::timestamptz IS NULL OR denied.at <= $3)
		ORDER BY denied.at DESC, i.intent_id LIMIT $4`
	filledInSpan = `
		SELECT f.intent_id, f.execution_id FROM execution.fill f JOIN execution.intent i USING (intent_id)
		WHERE i.fief_id = $1 AND f.booked_at > $2 AND ($3::timestamptz IS NULL OR f.booked_at <= $3)
		ORDER BY f.booked_at DESC, f.intent_id, f.seq DESC LIMIT $4`
	// An order ends with the first confirmation of its cancel, or with the fill that completes it; one that
	// ended otherwise, and an intent given up before it was an order, when it last changed. A deny is no end.
	endedInSpan = `
		SELECT i.intent_id FROM execution.intent i
		LEFT JOIN execution.broker_order o USING (intent_id) LEFT JOIN execution.routing_decision r USING (intent_id)
		CROSS JOIN LATERAL (SELECT CASE
			WHEN o.intent_id IS NOT NULL THEN coalesce(
				(SELECT min(c.recorded_at) FROM execution.confirmation c WHERE c.intent_id = i.intent_id),
				(SELECT max(f.booked_at) FROM execution.fill f WHERE f.intent_id = i.intent_id HAVING sum(f.units) >= o.units),
				CASE WHEN o.state NOT IN ('working', 'partially_filled') OR i.state = 'released' THEN o.changed_at END)
			WHEN i.state = 'released' AND r.outcome IS DISTINCT FROM 'deny' THEN i.changed_at
		END AS at) ended
		WHERE i.fief_id = $1 AND ended.at > $2 AND ($3::timestamptz IS NULL OR ended.at <= $3)
		ORDER BY ended.at DESC, i.intent_id LIMIT $4`
)

// Happened names what became of the fief's intents after from and, unless to is zero, until to: at most
// limit of each kind.
func (s *Store) Happened(ctx context.Context, fief fiefs.ID, from, to time.Time, limit int) (app.Happened, error) {
	var until *time.Time
	if !to.IsZero() {
		until = &to
	}
	var out app.Happened
	var err error
	if out.Denied, err = listed(ctx, s, "the denied intents", deniedInSpan, pgx.RowTo[execution.IntentID], string(fief), from, until, limit); err != nil {
		return app.Happened{}, err
	}
	if out.Ended, err = listed(ctx, s, "the ended orders", endedInSpan, pgx.RowTo[execution.IntentID], string(fief), from, until, limit); err != nil {
		return app.Happened{}, err
	}
	out.Filled, err = listed(ctx, s, "the fills", filledInSpan, pgx.RowToStructByPos[app.SpanFill], string(fief), from, until, limit)
	if err != nil {
		return app.Happened{}, err
	}
	return out, nil
}

// LastSymbols returns the symbol the fief's intents last had for each of the instruments with an ISIN among
// isins. An intent keeps a symbol that was checked, or the ISIN in its place.
func (s *Store) LastSymbols(ctx context.Context, fief fiefs.ID, isins []string) (map[string]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT ON (isin) isin, symbol FROM execution.intent WHERE fief_id = $1 AND isin = ANY($2) AND symbol <> isin
		ORDER BY isin, submitted_at DESC, intent_id DESC`, string(fief), isins)
	if err != nil {
		return nil, fmt.Errorf("naming what a fief traded: %w", err)
	}
	var isin, symbol string
	out := map[string]string{}
	if _, err := pgx.ForEachRow(rows, []any{&isin, &symbol}, func() error { out[isin] = symbol; return nil }); err != nil {
		return nil, fmt.Errorf("naming what a fief traded: %w", err)
	}
	return out, nil
}
