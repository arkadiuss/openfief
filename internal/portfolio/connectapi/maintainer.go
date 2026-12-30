package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliov1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/portfolio/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/portfolio/v1/portfoliov1connect"
)

// NewMaintainer returns the MaintainerService's path and HTTP handler over
// maintainer, with callers in front of every call to admit view plugins only,
// logging to log.
func NewMaintainer(maintainer *app.Maintainer, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return portfoliov1connect.NewMaintainerServiceHandler(&maintainerService{m: maintainer, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxRequestBytes))
}

// maintainerService implements portfoliov1connect.MaintainerServiceHandler.
type maintainerService struct {
	m   *app.Maintainer
	log *slog.Logger
}

// GetMaintainer returns the latest note and where the maintainer stands.
func (s *maintainerService) GetMaintainer(ctx context.Context, req *connect.Request[portfoliov1.GetMaintainerRequest]) (*connect.Response[portfoliov1.GetMaintainerResponse], error) {
	ov, err := s.m.Overview(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &portfoliov1.GetMaintainerResponse{Available: ov.Available, Running: ov.Running, PendingProposals: int64(ov.Pending)}
	if ov.Note != nil {
		out.Note = &portfoliov1.Note{
			RunId: ov.Note.RunID, Text: ov.Note.Text, CreatedAt: ov.Note.At.UTC().Format(time.RFC3339),
			Model: ov.Note.Model, Trigger: pbTrigger(ov.Note.Trigger),
		}
	}
	if ov.LastFailure != nil {
		out.LastFailure = &portfoliov1.RunFailure{
			At: ov.LastFailure.At.UTC().Format(time.RFC3339), ErrorClass: ov.LastFailure.Class, Trigger: pbTrigger(ov.LastFailure.Trigger),
		}
	}
	return connect.NewResponse(out), nil
}

// AskMaintainer queues a run for the owner.
func (s *maintainerService) AskMaintainer(ctx context.Context, req *connect.Request[portfoliov1.AskMaintainerRequest]) (*connect.Response[portfoliov1.AskMaintainerResponse], error) {
	started, err := s.m.Ask(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&portfoliov1.AskMaintainerResponse{Started: started}), nil
}

// GetProposal returns a proposal with its figures to the owner.
func (s *maintainerService) GetProposal(ctx context.Context, req *connect.Request[portfoliov1.GetProposalRequest]) (*connect.Response[portfoliov1.GetProposalResponse], error) {
	p, err := s.m.Proposal(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&portfoliov1.GetProposalResponse{Proposal: pbProposal(&p)}), nil
}

// ApplyProposal applies a proposal for the owner.
func (s *maintainerService) ApplyProposal(ctx context.Context, req *connect.Request[portfoliov1.ApplyProposalRequest]) (*connect.Response[portfoliov1.ApplyProposalResponse], error) {
	p, err := s.m.Apply(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&portfoliov1.ApplyProposalResponse{Proposal: pbProposal(&p)}), nil
}

// DismissProposal dismisses a proposal for the owner.
func (s *maintainerService) DismissProposal(ctx context.Context, req *connect.Request[portfoliov1.DismissProposalRequest]) (*connect.Response[portfoliov1.DismissProposalResponse], error) {
	p, err := s.m.Dismiss(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&portfoliov1.DismissProposalResponse{Proposal: pbProposal(&p)}), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *maintainerService) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := maintainerCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "maintainer call refused", slog.String("code", code.String()), slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "maintainer call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// maintainerCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func maintainerCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, app.ErrNotReader):
		return connect.CodePermissionDenied, true
	case errors.Is(err, app.ErrMaintainerOff):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, app.ErrUnknownProposal):
		return connect.CodeNotFound, true
	case errors.Is(err, app.ErrProposalDecided):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, portfolio.ErrStaleProposal):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, portfolio.ErrInvalidProposal):
		return connect.CodeFailedPrecondition, true
	}
	return 0, false
}

// pbTrigger converts a run's trigger.
func pbTrigger(t app.RunTrigger) portfoliov1.RunTrigger {
	switch t {
	case app.TriggerWeekly:
		return portfoliov1.RunTrigger_RUN_TRIGGER_WEEKLY
	case app.TriggerOwner:
		return portfoliov1.RunTrigger_RUN_TRIGGER_OWNER
	}
	return portfoliov1.RunTrigger_RUN_TRIGGER_UNSPECIFIED
}

// pbStatus converts a proposal's status.
func pbStatus(s app.ProposalStatus) portfoliov1.ProposalStatus {
	switch s {
	case app.ProposalPending:
		return portfoliov1.ProposalStatus_PROPOSAL_STATUS_PENDING
	case app.ProposalApplied:
		return portfoliov1.ProposalStatus_PROPOSAL_STATUS_APPLIED
	case app.ProposalDismissed:
		return portfoliov1.ProposalStatus_PROPOSAL_STATUS_DISMISSED
	case app.ProposalSuperseded:
		return portfoliov1.ProposalStatus_PROPOSAL_STATUS_SUPERSEDED
	}
	return portfoliov1.ProposalStatus_PROPOSAL_STATUS_UNSPECIFIED
}

// pbProposal converts a proposal with its changes.
func pbProposal(p *app.StoredProposal) *portfoliov1.Proposal {
	out := &portfoliov1.Proposal{
		Id: p.ID, Status: pbStatus(p.Status), CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339), Model: p.Model, Note: p.Note,
		Changes: make([]*portfoliov1.TargetChange, 0, len(p.Proposal.Changes)),
	}
	if !p.DecidedAt.IsZero() {
		out.DecidedAt = p.DecidedAt.UTC().Format(time.RFC3339)
	}
	for i := range p.Proposal.Changes {
		out.Changes = append(out.Changes, pbChange(&p.Proposal.Changes[i]))
	}
	return out
}

// pbChange converts one change; an index has no current weight or drift.
func pbChange(c *portfolio.Change) *portfoliov1.TargetChange {
	out := &portfoliov1.TargetChange{
		Target: c.Target, BeforePercent: c.Before.String(), AfterPercent: c.After.String(), Held: c.Held, Reason: c.Reason,
	}
	if c.Held {
		out.CurrentPercent, out.DriftPoints = c.Current.String(), c.Drift.String()
	}
	return out
}
