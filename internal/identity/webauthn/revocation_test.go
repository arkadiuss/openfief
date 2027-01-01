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

// TestVerifyRevocation signs the revoking of a fief and verifies the evidence kept with it, which
// stands for that fief alone, and for no kill (D-239).
func TestVerifyRevocation(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	order := identity.RevocationOrder{
		Session: "00112233445566aa", Origin: s.origin, ExpiresAt: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC), Fief: "fief-1",
	}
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
	_, sig, err := s.c.FinishRevocation(s.origin, &s.person, s.keys, &order, approvalNonce(), cred)
	if err != nil {
		t.Fatalf("FinishRevocation: %v", err)
	}
	if err = webauthn.VerifyRevocation(&order, &sig); err != nil {
		t.Fatalf("VerifyRevocation: %v", err)
	}
	other, err := identity.ParseOrigin("https://other.example.com")
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(r *identity.RevocationOrder, e *identity.ApprovalSignature){
		"another fief":    func(r *identity.RevocationOrder, _ *identity.ApprovalSignature) { r.Fief = "fief-2" },
		"another session": func(r *identity.RevocationOrder, _ *identity.ApprovalSignature) { r.Session = "00112233445566ab" },
		"another expiry": func(r *identity.RevocationOrder, _ *identity.ApprovalSignature) {
			r.ExpiresAt = r.ExpiresAt.Add(time.Second)
		},
		"another origin": func(r *identity.RevocationOrder, _ *identity.ApprovalSignature) { r.Origin = other },
		"another nonce": func(_ *identity.RevocationOrder, e *identity.ApprovalSignature) {
			e.Nonce = bytes.Clone(e.Nonce)
			e.Nonce[len(e.Nonce)-1] ^= 1
		},
		"no signature": func(_ *identity.RevocationOrder, e *identity.ApprovalSignature) { e.Signature = nil },
		"a changed signature": func(_ *identity.RevocationOrder, e *identity.ApprovalSignature) {
			e.Signature = bytes.Clone(e.Signature)
			e.Signature[len(e.Signature)-1] ^= 1
		},
	} {
		r, e := order, sig
		change(&r, &e)
		if err := webauthn.VerifyRevocation(&r, &e); !errors.Is(err, app.ErrCredentialRefused) {
			t.Errorf("%s: VerifyRevocation = %v, want %v", name, err, app.ErrCredentialRefused)
		}
	}
	kill := identity.KillOrder{Session: order.Session, Origin: order.Origin, ExpiresAt: order.ExpiresAt, Scope: identity.KillScope{Kind: identity.KillAgent, ID: order.Fief}}
	if err := webauthn.VerifyKill(&kill, &sig); !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("as a kill of that name: VerifyKill = %v, want %v", err, app.ErrCredentialRefused)
	}
}
