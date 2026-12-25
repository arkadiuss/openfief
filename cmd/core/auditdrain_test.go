package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
)

// drainAudit writes every audit entry the outbox holds to the log, as the core does in the
// background: the entries are in the log when it returns, without waiting for the core's
// own writer. That one may write the same entry meanwhile, which is the point of keying an
// entry by its job: it is written once.
func drainAudit(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := auditWriterOver(t, pool, identitypg.New(pool)).drain(t.Context(), 0); err != nil {
		t.Fatalf("writing the audit entries: %v", err)
	}
}
