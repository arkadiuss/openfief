package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// TestMigrationRenamesTheBondInstitution checks that migration 0021 gives
// every stored "treasury-bonds" of the ingest context the institution's ID
// of today (D-161): import batches, broker accounts, tickers and ticker
// confirmations. A confirmation of a symbol that the ID of today already has
// one of stays as it is, since the two can't share a key, and the newer one
// holds. The migration runs again on rows written after it, which is the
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
	exec(`INSERT INTO ingest.import_batches (id, instance, source, mode, started_at, state, finished_at, institution) VALUES
		('b-1', 'bonds-main', 'sync', 'transactions', now(), 'completed', now(), 'treasury-bonds'),
		('b-2', 'xtb-main', 'file', 'transactions', now(), 'completed', now(), 'xtb'),
		('b-3', 'bonds-main', 'sync', 'transactions', now(), 'open', NULL, NULL)`)
	exec(`INSERT INTO ingest.broker_accounts (instance, broker_account, institution, last_seen, in_last_delivery) VALUES
		('bonds-main', 'SYNTH-1', 'treasury-bonds', '2026-01-02', true)`)
	exec(`INSERT INTO ingest.tickers (instance, symbol, code, country, name, institution) VALUES
		('bonds-main', 'SYNTH.PL', 'SYNTH', 'PL', 'Synthetic Plc', 'treasury-bonds')`)
	exec(`INSERT INTO ingest.ticker_confirmations (institution, symbol, version, isin, country, proposal_currency, picked) VALUES
		('treasury-bonds', 'SYNTH.PL', 1, 'PLSYNTH00014', 'PL', 'PLN', ''),
		('treasury-bonds', 'SYNTH.PL', 2, 'PLWAIT000019', 'PL', 'PLN', ''),
		('treasury-bonds', 'BOTH.PL', 1, 'PLSYNTH00014', 'PL', 'PLN', ''),
		('pl-treasury-bonds', 'BOTH.PL', 1, 'PLWAIT000019', 'PL', 'PLN', '')`)
	exec(`DELETE FROM ingest.schema_migrations WHERE version = 21`)
	if err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	rows, err := pool.Query(t.Context(), `
		SELECT 'batch ' || id || ' ' || coalesce(institution, '-') FROM ingest.import_batches
		UNION ALL SELECT 'broker ' || institution FROM ingest.broker_accounts
		UNION ALL SELECT 'ticker ' || institution FROM ingest.tickers
		UNION ALL SELECT 'confirmation ' || symbol || ' ' || version || ' ' || institution FROM ingest.ticker_confirmations
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	want := []string{
		"batch b-1 pl-treasury-bonds", "batch b-2 xtb", "batch b-3 -", "broker pl-treasury-bonds",
		"confirmation BOTH.PL 1 pl-treasury-bonds", "confirmation BOTH.PL 1 treasury-bonds",
		"confirmation SYNTH.PL 1 pl-treasury-bonds", "confirmation SYNTH.PL 2 pl-treasury-bonds",
		"ticker pl-treasury-bonds",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rows (-want +got):\n%s", diff)
	}
}
