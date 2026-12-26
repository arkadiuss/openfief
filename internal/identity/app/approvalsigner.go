package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrTakenBack reports an approval that the owner took back, with all of theirs, as they
// signed out everywhere.
var ErrTakenBack = errors.New("the owner took the approval back")

// HoldSigner is for a context that acts on an approval some time after it was used, such as
// by activating the fief it approved, and voids it when its passkey is removed or the owner
// takes every approval back (ApprovalRules.Voider). It is voided right after that, or later
// when it fails, so the context can't tell from its own records whether the approval stands.
//
// It fails with an error wrapping ErrUnknownPasskey when the passkey that signed the used
// approval id is removed or disabled, or when there is no such approval, and with one wrapping
// ErrTakenBack when the owner took it back (Auth.SignOutEverywhere). Otherwise either of the
// two waits until the transaction ctx carries ends. So of those that meet one is first: the
// owner, and the context may not act, or the act, and the voider sees it.
//
// The caller locks its own records first, as for Use, and writes to the audit log only after.
// Since both may shut out a thief, the database ends the transaction once it sits idle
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

// TakenBack reports whether the owner took the approval id back, with all of theirs, while the
// passkey that signed it still works, so that a voider can say why it is called.
func (a *Approvals) TakenBack(ctx context.Context, id identity.ApprovalID) (bool, error) {
	back, err := a.store.TakenBack(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approval %s: %w", id, err)
	}
	return back, nil
}
