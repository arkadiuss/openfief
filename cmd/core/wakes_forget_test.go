package main

import (
	"context"
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// stored counts what the store has: events, wakes, and which wake told of which event.
func (f *wakesFixture) stored(t *testing.T) [3]int {
	t.Helper()
	var n [3]int
	noErr(t, "counting", f.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM orchestration.event), (SELECT count(*) FROM orchestration.wake),
		(SELECT count(*) FROM orchestration.wake_event)`).Scan(&n[0], &n[1], &n[2]))
	return n
}

// forget forgets what is old at the time, and checks what is left.
func (f *wakesFixture) forget(t *testing.T, at string, want [3]int) {
	t.Helper()
	f.setTime(t, at)
	noErr(t, "forgetting", f.wakes.Forget(t.Context()))
	if got := f.stored(t); got != want {
		t.Errorf("at %s %v events, wakes and tellings are left, want %v", at, got, want)
	}
}

// TestOldEventsAndWakesAreForgotten has a wake take one event, another be set aside after
// three wakes failed with it, one wait while agents are off, and one be taken by a wake that
// is still open. An event goes 90 days after its wake ended and a wake after a year, and
// what the owner or the agent hasn't seen stays.
func TestOldEventsAndWakesAreForgotten(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.happen(t, orchestration.EventFill, "told")
	f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { return errAgent })
	f.receive(t, orchestration.EventFill, "bad")
	for _, at := range []string{"2026-03-02 11:01", "2026-03-02 17:00", "2026-03-03 17:00"} {
		f.setTime(t, at)
		if err := f.look(t); !errors.Is(err, errAgent) {
			t.Fatalf("at %s: %v, want the agent's error", at, err)
		}
	}
	f.recorded(t, "open")
	f.sources.off = true
	f.receive(t, orchestration.EventOwnerFeedback, "waits")
	f.forget(t, "2026-05-31 11:00", [3]int{4, 5, 5}) // 90 days to the minute
	f.forget(t, "2026-05-31 11:01", [3]int{3, 5, 4})
	f.forget(t, "2027-03-02 11:00", [3]int{3, 5, 4}) // a year to the minute
	f.forget(t, "2027-03-02 11:01", [3]int{3, 4, 4})
	f.forget(t, "2030-01-01 00:00", [3]int{3, 1, 1})
	if n := f.events(t, "set_aside"); n != 1 {
		t.Errorf("%d events are set aside, want the one the owner hasn't seen", n)
	}
}

// TestOldEventsAreForgottenInParts has more old events and wakes than one transaction
// deletes.
func TestOldEventsAreForgottenInParts(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	_, err := f.pool.Exec(t.Context(), `
		WITH e AS (INSERT INTO orchestration.event (fief_id, kind, ref, state, received_at) SELECT 'fief-1', 'fill', 'exec-' || n, 'taken', $1 FROM generate_series(1, 1200) n RETURNING event_id),
		w AS (INSERT INTO orchestration.wake (fief_id, agent_id, cause, state, recorded_at, started_at, awake_at, ended_at, overdue_at, for_at)
			SELECT 'fief-1', 'agent-1', 'event', 'done', $1, $1, $1, $1, $1, $1 FROM generate_series(1, 1200) RETURNING wake_id)
		INSERT INTO orchestration.wake_event (wake_id, event_id)
			SELECT wake_id, event_id FROM (SELECT wake_id, row_number() OVER () AS n FROM w) w JOIN (SELECT event_id, row_number() OVER () AS n FROM e) e USING (n)`, f.at)
	noErr(t, "a long history", err)
	f.forget(t, "2028-01-01 00:00", [3]int{})
}
