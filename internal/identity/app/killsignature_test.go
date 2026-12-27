package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// killOfAgent is the kill the tests sign.
func killOfAgent() identity.KillScope {
	return identity.KillScope{Kind: identity.KillAgent, ID: "agent-1"}
}

// begunKill begins a kill in the session of token and has dev sign it. It returns the ceremony's ID
// and the signature.
func (f *authFixture) begunKill(t *testing.T, dev *virtual.Authenticator, token string, scope identity.KillScope) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	st, err := f.auth.BeginKill(t.Context(), local, token, scope)
	must(t, "BeginKill", err)
	credential, err = dev.Get(st.Options, local)
	must(t, "signing", err)
	return st.CeremonyID, credential
}

// TestASignedKillIsTheOneThatWasAsked signs a kill, whose evidence verifies again, and hands the
// signature in once more (D-275).
func TestASignedKillIsTheOneThatWasAsked(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, owner := f.enroll(t)
	id, cred := f.begunKill(t, dev, owner.Token, killOfAgent())
	got, err := f.auth.FinishKill(t.Context(), local, owner.Token, id, cred)
	must(t, "FinishKill", err)
	if got.Order.Scope != killOfAgent() || got.Order.Session != owner.Session.ID || got.Order.Origin.String() != local || got.Unstored != nil {
		t.Errorf("the kill is %+v", got.Order)
	}
	must(t, "verifying the evidence", webauthn.VerifyKill(&got.Order, &got.Signature))
	if f.store.passkeys[0].SignCount != 1 {
		t.Errorf("the passkey's use isn't stored: sign count %d", f.store.passkeys[0].SignCount)
	}
	if _, err := f.auth.FinishKill(t.Context(), local, owner.Token, id, cred); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("the same signature again: %v, want %v", err, app.ErrCeremony)
	}
}

// TestKillNotBegun checks who and what can't begin a kill.
func TestKillNotBegun(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, owner := f.enroll(t)
	for name, tt := range map[string]struct {
		origin, token string
		scope         identity.KillScope
		want          error
	}{
		"no session":        {local, "", killOfAgent(), app.ErrInvalidSession},
		"a foreign origin":  {"https://evil.example.org", owner.Token, killOfAgent(), app.ErrForbidden},
		"another host":      {devo, owner.Token, killOfAgent(), app.ErrInvalidSession},
		"no scope":          {local, owner.Token, identity.KillScope{}, app.ErrInvalidRequest},
		"an unnamed sleeve": {local, owner.Token, identity.KillScope{Kind: identity.KillSleeve}, app.ErrInvalidRequest},
	} {
		if _, err := f.auth.BeginKill(t.Context(), tt.origin, tt.token, tt.scope); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	if n := len(f.store.ceremonies); n != 0 {
		t.Errorf("%d ceremonies are kept, want none", n)
	}
	f.store.passkeys = nil
	if _, err := f.auth.BeginKill(t.Context(), local, owner.Token, killOfAgent()); !errors.Is(err, app.ErrNoPasskeyHere) {
		t.Errorf("without a passkey: %v, want %v", err, app.ErrNoPasskeyHere)
	}
}

// TestViewersAndDemoVisitorsKillNothing has each begin a kill.
func TestViewersAndDemoVisitorsKillNothing(t *testing.T) {
	t.Parallel()
	g := newGrantFixture(t, demoConfig{})
	_, owner := g.enroll(t)
	_, viewer := g.enrollViewer(t, &owner, identity.Household())
	if _, err := g.auth.BeginKill(t.Context(), local, viewer.Session.Token, killOfAgent()); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("a viewer: %v, want %v", err, app.ErrForbidden)
	}
	f := newAuthFixture(t, demoConfig{on: true, marked: true})
	demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
	must(t, "a demo session", err)
	if _, err := f.auth.BeginKill(t.Context(), local, demo.Token, killOfAgent()); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("a demo visitor: %v, want %v", err, app.ErrForbidden)
	}
}

// refusedKill is a way a signature of a kill isn't good: change happens once it is signed, and
// may hand in something else.
type refusedKill struct {
	change func(t *testing.T, f *authFixture, h *handedIn)
	want   error
}

// handedIn is what FinishKill or FinishRevocation is given.
type handedIn struct {
	origin, token, id string
	cred              []byte
}

func refusedKills() map[string]refusedKill {
	return map[string]refusedKill{
		"another kill's signature": {func(t *testing.T, f *authFixture, h *handedIn) {
			t.Helper()
			_, h.cred = f.begunKill(t, f.dev, h.token, identity.KillScope{Kind: identity.KillGlobal})
		}, app.ErrKillNotSigned},
		"a login's signature": {func(t *testing.T, f *authFixture, h *handedIn) {
			t.Helper()
			h.cred = f.begunLogin(t, f.dev, local).Credential
		}, app.ErrKillNotSigned},
		"no signature": {func(_ *testing.T, _ *authFixture, h *handedIn) { h.cred = nil }, app.ErrKillNotSigned},
		"another session": {func(t *testing.T, f *authFixture, h *handedIn) {
			t.Helper()
			ns, err := f.login(t, f.dev, local)
			must(t, "signing in again", err)
			h.token = ns.Token
		}, app.ErrCeremony},
		"another host":     {func(_ *testing.T, _ *authFixture, h *handedIn) { h.origin = devo }, app.ErrInvalidSession},
		"a foreign origin": {func(_ *testing.T, _ *authFixture, h *handedIn) { h.origin = "https://evil.example.org" }, app.ErrForbidden},
		"too late": {func(_ *testing.T, f *authFixture, _ *handedIn) {
			f.clock.set(f.clock.now().Add(identity.CeremonyTTL))
		}, app.ErrCeremony},
		"an unknown ceremony": {func(_ *testing.T, _ *authFixture, h *handedIn) { h.id = strings.Repeat("0", len(h.id)) }, app.ErrCeremony},
		"a login's ceremony": {func(t *testing.T, f *authFixture, h *handedIn) {
			t.Helper()
			p := f.begunLogin(t, f.dev, local)
			h.id, h.cred = p.CeremonyID, p.Credential
		}, app.ErrCeremony},
		"the passkey removed": {func(_ *testing.T, f *authFixture, _ *handedIn) { f.store.passkeys = nil }, app.ErrNoPasskeyHere},
		"the passkey removed while it is checked": {func(_ *testing.T, f *authFixture, _ *handedIn) {
			f.store.forgetOnUse = true
		}, app.ErrKillNotSigned},
		"signed out": {func(t *testing.T, f *authFixture, h *handedIn) {
			t.Helper()
			must(t, "signing out", f.auth.Logout(t.Context(), local, h.token))
		}, app.ErrInvalidSession},
	}
}

// TestKillNotSigned hands in what isn't the owner's signature of the kill now: nothing comes back
// that could kill.
func TestKillNotSigned(t *testing.T) {
	t.Parallel()
	for name, tt := range refusedKills() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newAuthFixture(t, demoConfig{})
			dev, owner := f.enroll(t)
			h := handedIn{origin: local, token: owner.Token}
			h.id, h.cred = f.begunKill(t, dev, owner.Token, killOfAgent())
			tt.change(t, f, &h)
			got, err := f.auth.FinishKill(t.Context(), h.origin, h.token, h.id, h.cred)
			if !errors.Is(err, tt.want) || got.Order != (identity.KillOrder{}) || got.Signature.Signature != nil {
				t.Errorf("FinishKill = %+v, %v; want %v", got.Order, err, tt.want)
			}
		})
	}
}

// TestAVerifiedKillGoesOnWithoutTheDatabase has the database fail as the passkey's use is stored:
// the signature is good, and says that its use isn't stored.
func TestAVerifiedKillGoesOnWithoutTheDatabase(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, owner := f.enroll(t)
	id, cred := f.begunKill(t, dev, owner.Token, killOfAgent())
	f.store.useFail = context.DeadlineExceeded
	got, err := f.auth.FinishKill(t.Context(), local, owner.Token, id, cred)
	must(t, "FinishKill", err)
	if !errors.Is(got.Unstored, context.DeadlineExceeded) || got.Order.Scope != killOfAgent() {
		t.Errorf("the kill is %+v, its use unstored by %v", got.Order.Scope, got.Unstored)
	}
	must(t, "verifying the evidence", webauthn.VerifyKill(&got.Order, &got.Signature))
}

// TestAKillsSignatureHasFiveMinutes checks when it comes too late, as told when it was begun.
func TestAKillsSignatureHasFiveMinutes(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	_, owner := f.enroll(t)
	st, err := f.auth.BeginKill(t.Context(), local, owner.Token, killOfAgent())
	must(t, "BeginKill", err)
	if want := authStart().Add(identity.CeremonyTTL); !st.ExpiresAt.Equal(want) || identity.CeremonyTTL > 5*time.Minute {
		t.Errorf("the kill can be signed until %s, want %s", st.ExpiresAt, want)
	}
}
