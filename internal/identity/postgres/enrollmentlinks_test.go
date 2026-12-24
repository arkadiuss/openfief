package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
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

// signIns are the ways in the owner has, each prepared to its last step: with the
// second passkey dev, and with a link that enrolls a third.
func signIns(t *testing.T, w *approvalWorld, dev *virtual.Authenticator) map[string]func(ctx context.Context) (string, error) {
	t.Helper()
	by := w.owner()
	by.dev = dev
	st, err := w.auth.BeginLogin(t.Context(), localUI)
	must(t, "BeginLogin", err)
	proof := by.sign(t, &st)
	link := w.owner().signedLink(t, app.NewLink{})
	issued, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, link.CeremonyID, link.Credential)
	must(t, "FinishEnrollmentLink", err)
	_, code, _ := strings.Cut(issued.URL, "#code=")
	if st, err = w.auth.BeginRegistration(t.Context(), localUI, app.RegistrationGrant{EnrollmentCode: code}); err != nil {
		t.Fatalf("BeginRegistration: %v", err)
	}
	made, err := newVirtual(t).Create(st.Options, localUI)
	must(t, "Create", err)
	return map[string]func(ctx context.Context) (string, error){
		"a login": func(ctx context.Context) (string, error) {
			ns, err := w.auth.Login(ctx, w.auth.Passkey(), localUI, proof)
			return ns.Token, wrap(err)
		},
		"a link": func(ctx context.Context) (string, error) {
			r, err := w.auth.FinishRegistration(ctx, localUI, st.CeremonyID, made, "third")
			if err != nil {
				return "", wrap(err)
			}
			return r.Session.Token, nil
		},
	}
}

// TestSignInAsItIsShutOut has somebody sign in at the moment the owner shuts them
// out: the session is stored but not committed, so what the owner did can't see
// it. It waits for it, and then ends it.
func TestSignInAsItIsShutOut(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ in, out string }{
		{"a login", "removing the passkey"},
		{"a login", "signing out everywhere"},
		{"a link", "signing out everywhere"},
	} {
		t.Run(tt.in+", "+tt.out, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			dev, p := w.secondKey(t)
			signIn := signIns(t, w, dev)[tt.in]
			release := w.holdChain(t)
			defer release()
			var token string
			in, out := make(chan error, 1), make(chan error, 1)
			go func() {
				var err error
				token, err = signIn(t.Context())
				in <- err
			}()
			w.awaitBlocked(t)
			go func() { out <- shutOuts(w, &p)[tt.out](t.Context()) }()
			w.awaitWaiting(t, 2)
			release()
			if err := errors.Join(<-in, <-out); err != nil {
				t.Fatalf("%s and %s: %v", tt.in, tt.out, err)
			}
			if _, _, err := w.auth.WhoAmI(t.Context(), localUI, token); !errors.Is(err, identity.ErrSessionRevoked) {
				t.Errorf("the session of %s after %s = %v, want %v", tt.in, tt.out, err, identity.ErrSessionRevoked)
			}
		})
	}
}

// errSignedIn reports a sign-in that went through where it can't.
var errSignedIn = errors.New("it signed in with the audit log held")

// TestSignInThatHangs has a sign-in that can't commit: it gives up by itself, and
// with it the locks that whoever shuts it out waits for.
func TestSignInThatHangs(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"a login", "a link"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			dev, _ := w.secondKey(t)
			signIn := signIns(t, w, dev)[name]
			defer w.holdChain(t)()
			w.within(t, name+" that can't commit", func(ctx context.Context) error {
				if _, err := signIn(ctx); err == nil {
					return errSignedIn
				}
				return wrap(ctx.Err())
			})
		})
	}
}

// TestLinkUsedAsItsOwnerShutsOut has a link used up while the owner removes a
// passkey or signs out everywhere. The owner waits for it, and neither waits for
// the other in a circle: using a code comes before storing the passkey and the
// session it makes, and the owner holds both tables as it cancels codes.
func TestLinkUsedAsItsOwnerShutsOut(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"removing the passkey", "signing out everywhere"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			_, p := w.secondKey(t)
			proof := w.owner().signedLink(t, app.NewLink{})
			_, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
			must(t, "FinishEnrollmentLink", err)
			code := w.pending(t)[0]
			used, out := make(chan error, 1), make(chan error, 1)
			inside, held := make(chan struct{}), make(chan struct{})
			release := sync.OnceFunc(func() { close(held) })
			defer release()
			go func() {
				used <- w.store.Atomically(t.Context(), func(ctx context.Context) error {
					useErr := w.store.UseEnrollmentCode(ctx, code.ID, w.clock())
					close(inside)
					<-held
					return errors.Join(useErr, w.enrollThird(ctx))
				})
			}()
			<-inside
			go func() { out <- shutOuts(w, &p)[name](t.Context()) }()
			w.awaitBlocked(t)
			release()
			if err := errors.Join(<-used, <-out); err != nil {
				t.Errorf("using a link while %s: %v", name, err)
			}
			if got, _, err := w.store.EnrollmentCode(t.Context(), code.ID); err != nil || got.UsedAt.IsZero() || !got.CancelledAt.IsZero() {
				t.Errorf("the link = %+v, %v; want it used", got, err)
			}
		})
	}
}

// enrollThird stores the passkey a used link makes and the session it signs in.
func (w *approvalWorld) enrollThird(ctx context.Context) error {
	third := identity.Passkey{
		CredentialID: []byte("third"), RPID: "localhost", Name: "third", PublicKey: []byte{1}, AttestationType: "none",
		AttestationFormat: "none", AAGUID: make([]byte, 16), CreatedAt: w.clock(),
	}
	if err := w.store.SavePasskey(ctx, &third); err != nil {
		return wrap(err)
	}
	s, err := identity.NewSession("0123456789abcdef", identity.AuthenticatorPasskey, identity.SessionScopeOwner, "localhost",
		w.clock(), identity.DefaultSessionPolicy())
	if err != nil {
		return wrap(err)
	}
	if s, err = s.SignedInWithPasskey(third.CredentialID); err != nil {
		return wrap(err)
	}
	return wrap(w.store.SaveSession(ctx, &s, identity.HashKey([]byte("key"))))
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
