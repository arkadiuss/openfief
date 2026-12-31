package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// VoidApprovalSignedAs is VoidApprovals for the fief id alone, whose approval by is voided for
// the cause why: the passkey that signed it is removed, or the owner took their approvals back
// (D-276). It does nothing when that approval didn't approve the fief, or when the owner has
// approved it again since: what they signed later stands.
func (s *Fiefs) VoidApprovalSignedAs(ctx context.Context, id fiefs.ID, by fiefs.Approval, why fiefs.Voiding) error {
	return s.inTx(ctx, fiefs.EventVoidApproval, func(ctx context.Context) error {
		// Held, so that nothing approves it again between the question and the voiding.
		if _, err := s.store.Lock(ctx, id); err != nil {
			return fmt.Errorf("locking the fief: %w", err)
		}
		stored, err := s.store.Decided(ctx, by)
		if err != nil {
			return fmt.Errorf("reading what the approval decided: %w", err)
		}
		if stored == nil || stored.Fief != id || stored.Event != fiefs.EventApprove || stored.Replaced {
			return nil
		}
		if err = s.voidApproval(ctx, id, why, ""); errors.Is(err, fiefs.ErrTransition) {
			return nil // it is active, or not approved any more
		}
		return err
	})
}
