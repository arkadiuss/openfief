package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestABrokenMigrationIsNamed checks, in every schema, that a migration the database refuses is
// named in what the core logs while it tries again, and that no other failure is taken for one.
func TestABrokenMigrationIsNamed(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	for _, schema := range []string{"ledger", "valuation", "identity", "ingest", "portfolio", "attention", "modelrouter", "thesis", "fiefs", "execution", "orchestration"} {
		first := forgetFirstMigration(t, pool, schema)
		if err := migrate(t.Context(), pool); err == nil || failedMigration(err) != schema+"/"+first || sqlState(err) == "" {
			t.Errorf("the migration that failed is %q, want %s/%s; the error is %v", failedMigration(err), schema, first, err)
		}
		_, err := pool.Exec(t.Context(), "INSERT INTO "+schema+".schema_migrations (version, name) VALUES (1, $1)", first)
		noErr(t, "remembering the migration", err)
	}
	if at := failedMigration(errors.New("migrating: refused: applying 0001_ledger.sql: no")); at != "" { //nolint:err113 // what matters is its text
		t.Errorf("another failure is taken for the migration %s", at)
	}
}

// forgetFirstMigration has the schema's first migration applied again, which fails, and returns
// its file.
func forgetFirstMigration(t *testing.T, pool *pgxpool.Pool, schema string) string {
	t.Helper()
	var file string
	noErr(t, "forgetting a migration", pool.QueryRow(t.Context(), "DELETE FROM "+schema+".schema_migrations WHERE version = 1 RETURNING name").Scan(&file))
	return file
}
