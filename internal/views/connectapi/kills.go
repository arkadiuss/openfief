package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/killing"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// errKillsFailed is what a caller sees of a failure the core logs.
var errKillsFailed = errors.New("internal error")

// NewKills returns the KillService's path and HTTP handler over kills, with callers
// in front of every call as in NewFiefs. No line it logs has any part of a signature.
func NewKills(kills *killing.Kills, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return viewsv1connect.NewKillServiceHandler(&killService{kills: kills, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(MaxRequestBytes))
}

// killService implements viewsv1connect.KillServiceHandler.
type killService struct {
	kills *killing.Kills
	log   *slog.Logger
}

func killerOf(m ownersRequest) killing.Caller {
	return killing.Caller{Origin: m.GetOrigin(), SessionToken: m.GetSessionToken()}
}

// ListKills returns the kills that stand.
func (s *killService) ListKills(ctx context.Context, req *connect.Request[viewsv1.ListKillsRequest]) (*connect.Response[viewsv1.ListKillsResponse], error) {
	got, clearing, err := s.kills.Standing(ctx, killerOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.ListKillsResponse{ClearingServed: clearing}
	for _, k := range got {
		out.Kills = append(out.Kills, &viewsv1.StandingKill{
			KillId: k.ID, Scope: pbKillScope(k.Scope), SleeveName: k.SleeveName, RecordedAt: timestamppb.New(k.At), Finished: k.Finished,
		})
	}
	return connect.NewResponse(out), nil
}

// PreviewKill says what a kill would stop now.
func (s *killService) PreviewKill(ctx context.Context, req *connect.Request[viewsv1.PreviewKillRequest]) (*connect.Response[viewsv1.PreviewKillResponse], error) {
	got, err := s.kills.Preview(ctx, killerOf(req.Msg), killScope(req.Msg.GetScope()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.PreviewKillResponse{SleeveName: got.SleeveName, Trading: got.Trading}
	for i := range got.Fiefs {
		f := &got.Fiefs[i]
		out.Fiefs = append(out.Fiefs, &viewsv1.KillFief{
			FiefId: f.ID, AgentId: f.Agent, SleeveId: f.Sleeve, SleeveName: f.SleeveName, State: pbState(f.State),
			OpenOrders: count(f.Orders.Open), OwnSales: count(f.Orders.OwnSales), OrdersUnknown: f.Orders.Unknown, Connected: f.Connected,
		})
	}
	return connect.NewResponse(out), nil
}

// BeginKill asks for the owner's signature.
func (s *killService) BeginKill(ctx context.Context, req *connect.Request[viewsv1.BeginKillRequest]) (*connect.Response[viewsv1.BeginKillResponse], error) {
	got, err := s.kills.Begin(ctx, killerOf(req.Msg), killScope(req.Msg.GetScope()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.BeginKillResponse{
		CeremonyId: got.ID, OptionsJson: string(got.Options), ExpiresAt: timestamppb.New(got.ExpiresAt),
	}), nil
}

// Kill kills what the signature is of.
func (s *killService) Kill(ctx context.Context, req *connect.Request[viewsv1.KillRequest]) (*connect.Response[viewsv1.KillResponse], error) {
	got, err := s.kills.Kill(ctx, killerOf(req.Msg), req.Msg.GetCeremonyId(), []byte(req.Msg.GetCredentialJson()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.KillResponse{
		Outcome: fiefWord[viewsv1.KillOutcome](viewsv1.KillOutcome_value, "KILL_OUTCOME_", string(got.Outcome)),
		Scope:   pbKillScope(got.Scope), KillId: got.ID, OtherOwnSales: count(got.OtherOwnSales), Trading: got.Trading,
	}
	for i := range got.Fiefs {
		f := &got.Fiefs[i]
		out.Fiefs = append(out.Fiefs, &viewsv1.KilledFief{
			FiefId: f.ID, State: pbState(f.State), OpenOrders: count(f.Orders.Open), OwnSales: count(f.Orders.OwnSales), OrdersUnknown: f.Orders.Unknown,
		})
	}
	return connect.NewResponse(out), nil
}

// AskKillClear puts clearing a kill before the owner.
func (s *killService) AskKillClear(ctx context.Context, req *connect.Request[viewsv1.AskKillClearRequest]) (*connect.Response[viewsv1.AskKillClearResponse], error) {
	id, err := s.kills.AskClear(ctx, killerOf(req.Msg), killScope(req.Msg.GetScope()), req.Msg.GetKillId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.AskKillClearResponse{ApprovalId: id}), nil
}

// fail maps err to its Connect error. What a caller sees quotes nothing of err.
func (s *killService) fail(ctx context.Context, err error) *connect.Error {
	switch {
	case errors.Is(err, killing.ErrNoSession):
		return connect.NewError(connect.CodeUnauthenticated, killing.ErrNoSession)
	case errors.Is(err, killing.ErrNotOwner):
		return connect.NewError(connect.CodePermissionDenied, killing.ErrNotOwner)
	case errors.Is(err, views.ErrInvalidKillScope):
		return connect.NewError(connect.CodeInvalidArgument, views.ErrInvalidKillScope)
	}
	for _, r := range killRefusals() {
		if errors.Is(err, r.class) {
			return s.refused(ctx, r)
		}
	}
	s.log.LogAttrs(ctx, slog.LevelError, "kill call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, errKillsFailed)
}

// killRefusal is an error of the use cases and the reason a caller is given for it.
type killRefusal struct {
	class  error
	reason viewsv1.KillRefusalReason
}

func killRefusals() []killRefusal {
	return []killRefusal{
		{killing.ErrNoPasskey, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NO_PASSKEY},
		{killing.ErrNotSigned, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NOT_SIGNED},
		{killing.ErrCeremonyOver, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CEREMONY_OVER},
		{killing.ErrChanged, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CHANGED},
		{killing.ErrUnfinished, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNFINISHED},
		{killing.ErrClearingNotServed, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CLEARING_NOT_SERVED},
	}
}

// refused returns the error of r with its reason as a detail.
func (s *killService) refused(ctx context.Context, r killRefusal) *connect.Error {
	s.log.LogAttrs(ctx, slog.LevelInfo, "kill call refused", slog.String("reason", r.reason.String()))
	out := connect.NewError(connect.CodeFailedPrecondition, r.class)
	detail, err := connect.NewErrorDetail(&viewsv1.KillRefused{Reason: r.reason})
	if err != nil {
		s.log.LogAttrs(ctx, slog.LevelError, "adding an error detail failed", slog.String("error", kernel.LogSafe(err)))
		return out
	}
	out.AddDetail(detail)
	return out
}

// pbKillScope returns s as the contract writes it.
func pbKillScope(s views.KillScope) *viewsv1.KillScope {
	return &viewsv1.KillScope{Kind: fiefWord[viewsv1.KillScopeKind](viewsv1.KillScopeKind_value, "KILL_SCOPE_KIND_", string(s.Kind)), Id: s.ID}
}

// killScope returns the scope m names. One of no kind this core knows has none, and is refused:
// it never becomes a kill of everything.
func killScope(m *viewsv1.KillScope) views.KillScope {
	out := views.KillScope{ID: m.GetId()}
	switch m.GetKind() {
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL:
		out.Kind = views.KillGlobal
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE:
		out.Kind = views.KillSleeve
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT:
		out.Kind = views.KillAgent
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_UNSPECIFIED:
	}
	return out
}

// count returns n as the contract writes it.
func count(n int) int32 { return int32(min(n, math.MaxInt32)) } //nolint:gosec // it is a count, and at most that
