package identity

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// revocationChallengeV1 names the encoding of what the owner signs to revoke a fief
// (signingChallenge).
const revocationChallengeV1 = "openfief.revoke.v1"

// RevocationOrder is the revoking of a fief as the owner signs it with a passkey, before
// anything is revoked (D-239).
type RevocationOrder struct {
	// Session is the owner session it is given in, and Origin where.
	Session SessionID
	Origin  Origin
	// Fief is the ID of the one fief it revokes. The fiefs context owns fiefs; here it is only
	// what is signed.
	Fief string
	// ExpiresAt is when the signature comes too late.
	ExpiresAt time.Time
}

// ValidateFief returns nil for an ID a fief can have, and otherwise an error wrapping
// ErrInvalidSigning.
func (r *RevocationOrder) ValidateFief() error {
	if r.Fief == "" || !utf8.ValidString(r.Fief) || strings.ContainsRune(r.Fief, 0) {
		return fmt.Errorf("%w: a revocation names its fief", ErrInvalidSigning)
	}
	return nil
}

// Challenge returns the WebAuthn challenge the owner's passkey signs to revoke the fief: the
// SHA-256 of the encoding's name, the session, the origin, the fief, the expiry and nonce,
// encoded as PasskeyEnrollment.Challenge's.
func (r *RevocationOrder) Challenge(nonce []byte) ([]byte, error) {
	if r.Session == "" || r.Origin.IsZero() || r.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: a revocation has a session, an origin and an expiry", ErrInvalidSigning)
	}
	if err := r.ValidateFief(); err != nil {
		return nil, err
	}
	return signingChallenge(revocationChallengeV1, nonce,
		[]byte(r.Session), []byte(r.Origin.String()), []byte(r.Fief), signedTime(r.ExpiresAt))
}
