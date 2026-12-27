package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// listFiefs reads what names a fief and nothing else, so a fief whose other
// values can't be read is still listed. Those that are over, closed or handed
// over, come last, and the newest first otherwise. List joins it to one fief of its
// own, which has to use the fiefs' index and so mustn't be read from a copy.
const listFiefs = `
	WITH f AS NOT MATERIALIZED (
		SELECT fief_id, state, created_at, state = 'closed' OR handed_over_at IS NOT NULL AS over FROM fiefs.fief)
	SELECT f.fief_id, f.state,
		(SELECT t.at FROM fiefs.transition t WHERE t.fief_id = f.fief_id AND t.from_state <> t.to_state ORDER BY t.transition_id DESC LIMIT 1)
	FROM f`

// Any says whether there is a fief.
func (s *Store) Any(ctx context.Context) (bool, error) {
	var found bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM fiefs.fief)").Scan(&found); err != nil {
		return false, fmt.Errorf("looking for a fief: %w", err)
	}
	return found, nil
}

// List returns at most limit fiefs after the fief after, or from the first when
// it is empty. It fails with app.ErrUnknownFief when after names no fief.
func (s *Store) List(ctx context.Context, after fiefs.ID, limit int) ([]app.Listed, error) {
	if after != "" {
		if _, err := s.Listed(ctx, after); err != nil {
			return nil, err
		}
	}
	rows, err := s.db.Query(ctx, listFiefs+`
		LEFT JOIN f last ON last.fief_id = $1
		WHERE last.fief_id IS NULL OR (f.over, last.created_at, last.fief_id) > (last.over, f.created_at, f.fief_id)
		ORDER BY f.over, f.created_at DESC, f.fief_id DESC LIMIT $2`, string(after), limit)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanListed)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs: %w", err)
	}
	return out, nil
}

// Listed returns the fief id as List lists it, or app.ErrUnknownFief.
func (s *Store) Listed(ctx context.Context, id fiefs.ID) (app.Listed, error) {
	rows, err := s.db.Query(ctx, listFiefs+" WHERE f.fief_id = $1", string(id))
	if err != nil {
		return app.Listed{}, fmt.Errorf("finding the fief: %w", err)
	}
	out, err := pgx.CollectExactlyOneRow(rows, scanListed)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Listed{}, app.ErrUnknownFief
	}
	if err != nil {
		return app.Listed{}, fmt.Errorf("finding the fief: %w", err)
	}
	return out, nil
}

// Followable returns the fiefs whose agents are woken or may be again, by ID: those active
// and those suspended.
func (s *Store) Followable(ctx context.Context) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, "SELECT fief_id FROM fiefs.fief WHERE state IN ('active', 'suspended') ORDER BY fief_id")
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs to follow: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs to follow: %w", err)
	}
	return ids, nil
}

// Revoked returns the fiefs that are revoked and whose holdings aren't handed over, by ID.
func (s *Store) Revoked(ctx context.Context) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, "SELECT fief_id FROM fiefs.fief WHERE state = 'revoked' AND handed_over_at IS NULL ORDER BY fief_id")
	if err != nil {
		return nil, fmt.Errorf("listing the revoked fiefs: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the revoked fiefs: %w", err)
	}
	return ids, nil
}

func scanListed(row pgx.CollectableRow) (app.Listed, error) {
	var (
		out   app.Listed
		since *time.Time
	)
	if err := row.Scan(&out.ID, &out.State, &since); err != nil {
		return app.Listed{}, fmt.Errorf("scanning a fief: %w", err)
	}
	if since != nil {
		out.Since = since.UTC()
	}
	return out, nil
}

// readHistory reads the entries of a fief's history before a cursor, the latest
// first. Those of one moment are of one change: what it raised, then what was
// decided, then the state it left, which is the order of the kinds' names. An upgrade of the
// agent is a change of its own.
const readHistory = `
	SELECT h.kind, h.seq, h.at, h.from_state, h.to_state, h.suspension, h.voided, h.event, h.approved, h.mode, h.gains,
		h.lease, h.ceiling, h.drawdown, (SELECT currency FROM fiefs.fief WHERE fief_id = $1), h.breach, h.fill, h.image_before, h.image
	FROM (
		SELECT 'transition' COLLATE "C" AS kind, transition_id AS seq, at, from_state, to_state, suspension, voided,
			'' AS event, false AS approved, '' AS mode, '' AS gains, '' AS lease, NULL::text AS ceiling, '' AS drawdown, '' AS breach, '' AS fill,
			'' AS image_before, '' AS image
		FROM fiefs.transition WHERE fief_id = $1
		UNION ALL
		SELECT 'decision', decision_id, decided_at, '', '', '', '',
			event, approval_ref <> '', mode, gains, lease::text, ceiling::text, drawdown_limit::text, '', '', '', ''
		FROM fiefs.decision WHERE fief_id = $1
		UNION ALL
		SELECT 'breach', seq, raised_at, '', '', '', '', '', false, '', '', '', NULL, '', kind, execution_id, '', ''
		FROM fiefs.breach WHERE fief_id = $1
		UNION ALL
		SELECT 'upgrade', seen_id, seen_at, '', '', '', '', '', false, '', '', '', NULL, '', '', '', before, image
		FROM (SELECT seen_id, seen_at, upgraded, image, lag(image, 1, '') OVER (ORDER BY seen_id) AS before FROM fiefs.agent_image WHERE fief_id = $1) i
		WHERE upgraded
	) h
	WHERE $2::timestamptz IS NULL OR (h.at, h.kind, h.seq) < ($2, $3 COLLATE "C", $4::bigint)
	ORDER BY h.at DESC, h.kind DESC, h.seq DESC LIMIT $5`

// History returns at most limit entries of the fief's history before the cursor
// before, or from the latest when it is nil, the latest first. It has none for a
// fief there isn't.
func (s *Store) History(ctx context.Context, id fiefs.ID, before *app.HistoryCursor, limit int) ([]app.HistoryEntry, error) {
	var (
		at  *time.Time
		cur app.HistoryCursor
	)
	if before != nil {
		cur, at = *before, &before.At
	}
	rows, err := s.db.Query(ctx, readHistory, string(id), at, string(cur.Kind), cur.Seq, limit)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's history: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanHistory)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's history: %w", err)
	}
	return out, nil
}

// scanHistory reads one entry. A decision whose numbers the kernel can't read
// keeps its place without them: it hides no other entry.
func scanHistory(row pgx.CollectableRow) (app.HistoryEntry, error) {
	var (
		e                         app.HistoryEntry
		d                         app.DecisionEntry
		lease, drawdown, currency string
		ceiling                   *string
	)
	if err := row.Scan(&e.Kind, &e.Seq, &e.At, &e.From, &e.To, &e.Suspension, &e.Voided, &e.Event, &d.Approved, &d.Mode, &d.Gains,
		&lease, &ceiling, &drawdown, &currency, &e.Breach, &e.Fill, &e.ImageBefore, &e.Image); err != nil {
		return app.HistoryEntry{}, fmt.Errorf("scanning an entry of the history: %w", err)
	}
	e.At = e.At.UTC()
	if e.Kind != app.HistoryDecision {
		return e, nil
	}
	dec := &decoder{}
	dec.currency = decode(dec, currency, kernel.ParseCurrency)
	d.Lease, d.DrawdownLimit = dec.money(lease), decode(dec, drawdown, kernel.ParseDecimal)
	if ceiling != nil {
		m := dec.money(*ceiling)
		d.Ceiling = &m
	}
	if dec.err == nil {
		e.Decision = &d
	}
	return e, nil
}
