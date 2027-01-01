package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// TestMigrationRenamesTheBondInstitution checks that migration 0017 names
// the institution of each market-data source stored as "treasury-bonds" by
// its ID of today, so the bond connector keeps its place in the default
// ranking (D-94, D-161), and leaves the source's own name, which is the
// instance's, and every other row as they were. The migration runs again on
// rows written after it, which is the same statement an upgrade runs.
func TestMigrationRenamesTheBondInstitution(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO valuation.sources (kind, source, institution) VALUES
		('index_readings', 'treasury-bonds', 'treasury-bonds'), ('index_readings', 'other-source', 'gus')`)
	exec(`DELETE FROM valuation.schema_migrations WHERE version = 17`)
	if err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	rows, err := pool.Query(t.Context(), `SELECT source || ' ' || institution FROM valuation.sources ORDER BY source`)
	if err != nil {
		t.Fatalf("reading sources: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("reading sources: %v", err)
	}
	if diff := cmp.Diff([]string{"other-source gus", "treasury-bonds pl-treasury-bonds"}, got); diff != "" {
		t.Errorf("sources (-want +got):\n%s", diff)
	}
}
