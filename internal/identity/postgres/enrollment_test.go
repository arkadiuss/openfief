package postgres_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// sign returns the first passkey's assertion for st.
func (a *authed) sign(t *testing.T, st *app.Started) app.Proof {
	t.Helper()
	assertion, err := a.dev.Get(st.Options, localUI)
	must(t, "Get", err)
	return app.Proof{CeremonyID: st.CeremonyID, Credential: assertion}
}

// signedPasskey creates a passkey called name in the owner session and returns
// the first passkey's signature of it.
func (a *authed) signedPasskey(t *testing.T, name string) app.Proof {
	t.Helper()
	dev, err := virtual.New(nil)
	must(t, "virtual.New", err)
	return a.signedPasskeyOn(t, dev, name)
}

// signedPasskeyOn is signedPasskey with the device that creates it.
func (a *authed) signedPasskeyOn(t *testing.T, dev *virtual.Authenticator, name string) app.Proof {
	t.Helper()
	st, err := a.auth.BeginPasskeyEnrollment(t.Context(), localUI, a.session)
	must(t, "BeginPasskeyEnrollment", err)
	cred, err := dev.Create(st.Options, localUI)
	must(t, "Create", err)
	pending, err := a.auth.SignPasskeyEnrollment(t.Context(), localUI, a.session, st.CeremonyID, cred, name)
	must(t, "SignPasskeyEnrollment", err)
	return a.sign(t, &pending.Started)
}

// addPasskey adds a passkey called name in the owner session.
func (a *authed) addPasskey(t *testing.T, name string) identity.Passkey {
	t.Helper()
	proof := a.signedPasskey(t, name)
	p, err := a.auth.FinishPasskeyEnrollment(t.Context(), localUI, a.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishPasskeyEnrollment", err)
	return p
}

// signedLink returns the first passkey's signature of the link spec asks for.
func (a *authed) signedLink(t *testing.T, spec app.NewLink) app.Proof {
	t.Helper()
	pending, err := a.auth.BeginEnrollmentLink(t.Context(), localUI, a.session, spec)
	must(t, "BeginEnrollmentLink", err)
	return a.sign(t, &pending.Started)
}

// TestSignedPasskeyIsStored checks that a passkey that waits for its signature
// comes out of the database as it went in, so the signature verifies, and that
// it is announced as added in a session.
func TestSignedPasskeyIsStored(t *testing.T) {
	t.Parallel()
	a := newAuthed(t)
	store := postgres.New(a.pool)
	p := a.addPasskey(t, "phone")
	added, err := store.AddedPasskeys(t.Context())
	must(t, "AddedPasskeys", err)
	// Both were added in the same second, so their order is by ID.
	i := slices.IndexFunc(added, func(r identity.AddedPasskey) bool { return r.Way == identity.WaySession })
	if len(added) != 2 || i < 0 || added[1-i].Way != identity.WayCommandLine {
		t.Fatalf("announced = %+v, want the command line's passkey and the new one", added)
	}
	want, err := identity.NewAddedPasskey(added[i].ID, &p, identity.WaySession)
	must(t, "NewAddedPasskey", err)
	if diff := cmp.Diff(want, added[i]); diff != "" {
		t.Errorf("announced (-want +got):\n%s", diff)
	}
}

// TestSignedLinkIsStored checks that a viewer's link that waits for its
// signature comes out of the database as it went in, that it is kept with who
// issued it, and that the signature works once.
func TestSignedLinkIsStored(t *testing.T) {
	t.Parallel()
	a := newAuthed(t)
	store := postgres.New(a.pool)
	proof := a.signedLink(t, app.NewLink{Viewer: &identity.ViewerInvite{Name: "Alice"}, TTL: 20 * time.Minute})
	l, err := a.auth.FinishEnrollmentLink(t.Context(), localUI, a.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishEnrollmentLink", err)
	_, text, _ := strings.Cut(l.URL, "#code=")
	id, _, err := identity.ParseEnrollmentCode(text)
	must(t, "ParseEnrollmentCode", err)
	code, _, err := store.EnrollmentCode(t.Context(), id)
	must(t, "EnrollmentCode", err)
	if code.IssuedBy != identity.ActorOwner || code.Viewer == nil || code.Viewer.Name != "Alice" || l.ViewerName != "Alice" || !code.ExpiresAt.Equal(l.ExpiresAt) {
		t.Errorf("stored code = %+v, want Alice's by the owner", code)
	}
	if _, err := a.auth.FinishEnrollmentLink(t.Context(), localUI, a.session, proof.CeremonyID, proof.Credential); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("the same signature again = %v, want %v", err, app.ErrCeremony)
	}
}

// TestPasskeyEnrollmentFailsClosed checks that a passkey, its announcement and
// its audit entry are stored together or not at all.
func TestPasskeyEnrollmentFailsClosed(t *testing.T) {
	t.Parallel()
	a := newAuthed(t)
	proof := a.signedPasskey(t, "phone")
	keys, added := a.count(t, "passkeys"), a.count(t, "added_passkeys")
	if _, err := a.down.FinishPasskeyEnrollment(t.Context(), localUI, a.session, proof.CeremonyID, proof.Credential); !errors.Is(err, errTest) {
		t.Errorf("FinishPasskeyEnrollment = %v, want %v", err, errTest)
	}
	if k, n := a.count(t, "passkeys"), a.count(t, "added_passkeys"); k != keys || n != added {
		t.Errorf("%d passkeys and %d announced after the failed change, want %d and %d", k, n, keys, added)
	}
}

// TestSigningCeremonyNeedsASession checks the database's own rule: a ceremony
// that signs belongs to a session.
func TestSigningCeremonyNeedsASession(t *testing.T) {
	t.Parallel()
	store := postgres.New(newPool(t))
	for _, kind := range []identity.CeremonyKind{identity.CeremonyPasskeyEnrollment, identity.CeremonyPasskeySignature, identity.CeremonyLinkSignature} {
		c := identity.NewCeremony(strings.Repeat("c", 32), kind, localOrigin(t), []byte(`{}`), issuedAt())
		if err := store.SaveCeremony(t.Context(), &c); err == nil {
			t.Errorf("a %s ceremony without a session was stored", kind)
		}
	}
}
