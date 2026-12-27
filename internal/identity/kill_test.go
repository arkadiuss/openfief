package identity_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// killOrder returns a synthetic kill of an agent.
func killOrder(t *testing.T) identity.KillOrder {
	t.Helper()
	return identity.KillOrder{
		Session: "0123456789abcdef", Origin: signingOrigin(t, "http://localhost:8080"), ExpiresAt: signingAt().Add(identity.CeremonyTTL),
		Scope: identity.KillScope{Kind: identity.KillAgent, ID: "agent-1"},
	}
}

// TestKillOrderChallenge checks that the challenge a kill is signed with is another one when any
// part of the kill changes: a signature kills exactly what it is of (D-275).
func TestKillOrderChallenge(t *testing.T) {
	t.Parallel()
	challenges := map[string][]byte{}
	for name, change := range map[string]func(k *identity.KillOrder){
		"the base":        func(*identity.KillOrder) {},
		"another agent":   func(k *identity.KillOrder) { k.Scope.ID = "agent-2" },
		"a sleeve":        func(k *identity.KillOrder) { k.Scope.Kind = identity.KillSleeve },
		"everything":      func(k *identity.KillOrder) { k.Scope = identity.KillScope{Kind: identity.KillGlobal} },
		"another session": func(k *identity.KillOrder) { k.Session = "fedcba9876543210" },
		"another port":    func(k *identity.KillOrder) { k.Origin = signingOrigin(t, "http://localhost:9090") },
		"another expiry":  func(k *identity.KillOrder) { k.ExpiresAt = k.ExpiresAt.Add(time.Second) },
	} {
		k := killOrder(t)
		change(&k)
		got, err := k.Challenge(signingNonce())
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		challenges[name] = got
	}
	k := killOrder(t)
	again, err := k.Challenge(signingNonce())
	if err != nil || !bytes.Equal(again, challenges["the base"]) {
		t.Errorf("the same kill's challenge again = %x, %v; want %x", again, err, challenges["the base"])
	}
	if challenges["another nonce"], err = k.Challenge(bytes.Repeat([]byte{8}, identity.SigningNonceBytes)); err != nil {
		t.Errorf("another nonce: %v", err)
	}
	distinct(t, challenges)
}

// TestKillOrderRefused checks that nothing incomplete gets a challenge.
func TestKillOrderRefused(t *testing.T) {
	t.Parallel()
	scope := func(kind identity.KillScopeKind, id string) func(*identity.KillOrder) {
		return func(k *identity.KillOrder) { k.Scope = identity.KillScope{Kind: kind, ID: id} }
	}
	for name, change := range map[string]func(k *identity.KillOrder){
		"no session":              func(k *identity.KillOrder) { k.Session = "" },
		"no origin":               func(k *identity.KillOrder) { k.Origin = identity.Origin{} },
		"no expiry":               func(k *identity.KillOrder) { k.ExpiresAt = time.Time{} },
		"no scope":                scope("", ""),
		"an unknown kind":         scope("account", "a"),
		"everything, with a name": scope(identity.KillGlobal, "agent-1"),
		"an agent without a name": scope(identity.KillAgent, ""),
		"a sleeve without a name": scope(identity.KillSleeve, ""),
		"a name with a NUL":       scope(identity.KillAgent, "agent\x00"),
		"a name that isn't UTF-8": scope(identity.KillAgent, "agent\xff"),
	} {
		k := killOrder(t)
		change(&k)
		if got, err := k.Challenge(signingNonce()); !errors.Is(err, identity.ErrInvalidSigning) {
			t.Errorf("%s: %x, %v; want %v", name, got, err, identity.ErrInvalidSigning)
		}
	}
	k := killOrder(t)
	if _, err := k.Challenge(signingNonce()[1:]); err == nil {
		t.Error("a short nonce was taken")
	}
}
