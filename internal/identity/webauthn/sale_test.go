package webauthn_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// TestVerifySale signs a sale and verifies the evidence kept with it, which stands for exactly what the
// owner was shown (D-271).
func TestVerifySale(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	order := identity.SaleOrder{
		Session: "00112233445566aa", Origin: s.origin, ExpiresAt: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC), BelowPercent: "3",
		Holdings: []identity.SaleOrderHolding{{Fief: "fief-1", ISIN: "XSSIMU000001", Symbol: "TESTA", Units: "10", Pricing: "percent"}},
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
	_, sig, err := s.c.FinishSale(s.origin, &s.person, s.keys, &order, approvalNonce(), cred)
	if err != nil {
		t.Fatalf("FinishSale: %v", err)
	}
	if err = webauthn.VerifySale(&order, &sig); err != nil {
		t.Fatalf("VerifySale: %v", err)
	}
	other, err := identity.ParseOrigin("https://other.example.com")
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(o *identity.SaleOrder, e *identity.ApprovalSignature){
		"another percentage": func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.BelowPercent = "30" },
		"other units":        func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.Holdings[0].Units = "100" },
		"another fief":       func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.Holdings[0].Fief = "fief-2" },
		"another session":    func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.Session = "00112233445566ab" },
		"another expiry":     func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.ExpiresAt = o.ExpiresAt.Add(time.Second) },
		"another origin":     func(o *identity.SaleOrder, _ *identity.ApprovalSignature) { o.Origin = other },
		"another nonce": func(_ *identity.SaleOrder, e *identity.ApprovalSignature) {
			e.Nonce = slices.Clone(e.Nonce)
			e.Nonce[0]++
		},
		"a changed signature": func(_ *identity.SaleOrder, e *identity.ApprovalSignature) {
			e.Signature = slices.Clone(e.Signature)
			e.Signature[len(e.Signature)-1]++
		},
		"no signature": func(_ *identity.SaleOrder, e *identity.ApprovalSignature) { e.Signature = nil },
	} {
		o, e := order, sig
		o.Holdings = slices.Clone(order.Holdings)
		change(&o, &e)
		if err := webauthn.VerifySale(&o, &e); !errors.Is(err, app.ErrCredentialRefused) {
			t.Errorf("%s: VerifySale = %v, want %v", name, err, app.ErrCredentialRefused)
		}
	}
	revocation := identity.RevocationOrder{Session: order.Session, Origin: order.Origin, ExpiresAt: order.ExpiresAt, Fief: "fief-1"}
	if err := webauthn.VerifyRevocation(&revocation, &sig); !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("as the revoking of that fief: VerifyRevocation = %v, want %v", err, app.ErrCredentialRefused)
	}
}
