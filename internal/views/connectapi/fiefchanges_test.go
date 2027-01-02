package connectapi_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// changePorts are the FiefChangeService's ports: they keep what they were asked last, and answer with
// what is set, or with the error every call returns.
type changePorts struct {
	unserved bool
	manual   bool
	choices  views.FiefChoices
	changed  views.FiefChanged
	wakes    views.FiefWakeSettings
	err      error

	// asked are the names of the calls, and got what the last one was given.
	asked []string
	got   []any
	// ended is whether the caller's context was over when it revoked.
	ended bool
}

func (p *changePorts) OwnerSession(_ context.Context, _, token string) (string, error) {
	switch token {
	case "":
		return "", fiefchange.ErrNoSession
	case "viewer":
		return "", fiefchange.ErrNotOwner
	}
	return "session-of-" + token, nil
}

func (p *changePorts) Served() bool { return !p.unserved }

func (p *changePorts) ServesManual() bool { return p.manual }

func (p *changePorts) Choices(context.Context) (views.FiefChoices, error) {
	return p.choices, p.took("choices")
}

func (p *changePorts) Propose(_ context.Context, session string, f *views.FiefProposal) (string, error) {
	return "approval", p.took("propose", session, *f)
}

func (p *changePorts) AskApproval(_ context.Context, session, fief string, on *views.FiefConditions) (string, error) {
	return "approval", p.took("ask", session, fief, *on)
}

func (p *changePorts) Reject(_ context.Context, session, fief string) error {
	return p.took("reject", session, fief)
}

func (p *changePorts) TakeBack(_ context.Context, session, fief string) error {
	return p.took("take back", session, fief)
}

func (p *changePorts) ChangeLease(_ context.Context, session, fief string, to kernel.Money) (string, error) {
	return "approval", p.took("lease", session, fief, to)
}

func (p *changePorts) ChangeMode(_ context.Context, session, fief, to string) (views.FiefChanged, error) {
	return p.changed, p.took("mode", session, fief, to)
}

func (p *changePorts) ChangeRules(_ context.Context, session, fief string, seen int, to *views.FiefRules) (views.FiefChanged, error) {
	return p.changed, p.took("rules", session, fief, seen, *to)
}

func (p *changePorts) ChangeSettings(_ context.Context, session, fief string, seen, to *views.FiefSettings) (views.FiefChanged, error) {
	return p.changed, p.took("settings", session, fief, *seen, *to)
}

func (p *changePorts) AskReapproval(_ context.Context, session, fief string, on *views.FiefReapproval) (string, error) {
	return "approval", p.took("again", session, fief, *on)
}

func (p *changePorts) BeginRevocation(_ context.Context, by fiefchange.Caller, fief string) (fiefchange.Ceremony, error) {
	return fiefchange.Ceremony{ID: "ceremony", Options: []byte("{}"), ExpiresAt: changedAt()}, p.took("begin", by, fief)
}

func (p *changePorts) Revoke(ctx context.Context, by fiefchange.Caller, ceremony string, credential []byte) (string, error) {
	p.ended = ctx.Err() != nil
	return "fief-1", p.took("revoke", by, ceremony, string(credential))
}

func (p *changePorts) WakeSettings(_ context.Context, fief string) (views.FiefWakeSettings, error) {
	return p.wakes, p.took("wake settings", fief)
}

func (p *changePorts) SetWakeSettings(_ context.Context, session, fief string, on *views.FiefWakeChange) error {
	return p.took("set wake settings", session, fief, *on)
}

func (p *changePorts) Close(_ context.Context, session, fief string) error {
	return p.took("close", session, fief)
}

func (p *changePorts) took(call string, with ...any) error {
	p.asked, p.got = append(p.asked, call), with
	return p.err
}

func changedAt() time.Time { return time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC) }

func changeClient(t *testing.T, p *changePorts, log *bytes.Buffer) viewsv1connect.FiefChangeServiceClient { //nolint:ireturn // the generated client is an interface
	t.Helper()
	through := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc { return next })
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewFiefChanges(fiefchange.New(p, p), through, slog.New(slog.NewTextHandler(log, nil))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return viewsv1connect.NewFiefChangeServiceClient(srv.Client(), srv.URL)
}

func zlotys(amount string) *viewsv1.Money { return &viewsv1.Money{Amount: amount, Currency: "PLN"} }

func someRules() *viewsv1.FiefRules {
	return &viewsv1.FiefRules{
		Instruments: []*viewsv1.Instrument{{Isin: "XSSIMU000013", Symbol: "SIM1"}}, MayBuy: true, LargestBuy: zlotys("12345.67"), ExpiresAt: timestamppb.New(changedAt()),
		BandPercent: "5", MaxOrders: 10, Window: durationpb.New(24 * time.Hour), MinTurnover: zlotys("1000"),
	}
}

func someSettings() *viewsv1.FiefSettings {
	return &viewsv1.FiefSettings{Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: zlotys("9000"), DrawdownLimitPercent: "20"}
}

func someConditions() *viewsv1.FiefConditions {
	return &viewsv1.FiefConditions{AccountId: "account-1", Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Rules: someRules(), Settings: someSettings()}
}

// coreRules are someRules as the core gets them, and so are the next two.
func coreRules(t *testing.T) views.FiefRules {
	t.Helper()
	isin, err := ledger.ParseISIN("XSSIMU000013")
	if err != nil {
		t.Fatal(err)
	}
	return views.FiefRules{
		Instruments: []ledger.Instrument{{ISIN: isin, Symbol: "SIM1"}}, MayBuy: true, LargestBuy: money(t, "12345.67", "PLN"), Expires: changedAt(),
		BandPercent: kernel.NewDecimal(5, 0), MaxOrders: 10, Window: 24 * time.Hour, MinTurnover: money(t, "1000", "PLN"),
	}
}

func coreSettings(t *testing.T) views.FiefSettings {
	t.Helper()
	return views.FiefSettings{Gains: "compound", Ceiling: money(t, "9000", "PLN"), DrawdownLimit: kernel.NewDecimal(20, 0)}
}

func coreConditions(t *testing.T) views.FiefConditions {
	t.Helper()
	return views.FiefConditions{Account: "account-1", Mode: "approve_each", Rules: coreRules(t), Settings: coreSettings(t)}
}

// changeCall is a call of the service in a session: what the core is asked by it, and what it answers.
type changeCall struct {
	do    func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, session string) (proto.Message, error)
	asks  string
	given []any
	says  proto.Message
}

// msgOf returns the message of an answer, nil with an error.
func msgOf[T any, M interface { //nolint:ireturn // any answer of the service
	*T
	proto.Message
}](r *connect.Response[T], err error) (proto.Message, error) {
	if err != nil {
		return nil, err
	}
	return M(r.Msg), nil
}

func changeCalls(t *testing.T) map[string]changeCall {
	t.Helper()
	const fief, by = "fief-1", "session-of-owner"
	caller := fiefchange.Caller{Origin: "o", SessionToken: "owner"}
	changed := &viewsv1.FiefChanged{EndedOrders: 2, Suspended: true}
	return map[string]changeCall{
		"GetFiefChoices": {asks: "choices", says: &viewsv1.GetFiefChoicesResponse{SuggestedDrawdownLimitPercent: "0"}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.GetFiefChoices(ctx, connect.NewRequest(&viewsv1.GetFiefChoicesRequest{Origin: "o", SessionToken: s})))
		}},
		"ProposeFief": {
			asks: "propose", says: &viewsv1.ProposeFiefResponse{ApprovalId: "approval"},
			given: []any{by, views.FiefProposal{ID: fief, Agent: "agent-1", Sleeve: "sleeve-1", Thesis: "thesis-1", Lease: money(t, "5000", "PLN"), Conditions: coreConditions(t)}},
			do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
				return msgOf(c.ProposeFief(ctx, connect.NewRequest(&viewsv1.ProposeFiefRequest{
					Origin: "o", SessionToken: s, FiefId: fief, AgentId: "agent-1", SleeveId: "sleeve-1", ThesisId: "thesis-1", Lease: zlotys("5000"), Conditions: someConditions(),
				})))
			},
		},
		"AskFiefApproval": {asks: "ask", given: []any{by, fief, coreConditions(t)}, says: &viewsv1.AskFiefApprovalResponse{ApprovalId: "approval"}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.AskFiefApproval(ctx, connect.NewRequest(&viewsv1.AskFiefApprovalRequest{Origin: "o", SessionToken: s, FiefId: fief, Conditions: someConditions()})))
		}},
		"RejectFief": {asks: "reject", given: []any{by, fief}, says: &viewsv1.RejectFiefResponse{}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.RejectFief(ctx, connect.NewRequest(&viewsv1.RejectFiefRequest{Origin: "o", SessionToken: s, FiefId: fief})))
		}},
		"TakeBackFiefApproval": {asks: "take back", given: []any{by, fief}, says: &viewsv1.TakeBackFiefApprovalResponse{}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.TakeBackFiefApproval(ctx, connect.NewRequest(&viewsv1.TakeBackFiefApprovalRequest{Origin: "o", SessionToken: s, FiefId: fief})))
		}},
		"ChangeFiefLease": {asks: "lease", given: []any{by, fief, money(t, "6000", "PLN")}, says: &viewsv1.ChangeFiefLeaseResponse{ApprovalId: "approval"}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.ChangeFiefLease(ctx, connect.NewRequest(&viewsv1.ChangeFiefLeaseRequest{Origin: "o", SessionToken: s, FiefId: fief, Lease: zlotys("6000")})))
		}},
		"ChangeFiefMode": {asks: "mode", given: []any{by, fief, "draft_only"}, says: &viewsv1.ChangeFiefModeResponse{Changed: changed}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.ChangeFiefMode(ctx, connect.NewRequest(&viewsv1.ChangeFiefModeRequest{Origin: "o", SessionToken: s, FiefId: fief, Mode: viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY})))
		}},
		"ChangeFiefRules": {asks: "rules", given: []any{by, fief, 3, coreRules(t)}, says: &viewsv1.ChangeFiefRulesResponse{Changed: changed}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.ChangeFiefRules(ctx, connect.NewRequest(&viewsv1.ChangeFiefRulesRequest{Origin: "o", SessionToken: s, FiefId: fief, SeenVersion: 3, Rules: someRules()})))
		}},
		"ChangeFiefSettings": {asks: "settings", given: []any{by, fief, views.FiefSettings{Gains: "sweep", DrawdownLimit: kernel.NewDecimal(20, 0)}, coreSettings(t)}, says: &viewsv1.ChangeFiefSettingsResponse{Changed: changed}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.ChangeFiefSettings(ctx, connect.NewRequest(&viewsv1.ChangeFiefSettingsRequest{Origin: "o", SessionToken: s, FiefId: fief, Settings: someSettings(), Seen: &viewsv1.FiefSettings{Gains: viewsv1.FiefGains_FIEF_GAINS_SWEEP, DrawdownLimitPercent: "20"}})))
		}},
		"AskFiefReapproval": {
			asks: "again", says: &viewsv1.AskFiefReapprovalResponse{ApprovalId: "approval"},
			given: []any{by, fief, views.FiefReapproval{Mode: "approve_each", DrawdownLimit: kernel.NewDecimal(30, 0), Restore: true}},
			do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
				return msgOf(c.AskFiefReapproval(ctx, connect.NewRequest(&viewsv1.AskFiefReapprovalRequest{
					Origin: "o", SessionToken: s, FiefId: fief, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, DrawdownLimitPercent: "30", RestoreLease: true,
				})))
			},
		},
		"BeginFiefRevocation": {
			asks: "begin", given: []any{caller, fief}, says: &viewsv1.BeginFiefRevocationResponse{CeremonyId: "ceremony", OptionsJson: "{}", ExpiresAt: timestamppb.New(changedAt())},
			do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
				return msgOf(c.BeginFiefRevocation(ctx, connect.NewRequest(&viewsv1.BeginFiefRevocationRequest{Origin: "o", SessionToken: s, FiefId: fief})))
			},
		},
		"RevokeFief": {asks: "revoke", given: []any{caller, "ceremony", theCredential}, says: &viewsv1.RevokeFiefResponse{FiefId: fief}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.RevokeFief(ctx, connect.NewRequest(&viewsv1.RevokeFiefRequest{Origin: "o", SessionToken: s, CeremonyId: "ceremony", CredentialJson: theCredential})))
		}},
		"GetFiefWakeSettings": {asks: "wake settings", given: []any{fief}, says: wakeSettingsAnswer(), do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.GetFiefWakeSettings(ctx, connect.NewRequest(&viewsv1.GetFiefWakeSettingsRequest{Origin: "o", SessionToken: s, FiefId: fief})))
		}},
		"SetFiefWakeSettings": {
			asks: "set wake settings", given: []any{by, fief, theWakeChange()}, says: &viewsv1.SetFiefWakeSettingsResponse{},
			do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
				eventWakes := int32(0)
				return msgOf(c.SetFiefWakeSettings(ctx, connect.NewRequest(&viewsv1.SetFiefWakeSettingsRequest{
					Origin: "o", SessionToken: s, FiefId: fief, EventWakesADay: &eventWakes,
					Schedule:  &viewsv1.FiefWakeSchedule{Cadence: viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_WEEKLY, Weekday: viewsv1.FiefWeekday_FIEF_WEEKDAY_SUNDAY},
					PriceMove: &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_Percent{Percent: "2.5"}},
				})))
			},
		},
		"CloseFief": {asks: "close", given: []any{by, fief}, says: &viewsv1.CloseFiefResponse{}, do: func(ctx context.Context, c viewsv1connect.FiefChangeServiceClient, s string) (proto.Message, error) {
			return msgOf(c.CloseFief(ctx, connect.NewRequest(&viewsv1.CloseFiefRequest{Origin: "o", SessionToken: s, FiefId: fief})))
		}},
	}
}

// TestOnlyTheOwnerChangesAFief calls each without the owner's session: none gets to the core but the
// signed revocation, whose session is checked with its signature.
func TestOnlyTheOwnerChangesAFief(t *testing.T) {
	t.Parallel()
	calls := changeCalls(t)
	if want := viewsv1.File_openfief_views_v1_fief_change_service_proto.Services().ByName("FiefChangeService").Methods().Len(); len(calls) != want {
		t.Fatalf("%d calls are tested, and the service has %d", len(calls), want)
	}
	for session, want := range map[string]connect.Code{"": connect.CodeUnauthenticated, "viewer": connect.CodePermissionDenied} {
		p := &changePorts{}
		c := changeClient(t, p, &bytes.Buffer{})
		for name, call := range calls {
			if _, err := call.do(t.Context(), c, session); name != "RevokeFief" && connect.CodeOf(err) != want {
				t.Errorf("%s in the session %q: %v, want %s", name, session, err, want)
			}
		}
		if len(p.asked) != 1 {
			t.Errorf("the core was asked %q, want only the signed revocation", p.asked)
		}
	}
}

// TestACoreThatTakesNoChangeSaysSo calls each on a core without trading, and asks one with it whether it
// takes changes, which reads nothing.
func TestACoreThatTakesNoChangeSaysSo(t *testing.T) {
	t.Parallel()
	p := &changePorts{unserved: true}
	c := changeClient(t, p, &bytes.Buffer{})
	for name, call := range changeCalls(t) {
		_, err := call.do(t.Context(), c, "owner")
		if why := changeRefusedAs(t, err); why.GetReason() != viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED {
			t.Errorf("%s: %v, want that it isn't served", name, err)
		}
	}
	asks := func() error {
		_, err := c.GetFiefChoices(t.Context(), connect.NewRequest(&viewsv1.GetFiefChoicesRequest{SessionToken: "owner", ServedOnly: true}))
		return err //nolint:wrapcheck // the test reads the client's own error
	}
	if err := asks(); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("asking whether it is served: %v", err)
	}
	p.unserved = false
	if err := asks(); err != nil || len(p.asked) != 0 {
		t.Errorf("asking a core that takes changes: %v, and the core was asked %q", err, p.asked)
	}
}

// TestAChangeReachesTheCoreWhole makes each call: the core gets every value in the owner's session, and
// the caller every part of the answer. Hanging up doesn't stop a revocation.
func TestAChangeReachesTheCoreWhole(t *testing.T) {
	t.Parallel()
	for name, call := range changeCalls(t) {
		p := &changePorts{changed: views.FiefChanged{EndedOrders: 2, Suspended: true}, wakes: theWakeSettings()}
		got, err := call.do(t.Context(), changeClient(t, p, &bytes.Buffer{}), "owner")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if diff := cmp.Diff(call.says, got, protocmp.Transform()); diff != "" {
			t.Errorf("%s answers (-want +got):\n%s", name, diff)
		}
		if len(p.asked) != 1 || p.asked[0] != call.asks {
			t.Errorf("%s asks the core %q, want %q", name, p.asked, call.asks)
		}
		if diff := cmp.Diff(call.given, p.got, cmp.Comparer(kernel.Money.Equal), cmp.Comparer(kernel.Decimal.Equal), cmp.Comparer(func(a, b ledger.ISIN) bool { return a == b })); diff != "" {
			t.Errorf("%s gives the core (-want +got):\n%s", name, diff)
		}
	}
	p := &changePorts{}
	ctx, hangsUp := context.WithCancel(t.Context())
	hangsUp()
	if _, err := fiefchange.New(p, p).Revoke(ctx, fiefchange.Caller{SessionToken: "owner"}, "ceremony", nil); err != nil || p.ended {
		t.Errorf("revoking for a caller who hung up: %v, stopped %t", err, p.ended)
	}
}

// TestAValueThatIsNoneIsRefused sends values the contract can't mean: none gets to the core.
func TestAValueThatIsNoneIsRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*viewsv1.ProposeFiefRequest){
		"no lease":              func(r *viewsv1.ProposeFiefRequest) { r.Lease = nil },
		"a lease in words":      func(r *viewsv1.ProposeFiefRequest) { r.Lease.Amount = "all" },
		"no conditions":         func(r *viewsv1.ProposeFiefRequest) { r.Conditions = nil },
		"no mode":               func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Mode = 0 },
		"a later mode":          func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Mode = 99 },
		"no gains setting":      func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Settings.Gains = 0 },
		"no drawdown limit":     func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Settings.DrawdownLimitPercent = "" },
		"a ceiling in no money": func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Settings.Ceiling.Currency = "" },
		"no rules":              func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Rules = nil },
		"an ISIN that is none":  func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Rules.Instruments[0].Isin = "XSSIMU000014" },
		"no largest buy":        func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Rules.LargestBuy = nil },
		"no band":               func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Rules.BandPercent = "" },
		"no turnover":           func(r *viewsv1.ProposeFiefRequest) { r.Conditions.Rules.MinTurnover = nil },
	} {
		p := &changePorts{}
		req := &viewsv1.ProposeFiefRequest{SessionToken: "owner", FiefId: "fief-1", AgentId: "agent-1", SleeveId: "sleeve-1", ThesisId: "thesis-1", Lease: zlotys("5000"), Conditions: someConditions()}
		change(req)
		if _, err := changeClient(t, p, &bytes.Buffer{}).ProposeFief(t.Context(), connect.NewRequest(req)); connect.CodeOf(err) != connect.CodeInvalidArgument || len(p.asked) != 0 {
			t.Errorf("%s: %v, and the core was asked %q; want %s", name, err, p.asked, connect.CodeInvalidArgument)
		}
	}
	unseen := &viewsv1.ChangeFiefSettingsRequest{SessionToken: "owner", FiefId: "fief-1", Settings: someSettings()}
	if _, err := changeClient(t, &changePorts{}, &bytes.Buffer{}).ChangeFiefSettings(t.Context(), connect.NewRequest(unseen)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("settings without the ones the owner saw: %v, want %s", err, connect.CodeInvalidArgument)
	}
	// Whether a rule set without an end is one is the fiefs' to say, and it isn't 1970.
	p, req := &changePorts{}, &viewsv1.ChangeFiefRulesRequest{SessionToken: "owner", FiefId: "fief-1", Rules: someRules()}
	req.Rules.ExpiresAt = nil
	if _, err := changeClient(t, p, &bytes.Buffer{}).ChangeFiefRules(t.Context(), connect.NewRequest(req)); err != nil {
		t.Fatal(err)
	}
	if got, ok := p.got[3].(views.FiefRules); !ok || !got.Expires.IsZero() {
		t.Errorf("rules without an end reach the core as ending at %v", got.Expires)
	}
}

// TestWhatARefusedChangeSays checks the code, the detail and the log of each error: none quotes an amount
// or a part of a signature.
func TestWhatARefusedChangeSays(t *testing.T) {
	t.Parallel()
	refused := func(reason viewsv1.FiefChangeRefusalReason) *viewsv1.FiefChangeRefused {
		return &viewsv1.FiefChangeRefused{Reason: reason}
	}
	for _, tt := range []struct {
		err  error
		code connect.Code
		why  *viewsv1.FiefChangeRefused
	}{
		{fiefchange.ErrNoSession, connect.CodeUnauthenticated, nil},
		{fiefchange.ErrNotOwner, connect.CodePermissionDenied, nil},
		{fiefchange.ErrUnknownFief, connect.CodeNotFound, nil},
		{fiefchange.ErrInvalid, connect.CodeInvalidArgument, nil},
		{fiefchange.ErrNoCalendar, connect.CodeUnavailable, nil},
		{fiefchange.ErrExists, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_EXISTS)},
		{fiefchange.ErrNotEmpty, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_EMPTY)},
		{fiefchange.ErrAskedTooOften, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_ASKED_TOO_OFTEN)},
		{fiefchange.ErrTooManyWait, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_TOO_MANY_WAIT)},
		{fiefchange.ErrLooserWhileSuspended, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_LOOSER_WHILE_SUSPENDED)},
		{fiefchange.ErrNoPasskey, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NO_PASSKEY)},
		{fiefchange.ErrNotSigned, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SIGNED)},
		{fiefchange.ErrCeremonyOver, connect.CodeFailedPrecondition, refused(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_CEREMONY_OVER)},
		{&fiefchange.RefusedError{Rule: "sleeve_cash"}, connect.CodeFailedPrecondition, &viewsv1.FiefChangeRefused{Reason: viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE, Rule: "sleeve_cash"}},
		{&fiefchange.RefusedError{Rule: "fief_state", Later: "busy"}, connect.CodeFailedPrecondition, &viewsv1.FiefChangeRefused{Reason: viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE, Rule: "fief_state", Later: "busy"}},
		{errors.New(theCredential), connect.CodeInternal, nil}, //nolint:err113 // an error no code knows
	} {
		var log bytes.Buffer
		c := changeClient(t, &changePorts{err: fmt.Errorf("%w: %w", tt.err, errStoreRow)}, &log)
		for name, call := range changeCalls(t) {
			_, err := call.do(t.Context(), c, "owner")
			if connect.CodeOf(err) != tt.code || !proto.Equal(changeRefusedAs(t, err), tt.why) || strings.Contains(err.Error(), "12345") {
				t.Errorf("%s with %v: %v with the detail %v", name, tt.err, err, changeRefusedAs(t, err))
			}
		}
		if out := log.String(); strings.Contains(out, "12345") || strings.Contains(out, "part-of-a-signature") {
			t.Errorf("the log quotes an amount or a signature: %s", out)
		}
	}
}

// changeRefusedAs returns why a change was refused by the details of err, nil for none.
func changeRefusedAs(t *testing.T, err error) *viewsv1.FiefChangeRefused {
	t.Helper()
	var of *connect.Error
	if !errors.As(err, &of) {
		return nil
	}
	for _, d := range of.Details() {
		v, valueErr := d.Value()
		if valueErr != nil {
			t.Fatal(valueErr)
		}
		if r, ok := v.(*viewsv1.FiefChangeRefused); ok {
			return r
		}
	}
	return nil
}

// TestWhatAFiefCanBeIsSaid checks every field of the choices, and of the rules a fief has.
func TestWhatAFiefCanBeIsSaid(t *testing.T) {
	t.Parallel()
	p := &changePorts{manual: true, choices: views.FiefChoices{
		Theses: []views.FiefChoiceThesis{{ID: "thesis-1", Statement: "Demand lasts."}}, Agents: []string{"agent-1"}, AgentsUnknown: true,
		SuggestedDrawdownLimit: kernel.NewDecimal(125, -1),
		Sleeves: []views.FiefChoiceSleeve{{ID: "s", Name: "Satellite", Accounts: []views.FiefChoiceAccount{
			{ID: "account-1", Name: "Broker", Connected: true, Free: []kernel.Money{money(t, "5000.5", "PLN")}}, {ID: "account-2", Name: "Bank", FreeUnknown: true},
		}}},
	}}
	got, err := changeClient(t, p, &bytes.Buffer{}).GetFiefChoices(t.Context(), connect.NewRequest(&viewsv1.GetFiefChoicesRequest{SessionToken: "owner"}))
	if err != nil {
		t.Fatal(err)
	}
	want := &viewsv1.GetFiefChoicesResponse{
		Theses: []*viewsv1.FiefChoiceThesis{{Id: "thesis-1", Statement: "Demand lasts."}}, AgentIds: []string{"agent-1"}, AgentsUnknown: true, ServesManual: true,
		SuggestedDrawdownLimitPercent: "12.5",
		Sleeves: []*viewsv1.FiefChoiceSleeve{{Id: "s", Name: "Satellite", Accounts: []*viewsv1.FiefChoiceAccount{
			{Id: "account-1", Name: "Broker", Connected: true, Free: []*viewsv1.Money{zlotys("5000.5")}}, {Id: "account-2", Name: "Bank", FreeUnknown: true},
		}}},
	}
	if diff := cmp.Diff(want, got.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("the choices (-want +got):\n%s", diff)
	}
	for _, manual := range []bool{true, false} {
		p.manual = manual
		got, err = changeClient(t, p, &bytes.Buffer{}).GetFiefChoices(t.Context(), connect.NewRequest(&viewsv1.GetFiefChoicesRequest{SessionToken: "owner", ServedOnly: true}))
		if err != nil || got.Msg.GetServesManual() != manual {
			t.Errorf("a form that asks for no choices is told that manual mode is served: %t, %v, want %t", got.Msg.GetServesManual(), err, manual)
		}
	}

	rules, pln, open := coreRules(t), money(t, "5000", "PLN"), 2
	f, err := fiefClient(t, &fiefPorts{fiefs: []views.Fief{{
		ID: "fief-1", State: "active", Lease: pln, Rules: &rules, RulesVersion: 3, Connected: true, OpenOrders: &open,
		Usage: views.FiefUsage{Reserved: pln, Cost: pln, ExitReserve: pln, Shortfall: pln, Total: pln, Left: pln},
	}}}, &bytes.Buffer{}).GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{SessionToken: "owner", FiefId: "fief-1"}))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(someRules(), f.Msg.GetFief().GetRules(), protocmp.Transform()); diff != "" {
		t.Errorf("the fief's rules (-want +got):\n%s", diff)
	}
	if got, want := [3]any{f.Msg.GetFief().GetRulesVersion(), f.Msg.GetFief().GetConnected(), f.Msg.GetFief().GetOpenOrders()}, [3]any{int32(3), true, int32(2)}; got != want {
		t.Errorf("the rules' version, the connection and the open orders are %v, want %v", got, want)
	}
}

func theWakeSettings() views.FiefWakeSettings {
	percent := kernel.NewDecimal(25, -1)
	return views.FiefWakeSettings{
		Schedule: views.FiefWakeSchedule{Cadence: "weekly", Weekday: time.Sunday}, OwnerSet: true,
		Default: views.FiefWakeSchedule{Cadence: "trading_day"}, EventWakes: 5, DefaultEventWakes: 3,
		PriceMovePercent: &percent, SuggestedPriceMovePercent: 5,
	}
}

func wakeSettingsAnswer() *viewsv1.GetFiefWakeSettingsResponse {
	return &viewsv1.GetFiefWakeSettingsResponse{
		Schedule:    &viewsv1.FiefWakeSchedule{Cadence: viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_WEEKLY, Weekday: viewsv1.FiefWeekday_FIEF_WEEKDAY_SUNDAY},
		ScheduleSet: true, DefaultSchedule: &viewsv1.FiefWakeSchedule{Cadence: viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_TRADING_DAY},
		EventWakesADay: 5, DefaultEventWakesADay: 3,
		PriceMove: &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_Percent{Percent: "2.5"}}, SuggestedPriceMovePercent: "5",
	}
}

func theWakeChange() views.FiefWakeChange {
	eventWakes, percent := 0, kernel.NewDecimal(25, -1)
	return views.FiefWakeChange{
		Schedule: &views.FiefWakeSchedule{Cadence: "weekly", Weekday: time.Sunday}, EventWakes: &eventWakes,
		PriceMove: &views.FiefPriceMove{Percent: &percent},
	}
}

// TestWakeSettingsReachTheCoreAsTheyWereSent sends one part at a time, which leaves the
// others as they are, and values that are none, which reach no core.
func TestWakeSettingsReachTheCoreAsTheyWereSent(t *testing.T) {
	t.Parallel()
	send := func(req *viewsv1.SetFiefWakeSettingsRequest) (*changePorts, error) {
		p := &changePorts{}
		req.SessionToken, req.FiefId = "owner", "fief-1"
		_, err := changeClient(t, p, &bytes.Buffer{}).SetFiefWakeSettings(t.Context(), connect.NewRequest(req))
		return p, err //nolint:wrapcheck // the test reads the client's own error
	}
	weekly := func(day viewsv1.FiefWeekday) *viewsv1.SetFiefWakeSettingsRequest {
		return &viewsv1.SetFiefWakeSettingsRequest{Schedule: &viewsv1.FiefWakeSchedule{Cadence: viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_WEEKLY, Weekday: day}}
	}
	none := &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_None{None: true}}
	for name, tt := range map[string]struct {
		req  *viewsv1.SetFiefWakeSettingsRequest
		want views.FiefWakeChange
	}{
		"nothing":       {&viewsv1.SetFiefWakeSettingsRequest{}, views.FiefWakeChange{}},
		"no price move": {&viewsv1.SetFiefWakeSettingsRequest{PriceMove: none}, views.FiefWakeChange{PriceMove: &views.FiefPriceMove{}}},
		"a Monday":      {weekly(viewsv1.FiefWeekday_FIEF_WEEKDAY_MONDAY), views.FiefWakeChange{Schedule: &views.FiefWakeSchedule{Cadence: "weekly", Weekday: time.Monday}}},
		"every trading day": {
			&viewsv1.SetFiefWakeSettingsRequest{Schedule: &viewsv1.FiefWakeSchedule{Cadence: viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_TRADING_DAY}},
			views.FiefWakeChange{Schedule: &views.FiefWakeSchedule{Cadence: "trading_day"}},
		},
	} {
		p, err := send(tt.req)
		if err != nil || len(p.got) != 3 {
			t.Fatalf("%s: %v, and the core was asked %q", name, err, p.asked)
		}
		if diff := cmp.Diff(tt.want, p.got[2]); diff != "" {
			t.Errorf("%s gives the core (-want +got):\n%s", name, diff)
		}
	}
	for name, req := range map[string]*viewsv1.SetFiefWakeSettingsRequest{
		"a schedule without a cadence": {Schedule: &viewsv1.FiefWakeSchedule{}},
		"a week without a day":         weekly(viewsv1.FiefWeekday_FIEF_WEEKDAY_UNSPECIFIED),
		"a day there is none of":       weekly(8),
		"a price move of nothing said": {PriceMove: &viewsv1.FiefPriceMove{}},
		"a price move in words":        {PriceMove: &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_Percent{Percent: "some"}}},
		"none that is false":           {PriceMove: &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_None{}}},
	} {
		if p, err := send(req); connect.CodeOf(err) != connect.CodeInvalidArgument || len(p.asked) != 0 {
			t.Errorf("%s: %v, and the core was asked %q; want %s", name, err, p.asked, connect.CodeInvalidArgument)
		}
	}
}
