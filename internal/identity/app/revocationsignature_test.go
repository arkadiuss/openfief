package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// begunRevocation is begunKill for the revoking of fief.
func (f *authFixture) begunRevocation(t *testing.T, dev *virtual.Authenticator, token, fief string) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	st, err := f.auth.BeginRevocation(t.Context(), local, token, fief)
	must(t, "BeginRevocation", err)
	credential, err = dev.Get(st.Options, local)
	must(t, "signing", err)
	return st.CeremonyID, credential
}

// TestASignedRevocationIsTheOneThatWasAsked signs the revoking of a fief, whose evidence verifies
// again, and hands the signature in once more (D-239).
func TestASignedRevocationIsTheOneThatWasAsked(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, owner := f.enroll(t)
	id, cred := f.begunRevocation(t, dev, owner.Token, "fief-1")
	got, err := f.auth.FinishRevocation(t.Context(), local, owner.Token, id, cred)
	must(t, "FinishRevocation", err)
	if got.Order.Fief != "fief-1" || got.Order.Session != owner.Session.ID || got.Order.Origin.String() != local {
		t.Errorf("the revocation is %+v", got.Order)
	}
	must(t, "verifying the evidence", webauthn.VerifyRevocation(&got.Order, &got.Signature))
	if f.store.passkeys[0].SignCount != 1 {
		t.Errorf("the passkey's use isn't stored: sign count %d", f.store.passkeys[0].SignCount)
	}
	if _, err := f.auth.FinishRevocation(t.Context(), local, owner.Token, id, cred); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("the same signature again: %v, want %v", err, app.ErrCeremony)
	}
}

// TestRevocationNotBegun checks who and what can't begin one.
func TestRevocationNotBegun(t *testing.T) {
	t.Parallel()
	g := newGrantFixture(t, demoConfig{})
	_, owner := g.enroll(t)
	_, viewer := g.enrollViewer(t, &owner, identity.Household())
	for name, tt := range map[string]struct {
		origin, token, fief string
		want                error
	}{
		"no session":       {local, "", "fief-1", app.ErrInvalidSession},
		"a viewer":         {local, viewer.Session.Token, "fief-1", app.ErrForbidden},
		"a foreign origin": {"https://evil.example.org", owner.Token, "fief-1", app.ErrForbidden},
		"no fief":          {local, owner.Token, "", app.ErrInvalidRequest},
		"a NUL":            {local, owner.Token, "fief\x00", app.ErrInvalidRequest},
	} {
		if _, err := g.auth.BeginRevocation(t.Context(), tt.origin, tt.token, tt.fief); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	f := newAuthFixture(t, demoConfig{on: true, marked: true})
	demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
	must(t, "a demo session", err)
	if _, err := f.auth.BeginRevocation(t.Context(), local, demo.Token, "fief-1"); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("a demo visitor: %v, want %v", err, app.ErrForbidden)
	}
}

// TestRevocationNotSigned hands in what isn't the owner's signature of the revocation now: nothing
// comes back that could revoke. A kill's signature, or a kill's ceremony, revokes nothing, and one
// for a fief doesn't revoke another.
func TestRevocationNotSigned(t *testing.T) {
	t.Parallel()
	ways := refusedKills()
	for name, way := range ways {
		if errors.Is(way.want, app.ErrKillNotSigned) {
			ways[name] = refusedKill{way.change, app.ErrRevocationNotSigned}
		}
	}
	ways["another fief's signature"] = refusedKill{func(t *testing.T, f *authFixture, h *handedIn) {
		t.Helper()
		_, h.cred = f.begunRevocation(t, f.dev, h.token, "fief-2")
	}, app.ErrRevocationNotSigned}
	ways["a kill's ceremony"] = refusedKill{func(t *testing.T, f *authFixture, h *handedIn) {
		t.Helper()
		h.id, h.cred = f.begunKill(t, f.dev, h.token, killOfAgent())
	}, app.ErrCeremony}
	ways["a database that fails"] = refusedKill{func(_ *testing.T, f *authFixture, _ *handedIn) {
		f.store.useFail = context.DeadlineExceeded
	}, context.DeadlineExceeded}
	for name, tt := range ways {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newAuthFixture(t, demoConfig{})
			dev, owner := f.enroll(t)
			h := handedIn{origin: local, token: owner.Token}
			h.id, h.cred = f.begunRevocation(t, dev, owner.Token, "fief-1")
			tt.change(t, f, &h)
			got, err := f.auth.FinishRevocation(t.Context(), h.origin, h.token, h.id, h.cred)
			if !errors.Is(err, tt.want) || got.Order != (identity.RevocationOrder{}) || got.Signature.Signature != nil {
				t.Errorf("FinishRevocation = %+v, %v; want %v", got.Order, err, tt.want)
			}
		})
	}
}
