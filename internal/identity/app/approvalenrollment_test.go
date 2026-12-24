package app_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestApprovalsAndEnrollmentsStayApart checks, in both directions and in one
// session, that the owner's signature of an approval adds no passkey and issues
// no link, and that one of a new passkey or a link approves nothing, whichever
// of the ceremony or the assertion is swapped.
func TestApprovalsAndEnrollmentsStayApart(t *testing.T) {
	t.Parallel()
	for _, s := range signatures() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			id := f.request(t, changeItem("subject-1", "b"))
			enroll := func() *app.Started {
				st := s.begin(t, f.authFixture, f.token)
				return &st
			}
			wantErr(t, "an approval's ceremony finished as "+s.name, s.finish(t, f.authFixture, local, f.token, f.sign(t, id)), app.ErrCeremony)
			wantErr(t, "an approval's signature used for "+s.name, s.finish(t, f.authFixture, local, f.token,
				app.Proof{CeremonyID: enroll().CeremonyID, Credential: f.sign(t, id).Credential}), app.ErrSignatureRefused)
			f.wantUnchanged(t, "an approval's signature")

			_, err := f.finish(t, signed(t, f.dev, enroll(), local))
			wantErr(t, "the ceremony of "+s.name+" finished as an approval", err, app.ErrCeremony)
			_, err = f.finish(t, app.Proof{CeremonyID: f.sign(t, id).CeremonyID, Credential: signed(t, f.dev, enroll(), local).Credential})
			wantErr(t, "the signature of "+s.name+" used for an approval", err, app.ErrAuthenticationFailed)
			f.wantState(t, id, identity.ApprovalOpen)
		})
	}
}
