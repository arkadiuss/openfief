package webauthn

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/go-webauthn/webauthn/protocol"
	gowebauthn "github.com/go-webauthn/webauthn/webauthn"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// Reasons an approval's assertion is refused besides the library's.
var (
	// errNotTheOwners reports an assertion of a passkey that isn't among the
	// owner's on the host, or with another person's user handle.
	errNotTheOwners = errors.New("the passkey is not one of the owner's on this host")
	// errBackupFlags reports backup flags that contradict each other or the
	// passkey's.
	errBackupFlags = errors.New("the backup flags changed")
	// errNoPasskey reports an approval begun with no passkey on the host.
	errNoPasskey = errors.New("the owner has no passkey on this host")
)

// BeginApproval implements app.Ceremonies: request options for the owner's
// passkeys on origin's host, with the request's own challenge.
func (c *Ceremonies) BeginApproval(origin identity.Origin, passkeys []identity.Passkey, request *identity.ApprovalRequest, nonce []byte) ([]byte, error) {
	challenge, err := request.Challenge(nonce)
	if err != nil {
		return nil, fmt.Errorf("the challenge of an approval: %w", err)
	}
	if len(passkeys) == 0 {
		return nil, refused(errNoPasskey)
	}
	allowed := make([]protocol.CredentialDescriptor, 0, len(passkeys))
	for i := range passkeys {
		cred := credential(&passkeys[i])
		allowed = append(allowed, cred.Descriptor())
	}
	wa, err := c.relyingParty(origin)
	if err != nil {
		return nil, err
	}
	assertion, _, err := wa.BeginDiscoverableLogin(
		gowebauthn.WithChallenge(challenge), gowebauthn.WithAllowedCredentials(allowed), gowebauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		return nil, fmt.Errorf("beginning an approval: %w", err)
	}
	options, err := json.Marshal(assertion.Response)
	if err != nil {
		return nil, fmt.Errorf("encoding the options: %w", err)
	}
	return options, nil
}

// FinishApproval implements app.Ceremonies: it verifies the assertion with
// VerifyApproval, the function that verifies it again later, over exactly what
// it returns to be stored.
func (*Ceremonies) FinishApproval(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, request *identity.ApprovalRequest, nonce, credentialJSON []byte) (app.Assertion, identity.ApprovalSignature, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(credentialJSON)
	if err != nil {
		return app.Assertion{}, identity.ApprovalSignature{}, refused(err)
	}
	i := slices.IndexFunc(passkeys, func(p identity.Passkey) bool { return bytes.Equal(p.CredentialID, parsed.RawID) })
	// With the passkeys named in the options, an authenticator may leave the user handle out.
	handle := parsed.Response.UserHandle
	if i < 0 || (len(handle) > 0 && !bytes.Equal(handle, owner.Handle)) {
		return app.Assertion{}, identity.ApprovalSignature{}, refused(errNotTheOwners)
	}
	flags := parsed.Response.AuthenticatorData.Flags
	if flags.HasBackupEligible() != passkeys[i].BackupEligible {
		return app.Assertion{}, identity.ApprovalSignature{}, refused(errBackupFlags)
	}
	raw := parsed.Raw.AssertionResponse
	sig := identity.ApprovalSignature{
		Nonce: slices.Clone(nonce), Origin: origin,
		CredentialID: slices.Clone(passkeys[i].CredentialID), PublicKey: slices.Clone(passkeys[i].PublicKey),
		AuthenticatorData: slices.Clone(raw.AuthenticatorData), ClientDataJSON: slices.Clone(raw.ClientDataJSON), Signature: slices.Clone(raw.Signature),
	}
	if err := VerifyApproval(request, &sig); err != nil {
		return app.Assertion{}, identity.ApprovalSignature{}, err
	}
	return app.Assertion{
		CredentialID: slices.Clone(sig.CredentialID), SignCount: parsed.Response.AuthenticatorData.Counter, BackupState: flags.HasBackupState(),
	}, sig, nil
}

// VerifyApproval implements app.Ceremonies with the function VerifyApproval.
func (*Ceremonies) VerifyApproval(request *identity.ApprovalRequest, sig *identity.ApprovalSignature) error {
	return VerifyApproval(request, sig)
}

// VerifyApproval returns nil when sig is a passkey's signature of request, and
// otherwise an error wrapping app.ErrCredentialRefused. It is a pure function
// of what is stored with an approval, so it gives the same answer years later,
// without the browser, the session or the passkey: it makes the challenge again
// from the request and the nonce, and has go-webauthn check that the client
// data holds it, for an assertion at the signature's origin and in no other
// site's frame, that the authenticator data is of that origin's host with the
// user present and verified, and the signature over both by the public key. It
// doesn't say whose key that is: that is what FinishApproval checked when it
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
	if flags := parsed.Response.AuthenticatorData.Flags; flags.HasBackupState() && !flags.HasBackupEligible() {
		return refused(errBackupFlags)
	}
	err = parsed.Verify(
		base64.RawURLEncoding.EncodeToString(challenge), sig.Origin.RPID(), "",
		[]string{sig.Origin.String()}, nil, nil, protocol.TopOriginExplicitVerificationMode,
		false, true, true, sig.PublicKey, protocol.SignaturePolicy{},
	)
	if err != nil {
		return refused(err)
	}
	return nil
}
