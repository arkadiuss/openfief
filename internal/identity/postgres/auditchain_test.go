package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// verify checks the whole chain of store, with no head kept, and fails t
// unless it is intact.
func verify(t *testing.T, store *postgres.Store) identity.AuditChainReport {
	t.Helper()
	report, err := app.VerifyAuditChain(t.Context(), store, nil)
	if err != nil {
		t.Fatalf("VerifyAuditChain: %v", err)
	}
	return report
}

// TestConcurrentWritersKeepOneChain has many writers append at once, over two
// pools as two replicas would: on their own, in the transaction of a change,
// twice in one transaction, and through the outbox, where two workers carry
// the same job. Every write succeeds, each entry is in the log once, and the
// log is one chain.
func TestConcurrentWritersKeepOneChain(t *testing.T) {
	t.Parallel()
	const writers, rounds = 12, 15
	pool := newPool(t)
	replica, err := pgxpool.NewWithConfig(t.Context(), pool.Config())
	if err != nil {
		t.Fatalf("a second pool: %v", err)
	}
	t.Cleanup(replica.Close)
	stores := []*postgres.Store{postgres.New(pool), postgres.New(replica)}

	appendOne := func(ctx context.Context, store *postgres.Store) error {
		e := signIn(issuedAt(), auditSession)
		return store.AppendAudit(ctx, &e)
	}
	kinds := []struct {
		entries int
		write   func(ctx context.Context, store *postgres.Store, writer, round int) error
	}{
		{entries: 1, write: func(ctx context.Context, store *postgres.Store, _, _ int) error { return appendOne(ctx, store) }},
		{entries: 2, write: func(ctx context.Context, store *postgres.Store, _, _ int) error {
			return store.Atomically(ctx, func(ctx context.Context) error {
				return errors.Join(appendOne(ctx, store), appendOne(ctx, store))
			})
		}},
		{entries: 1, write: func(ctx context.Context, _ *postgres.Store, writer, round int) error {
			job := int64(writer*rounds + round + 1)
			var again sync.WaitGroup
			var errs [2]error
			for i, s := range stores {
				again.Go(func() {
					e := signIn(issuedAt(), auditOther)
					_, errs[i] = s.AppendAuditOnce(ctx, job, &e)
				})
			}
			again.Wait()
			return errors.Join(errs[:]...)
		}},
	}
	var (
		wg   sync.WaitGroup
		errs = make([]error, writers)
		want int64
	)
	start := make(chan struct{})
	for w := range writers {
		kind := kinds[w%len(kinds)]
		want += int64(kind.entries * rounds)
		wg.Go(func() {
			<-start
			for round := range rounds {
				if err := kind.write(t.Context(), stores[w/len(kinds)%len(stores)], w, round); err != nil {
					errs[w] = fmt.Errorf("writer %d, round %d: %w", w, round, err)
					return
				}
			}
		})
	}
	close(start)
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Errorf("writing at once: %v", err)
	}
	if report := verify(t, stores[0]); report.Entries != want {
		t.Errorf("entries in the chain = %d, want %d", report.Entries, want)
	}
}

// TestAuditEntryIsChainedLast checks that a change which appends its entry and
// then waits for a row another change holds doesn't make that change wait for
// it: the chain's lock is taken when a change is about to commit, never before.
// Otherwise the two would wait for each other, and the database would end one.
func TestAuditEntryIsChainedLast(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	tok := identity.ScriptToken{ID: auditTarget, Name: "nightly", Scope: identity.ScopeRead, CreatedAt: issuedAt(), ExpiresAt: issuedAt().Add(time.Hour)}
	if err := store.SaveScriptToken(t.Context(), &tok, make([]byte, 32)); err != nil {
		t.Fatalf("SaveScriptToken: %v", err)
	}
	appended, held := make(chan struct{}), make(chan struct{})
	appendOne := func(ctx context.Context) error {
		e := signIn(issuedAt(), auditSession)
		return store.AppendAudit(ctx, &e)
	}
	var first, second error
	var wg sync.WaitGroup
	wg.Go(func() {
		first = store.Atomically(t.Context(), func(ctx context.Context) error {
			err := appendOne(ctx)
			close(appended)
			<-held
			return errors.Join(err, store.RevokeScriptToken(ctx, tok.ID, issuedAt()))
		})
	})
	wg.Go(func() {
		second = store.Atomically(t.Context(), func(ctx context.Context) error {
			<-appended
			err := store.RevokeScriptToken(ctx, tok.ID, issuedAt())
			close(held)
			return errors.Join(err, appendOne(ctx))
		})
	})
	wg.Wait()
	if err := errors.Join(first, second); err != nil {
		t.Errorf("two changes that touch one row: %v", err)
	}
	if report := verify(t, store); report.Entries != 2 {
		t.Errorf("entries in the chain = %d, want 2", report.Entries)
	}
}

// TestARolledBackChangeLeavesTheChainWhole checks that a change that fails
// leaves an unused ID and no entry, and the next entry follows the last one
// written.
func TestARolledBackChangeLeavesTheChainWhole(t *testing.T) {
	t.Parallel()
	l := newSeededLog(t)
	err := l.store.Atomically(t.Context(), func(ctx context.Context) error {
		e := signIn(issuedAt(), auditOther)
		return errors.Join(l.store.AppendAudit(ctx, &e), errTest)
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("Atomically = %v, want %v", err, errTest)
	}
	e := signIn(issuedAt(), auditOther)
	if err := l.store.AppendAudit(t.Context(), &e); err != nil {
		t.Fatalf("AppendAudit: %v", err)
	}
	if report := verify(t, l.store); report.Entries != 6 || report.Head.ID != e.Seq || report.ByUpgrade != 0 {
		t.Errorf("the report = %+v, want 6 entries up to %d, none chained by the upgrade", report, e.Seq)
	}
}

// TestTheTableRefusesAFork checks that the table itself refuses a second entry
// after the same one, so a writer that did not take the lock can't fork the
// chain.
func TestTheTableRefusesAFork(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	for range 2 {
		e := signIn(issuedAt(), auditSession)
		if err := store.AppendAudit(t.Context(), &e); err != nil {
			t.Fatalf("AppendAudit: %v", err)
		}
	}
	_, err := pool.Exec(t.Context(), `
		INSERT INTO identity.audit_log (at, actor_kind, actor_id, action, outcome, chain_version, prev_hash, entry_hash)
		SELECT at, actor_kind, actor_id, action, outcome, 1, prev_hash, sha256('fork') FROM identity.audit_log WHERE id = 2`)
	if sqlState(err) != "23505" {
		t.Errorf("a second entry after the first: %v, want a unique violation", err)
	}
	if _, err := pool.Exec(t.Context(), `SELECT setval('identity.audit_log_id_seq', 1)`); err != nil {
		t.Fatalf("setting the sequence back: %v", err)
	}
	e := signIn(issuedAt(), auditSession)
	if err := store.AppendAudit(t.Context(), &e); err == nil {
		t.Error("AppendAudit under an ID below the newest: no error")
	}
	verify(t, store)
}

// oldEntries are rows as a core before the chain stored them: written directly
// and through the outbox, with times out of order, to the microsecond, and
// before 1970, with no reference and with several.
const oldEntries = `INSERT INTO identity.audit_log (id, at, actor_kind, actor_id, action, outcome, refs, outbox_job_id) VALUES
	(1, '2026-11-20 10:00:00.123456+00', 'owner', '0123456789abcdef', 'sign_in', 'ok', '[{"kind": "session", "id": "0123456789abcdef"}]', NULL),
	(2, '2026-11-19 23:59:59.999999+00', 'system', 'core', 'connector_synced', 'ok',
		'[{"id": "nbp", "kind": "plugin"}, {"kind": "import_batch", "id": "b-1"}, {"kind": "sync_count", "id": "prices:12"}]', 41),
	(5, '2026-11-20 10:00:01+00', 'anonymous', '', 'sign_in', 'refused', '[]', NULL),
	(6, '1969-12-31 23:59:59.000001+00', 'admin', 'admin', 'grant_created', 'ok', '[{"kind": "view_plugin", "id": "ui"}, {"kind": "household", "id": "home"}]', NULL),
	(9, '2026-11-20 10:00:02.5+00', 'owner', '0123456789abcdef', 'account_deleted', 'ok', '[{"kind": "account", "id": "zażółć-1"}]', 9007199254740993)`

// TestMigrationChainsTheEntriesStored checks the upgrade of an install that
// has entries (D-161): each keeps every field, they form a chain in the order
// of their IDs, which the domain's encoding verifies though the migration
// computed it in SQL, and are marked as chained by the upgrade; new entries
// follow them; and the log is as append-only as before.
func TestMigrationChainsTheEntriesStored(t *testing.T) {
	t.Parallel()
	for name, appRole := range map[string]bool{"as the app role": true, "with the rights taken back": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := emptyPool(t, appRole)
			ctx := t.Context()
			if err := postgres.MigrateThrough(ctx, pool, 17); err != nil {
				t.Fatalf("MigrateThrough: %v", err)
			}
			if _, err := pool.Exec(ctx, oldEntries+`; SELECT setval('identity.audit_log_id_seq', 9)`); err != nil {
				t.Fatalf("storing old entries: %v", err)
			}
			before := oldColumns(t, pool)
			if err := postgres.Migrate(ctx, pool); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			if diff := cmp.Diff(before, oldColumns(t, pool)); diff != "" {
				t.Errorf("the entries stored before (-before +after):\n%s", diff)
			}
			checkChainAfterUpgrade(t, postgres.New(pool))
			takeRightsBack(t, pool, appRole)
			checkAppendOnly(t, pool, map[bool]string{true: "42501", false: "23001"}[appRole])
		})
	}
}

// checkAppendOnly fails t unless an UPDATE of the log's new columns is refused
// with the SQLSTATE wantCode.
func checkAppendOnly(t *testing.T, pool *pgxpool.Pool, wantCode string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE identity.audit_log SET chained_by_upgrade = false`); sqlState(err) != wantCode {
		t.Errorf("an UPDATE after the migration: %v, want SQLSTATE %s", err, wantCode)
	}
}

// checkChainAfterUpgrade appends an entry to the log of store, which holds the
// five oldEntries, and fails t unless it is one chain of six, five of them
// chained by the upgrade.
func checkChainAfterUpgrade(t *testing.T, store *postgres.Store) {
	t.Helper()
	e := signIn(issuedAt(), auditSession)
	if err := store.AppendAudit(t.Context(), &e); err != nil {
		t.Fatalf("AppendAudit: %v", err)
	}
	got := verify(t, store)
	want := identity.AuditChainReport{Head: got.Head, Entries: 6, ByUpgrade: 5, UpgradedThrough: 9}
	if got != want || got.Head.ID != 10 {
		t.Errorf("the report = %+v, want %+v with the head at 10", got, want)
	}
}

// oldColumns returns the log's rows, oldest first, without the chain's
// columns.
func oldColumns(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `
		SELECT (to_jsonb(l) - '{chain_version,chained_by_upgrade,prev_hash,entry_hash}'::text[])::text FROM identity.audit_log l ORDER BY id`)
	if err != nil {
		t.Fatalf("reading the log: %v", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("reading the log: %v", err)
	}
	return out
}

// tamper runs sql on the log as the log's owner in the database can: with the
// rights it gave up taken back, the append-only trigger off and the
// constraints that would refuse it gone.
// PostgreSQL 18 lists NOT NULL among the constraints, and refuses to drop the
// primary key's; the second loop drops the others on every version.
func tamper(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `
		GRANT UPDATE, DELETE, TRUNCATE ON identity.audit_log TO CURRENT_USER;
		ALTER TABLE identity.audit_log DISABLE TRIGGER audit_log_append_only;
		DO $$ DECLARE c record; BEGIN
			FOR c IN SELECT conname FROM pg_constraint WHERE conrelid = 'identity.audit_log'::regclass AND contype <> 'n' LOOP
				EXECUTE format('ALTER TABLE identity.audit_log DROP CONSTRAINT IF EXISTS %I', c.conname);
			END LOOP;
			FOR c IN SELECT attname FROM pg_attribute WHERE attrelid = 'identity.audit_log'::regclass AND attnum > 0 AND NOT attisdropped LOOP
				EXECUTE format('ALTER TABLE identity.audit_log ALTER COLUMN %I DROP NOT NULL', c.attname);
			END LOOP;
		END $$;`+sql); err != nil {
		t.Fatalf("tampering: %v", err)
	}
}

// wantDamage fails t unless a check of store's log finds damage at entry.
func wantDamage(t *testing.T, store *postgres.Store, kept *identity.AuditHead, entry int64, damage identity.AuditDamage) {
	t.Helper()
	_, err := app.VerifyAuditChain(t.Context(), store, kept)
	got, ok := errors.AsType[*identity.AuditChainError](err)
	if !ok || got.Entry != entry || got.Damage != damage {
		t.Errorf("VerifyAuditChain = %v, want entry %d: %s", err, entry, damage)
	}
}

// TestVerifyFindsTampering checks each kind of tampering with a stored log of
// five entries, with a head kept from before it.
func TestVerifyFindsTampering(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, sql string
		entry     int64
		damage    identity.AuditDamage
	}{
		{name: "changed", sql: `UPDATE identity.audit_log SET outcome = 'refused' WHERE id = 2`, entry: 2, damage: identity.DamageChanged},
		{name: "removed", sql: `DELETE FROM identity.audit_log WHERE id = 3`, entry: 4, damage: identity.DamageBroken},
		{name: "oldest removed", sql: `DELETE FROM identity.audit_log WHERE id = 1`, entry: 2, damage: identity.DamageStart},
		{name: "newest removed", sql: `DELETE FROM identity.audit_log WHERE id = 5`, entry: 5, damage: identity.DamageHeadMissing},
		{name: "all removed", sql: `TRUNCATE identity.audit_log`, entry: 5, damage: identity.DamageHeadMissing},
		{
			name: "inserted under an ID in use", entry: 3, damage: identity.DamageBroken,
			sql: `INSERT INTO identity.audit_log SELECT * FROM identity.audit_log WHERE id = 3`,
		},
		{
			name: "inserted at the end", entry: 6, damage: identity.DamageChanged,
			sql: `INSERT INTO identity.audit_log (id, at, actor_kind, actor_id, action, outcome, chain_version, prev_hash, entry_hash)
				SELECT 6, now(), 'system', 'core', 'sign_in', 'ok', 1, entry_hash, sha256('') FROM identity.audit_log WHERE id = 5`,
		},
		{name: "reordered", sql: `UPDATE identity.audit_log SET id = 5 - id WHERE id IN (2, 3)`, entry: 2, damage: identity.DamageChanged},
		{
			name: "a key added to a reference", entry: 1, damage: identity.DamageUnreadable,
			sql: `UPDATE identity.audit_log SET refs = jsonb_set(refs, '{0,note}', '"x"') WHERE id = 1`,
		},
		{name: "references no array", sql: `UPDATE identity.audit_log SET refs = 'null' WHERE id = 3`, entry: 3, damage: identity.DamageUnreadable},
		{name: "an endless time", sql: `UPDATE identity.audit_log SET at = 'infinity' WHERE id = 3`, entry: 3, damage: identity.DamageUnreadable},
		{name: "another version", sql: `UPDATE identity.audit_log SET chain_version = 2 WHERE id = 3`, entry: 3, damage: identity.DamageVersion},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pool := newPool(t)
			store := postgres.New(pool)
			for range 5 {
				e := signIn(issuedAt(), auditSession)
				if err := store.AppendAudit(t.Context(), &e); err != nil {
					t.Fatalf("AppendAudit: %v", err)
				}
			}
			kept := verify(t, store).Head
			if _, err := app.VerifyAuditChain(t.Context(), store, &kept); err != nil {
				t.Fatalf("VerifyAuditChain before the tampering: %v", err)
			}
			tamper(t, pool, tc.sql)
			wantDamage(t, store, &kept, tc.entry, tc.damage)
		})
	}
}

// TestVerifyCoversEveryColumn changes each column of the table, to another
// value and to NULL, and checks that every change is found. A column this test
// doesn't know fails it: a new one needs a new version of the encoding
// (identity.AuditChainVersion), or nobody would see it change.
func TestVerifyCoversEveryColumn(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	for i := range 3 {
		e := signIn(issuedAt(), auditSession)
		if _, err := store.AppendAuditOnce(t.Context(), int64(41+i), &e); err != nil {
			t.Fatalf("AppendAuditOnce: %v", err)
		}
	}
	changes := map[string]string{
		"id": "20", "at": "at + interval '1 microsecond'", "actor_kind": "'viewer'", "actor_id": "'fedcba9876543210'", "action": "'sign_out'",
		"outcome": "'failed'", "refs": "'[]'", "outbox_job_id": "99", "chain_version": "7", "chained_by_upgrade": "true",
		"prev_hash": "sha256('')", "entry_hash": "sha256('')",
	}
	if diff := cmp.Diff(slices.Sorted(maps.Keys(changes)), auditColumns(t, pool)); diff != "" {
		t.Fatalf("the columns this test changes, and the table's (-test +table):\n%s", diff)
	}
	tamper(t, pool, "CREATE TABLE identity.audit_copy AS TABLE identity.audit_log")
	for column, value := range changes {
		values := []string{value, "NULL"}
		if column == "id" {
			values = values[:1]
		}
		for _, v := range values {
			checkColumnChange(t, pool, column+" = "+v)
		}
	}
	verify(t, store)
}

// auditColumns returns the names of the log's columns, sorted.
func auditColumns(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT attname::text FROM pg_attribute WHERE attrelid = 'identity.audit_log'::regclass AND attnum > 0 AND NOT attisdropped`)
	if err != nil {
		t.Fatalf("listing the columns: %v", err)
	}
	columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("listing the columns: %v", err)
	}
	slices.Sort(columns)
	return columns
}

// checkColumnChange makes the change set to the last entry, so that no later
// one can show the damage instead, fails t unless a check finds it, and
// restores the log from identity.audit_copy.
func checkColumnChange(t *testing.T, pool *pgxpool.Pool, set string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), "UPDATE identity.audit_log SET "+set+" WHERE id = 3"); err != nil {
		t.Fatalf("%s: %v", set, err)
	}
	_, err := app.VerifyAuditChain(t.Context(), postgres.New(pool), nil)
	if _, ok := errors.AsType[*identity.AuditChainError](err); !ok {
		t.Errorf("%s: VerifyAuditChain = %v, want damage", set, err)
	}
	if _, err := pool.Exec(t.Context(), "TRUNCATE identity.audit_log; INSERT INTO identity.audit_log TABLE identity.audit_copy"); err != nil {
		t.Fatalf("restoring the log: %v", err)
	}
}

// TestVerifyReadsALongLog checks a log of more than one batch, and that the
// check writes nothing: it passes as a role that may only read the log.
func TestVerifyReadsALongLog(t *testing.T) {
	t.Parallel()
	const entries = 2*1000 + 1
	pool := newPool(t)
	store := postgres.New(pool)
	err := store.Atomically(t.Context(), func(ctx context.Context) error {
		for i := range entries {
			e := signIn(issuedAt().Add(time.Duration(i)*time.Second), auditSession)
			if err := store.AppendAudit(ctx, &e); err != nil {
				return fmt.Errorf("entry %d: %w", i, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Atomically: %v", err)
	}
	cfg := pool.Config()
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	readOnly, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("a read-only pool: %v", err)
	}
	t.Cleanup(readOnly.Close)
	if report := verify(t, postgres.New(readOnly)); report.Entries != entries || report.Head.ID != entries {
		t.Errorf("the report = %+v, want %s entries", report, strconv.Itoa(entries))
	}
}
