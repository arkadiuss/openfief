package main

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// auditVerify runs core audit verify with args over the database of pool, and
// returns what it printed and its error.
func auditVerify(t *testing.T, pool *pgxpool.Pool, args ...string) (string, error) {
	t.Helper()
	cmd, err := parseArgs(append([]string{"audit", "verify"}, args...), func(string) string { return pool.Config().ConnString() })
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	var out bytes.Buffer
	err = run(t.Context(), &cmd, &out, quiet())
	return out.String(), err
}

// headLine is the line of audit verify that names the head.
var headLine = regexp.MustCompile(`(?m)^head (\d+:[0-9a-f]{64})$`)

// auditWriterOver returns the writer that writes the entries of pool's outbox to log.
func auditWriterOver(t *testing.T, pool *pgxpool.Pool, log auditLog) *auditWriter {
	t.Helper()
	jobs, err := valuationpg.NewStore(pool)
	if err != nil {
		t.Fatalf("the job queue: %v", err)
	}
	return newAuditWriter(log, jobs, quiet())
}

// startAuditWorkers starts a River client over pool that works the audit queue
// into log, and the writer's own run, as a replica of the core does, until the function it
// returns is called or the test ends.
func startAuditWorkers(t *testing.T, pool *pgxpool.Pool, log auditLog) func() {
	t.Helper()
	workers := river.NewWorkers()
	writer := auditWriterOver(t, pool, log)
	job := auditJob(writer)
	if err := job.Register(workers); err != nil {
		t.Fatalf("registering the audit worker: %v", err)
	}
	c, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: valuationpg.RiverSchema, Workers: workers, Logger: quiet(),
		Queues: map[string]river.QueueConfig{job.Queue: {MaxWorkers: job.MaxWorkers}},
	})
	if err != nil {
		t.Fatalf("river.NewClient: %v", err)
	}
	if err := c.Start(t.Context()); err != nil {
		t.Fatalf("starting the audit workers: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	var running sync.WaitGroup
	running.Go(func() { writer.run(ctx) })
	stop := sync.OnceFunc(func() {
		cancel()
		running.Wait()
		if err := c.Stop(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("stopping the audit workers: %v", err)
		}
	})
	t.Cleanup(stop)
	return stop
}

// TestAuditVerifyOverEveryWriter has the outbox's workers of two replicas and
// changes that write their entry directly append at once, and checks that core
// audit verify finds one chain of all of them, prints a head it accepts later,
// and, once an entry was changed or the newest were cut off, names the first
// damaged entry and fails.
func TestAuditVerifyOverEveryWriter(t *testing.T) {
	t.Parallel()
	const changes = 30
	f := newOutboxFixture(t)
	if out, err := auditVerify(t, f.pool); err != nil || out != "the audit log is empty\n" {
		t.Fatalf("audit verify of an empty log = %q, %v", out, err)
	}
	f.changeAtOnce(t, changes)

	out, err := auditVerify(t, f.pool)
	head := headLine.FindStringSubmatch(out)
	if err != nil || head == nil || !strings.HasPrefix(out, "intact: 60 entries\n") {
		t.Fatalf("audit verify = %q, %v; want 60 entries, intact, and the head", out, err)
	}
	if out, err = auditVerify(t, f.pool, "--expect-head", head[1]); err != nil || !strings.Contains(out, "still holds the kept head") {
		t.Errorf("audit verify with the head just printed = %q, %v", out, err)
	}

	id, _, _ := strings.Cut(head[1], ":")
	tamperWithAudit(t, f.pool, "DELETE FROM identity.audit_log WHERE id = "+id)
	if out, err = auditVerify(t, f.pool); err != nil || !strings.HasPrefix(out, "intact: 59 entries\n") {
		t.Errorf("audit verify of a log cut off, no head kept = %q, %v; want it intact: nothing in the log shows the cut", out, err)
	}
	wantAuditDamage(t, f.pool, id, identity.DamageHeadMissing, "--expect-head", head[1])

	first := oldestAuditEntry(t, f.pool)
	tamperWithAudit(t, f.pool, "UPDATE identity.audit_log SET outcome = 'failed' WHERE id = "+first)
	wantAuditDamage(t, f.pool, first, identity.DamageChanged)
}

// changeAtOnce makes n changes through the outbox and appends n entries
// directly, all at once, with the workers of two replicas running, and returns
// when every entry is in the log and the workers have stopped. One that runs may
// have read the entries that waited before another wrote them, and would write one
// again that the test then deletes from the log.
func (f *outboxFixture) changeAtOnce(t *testing.T, n int) {
	t.Helper()
	stopOne := startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	stopOther := startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	entries := make([]*identity.AuditEntry, n)
	for i := range entries {
		entries[i] = f.entry(t, "acc-"+strconv.Itoa(i))
	}
	var wg sync.WaitGroup
	errs := make([]error, 2*n)
	for i, e := range entries {
		wg.Go(func() {
			errs[2*i] = f.out.Within(t.Context(), e, func(context.Context) error { return nil })
		})
		wg.Go(func() {
			direct := *e
			errs[2*i+1] = identitypg.New(f.pool).AppendAudit(t.Context(), &direct)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatalf("changes at once: %v", err)
	}
	stopOne()
	stopOther()
	drainAudit(t, f.pool)
}

// oldestAuditEntry returns the ID of the log's first entry.
func oldestAuditEntry(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT min(id)::text FROM identity.audit_log").Scan(&id); err != nil {
		t.Fatalf("reading the first entry's ID: %v", err)
	}
	return id
}

// tamperWithAudit runs sql on the log as the log's owner in the database can:
// with the rights it gave up taken back and the append-only trigger off.
func tamperWithAudit(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), "GRANT UPDATE, DELETE ON identity.audit_log TO CURRENT_USER; ALTER TABLE identity.audit_log DISABLE TRIGGER audit_log_append_only; "+sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// wantAuditDamage fails t unless core audit verify with args fails and says
// that entry id is damaged so.
func wantAuditDamage(t *testing.T, pool *pgxpool.Pool, id string, damage identity.AuditDamage, args ...string) {
	t.Helper()
	out, err := auditVerify(t, pool, args...)
	found, ok := errors.AsType[*identity.AuditChainError](err)
	if !ok || found.Damage != damage || !strings.HasPrefix(out, "DAMAGED audit entry "+id+": "+string(damage)+":") {
		t.Errorf("audit verify = %q, %v; want entry %s: %s", out, err, id, damage)
	}
}
