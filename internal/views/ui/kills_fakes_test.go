package ui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// errNothingDone is why the fake core did nothing.
var errNothingDone = errors.New("nothing was done")

// fakeKills is an in-memory KillService over the made-up fiefs. It takes any credential that isn't
// empty as a signature, once for each ceremony.
type fakeKills struct {
	viewsv1connect.UnimplementedKillServiceHandler

	fiefs *fakeFiefs

	mu    sync.Mutex
	kills []*viewsv1.StandingKill
	// begun is the scope of the ceremony that is open, by its ID.
	begun map[string]*viewsv1.KillScope
	// calls are the methods called with their scope.
	calls []string
	// noTrading and clearing are of the core: whether its trading is off and whether it clears kills.
	noTrading, clearing bool
	// outcome is what comes of a kill, done when unset. silent has it run and the answer get lost.
	outcome viewsv1.KillOutcome
	silent  bool
	// unnumbered has the answer to a kill name no number.
	unnumbered bool
	// refuses is why BeginKill, Kill and AskKillClear do nothing when set, and listErr and
	// previewErr what the reads answer.
	refuses             viewsv1.KillRefusalReason
	listErr, previewErr error
}

func (f *fakeKills) ListKills(_ context.Context, r *connect.Request[viewsv1.ListKillsRequest]) (*connect.Response[viewsv1.ListKillsResponse], error) {
	if err := f.admit("ListKills", r.Header().Get("Authorization"), r.Msg.GetSessionToken(), nil); err != nil {
		return nil, err
	}
	if f.listErr != nil {
		return nil, f.listErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return connect.NewResponse(&viewsv1.ListKillsResponse{Kills: slices.Clone(f.kills), ClearingServed: f.clearing}), nil
}

func (f *fakeKills) PreviewKill(_ context.Context, r *connect.Request[viewsv1.PreviewKillRequest]) (*connect.Response[viewsv1.PreviewKillResponse], error) {
	scope := r.Msg.GetScope()
	if err := f.admit("PreviewKill", r.Header().Get("Authorization"), r.Msg.GetSessionToken(), scope); err != nil {
		return nil, err
	}
	if f.previewErr != nil {
		return nil, f.previewErr
	}
	out := &viewsv1.PreviewKillResponse{Trading: !f.noTrading}
	for _, fief := range f.fiefs.fiefs {
		if !inKill(scope, fief) || (fief.GetState() == viewsv1.FiefState_FIEF_STATE_REVOKED) {
			continue
		}
		if scope.GetKind() == viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE {
			out.SleeveName = fief.GetSleeveName()
		}
		out.Fiefs = append(out.Fiefs, f.reached(fief))
	}
	return connect.NewResponse(out), nil
}

func (f *fakeKills) BeginKill(_ context.Context, r *connect.Request[viewsv1.BeginKillRequest]) (*connect.Response[viewsv1.BeginKillResponse], error) {
	if err := f.admit("BeginKill", r.Header().Get("Authorization"), r.Msg.GetSessionToken(), r.Msg.GetScope()); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.begun = map[string]*viewsv1.KillScope{"c-kill": r.Msg.GetScope()}
	return connect.NewResponse(&viewsv1.BeginKillResponse{CeremonyId: "c-kill", OptionsJson: checkOptions, ExpiresAt: timestamppb.Now()}), nil
}

func (f *fakeKills) Kill(_ context.Context, r *connect.Request[viewsv1.KillRequest]) (*connect.Response[viewsv1.KillResponse], error) {
	f.mu.Lock()
	scope := f.begun[r.Msg.GetCeremonyId()]
	delete(f.begun, r.Msg.GetCeremonyId())
	f.mu.Unlock()
	if err := f.admit("Kill", r.Header().Get("Authorization"), r.Msg.GetSessionToken(), scope); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	if scope == nil || r.Msg.GetCredentialJson() == "" {
		return nil, codeErr(connect.CodeInvalidArgument, errNothingDone)
	}
	out := &viewsv1.KillResponse{Outcome: f.outcome, Scope: scope, Trading: !f.noTrading}
	if out.GetOutcome() == viewsv1.KillOutcome_KILL_OUTCOME_UNSPECIFIED {
		out.Outcome = viewsv1.KillOutcome_KILL_OUTCOME_DONE
	}
	if out.GetOutcome() != viewsv1.KillOutcome_KILL_OUTCOME_NOT_RECORDED {
		out.KillId = f.stands(scope.GetKind(), scope.GetId(), "", out.GetOutcome() == viewsv1.KillOutcome_KILL_OUTCOME_DONE)
	}
	if f.unnumbered {
		out.KillId = 0
	}
	if f.silent {
		return nil, codeErr(connect.CodeUnavailable, nil)
	}
	return connect.NewResponse(out), nil
}

func (f *fakeKills) AskKillClear(_ context.Context, r *connect.Request[viewsv1.AskKillClearRequest]) (*connect.Response[viewsv1.AskKillClearResponse], error) {
	if err := f.admit("AskKillClear", r.Header().Get("Authorization"), r.Msg.GetSessionToken(), r.Msg.GetScope()); err != nil {
		return nil, err
	}
	if err := f.refusal(); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.AskKillClearResponse{ApprovalId: waitingID}), nil
}

func (f *fakeKills) admit(method, authorization, token string, scope *viewsv1.KillScope) error {
	f.mu.Lock()
	f.calls = append(f.calls, strings.TrimSpace(method+" "+strings.TrimPrefix(scope.GetKind().String(), "KILL_SCOPE_KIND_")+" "+scope.GetId()))
	f.mu.Unlock()
	if authorization != "Bearer "+pluginToken {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	if _, err := scopeOf(token); err != nil {
		return err
	}
	return owner(token)
}

// called returns the calls of the methods, in order.
func (f *fakeKills) called(methods ...string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.calls {
		if method, _, _ := strings.Cut(c, " "); slices.Contains(methods, method) {
			out = append(out, c)
		}
	}
	return out
}

func (f *fakeKills) refusal() error {
	if f.refuses == viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNSPECIFIED {
		return nil
	}
	err := connect.NewError(connect.CodeFailedPrecondition, errNothingDone)
	detail, detailErr := connect.NewErrorDetail(&viewsv1.KillRefused{Reason: f.refuses})
	if detailErr != nil {
		return detailErr //nolint:wrapcheck // a test's
	}
	err.AddDetail(detail)
	return err //nolint:wrapcheck // the fake is the core here
}

// stands adds a kill that stands.
func (f *fakeKills) stands(kind viewsv1.KillScopeKind, id, sleeve string, finished bool) int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := int64(len(f.kills) + 1)
	f.kills = append(f.kills, &viewsv1.StandingKill{
		KillId: n, Scope: &viewsv1.KillScope{Kind: kind, Id: id}, SleeveName: sleeve, RecordedAt: fiefTime(100 + int(n)), Finished: finished,
	})
	return n
}

// killed reports whether a finished kill stands over the fief.
func (f *fakeKills) killed(fief *viewsv1.Fief) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.ContainsFunc(f.kills, func(k *viewsv1.StandingKill) bool { return k.GetFinished() && inKill(k.GetScope(), fief) })
}

// reached is the fief as a kill finds it.
func (f *fakeKills) reached(fief *viewsv1.Fief) *viewsv1.KillFief {
	reached := &viewsv1.KillFief{
		FiefId: fief.GetId(), AgentId: fief.GetAgentId(), SleeveId: fief.GetSleeveId(), SleeveName: fief.GetSleeveName(), State: fief.GetState(),
		OrdersUnknown: fief.GetUnreadable(), Connected: fief.GetMode() != viewsv1.FiefMode_FIEF_MODE_MANUAL,
	}
	switch fief.GetId() {
	case activeFiefID:
		reached.OpenOrders = 2
	case suspendedFiefID:
		reached.OwnSales = 1
	case manualFiefID:
		reached.OpenOrders = 1
	}
	if f.killed(fief) && fief.GetState() == viewsv1.FiefState_FIEF_STATE_ACTIVE {
		reached.State, reached.OpenOrders = viewsv1.FiefState_FIEF_STATE_SUSPENDED, 0
	}
	return reached
}

// inKill reports whether a kill of the scope reaches the fief; one that can't be read may be anyone's.
func inKill(scope *viewsv1.KillScope, fief *viewsv1.Fief) bool {
	switch scope.GetKind() {
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT:
		return fief.GetAgentId() == scope.GetId()
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE:
		return fief.GetSleeveId() == scope.GetId()
	case viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL, viewsv1.KillScopeKind_KILL_SCOPE_KIND_UNSPECIFIED:
	}
	return true
}
