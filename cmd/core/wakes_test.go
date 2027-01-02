package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
	"github.com/arkadiuss/openfief/internal/thesis"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// The fiefs' kills are what orchestration asks before it wakes an agent (D-275).
var _ orchestrationapp.Kills = (*fiefsapp.Fiefs)(nil)

var errAgent = errors.New("the agent failed")

// wakeLimits are the tests' limits, over the fixture's clock but for Run, which is real
// time.
func wakeLimits() orchestration.Limits {
	return orchestration.Limits{Start: 10 * time.Minute, Run: 30 * time.Minute, Stop: time.Minute, Prices: 2 * time.Hour, Failures: 3, KeepEvents: 90 * 24 * time.Hour, KeepWakes: 365 * 24 * time.Hour}
}

// wakeSources are what orchestration reads: real fiefs and kills, and switches, a horizon,
// a calendar and an audit log that the test sets.
type wakeSources struct {
	fiefs   *fiefsapp.Fiefs
	horizon thesis.Horizon
	// activeSince is when the fiefs last became active.
	activeSince time.Time
	// off, noSpiceDB and down are the switches: down has them unknown.
	off, noSpiceDB, down bool
	// noCalendar has the calendar unknown, and closed are the days the market is.
	noCalendar bool
	closed     map[string]bool
	// noPrices has the day's prices not arrive, and pricesDown their source unreachable.
	noPrices, pricesDown bool
	// other is another active fief beside fief-1, and over says that fief-1 is over.
	other fiefs.ID
	over  bool
	// unread is what reading the other fief fails with.
	unread error
	// suspended says that the fief is read as suspended.
	suspended bool
	// list is what is on the fief's list, and closes are each instrument's stored ones.
	list   []orchestrationapp.Instrument
	closes map[orchestrationapp.Instrument][]orchestration.DayClose
	// closesDown has the stored closes unreadable.
	closesDown bool
	// lost is the fief whose agent isn't the one it is leased to, and early the one SpiceDB
	// doesn't have yet.
	lost, early fiefs.ID
	// onSwitch and onCalendar, if set, run once, when the switch or the calendar is next read: what
	// another replica does between that and what follows from it.
	onSwitch, onCalendar func()
	// auditDown has the audit log take nothing.
	auditDown bool

	mu      sync.Mutex
	changes []orchestrationapp.Change
}

// once runs what is set, once.
func once(set *func()) {
	if fn := *set; fn != nil {
		*set = nil
		fn()
	}
}

func (s *wakeSources) AgentsOn(context.Context) (bool, error) {
	once(&s.onSwitch)
	if s.down {
		return true, errSourceDown
	}
	return !s.off, nil
}

func (s *wakeSources) PermissionsEnforced(context.Context) (bool, error) { return !s.noSpiceDB, nil }

func (s *wakeSources) View(ctx context.Context, id fiefs.ID) (orchestrationapp.FiefView, error) {
	if id == s.other && s.unread != nil {
		return orchestrationapp.FiefView{}, s.unread
	}
	r, err := s.fiefs.Get(ctx, id)
	if err != nil {
		return orchestrationapp.FiefView{}, err //nolint:wrapcheck // the test reads the fiefs' own error
	}
	view := orchestrationapp.FiefView{Agent: r.Agent, State: r.Fief.State, ActiveSince: s.activeSince, Horizon: s.horizon, Leased: orchestration.Yes, Granted: orchestration.Yes}
	if s.suspended {
		view.State = fiefs.StateSuspended
	}
	switch id {
	case s.lost:
		view.Leased, view.Granted = orchestration.No, orchestration.Unknown
	case s.early:
		view.Granted = orchestration.No
	}
	return view, nil
}

func (s *wakeSources) Followable(context.Context) ([]fiefs.ID, error) {
	if s.over {
		return nil, nil
	}
	if s.other != "" {
		return []fiefs.ID{"fief-1", s.other}, nil
	}
	return []fiefs.ID{"fief-1"}, nil
}

func (s *wakeSources) Arrived(context.Context, fiefs.ID, time.Time) (bool, error) {
	if s.pricesDown {
		return true, errSourceDown
	}
	return !s.noPrices, nil
}

func (s *wakeSources) List(context.Context, fiefs.ID) ([]orchestrationapp.Instrument, error) {
	return s.list, nil
}

func (s *wakeSources) Closes(_ context.Context, in orchestrationapp.Instrument, _ kernel.Date) ([]orchestration.DayClose, error) {
	if s.closesDown {
		return nil, errSourceDown
	}
	return s.closes[in], nil
}

// Sessions has a session on every day from Monday to Friday that isn't closed, until 17:00
// UTC.
func (s *wakeSources) Sessions(_ context.Context, _ fiefs.ID, from, until time.Time) (orchestration.Calendar, error) {
	once(&s.onCalendar)
	if s.noCalendar {
		return orchestration.Calendar{}, errSourceDown
	}
	out := orchestration.Calendar{Through: until}
	day := time.Date(from.Year(), from.Month(), from.Day(), 17, 0, 0, 0, time.UTC).AddDate(0, 0, -7)
	for ; !day.After(until); day = day.AddDate(0, 0, 1) {
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || s.closed[day.Format(time.DateOnly)] {
			continue
		}
		date, err := kernel.NewDate(day.Year(), day.Month(), day.Day())
		if err != nil {
			return orchestration.Calendar{}, err //nolint:wrapcheck // the fixture's own dates
		}
		out.Sessions = append(out.Sessions, orchestration.TradingSession{Date: date, Close: day})
	}
	return out, nil
}

func (s *wakeSources) RecordChange(_ context.Context, c *orchestrationapp.Change) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auditDown {
		return errSourceDown
	}
	s.changes = append(s.changes, *c)
	return nil
}

// wakesFixture is the ledger's fixture with fief-1 active, on a Monday at 10:00 UTC, and
// orchestration over the same database.
type wakesFixture struct {
	*ledgerFixture

	sources *wakeSources
	runner  *runnertest.Runner
	wakes   *orchestrationapp.Wakes
	// ahead is how far the replica's clock is ahead of the database's.
	ahead time.Duration
}

// clockedWakes is orchestration's store with a clock of the test's.
type clockedWakes struct {
	*orchestrationpg.Store

	now func() time.Time
}

func (s clockedWakes) Now(context.Context) (time.Time, error) { return s.now(), nil }

func newWakesFixture(t *testing.T) *wakesFixture {
	t.Helper()
	f := newLedgerFixture(t)
	noErr(t, "migrating", errors.Join(orchestrationpg.Migrate(t.Context(), f.pool), orchestrationpg.Migrate(t.Context(), f.pool)))
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	return wakesOn(t, f)
}

// wakesOn is orchestration over f's database, which has its schema.
func wakesOn(t *testing.T, f *ledgerFixture) *wakesFixture {
	t.Helper()
	w := &wakesFixture{ledgerFixture: f, sources: &wakeSources{fiefs: f.fiefs, horizon: thesis.HorizonShortTerm, activeSince: f.at}, runner: &runnertest.Runner{}}
	w.wakes = w.service(t, jobs.Queued{Client: f.outbox.insert, Tx: func(ctx context.Context) (pgx.Tx, bool) {
		tx, ok := txOf(ctx)
		return tx.Tx, ok
	}})
	return w
}

// service is orchestration on another replica.
func (f *wakesFixture) service(t *testing.T, queue orchestrationapp.Queue) *orchestrationapp.Wakes {
	t.Helper()
	s, err := orchestrationapp.New(&orchestrationapp.Setup{
		Store: clockedWakes{Store: orchestrationpg.New(joined(f.pool)), now: func() time.Time { return f.at.Add(-f.ahead) }}, Fiefs: f.sources, Kills: f.fiefs, Switches: f.sources, Calendar: f.sources, Prices: f.sources, Lists: f.sources, Closes: f.sources,
		Runner: f.runner, Queue: queue, Auditor: f.sources,
		Figures: reviewFigures{pages: &fiefPages{fiefs: fiefspg.New(joined(f.pool)), log: slog.New(slog.DiscardHandler)}}, Limits: wakeLimits(), Location: time.UTC, Now: func() time.Time { return f.at },
	})
	noErr(t, "building orchestration", err)
	return s
}

// queuedJob is a job of orchestration's, taken from the queue.
type queuedJob struct {
	kind string
	args []byte
}

// job takes the oldest orchestration job from the queue, nil when there is none.
func (f *wakesFixture) job(t *testing.T) *queuedJob {
	t.Helper()
	var j queuedJob
	err := f.pool.QueryRow(t.Context(), `DELETE FROM river.river_job WHERE id = (SELECT min(id) FROM river.river_job WHERE kind LIKE 'orchestration.%')
		RETURNING kind, args`).Scan(&j.kind, &j.args)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	noErr(t, "taking a job", err)
	return &j
}

// drain works the queue until it is empty, and returns what the jobs failed with.
func (f *wakesFixture) drain(t *testing.T) error {
	t.Helper()
	var errs []error
	for {
		j := f.job(t)
		if j == nil {
			return errors.Join(errs...)
		}
		switch j.kind {
		case jobs.Consider{}.Kind():
			var a jobs.Consider
			noErr(t, "reading a job", json.Unmarshal(j.args, &a))
			errs = append(errs, f.wakes.PriceMoves(t.Context(), a.Fief), f.wakes.Consider(t.Context(), a.Fief))
		case jobs.Run{}.Kind():
			var a jobs.Run
			noErr(t, "reading a job", json.Unmarshal(j.args, &a))
			_, err := f.wakes.Run(t.Context(), a.Wake)
			errs = append(errs, err)
		case jobs.Stop{}.Kind():
			var a jobs.Stop
			noErr(t, "reading a job", json.Unmarshal(j.args, &a))
			errs = append(errs, f.wakes.Stop(t.Context(), a.Wake))
		default:
			t.Fatalf("a job of kind %s", j.kind)
		}
	}
}

// tick looks at every fief at the time, 2026-03-02 being a Monday, and works what follows.
func (f *wakesFixture) tick(t *testing.T, at string) {
	t.Helper()
	f.setTime(t, at)
	noErr(t, "looking at "+at, f.wakes.Tick(t.Context()))
	noErr(t, "working the queue at "+at, f.drain(t))
}

// look looks at every fief and works what follows, and returns what failed.
func (f *wakesFixture) look(t *testing.T) error {
	t.Helper()
	return errors.Join(f.wakes.Tick(t.Context()), f.drain(t))
}

func (f *wakesFixture) setTime(t *testing.T, at string) {
	t.Helper()
	now, err := time.Parse("2006-01-02 15:04", at)
	noErr(t, "the time", err)
	f.at = now
}

func (f *wakesFixture) receive(t *testing.T, kind orchestration.EventKind, ref string) {
	t.Helper()
	noErr(t, "receiving "+ref, f.wakes.Receive(t.Context(), orchestration.Event{Fief: "fief-1", Kind: kind, Ref: ref}))
}

// happen receives an event and works what follows.
func (f *wakesFixture) happen(t *testing.T, kind orchestration.EventKind, ref string) {
	t.Helper()
	f.receive(t, kind, ref)
	noErr(t, "working the queue", f.drain(t))
}

// want checks the fief's wakes, oldest first: each its cause, state and events' references.
func (f *wakesFixture) want(t *testing.T, want ...string) {
	t.Helper()
	const limit = 100
	history, err := f.wakes.History(t.Context(), "fief-1", limit)
	noErr(t, "listing the wakes", err)
	got := make([]string, len(history))
	for i := range history {
		w := &history[i]
		parts := []string{string(w.Cause), string(w.State)}
		if w.State == orchestration.WakeFailed {
			parts = append(parts, string(w.Failure)+string(w.Block))
		}
		for _, e := range w.Events {
			parts = append(parts, e.Ref)
		}
		got[len(history)-1-i] = strings.Join(parts, " ")
	}
	if diff := cmp.Diff(append([]string{}, want...), got); diff != "" {
		t.Errorf("the wakes (-want +got):\n%s", diff)
	}
}

// TestAgentWakesOnItsSchedule checks a short-term thesis's wake after each trading day's
// close, one for several missed, and a long-term one's each week (D-260).
func TestAgentWakesOnItsSchedule(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.sources.closed = map[string]bool{"2026-03-04": true}
	f.tick(t, "2026-03-02 10:00")
	f.tick(t, "2026-03-02 16:59")
	f.want(t)
	f.tick(t, "2026-03-02 17:00")
	f.tick(t, "2026-03-02 17:01")
	f.want(t, "schedule done")
	f.tick(t, "2026-03-03 17:05")
	f.tick(t, "2026-03-04 20:00") // closed
	f.want(t, "schedule done", "schedule done")
	f.tick(t, "2026-03-10 09:00") // the core was down for three closes
	f.want(t, "schedule done", "schedule done", "schedule done")
	if ran := f.runner.Ran(); !ran[2].Due.Equal(time.Date(2026, 3, 9, 17, 0, 0, 0, time.UTC)) || ran[2].Agent != "agent-1" {
		t.Errorf("the third wake was of %s, due %s", ran[2].Agent, ran[2].Due)
	}
	f.sources.horizon = thesis.HorizonLongTerm // the fief began on a Monday
	for _, day := range []string{"10", "11", "12", "13"} {
		f.tick(t, "2026-03-"+day+" 18:00")
	}
	f.want(t, "schedule done", "schedule done", "schedule done")
	f.tick(t, "2026-03-16 17:00")
	f.want(t, "schedule done", "schedule done", "schedule done", "schedule done")
}

// TestEventDeliveredAgainWakesOnce delivers one event many times, at once and after its
// wake.
func TestEventDeliveredAgainWakesOnce(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := f.wakes.Receive(t.Context(), orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: "exec-1"}); err != nil {
				t.Errorf("receiving: %v", err)
			}
		})
	}
	wg.Wait()
	noErr(t, "working the queue", f.drain(t))
	f.happen(t, orchestration.EventFill, "exec-1")
	f.want(t, "event done exec-1")
}

// TestEventIsKeptWithWhatItTellsOf checks that an event of a change that isn't stored
// isn't either.
func TestEventIsKeptWithWhatItTellsOf(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	err := orchestrationpg.New(joined(f.pool)).InTx(t.Context(), func(ctx context.Context) error {
		return errors.Join(f.wakes.Receive(ctx, orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: "exec-1"}), errAgent)
	})
	if !errors.Is(err, errAgent) {
		t.Fatalf("the change: %v", err)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.event"); n != 0 {
		t.Errorf("%d events are stored, want none", n)
	}
	noErr(t, "working the queue", f.drain(t))
	f.want(t)
}

// TestEventsDuringAWakeCauseOneMore has a fill, a denial and a due schedule arrive while
// the agent runs.
func TestEventsDuringAWakeCauseOneMore(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		if len(f.runner.Ran()) > 1 {
			return nil
		}
		return errors.Join(
			f.wakes.Receive(ctx, orchestration.Event{Fief: w.Fief, Kind: orchestration.EventFill, Ref: "exec-2"}),
			f.wakes.Receive(ctx, orchestration.Event{Fief: w.Fief, Kind: orchestration.EventFill, Ref: "exec-3"}),
			f.wakes.Consider(ctx, w.Fief))
	})
	f.happen(t, orchestration.EventFill, "exec-1")
	f.want(t, "event done exec-1", "event done exec-2 exec-3")
}

// TestCapOnEventWakes checks the day's three event wakes, with a schedule's and that
// of a fief become active beside them, and what becomes of an event over the cap (D-260).
func TestCapOnEventWakes(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	for _, ref := range []string{"a", "b", "c", "d"} {
		f.happen(t, orchestration.EventPolicyDenied, ref)
	}
	f.want(t, "event done a", "event done b", "event done c")
	f.happen(t, orchestration.EventActivated, "approval-2")
	f.want(t, "event done a", "event done b", "event done c", "activation done d approval-2")
	f.happen(t, orchestration.EventPriceTrigger, "e")
	f.tick(t, "2026-03-02 17:00")
	f.happen(t, orchestration.EventApprovalDecided, "f")
	f.tick(t, "2026-03-03 00:01") // what was over the cap wakes nobody the next day either
	f.happen(t, orchestration.EventFill, "g")
	f.want(t, "event done a", "event done b", "event done c", "activation done d approval-2", "schedule done e", "event done f g")
}

// TestNobodyIsWokenWhileItMayNotBe checks each switch that is in the way for a while, with
// events and a due schedule: nobody is woken meanwhile. The events are given up as causes and
// go with the next wake. The schedule's still starts within the time one waits for prices,
// and is given up after it.
func TestNobodyIsWokenWhileItMayNotBe(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(s *wakeSources, on bool){
		"agents off":         func(s *wakeSources, on bool) { s.off = on },
		"no SpiceDB":         func(s *wakeSources, on bool) { s.noSpiceDB = on },
		"off, calendar down": func(s *wakeSources, on bool) { s.off, s.noCalendar = on, on },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newWakesFixture(t)
			f.tick(t, "2026-03-02 11:00")
			set(f.sources, true)
			f.happen(t, orchestration.EventFill, "exec-1")
			f.happen(t, orchestration.EventActivated, "approval-2")
			f.tick(t, "2026-03-02 17:00")
			set(f.sources, false)
			f.want(t)
			f.tick(t, "2026-03-02 17:01")
			f.want(t, "schedule done exec-1 approval-2")
			set(f.sources, true)
			f.tick(t, "2026-03-03 17:00")
			f.tick(t, "2026-03-03 19:00")
			set(f.sources, false)
			f.tick(t, "2026-03-03 19:01")
			f.want(t, "schedule done exec-1 approval-2")
			f.tick(t, "2026-03-04 17:00")
			f.want(t, "schedule done exec-1 approval-2", "schedule done")
		})
	}
}

// TestNobodyIsWokenWhileItIsntKnown checks that an unknown switch wakes nobody and gives
// nothing up (D-212).
func TestNobodyIsWokenWhileItIsntKnown(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.sources.down = true
	f.receive(t, orchestration.EventFill, "exec-1")
	if err := f.drain(t); !errors.Is(err, orchestrationapp.ErrNotKnown) || !errors.Is(err, errSourceDown) {
		t.Errorf("considering it: %v, want ErrNotKnown with its cause", err)
	}
	f.want(t)
	f.sources.down = false
	f.tick(t, "2026-03-02 11:05")
	f.want(t, "event done exec-1")
}

// TestKillKeepsAgentsAsleep kills for real, also between a wake's record and its start,
// and wakes nobody for what happens under the kill (D-275).
func TestKillKeepsAgentsAsleep(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.receive(t, orchestration.EventFill, "exec-1")
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	f.want(t, "event recorded exec-1")
	_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "event failed blockedkill exec-1")
	f.happen(t, orchestration.EventActivated, "approval-2")
	f.tick(t, "2026-03-03 17:00")
	f.want(t, "event failed blockedkill exec-1")
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, f.newest(t, fiefsapp.Scope{Agent: "agent-1"}).ID, newApproval()))
	f.tick(t, "2026-03-04 17:00") // the fief is still suspended
	if ran := f.runner.Ran(); len(ran) != 0 {
		t.Errorf("%d wakes ran, want none", len(ran))
	}
}

// TestCalendarDownKeepsEventsWaking checks that a calendar that can't be read holds back
// scheduled wakes only.
func TestCalendarDownKeepsEventsWaking(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.sources.noCalendar = true
	f.receive(t, orchestration.EventFill, "exec-1")
	if err := f.drain(t); !errors.Is(err, errSourceDown) {
		t.Errorf("considering it: %v, want the calendar's error", err)
	}
	f.want(t, "event done exec-1")
	f.setTime(t, "2026-03-02 18:00")
	if err := f.look(t); !errors.Is(err, errSourceDown) {
		t.Errorf("the schedule: %v, want the calendar's error", err)
	}
	f.sources.noCalendar = false
	f.tick(t, "2026-03-02 18:01")
	f.want(t, "event done exec-1", "schedule done")
}

// TestReplicasWakeAnAgentOnceAtATime has several replicas look at the fief and work the
// queue at once, while events arrive.
func TestReplicasWakeAnAgentOnceAtATime(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	noErr(t, "raising the cap", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 1000))
	f.setTime(t, "2026-03-02 17:00")
	const replicas, rounds = 6, 5
	var wg sync.WaitGroup
	for i := range replicas {
		wg.Go(func() {
			for n := range rounds {
				e := orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: fmt.Sprintf("exec-%d-%d", i, n)}
				if err := errors.Join(f.wakes.Receive(t.Context(), e), f.wakes.Consider(t.Context(), e.Fief), f.runOpen(t.Context())); err != nil {
					t.Errorf("a replica: %v", err)
				}
			}
		})
	}
	wg.Wait()
	noErr(t, "working the queue", f.drain(t))
	if n := f.runner.Together(); n != 1 {
		t.Errorf("%d wakes of the fief ran at once, want 1", n)
	}
	told := f.told()
	if n := told["schedule"]; len(told) != replicas*rounds+1 || n != 1 {
		t.Errorf("told of %d events, with %d scheduled wakes; want %d and 1", len(told)-1, n, replicas*rounds)
	}
	for ref, n := range told {
		if n != 1 {
			t.Errorf("the agent was told of %s %d times", ref, n)
		}
	}
}

// told returns how often the agent was told of each event, and of its schedule.
func (f *wakesFixture) told() map[string]int {
	told := map[string]int{}
	ran := f.runner.Ran()
	for i := range ran {
		if ran[i].Cause == orchestration.CauseSchedule {
			told["schedule"]++
		}
		for _, e := range ran[i].Events {
			told[e.Ref]++
		}
	}
	return told
}

// TestReplicasOverlap has another replica do a whole wake while this one is about to
// record the same scheduled one, and about to start the same recorded one.
func TestReplicasOverlap(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.setTime(t, "2026-03-02 17:00")
	f.sources.onCalendar = func() { f.tick(t, "2026-03-02 17:00") }
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	noErr(t, "working the queue", f.drain(t))
	f.want(t, "schedule done")

	f.receive(t, orchestration.EventFill, "exec-1")
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	f.sources.onSwitch = func() { noErr(t, "running it on another replica", f.runOpen(t.Context())) }
	noErr(t, "running it", f.runOpen(t.Context()))
	f.want(t, "schedule done", "event done exec-1")
	if n := len(f.runner.Ran()); n != 2 {
		t.Errorf("%d wakes ran, want each once", n)
	}
}

// runOpen runs the fief's open wake, if it has one, as a job repeated on another replica
// does.
func (f *wakesFixture) runOpen(ctx context.Context) error {
	w, err := orchestrationpg.New(joined(f.pool)).OpenWake(ctx, "fief-1")
	if err != nil || w == nil {
		return err //nolint:wrapcheck // the test reads it
	}
	_, err = f.wakes.Run(ctx, w.ID)
	return err //nolint:wrapcheck // as above
}

// TestCrashMidWakeLeavesNoFiefStuck crashes a core while an agent runs: another replica
// stops the agent once it is overdue, ends the wake, and tells the next one of its events.
func TestCrashMidWakeLeavesNoFiefStuck(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tick(t, "2026-03-02 11:00")
	f.runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { panic("the core crashes") })
	f.receive(t, orchestration.EventFill, "exec-1")
	func() {
		defer func() { _ = recover() }() //nolint:errcheck // the crash is the test's own
		_ = f.drain(t)                   //nolint:errcheck // it never returns
	}()
	f.runner.OnRun(nil)
	f.tick(t, "2026-03-02 11:32") // within its time, the time to stop it and a minute to store that
	f.want(t, "event running exec-1")
	f.setTime(t, "2026-03-02 11:33")
	f.runner.FailStop(errAgent)
	if err := f.look(t); !errors.Is(err, errAgent) {
		t.Errorf("an agent that can't be stopped: %v, want its error", err)
	}
	f.want(t, "event running exec-1") // no second wake beside one that may still run
	f.runner.FailStop(nil)
	f.tick(t, "2026-03-02 11:34") // asked again
	f.want(t, "event failed core_lost exec-1")
	if n := len(f.runner.Stopped()); n != 1 {
		t.Errorf("%d wakes were stopped, want the one that crashed", n)
	}
	f.tick(t, "2026-03-02 12:30") // the agent had heard of it, so it isn't tried again
	f.want(t, "event failed core_lost exec-1")
	f.tick(t, "2026-03-02 17:00")
	f.want(t, "event failed core_lost exec-1", "schedule done exec-1")
}

// TestLostJobIsAskedForAgain drops the job of a recorded wake.
func TestLostJobIsAskedForAgain(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.receive(t, orchestration.EventFill, "exec-1")
	noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
	_, err := f.pool.Exec(t.Context(), "DELETE FROM river.river_job WHERE kind LIKE 'orchestration.%'")
	noErr(t, "losing the jobs", err)
	f.tick(t, "2026-03-02 10:10")
	f.want(t, "event recorded exec-1")
	f.tick(t, "2026-03-02 10:11")
	f.want(t, "event done exec-1")
}

// TestWakeEndsAsItWent checks a wake that fails, one that takes too long and one cut short
// by the core's end, each stopped first.
func TestWakeEndsAsItWent(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	hang := func(ctx context.Context, _ *orchestrationapp.Wake) error { <-ctx.Done(); return ctx.Err() }
	quick := *f.wakes
	quick.Limits.Run = time.Millisecond
	stopping, stop := context.WithCancel(t.Context())
	tests := []struct {
		name  string
		ctx   context.Context //nolint:containedctx // which one the wake runs under is what differs
		wakes *orchestrationapp.Wakes
		onRun func(context.Context, *orchestrationapp.Wake) error
		err   error
	}{
		{"a", t.Context(), f.wakes, func(context.Context, *orchestrationapp.Wake) error { return errAgent }, errAgent},
		{"b", t.Context(), &quick, hang, context.DeadlineExceeded},
		{"c", stopping, f.wakes, func(ctx context.Context, w *orchestrationapp.Wake) error { stop(); return hang(ctx, w) }, context.Canceled},
	}
	for _, tt := range tests {
		f.runner.OnRun(tt.onRun)
		f.receive(t, orchestration.EventFill, tt.name)
		noErr(t, "considering", f.wakes.Consider(t.Context(), "fief-1"))
		w, err := orchestrationpg.New(joined(f.pool)).OpenWake(t.Context(), "fief-1")
		noErr(t, "finding the wake", err)
		ended, err := tt.wakes.Run(tt.ctx, w.ID)
		if !errors.Is(err, tt.err) || !ended.State.Ended() {
			t.Errorf("%s: %s, %v; want it ended with %v", tt.name, ended.State, err, tt.err)
		}
	}
	f.want(t, "event failed agent a", "event timed_out a b", "event failed core_stopped a b c")
	if n := len(f.runner.Stopped()); n != len(tests) {
		t.Errorf("%d wakes were stopped, want all", n)
	}
}

// TestOwnerSetsWhenAnAgentWakes checks the schedule and the cap the owner sets: only in
// their session, audited, and waking nobody for a time that passed.
func TestOwnerSetsWhenAnAgentWakes(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.sources.horizon = thesis.HorizonLongTerm
	f.tick(t, "2026-03-03 11:00") // a Tuesday
	plan := func(want orchestrationapp.Plan) {
		t.Helper()
		got, err := f.wakes.Plan(t.Context(), "fief-1")
		noErr(t, "planning", err)
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("the plan (-want +got):\n%s", diff)
		}
	}
	plan(orchestrationapp.Plan{
		Schedule:   orchestration.Schedule{Cadence: orchestration.CadenceWeekly, Weekday: time.Tuesday},
		EventWakes: orchestration.DefaultEventWakes, Next: time.Date(2026, 3, 3, 17, 0, 0, 0, time.UTC),
	})
	f.tick(t, "2026-03-03 17:00")
	daily := orchestration.Schedule{Cadence: orchestration.CadenceTradingDay}
	f.setTime(t, "2026-03-05 18:00")
	if err := f.wakes.SetSchedule(t.Context(), "agent-1", "fief-1", daily); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("setting it as nobody: %v, want ErrOwnerNeeded", err)
	}
	if err := f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-9", daily); !errors.Is(err, fiefsapp.ErrUnknownFief) {
		t.Errorf("of an unknown fief: %v, want ErrUnknownFief", err)
	}
	f.sources.auditDown = true
	if err := f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", daily); !errors.Is(err, errSourceDown) {
		t.Errorf("with the audit log down: %v, want it refused", err)
	}
	f.sources.auditDown = false
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM orchestration.fief WHERE cadence IS NOT NULL"); n != 0 {
		t.Errorf("a refused schedule is stored")
	}
	noErr(t, "setting the schedule", f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", daily))
	noErr(t, "setting the cap", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 0))
	plan(orchestrationapp.Plan{Schedule: daily, OwnerSet: true, Next: time.Date(2026, 3, 6, 17, 0, 0, 0, time.UTC)})
	f.tick(t, "2026-03-05 18:01")
	f.happen(t, orchestration.EventFill, "exec-1")
	f.want(t, "schedule done")
	f.tick(t, "2026-03-06 17:00")
	f.want(t, "schedule done", "schedule done exec-1")
	noErr(t, "setting the same schedule", f.wakes.SetSchedule(t.Context(), ownerSessionID, "fief-1", daily))
	noErr(t, "setting the same cap", f.wakes.SetEventWakes(t.Context(), ownerSessionID, "fief-1", 0))
	kinds := map[orchestrationapp.ChangeKind]int{}
	for i := range f.sources.changes {
		c := &f.sources.changes[i]
		kinds[c.Kind]++
		if (c.Session == string(ownerSessionID)) != (c.Kind != orchestrationapp.ChangeWake) {
			t.Errorf("a change of %s names the session %q", c.Kind, c.Session)
		}
	}
	if diff := cmp.Diff(map[orchestrationapp.ChangeKind]int{orchestrationapp.ChangeSchedule: 1, orchestrationapp.ChangeEventWakes: 1, orchestrationapp.ChangeWake: 6}, kinds); diff != "" {
		t.Errorf("the audit entries (-want +got):\n%s", diff)
	}
}

// TestWakesOnRiver runs an event's wake over a River client that works the jobs, and has
// it forget an old event.
func TestWakesOnRiver(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	ran := make(chan orchestrationapp.Wake, 1)
	f.runner.OnRun(func(_ context.Context, w *orchestrationapp.Wake) error { ran <- *w; return nil })
	workers := river.NewWorkers()
	noErr(t, "registering", jobs.Register(workers, f.wakes, wakeLimits(), slog.New(slog.DiscardHandler)))
	client, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Schema: valuationpg.RiverSchema, Workers: workers, PeriodicJobs: jobs.Periodic(), Logger: slog.New(slog.DiscardHandler),
		Queues: map[string]river.QueueConfig{jobs.Queue: {MaxWorkers: 2}, jobs.WakeQueue: {MaxWorkers: 1}, jobs.StopQueue: {MaxWorkers: 1}},
	})
	noErr(t, "river", err)
	f.receive(t, orchestration.EventFill, "exec-1")
	_, err = f.pool.Exec(t.Context(), "INSERT INTO orchestration.event (fief_id, kind, ref, state, received_at) VALUES ('fief-1', 'fill', 'old', 'taken', '2025-01-01')")
	noErr(t, "an old event", err)
	noErr(t, "starting", client.Start(t.Context()))
	select {
	case w := <-ran:
		if w.Cause != orchestration.CauseEvent || len(w.Events) != 1 {
			t.Errorf("the wake's cause is %s with %d events", w.Cause, len(w.Events))
		}
	case <-time.After(30 * time.Second):
		t.Error("no wake ran")
	}
	f.until(t, "SELECT NOT EXISTS (SELECT FROM orchestration.event WHERE ref = 'old')")
	noErr(t, "stopping", client.Stop(context.WithoutCancel(t.Context())))
	f.want(t, "event done exec-1")
}
