package ui

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// revokeCeremony is the ceremony of the fake core that revokes a fief.
const revokeCeremony = "c-revoke"

// fakeChanges is an in-memory FiefChangeService over the made-up fiefs, off until serves is set. It
// asks for every change, or does what holds has it do at once, and keeps what it was asked.
type fakeChanges struct {
	viewsv1connect.UnimplementedFiefChangeServiceHandler

	fiefs *fakeFiefs

	mu sync.Mutex
	// serves reports that it takes changes, and choices is what a fief can be made of.
	serves  bool
	choices *viewsv1.GetFiefChoicesResponse
	// asked are the requests that came through, in order.
	asked []proto.Message
	// holds is the answer to a change of the mode, the rules or the settings; nil asks for its approval.
	holds *viewsv1.FiefChanged
	// refuses is what every change answers when set, and servedErr what asking whether it serves does.
	refuses, servedErr error
	// meanwhile is the state the fief of a refused change came to, unspecified for the one it has.
	meanwhile viewsv1.FiefState
	// revoking is the fief of the ceremony that is open.
	revoking string
}

// refusedChange is the core's error for a change it didn't make.
func refusedChange(why *viewsv1.FiefChangeRefused) error {
	err := connect.NewError(connect.CodeFailedPrecondition, errNothingDone)
	d, detailErr := connect.NewErrorDetail(why)
	if detailErr != nil {
		return detailErr //nolint:wrapcheck // the test fails on it
	}
	err.AddDetail(d)
	return err //nolint:wrapcheck // it is the core's answer
}

// ruleRefuses is that error for a rule.
func ruleRefuses(rule, later string) error {
	return refusedChange(&viewsv1.FiefChangeRefused{Reason: viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE, Rule: rule, Later: later})
}

func reasonRefuses(reason viewsv1.FiefChangeRefusalReason) error {
	return refusedChange(&viewsv1.FiefChangeRefused{Reason: reason})
}

// madeUpRules are rules for two instruments nobody trades.
func madeUpRules() *viewsv1.FiefRules {
	return &viewsv1.FiefRules{
		Instruments: []*viewsv1.Instrument{{Isin: "XS0000000009", Symbol: "SYNF"}, {Isin: "XS0000000017", Symbol: "SYNB"}},
		MayBuy:      true, MaySell: true, LargestBuy: eur("500"), BandPercent: "5", MaxOrders: 10, Window: durationpb.New(ruleDay), MinTurnover: eur("20000"),
		ExpiresAt: timestamppb.New(time.Date(2026, 9, 30, 17, 0, 0, 0, time.UTC)),
	}
}

func (f *fakeChanges) GetFiefChoices(_ context.Context, r *connect.Request[viewsv1.GetFiefChoicesRequest]) (*connect.Response[viewsv1.GetFiefChoicesResponse], error) {
	if err := f.admit(r.Header(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.servedErr != nil {
		return nil, f.servedErr
	}
	if r.Msg.GetServedOnly() {
		return connect.NewResponse(&viewsv1.GetFiefChoicesResponse{ServesManual: f.choices.GetServesManual()}), nil
	}
	return connect.NewResponse(f.choices), nil
}

func (f *fakeChanges) ProposeFief(_ context.Context, r *connect.Request[viewsv1.ProposeFiefRequest]) (*connect.Response[viewsv1.ProposeFiefResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ProposeFiefResponse{ApprovalId: waitingID}), nil
}

func (f *fakeChanges) AskFiefApproval(_ context.Context, r *connect.Request[viewsv1.AskFiefApprovalRequest]) (*connect.Response[viewsv1.AskFiefApprovalResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.AskFiefApprovalResponse{ApprovalId: waitingID}), nil
}

func (f *fakeChanges) RejectFief(_ context.Context, r *connect.Request[viewsv1.RejectFiefRequest]) (*connect.Response[viewsv1.RejectFiefResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	f.becomes(r.Msg.GetFiefId(), viewsv1.FiefState_FIEF_STATE_CLOSED)
	return connect.NewResponse(&viewsv1.RejectFiefResponse{}), nil
}

func (f *fakeChanges) TakeBackFiefApproval(_ context.Context, r *connect.Request[viewsv1.TakeBackFiefApprovalRequest]) (*connect.Response[viewsv1.TakeBackFiefApprovalResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	f.becomes(r.Msg.GetFiefId(), viewsv1.FiefState_FIEF_STATE_PROPOSED)
	return connect.NewResponse(&viewsv1.TakeBackFiefApprovalResponse{}), nil
}

func (f *fakeChanges) ChangeFiefLease(_ context.Context, r *connect.Request[viewsv1.ChangeFiefLeaseRequest]) (*connect.Response[viewsv1.ChangeFiefLeaseResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ChangeFiefLeaseResponse{ApprovalId: waitingID}), nil
}

func (f *fakeChanges) ChangeFiefMode(_ context.Context, r *connect.Request[viewsv1.ChangeFiefModeRequest]) (*connect.Response[viewsv1.ChangeFiefModeResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	if f.holds != nil {
		f.fiefOf(r.Msg.GetFiefId()).Mode = r.Msg.GetMode()
	}
	return connect.NewResponse(&viewsv1.ChangeFiefModeResponse{Changed: f.did()}), nil
}

func (f *fakeChanges) ChangeFiefRules(_ context.Context, r *connect.Request[viewsv1.ChangeFiefRulesRequest]) (*connect.Response[viewsv1.ChangeFiefRulesResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		if f.meanwhile != viewsv1.FiefState_FIEF_STATE_UNSPECIFIED {
			f.becomes(r.Msg.GetFiefId(), f.meanwhile)
		}
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ChangeFiefRulesResponse{Changed: f.did()}), nil
}

func (f *fakeChanges) ChangeFiefSettings(_ context.Context, r *connect.Request[viewsv1.ChangeFiefSettingsRequest]) (*connect.Response[viewsv1.ChangeFiefSettingsResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	if f.holds.GetSuspended() {
		f.becomes(r.Msg.GetFiefId(), viewsv1.FiefState_FIEF_STATE_SUSPENDED)
	}
	return connect.NewResponse(&viewsv1.ChangeFiefSettingsResponse{Changed: f.did()}), nil
}

func (f *fakeChanges) AskFiefReapproval(_ context.Context, r *connect.Request[viewsv1.AskFiefReapprovalRequest]) (*connect.Response[viewsv1.AskFiefReapprovalResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.AskFiefReapprovalResponse{ApprovalId: waitingID}), nil
}

func (f *fakeChanges) BeginFiefRevocation(_ context.Context, r *connect.Request[viewsv1.BeginFiefRevocationRequest]) (*connect.Response[viewsv1.BeginFiefRevocationResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	f.revoking = r.Msg.GetFiefId()
	return connect.NewResponse(&viewsv1.BeginFiefRevocationResponse{CeremonyId: revokeCeremony, OptionsJson: checkOptions, ExpiresAt: timestamppb.Now()}), nil
}

func (f *fakeChanges) RevokeFief(_ context.Context, r *connect.Request[viewsv1.RevokeFiefRequest]) (*connect.Response[viewsv1.RevokeFiefResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	id := f.revoking
	f.revoking = ""
	if id == "" || r.Msg.GetCeremonyId() != revokeCeremony || r.Msg.GetCredentialJson() == "" {
		return nil, reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_CEREMONY_OVER)
	}
	f.becomes(id, viewsv1.FiefState_FIEF_STATE_REVOKED)
	return connect.NewResponse(&viewsv1.RevokeFiefResponse{FiefId: id}), nil
}

func (f *fakeChanges) CloseFief(_ context.Context, r *connect.Request[viewsv1.CloseFiefRequest]) (*connect.Response[viewsv1.CloseFiefResponse], error) {
	if err := f.take(r.Header(), r.Msg); err != nil {
		return nil, err
	}
	f.becomes(r.Msg.GetFiefId(), viewsv1.FiefState_FIEF_STATE_CLOSED)
	return connect.NewResponse(&viewsv1.CloseFiefResponse{}), nil
}

// useChanges has the core take changes, with one of each to choose from.
func (f *fakeChanges) useChanges() {
	f.serves = true
	f.choices = &viewsv1.GetFiefChoicesResponse{
		Theses:   []*viewsv1.FiefChoiceThesis{{Id: "thesis-one", Statement: "Synthetic Fund keeps compounding, and its fees\u200b stay low."}},
		AgentIds: []string{"agent-forest"}, SuggestedDrawdownLimitPercent: "20",
		Sleeves: []*viewsv1.FiefChoiceSleeve{{Id: "sleeve-offensive", Name: "Offensive", Accounts: []*viewsv1.FiefChoiceAccount{
			{Id: accountID, Name: "Agents EUR", Connected: true, Free: []*viewsv1.Money{eur("2400.00")}},
		}}},
	}
	for _, fief := range f.fiefs.fiefs {
		if fief.GetId() == activeFiefID || fief.GetId() == suspendedFiefID {
			fief.Rules, fief.RulesVersion, fief.Connected = madeUpRules(), 3, true
			open := int32(3)
			fief.OpenOrders = &open
		}
	}
}

// ofOwner is a request with the owner's session.
type ofOwner interface {
	proto.Message
	GetSessionToken() string
}

// take keeps the request, or returns why the core doesn't do it.
func (f *fakeChanges) take(h http.Header, m ofOwner) error {
	if err := f.admit(h, m.GetSessionToken()); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, m)
	return f.refuses
}

func (f *fakeChanges) admit(h http.Header, token string) error {
	if h.Get("Authorization") != "Bearer "+pluginToken {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	if _, err := scopeOf(token); err != nil {
		return err
	}
	if err := owner(token); err != nil {
		return err
	}
	if !f.serves {
		return reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED)
	}
	return nil
}

// did is the answer to a change that may hold at once.
func (f *fakeChanges) did() *viewsv1.FiefChanged {
	if f.holds != nil {
		return f.holds
	}
	return &viewsv1.FiefChanged{ApprovalId: waitingID}
}

func (f *fakeChanges) fiefOf(id string) *viewsv1.Fief {
	i := slices.IndexFunc(f.fiefs.fiefs, func(x *viewsv1.Fief) bool { return x.GetId() == id })
	return f.fiefs.fiefs[i]
}

func (f *fakeChanges) becomes(id string, s viewsv1.FiefState) { f.fiefOf(id).State = s }

// last is the request that came last, nil before one.
func (f *fakeChanges) last() proto.Message { //nolint:ireturn // any of the service's requests
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.asked) == 0 {
		return nil
	}
	return f.asked[len(f.asked)-1]
}
