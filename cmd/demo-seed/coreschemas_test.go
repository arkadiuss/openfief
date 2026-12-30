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

// TestResetEmptiesTheCoresSchemas resets a demo that a core served and agents traded on: the core's
// schemas are there again, migrated, as the core that still runs needs them, and hold nothing of the
// old demo, neither its audit log nor the owner's passkey. A load that isn't a reset leaves them
// alone, and a reset of a demo that never had them creates none.
func TestResetEmptiesTheCoresSchemas(t *testing.T) {
	t.Parallel()
	pool, ctx := emptyPool(t), t.Context()
	cfg := testConfig(t, "2026-10-28", false)
	names := make([]string, 0, len(coreSchemas()))
	for _, s := range coreSchemas() {
		names = append(names, s.name)
	}
	const (
		migrated = "SELECT count(*) FROM pg_tables WHERE tablename = 'schema_migrations' AND schemaname = ANY($1)"
		left     = "SELECT count(*) FROM pg_tables WHERE tablename = 'of_the_old_demo' AND schemaname = ANY($1)"
	)
	want := func(when, sql string, want int) {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, sql, names).Scan(&n); err != nil || n != want {
			t.Fatalf("%s: %d schemas, %v; want %d", when, n, err, want)
		}
	}
	begin := func(reset bool) {
		t.Helper()
		cfg.Reset = reset
		beginLoad(t, pool, cfg, false)
	}
	begin(false)
	begin(true)
	want("a reset of a demo that never had them", migrated, 0)

	for _, s := range coreSchemas() {
		if err := s.migrate(ctx, pool); err != nil {
			t.Fatalf("migrating %s: %v", s.name, err)
		}
		if _, err := pool.Exec(ctx, "CREATE TABLE "+s.name+".of_the_old_demo ()"); err != nil {
			t.Fatalf("filling %s: %v", s.name, err)
		}
	}
	begin(false)
	want("left by a load that isn't a reset", left, len(names))
	begin(true)
	want("migrated after a reset", migrated, len(names))
	want("outlived the reset", left, 0)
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
		"demo":  "the marker, which the reset writes",
		"river": "a running core's workers; the queued revaluations are deleted",
	}
	created := schemasCreatedIn(t, "../../internal", ".")
	reset := dropped(t, resetSQL)
	for _, s := range created {
		_, keeps := kept[s]
		if drops := slices.Contains(reset, s); drops == keeps {
			t.Errorf("the schema %s is dropped by a reset: %t, and kept for a reason: %t; want one of them", s, drops, keeps)
		}
	}
	schemas := coreSchemas()
	again := make([]string, len(schemas))
	for i := range schemas {
		again[i] = schemas[i].name
	}
	cores := slices.DeleteFunc(slices.Clone(reset), func(s string) bool { return s == "ledger" || s == "valuation" || s == "portfolio" })
	if !slices.Equal(again, cores) {
		t.Errorf("coreSchemas creates %v again, want what a reset drops beside the dataset's, %v", again, cores)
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
