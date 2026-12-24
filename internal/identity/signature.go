package identity

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// ErrInvalidSigning reports something to sign that lacks a part, or a nonce of
// another length.
var ErrInvalidSigning = errors.New("nothing valid to sign")

const (
	// SigningNonceBytes is the length of the random nonce the core makes for
	// each signature it asks for.
	SigningNonceBytes = 32
	// signingDecimal is the base a challenge's encoding writes numbers in.
	signingDecimal = 10
	// passkeyEnrollmentChallengeV1, enrollmentLinkChallengeV1 and
	// approvalChallengeV1 name the encodings a challenge is the hash of. Each
	// thing a passkey signs has a name of its own, first in the encoding, so a
	// signature of one is never a signature of another; a login's and a passkey
	// check's challenges are random. An encoding never changes once something is
	// signed with it, since an approval is verified again later: a new one gets
	// a new name.
	passkeyEnrollmentChallengeV1 = "openfief.passkey-enrollment.v1"
	enrollmentLinkChallengeV1    = "openfief.enrollment-link.v1"
	approvalChallengeV1          = "openfief.approval.v1"
)

// The kinds of enrollment link, as a challenge names them.
const (
	linkOfOwner  = "owner"
	linkOfViewer = "viewer"
)

// PasskeyEnrollment is an owner's new passkey that is not stored yet: a passkey
// the owner already has on the same host signs it first (D-183).
type PasskeyEnrollment struct {
	// Session is the owner session the passkey is added in, and Origin where.
	Session SessionID
	Origin  Origin
	// Passkey is the new passkey, exactly as it will be stored.
	Passkey Passkey
	// ExpiresAt is when the signature comes too late.
	ExpiresAt time.Time
}

// Challenge returns the WebAuthn challenge the owner's existing passkey signs
// to add e's: the SHA-256 of the encoding's name, the session, the origin, and
// the new passkey's host, credential ID, public key and name, the expiry and
// nonce, each written as its length in decimal, a colon and its bytes, so no
// two enrollments encode alike.
func (e *PasskeyEnrollment) Challenge(nonce []byte) ([]byte, error) {
	if e.Session == "" || e.Origin.IsZero() || e.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: a passkey's enrollment has a session, an origin and an expiry", ErrInvalidSigning)
	}
	if err := e.Passkey.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSigning, err)
	}
	if err := e.Passkey.CheckHost(e.Origin.RPID()); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSigning, err)
	}
	return signingChallenge(passkeyEnrollmentChallengeV1, nonce,
		[]byte(e.Session), []byte(e.Origin.String()),
		[]byte(e.Passkey.RPID), e.Passkey.CredentialID, e.Passkey.PublicKey, []byte(e.Passkey.Name),
		signedTime(e.ExpiresAt))
}

// LinkIssue is an enrollment link that is not issued yet: one of the owner's
// passkeys signs it first (D-183).
type LinkIssue struct {
	// Session is the owner session that issues the link, and Origin where, which
	// may be another than the link's.
	Session SessionID
	Origin  Origin
	// Code is the link's code, exactly as it will be stored: its ID, the origin
	// it works on, its expiry, and for a viewer's link who it invites with which
	// grants.
	Code EnrollmentCode
	// ExpiresAt is when the signature comes too late.
	ExpiresAt time.Time
}

// Challenge returns the WebAuthn challenge the owner's passkey signs to issue
// l: the SHA-256 of the encoding's name, the session, the origin it is issued
// on, the link's kind, code ID, origin, host and expiry, the viewer's name,
// how many grants they start with and each one's kind and target, the expiry of
// the signature and nonce, encoded as PasskeyEnrollment.Challenge's.
func (l *LinkIssue) Challenge(nonce []byte) ([]byte, error) {
	if l.Session == "" || l.Origin.IsZero() || l.ExpiresAt.IsZero() || l.Code.ID == "" || l.Code.Origin.IsZero() || l.Code.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: a link has a session, origins, an ID and expiries", ErrInvalidSigning)
	}
	kind, invite := linkOfOwner, ViewerInvite{}
	if l.Code.Viewer != nil {
		kind, invite = linkOfViewer, *l.Code.Viewer
		if err := invite.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidSigning, err)
		}
	}
	parts := [][]byte{
		[]byte(l.Session), []byte(l.Origin.String()),
		[]byte(kind), []byte(l.Code.ID), []byte(l.Code.Origin.String()), []byte(l.Code.Origin.RPID()), signedTime(l.Code.ExpiresAt),
		[]byte(invite.Name), strconv.AppendInt(nil, int64(len(invite.Targets)), signingDecimal),
	}
	for _, t := range invite.Targets {
		parts = append(parts, []byte(t.Kind), []byte(t.ID))
	}
	return signingChallenge(enrollmentLinkChallengeV1, nonce, append(parts, signedTime(l.ExpiresAt))...)
}

// signingChallenge returns the SHA-256 of name, parts and nonce, each written as
// its length in decimal, a colon and its bytes.
func signingChallenge(name string, nonce []byte, parts ...[]byte) ([]byte, error) {
	if len(nonce) != SigningNonceBytes {
		return nil, fmt.Errorf("%w: want a %d-byte nonce", ErrInvalidSigning, SigningNonceBytes)
	}
	sum := hashParts(append(append([][]byte{[]byte(name)}, parts...), nonce)...)
	return sum[:], nil
}

// hashParts returns the SHA-256 of parts, each written as its length in decimal,
// a colon and its bytes.
func hashParts(parts ...[]byte) [sha256.Size]byte {
	var b []byte
	for _, part := range parts {
		b = append(strconv.AppendInt(b, int64(len(part)), signingDecimal), ':')
		b = append(b, part...)
	}
	return sha256.Sum256(b)
}

// signedTime returns t as the decimal microseconds since 1970.
func signedTime(t time.Time) []byte { return strconv.AppendInt(nil, t.UnixMicro(), signingDecimal) }
