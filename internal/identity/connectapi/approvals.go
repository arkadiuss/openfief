package connectapi

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
)

// approvalService implements the generated ApprovalServiceHandler over the
// auth use cases (D-244). Every error goes through toConnectError.
type approvalService struct {
	auth *app.Auth
	log  *slog.Logger
}

var _ identityv1connect.ApprovalServiceHandler = (*approvalService)(nil)

// ListApprovals returns a page of the approvals the owner can still do something
// about, without their content.
func (s *approvalService) ListApprovals(ctx context.Context, req *connect.Request[identityv1.ListApprovalsRequest]) (*connect.Response[identityv1.ListApprovalsResponse], error) {
	after, err := approvalCursor(req.Msg.GetPageToken())
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	page, err := s.auth.ListApprovals(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), after, int(req.Msg.GetPageSize()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	out := &identityv1.ListApprovalsResponse{Approvals: make([]*identityv1.Approval, 0, len(page.Approvals)), NextPageToken: approvalPageToken(page.Next)}
	for i := range page.Approvals {
		out.Approvals = append(out.Approvals, pbSummary(&page.Approvals[i]))
	}
	return connect.NewResponse(out), nil
}

// approvalPageToken returns the page token of the place next: the microseconds
// of its expiry and its ID, or nothing for the zero place.
func approvalPageToken(next identity.ApprovalCursor) string {
	if next.ID == "" {
		return ""
	}
	return strconv.FormatInt(next.ExpiresAt.UnixMicro(), 10) + "." + string(next.ID)
}

// approvalCursor reads the place a page token carries: zero for none; anything
// that no page handed out wraps app.ErrInvalidRequest.
func approvalCursor(tok string) (identity.ApprovalCursor, error) {
	if tok == "" {
		return identity.ApprovalCursor{}, nil
	}
	at, id, _ := strings.Cut(tok, ".")
	micros, err := strconv.ParseInt(at, 10, 64)
	c := identity.ApprovalCursor{ExpiresAt: time.UnixMicro(micros).UTC(), ID: identity.ApprovalID(id)}
	if err != nil || micros <= 0 || approvalPageToken(c) != tok {
		return identity.ApprovalCursor{}, fmt.Errorf("%w: bad page token", app.ErrInvalidRequest)
	}
	return c, nil
}

// GetApproval returns one request with the content that is signed.
func (s *approvalService) GetApproval(ctx context.Context, req *connect.Request[identityv1.GetApprovalRequest]) (*connect.Response[identityv1.GetApprovalResponse], error) {
	m := req.Msg
	a, err := s.auth.Approval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(&identityv1.GetApprovalResponse{Approval: pbApproval(&a), Content: a.Request.Item.Content.Bytes}), nil
}

// BeginApproval starts signing a request.
func (s *approvalService) BeginApproval(ctx context.Context, req *connect.Request[identityv1.BeginApprovalRequest]) (*connect.Response[identityv1.BeginApprovalResponse], error) {
	m := req.Msg
	st, err := s.auth.BeginApproval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()), m.GetShownSha256())
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(&identityv1.BeginApprovalResponse{
		CeremonyId: st.CeremonyID, OptionsJson: string(st.Options), ExpiresAt: timestamppb.New(st.ExpiresAt),
	}), nil
}

// FinishApproval approves the request a ceremony signs.
func (s *approvalService) FinishApproval(ctx context.Context, req *connect.Request[identityv1.FinishApprovalRequest]) (*connect.Response[identityv1.FinishApprovalResponse], error) {
	m := req.Msg
	done, err := s.auth.FinishApproval(ctx, m.GetOrigin(), m.GetSessionToken(), m.GetCeremonyId(), []byte(m.GetCredentialJson()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(pbFinished(&done)), nil
}

// pbFinished returns what a good signature led to.
func pbFinished(done *app.FinishedApproval) *identityv1.FinishApprovalResponse {
	resp := &identityv1.FinishApprovalResponse{Approval: pbApproval(&done.Approval)}
	if why := done.NotTaken; why != nil {
		resp.NotTaken = &identityv1.ApprovalNotTaken{Rule: why.Rule, Reason: why.Reason}
	}
	return resp
}

// DenyApproval denies a request.
func (s *approvalService) DenyApproval(ctx context.Context, req *connect.Request[identityv1.DenyApprovalRequest]) (*connect.Response[identityv1.DenyApprovalResponse], error) {
	m := req.Msg
	a, err := s.auth.DenyApproval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(&identityv1.DenyApprovalResponse{Approval: pbApproval(&a)}), nil
}

// WithdrawApproval takes back an approval that wasn't used yet.
func (s *approvalService) WithdrawApproval(ctx context.Context, req *connect.Request[identityv1.WithdrawApprovalRequest]) (*connect.Response[identityv1.WithdrawApprovalResponse], error) {
	m := req.Msg
	a, err := s.auth.WithdrawApproval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(&identityv1.WithdrawApprovalResponse{Approval: pbApproval(&a)}), nil
}

// pbApprovalStates is the contract value of each domain value.
func pbApprovalStates() map[identity.ApprovalState]identityv1.ApprovalState {
	return map[identity.ApprovalState]identityv1.ApprovalState{
		identity.ApprovalOpen:       identityv1.ApprovalState_APPROVAL_STATE_OPEN,
		identity.ApprovalApproved:   identityv1.ApprovalState_APPROVAL_STATE_APPROVED,
		identity.ApprovalDenied:     identityv1.ApprovalState_APPROVAL_STATE_DENIED,
		identity.ApprovalUsed:       identityv1.ApprovalState_APPROVAL_STATE_USED,
		identity.ApprovalExpired:    identityv1.ApprovalState_APPROVAL_STATE_EXPIRED,
		identity.ApprovalSuperseded: identityv1.ApprovalState_APPROVAL_STATE_SUPERSEDED,
		identity.ApprovalWithdrawn:  identityv1.ApprovalState_APPROVAL_STATE_WITHDRAWN,
		identity.ApprovalRefused:    identityv1.ApprovalState_APPROVAL_STATE_REFUSED,
	}
}

// pbApproval returns a without its content, which only GetApproval has, and its
// evidence, which no page needs.
func pbApproval(a *identity.Approval) *identityv1.Approval {
	s := a.Summary()
	return pbSummary(&s)
}

// pbSummary returns s in the contract's form.
func pbSummary(s *identity.ApprovalSummary) *identityv1.Approval {
	return &identityv1.Approval{
		Id: string(s.ID), Kind: string(s.Kind), Subject: s.Subject, ContentFormat: s.Format,
		RequestedAt: timestamppb.New(s.RequestedAt), ExpiresAt: timestamppb.New(s.ExpiresAt),
		State: pbApprovalStates()[s.State], DecidedAt: pbTimeOrNone(s.DecidedAt), RefusedByRule: s.RefusedBy,
	}
}

// pbTimeOrNone returns at, or nil when it is zero.
func pbTimeOrNone(at time.Time) *timestamppb.Timestamp {
	if at.IsZero() {
		return nil
	}
	return timestamppb.New(at)
}
