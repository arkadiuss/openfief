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
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/killing"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// theCredential is what a browser hands in, which no log line may have.
const theCredential = `{"signature":"part-of-a-signature"}`

// killPorts are the KillService's ports: they keep what they were asked, and answer with
// what is set, or with the error every call returns.
type killPorts struct {
	fiefPorts

	standing []views.StandingKill
	preview  views.KillPreview
	result   views.KillResult
	clearing bool

	asked []string
	// ended is whether the caller's context was over when it killed.
	ended bool
}

func (p *killPorts) CheckOwner(ctx context.Context, origin, token string) error {
	if token == "" {
		return killing.ErrNoSession
	}
	if token == "viewer" {
		return killing.ErrNotOwner
	}
	return p.fiefPorts.CheckOwner(ctx, origin, token)
}

func (p *killPorts) Standing(context.Context) ([]views.StandingKill, error) { return p.standing, p.err }

func (p *killPorts) ClearingServed() bool { return p.clearing }

func (p *killPorts) Preview(_ context.Context, s views.KillScope) (views.KillPreview, error) {
	p.asked = append(p.asked, fmt.Sprintf("preview %s %s", s.Kind, s.ID))
	return p.preview, p.err
}

func (p *killPorts) Begin(_ context.Context, by killing.Caller, s views.KillScope) (killing.Ceremony, error) {
	p.asked = append(p.asked, fmt.Sprintf("begin %s %s for %s", s.Kind, s.ID, by.SessionToken))
	return killing.Ceremony{ID: "ceremony", Options: []byte("{}"), ExpiresAt: time.Date(2026, 3, 2, 10, 5, 0, 0, time.UTC)}, p.err
}

func (p *killPorts) Kill(ctx context.Context, by killing.Caller, ceremony string, credential []byte) (views.KillResult, error) {
	p.asked = append(p.asked, fmt.Sprintf("kill %s %s for %s", ceremony, credential, by.SessionToken))
	p.ended = ctx.Err() != nil
	return p.result, p.err
}

func (p *killPorts) AskClear(_ context.Context, _ killing.Caller, s views.KillScope, seen int64) (string, error) {
	p.asked = append(p.asked, fmt.Sprintf("clear %d of %s %s", seen, s.Kind, s.ID))
	return "approval", p.err
}

func killClient(t *testing.T, p *killPorts, log *bytes.Buffer) viewsv1connect.KillServiceClient { //nolint:ireturn // the generated client is an interface
	t.Helper()
	through := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc { return next })
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewKills(killing.New(p, p), through, slog.New(slog.NewTextHandler(log, nil))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return viewsv1connect.NewKillServiceClient(srv.Client(), srv.URL)
}

// killCalls makes each call of the service, for the scope and in the session.
func killCalls(ctx context.Context, c viewsv1connect.KillServiceClient, session string, scope *viewsv1.KillScope) map[string]error {
	out := map[string]error{}
	_, out["ListKills"] = c.ListKills(ctx, connect.NewRequest(&viewsv1.ListKillsRequest{SessionToken: session}))
	_, out["PreviewKill"] = c.PreviewKill(ctx, connect.NewRequest(&viewsv1.PreviewKillRequest{SessionToken: session, Scope: scope}))
	_, out["BeginKill"] = c.BeginKill(ctx, connect.NewRequest(&viewsv1.BeginKillRequest{SessionToken: session, Scope: scope}))
	_, out["AskKillClear"] = c.AskKillClear(ctx, connect.NewRequest(&viewsv1.AskKillClearRequest{SessionToken: session, Scope: scope, KillId: 7}))
	_, out["Kill"] = c.Kill(ctx, connect.NewRequest(&viewsv1.KillRequest{SessionToken: session, CeremonyId: "ceremony", CredentialJson: theCredential}))
	return out
}

func agentScope() *viewsv1.KillScope {
	return &viewsv1.KillScope{Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT, Id: "agent-1"}
}

// TestOnlyTheOwnerIsServedKills calls each without the owner's session. Kill checks the session
// itself, with the signature.
func TestOnlyTheOwnerIsServedKills(t *testing.T) {
	t.Parallel()
	for session, want := range map[string]connect.Code{"": connect.CodeUnauthenticated, "viewer": connect.CodePermissionDenied} {
		p := &killPorts{clearing: true}
		for name, err := range killCalls(t.Context(), killClient(t, p, &bytes.Buffer{}), session, agentScope()) {
			if name != "Kill" && connect.CodeOf(err) != want {
				t.Errorf("%s in the session %q: %v, want %s", name, session, err, want)
			}
		}
		if len(p.asked) != 1 {
			t.Errorf("the core was asked %q, want only the kill", p.asked)
		}
	}
}

// TestAScopeThatIsNoneKillsNothing begins a kill of each: above all, one of no kind isn't one of
// everything.
func TestAScopeThatIsNoneKillsNothing(t *testing.T) {
	t.Parallel()
	for name, scope := range map[string]*viewsv1.KillScope{
		"none":                    nil,
		"no kind":                 {Id: "agent-1"},
		"a later kind":            {Kind: 99},
		"an agent without a name": {Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT},
		"a sleeve with a NUL":     {Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE, Id: "a\x00"},
		"everything, with a name": {Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL, Id: "agent-1"},
	} {
		p := &killPorts{clearing: true}
		calls := killCalls(t.Context(), killClient(t, p, &bytes.Buffer{}), "owner", scope)
		for _, call := range []string{"PreviewKill", "BeginKill", "AskKillClear"} {
			if connect.CodeOf(calls[call]) != connect.CodeInvalidArgument {
				t.Errorf("%s of %s: %v, want %s", call, name, calls[call], connect.CodeInvalidArgument)
			}
		}
		if len(p.asked) != 1 {
			t.Errorf("%s: the core was asked %q, want only the signed kill", name, p.asked)
		}
	}
}

// TestWhatAKillThatIsRefusedSays checks the code, the reason and the log of each error.
func TestWhatAKillThatIsRefusedSays(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err    error
		code   connect.Code
		reason viewsv1.KillRefusalReason
	}{
		{killing.ErrNoSession, connect.CodeUnauthenticated, 0},
		{killing.ErrNotOwner, connect.CodePermissionDenied, 0},
		{killing.ErrNoPasskey, connect.CodeFailedPrecondition, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NO_PASSKEY},
		{killing.ErrNotSigned, connect.CodeFailedPrecondition, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NOT_SIGNED},
		{killing.ErrCeremonyOver, connect.CodeFailedPrecondition, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CEREMONY_OVER},
		{killing.ErrChanged, connect.CodeFailedPrecondition, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CHANGED},
		{killing.ErrUnfinished, connect.CodeFailedPrecondition, viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNFINISHED},
		{errors.New(theCredential), connect.CodeInternal, 0}, //nolint:err113 // an error no code knows
	} {
		var log bytes.Buffer
		c := killClient(t, &killPorts{clearing: true, fiefPorts: fiefPorts{err: fmt.Errorf("%w: %w", tt.err, errStoreRow)}}, &log)
		for name, err := range killCalls(t.Context(), c, "owner", agentScope()) {
			if connect.CodeOf(err) != tt.code || killReason(t, err) != tt.reason || strings.Contains(err.Error(), "12345") {
				t.Errorf("%s with %v: %v with the reason %s", name, tt.err, err, killReason(t, err))
			}
		}
		if out := log.String(); strings.Contains(out, "12345") || strings.Contains(out, "part-of-a-signature") {
			t.Errorf("the log quotes an amount or a signature: %s", out)
		}
	}
	p := &killPorts{}
	_, err := killClient(t, p, &bytes.Buffer{}).AskKillClear(t.Context(), connect.NewRequest(&viewsv1.AskKillClearRequest{SessionToken: "owner", Scope: agentScope(), KillId: 7}))
	if killReason(t, err) != viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CLEARING_NOT_SERVED || len(p.asked) != 0 {
		t.Errorf("clearing where it isn't served: %v, asked %q", err, p.asked)
	}
}

// killReason returns the reason in the details of err, unspecified for none.
func killReason(t *testing.T, err error) viewsv1.KillRefusalReason {
	t.Helper()
	var of *connect.Error
	if !errors.As(err, &of) {
		return 0
	}
	for _, d := range of.Details() {
		v, valueErr := d.Value()
		if valueErr != nil {
			t.Fatal(valueErr)
		}
		if r, ok := v.(*viewsv1.KillRefused); ok {
			return r.GetReason()
		}
	}
	return 0
}

// TestWhatAKillDidIsSaid checks every field of the answers, and that a caller who hangs up doesn't
// stop a kill.
func TestWhatAKillDidIsSaid(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	p := &killPorts{
		clearing: true,
		standing: []views.StandingKill{{ID: 7, Scope: views.KillScope{Kind: views.KillSleeve, ID: "s"}, SleeveName: "Satellite", At: at, Finished: true}},
		preview: views.KillPreview{SleeveName: "Satellite", Trading: true, Fiefs: []views.KillFief{{
			ID: "fief-1", Agent: "agent-1", Sleeve: "s", SleeveName: "Satellite", State: "active", Connected: true,
			Orders: views.KillOrders{Open: 2, OwnSales: 1, Unknown: true},
		}}},
		result: views.KillResult{
			Outcome: views.KillNotRecorded, Scope: views.KillScope{Kind: views.KillGlobal}, ID: 8, OtherOwnSales: 3, Trading: true,
			Fiefs: []views.KilledFief{{ID: "fief-1", Orders: views.KillOrders{Open: 2, OwnSales: 1}}, {ID: "fief-2", State: "suspended", Orders: views.KillOrders{Unknown: true}}},
		},
	}
	c := killClient(t, p, &bytes.Buffer{})
	kills, err := c.ListKills(t.Context(), connect.NewRequest(&viewsv1.ListKillsRequest{SessionToken: "owner"}))
	wantAnswer(t, "ListKills", kills, err, &viewsv1.ListKillsResponse{ClearingServed: true, Kills: []*viewsv1.StandingKill{{
		KillId: 7, Scope: &viewsv1.KillScope{Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE, Id: "s"}, SleeveName: "Satellite", RecordedAt: timestamppb.New(at), Finished: true,
	}}})
	preview, err := c.PreviewKill(t.Context(), connect.NewRequest(&viewsv1.PreviewKillRequest{SessionToken: "owner", Scope: agentScope()}))
	wantAnswer(t, "PreviewKill", preview, err, &viewsv1.PreviewKillResponse{SleeveName: "Satellite", Trading: true, Fiefs: []*viewsv1.KillFief{{
		FiefId: "fief-1", AgentId: "agent-1", SleeveId: "s", SleeveName: "Satellite", State: viewsv1.FiefState_FIEF_STATE_ACTIVE,
		OpenOrders: 2, OwnSales: 1, OrdersUnknown: true, Connected: true,
	}}})
	killed, err := c.Kill(t.Context(), connect.NewRequest(&viewsv1.KillRequest{SessionToken: "owner", CeremonyId: "ceremony", CredentialJson: theCredential}))
	wantAnswer(t, "Kill", killed, err, &viewsv1.KillResponse{
		Outcome: viewsv1.KillOutcome_KILL_OUTCOME_NOT_RECORDED, Scope: &viewsv1.KillScope{Kind: viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL}, KillId: 8,
		OtherOwnSales: 3, Trading: true,
		Fiefs: []*viewsv1.KilledFief{{FiefId: "fief-1", OpenOrders: 2, OwnSales: 1}, {FiefId: "fief-2", State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, OrdersUnknown: true}},
	})
	want := []string{"preview agent agent-1", "kill ceremony " + theCredential + " for owner"}
	if diff := cmp.Diff(want, p.asked); diff != "" {
		t.Errorf("the core was asked (-want +got):\n%s", diff)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := killing.New(p, p).Kill(ctx, killing.Caller{SessionToken: "owner"}, "ceremony", nil); err != nil || p.ended {
		t.Errorf("a caller who hung up stopped the kill: %v", err)
	}
}

// wantAnswer checks what a call of the service answered.
func wantAnswer[T any](t *testing.T, call string, got *connect.Response[T], err error, want *T) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", call, err)
	}
	if diff := cmp.Diff(want, got.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("%s (-want +got):\n%s", call, diff)
	}
}
