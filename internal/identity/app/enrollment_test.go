package app_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// newDevice returns a new virtual authenticator.
func newDevice(t *testing.T) *virtual.Authenticator {
	t.Helper()
	dev, err := virtual.New(nil)
	must(t, "virtual.New", err)
	return dev
}

// signed returns dev's assertion for st on originText, as a login proof.
func signed(t *testing.T, dev *virtual.Authenticator, st *app.Started, originText string) app.Proof {
	t.Helper()
	assertion, err := dev.Get(st.Options, originText)
	must(t, "Get", err)
	return app.Proof{CeremonyID: st.CeremonyID, Credential: assertion}
}

// toSign has dev create a passkey called name in the session of token, up to
// where one of the owner's has to sign it.
func (f *authFixture) toSign(t *testing.T, dev *virtual.Authenticator, token, name string) (app.EnrollmentToSign, error) {
	t.Helper()
	st, err := f.auth.BeginPasskeyEnrollment(t.Context(), local, token)
	if err != nil {
		return app.EnrollmentToSign{}, wrap(err)
	}
	cred, err := dev.Create(st.Options, local)
	must(t, "Create", err)
	pending, err := f.auth.SignPasskeyEnrollment(t.Context(), local, token, st.CeremonyID, cred, name)
	return pending, wrap(err)
}

// finishKey finishes an enrollment on localhost in the session of token.
func (f *authFixture) finishKey(t *testing.T, token string, p app.Proof) error {
	t.Helper()
	_, err := f.auth.FinishPasskeyEnrollment(t.Context(), local, token, p.CeremonyID, p.Credential)
	return wrap(err)
}

// addPasskey adds a new passkey in the session of token, signed by f.dev.
func (f *authFixture) addPasskey(t *testing.T, token string) (*virtual.Authenticator, identity.Passkey, error) {
	t.Helper()
	dev := newDevice(t)
	pending, err := f.toSign(t, dev, token, "")
	if err != nil {
		return nil, identity.Passkey{}, err
	}
	proof := signed(t, f.dev, &pending.Started, local)
	p, err := f.auth.FinishPasskeyEnrollment(t.Context(), local, token, proof.CeremonyID, proof.Credential)
	return dev, p, wrap(err)
}

// issue issues the link spec asks for in the session of token, signed by f.dev.
func (f *authFixture) issue(t *testing.T, token string, spec app.NewLink) (app.EnrollmentLink, error) {
	t.Helper()
	pending, err := f.auth.BeginEnrollmentLink(t.Context(), local, token, spec)
	if err != nil {
		return app.EnrollmentLink{}, wrap(err)
	}
	proof := signed(t, f.dev, &pending.Started, local)
	l, err := f.auth.FinishEnrollmentLink(t.Context(), local, token, proof.CeremonyID, proof.Credential)
	return l, wrap(err)
}

// wantUnchanged checks that the owner has only the first passkey, one link was
// ever issued (the one that enrolled it) and one passkey announced.
func (f *authFixture) wantUnchanged(t *testing.T, after string) {
	t.Helper()
	if k, c, a := len(f.store.passkeys), len(f.store.codes), len(f.store.added); k != 1 || c != 1 || a != 1 {
		t.Errorf("after %s: %d passkeys, %d links, %d announced; want 1 of each, the first", after, k, c, a)
	}
}

// TestFreshSessionAddsNoPasskey is the attack that led to D-183's signature:
// whoever holds a session that has just signed in, a compromised page or a
// thief of the cookie, makes a key in software and asks for it to be stored,
// with no tap of the owner's. The core refuses at the first step and at the
// last one, and stores nothing.
func TestFreshSessionAddsNoPasskey(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	_, _, err := f.register(t, local, app.RegistrationGrant{SessionToken: ns.Token})
	if !errors.Is(err, app.ErrSignatureRequired) {
		t.Errorf("a key made in software, added with a fresh session = %v, want %v", err, app.ErrSignatureRequired)
	}
	f.wantUnchanged(t, "the old way")
	// The new way, the software key signing for itself.
	software := newDevice(t)
	pending, err := f.toSign(t, software, ns.Token, "laptop")
	must(t, "SignPasskeyEnrollment", err)
	if err := f.finishKey(t, ns.Token, signed(t, software, &pending.Started, local)); !errors.Is(err, app.ErrSignatureRefused) {
		t.Errorf("a new key that signs for itself = %v, want %v", err, app.ErrSignatureRefused)
	}
	f.wantUnchanged(t, "a key that signed for itself")
	if _, err := f.login(t, software, local); !errors.Is(err, app.ErrAuthenticationFailed) {
		t.Errorf("a login with a key that was only kept aside = %v, want %v", err, app.ErrAuthenticationFailed)
	}
}

// TestRegistrationBegunBeforeTheSignature checks that a registration an older
// core began for a session, still waiting when the core is upgraded, adds
// nothing.
func TestRegistrationBegunBeforeTheSignature(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	st, err := f.auth.BeginPasskeyEnrollment(t.Context(), local, ns.Token)
	must(t, "BeginPasskeyEnrollment", err)
	c := f.store.ceremonies[st.CeremonyID]
	c.Kind = identity.CeremonyRegistration
	f.store.ceremonies[st.CeremonyID] = c
	cred, err := newDevice(t).Create(st.Options, local)
	must(t, "Create", err)
	if _, err := f.auth.FinishRegistration(t.Context(), local, st.CeremonyID, cred, ""); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("FinishRegistration = %v, want %v", err, app.ErrCeremony)
	}
	f.wantUnchanged(t, "a registration from before the upgrade")
}

// TestAddPasskeyWithASignature checks the way that works, long after the
// session signed in: the passkey is stored, announced and usable, it signed in
// no session, and the signature is no passkey check of the session.
func TestAddPasskeyWithASignature(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	f.clock.set(authStart().Add(time.Hour))
	dev := newDevice(t)
	pending, err := f.toSign(t, dev, ns.Token, "phone")
	must(t, "SignPasskeyEnrollment", err)
	if pending.Passkey.Name != "phone" || pending.Passkey.RPID != "localhost" {
		t.Errorf("to sign: %+v, want phone on localhost", pending.Passkey)
	}
	must(t, "FinishPasskeyEnrollment", f.finishKey(t, ns.Token, signed(t, f.dev, &pending.Started, local)))
	added := f.store.added[len(f.store.added)-1]
	want := identity.AddedPasskey{
		ID: added.ID, CredentialID: dev.CredentialID(), Name: "phone", Host: "localhost", Way: identity.WaySession, AddedAt: authStart().Add(time.Hour),
	}
	if diff := cmp.Diff(want, added); diff != "" {
		t.Errorf("announced (-want +got):\n%s", diff)
	}
	f.wantProtected(t, "after signing a passkey", ns.Token, app.ErrPasskeyCheckRequired)
	_, err = f.issue(t, ns.Token, app.NewLink{Target: devo})
	must(t, "issuing a link", err)
	f.wantProtected(t, "after signing a link", ns.Token, app.ErrPasskeyCheckRequired)
	if _, err := f.login(t, dev, local); err != nil {
		t.Errorf("a login with the new passkey: %v", err)
	}
}

// TestSignatureOfAnotherPasskey checks that the owner's signature for passkey A
// adds only A: not B, waiting in the same session, whichever of the ceremony or
// the assertion is swapped.
func TestSignatureOfAnotherPasskey(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	a, b := newDevice(t), newDevice(t)
	keyA, err := f.toSign(t, a, ns.Token, "mine")
	must(t, "signing A", err)
	keyB, err := f.toSign(t, b, ns.Token, "mine")
	must(t, "signing B", err)
	forA := signed(t, f.dev, &keyA.Started, local)
	if err := f.finishKey(t, ns.Token, app.Proof{CeremonyID: keyB.CeremonyID, Credential: forA.Credential}); !errors.Is(err, app.ErrSignatureRefused) {
		t.Errorf("A's signature used for B = %v, want %v", err, app.ErrSignatureRefused)
	}
	f.wantUnchanged(t, "A's signature used for B")
	must(t, "A's signature used for A", f.finishKey(t, ns.Token, forA))
	if got := f.store.passkeys[1]; got.ID() != keyA.Passkey.ID() {
		t.Errorf("stored %s, want A", got.ID())
	}
	if err := f.finishKey(t, ns.Token, forA); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("A's signature again = %v, want %v", err, app.ErrCeremony)
	}
	if _, err := f.toSign(t, a, ns.Token, "again"); !errors.Is(err, app.ErrRegistrationFailed) {
		t.Errorf("enrolling A again = %v, want %v", err, app.ErrRegistrationFailed)
	}
}

// signature is one of the two things the owner signs, for the tests both share.
type signature struct {
	name   string
	begin  func(t *testing.T, f *authFixture, token string) app.Started
	finish func(t *testing.T, f *authFixture, originText, token string, p app.Proof) error
}

func signatures() []signature {
	return []signature{
		{
			name: "a new passkey",
			begin: func(t *testing.T, f *authFixture, token string) app.Started {
				t.Helper()
				pending, err := f.toSign(t, newDevice(t), token, "phone")
				must(t, "SignPasskeyEnrollment", err)
				return pending.Started
			},
			finish: func(t *testing.T, f *authFixture, originText, token string, p app.Proof) error {
				t.Helper()
				_, err := f.auth.FinishPasskeyEnrollment(t.Context(), originText, token, p.CeremonyID, p.Credential)
				return wrap(err)
			},
		},
		{
			name: "a link",
			begin: func(t *testing.T, f *authFixture, token string) app.Started {
				t.Helper()
				pending, err := f.auth.BeginEnrollmentLink(t.Context(), local, token, app.NewLink{Target: devo})
				must(t, "BeginEnrollmentLink", err)
				return pending.Started
			},
			finish: func(t *testing.T, f *authFixture, originText, token string, p app.Proof) error {
				t.Helper()
				_, err := f.auth.FinishEnrollmentLink(t.Context(), originText, token, p.CeremonyID, p.Credential)
				return wrap(err)
			},
		},
	}
}

// signingRefusal is one way to misuse a signature: misuse gets the ceremony
// waiting in the session of ns and returns what finishing it does.
type signingRefusal struct {
	name   string
	misuse func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error
	want   error
}

func signingRefusals() []signingRefusal {
	return []signingRefusal{
		{"another session of the owner's", func(t *testing.T, f *authFixture, s *signature, st *app.Started, _ *app.NewSession) error {
			t.Helper()
			other, err := f.login(t, f.dev, local)
			must(t, "login", err)
			return s.finish(t, f, local, other.Token, signed(t, f.dev, st, local))
		}, app.ErrCeremony},
		{"another host", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			return s.finish(t, f, devo, ns.Token, signed(t, f.dev, st, devo))
		}, app.ErrInvalidSession},
		{"an assertion for another host", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			elsewhere := *f.dev
			elsewhere.RPID = "dev.example.com"
			return s.finish(t, f, local, ns.Token, signed(t, &elsewhere, st, local))
		}, app.ErrSignatureRefused},
		{"an assertion from another origin", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			return s.finish(t, f, local, ns.Token, signed(t, f.dev, st, devo))
		}, app.ErrSignatureRefused},
		{"no user verification", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			f.dev.Unverified = true
			return s.finish(t, f, local, ns.Token, signed(t, f.dev, st, local))
		}, app.ErrSignatureRefused},
		{"a page in another site's frame", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			f.dev.CrossOrigin = true
			return s.finish(t, f, local, ns.Token, signed(t, f.dev, st, local))
		}, app.ErrSignatureRefused},
		{"a passkey the core doesn't know", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			return s.finish(t, f, local, ns.Token, signed(t, newDevice(t), st, local))
		}, app.ErrSignatureRefused},
		{"too late", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			proof := signed(t, f.dev, st, local)
			f.clock.set(f.clock.now().Add(identity.CeremonyTTL))
			return s.finish(t, f, local, ns.Token, proof)
		}, app.ErrCeremony},
		{"a signature of a login", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			login := f.begunLogin(t, f.dev, local)
			return s.finish(t, f, local, ns.Token, app.Proof{CeremonyID: st.CeremonyID, Credential: login.Credential})
		}, app.ErrSignatureRefused},
		{"a login's ceremony", func(t *testing.T, f *authFixture, s *signature, _ *app.Started, ns *app.NewSession) error {
			t.Helper()
			return s.finish(t, f, local, ns.Token, f.begunLogin(t, f.dev, local))
		}, app.ErrCeremony},
		{"a passkey check's ceremony", func(t *testing.T, f *authFixture, s *signature, _ *app.Started, ns *app.NewSession) error {
			t.Helper()
			check, err := f.auth.BeginPasskeyCheck(t.Context(), local, ns.Token)
			must(t, "BeginPasskeyCheck", err)
			return s.finish(t, f, local, ns.Token, signed(t, f.dev, &check, local))
		}, app.ErrCeremony},
		{"a signature that failed once", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			if err := s.finish(t, f, local, ns.Token, signed(t, newDevice(t), st, local)); err == nil {
				t.Error("an unknown passkey's signature was accepted")
			}
			return s.finish(t, f, local, ns.Token, signed(t, f.dev, st, local))
		}, app.ErrCeremony},
		{"signed out meanwhile", func(t *testing.T, f *authFixture, s *signature, st *app.Started, ns *app.NewSession) error {
			t.Helper()
			proof := signed(t, f.dev, st, local)
			must(t, "Logout", f.auth.Logout(t.Context(), local, ns.Token))
			return s.finish(t, f, local, ns.Token, proof)
		}, identity.ErrSessionRevoked},
		{"a demo session", func(t *testing.T, f *authFixture, s *signature, st *app.Started, _ *app.NewSession) error {
			t.Helper()
			demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
			must(t, "demo login", err)
			return s.finish(t, f, local, demo.Token, signed(t, f.dev, st, local))
		}, app.ErrForbidden},
	}
}

// TestSignatureRefusals checks that nothing but the owner's own signature, on
// that host, in the session that asked and in time, adds a passkey or issues a
// link.
func TestSignatureRefusals(t *testing.T) {
	t.Parallel()
	for _, s := range signatures() {
		for _, r := range signingRefusals() {
			t.Run(s.name+"/"+r.name, func(t *testing.T) {
				t.Parallel()
				f := newAuthFixture(t, demoConfig{on: true, marked: true})
				_, ns := f.enroll(t)
				st := s.begin(t, f, ns.Token)
				if err := r.misuse(t, f, &s, &st, &ns); !errors.Is(err, r.want) {
					t.Errorf("finishing = %v, want %v", err, r.want)
				}
				f.wantUnchanged(t, r.name)
			})
		}
	}
}

// TestSignaturesDoNotStandInForEachOther checks that a signature of a link adds
// no passkey, one of a passkey issues no link, and neither signs in nor counts
// as a passkey check, by ceremony or by assertion.
func TestSignaturesDoNotStandInForEachOther(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	kinds := signatures()
	for i := range kinds {
		own, other := kinds[i], kinds[1-i]
		st := own.begin(t, f, ns.Token)
		if err := other.finish(t, f, local, ns.Token, signed(t, f.dev, &st, local)); !errors.Is(err, app.ErrCeremony) {
			t.Errorf("the ceremony of %s finished as %s = %v, want %v", own.name, other.name, err, app.ErrCeremony)
		}
		st, waiting := own.begin(t, f, ns.Token), other.begin(t, f, ns.Token)
		proof := signed(t, f.dev, &st, local)
		if err := other.finish(t, f, local, ns.Token, app.Proof{CeremonyID: waiting.CeremonyID, Credential: proof.Credential}); !errors.Is(err, app.ErrSignatureRefused) {
			t.Errorf("the signature of %s used for %s = %v, want %v", own.name, other.name, err, app.ErrSignatureRefused)
		}
		if _, err := f.auth.Login(t.Context(), f.auth.Passkey(), local, proof); !errors.Is(err, app.ErrCeremony) {
			t.Errorf("a login with the signature of %s = %v, want %v", own.name, err, app.ErrCeremony)
		}
		st = own.begin(t, f, ns.Token)
		proof = signed(t, f.dev, &st, local)
		if _, err := f.auth.FinishPasskeyCheck(t.Context(), local, ns.Token, proof.CeremonyID, proof.Credential); !errors.Is(err, app.ErrCeremony) {
			t.Errorf("a passkey check with the signature of %s = %v, want %v", own.name, err, app.ErrCeremony)
		}
	}
	f.wantUnchanged(t, "signatures of something else")
}

// TestRemovedPasskeySignsNothing checks that a passkey removed after the
// signature was asked for signs nothing, also when it is removed between the
// check of the signature and the change.
func TestRemovedPasskeySignsNothing(t *testing.T) {
	t.Parallel()
	for _, s := range signatures() {
		f := newAuthFixture(t, demoConfig{})
		first, _ := f.enroll(t)
		ns, err := f.login(t, first, local)
		must(t, "login", err)
		second, p, err := f.addPasskey(t, ns.Token)
		must(t, "adding a second passkey", err)
		st := s.begin(t, f, ns.Token)
		_, err = f.auth.RemovePasskey(t.Context(), local, ns.Token, p.ID())
		must(t, "RemovePasskey", err)
		if err := s.finish(t, f, local, ns.Token, signed(t, second, &st, local)); !errors.Is(err, app.ErrSignatureRefused) {
			t.Errorf("%s signed by a removed passkey = %v, want %v", s.name, err, app.ErrSignatureRefused)
		}
		st = s.begin(t, f, ns.Token)
		f.store.forgetOnUse = true
		if err := s.finish(t, f, local, ns.Token, signed(t, first, &st, local)); !errors.Is(err, app.ErrSignatureRefused) {
			t.Errorf("%s signed by a passkey removed meanwhile = %v, want %v", s.name, err, app.ErrSignatureRefused)
		}
		if k, c := len(f.store.passkeys), len(f.store.codes); k != 1 || c != 1 {
			t.Errorf("%s: %d passkeys and %d links, want the first of each", s.name, k, c)
		}
	}
}

// TestViewerSignsNothing checks that a viewer's passkey on the same host signs
// neither a passkey nor a link in the owner's session.
func TestViewerSignsNothing(t *testing.T) {
	t.Parallel()
	for _, s := range signatures() {
		f := newGrantFixture(t, demoConfig{})
		_, owner := f.enroll(t)
		dev, _ := f.enrollViewer(t, &owner)
		keys, codes := len(f.store.passkeys), len(f.store.codes)
		st := s.begin(t, f.authFixture, owner.Token)
		if strings.Contains(string(st.Options), rawID(dev)) {
			t.Errorf("%s: the options offer the viewer's passkey", s.name)
		}
		if err := s.finish(t, f.authFixture, local, owner.Token, signed(t, dev, &st, local)); !errors.Is(err, app.ErrSignatureRefused) {
			t.Errorf("%s signed by a viewer = %v, want %v", s.name, err, app.ErrSignatureRefused)
		}
		if k, c := len(f.store.passkeys), len(f.store.codes); k != keys || c != codes {
			t.Errorf("%s: %d passkeys and %d links after a viewer's signature, want %d and %d", s.name, k, c, keys, codes)
		}
	}
}

// rawID returns dev's credential ID as WebAuthn's JSON writes it.
func rawID(dev *virtual.Authenticator) string {
	p := identity.Passkey{CredentialID: dev.CredentialID()}
	return p.ID()
}

// TestNewKeySwappedForAnother checks the step a page controls most, the new
// passkey's creation: an answer to another ceremony's options is refused, and
// what waits for a signature in the core is what gets stored.
func TestNewKeySwappedForAnother(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	one, err := f.auth.BeginPasskeyEnrollment(t.Context(), local, ns.Token)
	must(t, "BeginPasskeyEnrollment", err)
	two, err := f.auth.BeginPasskeyEnrollment(t.Context(), local, ns.Token)
	must(t, "BeginPasskeyEnrollment", err)
	cred, err := newDevice(t).Create(one.Options, local)
	must(t, "Create", err)
	if _, err = f.auth.SignPasskeyEnrollment(t.Context(), local, ns.Token, two.CeremonyID, cred, ""); !errors.Is(err, app.ErrRegistrationFailed) {
		t.Errorf("a passkey created for another ceremony = %v, want %v", err, app.ErrRegistrationFailed)
	}
	other, err := f.login(t, f.dev, local)
	must(t, "login", err)
	if _, err := f.auth.SignPasskeyEnrollment(t.Context(), local, other.Token, one.CeremonyID, cred, ""); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("a passkey created in another session = %v, want %v", err, app.ErrCeremony)
	}
	f.wantUnchanged(t, "swapped creations")
}

// TestPendingRecordChanged checks that each part of what waits in the core for
// its signature is bound to it: changed there, the signature is refused.
func TestPendingRecordChanged(t *testing.T) {
	t.Parallel()
	changes := map[string]struct {
		viewer   bool
		old, new string
	}{
		"the host":       {false, `"origin":"https://dev.example.com"`, `"origin":"http://localhost:8080"`},
		"the expiry":     {false, `"expiresAt":"2026-10-28T10:15:00Z"`, `"expiresAt":"2026-10-29T09:00:00Z"`},
		"the kind":       {true, `"viewer":`, `"nobody":`},
		"the viewer":     {true, `"Alice"`, `"Mallory"`},
		"a grant":        {true, sleeveCore, "core-two"},
		"the code's ID":  {false, `"id":"`, `"id":"f`},
		"nothing at all": {},
	}
	for name, tt := range changes {
		f := newGrantFixture(t, demoConfig{})
		_, ns := f.enroll(t)
		spec := app.NewLink{Target: devo}
		if tt.viewer {
			spec.Viewer = &identity.ViewerInvite{Name: "Alice", Targets: []identity.GrantTarget{sleeve(sleeveCore)}}
		}
		pending, err := f.auth.BeginEnrollmentLink(t.Context(), local, ns.Token, spec)
		must(t, "BeginEnrollmentLink", err)
		c := f.store.ceremonies[pending.CeremonyID]
		if !strings.Contains(string(c.State), tt.old) || !json.Valid(c.State) {
			t.Fatalf("%s: the pending link %s holds no %s", name, c.State, tt.old)
		}
		c.State = []byte(strings.Replace(string(c.State), tt.old, tt.new, 1))
		f.store.ceremonies[pending.CeremonyID] = c
		proof := signed(t, f.dev, &pending.Started, local)
		_, err = f.auth.FinishEnrollmentLink(t.Context(), local, ns.Token, proof.CeremonyID, proof.Credential)
		want := app.ErrSignatureRefused
		if tt.old == "" {
			want = nil
		}
		if !errors.Is(err, want) {
			t.Errorf("a link signed, then changed in %s = %v, want %v", name, err, want)
		}
	}
}

// TestNoPasskeyOnTheHost checks that where the owner has no passkey to sign
// with, as after the last one there was removed, nothing can be asked for, and
// the error says what to do.
func TestNoPasskeyOnTheHost(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	f.store.passkeys[0].RPID = "dev.example.com"
	if _, err := f.auth.BeginPasskeyEnrollment(t.Context(), local, ns.Token); !errors.Is(err, app.ErrNoPasskeyHere) {
		t.Errorf("BeginPasskeyEnrollment = %v, want %v", err, app.ErrNoPasskeyHere)
	}
	if _, err := f.auth.BeginEnrollmentLink(t.Context(), local, ns.Token, app.NewLink{}); !errors.Is(err, app.ErrNoPasskeyHere) {
		t.Errorf("BeginEnrollmentLink = %v, want %v", err, app.ErrNoPasskeyHere)
	}
}

// TestEveryNewOwnerPasskeyIsAnnounced checks the record of each way a passkey of
// the owner's is added, and that a viewer's passkey makes none.
func TestEveryNewOwnerPasskeyIsAnnounced(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	_, _, err := f.addPasskey(t, ns.Token)
	must(t, "adding a passkey", err)
	l, err := f.issue(t, ns.Token, app.NewLink{Target: devo})
	must(t, "issuing a link", err)
	_, code, _ := strings.Cut(l.URL, "#code=")
	_, _, err = f.register(t, devo, app.RegistrationGrant{EnrollmentCode: code})
	must(t, "registering", err)
	f.enrollViewer(t, &ns)
	added, err := f.auth.AddedPasskeys(t.Context())
	must(t, "AddedPasskeys", err)
	got := make([]string, 0, len(added))
	for _, a := range added {
		got = append(got, fmt.Sprintf("%s on %s by %s", a.Name, a.Host, a.Way))
	}
	want := []string{"localhost on localhost by command-line", "localhost on localhost by session", "dev.example.com on dev.example.com by owner-link"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("announced (-want +got):\n%s", diff)
	}
}

// TestMayDismissAddedPasskey checks that the notice of a new passkey is the
// older passkey's to dismiss, and not the new one's.
func TestMayDismissAddedPasskey(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	f.clock.set(authStart().Add(time.Minute))
	dev, _, err := f.addPasskey(t, ns.Token)
	must(t, "adding a passkey", err)
	newer, err := f.login(t, dev, local)
	must(t, "login", err)
	id := f.store.added[1].ID
	for token, want := range map[string]bool{ns.Token: true, newer.Token: false} {
		if got, err := f.auth.MayDismissAddedPasskey(t.Context(), local, token, id); err != nil || got != want {
			t.Errorf("MayDismissAddedPasskey = %v, %v; want %v", got, err, want)
		}
	}
	if _, err := f.auth.MayDismissAddedPasskey(t.Context(), local, ns.Token, "ffffffffffffffff"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("an unknown record = %v, want %v", err, app.ErrNotFound)
	}
}
