package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrSaleNotSigned reports a sale whose signature doesn't verify, or isn't of a passkey the owner
// has now. Nothing is sold.
var ErrSaleNotSigned = errors.New("your passkey did not confirm it: nothing was sold, start again")

// pendingSale is a sale until it is signed, and the nonce of the challenge: the state of a
// CeremonySaleSignature.
type pendingSale struct {
	Nonce        []byte                      `json:"nonce"`
	BelowPercent string                      `json:"belowPercent"`
	Holdings     []identity.SaleOrderHolding `json:"holdings"`
}

// SignedSale is a sale the owner signed, with the evidence (webauthn.VerifySale).
type SignedSale struct {
	Order     identity.SaleOrder
	Signature identity.ApprovalSignature
}

// BeginSale starts a sale of the holdings, below percent under their quotes, in the owner session of
// token on the allowed origin text (D-271): the options ask one of the owner's passkeys on the host
// to sign exactly it. Nothing is sold yet, and no request waits anywhere.
func (a *Auth) BeginSale(ctx context.Context, origin, token, below string, holdings []identity.SaleOrderHolding) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	order := identity.SaleOrder{Session: s.ID, Origin: o, BelowPercent: below, Holdings: holdings}
	if invalid := order.ValidateContent(); invalid != nil {
		return Started{}, fmt.Errorf("%w: %w", ErrInvalidRequest, invalid)
	}
	_, keys, err := a.signers(ctx, o)
	if err != nil {
		return Started{}, err
	}
	c, err := a.sessionCeremony(identity.CeremonySaleSignature, o, s.ID)
	if err != nil {
		return Started{}, err
	}
	state := pendingSale{BelowPercent: below, Holdings: holdings}
	if state.Nonce, err = a.signingNonce(); err != nil {
		return Started{}, err
	}
	order.ExpiresAt = c.ExpiresAt
	challenge, err := order.Challenge(state.Nonce)
	if err != nil {
		return Started{}, fmt.Errorf("signing a sale: %w", err)
	}
	return a.startSignature(ctx, &c, keys, challenge, state)
}

// FinishSale verifies credential, the signature of the sale that the ceremony ceremonyID began in the
// owner session of token, and returns that sale for the caller to make at once. The ceremony is over
// however this ends, so a signature sells once.
//
// A passkey removed or used meanwhile, a session ended meanwhile, and a database that fails to store
// the passkey's use refuse it, as they do a revocation.
func (a *Auth) FinishSale(ctx context.Context, origin, token, ceremonyID string, credential []byte) (SignedSale, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return SignedSale{}, err
	}
	c, err := a.takeOwn(ctx, ceremonyID, identity.CeremonySaleSignature, o, s.ID)
	if err != nil {
		return SignedSale{}, err
	}
	var state pendingSale
	if jsonErr := json.Unmarshal(c.State, &state); jsonErr != nil {
		return SignedSale{}, fmt.Errorf("reading a sale kept aside: %w", jsonErr)
	}
	out := SignedSale{Order: identity.SaleOrder{
		Session: s.ID, Origin: o, BelowPercent: state.BelowPercent, Holdings: state.Holdings, ExpiresAt: c.ExpiresAt,
	}}
	refused := func(err error) error {
		return a.signatureRefused(ctx, &s, identity.ActionSaleSigned, out.Order.SignedRefs(), err)
	}
	person, keys, err := a.signersOf(ctx, o, refused)
	if err != nil {
		return SignedSale{}, err
	}
	got, sig, err := a.ceremonies.FinishSale(o, &person, keys, &out.Order, state.Nonce, credential)
	if err != nil {
		return SignedSale{}, refused(fmt.Errorf("%w: %w", ErrSaleNotSigned, err))
	}
	by, err := a.signedBy(o, keys, &got)
	if err != nil {
		return SignedSale{}, refused(fmt.Errorf("%w: %w", ErrSaleNotSigned, err))
	}
	err = a.briefly(ctx, func(ctx context.Context) error { return a.useSigner(ctx, &s, by) })
	if errors.Is(err, ErrSignatureRefused) {
		return SignedSale{}, refused(fmt.Errorf("%w: %w", ErrSaleNotSigned, err))
	}
	if err != nil {
		return SignedSale{}, err
	}
	out.Signature = sig
	return out, nil
}
