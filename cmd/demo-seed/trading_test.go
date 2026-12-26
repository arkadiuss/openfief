package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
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
	const schemas = "SELECT count(*) FROM pg_namespace WHERE nspname IN ('fiefs', 'execution', 'simbroker', 'orchestration')"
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

	if err := errors.Join(fiefspg.Migrate(ctx, pool), executionpg.Migrate(ctx, pool), simbrokerpg.Migrate(ctx, pool), orchestrationpg.Migrate(ctx, pool)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO simbroker.account (account_id, currency, opening_cash, cash, fee, opened_at, clock_at, through)
		SELECT 'practice', 'PLN', 100, 100, 1, now(), clock_timestamp(), current_date;
		CREATE TABLE fiefs.of_the_old_demo (); CREATE TABLE execution.of_the_old_demo (); CREATE TABLE orchestration.of_the_old_demo ()`); err != nil {
		t.Fatalf("trading: %v", err)
	}
	const left = `SELECT (SELECT count(*) FROM simbroker.account) + (SELECT count(*) FROM pg_tables WHERE tablename = 'of_the_old_demo')`
	begin(false)
	if n := count(t, pool, left); n != 4 {
		t.Errorf("%d of 4 things are left after a load that isn't a reset", n)
	}
	begin(true)
	if n := count(t, pool, schemas); n != 4 {
		t.Fatalf("%d of 4 schemas are there after a reset", n)
	}
	if n := count(t, pool, left); n != 0 {
		t.Errorf("%d things outlived the reset", n)
	}
}

// dropped returns the schemas that the first DROP SCHEMA of text drops.
func dropped(t *testing.T, text string) []string {
	t.Helper()
	const drop = "DROP SCHEMA IF EXISTS "
	_, after, found := strings.Cut(text, drop)
	list, _, ended := strings.Cut(after, " CASCADE")
	if !found || !ended {
		t.Fatalf("no %q ... CASCADE", drop)
	}
	return strings.Split(list, ", ")
}

// TestEverySchemaIsResetOrKept finds every schema that a package of this module creates. A
// reset either drops it or keeps it for the reason written here, so that a new one isn't
// forgotten, and those that only the core fills are the ones it creates again.
func TestEverySchemaIsResetOrKept(t *testing.T) {
	t.Parallel()
	kept := map[string]string{
		"attention":   "the core closes what no longer holds, and what was resolved stays",
		"demo":        "the marker, which the reset writes",
		"identity":    "the owner's sign-in and the audit log",
		"ingest":      "the connectors' own runs",
		"modelrouter": "the demo's model settings and what was spent",
		"river":       "a running core's workers; the queued revaluations are deleted",
		"thesis":      "written by the owner, and names no holding",
	}
	created := schemasCreatedIn(t, "../../internal", ".")
	reset := dropped(t, resetSQL)
	for _, s := range created {
		_, keeps := kept[s]
		if drops := slices.Contains(reset, s); drops == keeps {
			t.Errorf("the schema %s is dropped by a reset: %t, and kept for a reason: %t; want one of them", s, drops, keeps)
		}
	}
	schemas := tradingSchemas()
	again := make([]string, len(schemas))
	for i := range schemas {
		again[i] = schemas[i].name
	}
	trading := slices.DeleteFunc(slices.Clone(reset), func(s string) bool { return s == "ledger" || s == "valuation" || s == "portfolio" })
	if !slices.Equal(again, trading) {
		t.Errorf("tradingSchemas creates %v again, want what a reset drops beside the dataset's, %v", again, trading)
	}
	for _, s := range reset {
		if !slices.Contains(created, s) {
			t.Errorf("a reset drops %s, which nothing creates", s)
		}
	}
}

// schemasCreatedIn returns the schemas that the Go and SQL files under the directories create,
// each once.
func schemasCreatedIn(t *testing.T, dirs ...string) []string {
	t.Helper()
	creates := regexp.MustCompile(`CREATE SCHEMA (?:IF NOT EXISTS )?([a-z_]+)`)
	var out []string
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
			if err != nil || strings.HasSuffix(path, "_test.go") || (filepath.Ext(path) != ".go" && filepath.Ext(path) != ".sql") {
				return err
			}
			text, err := os.ReadFile(path) //nolint:gosec // the repository's own files
			for _, m := range creates.FindAllStringSubmatch(string(text), -1) {
				out = append(out, m[1])
			}
			return err //nolint:wrapcheck // the test says it
		})
		if err != nil {
			t.Fatalf("reading the packages: %v", err)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestTheDocumentedWayToEmptyADemo checks that the command in docs/dev/demo.md that
// empties a demo by hand drops every schema a reset does.
func TestTheDocumentedWayToEmptyADemo(t *testing.T) {
	t.Parallel()
	doc, err := os.ReadFile("../../docs/dev/demo.md")
	if err != nil {
		t.Fatalf("reading the page: %v", err)
	}
	documented := dropped(t, string(doc))
	for _, s := range append(dropped(t, resetSQL), "demo", "river") {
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
			const tables = "SELECT count(*) FROM pg_tables WHERE tablename = 'schema_migrations' AND schemaname IN ('fiefs', 'execution', 'simbroker', 'orchestration')"
			if n := count(t, pool, tables); n != 2 {
				t.Errorf("%d schemas are migrated, want the 2 the core had", n)
			}
		})
	}
}
