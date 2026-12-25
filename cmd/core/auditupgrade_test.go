package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// identityMigrations is where identity's migrations are, and auditChainVersion
// the one that chains the audit log.
const (
	identityMigrations = "../../internal/identity/postgres/migrations"
	auditChainVersion  = 18
)

// notNullCode is the SQLSTATE of a row that leaves out a column that must have
// a value.
const notNullCode = "23502"

// migrationFile is one of identity's migrations.
type migrationFile struct{ name, sql string }

// identityMigration returns the SQL file of identity's migration version.
func identityMigration(t *testing.T, version int) migrationFile {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(identityMigrations, fmt.Sprintf("%04d_*.sql", version)))
	if err != nil || len(files) != 1 {
		t.Fatalf("identity's migration %d: %v, %v; want one file", version, files, err)
	}
	blob, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("reading identity's migration %d: %v", version, err)
	}
	return migrationFile{name: filepath.Base(files[0]), sql: string(blob)}
}

// beforeTheChain returns the outbox over a database as a core older than the
// audit chain left it: River's tables, and identity's schema through the
// migration before the chain's.
func beforeTheChain(t *testing.T) *outboxFixture {
	t.Helper()
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, emptyDatabase(t))
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(pool.Close)
	if err = errors.Join(ledgerpg.Migrate(ctx, pool), valuationpg.Migrate(ctx, pool)); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	if _, err = pool.Exec(ctx, `CREATE SCHEMA identity;
		CREATE TABLE identity.schema_migrations (version integer PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		t.Fatalf("creating identity's schema: %v", err)
	}
	for v := 1; v < auditChainVersion; v++ {
		m := identityMigration(t, v)
		if _, err = pool.Exec(ctx, m.sql); err != nil {
			t.Fatalf("applying %s: %v", m.name, err)
		}
		if _, err = pool.Exec(ctx, "INSERT INTO identity.schema_migrations (version, name) VALUES ($1, $2)", v, m.name); err != nil {
			t.Fatalf("recording %s: %v", m.name, err)
		}
	}
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	out, err := newOutbox(pool, func() time.Time { return at })
	if err != nil {
		t.Fatalf("newOutbox: %v", err)
	}
	return &outboxFixture{pool: pool, out: out, at: at}
}

// preChainLog writes entries as a core older than the audit chain does, with
// its statements: one for a change that writes its entry directly, one for the
// outbox's worker.
type preChainLog struct{ pool *pgxpool.Pool }

// execer runs a statement: a pool or a transaction.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// AppendAuditOnce writes e as the outbox's worker of an old core does.
func (l preChainLog) AppendAuditOnce(ctx context.Context, key int64, e *identity.AuditEntry) (bool, error) {
	refs, err := json.Marshal(auditArgsOf(e).Refs)
	if err != nil {
		return false, fmt.Errorf("references: %w", err)
	}
	tag, err := l.pool.Exec(ctx, `
		INSERT INTO identity.audit_log (at, actor_kind, actor_id, action, outcome, refs, outbox_job_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (outbox_job_id) DO NOTHING`,
		e.At, string(e.Actor.Kind), e.Actor.ID, string(e.Action), string(e.Outcome), refs, key)
	if err != nil {
		return false, fmt.Errorf("an old core's outbox entry: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// AppendAuditBatch writes the entries one by one, as an old core did.
func (l preChainLog) AppendAuditBatch(ctx context.Context, entries []identitypg.OutboxEntry) error {
	for i := range entries {
		if _, err := l.AppendAuditOnce(ctx, entries[i].Job, &entries[i].Entry); err != nil {
			return err
		}
	}
	return nil
}

// append writes e directly, through db.
func (preChainLog) append(ctx context.Context, db execer, e *identity.AuditEntry) error {
	refs, err := json.Marshal(auditArgsOf(e).Refs)
	if err != nil {
		return fmt.Errorf("references: %w", err)
	}
	if _, err = db.Exec(ctx, `
		INSERT INTO identity.audit_log (at, actor_kind, actor_id, action, outcome, refs)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		e.At, string(e.Actor.Kind), e.Actor.ID, string(e.Action), string(e.Outcome), refs); err != nil {
		return fmt.Errorf("an old core's direct entry: %w", err)
	}
	return nil
}

// enqueue makes a change of account through the outbox, which leaves its entry
// waiting, and returns the entry's job.
func (f *outboxFixture) enqueue(t *testing.T, account string) int64 {
	t.Helper()
	err := f.out.Within(t.Context(), f.entry(t, account), func(ctx context.Context) error { return insertAccount(ctx, f.pool, account) })
	if err != nil {
		t.Fatalf("the change of %s: %v", account, err)
	}
	var id int64
	if err := f.pool.QueryRow(t.Context(), `SELECT max(id) FROM river.river_job WHERE kind = $1`, auditEntryArgs{}.Kind()).Scan(&id); err != nil {
		t.Fatalf("reading the job of %s: %v", account, err)
	}
	return id
}

// loggedAs returns the accounts whose entries the log holds, in the order of
// the log, and fails t unless each has the time of its change.
func (f *outboxFixture) loggedAs(t *testing.T) string {
	t.Helper()
	page, err := identitypg.New(f.pool).AuditEntries(t.Context(), &identity.AuditFilter{})
	if err != nil {
		t.Fatalf("reading the log: %v", err)
	}
	accounts := make([]string, len(page.Entries))
	for i := range page.Entries {
		e := &page.Entries[i]
		if !e.At.Equal(f.at) || len(e.Refs) != 1 {
			t.Errorf("entry %d = %+v, want one account and the time of its change, %s", e.Seq, e, f.at)
			continue
		}
		accounts[len(accounts)-1-i] = e.Refs[0].ID
	}
	return strings.Join(accounts, " ")
}

// TestUpgradeToTheChainWithEntriesWaiting upgrades a database from the schema
// before the audit chain (D-161, D-250) while the outbox holds entries: one
// that never ran, one whose attempts failed, and one an old core wrote without
// finishing its job. The new core's worker writes each once, with the time of
// its change, after the entries stored before, in one chain.
func TestUpgradeToTheChainWithEntriesWaiting(t *testing.T) {
	t.Parallel()
	f := beforeTheChain(t)
	old := preChainLog{pool: f.pool}
	if err := old.append(t.Context(), f.pool, f.entry(t, "direct")); err != nil {
		t.Fatal(err)
	}
	f.enqueue(t, "waiting")
	failed := f.enqueue(t, "failed")
	if _, err := f.pool.Exec(t.Context(), `UPDATE river.river_job SET state = 'retryable', attempt = 3 WHERE id = $1`, failed); err != nil {
		t.Fatalf("failing a job: %v", err)
	}
	if _, err := old.AppendAuditOnce(t.Context(), f.enqueue(t, "written"), f.entry(t, "written")); err != nil {
		t.Fatal(err)
	}

	if err := migrate(t.Context(), f.pool); err != nil {
		t.Fatalf("upgrading: %v", err)
	}
	if got := len(f.jobs(t)); got != 3 {
		t.Errorf("%d audit jobs after the upgrade, want the 3 that waited", got)
	}
	startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	f.waitForAuditJobs(t)

	got := f.loggedAs(t)
	if got != "direct written waiting failed" && got != "direct written failed waiting" {
		t.Errorf("the log = %q, want what was stored, then each waiting entry once", got)
	}
	f.wantIntact(t, 4, 2)
}

// waitForAuditJobs returns when every audit job is completed.
func (f *outboxFixture) waitForAuditJobs(t *testing.T) {
	t.Helper()
	f.waitUntil(t, "every audit job is completed", `SELECT NOT EXISTS (SELECT FROM river.river_job WHERE queue = 'audit' AND state <> 'completed')`)
}

// waitUntil returns when query, of one boolean, is true, and fails t when that
// takes longer than a loaded machine needs.
func (f *outboxFixture) waitUntil(t *testing.T, what, query string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		var ok bool
		if err := f.pool.QueryRow(ctx, query).Scan(&ok); err != nil {
			t.Fatalf("waiting until %s: %v", what, err)
		}
		if ok {
			return
		}
		<-tick.C
	}
}

// wantIntact fails t unless core audit verify finds one chain of entries, the
// first upgraded of them from before the chain.
func (f *outboxFixture) wantIntact(t *testing.T, entries, upgraded int) {
	t.Helper()
	out, err := auditVerify(t, f.pool)
	if err != nil || !strings.HasPrefix(out, "intact: "+strconv.Itoa(entries)+" entries\n") || !strings.Contains(out, strconv.Itoa(upgraded)+" of them, up to entry ") {
		t.Errorf("audit verify = %q, %v; want %d entries, intact, %d from before the chain", out, err, entries, upgraded)
	}
}

// TestAnOldCoreAfterTheUpgrade runs an old core's statements on a database a
// new core has upgraded, as when both run for a while. A change that writes its
// entry directly is refused whole; one through the outbox is made, and its
// entry waits, whatever the old core's worker tries, until the new core's
// writes it. None of it damages the chain.
func TestAnOldCoreAfterTheUpgrade(t *testing.T) {
	t.Parallel()
	f := beforeTheChain(t)
	old := preChainLog{pool: f.pool}
	if err := old.append(t.Context(), f.pool, f.entry(t, "before")); err != nil {
		t.Fatal(err)
	}
	if err := migrate(t.Context(), f.pool); err != nil {
		t.Fatalf("upgrading: %v", err)
	}

	err := pgx.BeginFunc(t.Context(), f.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `INSERT INTO ledger.accounts (id, institution, name) VALUES ('direct', 'bank', 'direct')`); err != nil {
			return fmt.Errorf("the change: %w", err)
		}
		return old.append(t.Context(), tx, f.entry(t, "direct"))
	})
	if codeOf(err) != notNullCode || f.accounts(t, "direct") != 0 {
		t.Errorf("an old core's direct change = %v, with %d of its writes left; want SQLSTATE %s and none", err, f.accounts(t, "direct"), notNullCode)
	}

	f.enqueue(t, "outbox")
	stop := startAuditWorkers(t, f.pool, old)
	f.waitUntil(t, "the old core's worker failed", `SELECT EXISTS (SELECT FROM river.river_job WHERE queue = 'audit' AND state = 'retryable' AND errors[1] ->> 'error' LIKE '%SQLSTATE 23502%')`)
	stop()
	if got := f.loggedAs(t); f.accounts(t, "outbox") != 1 || got != "before" {
		t.Errorf("the change was made %d times and the log = %q; want it made and its entry waiting", f.accounts(t, "outbox"), got)
	}

	startAuditWorkers(t, f.pool, identitypg.New(f.pool))
	f.waitForAuditJobs(t)
	if got := f.loggedAs(t); got != "before outbox" {
		t.Errorf("the log = %q, want the waiting entry written by the new core", got)
	}
	f.wantIntact(t, 2, 1)
}

// TestAnOldCoreDuringTheUpgrade has an old core write an entry while the
// migration holds the log: it waits for the migration to commit, then is
// refused, and the log is one chain.
func TestAnOldCoreDuringTheUpgrade(t *testing.T) {
	t.Parallel()
	f := beforeTheChain(t)
	old := preChainLog{pool: f.pool}
	if err := old.append(t.Context(), f.pool, f.entry(t, "before")); err != nil {
		t.Fatal(err)
	}
	m := identityMigration(t, auditChainVersion)
	written := make(chan error, 1)
	during := f.entry(t, "during")
	err := pgx.BeginFunc(t.Context(), f.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), m.sql); err != nil {
			return fmt.Errorf("applying %s: %w", m.name, err)
		}
		go func() { written <- old.append(t.Context(), f.pool, during) }()
		f.waitUntil(t, "the old core waits for the log", `SELECT EXISTS (
			SELECT FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE '%INSERT INTO identity.audit_log%')`)
		if _, err := tx.Exec(t.Context(), "INSERT INTO identity.schema_migrations (version, name) VALUES ($1, $2)", auditChainVersion, m.name); err != nil {
			return fmt.Errorf("recording %s: %w", m.name, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("upgrading: %v", err)
	}
	if err := <-written; codeOf(err) != notNullCode {
		t.Errorf("an old core's entry during the upgrade = %v, want SQLSTATE %s", err, notNullCode)
	}
	f.wantIntact(t, 1, 1)
}

// codeOf returns the SQLSTATE of err, empty when it is no database error.
func codeOf(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code
	}
	return ""
}
