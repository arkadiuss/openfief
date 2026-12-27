package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// signsRevocation has the owner sign the revoking of the fief with their passkey, and returns the
// ceremony's ID and the signature.
func (o *signingOwner) signsRevocation(t *testing.T, fief string) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	c, err := o.auth.BeginRevocation(t.Context(), localUI, o.session, fief)
	noErr(t, "beginning to revoke", err)
	credential, err = o.dev.Get(c.Options, localUI)
	noErr(t, "signing", err)
	return c.CeremonyID, credential
}

// TestTheOwnersSignatureRevokes has the owner sign the revoking of a fief whose order is open at the
// broker (D-239): nothing is revoked before, the order is cancelled after, what the fief held passes
// on once that is settled, the evidence kept with the fief verifies again, and it revokes once.
func TestTheOwnersSignatureRevokes(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	b.ordered(t)
	id, cred := b.owner.signsRevocation(t, "fief-1")
	b.wantOpenOrders(t, 1)
	b.wantState(t, fiefs.StateActive)

	signed, err := b.owner.auth.FinishRevocation(ctx, localUI, b.owner.session, id, cred)
	noErr(t, "verifying", err)
	b.wantState(t, fiefs.StateActive)
	_, err = b.gateway.Revoke(ctx, &fiefsapp.SignedRevocation{
		Fief: fiefs.ID(signed.Order.Fief), Signature: ownerSignature(signed.Order.Session, signed.Order.ExpiresAt, &signed.Signature),
	})
	noErr(t, "revoking", err)
	b.wantState(t, fiefs.StateRevoked)
	noErr(t, "a pass of the gateway", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 0)
	wantRevocationEvidence(t, fiefspg.New(joined(b.pool)), &signed.Order)
	if _, err := b.owner.auth.FinishRevocation(ctx, localUI, b.owner.session, id, cred); !errors.Is(err, identityapp.ErrCeremony) {
		t.Errorf("the same signature again: %v, want %v", err, identityapp.ErrCeremony)
	}

	noErr(t, "comparing the account", b.gateway.Run(ctx))
	b.handOver.round(ctx)
	if left, err := b.handOver.revoked.Revoked(ctx); err != nil || len(left) != 0 {
		t.Errorf("the fiefs %v still hold what they held (%v)", left, err)
	}
}

// wantRevocationEvidence verifies the signature kept with the revoked fief: it holds for that fief
// and for no other.
func wantRevocationEvidence(t *testing.T, store *fiefspg.Store, order *identity.RevocationOrder) {
	t.Helper()
	kept, err := store.SignedRevocation(t.Context(), fiefs.ID(order.Fief))
	noErr(t, "reading the signature", err)
	origin, err := identity.ParseOrigin(kept.Signature.Origin)
	noErr(t, "its origin", err)
	s := &kept.Signature
	again := identity.RevocationOrder{Session: identity.SessionID(s.Session), Origin: origin, ExpiresAt: s.ExpiresAt, Fief: string(kept.Fief)}
	evidence := identity.ApprovalSignature{
		Origin: origin, Nonce: s.Nonce, CredentialID: s.CredentialID, PublicKey: s.PublicKey,
		AuthenticatorData: s.AuthenticatorData, ClientDataJSON: s.ClientDataJSON, Signature: s.Assertion,
	}
	noErr(t, "verifying the kept signature", webauthn.VerifyRevocation(&again, &evidence))
	again.Fief = "fief-2"
	if err := webauthn.VerifyRevocation(&again, &evidence); err == nil {
		t.Error("the signature verifies for another fief")
	}
}
