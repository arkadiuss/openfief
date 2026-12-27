package identity

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// killChallengeV1 names the encoding of what the owner signs to kill (signingChallenge).
const killChallengeV1 = "openfief.kill.v1"

// KillScopeKind is a kind of what a kill stops (D-245).
type KillScopeKind string

// The kinds, a closed set.
const (
	KillGlobal KillScopeKind = "global"
	KillSleeve KillScopeKind = "sleeve"
	KillAgent  KillScopeKind = "agent"
)

// KillScope is what a kill stops: one agent, the agents of one sleeve, or all of them, with no
// ID. The fiefs context owns kills; here it is only what is signed.
type KillScope struct {
	Kind KillScopeKind
	ID   string
}

// Validate returns nil for a scope of one of the kinds, which names an agent or a sleeve just
// when its kind has one, and otherwise an error wrapping ErrInvalidSigning.
func (s *KillScope) Validate() error {
	switch s.Kind {
	case KillGlobal:
		if s.ID != "" {
			return fmt.Errorf("%w: a kill of everything names nothing", ErrInvalidSigning)
		}
		return nil
	case KillSleeve, KillAgent:
		if s.ID == "" || !utf8.ValidString(s.ID) || strings.ContainsRune(s.ID, 0) {
			return fmt.Errorf("%w: a kill of a sleeve or an agent names it", ErrInvalidSigning)
		}
		return nil
	}
	return fmt.Errorf("%w: no kind of kill", ErrInvalidSigning)
}

// KillOrder is a kill as the owner signs it with a passkey, before anything is stopped (D-275).
type KillOrder struct {
	// Session is the owner session it is given in, and Origin where.
	Session SessionID
	Origin  Origin
	Scope   KillScope
	// ExpiresAt is when the signature comes too late.
	ExpiresAt time.Time
}

// Challenge returns the WebAuthn challenge the owner's passkey signs to kill: the SHA-256 of
// the encoding's name, the session, the origin, the scope's kind and ID, the expiry and nonce,
// encoded as PasskeyEnrollment.Challenge's.
func (k *KillOrder) Challenge(nonce []byte) ([]byte, error) {
	if k.Session == "" || k.Origin.IsZero() || k.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: a kill has a session, an origin and an expiry", ErrInvalidSigning)
	}
	if err := k.Scope.Validate(); err != nil {
		return nil, err
	}
	return signingChallenge(killChallengeV1, nonce,
		[]byte(k.Session), []byte(k.Origin.String()), []byte(k.Scope.Kind), []byte(k.Scope.ID), signedTime(k.ExpiresAt))
}
