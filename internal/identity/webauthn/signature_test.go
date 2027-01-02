package webauthn_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestNoSignatureStandsInForAnother checks each thing the owner signs, an
// approval, a new passkey, a link and a kill, against the signature of each other one,
// all with the same nonce and session, by the same passkey on the same host: a
// signature is good for its own thing alone, through the check of approvals and
// through the check of enrollments.
func TestNoSignatureStandsInForAnother(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	challenges := s.challenges(t)
	for signed, challenge := range challenges {
		options, err := s.c.BeginSignature(s.origin, s.keys, challenge)
		if err != nil {
			t.Fatalf("BeginSignature: %v", err)
		}
		cred, err := s.dev.Get(options, approvalOrigin)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		for wanted, other := range challenges {
			_, finishErr := s.c.FinishSignature(s.origin, &s.person, s.keys, other, cred)
			wantOwnOnly(t, "the signature of "+signed+" taken for "+wanted, finishErr, signed == wanted)
		}
		_, _, err = s.c.FinishApproval(s.origin, &s.person, s.keys, approvalRequest(t, nil), approvalNonce(), cred)
		wantOwnOnly(t, "the signature of "+signed+" given for an approval", err, signed == "an approval")
		order := s.killOrder()
		_, _, err = s.c.FinishKill(s.origin, &s.person, s.keys, &order, approvalNonce(), cred)
		wantOwnOnly(t, "the signature of "+signed+" given for a kill", err, signed == "a kill")
	}
}

func wantOwnOnly(t *testing.T, what string, err error, own bool) {
	t.Helper()
	if own && err != nil {
		t.Errorf("%s: %v", what, err)
	}
	if !own && !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("%s = %v, want %v", what, err, app.ErrCredentialRefused)
	}
}

// challenges returns the challenge of each thing the owner signs, all with
// approvalNonce.
func (s *signer) challenges(t *testing.T) map[string][]byte {
	t.Helper()
	const session = identity.SessionID("00112233445566aa")
	at := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	key := s.keys[0]
	key.Name = "phone"
	key.CredentialID = slices.Concat(key.CredentialID, []byte("new"))
	enrollment := identity.PasskeyEnrollment{Session: session, Origin: s.origin, Passkey: key, ExpiresAt: at}
	link := identity.LinkIssue{Session: session, Origin: s.origin, ExpiresAt: at, Code: identity.EnrollmentCode{ID: "00112233445566aa", Origin: s.origin, ExpiresAt: at}}
	kill := s.killOrder()
	out := map[string][]byte{}
	for name, challenge := range map[string]func([]byte) ([]byte, error){
		"an approval": approvalRequest(t, nil).Challenge, "a new passkey": enrollment.Challenge, "a link": link.Challenge, "a kill": kill.Challenge,
	} {
		c, err := challenge(approvalNonce())
		if err != nil {
			t.Fatalf("the challenge of %s: %v", name, err)
		}
		out[name] = c
	}
	return out
}

// TestASignatureTakesTheUserThere signs with an authenticator that verified the user
// and doesn't say they were there: nothing the owner signs takes that.
func TestASignatureTakesTheUserThere(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	s.dev.Absent = true
	options, err := s.c.BeginSignature(s.origin, s.keys, approvalNonce())
	if err != nil {
		t.Fatalf("BeginSignature: %v", err)
	}
	cred, err := s.dev.Get(options, approvalOrigin)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_, err = s.c.FinishSignature(s.origin, &s.person, s.keys, approvalNonce(), cred)
	wantOwnOnly(t, "a signature without the user there", err, false)
}
