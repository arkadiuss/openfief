package app

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// ErrKillUnsigned reports a kill without the owner's passkey signature (D-275). Nothing
// is stopped or recorded.
var ErrKillUnsigned = errors.New("a kill needs the owner's passkey")

// Unlogged is a part of a passkey's signature. It is kept with what was signed and is in no
// log line: whatever prints it writes how long it is.
type Unlogged []byte

// String implements fmt.Stringer.
func (u Unlogged) String() string { return fmt.Sprintf("[%d bytes, not shown]", len(u)) }

// GoString implements fmt.GoStringer.
func (u Unlogged) GoString() string { return u.String() }

// LogValue implements slog.LogValuer.
func (u Unlogged) LogValue() slog.Value { return slog.StringValue(u.String()) }

// MarshalText implements encoding.TextMarshaler, for a log that writes JSON.
func (u Unlogged) MarshalText() ([]byte, error) { return []byte(u.String()), nil }

// SignedKill is a kill of the scope as the owner signed it with their passkey (D-275). The
// signature is over the scope, the session, the origin, the expiry and the nonce, and is
// verified before one of these is made (identity's Auth.FinishKill): nothing here can. It is
// kept with the kill, so that it can be verified again.
type SignedKill struct {
	Scope     Scope
	Signature OwnerSignature
}

// OwnerSignature is the evidence that the owner signed a kill, the revoking of a fief or a sale of what
// fiefs hold.
type OwnerSignature struct {
	// Session is the owner's session it was signed in, and Origin where.
	Session OwnerSessionID
	Origin  string
	// ExpiresAt is when it would have come too late.
	ExpiresAt time.Time
	// Nonce is that of the challenge, which no other signature has.
	Nonce Unlogged
	// CredentialID and PublicKey are the passkey's as it was then.
	CredentialID Unlogged
	PublicKey    Unlogged
	// AuthenticatorData and ClientDataJSON are what Assertion is over.
	AuthenticatorData Unlogged
	ClientDataJSON    Unlogged
	Assertion         Unlogged
}

// Check fails with ErrInvalidScope for a scope that is none, and with ErrKillUnsigned for a
// kill whose signature lacks a part. Whatever kills asks it before it does anything.
func (k *SignedKill) Check() error {
	if k == nil {
		return ErrKillUnsigned
	}
	if err := k.Scope.Check(); err != nil {
		return err
	}
	return k.Signature.Check(ErrKillUnsigned)
}

// Check fails with unsigned when the signature lacks a part.
func (s *OwnerSignature) Check(unsigned error) error {
	if _, err := s.Session.Actor(); err != nil {
		return fmt.Errorf("%w: %w", unsigned, err)
	}
	if s.Origin == "" || s.ExpiresAt.IsZero() {
		return unsigned
	}
	for _, part := range []Unlogged{s.Nonce, s.CredentialID, s.PublicKey, s.AuthenticatorData, s.ClientDataJSON, s.Assertion} {
		if len(part) == 0 {
			return unsigned
		}
	}
	return nil
}
