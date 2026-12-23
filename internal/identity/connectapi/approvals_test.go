package connectapi_test

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
)

const (
	openID   = "00112233445566aa"
	deniedID = "00112233445566bb"
)

// approvalStore is a sessionStore with one open and one denied approval.
type approvalStore struct {
	*sessionStore

	approvals map[identity.ApprovalID]identity.Approval
}

func (s *approvalStore) Approval(_ context.Context, id identity.ApprovalID) (identity.Approval, error) {
	a, ok := s.approvals[id]
	if !ok {
		return identity.Approval{}, app.ErrUnknownApproval
	}
	return a, nil
}

func (s *approvalStore) OpenApprovals(context.Context, time.Time) ([]identity.Approval, error) {
	return []identity.Approval{s.approvals[openID]}, nil
}

func (s *approvalStore) MoveApproval(_ context.Context, _ identity.ApprovalState, next *identity.Approval) error {
	s.approvals[next.Request.ID] = *next
	return nil
}

func (*approvalStore) HoldSession(context.Context, identity.SessionID) error { return nil }

func (*approvalStore) Passkeys(context.Context) ([]identity.Passkey, error) { return nil, nil }

// approvalContent is the synthetic content of the approvals.
func approvalContent() []byte { return []byte(`{"to":"b"}`) }

// approvalClient is a client of the service, and the owner's session.
type approvalClient struct {
	identityv1connect.ApprovalServiceClient

	session string
}

// approvalNow is the service's clock.
func approvalNow() time.Time { return time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC) }

// newApprovalService serves the ApprovalService over an approvalStore, and
// returns a client that calls it with token.
func newApprovalService(t *testing.T, token string) approvalClient {
	t.Helper()
	at := approvalNow()
	store := &approvalStore{
		sessionStore: &sessionStore{sessions: map[identity.SessionID]identity.Session{}, hashes: map[identity.SessionID][]byte{}},
		approvals:    map[identity.ApprovalID]identity.Approval{},
	}
	for _, id := range []identity.ApprovalID{openID, deniedID} {
		r, err := identity.NewApprovalRequest(id, &identity.ApprovalItem{
			Kind: "test.change", Subject: "subject-1", Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: approvalContent()},
		}, at.Add(-time.Minute), at.Add(time.Hour))
		if err != nil {
			t.Fatalf("NewApprovalRequest: %v", err)
		}
		a := identity.OpenApproval(&r)
		if id == deniedID {
			if a, err = a.Deny(at.Add(-time.Second), "0123456789abcdef"); err != nil {
				t.Fatalf("Deny: %v", err)
			}
		}
		store.approvals[id] = a
	}
	origins, err := identity.NewOrigins([]string{local})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	auth, err := app.NewAuth(store, webauthn.New("OpenFief"), nil, marked{},
		app.AuthConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy()}, func() time.Time { return at }, nil,
		app.WithApprovalKinds(app.ApprovalKinds{"test.change": {Lifetime: time.Hour}}))
	if err != nil {
		t.Fatalf("NewAuth: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewApprovals(auth, callers{}, slog.New(slog.DiscardHandler)))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return approvalClient{
		ApprovalServiceClient: identityv1connect.NewApprovalServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(bearer(token))),
		session:               staleOwnerSession(t, store.sessionStore),
	}
}

func (*approvalStore) TakeCeremony(context.Context, string) (identity.Ceremony, error) {
	return identity.Ceremony{}, app.ErrUnknownCeremony
}

// approvalOf returns the approval id as the service shows it.
func approvalOf(t *testing.T, c approvalClient, id string) *identityv1.Approval {
	t.Helper()
	resp, err := c.GetApproval(t.Context(), connect.NewRequest(&identityv1.GetApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: id}))
	if err != nil {
		t.Fatalf("GetApproval(%s): %v", id, err)
	}
	return resp.Msg.GetApproval()
}

// TestApprovalServiceShowsWhatIsSigned checks that the page gets the bytes
// that are signed, with their hash.
func TestApprovalServiceShowsWhatIsSigned(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	list, err := c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{Origin: local, SessionToken: c.session}))
	if err != nil || len(list.Msg.GetApprovals()) != 1 {
		t.Fatalf("ListApprovals = %v, %v", list, err)
	}
	hash := sha256.Sum256(approvalContent())
	want := &identityv1.Approval{
		Id: openID, Kind: "test.change", Subject: "subject-1", ContentFormat: "test.change.v1", Content: approvalContent(), ContentSha256: hash[:],
		RequestedAt: timestamppb.New(approvalNow().Add(-time.Minute)), ExpiresAt: timestamppb.New(approvalNow().Add(time.Hour)),
		State: identityv1.ApprovalState_APPROVAL_STATE_OPEN,
	}
	for name, got := range map[string]*identityv1.Approval{"ListApprovals": list.Msg.GetApprovals()[0], "GetApproval": approvalOf(t, c, openID)} {
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
	if denied := approvalOf(t, c, deniedID); denied.GetState() != identityv1.ApprovalState_APPROVAL_STATE_DENIED || denied.GetDecidedAt() == nil {
		t.Errorf("GetApproval of a denied one = %v", denied)
	}
	resp, err := c.DenyApproval(t.Context(), connect.NewRequest(&identityv1.DenyApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: openID}))
	if err != nil || resp.Msg.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_DENIED {
		t.Errorf("DenyApproval = %v, %v", resp, err)
	}
}

// TestApprovalServiceCodes checks how the refusals map to Connect codes.
func TestApprovalServiceCodes(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	hash := sha256.Sum256(approvalContent())
	for _, tt := range []struct {
		name, id string
		shown    []byte
		want     connect.Code
	}{
		{"another content shown", openID, hash[1:], connect.CodeInvalidArgument},
		{"a request decided", deniedID, hash[:], connect.CodeFailedPrecondition},
		{"an unknown request", "00000000000000ff", hash[:], connect.CodeNotFound},
		{"no passkey on the host", openID, hash[:], connect.CodePermissionDenied},
	} {
		_, err := c.BeginApproval(t.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: tt.id, ContentSha256: tt.shown}))
		wantCode(t, "BeginApproval with "+tt.name, err, tt.want)
	}
	_, err := c.FinishApproval(t.Context(), connect.NewRequest(&identityv1.FinishApprovalRequest{Origin: local, SessionToken: c.session, CeremonyId: "none", CredentialJson: "{}"}))
	wantCode(t, "FinishApproval of no ceremony", err, connect.CodeFailedPrecondition)
}

// TestApprovalServiceRefusesOtherCallers checks that a caller the port refuses
// gets nothing, even with the owner's session.
func TestApprovalServiceRefusesOtherCallers(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, "not-a-plugin")
	_, err := c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{Origin: local, SessionToken: c.session}))
	wantCode(t, "ListApprovals", err, connect.CodePermissionDenied)
}
