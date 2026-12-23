package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// AuditChain reads the whole audit log with its chain (D-250).
// *identity/postgres.Store implements it.
type AuditChain interface {
	// AuditChain calls visit with every entry as it is stored, oldest first,
	// until visit fails, and returns its error wrapped. A row that is no entry
	// fails with an *identity.AuditChainError.
	AuditChain(ctx context.Context, visit func(e *identity.ChainedAuditEntry) error) error
}

// VerifyAuditChain checks the whole audit log against its chain and, unless
// kept is nil, that it still holds the head the owner kept. It changes
// nothing. The report is of the entries that verified, whatever the error; an
// error wrapping an *identity.AuditChainError names the first damaged entry,
// and any other means the log could not be read.
func VerifyAuditChain(ctx context.Context, log AuditChain, kept *identity.AuditHead) (identity.AuditChainReport, error) {
	check := identity.NewAuditChainCheck(kept)
	if err := log.AuditChain(ctx, check.Add); err != nil {
		return check.Report(), fmt.Errorf("verifying the audit log: %w", err)
	}
	if err := check.Finish(); err != nil {
		return check.Report(), fmt.Errorf("verifying the audit log: %w", err)
	}
	return check.Report(), nil
}
