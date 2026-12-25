package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// loggedJobs returns the jobs whose entries the log holds, in the order of the log.
func loggedJobs(t *testing.T, pool *pgxpool.Pool) []int64 {
	t.Helper()
	var out []int64
	noErr(t, "reading the log", identitypg.New(pool).AuditChain(t.Context(), func(e *identity.ChainedAuditEntry) error {
		if e.OutboxJob != nil {
			out = append(out, *e.OutboxJob)
		}
		return nil
	}))
	return out
}

// waitingJobs returns how many audit entries wait in the outbox.
func waitingJobs(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	noErr(t, "counting the entries that wait", pool.QueryRow(t.Context(),
		"SELECT count(*) FROM river.river_job WHERE queue = 'audit' AND state <> 'completed'").Scan(&n))
	return n
}

// soon returns once ok says so, and fails the test when that takes longer than within.
func soon(t *testing.T, what string, within time.Duration, ok func() bool) {
	t.Helper()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for began := time.Now(); !ok(); <-tick.C {
		if time.Since(began) > within {
			t.Fatalf("%s took longer than %s", what, within)
		}
	}
}

// afterOutage is how long the entries may take to go on once nothing keeps them any more:
// the next look at the outbox, and time for a loaded machine.
const afterOutage = auditSweepEvery + 5*time.Second

// TestAuditLogCatchesUpAfterAnOutage has the log away while an agent trades, for so long
// that River would wait sixteen seconds and more before it tries an entry again. Once the
// log is back, new orders are taken within seconds, and the log has every entry in the order
// of the changes: the fixture rebuilds the trading from it at the end.
func TestAuditLogCatchesUpAfterAnOutage(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.realLog(t)
	stop := startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	f.placed(t, "before", execution.SideBuy, 1)
	soon(t, "writing the first entries", afterOutage, func() bool { return waitingJobs(t, f.pool) == 0 })

	f.sql(t, "ALTER TABLE identity.audit_log RENAME TO away")
	noErr(t, "withdrawing", f.gateway.Cancel(t.Context(), "fief-1", "before", execution.EventCancel))
	f.tryFor(t, 10*time.Second)
	soon(t, "failing twice", time.Minute, func() bool {
		return one[bool](t, f.ledgerFixture, "SELECT bool_and(coalesce(array_length(errors, 1), 0) >= 2) FROM river.river_job WHERE queue = 'audit' AND state <> 'completed'")
	})
	if err := f.sources.log.AuditLog(t.Context()); err == nil {
		t.Error("the log is said to be written while it is gone")
	}
	f.sql(t, "ALTER TABLE identity.away RENAME TO audit_log")
	soon(t, "catching up", afterOutage, func() bool { return waitingJobs(t, f.pool) == 0 })
	noErr(t, "asking for the log", f.sources.log.AuditLog(t.Context()))
	f.submit(t, "fief-1", "after", execution.SideBuy, 1)
	soon(t, "writing the last entry", afterOutage, func() bool { return waitingJobs(t, f.pool) == 0 })
	stop()
	if got := loggedJobs(t, f.pool); !slices.IsSorted(got) {
		t.Errorf("the log has the entries of the jobs %v, want them in their order", got)
	}
}

// stuckLog is the log of a core that dies while it writes: it answers nothing until the
// test ends.
type stuckLog struct{ until chan struct{} }

func (l stuckLog) AppendAuditOnce(context.Context, int64, *identity.AuditEntry) (bool, error) {
	<-l.until
	return false, errDied
}

func (l stuckLog) AppendAuditBatch(context.Context, []identitypg.OutboxEntry) error {
	<-l.until
	return errDied
}

var errDied = errors.New("the core died")

// TestEntryOfADeadCoreIsWrittenByTheNext has a core die while it writes an entry, whose job
// River then has as running for an hour: the next core writes it at once.
func TestEntryOfADeadCoreIsWrittenByTheNext(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	dead := stuckLog{until: make(chan struct{})}
	startAuditWorkers(t, f.pool, dead)
	t.Cleanup(func() { close(dead.until) })
	f.enqueue(t, "acc-1")
	f.waitUntil(t, "the entry's job runs", "SELECT EXISTS (SELECT FROM river.river_job WHERE queue = 'audit' AND state = 'running')")

	startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	soon(t, "writing the entry", afterOutage, func() bool { return waitingJobs(t, f.pool) == 0 })
	if got := f.loggedAs(t); got != "acc-1" {
		t.Errorf("the log has the accounts %q, want the one", got)
	}
}

// TestManyEntriesAreWrittenAtOnce has 600 entries wait, a few seconds of an agent that
// floods the core: they are written in a few seconds too, not one by one.
func TestManyEntriesAreWrittenAtOnce(t *testing.T) {
	t.Parallel()
	const waiting = 600
	f := newOutboxFixture(t)
	first := f.enqueue(t, "acc-1")
	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO river.river_job (state, kind, args, queue, max_attempts)
		SELECT 'available', kind, args, queue, max_attempts FROM river.river_job, generate_series(2, $2) WHERE id = $1`, first, waiting); err != nil {
		t.Fatalf("filling the outbox: %v", err)
	}
	startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	soon(t, "writing the entries", 20*time.Second, func() bool { return waitingJobs(t, f.pool) == 0 })
	if got := loggedJobs(t, f.pool); len(got) != waiting || !slices.IsSorted(got) {
		t.Errorf("%d entries are written, want %d in their order", len(got), waiting)
	}
}

// failingLog fails to write the entry of one job, as when the log goes away just then.
type failingLog struct {
	*identitypg.Store

	job int64
}

func (l *failingLog) AppendAuditOnce(ctx context.Context, key int64, e *identity.AuditEntry) (bool, error) {
	if key == l.job {
		return false, errDied
	}
	return l.Store.AppendAuditOnce(ctx, key, e) //nolint:wrapcheck // the store's own error
}

func (l *failingLog) AppendAuditBatch(ctx context.Context, entries []identitypg.OutboxEntry) error {
	if slices.ContainsFunc(entries, func(e identitypg.OutboxEntry) bool { return e.Job == l.job }) {
		return errDied
	}
	return l.Store.AppendAuditBatch(ctx, entries) //nolint:wrapcheck // the store's own error
}

// TestNoEntryOvertakesOneThatFails has the second of three entries fail to be written: the
// third waits for it, and once it can be written all are in their order.
func TestNoEntryOvertakesOneThatFails(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	f.enqueue(t, "acc-1")
	log := &failingLog{Store: identitypg.New(f.pool), job: f.enqueue(t, "acc-2")}
	last := f.enqueue(t, "acc-3")
	w := auditWriterOver(t, f.pool, log)
	if err := w.drain(t.Context(), last); !errors.Is(err, errDied) {
		t.Errorf("writing the last: %v, want why it waits", err)
	}
	if got := f.loggedAs(t); got != "acc-1" || waitingJobs(t, f.pool) != 2 {
		t.Errorf("the log has %q and %d wait, want the first alone written", got, waitingJobs(t, f.pool))
	}
	log.job = 0
	noErr(t, "writing the rest", w.drain(t.Context(), last))
	if got := f.loggedAs(t); got != "acc-1 acc-2 acc-3" {
		t.Errorf("the log has %q, want them in their order", got)
	}
}

// TestRefusedEntryHoldsUpNoOther has the log refuse what the second of three entries says:
// the others are written, and it stays in the outbox, where it counts as waiting and its own
// job fails, until the log takes it.
func TestRefusedEntryHoldsUpNoOther(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	jobs := []int64{f.enqueue(t, "acc-1"), f.enqueue(t, "acc-2"), f.enqueue(t, "acc-3")}
	if _, err := f.pool.Exec(t.Context(), `ALTER TABLE identity.audit_log ADD CONSTRAINT not_two CHECK (refs->0->>'id' <> 'acc-2')`); err != nil {
		t.Fatalf("having the log refuse one: %v", err)
	}
	w := auditWriterOver(t, f.pool, identitypg.New(f.pool))
	noErr(t, "writing the last", w.drain(t.Context(), jobs[2]))
	for range 2 {
		if err := w.drain(t.Context(), jobs[1]); err == nil || !strings.Contains(err.Error(), "not_two") {
			t.Errorf("writing the refused one: %v, want why it is refused", err)
		}
	}
	if got := f.loggedAs(t); got != "acc-1 acc-3" || waitingJobs(t, f.pool) != 1 {
		t.Errorf("the log has %q and %d wait, want the refused one alone to wait", got, waitingJobs(t, f.pool))
	}
	if _, err := f.pool.Exec(t.Context(), `ALTER TABLE identity.audit_log DROP CONSTRAINT not_two`); err != nil {
		t.Fatalf("having the log take it: %v", err)
	}
	w.forget = time.Time{} // A minute later.
	noErr(t, "writing the refused one", w.drain(t.Context(), jobs[1]))
	if got := loggedJobs(t, f.pool); !slices.Equal(got, []int64{jobs[0], jobs[2], jobs[1]}) {
		t.Errorf("the log has the entries of the jobs %v, want the refused one of %v last", got, jobs)
	}
}

// TestRefusedEntryIsToldFromAnOutage has the log refuse one entry for what it says and
// others wait for a log that is away: what waits is counted, and the refused one apart, also
// by the next core.
func TestRefusedEntryIsToldFromAnOutage(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	f.enqueue(t, "acc-2")
	run := func(statement string) {
		t.Helper()
		_, err := f.pool.Exec(t.Context(), statement)
		noErr(t, statement, err)
	}
	run(`ALTER TABLE identity.audit_log ADD CONSTRAINT not_two CHECK (refs->0->>'id' <> 'acc-2')`)
	noErr(t, "writing what can be", auditWriterOver(t, f.pool, identitypg.New(f.pool)).drain(t.Context(), 0))
	f.enqueue(t, "acc-3")
	run("ALTER TABLE identity.audit_log RENAME TO away")
	if err := auditWriterOver(t, f.pool, identitypg.New(f.pool)).drain(t.Context(), 0); err == nil {
		t.Error("the entries were written with the log away")
	}
	run("UPDATE river.river_job SET created_at = now() - interval '2 minutes'")
	vstore, err := valuationpg.NewStore(f.pool)
	noErr(t, "the job queue", err)
	got, err := auditBacklog{jobs: vstore}.StuckEntries(t.Context())
	if want := (attentionapp.StuckEntries{Waiting: 2, Refused: 1}); err != nil || got != want {
		t.Errorf("stuck are %+v, %v; want %+v", got, err, want)
	}
}

// TestRefusedEntryIsLogged has the log refuse an entry: the core's log says so once at ERROR,
// by the job, the database's code and the constraint, and nothing of the entry, and again
// from the next core.
func TestRefusedEntryIsLogged(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	job := f.enqueue(t, "acc-2")
	_, err := f.pool.Exec(t.Context(), `ALTER TABLE identity.audit_log ADD CONSTRAINT not_two CHECK (refs->0->>'id' <> 'acc-2')`)
	noErr(t, "having the log refuse it", err)
	for _, core := range []string{"the first core", "the next core"} {
		var out bytes.Buffer
		w := auditWriterOver(t, f.pool, identitypg.New(f.pool))
		w.logger = slog.New(slog.NewTextHandler(&out, nil))
		for range 2 {
			noErr(t, "writing what can be", w.drain(t.Context(), 0))
			w.forget = time.Time{} // A minute later.
		}
		want := fmt.Sprintf(`level=ERROR msg="the audit log refuses an entry for what it says" job=%d sqlstate=23514 constraint=not_two`, job)
		if got := out.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, want) || strings.Contains(got, "acc-2") {
			t.Errorf("%s logged %q, want one line with %q", core, got, want)
		}
	}
}

// hangingLog answers nothing the first time, as over a connection that hangs, until whoever
// asks gives up.
type hangingLog struct {
	*identitypg.Store

	hung atomic.Bool
}

func (l *hangingLog) AppendAuditBatch(ctx context.Context, entries []identitypg.OutboxEntry) error {
	if !l.hung.Swap(true) {
		<-ctx.Done()
		return fmt.Errorf("hanging: %w", ctx.Err())
	}
	return l.Store.AppendAuditBatch(ctx, entries) //nolint:wrapcheck // the store's own error
}

// TestHangingLogStopsNoWriter has the log hang under the writer's own run: it gives up, and
// the entry is written at the next look at the outbox.
func TestHangingLogStopsNoWriter(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	f.enqueue(t, "acc-1")
	w := auditWriterOver(t, f.pool, &hangingLog{Store: identitypg.New(f.pool)})
	w.within = 500 * time.Millisecond
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go w.run(ctx)
	soon(t, "writing the entry", afterOutage, func() bool { return waitingJobs(t, f.pool) == 0 })
}

// TestChangesThatCommitTheOtherWayRound has two changes that share no record commit the
// other way round from their jobs' IDs, with the first's entry not there yet when the
// second's is written: the log has the second first, each once, and the IDs still order them.
func TestChangesThatCommitTheOtherWayRound(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	w := auditWriterOver(t, f.pool, identitypg.New(f.pool))
	enqueued, commit, first := make(chan struct{}), make(chan struct{}), make(chan error)
	outer, inner := f.entry(t, "outer"), f.entry(t, "acc-1")
	go func() {
		first <- f.out.Within(t.Context(), outer, func(ctx context.Context) error {
			err := f.out.Within(ctx, inner, func(context.Context) error { return nil })
			close(enqueued)
			<-commit
			return err
		})
	}()
	<-enqueued
	f.enqueue(t, "acc-2")
	noErr(t, "writing what is there", w.drain(t.Context(), 0))
	close(commit)
	noErr(t, "the change that takes longer", <-first)
	noErr(t, "writing the rest", w.drain(t.Context(), 0))
	if got := f.loggedAs(t); got != "acc-2 acc-1 outer" {
		t.Errorf("the log has %q, want the change that committed first to be first", got)
	}
	if got := loggedJobs(t, f.pool); len(got) != 3 || got[1] >= got[0] || got[0] >= got[2] {
		t.Errorf("the entries are of the jobs %v, want the second's in the middle", got)
	}
}

// TestAgedEntryIsStuck has an entry wait for longer than auditLate with no attempt at it:
// the owner is told of it as of one that failed five times.
func TestAgedEntryIsStuck(t *testing.T) {
	t.Parallel()
	w, pool := newBehindWatch(t)
	ids := stickAuditJobs(t, pool, 1, 0)
	w.wantNone("with an entry that came just now")
	if _, err := pool.Exec(t.Context(), "UPDATE river.river_job SET created_at = now() - interval '61 seconds' WHERE id = "+strconv.FormatInt(ids[0], 10)); err != nil {
		t.Fatalf("aging the entry: %v", err)
	}
	if got := w.items(); len(got.behind) != 1 {
		t.Errorf("items = %v with an entry that has waited for a minute, want the item", got.behind)
	}
}
