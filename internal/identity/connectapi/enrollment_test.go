package connectapi_test

import (
	"testing"

	"connectrpc.com/connect"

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
