package app_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// secretPart is a part of a signature that must not be shown.
const secretPart = "part-of-a-signature"

func signedKill() *app.SignedKill {
	part := app.Unlogged(secretPart)
	return &app.SignedKill{Scope: app.Scope{Agent: "agent-1"}, Signature: app.OwnerSignature{
		Session: "0123456789abcdef", Origin: "https://fief.example.org", ExpiresAt: time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC),
		Nonce: part, CredentialID: part, PublicKey: part, AuthenticatorData: part, ClientDataJSON: part, Assertion: part,
	}}
}

// TestAKillWithoutAWholeSignatureIsUnsigned leaves out each part (D-275).
func TestAKillWithoutAWholeSignatureIsUnsigned(t *testing.T) {
	t.Parallel()
	if err := signedKill().Check(); err != nil {
		t.Errorf("a signed one: %v", err)
	}
	var none *app.SignedKill
	if err := none.Check(); !errors.Is(err, app.ErrKillUnsigned) {
		t.Errorf("none: %v", err)
	}
	for name, change := range map[string]func(*app.OwnerSignature){
		"nothing":            func(s *app.OwnerSignature) { *s = app.OwnerSignature{} },
		"session":            func(s *app.OwnerSignature) { s.Session = "" },
		"origin":             func(s *app.OwnerSignature) { s.Origin = "" },
		"expiry":             func(s *app.OwnerSignature) { s.ExpiresAt = time.Time{} },
		"nonce":              func(s *app.OwnerSignature) { s.Nonce = nil },
		"credential ID":      func(s *app.OwnerSignature) { s.CredentialID = nil },
		"public key":         func(s *app.OwnerSignature) { s.PublicKey = nil },
		"authenticator data": func(s *app.OwnerSignature) { s.AuthenticatorData = nil },
		"client data":        func(s *app.OwnerSignature) { s.ClientDataJSON = nil },
		"signature":          func(s *app.OwnerSignature) { s.Assertion = nil },
	} {
		k := signedKill()
		change(&k.Signature)
		if err := k.Check(); !errors.Is(err, app.ErrKillUnsigned) {
			t.Errorf("without its %s: %v, want %v", name, err, app.ErrKillUnsigned)
		}
	}
	k := signedKill()
	k.Scope.Sleeve = "sleeve-1"
	if err := k.Check(); !errors.Is(err, app.ErrInvalidScope) {
		t.Errorf("two scopes: %v, want %v", err, app.ErrInvalidScope)
	}
}

// TestNoLogShowsASignature prints a signed kill in each way a log line might.
func TestNoLogShowsASignature(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	k := signedKill()
	slog.New(slog.NewTextHandler(&log, nil)).Info("kill", "kill", k, "nonce", k.Signature.Nonce, "value", *k)
	slog.New(slog.NewJSONHandler(&log, nil)).Info("kill", "kill", k, "nonce", k.Signature.Nonce, "value", *k)
	text, err := json.Marshal(map[string]any{"kill": k, "nonce": k.Signature.Nonce})
	if err != nil {
		t.Fatal(err)
	}
	log.Write(text)
	fmt.Fprintf(&log, "%v %+v %#v %s %q %x", *k, *k, *k, k.Signature.Nonce, k.Signature.Nonce, k.Signature.Nonce)
	hidden := fmt.Sprintf("%x", secretPart)
	if out := log.String(); strings.Contains(out, secretPart) || strings.Contains(out, hidden) || strings.Contains(out, "112 97 114") {
		t.Errorf("a signature's part is shown: %s", out)
	}
}
