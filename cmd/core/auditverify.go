package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
)

// verifyAudit checks the audit log against its chain (D-250) and, unless kept
// is nil, that it still holds the head the owner kept, and writes what it
// found to out: IDs, hashes and counts, never an entry's content. It returns
// an error when the log is damaged or can't be read.
func verifyAudit(ctx context.Context, log identityapp.AuditChain, kept *identity.AuditHead, out io.Writer) error {
	report, err := identityapp.VerifyAuditChain(ctx, log, kept)
	var damage *identity.AuditChainError
	if err != nil && !errors.As(err, &damage) {
		return fmt.Errorf("audit verify: %w", err)
	}
	if _, writeErr := io.WriteString(out, auditReport(&report, kept, damage)); writeErr != nil {
		return errors.Join(err, writeErr)
	}
	if err != nil {
		return fmt.Errorf("audit verify: %w", err)
	}
	return nil
}

// auditReport says what a check of the audit log found: with damage, the first
// damaged entry and the last good one; otherwise the head to keep.
func auditReport(r *identity.AuditChainReport, kept *identity.AuditHead, damage *identity.AuditChainError) string {
	var b strings.Builder
	switch {
	case damage != nil:
		fmt.Fprintf(&b, "DAMAGED %s\nverified before it: %d entries\n", damage, r.Entries)
		if r.Entries > 0 {
			fmt.Fprintf(&b, "last good entry %s\n", r.Head)
		}
	case r.Entries == 0:
		b.WriteString("the audit log is empty\n")
	default:
		fmt.Fprintf(&b, "intact: %d entries\nhead %s\n", r.Entries, r.Head)
		if kept != nil {
			fmt.Fprintf(&b, "the log still holds the kept head, entry %d\n", kept.ID)
		} else {
			b.WriteString("keep the head outside this database: checked later with --expect-head, it shows a log that was cut off or rewritten\n")
		}
	}
	if r.ByUpgrade > 0 {
		fmt.Fprintf(&b, "%d of them, up to entry %d, were stored before the log had a chain: it proves nothing about them before the upgrade\n",
			r.ByUpgrade, r.UpgradedThrough)
	}
	return b.String()
}
