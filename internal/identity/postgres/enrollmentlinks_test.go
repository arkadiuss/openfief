package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// secondKey adds a passkey called phone in w's session and returns it with its
// device.
func (w *approvalWorld) secondKey(t *testing.T) (*virtual.Authenticator, identity.Passkey) {
	t.Helper()
	dev := newVirtual(t)
	proof := w.owner().signedPasskeyOn(t, dev, "phone")
	p, err := w.auth.FinishPasskeyEnrollment(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishPasskeyEnrollment", err)
	return dev, p
}

// pending returns the codes that can still be used.
func (w *approvalWorld) pending(t *testing.T) []identity.EnrollmentCode {
	t.Helper()
	codes, err := w.store.PendingCodes(t.Context(), w.clock())
	must(t, "PendingCodes", err)
	return codes
}

// shutOuts are the two ways the owner shuts a passkey's holder out: each returns
// once everything that passkey and its sessions could do is over.
func shutOuts(w *approvalWorld, p *identity.Passkey) map[string]func(ctx context.Context) error {
	return map[string]func(ctx context.Context) error{
		"removing the passkey": func(ctx context.Context) error {
			_, err := w.auth.RemovePasskey(ctx, localUI, w.session, p.ID())
			return wrap(err)
		},
		"signing out everywhere": func(ctx context.Context) error {
			_, err := w.auth.SignOutEverywhere(ctx, localUI, w.session, false)
			return wrap(err)
		},
	}
}

// TestLinkIssuedAsItsPasskeyGoes has a link issued with the second passkey at the
// moment the owner shuts it out: the link's transaction is about to commit, so
// the owner's waits for it, and then finds the link and cancels it.
func TestLinkIssuedAsItsPasskeyGoes(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"removing the passkey", "signing out everywhere"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			dev, p := w.secondKey(t)
			by := w.owner()
			by.dev = dev
			proof := by.signedLink(t, app.NewLink{})
			release := w.holdChain(t)
			defer release()
			issued, out := make(chan error, 1), make(chan error, 1)
			go func() {
				_, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
				issued <- err
			}()
			w.awaitBlocked(t)
			go func() { out <- shutOuts(w, &p)[name](t.Context()) }()
			w.awaitWaiting(t, 2)
			release()
			if err := errors.Join(<-issued, <-out); err != nil {
				t.Errorf("issuing the link and %s: %v", name, err)
			}
			if left := w.pending(t); len(left) != 0 {
				t.Errorf("after %s these links still work: %+v", name, left)
			}
		})
	}
}

// TestLoginAsItsPasskeyGoes has the second passkey sign in at the moment the
// owner removes it: the session is stored just before, so the removal, which
// waited for it, ends it (review finding 11).
func TestLoginAsItsPasskeyGoes(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	dev, p := w.secondKey(t)
	st, err := w.auth.BeginLogin(t.Context(), localUI)
	must(t, "BeginLogin", err)
	by := w.owner()
	by.dev = dev
	proof := by.sign(t, &st)
	release := w.holdChain(t)
	defer release()
	var ns app.NewSession
	in, out := make(chan error, 1), make(chan error, 1)
	go func() {
		var loginErr error
		ns, loginErr = w.auth.Login(t.Context(), w.auth.Passkey(), localUI, proof)
		in <- loginErr
	}()
	w.awaitBlocked(t)
	go func() { out <- shutOuts(w, &p)["removing the passkey"](t.Context()) }()
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-in, <-out); err != nil {
		t.Fatalf("signing in and removing the passkey: %v", err)
	}
	if _, _, err := w.auth.WhoAmI(t.Context(), localUI, ns.Token); !errors.Is(err, identity.ErrSessionRevoked) {
		t.Errorf("a session of the removed passkey = %v, want %v", err, identity.ErrSessionRevoked)
	}
}

// TestLinkUsedAsAPasskeyGoes has a link used up while the owner removes a
// passkey. The removal waits for it, and neither waits for the other in a circle:
// using a code comes before storing the passkey it makes, and a removal holds the
// passkeys as it cancels codes.
func TestLinkUsedAsAPasskeyGoes(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	_, p := w.secondKey(t)
	proof := w.owner().signedLink(t, app.NewLink{})
	_, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishEnrollmentLink", err)
	code := w.pending(t)[0]
	third := identity.Passkey{
		CredentialID: []byte("third"), RPID: "localhost", Name: "third", PublicKey: []byte{1}, AttestationType: "none",
		AttestationFormat: "none", AAGUID: make([]byte, 16), CreatedAt: w.clock(),
	}
	used, out := make(chan error, 1), make(chan error, 1)
	inside, held := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	go func() {
		used <- w.store.Atomically(t.Context(), func(ctx context.Context) error {
			useErr := w.store.UseEnrollmentCode(ctx, code.ID, w.clock())
			close(inside)
			<-held
			return errors.Join(useErr, w.store.SavePasskey(ctx, &third))
		})
	}()
	<-inside
	go func() { out <- shutOuts(w, &p)["removing the passkey"](t.Context()) }()
	w.awaitBlocked(t)
	release()
	if err := errors.Join(<-used, <-out); err != nil {
		t.Errorf("using a link as a passkey is removed: %v", err)
	}
	if got, _, err := w.store.EnrollmentCode(t.Context(), code.ID); err != nil || got.UsedAt.IsZero() || !got.CancelledAt.IsZero() {
		t.Errorf("the link = %+v, %v; want it used", got, err)
	}
}

// TestLinkStoredWithItsSigner checks that a link comes back with the passkey that
// signed it, and that one stored without, as before 0019, has none.
func TestLinkStoredWithItsSigner(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	proof := w.owner().signedLink(t, app.NewLink{TTL: time.Hour})
	_, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishEnrollmentLink", err)
	codes := w.pending(t)
	if len(codes) != 1 || !bytes.Equal(codes[0].SignedBy, w.dev.CredentialID()) || codes[0].IssuedBy != identity.ActorOwner {
		t.Fatalf("pending = %+v, want one signed by the owner's passkey", codes)
	}
	_, err = w.db.Exec(t.Context(), `UPDATE identity.enrollment_codes SET signed_by = NULL, issued_by = NULL WHERE id = $1`, string(codes[0].ID))
	must(t, "making it an old one", err)
	links, err := w.auth.EnrollmentLinks(t.Context(), localUI, w.session)
	if err != nil || len(links) != 1 || links[0].SignedBy != nil {
		t.Errorf("EnrollmentLinks = %+v, %v; want the old one, signed by nobody known", links, err)
	}
}
