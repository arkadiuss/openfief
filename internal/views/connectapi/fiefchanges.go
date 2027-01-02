package connectapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// NewFiefChanges returns the FiefChangeService's path and HTTP handler over changes, with callers in
// front of every call as in NewFiefs. No line it logs has any part of a signature or an amount.
func NewFiefChanges(changes *fiefchange.Changes, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return viewsv1connect.NewFiefChangeServiceHandler(&fiefChangeService{changes: changes, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(MaxRequestBytes))
}

// fiefChangeService implements viewsv1connect.FiefChangeServiceHandler.
type fiefChangeService struct {
	changes *fiefchange.Changes
	log     *slog.Logger
}

func changerOf(m ownersRequest) fiefchange.Caller {
	return fiefchange.Caller{Origin: m.GetOrigin(), SessionToken: m.GetSessionToken()}
}

// GetFiefChoices says what a new fief can be made of.
func (s *fiefChangeService) GetFiefChoices(ctx context.Context, req *connect.Request[viewsv1.GetFiefChoicesRequest]) (*connect.Response[viewsv1.GetFiefChoicesResponse], error) {
	if req.Msg.GetServedOnly() {
		if err := s.changes.Served(ctx, changerOf(req.Msg)); err != nil {
			return nil, s.fail(ctx, err)
		}
		return connect.NewResponse(&viewsv1.GetFiefChoicesResponse{ServesManual: s.changes.ServesManual()}), nil
	}
	got, err := s.changes.Choices(ctx, changerOf(req.Msg))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &viewsv1.GetFiefChoicesResponse{AgentIds: got.Agents, AgentsUnknown: got.AgentsUnknown, ServesManual: s.changes.ServesManual(), SuggestedDrawdownLimitPercent: got.SuggestedDrawdownLimit.String()}
	for _, t := range got.Theses {
		out.Theses = append(out.Theses, &viewsv1.FiefChoiceThesis{Id: t.ID, Statement: t.Statement})
	}
	for i := range got.Sleeves {
		of := &viewsv1.FiefChoiceSleeve{Id: got.Sleeves[i].ID, Name: got.Sleeves[i].Name}
		for _, a := range got.Sleeves[i].Accounts {
			of.Accounts = append(of.Accounts, &viewsv1.FiefChoiceAccount{
				Id: a.ID, Name: a.Name, Connected: a.Connected, Free: pbMonies(a.Free), FreeUnknown: a.FreeUnknown,
			})
		}
		out.Sleeves = append(out.Sleeves, of)
	}
	return connect.NewResponse(out), nil
}

// ProposeFief stores a new fief and the request for its approval.
func (s *fiefChangeService) ProposeFief(ctx context.Context, req *connect.Request[viewsv1.ProposeFiefRequest]) (*connect.Response[viewsv1.ProposeFiefResponse], error) {
	lease, err := moneyOf("lease", req.Msg.GetLease())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	on, err := conditionsOf(req.Msg.GetConditions())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := s.changes.Propose(ctx, changerOf(req.Msg), &views.FiefProposal{
		ID: req.Msg.GetFiefId(), Agent: req.Msg.GetAgentId(), Sleeve: req.Msg.GetSleeveId(), Thesis: req.Msg.GetThesisId(), Lease: lease, Conditions: *on,
	})
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.ProposeFiefResponse{ApprovalId: id}), nil
}

// AskFiefApproval asks for the approval of a proposed fief.
func (s *fiefChangeService) AskFiefApproval(ctx context.Context, req *connect.Request[viewsv1.AskFiefApprovalRequest]) (*connect.Response[viewsv1.AskFiefApprovalResponse], error) {
	on, err := conditionsOf(req.Msg.GetConditions())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := s.changes.AskApproval(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), on)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.AskFiefApprovalResponse{ApprovalId: id}), nil
}

// RejectFief closes a fief that is only proposed.
func (s *fiefChangeService) RejectFief(ctx context.Context, req *connect.Request[viewsv1.RejectFiefRequest]) (*connect.Response[viewsv1.RejectFiefResponse], error) {
	if err := s.changes.Reject(ctx, changerOf(req.Msg), req.Msg.GetFiefId()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.RejectFiefResponse{}), nil
}

// TakeBackFiefApproval takes the approval of a fief back that isn't active yet.
func (s *fiefChangeService) TakeBackFiefApproval(ctx context.Context, req *connect.Request[viewsv1.TakeBackFiefApprovalRequest]) (*connect.Response[viewsv1.TakeBackFiefApprovalResponse], error) {
	if err := s.changes.TakeBack(ctx, changerOf(req.Msg), req.Msg.GetFiefId()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.TakeBackFiefApprovalResponse{}), nil
}

// ChangeFiefLease asks for the approval of another lease.
func (s *fiefChangeService) ChangeFiefLease(ctx context.Context, req *connect.Request[viewsv1.ChangeFiefLeaseRequest]) (*connect.Response[viewsv1.ChangeFiefLeaseResponse], error) {
	to, err := moneyOf("lease", req.Msg.GetLease())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := s.changes.ChangeLease(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), to)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.ChangeFiefLeaseResponse{ApprovalId: id}), nil
}

// ChangeFiefMode sets a less autonomous mode, or asks for the approval of a more autonomous one.
func (s *fiefChangeService) ChangeFiefMode(ctx context.Context, req *connect.Request[viewsv1.ChangeFiefModeRequest]) (*connect.Response[viewsv1.ChangeFiefModeResponse], error) {
	to, err := modeOf(req.Msg.GetMode())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	got, err := s.changes.ChangeMode(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), to)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.ChangeFiefModeResponse{Changed: pbChanged(got)}), nil
}

// ChangeFiefRules tightens the rules, or asks for the approval of looser ones.
func (s *fiefChangeService) ChangeFiefRules(ctx context.Context, req *connect.Request[viewsv1.ChangeFiefRulesRequest]) (*connect.Response[viewsv1.ChangeFiefRulesResponse], error) {
	to, err := rulesOf(req.Msg.GetRules())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	got, err := s.changes.ChangeRules(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), int(req.Msg.GetSeenVersion()), to)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.ChangeFiefRulesResponse{Changed: pbChanged(got)}), nil
}

// ChangeFiefSettings tightens the settings, or asks for the approval of looser ones.
func (s *fiefChangeService) ChangeFiefSettings(ctx context.Context, req *connect.Request[viewsv1.ChangeFiefSettingsRequest]) (*connect.Response[viewsv1.ChangeFiefSettingsResponse], error) {
	to, err := settingsOf(req.Msg.GetSettings())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	seen, err := settingsOf(req.Msg.GetSeen())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	got, err := s.changes.ChangeSettings(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), seen, to)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.ChangeFiefSettingsResponse{Changed: pbChanged(got)}), nil
}

// AskFiefReapproval asks for the approval that makes a suspended fief active again.
func (s *fiefChangeService) AskFiefReapproval(ctx context.Context, req *connect.Request[viewsv1.AskFiefReapprovalRequest]) (*connect.Response[viewsv1.AskFiefReapprovalResponse], error) {
	mode, err := modeOf(req.Msg.GetMode())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	limit, err := decimalOf("drawdown_limit_percent", req.Msg.GetDrawdownLimitPercent())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := s.changes.AskReapproval(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), &views.FiefReapproval{Mode: mode, DrawdownLimit: limit, Restore: req.Msg.GetRestoreLease()})
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.AskFiefReapprovalResponse{ApprovalId: id}), nil
}

// BeginFiefRevocation asks for the owner's signature.
func (s *fiefChangeService) BeginFiefRevocation(ctx context.Context, req *connect.Request[viewsv1.BeginFiefRevocationRequest]) (*connect.Response[viewsv1.BeginFiefRevocationResponse], error) {
	got, err := s.changes.BeginRevocation(ctx, changerOf(req.Msg), req.Msg.GetFiefId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.BeginFiefRevocationResponse{
		CeremonyId: got.ID, OptionsJson: string(got.Options), ExpiresAt: timestamppb.New(got.ExpiresAt),
	}), nil
}

// RevokeFief revokes the fief that the signature is of.
func (s *fiefChangeService) RevokeFief(ctx context.Context, req *connect.Request[viewsv1.RevokeFiefRequest]) (*connect.Response[viewsv1.RevokeFiefResponse], error) {
	fief, err := s.changes.Revoke(ctx, changerOf(req.Msg), req.Msg.GetCeremonyId(), []byte(req.Msg.GetCredentialJson()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.RevokeFiefResponse{FiefId: fief}), nil
}

// CloseFief closes a fief that holds nothing.
func (s *fiefChangeService) CloseFief(ctx context.Context, req *connect.Request[viewsv1.CloseFiefRequest]) (*connect.Response[viewsv1.CloseFiefResponse], error) {
	if err := s.changes.Close(ctx, changerOf(req.Msg), req.Msg.GetFiefId()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.CloseFiefResponse{}), nil
}

// fail maps err to its Connect error. What a caller sees quotes nothing of err.
func (s *fiefChangeService) fail(ctx context.Context, err error) *connect.Error {
	for _, c := range []struct {
		class error
		code  connect.Code
	}{
		{fiefchange.ErrNoSession, connect.CodeUnauthenticated},
		{fiefchange.ErrNotOwner, connect.CodePermissionDenied},
		{fiefchange.ErrUnknownFief, connect.CodeNotFound},
		{fiefchange.ErrInvalid, connect.CodeInvalidArgument},
		{fiefchange.ErrNoCalendar, connect.CodeUnavailable},
	} {
		if errors.Is(err, c.class) {
			return connect.NewError(c.code, kernel.PublicTextOf(err))
		}
	}
	if by, ok := errors.AsType[*fiefchange.RefusedError](err); ok {
		return s.refused(ctx, by.PublicText(), &viewsv1.FiefChangeRefused{
			Reason: viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE, Rule: by.Rule, Later: by.Later,
		})
	}
	for _, r := range fiefChangeRefusals() {
		if errors.Is(err, r.class) {
			return s.refused(ctx, kernel.PublicTextOf(r.class), &viewsv1.FiefChangeRefused{Reason: r.reason})
		}
	}
	s.log.LogAttrs(ctx, slog.LevelError, "fief change failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// fiefChangeRefusal is an error of the use cases and the reason a caller is given for it.
type fiefChangeRefusal struct {
	class  error
	reason viewsv1.FiefChangeRefusalReason
}

func fiefChangeRefusals() []fiefChangeRefusal {
	return []fiefChangeRefusal{
		{fiefchange.ErrNotServed, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED},
		{fiefchange.ErrExists, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_EXISTS},
		{fiefchange.ErrLooserWhileSuspended, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_LOOSER_WHILE_SUSPENDED},
		{fiefchange.ErrAskedTooOften, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_ASKED_TOO_OFTEN},
		{fiefchange.ErrTooManyWait, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_TOO_MANY_WAIT},
		{fiefchange.ErrNotEmpty, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_EMPTY},
		{fiefchange.ErrNoPasskey, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NO_PASSKEY},
		{fiefchange.ErrNotSigned, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SIGNED},
		{fiefchange.ErrCeremonyOver, viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_CEREMONY_OVER},
	}
}

// refused returns the error of a refusal with why as its detail.
func (s *fiefChangeService) refused(ctx context.Context, says kernel.PublicText, why *viewsv1.FiefChangeRefused) *connect.Error {
	s.log.LogAttrs(ctx, slog.LevelInfo, "fief change refused", slog.String("reason", why.GetReason().String()), slog.String("rule", why.GetRule()))
	out := connect.NewError(connect.CodeFailedPrecondition, says)
	detail, err := connect.NewErrorDetail(why)
	if err != nil {
		s.log.LogAttrs(ctx, slog.LevelError, "adding an error detail failed", slog.String("error", kernel.LogSafe(err)))
		return out
	}
	out.AddDetail(detail)
	return out
}

// pbChanged returns what became of a change as the contract writes it.
func pbChanged(c views.FiefChanged) *viewsv1.FiefChanged {
	return &viewsv1.FiefChanged{ApprovalId: c.Approval, EndedOrders: count(c.EndedOrders), Suspended: c.Suspended}
}

// pbRules returns r as the contract writes it, nil for none.
func pbRules(r *views.FiefRules) *viewsv1.FiefRules {
	if r == nil {
		return nil
	}
	out := &viewsv1.FiefRules{
		MayBuy: r.MayBuy, MaySell: r.MaySell, LargestBuy: pbMoney(r.LargestBuy), ExpiresAt: pbStamp(r.Expires), BandPercent: r.BandPercent.String(),
		MaxOrders: count(r.MaxOrders), Window: durationpb.New(r.Window), MinTurnover: pbMoney(r.MinTurnover),
	}
	for _, in := range r.Instruments {
		out.Instruments = append(out.Instruments, pbTraded(in))
	}
	return out
}

// noValue reports the field of a request that holds none.
func noValue(field string, err error) error {
	if err != nil {
		return fmt.Errorf("%w: %s: %w", fiefchange.ErrInvalid, field, err)
	}
	return fmt.Errorf("%w: %s", fiefchange.ErrInvalid, field)
}

// moneyOf returns the amount in the field. What it may be is the fiefs' to check.
func moneyOf(field string, m *viewsv1.Money) (kernel.Money, error) {
	in, err := kernel.ParseCurrency(m.GetCurrency())
	if err != nil {
		return kernel.Money{}, noValue(field, err)
	}
	out, err := kernel.ParseMoney(m.GetAmount(), in)
	if err != nil {
		return kernel.Money{}, noValue(field, err)
	}
	return out, nil
}

func decimalOf(field, s string) (kernel.Decimal, error) {
	out, err := kernel.ParseDecimal(s)
	if err != nil {
		return kernel.Decimal{}, noValue(field, err)
	}
	return out, nil
}

// modeOf returns the fiefs' word for m.
func modeOf(m viewsv1.FiefMode) (string, error) {
	return wordOf("mode", viewsv1.FiefMode_name, "FIEF_MODE_", int32(m))
}

// wordOf returns the word of the fiefs context that the number n of an enum stands for, as fiefWord
// has it, and fails for one that is unspecified or that this core doesn't know.
func wordOf(field string, names map[int32]string, prefix string, n int32) (string, error) {
	name, ok := names[n]
	if !ok || n == 0 {
		return "", noValue(field, nil)
	}
	return strings.ToLower(strings.TrimPrefix(name, prefix)), nil
}

// timeOf returns the time, zero for none.
func timeOf(t *timestamppb.Timestamp) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.AsTime()
}

func conditionsOf(m *viewsv1.FiefConditions) (*views.FiefConditions, error) {
	mode, err := modeOf(m.GetMode())
	if err != nil {
		return nil, err
	}
	rules, err := rulesOf(m.GetRules())
	if err != nil {
		return nil, err
	}
	settings, err := settingsOf(m.GetSettings())
	if err != nil {
		return nil, err
	}
	return &views.FiefConditions{Account: ledger.AccountID(m.GetAccountId()), Mode: mode, Rules: *rules, Settings: *settings}, nil
}

func settingsOf(m *viewsv1.FiefSettings) (*views.FiefSettings, error) {
	gains, err := wordOf("gains", viewsv1.FiefGains_name, "FIEF_GAINS_", int32(m.GetGains()))
	if err != nil {
		return nil, err
	}
	out := &views.FiefSettings{Gains: gains}
	if out.DrawdownLimit, err = decimalOf("drawdown_limit_percent", m.GetDrawdownLimitPercent()); err != nil {
		return nil, err
	}
	if m.GetCeiling() == nil {
		return out, nil
	}
	if out.Ceiling, err = moneyOf("ceiling", m.GetCeiling()); err != nil {
		return nil, err
	}
	return out, nil
}

func rulesOf(m *viewsv1.FiefRules) (*views.FiefRules, error) {
	out := &views.FiefRules{
		MayBuy: m.GetMayBuy(), MaySell: m.GetMaySell(), Expires: timeOf(m.GetExpiresAt()), MaxOrders: int(m.GetMaxOrders()), Window: m.GetWindow().AsDuration(),
	}
	for _, in := range m.GetInstruments() {
		isin, err := ledger.ParseISIN(in.GetIsin())
		if err != nil {
			return nil, noValue("instruments", err)
		}
		out.Instruments = append(out.Instruments, ledger.Instrument{ISIN: isin, Symbol: in.GetSymbol()})
	}
	var err error
	if out.LargestBuy, err = moneyOf("largest_buy", m.GetLargestBuy()); err != nil {
		return nil, err
	}
	if out.BandPercent, err = decimalOf("band_percent", m.GetBandPercent()); err != nil {
		return nil, err
	}
	if out.MinTurnover, err = moneyOf("min_turnover", m.GetMinTurnover()); err != nil {
		return nil, err
	}
	return out, nil
}
