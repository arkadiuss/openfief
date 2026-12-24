package webauthn

import (
	"encoding/base64"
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
	if err := VerifyApproval(request, &sig); err != nil {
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
	if err := sig.Validate(); err != nil {
		return refused(err)
	}
	challenge, err := request.Challenge(sig.Nonce)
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
