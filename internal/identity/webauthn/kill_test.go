package webauthn_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// killOrder returns a kill of an agent on the signer's origin.
func (s *signer) killOrder() identity.KillOrder {
	return identity.KillOrder{
		Session: "00112233445566aa", Origin: s.origin, ExpiresAt: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC),
		Scope: identity.KillScope{Kind: identity.KillAgent, ID: "agent-1"},
	}
}

// TestVerifyKill signs a kill and verifies the evidence kept with it, which stands for that kill
// alone (D-275).
func TestVerifyKill(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	order := s.killOrder()
	challenge, err := order.Challenge(approvalNonce())
	if err != nil {
		t.Fatalf("Challenge: %v", err)
	}
	options, err := s.c.BeginSignature(s.origin, s.keys, challenge)
	if err != nil {
		t.Fatalf("BeginSignature: %v", err)
	}
	cred, err := s.dev.Get(options, approvalOrigin)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_, sig, err := s.c.FinishKill(s.origin, &s.person, s.keys, &order, approvalNonce(), cred)
	if err != nil {
		t.Fatalf("FinishKill: %v", err)
	}
	if err := webauthn.VerifyKill(&order, &sig); err != nil {
		t.Fatalf("VerifyKill: %v", err)
	}
	for name, change := range map[string]func(k *identity.KillOrder, e *identity.ApprovalSignature){
		"another agent": func(k *identity.KillOrder, _ *identity.ApprovalSignature) { k.Scope.ID = "agent-2" },
		"everything": func(k *identity.KillOrder, _ *identity.ApprovalSignature) {
			k.Scope = identity.KillScope{Kind: identity.KillGlobal}
		},
		"another session": func(k *identity.KillOrder, _ *identity.ApprovalSignature) { k.Session = "00112233445566ab" },
		"another expiry":  func(k *identity.KillOrder, _ *identity.ApprovalSignature) { k.ExpiresAt = k.ExpiresAt.Add(time.Second) },
		"another origin": func(k *identity.KillOrder, _ *identity.ApprovalSignature) {
			other, parseErr := identity.ParseOrigin("https://other.example.com")
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			k.Origin = other
		},
		"another nonce": func(_ *identity.KillOrder, e *identity.ApprovalSignature) {
			e.Nonce = bytes.Repeat([]byte{1}, len(e.Nonce))
		},
		"no signature": func(_ *identity.KillOrder, e *identity.ApprovalSignature) { e.Signature = nil },
		"a changed signature": func(_ *identity.KillOrder, e *identity.ApprovalSignature) {
			e.Signature = bytes.Clone(e.Signature)
			e.Signature[len(e.Signature)-1] ^= 1
		},
	} {
		k, e := order, sig
		change(&k, &e)
		if err := webauthn.VerifyKill(&k, &e); !errors.Is(err, app.ErrCredentialRefused) {
			t.Errorf("%s: VerifyKill = %v, want %v", name, err, app.ErrCredentialRefused)
		}
	}
}
