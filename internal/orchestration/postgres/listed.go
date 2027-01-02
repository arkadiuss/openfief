package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

// listedWakes are the wakes of the fief $1: those there are, and those of which only a review is left, whichever
// install wrote it. A wake's event kinds come from its review where it has one, since events are forgotten first.
const listedWakes = `WITH w AS (
		SELECT w.wake_id, w.name, coalesce(w.started_at, w.recorded_at) AS began, w.cause,
			coalesce(r.wake_event_kinds,
				(SELECT array_agg(e.kind ORDER BY e.event_id) FROM orchestration.wake_event t JOIN orchestration.event e USING (event_id) WHERE t.wake_id = w.wake_id),
				'{}') AS kinds,
			w.state, w.failure, w.block, r.wake_id IS NOT NULL AS reviewed, false AS forgotten
		FROM orchestration.wake w LEFT JOIN orchestration.review r ON r.wake_id = w.wake_id AND r.fief_id = w.fief_id
		WHERE w.fief_id = $1
		UNION ALL
		SELECT r.wake_id, r.wake_name, r.wake_began_at, r.wake_cause, r.wake_event_kinds, '', '', '', true, true
		FROM orchestration.review r
		WHERE r.fief_id = $1 AND NOT EXISTS (SELECT FROM orchestration.wake w WHERE w.wake_id = r.wake_id)
	)
	SELECT wake_id, name, began, cause, kinds, state, failure, block, reviewed, forgotten FROM w `

// ListedWakes returns at most limit of the fief's wakes, newest first, after the one named after, or from the
// newest when it is empty. It fails with app.ErrUnknownWake when after names none of the fief's.
func (s *Store) ListedWakes(ctx context.Context, fief fiefs.ID, after app.WakeName, limit int) ([]app.ListedWake, error) {
	var before *app.WakeID
	if after != "" {
		last, err := s.ListedWake(ctx, fief, after)
		if err != nil {
			return nil, err
		}
		before = &last.ID
	}
	return s.listed(ctx, listedWakes+"WHERE $2::bigint IS NULL OR wake_id < $2 ORDER BY wake_id DESC LIMIT $3", string(fief), before, limit)
}

// ListedWake returns the fief's wake with the name, or app.ErrUnknownWake: one of another fief's is none.
func (s *Store) ListedWake(ctx context.Context, fief fiefs.ID, name app.WakeName) (app.ListedWake, error) {
	if !stored(string(name)) {
		return app.ListedWake{}, app.ErrUnknownWake
	}
	out, err := s.listed(ctx, listedWakes+"WHERE name = $2", string(fief), string(name))
	if err != nil {
		return app.ListedWake{}, err
	}
	if len(out) == 0 {
		return app.ListedWake{}, app.ErrUnknownWake
	}
	return out[0], nil
}

// WakesNumbered returns those of the fief's wakes that ids name, in one query; a forgotten one without a review
// is none.
func (s *Store) WakesNumbered(ctx context.Context, fief fiefs.ID, ids []app.WakeID) ([]app.ListedWake, error) {
	return s.listed(ctx, listedWakes+"WHERE wake_id = ANY($2) ORDER BY wake_id DESC", string(fief), ids)
}

// ReviewWrittenBefore returns when the latest review of the fief's wakes before the wake id was written,
// whichever install wrote it, and the zero time when there is none.
func (s *Store) ReviewWrittenBefore(ctx context.Context, fief fiefs.ID, id app.WakeID) (time.Time, error) {
	var at time.Time
	err := s.db.QueryRow(ctx, "SELECT written_at FROM orchestration.review WHERE fief_id = $1 AND wake_id < $2 ORDER BY wake_id DESC LIMIT 1",
		string(fief), id).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("finding the review before: %w", err)
	}
	return at.UTC(), nil
}

func (s *Store) listed(ctx context.Context, query string, args ...any) ([]app.ListedWake, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing a fief's wakes: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanListedWake)
	if err != nil {
		return nil, fmt.Errorf("listing a fief's wakes: %w", err)
	}
	return out, nil
}

func scanListedWake(row pgx.CollectableRow) (app.ListedWake, error) {
	var (
		w     app.ListedWake
		kinds []string
	)
	if err := row.Scan(&w.ID, &w.Name, &w.Began, &w.Cause, &kinds, &w.State, &w.Failure, &w.Block, &w.Reviewed, &w.Forgotten); err != nil {
		return app.ListedWake{}, fmt.Errorf("scanning a wake: %w", err)
	}
	w.Began = w.Began.UTC()
	for _, k := range kinds {
		w.Events = append(w.Events, orchestration.EventKind(k))
	}
	return w, nil
}

// stored says whether a row can hold the text: PostgreSQL takes none with a zero byte or that isn't UTF-8, and
// fails when it is asked for one.
func stored(text string) bool { return utf8.ValidString(text) && !strings.ContainsRune(text, 0) }
