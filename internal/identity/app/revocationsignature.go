package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrRevocationNotSigned reports a revocation whose signature doesn't verify, or isn't of a
// passkey the owner has now. Nothing is revoked.
var ErrRevocationNotSigned = errors.New("your passkey did not confirm it: nothing was revoked, start again")

// pendingRevocation is the fief of a revocation until it is signed, and the nonce of the
// challenge: the state of a CeremonyRevocationSignature.
type pendingRevocation struct {
	Nonce []byte `json:"nonce"`
	Fief  string `json:"fief"`
}

// SignedRevocation is the revoking of a fief the owner signed, with the evidence
// (webauthn.VerifyRevocation).
type SignedRevocation struct {
	Order     identity.RevocationOrder
	Signature identity.ApprovalSignature
}

// BeginRevocation starts the revoking of the fief in the owner session of token on the allowed
// origin text (D-239): the options ask one of the owner's passkeys on the host to sign exactly
// it. Nothing is revoked yet, and no request waits anywhere.
func (a *Auth) BeginRevocation(ctx context.Context, origin, token, fief string) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	order := identity.RevocationOrder{Session: s.ID, Origin: o, Fief: fief}
	if invalid := order.ValidateFief(); invalid != nil {
		return Started{}, fmt.Errorf("%w: %w", ErrInvalidRequest, invalid)
	}
	_, keys, err := a.signers(ctx, o)
	if err != nil {
		return Started{}, err
	}
	c, err := a.sessionCeremony(identity.CeremonyRevocationSignature, o, s.ID)
	if err != nil {
		return Started{}, err
	}
	state := pendingRevocation{Fief: fief}
	if state.Nonce, err = a.signingNonce(); err != nil {
		return Started{}, err
	}
	order.ExpiresAt = c.ExpiresAt
	challenge, err := order.Challenge(state.Nonce)
	if err != nil {
		return Started{}, fmt.Errorf("signing a revocation: %w", err)
	}
	return a.startSignature(ctx, &c, keys, challenge, state)
}

// FinishRevocation verifies credential, the signature of the revocation that the ceremony
// ceremonyID began in the owner session of token, and returns that revocation for the caller to
// run at once. The ceremony is over however this ends, so a signature revokes once.
//
// A passkey removed or used meanwhile, and a session ended meanwhile, refuse it. So does a
// database that fails to store the passkey's use, unlike a kill's: the fief is revoked in that
// database or not at all, so nothing is won by going on.
func (a *Auth) FinishRevocation(ctx context.Context, origin, token, ceremonyID string, credential []byte) (SignedRevocation, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return SignedRevocation{}, err
	}
	c, err := a.takeOwn(ctx, ceremonyID, identity.CeremonyRevocationSignature, o, s.ID)
	if err != nil {
		return SignedRevocation{}, err
	}
	var state pendingRevocation
	if jsonErr := json.Unmarshal(c.State, &state); jsonErr != nil {
		return SignedRevocation{}, fmt.Errorf("reading a revocation kept aside: %w", jsonErr)
	}
	out := SignedRevocation{Order: identity.RevocationOrder{Session: s.ID, Origin: o, Fief: state.Fief, ExpiresAt: c.ExpiresAt}}
	refused := func(err error) error {
		return a.signatureRefused(ctx, &s, identity.ActionRevocationSigned, out.Order.SignedRefs(), err)
	}
	person, keys, err := a.signersOf(ctx, o, refused)
	if err != nil {
		return SignedRevocation{}, err
	}
	got, sig, err := a.ceremonies.FinishRevocation(o, &person, keys, &out.Order, state.Nonce, credential)
	if err != nil {
		return SignedRevocation{}, refused(fmt.Errorf("%w: %w", ErrRevocationNotSigned, err))
	}
	by, err := a.signedBy(o, keys, &got)
	if err != nil {
		return SignedRevocation{}, refused(fmt.Errorf("%w: %w", ErrRevocationNotSigned, err))
	}
	err = a.briefly(ctx, func(ctx context.Context) error { return a.useSigner(ctx, &s, by) })
	if errors.Is(err, ErrSignatureRefused) {
		return SignedRevocation{}, refused(fmt.Errorf("%w: %w", ErrRevocationNotSigned, err))
	}
	if err != nil {
		return SignedRevocation{}, err
	}
	out.Signature = sig
	return out, nil
}
