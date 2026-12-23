package webauthn_test

import (
	"bytes"
	"cmp"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

const approvalOrigin = "https://dev.example.com"

// approvalRequest returns a synthetic request, changed by edit.
func approvalRequest(t *testing.T, edit func(*identity.ApprovalRequest)) *identity.ApprovalRequest {
	t.Helper()
	at := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	r, err := identity.NewApprovalRequest("00112233445566aa", &identity.ApprovalItem{
		Kind: "test.change", Subject: "subject-1",
		Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(`{"to":"b"}`)},
	}, at, at.Add(time.Hour))
	if err != nil {
		t.Fatalf("NewApprovalRequest: %v", err)
	}
	if edit != nil {
		edit(&r)
	}
	return &r
}

func approvalNonce() []byte { return bytes.Repeat([]byte{9}, identity.ApprovalNonceBytes) }

// signer is an owner with a passkey on approvalOrigin.
type signer struct {
	c      *webauthn.Ceremonies
	origin identity.Origin
	person identity.Person
	dev    *virtual.Authenticator
	keys   []identity.Passkey
}

func newSigner(t *testing.T) *signer {
	t.Helper()
	c, owner, origin := webauthn.New("OpenFief"), testOwner(t), testOrigin(t, approvalOrigin)
	dev, p := register(t, c, &owner, origin)
	return &signer{c: c, origin: origin, person: identity.OwnerPerson(&owner), dev: dev, keys: []identity.Passkey{p}}
}

// assertion returns the device's answer, in a browser on browserOrigin, to
// the options that sign r.
func (s *signer) assertion(t *testing.T, r *identity.ApprovalRequest, browserOrigin string) []byte {
	t.Helper()
	options, err := s.c.BeginApproval(s.origin, s.keys, r, approvalNonce())
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	cred, err := s.dev.Get(options, browserOrigin)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return cred
}

// TestApprovalOptions checks what the browser is asked: the request's
// challenge, from one of the owner's passkeys on the host, with the user
// verified.
func TestApprovalOptions(t *testing.T) {
	t.Parallel()
	s, r := newSigner(t), approvalRequest(t, nil)
	options, err := s.c.BeginApproval(s.origin, s.keys, r, approvalNonce())
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	var got struct {
		Challenge        string `json:"challenge"`
		RPID             string `json:"rpId"`
		UserVerification string `json:"userVerification"`
		Allow            []struct {
			ID string `json:"id"`
		} `json:"allowCredentials"`
	}
	if jsonErr := json.Unmarshal(options, &got); jsonErr != nil {
		t.Fatalf("options are not JSON: %v", jsonErr)
	}
	want, err := r.Challenge(approvalNonce())
	if err != nil {
		t.Fatalf("Challenge: %v", err)
	}
	if got.Challenge != b64(want) || got.RPID != "dev.example.com" || got.UserVerification != "required" {
		t.Errorf("options = %s", options)
	}
	if len(got.Allow) != 1 || got.Allow[0].ID != b64(s.dev.CredentialID()) {
		t.Errorf("allowed credentials = %v, want the owner's one", got.Allow)
	}
}

// TestBeginApprovalNeedsAPasskeyAndANonce checks what an approval can't begin
// without.
func TestBeginApprovalNeedsAPasskeyAndANonce(t *testing.T) {
	t.Parallel()
	s, r := newSigner(t), approvalRequest(t, nil)
	if _, err := s.c.BeginApproval(s.origin, nil, r, approvalNonce()); !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("BeginApproval without a passkey = %v, want %v", err, app.ErrCredentialRefused)
	}
	if _, err := s.c.BeginApproval(s.origin, s.keys, r, nil); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("BeginApproval without a nonce = %v, want %v", err, identity.ErrInvalidApproval)
	}
}

// TestFinishApprovalRefuses checks each assertion that must not approve a
// request, next to the one that does.
func TestFinishApprovalRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// signed changes the request the device signs, device the device, and
		// finish the keys and the person it is finished with.
		signed  func(*identity.ApprovalRequest)
		device  func(*virtual.Authenticator)
		finish  func(*signer)
		browser string
		ok      bool
	}{
		{name: "the owner's own", ok: true},
		{name: "another request's", signed: func(r *identity.ApprovalRequest) { r.ID = "00112233445566bb" }},
		{name: "another content's", signed: func(r *identity.ApprovalRequest) { r.Item.Content.Bytes = []byte(`{"to":"c"}`) }},
		{name: "another subject's", signed: func(r *identity.ApprovalRequest) { r.Item.Subject = "subject-2" }},
		{name: "another expiry's", signed: func(r *identity.ApprovalRequest) { r.ExpiresAt = r.ExpiresAt.Add(time.Hour) }},
		{name: "from another origin", browser: "https://evil.example.com"},
		{name: "from the host on another port", browser: "https://dev.example.com:8443"},
		{name: "for another host", device: func(d *virtual.Authenticator) { d.RPID = "localhost" }},
		{name: "without user verification", device: func(d *virtual.Authenticator) { d.Unverified = true }},
		{name: "in another site's frame", device: func(d *virtual.Authenticator) { d.CrossOrigin = true }},
		{name: "with other backup flags", device: func(d *virtual.Authenticator) { d.Synced = true }},
		{name: "of a passkey not listed", finish: func(s *signer) { s.keys = nil }},
		{name: "of another person", finish: func(s *signer) { s.person.Handle = bytes.Repeat([]byte{1}, identity.OwnerHandleBytes) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSigner(t)
			if tt.device != nil {
				tt.device(s.dev)
			}
			cred := s.assertion(t, approvalRequest(t, tt.signed), cmp.Or(tt.browser, approvalOrigin))
			if tt.finish != nil {
				tt.finish(s)
			}
			_, sig, err := s.c.FinishApproval(s.origin, &s.person, s.keys, approvalRequest(t, nil), approvalNonce(), cred)
			want := app.ErrCredentialRefused
			if tt.ok {
				want = nil
			}
			if !errors.Is(err, want) || (sig.Signature != nil) != tt.ok {
				t.Errorf("FinishApproval = %v with signature %x, want %v", err, sig.Signature, want)
			}
		})
	}
}

// TestFinishApprovalRefusesALoginsAssertion checks that signing in signs no
// approval.
func TestFinishApprovalRefusesALoginsAssertion(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	begun, err := s.c.BeginLogin(s.origin)
	if err != nil {
		t.Fatalf("BeginLogin: %v", err)
	}
	cred, err := s.dev.Get(begun.Options, approvalOrigin)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if _, _, err := s.c.FinishApproval(s.origin, &s.person, s.keys, approvalRequest(t, nil), approvalNonce(), cred); !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("FinishApproval with a login's assertion = %v, want %v", err, app.ErrCredentialRefused)
	}
	if _, _, err := s.c.FinishApproval(s.origin, &s.person, s.keys, approvalRequest(t, nil), approvalNonce(), []byte("{")); !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("FinishApproval with no assertion = %v, want %v", err, app.ErrCredentialRefused)
	}
}

// TestVerifyApprovalFromTheRecordAlone checks that the evidence kept verifies
// with nothing else at hand, and that a change to any of it, or to the
// request, is found.
func TestVerifyApprovalFromTheRecordAlone(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	s.dev.SignCount = 4
	got, sig, err := s.c.FinishApproval(s.origin, &s.person, s.keys, approvalRequest(t, nil), approvalNonce(), s.assertion(t, approvalRequest(t, nil), approvalOrigin))
	if err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	if got.SignCount != 5 || !bytes.Equal(got.CredentialID, s.dev.CredentialID()) {
		t.Errorf("assertion = %+v", got)
	}
	if err := webauthn.VerifyApproval(approvalRequest(t, nil), &sig); err != nil {
		t.Errorf("VerifyApproval of the record: %v", err)
	}
	flip := func(b []byte) []byte {
		out := bytes.Clone(b)
		out[len(out)-1] ^= 1
		return out
	}
	stranger := testOwner(t)
	_, other := register(t, s.c, &stranger, s.origin)
	edits := map[string]func(*identity.ApprovalRequest, *identity.ApprovalSignature){
		"content": func(r *identity.ApprovalRequest, _ *identity.ApprovalSignature) { r.Item.Content.Bytes = []byte("{}") },
		"kind":    func(r *identity.ApprovalRequest, _ *identity.ApprovalSignature) { r.Item.Kind = "test.other" },
		"expiry":  func(r *identity.ApprovalRequest, _ *identity.ApprovalSignature) { r.ExpiresAt = r.ExpiresAt.Add(1000) },
		"nonce":   func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) { s.Nonce = flip(s.Nonce) },
		"origin": func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) {
			s.Origin = testOrigin(t, "http://localhost:8080")
		},
		"public key": func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) { s.PublicKey = other.PublicKey },
		"authenticator data": func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) {
			s.AuthenticatorData = flip(s.AuthenticatorData)
		},
		"client data": func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) {
			s.ClientDataJSON = append(bytes.Clone(s.ClientDataJSON), ' ')
		},
		"signature":    func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) { s.Signature = flip(s.Signature) },
		"no signature": func(_ *identity.ApprovalRequest, s *identity.ApprovalSignature) { s.Signature = nil },
	}
	for name, edit := range edits {
		r, changed := approvalRequest(t, nil), sig
		edit(r, &changed)
		if err := s.c.VerifyApproval(r, &changed); !errors.Is(err, app.ErrCredentialRefused) {
			t.Errorf("VerifyApproval with another %s = %v, want %v", name, err, app.ErrCredentialRefused)
		}
	}
}

// TestStoredApprovalVerifiesWithoutThisLibrary checks the evidence as anyone
// with the record could, with the standard library's cryptography: the client
// data answers the challenge the request makes, on the origin kept, and the key
// kept signed it with the authenticator data.
func TestStoredApprovalVerifiesWithoutThisLibrary(t *testing.T) {
	t.Parallel()
	s, r := newSigner(t), approvalRequest(t, nil)
	_, sig, err := s.c.FinishApproval(s.origin, &s.person, s.keys, r, approvalNonce(), s.assertion(t, r, approvalOrigin))
	if err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	challenge, err := r.Challenge(sig.Nonce)
	if err != nil {
		t.Fatalf("Challenge: %v", err)
	}
	for _, want := range []string{`"type":"webauthn.get"`, `"challenge":"` + b64(challenge) + `"`, `"origin":"` + sig.Origin.String() + `"`} {
		if !bytes.Contains(sig.ClientDataJSON, []byte(want)) {
			t.Errorf("client data = %s, want %s in it", sig.ClientDataJSON, want)
		}
	}
	// An ES256 key in COSE: the two 32-byte coordinates follow the labels -2 and -3.
	x, y := coordinate(t, sig.PublicKey, 0x21), coordinate(t, sig.PublicKey, 0x22)
	key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), slices.Concat([]byte{4}, x, y))
	if err != nil {
		t.Fatalf("the public key: %v", err)
	}
	clientHash := sha256.Sum256(sig.ClientDataJSON)
	digest := sha256.Sum256(slices.Concat(sig.AuthenticatorData, clientHash[:]))
	if !ecdsa.VerifyASN1(key, digest[:], sig.Signature) {
		t.Error("the signature kept does not verify")
	}
	host := sha256.Sum256([]byte(sig.Origin.RPID()))
	// Then the flags: the user present and verified.
	if !bytes.HasPrefix(sig.AuthenticatorData, append(host[:], 0x05)) {
		t.Errorf("authenticator data = %x, want the host's hash, presence and verification", sig.AuthenticatorData)
	}
}

// coordinate returns the 32 bytes that follow label in the COSE key.
func coordinate(t *testing.T, key []byte, label byte) []byte {
	t.Helper()
	_, rest, found := bytes.Cut(key, []byte{label, 0x58, 32})
	if !found || len(rest) < 32 {
		t.Fatalf("no coordinate %x in %x", label, key)
	}
	return rest[:32]
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
