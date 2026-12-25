package main

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
)

// beginLoad checks the database and migrates it as a load does, unless that breaks off in
// between.
func beginLoad(t *testing.T, pool *pgxpool.Pool, cfg *config, breaksOff bool) {
	t.Helper()
	action, bare, err := prepare(t.Context(), pool, cfg)
	if err == nil && !breaksOff {
		err = migrate(t.Context(), pool, action, bare)
	}
	if err != nil {
		t.Fatalf("reset %v: %v", cfg.Reset, err)
	}
}

// TestResetEmptiesTheAgentsTrading resets a demo that agents traded on: the schemas of
// their trading are there again, as the core that still runs needs them, and empty. A
// load that isn't a reset leaves them alone, and a reset of a demo that never had them
// creates none.
func TestResetEmptiesTheAgentsTrading(t *testing.T) {
	t.Parallel()
	pool, ctx := emptyPool(t), t.Context()
	cfg := testConfig(t, "2026-10-28", false)
	const schemas = "SELECT count(*) FROM pg_namespace WHERE nspname IN ('fiefs', 'execution', 'simbroker')"
	begin := func(reset bool) {
		t.Helper()
		cfg.Reset = reset
		beginLoad(t, pool, cfg, false)
	}
	begin(false)
	begin(true)
	if n := count(t, pool, schemas); n != 0 {
		t.Fatalf("a reset created %d schemas that the demo never had", n)
	}

	if err := errors.Join(fiefspg.Migrate(ctx, pool), executionpg.Migrate(ctx, pool), simbrokerpg.Migrate(ctx, pool)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO simbroker.account (account_id, currency, opening_cash, cash, fee, opened_at, clock_at, through)
		SELECT 'practice', 'PLN', 100, 100, 1, now(), clock_timestamp(), current_date;
		CREATE TABLE fiefs.of_the_old_demo (); CREATE TABLE execution.of_the_old_demo ()`); err != nil {
		t.Fatalf("trading: %v", err)
	}
	const left = `SELECT (SELECT count(*) FROM simbroker.account) + (SELECT count(*) FROM pg_tables WHERE tablename = 'of_the_old_demo')`
	begin(false)
	if n := count(t, pool, left); n != 3 {
		t.Errorf("%d of 3 things are left after a load that isn't a reset", n)
	}
	begin(true)
	if n := count(t, pool, schemas); n != 3 {
		t.Fatalf("%d of 3 schemas are there after a reset", n)
	}
	if n := count(t, pool, left); n != 0 {
		t.Errorf("%d things outlived the reset", n)
	}
}

// TestTheDocumentedWayToEmptyADemo checks that the command in docs/dev/demo.md that
// empties a demo by hand drops every schema a reset does.
func TestTheDocumentedWayToEmptyADemo(t *testing.T) {
	t.Parallel()
	const drop = "DROP SCHEMA IF EXISTS "
	schemas := func(text string) []string {
		_, after, found := strings.Cut(text, drop)
		list, _, ended := strings.Cut(after, " CASCADE")
		if !found || !ended {
			t.Fatalf("no %q ... CASCADE", drop)
		}
		return strings.Split(list, ", ")
	}
	doc, err := os.ReadFile("../../docs/dev/demo.md")
	if err != nil {
		t.Fatalf("reading the page: %v", err)
	}
	documented := schemas(string(doc))
	for _, s := range append(schemas(resetSQL), "demo", "river") {
		if !slices.Contains(documented, s) {
			t.Errorf("docs/dev/demo.md leaves the schema %s", s)
		}
	}
}

// TestAResetThatBreaksOff ends a reset once it has dropped the schemas, before it migrates
// them, as when the loader's process dies. The next load creates their tables again,
// whether it is a reset too or not, so the core that still runs has them.
func TestAResetThatBreaksOff(t *testing.T) {
	t.Parallel()
	for name, reset := range map[string]bool{"then a reset": true, "then a load": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool, ctx := emptyPool(t), t.Context()
			cfg := testConfig(t, "2026-10-28", false)
			beginLoad(t, pool, cfg, false)
			if err := errors.Join(fiefspg.Migrate(ctx, pool), executionpg.Migrate(ctx, pool)); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			cfg.Reset = true
			beginLoad(t, pool, cfg, true)
			cfg.Reset = reset
			beginLoad(t, pool, cfg, false)
			const tables = "SELECT count(*) FROM pg_tables WHERE tablename = 'schema_migrations' AND schemaname IN ('fiefs', 'execution', 'simbroker')"
			if n := count(t, pool, tables); n != 2 {
				t.Errorf("%d schemas are migrated, want the 2 the core had", n)
			}
		})
	}
}
