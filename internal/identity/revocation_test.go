package identity_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// revocationOrder returns a synthetic revocation of a fief.
func revocationOrder(t *testing.T) identity.RevocationOrder {
	t.Helper()
	return identity.RevocationOrder{
		Session: "0123456789abcdef", Origin: signingOrigin(t, "http://localhost:8080"), ExpiresAt: signingAt().Add(identity.CeremonyTTL), Fief: "fief-1",
	}
}

// TestRevocationOrderChallenge checks that the challenge a revocation is signed with is another one
// when any part of it changes, and never a kill's: a signature revokes exactly its fief (D-239).
func TestRevocationOrderChallenge(t *testing.T) {
	t.Parallel()
	challenges := map[string][]byte{}
	for name, change := range map[string]func(r *identity.RevocationOrder){
		"the base":        func(*identity.RevocationOrder) {},
		"another fief":    func(r *identity.RevocationOrder) { r.Fief = "fief-2" },
		"another session": func(r *identity.RevocationOrder) { r.Session = "fedcba9876543210" },
		"another port":    func(r *identity.RevocationOrder) { r.Origin = signingOrigin(t, "http://localhost:9090") },
		"another expiry":  func(r *identity.RevocationOrder) { r.ExpiresAt = r.ExpiresAt.Add(time.Second) },
	} {
		r := revocationOrder(t)
		change(&r)
		got, err := r.Challenge(signingNonce())
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		challenges[name] = got
	}
	r := revocationOrder(t)
	again, err := r.Challenge(signingNonce())
	if err != nil || !bytes.Equal(again, challenges["the base"]) {
		t.Errorf("the same revocation's challenge again = %x, %v; want %x", again, err, challenges["the base"])
	}
	if challenges["another nonce"], err = r.Challenge(bytes.Repeat([]byte{8}, identity.SigningNonceBytes)); err != nil {
		t.Errorf("another nonce: %v", err)
	}
	k := identity.KillOrder{Session: r.Session, Origin: r.Origin, ExpiresAt: r.ExpiresAt, Scope: identity.KillScope{Kind: identity.KillAgent, ID: r.Fief}}
	if challenges["a kill of the same name"], err = k.Challenge(signingNonce()); err != nil {
		t.Errorf("a kill: %v", err)
	}
	distinct(t, challenges)
}

// TestRevocationOrderRefused checks that nothing incomplete gets a challenge.
func TestRevocationOrderRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(r *identity.RevocationOrder){
		"no session":              func(r *identity.RevocationOrder) { r.Session = "" },
		"no origin":               func(r *identity.RevocationOrder) { r.Origin = identity.Origin{} },
		"no expiry":               func(r *identity.RevocationOrder) { r.ExpiresAt = time.Time{} },
		"no fief":                 func(r *identity.RevocationOrder) { r.Fief = "" },
		"a name with a NUL":       func(r *identity.RevocationOrder) { r.Fief = "fief\x00" },
		"a name that isn't UTF-8": func(r *identity.RevocationOrder) { r.Fief = "fief\xff" },
	} {
		r := revocationOrder(t)
		change(&r)
		if got, err := r.Challenge(signingNonce()); !errors.Is(err, identity.ErrInvalidSigning) {
			t.Errorf("%s: %x, %v; want %v", name, got, err, identity.ErrInvalidSigning)
		}
	}
	r := revocationOrder(t)
	if _, err := r.Challenge(signingNonce()[1:]); err == nil {
		t.Error("a short nonce was taken")
	}
}
