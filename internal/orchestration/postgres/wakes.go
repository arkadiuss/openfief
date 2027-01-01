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
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

// AddEvent stores an event, and says whether it is new.
func (s *Store) AddEvent(ctx context.Context, e orchestration.Event, at time.Time) (bool, error) {
	return s.changed(ctx, "storing an event",
		"INSERT INTO orchestration.event (fief_id, kind, ref, received_at) VALUES ($1, $2, $3, $4) ON CONFLICT ON CONSTRAINT event_once DO NOTHING",
		string(e.Fief), string(e.Kind), e.Ref, at)
}

// Untaken returns the events of the fief that wait for a wake or are held, oldest first.
func (s *Store) Untaken(ctx context.Context, fief fiefs.ID) ([]app.StoredEvent, error) {
	rows, err := s.db.Query(ctx, "SELECT event_id, kind, ref, state = 'held' FROM orchestration.event WHERE fief_id = $1 AND state IN ('waiting', 'held') ORDER BY event_id", string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing a fief's events: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.StoredEvent, error) {
		e := app.StoredEvent{Event: orchestration.Event{Fief: fief}}
		scanErr := row.Scan(&e.ID, &e.Event.Kind, &e.Event.Ref, &e.Held)
		return e, scanErr //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("listing a fief's events: %w", err)
	}
	return out, nil
}

// Hold holds the events for the next wake.
func (s *Store) Hold(ctx context.Context, ids []app.EventID) error {
	return s.exec(ctx, "holding events", "UPDATE orchestration.event SET state = 'held' WHERE event_id = ANY($1) AND state = 'waiting'", ids)
}

// Record stores a new wake with the events it takes. A second open one of the fief is
// refused by the database.
func (s *Store) Record(ctx context.Context, w *app.Wake, events []app.EventID) (app.WakeID, error) {
	var due *time.Time
	if !w.Due.IsZero() {
		due = &w.Due
	}
	var id app.WakeID
	err := s.db.QueryRow(ctx, `
		WITH wake AS (
			INSERT INTO orchestration.wake (fief_id, agent_id, cause, due_at, no_prices, state, recorded_at, overdue_at, try, for_at)
			VALUES ($1, $2, $3, $4, $8, 'recorded', $5, $6, $9, $10) RETURNING wake_id
		), taken AS (
			UPDATE orchestration.event SET state = 'taken' WHERE event_id = ANY($7) RETURNING event_id
		), told AS (
			INSERT INTO orchestration.wake_event (wake_id, event_id) SELECT wake_id, event_id FROM wake, taken
		)
		SELECT wake_id FROM wake`,
		string(w.Fief), string(w.Agent), string(w.Cause), due, w.Recorded, w.Overdue, events, w.NoPrices, w.Try, w.For).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("storing a wake: %w", err)
	}
	return id, nil
}

// Start moves a recorded wake that isn't overdue to running, for the first caller only.
func (s *Store) Start(ctx context.Context, id app.WakeID, at, overdue time.Time) (bool, error) {
	return s.changed(ctx, "starting a wake",
		"UPDATE orchestration.wake SET state = 'running', started_at = $2, overdue_at = $3 WHERE wake_id = $1 AND state = 'recorded' AND overdue_at >= $2", id, at, overdue)
}

// Postpone moves when a recorded wake is overdue, once per time it was.
func (s *Store) Postpone(ctx context.Context, id app.WakeID, overdue time.Time) (bool, error) {
	return s.changed(ctx, "postponing a wake",
		"UPDATE orchestration.wake SET overdue_at = $2 WHERE wake_id = $1 AND state = 'recorded' AND overdue_at < $2", id, overdue)
}

// Heard stores when the wake's agent was awake, for the first caller only.
func (s *Store) Heard(ctx context.Context, id app.WakeID, at time.Time) error {
	return s.exec(ctx, "storing that an agent is awake",
		"UPDATE orchestration.wake SET awake_at = $2 WHERE wake_id = $1 AND awake_at IS NULL AND state = 'running'", id, at)
}

// GiveUp stores that the wake isn't tried again.
func (s *Store) GiveUp(ctx context.Context, id app.WakeID) error {
	return s.exec(ctx, "giving up a wake", "UPDATE orchestration.wake SET given_up = true WHERE wake_id = $1", id)
}

// AskStop stores that a running wake is to be stopped, for the first caller since before
// only. How it is to end stays as it was first asked. A decision that holds the fief sees it,
// and so does one that ends the wake, since both wait for the fief's row.
func (s *Store) AskStop(ctx context.Context, id app.WakeID, how app.End, at, before time.Time) (bool, error) {
	return s.changed(ctx, "asking for a wake to be stopped", `UPDATE orchestration.wake
		SET stop_state = CASE WHEN stop_since IS NULL THEN $2 ELSE stop_state END, stop_failure = CASE WHEN stop_since IS NULL THEN $5 ELSE stop_failure END,
			stop_block = CASE WHEN stop_since IS NULL THEN $6 ELSE stop_block END, stop_since = coalesce(stop_since, $3), stop_asked_at = $3
		WHERE wake_id = $1 AND state = 'running' AND (stop_asked_at IS NULL OR stop_asked_at <= $4)`, id, string(how.State), at, before, string(how.Failure), string(how.Block))
}

// EndWake ends a wake that is still in state was, for the first caller only, and holds
// its events unless it is done, or sets aside those that failed too often.
func (s *Store) EndWake(ctx context.Context, id app.WakeID, was orchestration.WakeState, end app.End, at time.Time) (bool, error) {
	ended, err := s.changed(ctx, "ending a wake",
		"UPDATE orchestration.wake SET state = $3, failure = $4, block = $5, ended_at = $6 WHERE wake_id = $1 AND state = $2 AND ended_at IS NULL",
		id, string(was), string(end.State), string(end.Failure), string(end.Block), at)
	if err != nil || !ended || end.State == orchestration.WakeDone {
		return ended, err
	}
	failed := 0
	if orchestration.BlamesEvents(end.State, end.Failure) {
		failed = 1
	}
	return true, s.exec(ctx, "holding a wake's events", `UPDATE orchestration.event SET failed_tellings = failed_tellings + $2,
		state = CASE WHEN failed_tellings + $2 >= $3 THEN 'set_aside' ELSE 'held' END
		WHERE event_id IN (SELECT event_id FROM orchestration.wake_event WHERE wake_id = $1)`, id, failed, orchestration.MaxFailedTellings)
}

// wakeColumns are what scanWake reads.
const wakeColumns = `SELECT wake_id, name, fief_id, agent_id, cause, due_at, no_prices, state, failure, block, overdue_at, recorded_at, started_at, ended_at, stop_since, stop_state, stop_failure, stop_block, awake_at, try, for_at, given_up,
	(SELECT coalesce(array_agg(e.kind ORDER BY e.event_id), '{}') FROM orchestration.wake_event t JOIN orchestration.event e USING (event_id) WHERE t.wake_id = w.wake_id),
	(SELECT coalesce(array_agg(e.ref ORDER BY e.event_id), '{}') FROM orchestration.wake_event t JOIN orchestration.event e USING (event_id) WHERE t.wake_id = w.wake_id),
	EXISTS (SELECT FROM orchestration.review r WHERE r.wake_id = w.wake_id)
	FROM orchestration.wake w `

func scanWake(row pgx.Row) (app.Wake, error) {
	var (
		w                                    app.Wake
		fief, agent                          string
		due, started, ended, stopping, awake *time.Time
		kinds, refs                          []string
	)
	err := row.Scan(&w.ID, &w.Name, &fief, &agent, &w.Cause, &due, &w.NoPrices, &w.State, &w.Failure, &w.Block, &w.Overdue, &w.Recorded, &started, &ended, &stopping, &w.StopFor.State, &w.StopFor.Failure, &w.StopFor.Block, &awake, &w.Try, &w.For, &w.GivenUp, &kinds, &refs, &w.Reviewed)
	if err != nil {
		return app.Wake{}, err //nolint:wrapcheck // the callers say what they were reading
	}
	w.Fief, w.Agent = fiefs.ID(fief), fiefsapp.AgentID(agent)
	w.Due, w.Started, w.Ended, w.StopSince = utc(due), utc(started), utc(ended), utc(stopping)
	w.Overdue, w.Recorded, w.For, w.Awake = w.Overdue.UTC(), w.Recorded.UTC(), w.For.UTC(), utc(awake)
	for i := range kinds {
		w.Events = append(w.Events, orchestration.Event{Fief: w.Fief, Kind: orchestration.EventKind(kinds[i]), Ref: refs[i]})
	}
	return w, nil
}

// Wake returns a wake, or app.ErrUnknownWake.
func (s *Store) Wake(ctx context.Context, id app.WakeID) (app.Wake, error) {
	return s.oneWake(ctx, "WHERE wake_id = $1", id)
}

// NamedWake returns the wake of the agent with the name, or app.ErrUnknownWake. PostgreSQL
// takes no text with a zero byte, which no name has.
func (s *Store) NamedWake(ctx context.Context, agent fiefsapp.AgentID, name app.WakeName) (app.Wake, error) {
	if !utf8.ValidString(string(name)) || strings.ContainsRune(string(name), 0) {
		return app.Wake{}, app.ErrUnknownWake
	}
	return s.oneWake(ctx, "WHERE name = $1 AND agent_id = $2", string(name), string(agent))
}

// oneWake returns the wake where says, or app.ErrUnknownWake.
func (s *Store) oneWake(ctx context.Context, where string, args ...any) (app.Wake, error) {
	w, err := scanWake(s.db.QueryRow(ctx, wakeColumns+where, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Wake{}, app.ErrUnknownWake
	}
	if err != nil {
		return app.Wake{}, fmt.Errorf("reading a wake: %w", err)
	}
	return w, nil
}

// OpenWake returns the fief's wake that hasn't ended, nil when there is none.
func (s *Store) OpenWake(ctx context.Context, fief fiefs.ID) (*app.Wake, error) {
	w, err := scanWake(s.db.QueryRow(ctx, wakeColumns+"WHERE fief_id = $1 AND ended_at IS NULL", string(fief)))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // no open wake is the ordinary answer
	}
	if err != nil {
		return nil, fmt.Errorf("reading a fief's open wake: %w", err)
	}
	return &w, nil
}

// WithOpenWake returns the fiefs that have an open wake.
func (s *Store) WithOpenWake(ctx context.Context) ([]fiefs.ID, error) {
	rows, err := s.db.Query(ctx, "SELECT fief_id FROM orchestration.wake WHERE ended_at IS NULL ORDER BY fief_id")
	if err != nil {
		return nil, fmt.Errorf("listing the open wakes: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[fiefs.ID])
	if err != nil {
		return nil, fmt.Errorf("listing the open wakes: %w", err)
	}
	return ids, nil
}

// CappedWakes counts the wakes events caused, without those that ended and reached no agent.
func (s *Store) CappedWakes(ctx context.Context, fief fiefs.ID, day orchestration.Day) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, "SELECT count(*) FROM orchestration.wake WHERE fief_id = $1 AND cause = 'event' AND (ended_at IS NULL OR awake_at IS NOT NULL) AND recorded_at >= $2 AND recorded_at < $3",
		string(fief), day.Begins, day.Ends).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting a day's wakes: %w", err)
	}
	return n, nil
}

// Wakes returns the fief's latest wakes, newest first.
func (s *Store) Wakes(ctx context.Context, fief fiefs.ID, limit int) ([]app.Wake, error) {
	rows, err := s.db.Query(ctx, wakeColumns+"WHERE fief_id = $1 ORDER BY wake_id DESC LIMIT $2", string(fief), limit)
	if err != nil {
		return nil, fmt.Errorf("listing a fief's wakes: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Wake, error) { return scanWake(row) })
	if err != nil {
		return nil, fmt.Errorf("listing a fief's wakes: %w", err)
	}
	return out, nil
}
