package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/ledger/postgres"
)

// TestMigrationRenamesTheBondInstitution checks that migration 0015 gives
// every account stored at "treasury-bonds", a removed one included, the
// institution's ID of today, and leaves every other account as it was
// (D-161). The migration runs again on rows written after it, which is the
// same statement an upgrade runs on the stored ones.
func TestMigrationRenamesTheBondInstitution(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO ledger.account_records (id, institution, name, removed_at) VALUES
		('bonds', 'treasury-bonds', 'Bonds', NULL), ('gone', 'treasury-bonds', 'Gone', now()),
		('new', 'pl-treasury-bonds', 'New', NULL), ('broker', 'xtb', 'Broker', NULL),
		('alike', 'treasury-bonds-2', 'Alike', NULL)`)
	exec(`DELETE FROM ledger.schema_migrations WHERE version = 15`)
	if err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	rows, err := pool.Query(t.Context(), `SELECT id || ' ' || institution FROM ledger.account_records ORDER BY id`)
	if err != nil {
		t.Fatalf("reading accounts: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("reading accounts: %v", err)
	}
	want := []string{"alike treasury-bonds-2", "bonds pl-treasury-bonds", "broker xtb", "gone pl-treasury-bonds", "new pl-treasury-bonds"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("accounts (-want +got):\n%s", diff)
	}
}
