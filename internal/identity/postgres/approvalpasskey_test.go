package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// removeSigner removes the passkey that signs the approvals of w, which has
// another one so that it isn't the last.
func (w *approvalWorld) removeSigner(ctx context.Context) error {
	_, err := w.auth.RemovePasskey(ctx, localUI, w.session, (&identity.Passkey{CredentialID: w.dev.CredentialID()}).ID())
	return wrap(err)
}

// addPasskey stores a second passkey of the owner, a copy of the first under
// another credential ID.
func (w *approvalWorld) addPasskey(t *testing.T) {
	t.Helper()
	keys, err := w.store.Passkeys(t.Context())
	if err != nil || len(keys) != 1 {
		t.Fatalf("Passkeys = %d, %v", len(keys), err)
	}
	keys[0].CredentialID = []byte("another passkey")
	if err := w.store.SavePasskey(t.Context(), &keys[0]); err != nil {
		t.Fatalf("SavePasskey: %v", err)
	}
}

// TestRemovedPasskeyAgainstAUse has a consumer use an approval at the moment the
// passkey that signed it is removed, each first once: either the change is made
// and the approval stands, with evidence that verifies, or it is withdrawn and
// no change is made. The passkey is gone both times.
func TestRemovedPasskeyAgainstAUse(t *testing.T) {
	t.Parallel()
	for _, tt := range withdrawalOrders() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			id := w.againstAUse(t, tt, w.removeSigner)
			if keys, err := w.store.Passkeys(t.Context()); err != nil || len(keys) != 1 {
				t.Errorf("%d passkeys left, %v; want the other one", len(keys), err)
			}
			stored, err := w.store.Approval(t.Context(), id)
			if err != nil {
				t.Fatalf("Approval: %v", err)
			}
			if err := webauthn.VerifyApproval(&stored.Request, stored.Signature); err != nil {
				t.Errorf("VerifyApproval: %v", err)
			}
		})
	}
}

// TestRemovedPasskeyAgainstAnApprovalBeingFinished has a passkey removed while
// an approval it signed is stored but not committed: the removal waits, and
// takes the approval back.
func TestRemovedPasskeyAgainstAnApprovalBeingFinished(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.addPasskey(t)
	item := testItem("subject-1", "b")
	id := w.request(t, item)
	proof := w.sign(t, id)
	release := w.holdChain(t)
	finished, removed := make(chan error, 1), make(chan error, 1)
	go func() { finished <- w.finish(t.Context(), proof) }()
	w.awaitBlocked(t)
	go func() { removed <- w.removeSigner(t.Context()) }()
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-finished, <-removed); err != nil {
		t.Fatalf("finishing, then removing the passkey: %v", err)
	}
	w.wantLetGo(t, id, identity.ApprovalWithdrawn, 1)
	if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("Use = %v, want %v", err, identity.ErrNotApproved)
	}
}
