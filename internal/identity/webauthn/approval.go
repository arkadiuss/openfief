package webauthn

import (
	"encoding/base64"
	"errors"
	"fmt"
	"slices"

	"github.com/go-webauthn/webauthn/protocol"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// BeginApproval implements app.Ceremonies: BeginSignature with the request's own
// challenge.
func (c *Ceremonies) BeginApproval(origin identity.Origin, passkeys []identity.Passkey, request *identity.ApprovalRequest, nonce []byte) ([]byte, error) {
	challenge, err := request.Challenge(nonce)
	if err != nil {
		return nil, fmt.Errorf("the challenge of an approval: %w", err)
	}
	return c.BeginSignature(origin, passkeys, challenge)
}

// FinishApproval implements app.Ceremonies: what FinishSignature checks, with
// the evidence, which it verifies with VerifyApproval, the function that
// verifies it again later, over exactly what it returns to be stored.
func (*Ceremonies) FinishApproval(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, request *identity.ApprovalRequest, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	return finishEvidence(origin, owner, passkeys, request, nonce, credentialJSON)
}

// FinishKill implements app.Ceremonies: FinishApproval for a kill, with VerifyKill.
func (*Ceremonies) FinishKill(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, order *identity.KillOrder, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	return finishEvidence(origin, owner, passkeys, order, nonce, credentialJSON)
}

// FinishRevocation implements app.Ceremonies: FinishApproval for the revoking of a fief, with
// VerifyRevocation.
func (*Ceremonies) FinishRevocation(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, order *identity.RevocationOrder, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	return finishEvidence(origin, owner, passkeys, order, nonce, credentialJSON)
}

// FinishSale implements app.Ceremonies: FinishApproval for a sale of what fiefs hold, with
// VerifySale.
func (*Ceremonies) FinishSale(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, order *identity.SaleOrder, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	return finishEvidence(origin, owner, passkeys, order, nonce, credentialJSON)
}

// challenged is what the owner signs: a request for an approval, a kill, a revocation or a sale.
type challenged interface {
	Challenge(nonce []byte) ([]byte, error)
}

// finishEvidence verifies the assertion as a signature of what with nonce, and returns the
// evidence it verified.
func finishEvidence(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, what challenged, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	parsed, signer, err := ownersAssertion(owner, passkeys, credentialJSON)
	if err != nil {
		return app.Assertion{}, identity.ApprovalSignature{}, err
	}
	raw := parsed.Raw.AssertionResponse
	sig := identity.ApprovalSignature{
		Nonce: slices.Clone(nonce), Origin: origin,
		CredentialID: slices.Clone(signer.CredentialID), PublicKey: slices.Clone(signer.PublicKey),
		AuthenticatorData: slices.Clone(raw.AuthenticatorData), ClientDataJSON: slices.Clone(raw.ClientDataJSON), Signature: slices.Clone(raw.Signature),
	}
	if err := verifyEvidence(what, &sig); err != nil {
		return app.Assertion{}, identity.ApprovalSignature{}, err
	}
	return assertionOf(parsed, signer), sig, nil
}

// VerifyApproval implements app.Ceremonies with the function VerifyApproval.
func (*Ceremonies) VerifyApproval(request *identity.ApprovalRequest, sig *identity.ApprovalSignature) error {
	return VerifyApproval(request, sig)
}

// VerifyApproval returns nil when sig is a passkey's signature of request, and
// otherwise an error wrapping app.ErrCredentialRefused. It is a pure function
// of what is stored with an approval, so it gives the same answer years later,
// without the browser, the session or the passkey: it makes the challenge again
// from the request and the nonce, and checks it as any signature is
// (verifySignature). It doesn't say whose key that is: that is what FinishApproval checked when it
// was stored.
func VerifyApproval(request *identity.ApprovalRequest, sig *identity.ApprovalSignature) error {
	return verifyEvidence(request, sig)
}

// VerifyKill is VerifyApproval for the signature of a kill, by what is stored with the kill
// (D-275).
func VerifyKill(order *identity.KillOrder, sig *identity.ApprovalSignature) error {
	if order.Origin != sig.Origin {
		return refused(errOtherOrigin)
	}
	return verifyEvidence(order, sig)
}

// VerifyRevocation is VerifyKill for the signature kept with a revoked fief (D-239).
func VerifyRevocation(order *identity.RevocationOrder, sig *identity.ApprovalSignature) error {
	if order.Origin != sig.Origin {
		return refused(errOtherOrigin)
	}
	return verifyEvidence(order, sig)
}

// VerifySale is VerifyKill for the signature kept with the owner's sale (D-271).
func VerifySale(order *identity.SaleOrder, sig *identity.ApprovalSignature) error {
	if order.Origin != sig.Origin {
		return refused(errOtherOrigin)
	}
	return verifyEvidence(order, sig)
}

// errOtherOrigin reports a signature made on another origin than what was signed names.
var errOtherOrigin = errors.New("it was signed on another origin")

// verifyEvidence is VerifyApproval for anything the owner signs that keeps its evidence.
func verifyEvidence(what challenged, sig *identity.ApprovalSignature) error {
	if err := sig.Validate(); err != nil {
		return refused(err)
	}
	challenge, err := what.Challenge(sig.Nonce)
	if err != nil {
		return refused(err)
	}
	parsed, err := protocol.CredentialAssertionResponse{
		PublicKeyCredential: protocol.PublicKeyCredential{
			Credential: protocol.Credential{ID: base64.RawURLEncoding.EncodeToString(sig.CredentialID), Type: string(protocol.PublicKeyCredentialType)},
			RawID:      sig.CredentialID,
		},
		AssertionResponse: protocol.AuthenticatorAssertionResponse{
			AuthenticatorResponse: protocol.AuthenticatorResponse{ClientDataJSON: sig.ClientDataJSON},
			AuthenticatorData:     sig.AuthenticatorData,
			Signature:             sig.Signature,
		},
	}.Parse()
	if err != nil {
		return refused(err)
	}
	return verifySignature(sig.Origin, sig.PublicKey, challenge, parsed)
}
