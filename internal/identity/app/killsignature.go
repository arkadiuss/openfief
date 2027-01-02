package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrKillNotSigned reports a kill whose signature doesn't verify, or isn't of a passkey the
// owner has now. Nothing is stopped.
var ErrKillNotSigned = errors.New("your passkey did not confirm the kill: nothing was stopped, start again")

// killPatience is how long storing the use of the passkey that signed a kill may hold the kill up. One that
// takes longer is Unstored.
const killPatience = time.Second

// pendingKill is the scope of a kill until it is signed, and the nonce of the challenge: the
// state of a CeremonyKillSignature.
type pendingKill struct {
	Nonce []byte                 `json:"nonce"`
	Kind  identity.KillScopeKind `json:"kind"`
	ID    string                 `json:"id"`
}

// SignedKill is a kill the owner signed, with the evidence (webauthn.VerifyKill).
type SignedKill struct {
	Order     identity.KillOrder
	Signature identity.ApprovalSignature
	// Unstored says why the passkey's use couldn't be stored, nil when it was. The signature is
	// good all the same, and the kill goes on (D-275).
	Unstored error
}

// BeginKill starts a kill of the scope in the owner session of token on the allowed origin text
// (D-275): the options ask one of the owner's passkeys on the host to sign exactly it. Nothing is
// stopped yet. It asks neither the approvals nor the authorizer, so it works while those don't.
func (a *Auth) BeginKill(ctx context.Context, origin, token string, scope identity.KillScope) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	if invalid := scope.Validate(); invalid != nil {
		return Started{}, fmt.Errorf("%w: %w", ErrInvalidRequest, invalid)
	}
	_, keys, err := a.signers(ctx, o)
	if err != nil {
		return Started{}, err
	}
	c, err := a.sessionCeremony(identity.CeremonyKillSignature, o, s.ID)
	if err != nil {
		return Started{}, err
	}
	state := pendingKill{Kind: scope.Kind, ID: scope.ID}
	if state.Nonce, err = a.signingNonce(); err != nil {
		return Started{}, err
	}
	order := identity.KillOrder{Session: s.ID, Origin: o, Scope: scope, ExpiresAt: c.ExpiresAt}
	challenge, err := order.Challenge(state.Nonce)
	if err != nil {
		return Started{}, fmt.Errorf("signing a kill: %w", err)
	}
	return a.startSignature(ctx, &c, keys, challenge, state)
}

// FinishKill verifies credential, the signature of the kill that the ceremony ceremonyID began in
// the owner session of token, and returns that kill for the caller to run at once. The ceremony is
// over however this ends, so a signature kills once.
//
// A passkey removed or used meanwhile, and a session ended meanwhile, refuse it. A database that
// fails once the signature is verified doesn't: the kill still cancels at the broker (D-248), and
// says itself that it couldn't be recorded.
func (a *Auth) FinishKill(ctx context.Context, origin, token, ceremonyID string, credential []byte) (SignedKill, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return SignedKill{}, err
	}
	c, err := a.takeOwn(ctx, ceremonyID, identity.CeremonyKillSignature, o, s.ID)
	if err != nil {
		return SignedKill{}, err
	}
	var state pendingKill
	if jsonErr := json.Unmarshal(c.State, &state); jsonErr != nil {
		return SignedKill{}, fmt.Errorf("reading a kill kept aside: %w", jsonErr)
	}
	out := SignedKill{Order: identity.KillOrder{
		Session: s.ID, Origin: o, Scope: identity.KillScope{Kind: state.Kind, ID: state.ID}, ExpiresAt: c.ExpiresAt,
	}}
	refused := func(err error) error {
		return a.killRefused(ctx, &s, &out.Order.Scope, err)
	}
	person, keys, err := a.signersOf(ctx, o, refused)
	if err != nil {
		return SignedKill{}, err
	}
	got, sig, err := a.ceremonies.FinishKill(o, &person, keys, &out.Order, state.Nonce, credential)
	if err != nil {
		return SignedKill{}, refused(fmt.Errorf("%w: %w", ErrKillNotSigned, err))
	}
	by, err := a.signedBy(o, keys, &got)
	if err != nil {
		return SignedKill{}, refused(fmt.Errorf("%w: %w", ErrKillNotSigned, err))
	}
	out.Signature = sig
	soon, cancel := context.WithTimeout(ctx, killPatience)
	defer cancel()
	err = a.briefly(soon, func(ctx context.Context) error { return a.useSigner(ctx, &s, by) })
	switch {
	case errors.Is(err, ErrSignatureRefused):
		return SignedKill{}, refused(fmt.Errorf("%w: %w", ErrKillNotSigned, err))
	case errors.Is(err, ErrInvalidSession):
		return SignedKill{}, err
	case err != nil:
		out.Unstored = err
	}
	return out, nil
}
