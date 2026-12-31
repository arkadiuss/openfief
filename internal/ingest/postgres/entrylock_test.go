package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/ingest/postgres"
)

// TestLotEntriesWaitForEachOther checks that one transaction at a time holds the
// lock of the bond lot entries, until it ends.
func TestLotEntriesWaitForEachOther(t *testing.T) {
	t.Parallel()
	pool, ctx := newPool(t), t.Context()
	begin := func() pgx.Tx {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin: %v", err)
		}
		if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '100ms'"); err != nil {
			t.Fatalf("setting the lock timeout: %v", err)
		}
		return tx
	}
	first := begin()
	if err := postgres.New(first).LockLotEntries(ctx); err != nil {
		t.Fatalf("LockLotEntries: %v", err)
	}
	second := begin()
	if err := postgres.New(second).LockLotEntries(ctx); err == nil {
		t.Error("a second transaction got the lock while the first holds it")
	}
	for _, tx := range []pgx.Tx{second, first} {
		if err := tx.Rollback(ctx); err != nil {
			t.Fatalf("Rollback: %v", err)
		}
	}
	third := begin()
	if err := postgres.New(third).LockLotEntries(ctx); err != nil {
		t.Errorf("after the first ended: %v", err)
	}
	if err := third.Rollback(ctx); err != nil {
		t.Errorf("Rollback: %v", err)
	}
}
