package postgres_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// owner returns w's owner with the helpers of an enrollment.
func (w *approvalWorld) owner() *authed {
	return &authed{pool: w.db.Pool, auth: w.auth, dev: w.dev, session: w.session}
}

// TestNewPasskeyApprovesAndGoes follows a passkey added with the owner's
// signature next to approvals: it is announced, it approves, and when the owner
// removes it, its unused approval goes with it, the first passkey's stays, and
// so does the notice that it was added, which the first passkey's session may
// settle.
func TestNewPasskeyApprovesAndGoes(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	firsts := w.approved(t, testItem("subject-1", "b"))
	first, second := w.dev, newVirtual(t)
	proof := w.owner().signedPasskeyOn(t, second, "phone")
	p, err := w.auth.FinishPasskeyEnrollment(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
	must(t, "FinishPasskeyEnrollment", err)
	notice := w.wantAnnounced(t, &p)

	w.dev = second
	seconds := w.approved(t, testItem("subject-2", "b"))
	w.dev = first
	_, err = w.auth.RemovePasskey(t.Context(), localUI, w.session, p.ID())
	must(t, "RemovePasskey", err)
	w.wantLetGo(t, seconds, identity.ApprovalWithdrawn, 1)
	w.wantLetGo(t, firsts, identity.ApprovalApproved, 0)
	if again := w.wantAnnounced(t, &p); again != notice {
		t.Errorf("the notice changed from %s to %s", notice, again)
	}
	if ok, err := w.auth.MayDismissAddedPasskey(t.Context(), localUI, w.session, notice); err != nil || !ok {
		t.Errorf("MayDismissAddedPasskey = %t, %v; want the owner may", ok, err)
	}
}

func newVirtual(t *testing.T) *virtual.Authenticator {
	t.Helper()
	dev, err := virtual.New(nil)
	must(t, "virtual.New", err)
	return dev
}

// wantAnnounced returns the ID of the record that p was added in a session.
func (w *approvalWorld) wantAnnounced(t *testing.T, p *identity.Passkey) string {
	t.Helper()
	added, err := w.store.AddedPasskeys(t.Context())
	must(t, "AddedPasskeys", err)
	i := slices.IndexFunc(added, func(a identity.AddedPasskey) bool {
		return slices.Equal(a.CredentialID, p.CredentialID) && a.Way == identity.WaySession
	})
	if i < 0 {
		t.Fatalf("announced = %+v, want %s", added, p.ID())
	}
	return added[i].ID
}

// TestSignOutStopsAnEnrollment has every session revoked at the moment the
// signature of a new passkey, or of a link, is finished: the enrollment waits
// for the revocation, as an approval does, and stores nothing.
func TestSignOutStopsAnEnrollment(t *testing.T) {
	t.Parallel()
	for name, finish := range map[string]func(t *testing.T, w *approvalWorld) func() error{
		"a new passkey": func(t *testing.T, w *approvalWorld) func() error {
			t.Helper()
			proof := w.owner().signedPasskey(t, "phone")
			return func() error {
				_, err := w.auth.FinishPasskeyEnrollment(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
				return wrap(err)
			}
		},
		"a link": func(t *testing.T, w *approvalWorld) func() error {
			t.Helper()
			proof := w.owner().signedLink(t, app.NewLink{})
			return func() error {
				_, err := w.auth.FinishEnrollmentLink(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
				return wrap(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			run := finish(t, w)
			keys, codes := w.owner().count(t, "passkeys"), w.owner().count(t, "enrollment_codes")
			signOut := w.signingOut(t)
			defer signOut()
			finished := make(chan error, 1)
			go func() { finished <- run() }()
			w.awaitBlocked(t)
			signOut()
			if err := <-finished; !errors.Is(err, app.ErrInvalidSession) {
				t.Errorf("finishing it = %v, want %v", err, app.ErrInvalidSession)
			}
			if k, c := w.owner().count(t, "passkeys"), w.owner().count(t, "enrollment_codes"); k != keys || c != codes {
				t.Errorf("%d passkeys and %d links, want %d and %d as before", k, c, keys, codes)
			}
		})
	}
}

// signingOut revokes every session in a transaction, which the returned function
// commits.
func (w *approvalWorld) signingOut(t *testing.T) func() {
	t.Helper()
	tx, err := w.db.Pool.Begin(t.Context())
	must(t, "Begin", err)
	_, err = tx.Exec(t.Context(), `UPDATE identity.sessions SET revoked_at = created_at`)
	must(t, "revoking the sessions", err)
	return sync.OnceFunc(func() { must(t, "Commit", tx.Commit(context.WithoutCancel(t.Context()))) })
}
