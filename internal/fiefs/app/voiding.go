package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// VoidApprovalSignedAs is VoidApprovals for the fief id alone, whose approval by was signed
// with a passkey that is removed (D-276). It does nothing when that approval didn't approve
// the fief, or when the owner has approved it again since: what another passkey signed
// stands.
func (s *Fiefs) VoidApprovalSignedAs(ctx context.Context, id fiefs.ID, by fiefs.Approval) error {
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
		_, err = s.VoidApprovals(ctx, []fiefs.ID{id})
		return err
	})
}
