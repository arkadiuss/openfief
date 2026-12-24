package connectapi_test

import (
	"context"
	"fmt"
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
	openID     = "00112233445566aa"
	deniedID   = "00112233445566bb"
	approvedID = "00112233445566cc"
)

// approvalStore is a sessionStore with an open, a denied and an approved
// approval.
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

// Owner returns an owner with no passkey.
func (*approvalStore) Owner(context.Context) (identity.Owner, error) { return identity.Owner{}, nil }

func (s *approvalStore) PendingApprovals(_ context.Context, _ time.Time, after identity.ApprovalCursor, limit int) ([]identity.ApprovalSummary, error) {
	out := make([]identity.ApprovalSummary, 0, limit)
	for _, id := range []identity.ApprovalID{openID, approvedID} {
		if a := s.approvals[id]; a.State.Pending() && a.Request.Cursor().Compare(after) > 0 {
			out = append(out, a.Summary())
		}
	}
	return out[:min(limit, len(out))], nil
}

func (s *approvalStore) MoveApproval(_ context.Context, _ identity.ApprovalState, next *identity.Approval) error {
	s.approvals[next.Request.ID] = *next
	return nil
}

// ClaimEnd finds nothing owed: the service's kinds hold nothing.
func (*approvalStore) ClaimEnd(context.Context, *identity.OwedEnd, time.Time) (bool, error) {
	return false, nil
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

// newRequest returns the synthetic request id, made a minute ago for an hour.
func newRequest(t *testing.T, id identity.ApprovalID) identity.ApprovalRequest {
	t.Helper()
	r, err := identity.NewApprovalRequest(id, &identity.ApprovalItem{
		Kind: "test.change", Subject: "subject-1", Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: approvalContent()},
	}, approvalNow().Add(-time.Minute), approvalNow().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewApprovalRequest: %v", err)
	}
	return r
}

// newApprovalService serves the ApprovalService over an approvalStore, and
// returns a client that calls it with token.
func newApprovalService(t *testing.T, token string) approvalClient {
	t.Helper()
	at := approvalNow()
	store := &approvalStore{
		sessionStore: &sessionStore{sessions: map[identity.SessionID]identity.Session{}, hashes: map[identity.SessionID][]byte{}},
		approvals:    map[identity.ApprovalID]identity.Approval{},
	}
	for _, id := range []identity.ApprovalID{openID, deniedID, approvedID} {
		var (
			r   = newRequest(t, id)
			a   = identity.OpenApproval(&r)
			err error
		)
		switch id {
		case deniedID:
			a, err = a.Deny(at.Add(-time.Second), "0123456789abcdef")
		case approvedID:
			a, err = a.Approve(at.Add(-time.Second), "0123456789abcdef", someSignature(t))
		}
		if err != nil {
			t.Fatalf("deciding on %s: %v", id, err)
		}
		store.approvals[id] = a
	}
	origins, err := identity.NewOrigins([]string{local})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	auth, err := app.NewAuth(store, webauthn.New("OpenFief"), nil, marked{},
		app.AuthConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy()}, func() time.Time { return at }, nil,
		app.WithApprovalKinds(app.ApprovalKinds{"test.change": {Lifetime: time.Hour}}, nil))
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

// someSignature is a signature with every part, that verifies nowhere.
func someSignature(t *testing.T) *identity.ApprovalSignature {
	t.Helper()
	origin, err := identity.ParseOrigin(local)
	if err != nil {
		t.Fatalf("ParseOrigin: %v", err)
	}
	part := []byte{1}
	return &identity.ApprovalSignature{
		Nonce: make([]byte, identity.SigningNonceBytes), Origin: origin, CredentialID: part, PublicKey: part,
		AuthenticatorData: part, ClientDataJSON: part, Signature: part,
	}
}

// approvalOf returns the approval id as the service shows it.
func approvalOf(t *testing.T, c approvalClient, id string) *identityv1.GetApprovalResponse {
	t.Helper()
	resp, err := c.GetApproval(t.Context(), connect.NewRequest(&identityv1.GetApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: id}))
	if err != nil {
		t.Fatalf("GetApproval(%s): %v", id, err)
	}
	return resp.Msg
}

// TestApprovalServiceShowsWhatIsSigned checks that the page gets the request it
// asks for with the bytes that are signed, and a list without them.
func TestApprovalServiceShowsWhatIsSigned(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	list, err := c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{Origin: local, SessionToken: c.session}))
	if err != nil || len(list.Msg.GetApprovals()) != 2 || list.Msg.GetNextPageToken() != "" {
		t.Fatalf("ListApprovals = %v, %v", list, err)
	}
	want := &identityv1.Approval{
		Id: openID, Kind: "test.change", Subject: "subject-1", ContentFormat: "test.change.v1",
		RequestedAt: timestamppb.New(approvalNow().Add(-time.Minute)), ExpiresAt: timestamppb.New(approvalNow().Add(time.Hour)),
		State: identityv1.ApprovalState_APPROVAL_STATE_OPEN,
	}
	if diff := cmp.Diff(want, list.Msg.GetApprovals()[0], protocmp.Transform()); diff != "" {
		t.Errorf("ListApprovals (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(&identityv1.GetApprovalResponse{Approval: want, Content: approvalContent()}, approvalOf(t, c, openID), protocmp.Transform()); diff != "" {
		t.Errorf("GetApproval (-want +got):\n%s", diff)
	}
}

// TestApprovalServiceDecides checks what a denial and a withdrawal answer, and
// how a denied request reads.
func TestApprovalServiceDecides(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	if denied := approvalOf(t, c, deniedID).GetApproval(); denied.GetState() != identityv1.ApprovalState_APPROVAL_STATE_DENIED || denied.GetDecidedAt() == nil {
		t.Errorf("GetApproval of a denied one = %v", denied)
	}
	resp, err := c.DenyApproval(t.Context(), connect.NewRequest(&identityv1.DenyApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: openID}))
	if err != nil || resp.Msg.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_DENIED {
		t.Errorf("DenyApproval = %v, %v", resp, err)
	}
	back, err := c.WithdrawApproval(t.Context(), connect.NewRequest(&identityv1.WithdrawApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: approvedID}))
	if err != nil || back.Msg.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_WITHDRAWN {
		t.Errorf("WithdrawApproval = %v, %v", back, err)
	}
}

// TestListApprovalsPages checks that a page's token leads to the next page, and
// that a token no page handed out is refused.
func TestListApprovalsPages(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	list := func(tok string) (*identityv1.ListApprovalsResponse, error) {
		resp, err := c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{Origin: local, SessionToken: c.session, PageSize: 1, PageToken: tok}))
		if err != nil {
			return nil, fmt.Errorf("ListApprovals: %w", err)
		}
		return resp.Msg, nil
	}
	first, err := list("")
	if err != nil || len(first.GetApprovals()) != 1 || first.GetApprovals()[0].GetId() != openID {
		t.Fatalf("the first page = %v, %v", first, err)
	}
	last, err := list(first.GetNextPageToken())
	if err != nil || len(last.GetApprovals()) != 1 || last.GetApprovals()[0].GetId() != approvedID || last.GetNextPageToken() != "" {
		t.Errorf("the last page = %v, %v", last, err)
	}
	for _, tok := range []string{"x", "1", "1.", ".00", "-1.00", "01.00", "+1.00"} {
		_, err := list(tok)
		wantCode(t, "a page token "+tok, err, connect.CodeInvalidArgument)
	}
}

// TestApprovalServiceCodes checks how the refusals map to Connect codes.
func TestApprovalServiceCodes(t *testing.T) {
	t.Parallel()
	c := newApprovalService(t, viewCaller)
	open := newRequest(t, openID)
	hash := open.ShownDigest()
	for _, tt := range []struct {
		name, id string
		shown    []byte
		want     connect.Code
	}{
		{"something else shown", openID, hash[1:], connect.CodeInvalidArgument},
		{"a request decided", deniedID, hash[:], connect.CodeFailedPrecondition},
		{"an unknown request", "00000000000000ff", hash[:], connect.CodeNotFound},
		{"no passkey on the host", openID, hash[:], connect.CodeFailedPrecondition},
	} {
		_, err := c.BeginApproval(t.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: tt.id, ShownSha256: tt.shown}))
		wantCode(t, "BeginApproval with "+tt.name, err, tt.want)
	}
	_, err := c.WithdrawApproval(t.Context(), connect.NewRequest(&identityv1.WithdrawApprovalRequest{Origin: local, SessionToken: c.session, ApprovalId: openID}))
	wantCode(t, "WithdrawApproval of an open request", err, connect.CodeFailedPrecondition)
	_, err = c.FinishApproval(t.Context(), connect.NewRequest(&identityv1.FinishApprovalRequest{Origin: local, SessionToken: c.session, CeremonyId: "none", CredentialJson: "{}"}))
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
