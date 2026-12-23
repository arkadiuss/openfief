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

// Reasons a signature is refused besides the library's.
var (
	// errSignerNotOwners reports a signature by a passkey that isn't among the
	// owner's on the host, or with another person's user handle.
	errSignerNotOwners = errors.New("the signing passkey is not one of the owner's on this host")
	// errSignerBackupFlags reports backup flags that contradict each other or the
	// passkey's.
	errSignerBackupFlags = errors.New("the signing passkey's backup flags changed")
	// errNoSigner reports a signature begun with no passkey to sign with.
	errNoSigner = errors.New("no passkey to sign with")
)

// BeginSignature implements app.Ceremonies: request options that name passkeys,
// with challenge instead of a random one.
func (c *Ceremonies) BeginSignature(origin identity.Origin, passkeys []identity.Passkey, challenge []byte) ([]byte, error) {
	if len(passkeys) == 0 {
		return nil, refused(errNoSigner)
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
		return nil, fmt.Errorf("beginning a signature: %w", err)
	}
	options, err := json.Marshal(assertion.Response)
	if err != nil {
		return nil, fmt.Errorf("encoding the options: %w", err)
	}
	return options, nil
}

// FinishSignature implements app.Ceremonies: go-webauthn checks that the client
// data holds challenge, for an assertion at origin and in no other site's frame,
// that the authenticator data is of origin's host with the user present and
// verified, and the signature over both by the passkey's stored public key.
func (*Ceremonies) FinishSignature(origin identity.Origin, owner *identity.Person, passkeys []identity.Passkey, challenge, credentialJSON []byte) (app.Assertion, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(credentialJSON)
	if err != nil {
		return app.Assertion{}, refused(err)
	}
	i := slices.IndexFunc(passkeys, func(p identity.Passkey) bool { return bytes.Equal(p.CredentialID, parsed.RawID) })
	// With the passkeys named in the options, an authenticator may leave the user handle out.
	handle := parsed.Response.UserHandle
	if i < 0 || (len(handle) > 0 && !bytes.Equal(handle, owner.Handle)) {
		return app.Assertion{}, refused(errSignerNotOwners)
	}
	flags := parsed.Response.AuthenticatorData.Flags
	if flags.HasBackupEligible() != passkeys[i].BackupEligible || (flags.HasBackupState() && !flags.HasBackupEligible()) {
		return app.Assertion{}, refused(errSignerBackupFlags)
	}
	err = parsed.Verify(
		base64.RawURLEncoding.EncodeToString(challenge), origin.RPID(), "",
		[]string{origin.String()}, nil, nil, protocol.TopOriginExplicitVerificationMode,
		false, true, true, passkeys[i].PublicKey, protocol.SignaturePolicy{},
	)
	if err != nil {
		return app.Assertion{}, refused(err)
	}
	return app.Assertion{
		CredentialID: slices.Clone(passkeys[i].CredentialID), SignCount: parsed.Response.AuthenticatorData.Counter, BackupState: flags.HasBackupState(),
	}, nil
}
