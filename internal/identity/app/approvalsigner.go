package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// HoldSigner is for a context that acts on an approval some time after it was used, such as
// by activating the fief it approved, and voids it when its passkey is removed
// (ApprovalRules.Voider). A removal is voided right after it, or later when that fails, so
// the context can't tell from its own records whether the passkey still works.
//
// It fails with an error wrapping ErrUnknownPasskey when the passkey that signed the used
// approval id is removed or disabled, or when there is no such approval. Otherwise a removal
// waits until the transaction ctx carries ends. So of the two that meet one is first: the
// removal, and the context may not act, or the act, and the voider sees it. It doesn't ask
// whether the owner signed out everywhere since, which leaves a used approval as it is.
//
// The caller locks its own records first, as for Use, and writes to the audit log only after.
// Since a removal may shut out a thief, the database ends the transaction once it sits idle
// or in one statement for DefaultUseTimeout, and from PostgreSQL 17 on whatever it does.
func (a *Approvals) HoldSigner(ctx context.Context, id identity.ApprovalID) error {
	return within(ctx, a.store, func(ctx context.Context) error {
		if err := a.store.LimitTransaction(ctx, DefaultUseTimeout); err != nil {
			return fmt.Errorf("limiting how long the passkey of approval %s is held: %w", id, err)
		}
		if err := a.store.HoldSigner(ctx, id); err != nil {
			return fmt.Errorf("holding the passkey of approval %s: %w", id, err)
		}
		return nil
	})
}
