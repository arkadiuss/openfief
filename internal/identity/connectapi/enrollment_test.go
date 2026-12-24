package connectapi_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/identity"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// TestFreshSessionIssuesNoLink checks that a session with a passkey check
// seconds old, all that a thief of a fresh cookie has, issues no enrollment
// link: neither the owner's nor a viewer's.
func TestFreshSessionIssuesNoLink(t *testing.T) {
	t.Parallel()
	s := newInvitesServed(t)
	token := freshOwnerSession(t, s.store.sessionStore)
	_, err := s.client.CreateEnrollmentLink(t.Context(), connect.NewRequest(&identityv1.CreateEnrollmentLinkRequest{Origin: local, SessionToken: token}))
	wantCode(t, "CreateEnrollmentLink in a fresh session", err, connect.CodeFailedPrecondition)
	_, err = s.client.InviteViewer(t.Context(), connect.NewRequest(&identityv1.InviteViewerRequest{Origin: local, SessionToken: token, Name: "Mallory"}))
	wantCode(t, "InviteViewer in a fresh session", err, connect.CodeFailedPrecondition)
	if n := len(s.store.codes); n != 3 {
		t.Errorf("%d links stored, want the 3 there were", n)
	}
}

// TestListAndCancelLinksOverConnect checks the two calls over Connect: only the
// owner's own link that a session issued is listed, with where it works and who
// signed it; it is cancelled once, without a passkey check; an invitation and the
// command line's link can't be cancelled there; and a demo session gets neither.
func TestListAndCancelLinksOverConnect(t *testing.T) {
	t.Parallel()
	s := newInvitesServed(t)
	ctx := t.Context()
	mine, commandLine := s.store.codes[1], s.store.codes[1]
	mine.ID, mine.Viewer, mine.IssuedBy, mine.SignedBy = "00000000000000d4", nil, identity.ActorOwner, []byte{1, 2, 3}
	commandLine.ID, commandLine.Viewer, commandLine.IssuedBy = "00000000000000e5", nil, identity.ActorAdmin
	s.store.codes = append(s.store.codes, mine, commandLine)
	list := func(token string) ([]*identityv1.PendingLink, error) {
		resp, err := s.client.ListEnrollmentLinks(ctx, connect.NewRequest(&identityv1.ListEnrollmentLinksRequest{Origin: local, SessionToken: token}))
		if err != nil {
			return nil, err //nolint:wrapcheck // the test reads its code
		}
		return resp.Msg.GetLinks(), nil
	}
	cancel := func(token string, id identity.EnrollmentCodeID) error {
		_, err := s.client.CancelEnrollmentLink(ctx, connect.NewRequest(&identityv1.CancelEnrollmentLinkRequest{Origin: local, SessionToken: token, LinkId: string(id)}))
		return err //nolint:wrapcheck // the test reads its code
	}
	got, err := list(s.token)
	want := []*identityv1.PendingLink{{
		Id: string(mine.ID), TargetOrigin: local, SignedBy: (&identity.Passkey{CredentialID: mine.SignedBy}).ID(),
		CreatedAt: timestamppb.New(mine.CreatedAt), ExpiresAt: timestamppb.New(mine.ExpiresAt),
	}}
	if diff := cmp.Diff(want, got, protocmp.Transform()); err != nil || diff != "" {
		t.Errorf("ListEnrollmentLinks: %v (-want +got):\n%s", err, diff)
	}
	demo := demoSession(t, s.client)
	_, err = list(demo)
	wantCode(t, "ListEnrollmentLinks of a demo session", err, connect.CodePermissionDenied)
	wantCode(t, "CancelEnrollmentLink of a demo session", cancel(demo, mine.ID), connect.CodePermissionDenied)
	for name, id := range map[string]identity.EnrollmentCodeID{"an invitation": s.store.codes[1].ID, "the command line's": commandLine.ID} {
		wantCode(t, "CancelEnrollmentLink of "+name, cancel(s.token, id), connect.CodeNotFound)
	}
	if err := cancel(s.token, mine.ID); err != nil {
		t.Errorf("CancelEnrollmentLink: %v", err)
	}
	wantCode(t, "CancelEnrollmentLink again", cancel(s.token, mine.ID), connect.CodeNotFound)
}
