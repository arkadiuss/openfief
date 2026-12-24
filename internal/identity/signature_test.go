package identity_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// signingAt is when the synthetic signatures are asked for.
func signingAt() time.Time { return time.Date(2026, 10, 28, 10, 0, 0, 0, time.UTC) }

// signingNonce returns a synthetic nonce.
func signingNonce() []byte { return bytes.Repeat([]byte{7}, identity.SigningNonceBytes) }

// signingOrigin parses text.
func signingOrigin(t *testing.T, text string) identity.Origin {
	t.Helper()
	o, err := identity.ParseOrigin(text)
	if err != nil {
		t.Fatalf("ParseOrigin: %v", err)
	}
	return o
}

// newKey returns a synthetic new passkey on localhost.
func newKey() identity.Passkey {
	return identity.Passkey{
		CredentialID: []byte{1, 2, 3}, Name: "phone", RPID: "localhost", PublicKey: []byte{4, 5, 6}, UserVerified: true, CreatedAt: signingAt(),
	}
}

// distinct fails when two of the challenges are the same.
func distinct(t *testing.T, challenges map[string][]byte) {
	t.Helper()
	for a, x := range challenges {
		for b, y := range challenges {
			if a < b && bytes.Equal(x, y) {
				t.Errorf("the challenges for %s and %s are the same", a, b)
			}
		}
	}
}

// TestPasskeyEnrollmentChallenge checks that the challenge a new passkey is
// signed with is the same for the same enrollment and another one when any part
// of it changes.
func TestPasskeyEnrollmentChallenge(t *testing.T) {
	t.Parallel()
	base := identity.PasskeyEnrollment{
		Session: "0123456789abcdef", Origin: signingOrigin(t, "http://localhost:8080"), Passkey: newKey(), ExpiresAt: signingAt().Add(identity.CeremonyTTL),
	}
	first, err := base.Challenge(signingNonce())
	if err != nil {
		t.Fatalf("Challenge: %v", err)
	}
	if again, againErr := base.Challenge(signingNonce()); againErr != nil || !bytes.Equal(first, again) {
		t.Errorf("the same enrollment's challenge again = %x, %v; want %x", again, againErr, first)
	}
	challenges := map[string][]byte{"the base": first}
	for name, change := range map[string]func(e *identity.PasskeyEnrollment){
		"another session":       func(e *identity.PasskeyEnrollment) { e.Session = "fedcba9876543210" },
		"another port":          func(e *identity.PasskeyEnrollment) { e.Origin = signingOrigin(t, "http://localhost:9090") },
		"another credential ID": func(e *identity.PasskeyEnrollment) { e.Passkey.CredentialID = []byte{1, 2, 4} },
		"another public key":    func(e *identity.PasskeyEnrollment) { e.Passkey.PublicKey = []byte{4, 5, 7} },
		"a byte moved": func(e *identity.PasskeyEnrollment) {
			e.Passkey.CredentialID, e.Passkey.PublicKey = []byte{1, 2, 3, 4}, []byte{5, 6}
		},
		"another name":   func(e *identity.PasskeyEnrollment) { e.Passkey.Name = "tablet" },
		"another expiry": func(e *identity.PasskeyEnrollment) { e.ExpiresAt = e.ExpiresAt.Add(time.Second) },
		"another host": func(e *identity.PasskeyEnrollment) {
			e.Origin, e.Passkey.RPID = signingOrigin(t, "https://dev.example.com"), "dev.example.com"
		},
	} {
		e := base
		change(&e)
		if challenges[name], err = e.Challenge(signingNonce()); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if challenges["another nonce"], err = base.Challenge(bytes.Repeat([]byte{8}, identity.SigningNonceBytes)); err != nil {
		t.Errorf("another nonce: %v", err)
	}
	distinct(t, challenges)
}

// TestLinkIssueChallenge checks the same of a link: its kind, ID, host, expiry,
// and for a viewer the name and each grant.
func TestLinkIssueChallenge(t *testing.T) {
	t.Parallel()
	local := signingOrigin(t, "http://localhost:8080")
	base := identity.LinkIssue{
		Session: "0123456789abcdef", Origin: local, ExpiresAt: signingAt().Add(identity.CeremonyTTL),
		Code: identity.EnrollmentCode{ID: "00112233445566aa", Origin: local, CreatedAt: signingAt(), ExpiresAt: signingAt().Add(time.Hour)},
	}
	viewer := func(name string, targets ...identity.GrantTarget) func(l *identity.LinkIssue) {
		return func(l *identity.LinkIssue) { l.Code.Viewer = &identity.ViewerInvite{Name: name, Targets: targets} }
	}
	core, bonds := identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: "core"}, identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: "bonds"}
	challenges := map[string][]byte{}
	for name, change := range map[string]func(l *identity.LinkIssue){
		"the base":         func(*identity.LinkIssue) {},
		"another session":  func(l *identity.LinkIssue) { l.Session = "fedcba9876543210" },
		"another origin":   func(l *identity.LinkIssue) { l.Origin = signingOrigin(t, "https://dev.example.com") },
		"another ID":       func(l *identity.LinkIssue) { l.Code.ID = "00112233445566ab" },
		"another host":     func(l *identity.LinkIssue) { l.Code.Origin = signingOrigin(t, "https://dev.example.com") },
		"another lifetime": func(l *identity.LinkIssue) { l.Code.ExpiresAt = signingAt().Add(24 * time.Hour) },
		"another expiry":   func(l *identity.LinkIssue) { l.ExpiresAt = l.ExpiresAt.Add(time.Second) },
		"a viewer":         viewer("Alice"),
		"another viewer":   viewer("Bob"),
		"a grant":          viewer("Alice", core),
		"another grant":    viewer("Alice", bonds),
		"two grants":       viewer("Alice", core, bonds),
		"the household":    viewer("Alice", identity.Household()),
	} {
		l := base
		change(&l)
		var err error
		if challenges[name], err = l.Challenge(signingNonce()); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	distinct(t, challenges)
}

// TestInvalidSigning checks that nothing incomplete gets a challenge.
func TestInvalidSigning(t *testing.T) {
	t.Parallel()
	local := signingOrigin(t, "http://localhost:8080")
	key := newKey()
	elsewhere := newKey()
	elsewhere.RPID = "dev.example.com"
	at := signingAt()
	code := identity.EnrollmentCode{ID: "00112233445566aa", Origin: local, CreatedAt: at, ExpiresAt: at}
	nameless := code
	nameless.Viewer = &identity.ViewerInvite{}
	for name, challenge := range map[string]func() ([]byte, error){
		"no session": func() ([]byte, error) {
			return (&identity.PasskeyEnrollment{Origin: local, Passkey: key, ExpiresAt: at}).Challenge(signingNonce())
		},
		"no passkey": func() ([]byte, error) {
			return (&identity.PasskeyEnrollment{Session: "s", Origin: local, ExpiresAt: at}).Challenge(signingNonce())
		},
		"a passkey of another host": func() ([]byte, error) {
			return (&identity.PasskeyEnrollment{Session: "s", Origin: local, Passkey: elsewhere, ExpiresAt: at}).Challenge(signingNonce())
		},
		"a short nonce": func() ([]byte, error) {
			return (&identity.PasskeyEnrollment{Session: "s", Origin: local, Passkey: key, ExpiresAt: at}).Challenge([]byte{1})
		},
		"no code": func() ([]byte, error) {
			return (&identity.LinkIssue{Session: "s", Origin: local, ExpiresAt: at}).Challenge(signingNonce())
		},
		"a viewer without a name": func() ([]byte, error) {
			return (&identity.LinkIssue{Session: "s", Origin: local, Code: nameless, ExpiresAt: at}).Challenge(signingNonce())
		},
	} {
		if c, err := challenge(); !errors.Is(err, identity.ErrInvalidSigning) || c != nil {
			t.Errorf("%s = %x, %v; want %v", name, c, err, identity.ErrInvalidSigning)
		}
	}
}

// TestAddedPasskeyDismissableBy checks who may dismiss the notice of a new
// passkey: one the owner had before, or, without such, any but the new one,
// unless it is the only one.
func TestAddedPasskeyDismissableBy(t *testing.T) {
	t.Parallel()
	key := func(id byte, minutes int) identity.Passkey {
		k := newKey()
		k.CredentialID, k.CreatedAt = []byte{id}, signingAt().Add(time.Duration(minutes)*time.Minute)
		return k
	}
	old, added, later := key(1, 0), key(2, 10), key(3, 20)
	notice, err := identity.NewAddedPasskey("0123456789abcdef", &added, identity.WaySession)
	if err != nil {
		t.Fatalf("NewAddedPasskey: %v", err)
	}
	all := []identity.Passkey{old, added, later}
	tests := []struct {
		name string
		by   []byte
		keys []identity.Passkey
		want bool
	}{
		{"an older passkey", old.CredentialID, all, true},
		{"the new one", added.CredentialID, all, false},
		{"one added after it, while an older one exists", later.CredentialID, all, false},
		{"an older one, the new one removed", old.CredentialID, []identity.Passkey{old, later}, true},
		{"the new one, with only a later one besides", added.CredentialID, []identity.Passkey{added, later}, false},
		{"a later one, with no older one", later.CredentialID, []identity.Passkey{added, later}, true},
		{"the only passkey", added.CredentialID, []identity.Passkey{added}, true},
		{"a passkey removed since", old.CredentialID, []identity.Passkey{added}, false},
		{"no passkey", nil, all, false},
	}
	for _, tt := range tests {
		if got := notice.DismissableBy(tt.by, tt.keys); got != tt.want {
			t.Errorf("%s: DismissableBy = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestAddedPasskeyWays checks how each issuer's link names the way, and that a
// record needs an ID, a way and a passkey.
func TestAddedPasskeyWays(t *testing.T) {
	t.Parallel()
	for issuer, want := range map[identity.ActorKind]identity.PasskeyWay{
		identity.ActorAdmin: identity.WayCommandLine, identity.ActorSystem: identity.WayCommandLine, identity.ActorOwner: identity.WayOwnerLink, "": identity.WayLink,
	} {
		c := identity.EnrollmentCode{IssuedBy: issuer}
		if got := c.Way(); got != want {
			t.Errorf("Way of a link by %q = %q, want %q", issuer, got, want)
		}
	}
	key, none := newKey(), identity.Passkey{}
	id := "0123456789abcdef"
	for _, record := range []func() (identity.AddedPasskey, error){
		func() (identity.AddedPasskey, error) { return identity.NewAddedPasskey("", &key, identity.WaySession) },
		func() (identity.AddedPasskey, error) { return identity.NewAddedPasskey(id, &key, "magic") },
		func() (identity.AddedPasskey, error) { return identity.NewAddedPasskey(id, &none, identity.WaySession) },
	} {
		if a, err := record(); !errors.Is(err, identity.ErrInvalidAddedPasskey) {
			t.Errorf("NewAddedPasskey = %+v, %v; want %v", a, err, identity.ErrInvalidAddedPasskey)
		}
	}
	if a, err := identity.NewAddedPasskey(id, &key, identity.WaySession); err != nil || !slices.Equal(a.CredentialID, key.CredentialID) || a.Host != "localhost" {
		t.Errorf("NewAddedPasskey = %+v, %v", a, err)
	}
}
