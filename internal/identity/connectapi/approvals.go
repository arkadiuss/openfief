package connectapi

import (
	"context"
	"log/slog"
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

// ListApprovals returns the requests that wait for the owner.
func (s *approvalService) ListApprovals(ctx context.Context, req *connect.Request[identityv1.ListApprovalsRequest]) (*connect.Response[identityv1.ListApprovalsResponse], error) {
	open, err := s.auth.OpenApprovals(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	out := &identityv1.ListApprovalsResponse{Approvals: make([]*identityv1.Approval, 0, len(open))}
	for i := range open {
		out.Approvals = append(out.Approvals, pbApproval(&open[i]))
	}
	return connect.NewResponse(out), nil
}

// GetApproval returns one request with the content that is signed.
func (s *approvalService) GetApproval(ctx context.Context, req *connect.Request[identityv1.GetApprovalRequest]) (*connect.Response[identityv1.GetApprovalResponse], error) {
	m := req.Msg
	a, err := s.auth.Approval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()))
	if err != nil {
		return nil, toConnectError(ctx, s.log, err)
	}
	return connect.NewResponse(&identityv1.GetApprovalResponse{Approval: pbApproval(&a)}), nil
}

// BeginApproval starts signing a request.
func (s *approvalService) BeginApproval(ctx context.Context, req *connect.Request[identityv1.BeginApprovalRequest]) (*connect.Response[identityv1.BeginApprovalResponse], error) {
	m := req.Msg
	st, err := s.auth.BeginApproval(ctx, m.GetOrigin(), m.GetSessionToken(), identity.ApprovalID(m.GetApprovalId()), m.GetContentSha256())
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

// pbApproval returns a without its evidence, which no page needs.
func pbApproval(a *identity.Approval) *identityv1.Approval {
	r := &a.Request
	hash := r.Item.Content.Hash()
	return &identityv1.Approval{
		Id: string(r.ID), Kind: string(r.Item.Kind), Subject: r.Item.Subject,
		ContentFormat: r.Item.Content.Format, Content: r.Item.Content.Bytes, ContentSha256: hash[:],
		RequestedAt: timestamppb.New(r.RequestedAt), ExpiresAt: timestamppb.New(r.ExpiresAt),
		State: pbApprovalStates()[a.State], DecidedAt: pbTimeOrNone(a.DecidedAt), RefusedByRule: a.RefusedBy,
	}
}

// pbTimeOrNone returns at, or nil when it is zero.
func pbTimeOrNone(at time.Time) *timestamppb.Timestamp {
	if at.IsZero() {
		return nil
	}
	return timestamppb.New(at)
}
