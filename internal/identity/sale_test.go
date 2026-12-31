package identity_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// saleOrder returns a synthetic sale of two holdings.
func saleOrder(t *testing.T) identity.SaleOrder {
	t.Helper()
	return identity.SaleOrder{
		Session: "0123456789abcdef", Origin: signingOrigin(t, "http://localhost:8080"), ExpiresAt: signingAt().Add(identity.CeremonyTTL), BelowPercent: "3",
		Holdings: []identity.SaleOrderHolding{
			{Fief: "fief-1", ISIN: "XSSIMU000001", Symbol: "TESTA", Units: "10", Pricing: "percent"},
			{Fief: "fief-1", ISIN: "XSSIMU000002", Symbol: "TESTB", Units: "4", Pricing: "price", Price: "17", Currency: "PLN"},
		},
	}
}

// TestSaleOrderChallenge checks that the challenge a sale is signed with is another one when any part
// of what the owner was shown changes: a signature sells exactly that (D-266, D-271).
func TestSaleOrderChallenge(t *testing.T) {
	t.Parallel()
	challenges := map[string][]byte{}
	for name, change := range map[string]func(s *identity.SaleOrder){
		"the base":           func(*identity.SaleOrder) {},
		"another percentage": func(s *identity.SaleOrder) { s.BelowPercent = "4" },
		"another fief":       func(s *identity.SaleOrder) { s.Holdings[0].Fief = "fief-2" },
		"another ISIN":       func(s *identity.SaleOrder) { s.Holdings[0].ISIN = "XSSIMU000003" },
		"another symbol":     func(s *identity.SaleOrder) { s.Holdings[0].Symbol = "TESTC" },
		"other units":        func(s *identity.SaleOrder) { s.Holdings[0].Units = "11" },
		"left unsold":        func(s *identity.SaleOrder) { s.Holdings[0].Pricing = "left" },
		"another price":      func(s *identity.SaleOrder) { s.Holdings[1].Price = "16" },
		"another currency":   func(s *identity.SaleOrder) { s.Holdings[1].Currency = "EUR" },
		"one holding less":   func(s *identity.SaleOrder) { s.Holdings = s.Holdings[:1] },
		"in another order":   func(s *identity.SaleOrder) { s.Holdings[0], s.Holdings[1] = s.Holdings[1], s.Holdings[0] },
		"another session":    func(s *identity.SaleOrder) { s.Session = "fedcba9876543210" },
		"another port":       func(s *identity.SaleOrder) { s.Origin = signingOrigin(t, "http://localhost:9090") },
		"another expiry":     func(s *identity.SaleOrder) { s.ExpiresAt = s.ExpiresAt.Add(time.Second) },
	} {
		s := saleOrder(t)
		change(&s)
		got, err := s.Challenge(signingNonce())
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		challenges[name] = got
	}
	s := saleOrder(t)
	again, err := s.Challenge(signingNonce())
	if err != nil || !bytes.Equal(again, challenges["the base"]) {
		t.Errorf("the same sale's challenge again = %x, %v; want %x", again, err, challenges["the base"])
	}
	if challenges["another nonce"], err = s.Challenge(bytes.Repeat([]byte{8}, identity.SigningNonceBytes)); err != nil {
		t.Errorf("another nonce: %v", err)
	}
	distinct(t, challenges)
}

// TestSaleOrderRefused checks that nothing incomplete gets a challenge.
func TestSaleOrderRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(s *identity.SaleOrder){
		"no session":                func(s *identity.SaleOrder) { s.Session = "" },
		"no origin":                 func(s *identity.SaleOrder) { s.Origin = identity.Origin{} },
		"no expiry":                 func(s *identity.SaleOrder) { s.ExpiresAt = time.Time{} },
		"no percentage":             func(s *identity.SaleOrder) { s.BelowPercent = "" },
		"no holding":                func(s *identity.SaleOrder) { s.Holdings = nil },
		"no fief":                   func(s *identity.SaleOrder) { s.Holdings[0].Fief = "" },
		"no ISIN":                   func(s *identity.SaleOrder) { s.Holdings[0].ISIN = "" },
		"no symbol":                 func(s *identity.SaleOrder) { s.Holdings[0].Symbol = "" },
		"no units":                  func(s *identity.SaleOrder) { s.Holdings[0].Units = "" },
		"no pricing":                func(s *identity.SaleOrder) { s.Holdings[0].Pricing = "" },
		"a price in no currency":    func(s *identity.SaleOrder) { s.Holdings[1].Currency = "" },
		"a currency alone":          func(s *identity.SaleOrder) { s.Holdings[1].Price = "" },
		"a symbol with a NUL":       func(s *identity.SaleOrder) { s.Holdings[0].Symbol = "TEST\x00" },
		"a symbol that isn't UTF-8": func(s *identity.SaleOrder) { s.Holdings[0].Symbol = "TEST\xff" },
	} {
		s := saleOrder(t)
		change(&s)
		if got, err := s.Challenge(signingNonce()); !errors.Is(err, identity.ErrInvalidSigning) {
			t.Errorf("%s: %x, %v; want %v", name, got, err, identity.ErrInvalidSigning)
		}
	}
	s := saleOrder(t)
	if _, err := s.Challenge(signingNonce()[1:]); err == nil {
		t.Error("a short nonce was taken")
	}
}
