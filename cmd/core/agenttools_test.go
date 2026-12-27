package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	orchestrationconnect "github.com/arkadiuss/openfief/internal/orchestration/connectapi"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

// tokens are who may call AgentToolsService in a test, by their token.
type tokens map[string]agenttools.Caller

// VerifyAgent knows the tokens in it, and "plugin" as one that is no agent's.
func (k tokens) VerifyAgent(_ context.Context, token string) (agenttools.Caller, error) {
	if token == "plugin" {
		return agenttools.Caller{}, orchestrationconnect.ErrNotAnAgent
	}
	c, ok := k[token]
	if !ok {
		return agenttools.Caller{}, orchestrationconnect.ErrNotAuthenticated
	}
	return c, nil
}

// awakeAgent is the agent of fief-1, awake over the parts serve makes, as it reaches the core.
type awakeAgent struct {
	*builtTrading

	wake  string
	core  agentv1connect.AgentToolsServiceClient
	token string
	log   *lockedLog
	// sleep has the agent end its wake, and returns once the core has stored that.
	sleep func()
}

// lockedLog is a log that several goroutines write.
type lockedLog struct {
	mu  sync.Mutex
	out bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.out.Write(p) //nolint:wrapcheck // a buffer never fails
}

func (l *lockedLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.out.String()
}

// wakesAnAgent wakes the agent of a fief that just became active, whose account was compared.
func wakesAnAgent(t *testing.T) *awakeAgent {
	t.Helper()
	b := startsAFief(t)
	noErr(t, "comparing the account", b.gateway.Run(t.Context()))
	a := &awakeAgent{builtTrading: b, token: "one", log: &lockedLog{}}
	log := slog.New(slog.NewTextHandler(a.log, nil))
	b.tools.Intents.(*agentIntents).log = log //nolint:errcheck,forcetypeassert // it is one
	server := httptest.NewServer(withAgentTools(http.NotFoundHandler(), b.trading, tokens{
		"one": {Agent: "agent-1", Install: "uid-one"}, "two": {Agent: "agent-1", Install: "uid-two"}, "other": {Agent: "agent-2", Install: "uid-one"},
	}, log))
	t.Cleanup(server.Close)
	a.core = agentv1connect.NewAgentToolsServiceClient(server.Client(), server.URL, connect.WithInterceptors(connect.UnaryInterceptorFunc(
		func(next connect.UnaryFunc) connect.UnaryFunc {
			return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
				if a.token != "" {
					req.Header().Set("Authorization", "Bearer "+a.token)
				}
				return next(ctx, req)
			}
		})))
	awake, done, ended := make(chan string, 1), make(chan struct{}), make(chan struct{})
	runner := &runnertest.Runner{}
	runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		awake <- string(w.Name)
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	b.wakes.Runner = runner
	noErr(t, "looking at the fief", b.wakes.Consider(t.Context(), "fief-1"))
	open, err := b.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "the wake", err)
	go func() {
		defer close(ended)
		_, _ = b.wakes.Run(context.WithoutCancel(t.Context()), open.ID) //nolint:errcheck // the tests look at the wake
	}()
	a.wake = <-awake
	a.sleep = sync.OnceFunc(func() { close(done); <-ended })
	t.Cleanup(a.sleep)
	return a
}

// buys is an intent for two units of in at its latest price.
func (a *awakeAgent) buys(t *testing.T, id string, in ledger.Instrument) *agentv1.SubmitIntentRequest {
	t.Helper()
	limit := a.asks(t, "fief-1", execution.IntentID(id), in).Request.Limit
	return &agentv1.SubmitIntentRequest{
		WakeId: a.wake, IntentId: id, Instrument: &agentv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}, Side: agentv1.Side_SIDE_BUY,
		Quantity: "2", LimitPrice: &agentv1.Money{Amount: limit.Amount().String(), Currency: "PLN"}, ThesisVersion: 1,
	}
}

func (a *awakeAgent) submits(t *testing.T, m *agentv1.SubmitIntentRequest) *agentv1.SubmitIntentResponse {
	t.Helper()
	answer, err := a.core.SubmitIntent(t.Context(), connect.NewRequest(m))
	noErr(t, "sending an intent", err)
	return answer.Msg
}

func (a *awakeAgent) intent(t *testing.T, id string) *agentv1.Intent {
	t.Helper()
	got, err := a.core.GetIntent(t.Context(), connect.NewRequest(&agentv1.GetIntentRequest{WakeId: a.wake, IntentId: id}))
	noErr(t, "reading an intent", err)
	return got.Msg.GetIntent()
}

// lists returns the IDs of a page of the agent's intents, joined, and the next page's token.
func (a *awakeAgent) lists(t *testing.T, m *agentv1.ListIntentsRequest) [2]string {
	t.Helper()
	m.WakeId = a.wake
	got, err := a.core.ListIntents(t.Context(), connect.NewRequest(m))
	noErr(t, "listing the intents", err)
	all := make([]string, 0, len(got.Msg.GetIntents()))
	for _, i := range got.Msg.GetIntents() {
		all = append(all, i.GetId())
	}
	return [2]string{strings.Join(all, " "), got.Msg.GetNextPageToken()}
}

// TestAnAgentReadsItsFief has an agent that was woken read all it is told: its wake, its fief with
// every limit the owner set, the thesis and the closes of what the fief trades, and no other's.
func TestAnAgentReadsItsFief(t *testing.T) {
	t.Parallel()
	a, ctx, in := wakesAnAgent(t), t.Context(), demoBank(t)
	wake, err := a.core.GetWake(ctx, connect.NewRequest(&agentv1.GetWakeRequest{WakeId: a.wake}))
	noErr(t, "reading the wake", err)
	w := wake.Msg.GetWake()
	if told := fmt.Sprintln(w.GetId(), w.GetCause(), w.GetEndsAt().AsTime().After(time.Now()), w.GetDueAt(), len(w.GetEvents()), w.GetEvents()[0].GetKind()); told != a.wake+" WAKE_CAUSE_ACTIVATION true <nil> 1 WAKE_EVENT_KIND_ACTIVATED\n" {
		t.Errorf("the wake is %v", w)
	}
	a.readsFief(t, in)
	followed, err := a.core.GetThesis(ctx, connect.NewRequest(&agentv1.GetThesisRequest{WakeId: a.wake}))
	noErr(t, "reading the thesis", err)
	if th := followed.Msg.GetThesis(); th.GetVersion() != 1 || th.GetStatement() != "Demand lasts." || th.GetHorizon() == 0 || len(th.GetInvalidation()) == 0 {
		t.Errorf("the thesis is %v", th)
	}
	a.readsPrices(t, in)
}

// readsFief checks what the agent is told of its fief.
func (a *awakeAgent) readsFief(t *testing.T, in ledger.Instrument) {
	t.Helper()
	got, err := a.core.GetFief(t.Context(), connect.NewRequest(&agentv1.GetFiefRequest{WakeId: a.wake}))
	noErr(t, "reading the fief", err)
	f := got.Msg.GetFief()
	l := f.GetLimits()
	if told := fmt.Sprintln(f.GetMode(), f.GetLease().GetAmount(), f.GetAvailable().GetAmount(), f.GetInstruments()[0].GetIsin(), len(f.GetHoldings())); told != "FIEF_MODE_AUTOTRADE 5000 5000 "+in.ISIN.String()+" 0\n" {
		t.Errorf("the fief is %s", told)
	}
	if told := fmt.Sprintln(len(l.GetSides()), l.GetMaxBuy().GetAmount(), l.GetPriceBandPercent(), l.GetRateLimit().GetMaxIntents(), l.GetRateLimit().GetWindow().AsDuration(),
		l.GetMinTurnover().GetAmount(), l.GetDrawdownLimitPercent(), l.GetExpiresAt() != nil, l.GetLeaseCeiling()); told != "2 2000 10 100 1h0m0s 1000 20 true <nil>\n" {
		t.Errorf("its limits are %s", told)
	}
}

// readsPrices checks which closes the agent may read.
func (a *awakeAgent) readsPrices(t *testing.T, in ledger.Instrument) {
	t.Helper()
	today := dateOf(t, time.Now().UTC())
	own := &agentv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
	asks := func(of *agentv1.Instrument, from, to string) ([]*agentv1.DailyPrice, error) {
		got, err := a.core.ListPrices(t.Context(), connect.NewRequest(&agentv1.ListPricesRequest{WakeId: a.wake, Instrument: of, From: from, To: to}))
		if err != nil {
			return nil, err //nolint:wrapcheck // the test looks at the code
		}
		return got.Msg.GetPrices(), nil
	}
	closes, err := asks(own, today.AddDays(-30).String(), today.String())
	noErr(t, "reading the closes", err)
	if len(closes) < 15 || closes[0].GetDate() >= closes[1].GetDate() || closes[0].GetClose().GetCurrency() != "PLN" {
		t.Errorf("%d closes, the first %v", len(closes), closes[:min(2, len(closes))])
	}
	all, err := demo.Instruments()
	noErr(t, "the demo's instruments", err)
	other := all[0].Instrument
	for name, tc := range map[string]struct {
		of       *agentv1.Instrument
		from, to string
		want     connect.Code
	}{
		"another instrument, with prices": {&agentv1.Instrument{Isin: other.ISIN.String(), Symbol: other.Symbol}, "2026-01-01", "2026-02-01", connect.CodePermissionDenied},
		"one there isn't":                 {&agentv1.Instrument{Isin: "made up", Symbol: "X"}, "2026-01-01", "2026-02-01", connect.CodePermissionDenied},
		"another symbol of its own":       {&agentv1.Instrument{Isin: own.GetIsin(), Symbol: "X"}, "2026-01-01", "2026-02-01", connect.CodePermissionDenied},
		"no day":                          {own, "", "2026-02-01", connect.CodeInvalidArgument},
		"the wrong way round":             {own, "2026-02-01", "2026-01-01", connect.CodeInvalidArgument},
		"too many days":                   {own, "2024-01-01", "2026-01-01", connect.CodeInvalidArgument},
	} {
		if _, err := asks(tc.of, tc.from, tc.to); connect.CodeOf(err) != tc.want {
			t.Errorf("the closes of %s: %v, want %s", name, err, tc.want)
		}
	}
}

// TestAnAgentTrades has an agent send intents over the core's service: one becomes an order at the
// broker, which it withdraws, one a rule rejects and some aren't taken. None of what it wrote is in
// a log line.
func TestAnAgentTrades(t *testing.T) {
	t.Parallel()
	a, ctx, in := wakesAnAgent(t), t.Context(), demoBank(t)
	taken := a.submits(t, a.buys(t, "secret-plan-1", in)).GetIntent()
	if told := fmt.Sprintln(taken.GetId(), taken.GetStatus(), taken.GetSide(), taken.GetQuantity(), taken.GetFilledQuantity(),
		taken.GetSubmittedAt() != nil && taken.GetExpiresAt() != nil); told != "secret-plan-1 INTENT_STATUS_ROUTED SIDE_BUY 2 0 true\n" {
		t.Fatalf("the intent is %v", taken)
	}
	noErr(t, "placing the order", a.gateway.Run(ctx))
	a.wantOpenOrders(t, 1)
	if got := a.intent(t, "secret-plan-1").GetStatus(); got != agentv1.IntentStatus_INTENT_STATUS_WORKING {
		t.Errorf("the placed intent is %s, want working", got)
	}
	a.isRefused(t, in)
	big := a.buys(t, "secret-plan-3", in)
	big.Quantity = "1000"
	if got := a.submits(t, big).GetIntent(); got.GetStatus() != agentv1.IntentStatus_INTENT_STATUS_REJECTED || !slices.Contains(got.GetDeniedBy(), string(execution.RuleScopeNotional)) {
		t.Errorf("an intent over the order's limit is %v", got)
	}
	a.withdraws(t, "secret-plan-1")
	if log := a.log.String(); strings.Contains(log, "ecret") || strings.Contains(log, in.ISIN.String()) || !strings.Contains(log, "SubmitIntent") {
		t.Errorf("the log has what the agent wrote, or nothing of its calls:\n%s", log)
	}
}

// isRefused has the agent send intents that aren't taken, and checks what it is told of each.
func (a *awakeAgent) isRefused(t *testing.T, in ledger.Instrument) {
	t.Helper()
	for name, tc := range map[string]struct {
		change func(m *agentv1.SubmitIntentRequest)
		want   agentv1.IntentRefusal
	}{
		"its ID again":           {func(m *agentv1.SubmitIntentRequest) { m.IntentId = "secret-plan-1" }, agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN},
		"no limit price":         {func(m *agentv1.SubmitIntentRequest) { m.LimitPrice = nil }, agentv1.IntentRefusal_INTENT_REFUSAL_INVALID},
		"an ID that isn't one":   {func(m *agentv1.SubmitIntentRequest) { m.IntentId = "Secret plan" }, agentv1.IntentRefusal_INTENT_REFUSAL_INVALID},
		"no instrument":          {func(m *agentv1.SubmitIntentRequest) { m.Instrument = nil }, agentv1.IntentRefusal_INTENT_REFUSAL_INVALID},
		"a thesis it never read": {func(m *agentv1.SubmitIntentRequest) { m.ThesisVersion = 7 }, agentv1.IntentRefusal_INTENT_REFUSAL_INVALID},
	} {
		m := a.buys(t, "secret-plan-2", in)
		tc.change(m)
		if got := a.submits(t, m); got.GetRefusal() != tc.want || got.GetIntent() != nil {
			t.Errorf("an intent with %s: %v, want %s", name, got, tc.want)
		}
	}
}

// withdraws has the agent take back an intent whose order is at the broker, and lists what is left.
func (a *awakeAgent) withdraws(t *testing.T, id string) {
	t.Helper()
	a.pages(t, id)
	for range 2 { // the second time it has ended, which changes nothing
		_, err := a.core.WithdrawIntent(t.Context(), connect.NewRequest(&agentv1.WithdrawIntentRequest{WakeId: a.wake, IntentId: id}))
		noErr(t, "withdrawing", err)
		noErr(t, "a round of the gateway", a.gateway.Run(t.Context()))
	}
	a.wantOpenOrders(t, 0)
	if got := a.intent(t, id); got.GetStatus() != agentv1.IntentStatus_INTENT_STATUS_ENDED {
		t.Errorf("the withdrawn intent is %v, want ended", got)
	}
	if open := a.lists(t, &agentv1.ListIntentsRequest{OpenOnly: true}); open != [2]string{} {
		t.Errorf("the open intents are %q, want none", open)
	}
}

// pages has the agent list its intents, of which the one called id alone is open.
func (a *awakeAgent) pages(t *testing.T, id string) {
	t.Helper()
	first := a.lists(t, &agentv1.ListIntentsRequest{PageSize: 1})
	if want := [2]string{"secret-plan-3", "secret-plan-3"}; first != want {
		t.Errorf("the first page is %q, want %q", first, want)
	}
	if second := a.lists(t, &agentv1.ListIntentsRequest{PageSize: 1, PageToken: first[1]}); second != [2]string{id, ""} {
		t.Errorf("the second page is %q, want %s and no more", second, id)
	}
	if open := a.lists(t, &agentv1.ListIntentsRequest{OpenOnly: true}); open != [2]string{id, ""} {
		t.Errorf("the open intents are %q, want %s alone", open, id)
	}
	for _, m := range []*agentv1.ListIntentsRequest{{PageSize: 101}, {PageSize: -1}, {PageToken: "never-sent"}, {PageToken: "Not one"}} {
		m.WakeId = a.wake
		if _, err := a.core.ListIntents(t.Context(), connect.NewRequest(m)); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("a page of %v: %v, want it malformed", m, err)
		}
	}
}

// TestABrokersOwnCancelIsNoWithdrawal has the broker cancel an agent's order by itself: the agent
// is told that the intent ended, and not that it withdrew it.
func TestABrokersOwnCancelIsNoWithdrawal(t *testing.T) {
	t.Parallel()
	a, ctx := wakesAnAgent(t), t.Context()
	a.submits(t, a.buys(t, "buy-1", demoBank(t)))
	noErr(t, "placing the order", a.gateway.Run(ctx))
	orders, err := a.broker.OpenOrders(ctx, demo.AgentsAccount)
	noErr(t, "the open orders", err)
	noErr(t, "the broker's own cancel", a.broker.Cancel(ctx, demo.AgentsAccount, orders[0].Ref))
	noErr(t, "a round of the gateway", a.gateway.Run(ctx))
	if got := a.intent(t, "buy-1"); got.GetStatus() != agentv1.IntentStatus_INTENT_STATUS_ENDED || got.GetEndReason() != agentv1.IntentEndReason_INTENT_END_REASON_UNSPECIFIED {
		t.Errorf("the intent is %v, want it ended for nothing the core knows", got)
	}
}

// TestOnlyTheFiefsInstallMayCall has everyone else call: a caller without a token, a plugin that is
// no agent, another agent, another install of the same one, and the fief's own with a wake there
// isn't. Those with a token all read the same. Once the agent is installed again, its old install
// is refused, and so is the new one, which the owner has leased nothing to (D-307).
func TestOnlyTheFiefsInstallMayCall(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	wake := a.wake
	calls := func(token, named string) error {
		a.token = token
		_, err := a.core.GetFief(t.Context(), connect.NewRequest(&agentv1.GetFiefRequest{WakeId: named}))
		return err //nolint:wrapcheck // the test looks at the code
	}
	noErr(t, "the fief's own agent", calls("one", wake))
	for _, token := range []string{"", "made-up"} {
		if err := calls(token, wake); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Errorf("a call with the token %q: %v, want it unauthenticated", token, err)
		}
	}
	denied := func(name, token, named string) {
		if err := calls(token, named); connect.CodeOf(err) != connect.CodePermissionDenied || err.Error() != "permission_denied: the caller may not do that" {
			t.Errorf("%s: %v, want the one refusal", name, err)
		}
	}
	denied("a plugin that is no agent", "plugin", wake)
	denied("another agent", "other", wake)
	denied("another install", "two", wake)
	denied("a wake there isn't", "one", "00000000-0000-0000-0000-000000000000")
	denied("no wake", "one", "")
	a.agents.records[0].UID = "uid-two"
	denied("the install before", "one", wake)
	denied("the install since", "two", wake)
	a.agents.unsynced = true
	if err := calls("one", wake); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Errorf("a call while the plugins aren't known: %v, want it unavailable", err)
	}
}

// TestARefusedCallSaysWhy has the fief's own agent call when it may not: it is told why, for reads
// and intents alike, and no intent is taken.
func TestARefusedCallSaysWhy(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		comes func(t *testing.T, a *awakeAgent)
		want  agentv1.CallRefusalReason
	}{
		"agents off": {func(t *testing.T, a *awakeAgent) { t.Helper(); a.switches(t, false) }, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_AGENTS_OFF},
		"a kill": {func(t *testing.T, a *awakeAgent) {
			t.Helper()
			_, err := a.gateway.Kill(t.Context(), ownerSigned(fiefsapp.Scope{Agent: "agent-1"}))
			noErr(t, "the kill", err)
		}, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED},
		"a suspension": {func(t *testing.T, a *awakeAgent) {
			t.Helper()
			_, err := a.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
			noErr(t, "suspending", err)
		}, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_FIEF_NOT_ACTIVE},
		"the end of its wake": {func(_ *testing.T, a *awakeAgent) { a.sleep() }, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := wakesAnAgent(t)
			buy := a.buys(t, "buy-1", demoBank(t))
			tc.comes(t, a)
			_, read := a.core.GetFief(t.Context(), connect.NewRequest(&agentv1.GetFiefRequest{WakeId: a.wake}))
			_, sent := a.core.SubmitIntent(t.Context(), connect.NewRequest(buy))
			for what, err := range map[string]error{"reading": read, "an intent": sent} {
				if got := refusalOf(err); connect.CodeOf(err) != connect.CodeFailedPrecondition || got != tc.want {
					t.Errorf("%s: %v for %s, want %s", what, err, got, tc.want)
				}
			}
			if kept, err := executionpg.New(joined(a.pool)).List(t.Context(), "fief-1", false, "", 1); err != nil || len(kept) != 0 {
				t.Errorf("%d intents are kept, %v", len(kept), err)
			}
		})
	}
}

// refusalOf returns why a call was refused, as its error's detail says.
func refusalOf(err error) agentv1.CallRefusalReason {
	refused, ok := errors.AsType[*connect.Error](err)
	if !ok {
		return 0
	}
	for _, d := range refused.Details() {
		if v, bad := d.Value(); bad == nil {
			if why, is := v.(*agentv1.CallRefusal); is {
				return why.GetReason()
			}
		}
	}
	return 0
}

// TestAnInstallKnowsItsOwnIntentsAlone checks that another install of the agent finds nothing of
// what the first sent, and can't end it, while the owner's page has it (D-307).
func TestAnInstallKnowsItsOwnIntentsAlone(t *testing.T) {
	t.Parallel()
	a, ctx := wakesAnAgent(t), t.Context()
	a.submits(t, a.buys(t, "buy-1", demoBank(t)))
	noErr(t, "placing the order", a.gateway.Run(ctx))
	later := agenttools.Sender{Fief: "fief-1", Install: "uid-two"}
	_, read := a.tools.Intents.Intent(ctx, later, "buy-1")
	withdrawn := a.tools.Intents.Withdraw(ctx, later, "buy-1")
	_, paged := a.tools.Intents.List(ctx, later, agenttools.Page{After: "buy-1", Limit: 10})
	for what, err := range map[string]error{"reading": read, "withdrawing": withdrawn, "a page after it": paged} {
		if !errors.Is(err, agenttools.ErrUnknownIntent) {
			t.Errorf("%s: %v, want ErrUnknownIntent", what, err)
		}
	}
	if own, err := a.tools.Intents.List(ctx, later, agenttools.Page{Limit: 10}); err != nil || len(own) != 0 {
		t.Errorf("the later install's intents are %v, %v", own, err)
	}
	noErr(t, "a round of the gateway", a.gateway.Run(ctx))
	a.wantOpenOrders(t, 1)
	pages := &fiefPages{fiefs: fiefspg.New(joined(a.pool)), intents: executionpg.New(joined(a.pool)), log: quiet()}
	if orders, err := pages.Orders(ctx, "fief-1", false, "", 10); err != nil || len(orders) != 1 {
		t.Errorf("the owner's page has %d orders, %v", len(orders), err)
	}
}

// TestAnEarlierInstallsFillNamesNoIntent leases the fief to an agent that was installed again, once
// the order of the install before is done with, whose fill no agent heard of yet. The later one is
// told of it, since the fief holds more now, and not of whose intent it was: it may have one of its
// own by that ID.
func TestAnEarlierInstallsFillNamesNoIntent(t *testing.T) {
	t.Parallel()
	a, ctx := wakesAnAgent(t), t.Context()
	a.submits(t, a.buys(t, "buy-1", demoBank(t)))
	noErr(t, "placing the order", a.gateway.Run(ctx))
	a.sleep()
	orders, err := a.broker.OpenOrders(ctx, demo.AgentsAccount)
	noErr(t, "the open orders", err)
	noErr(t, "ending the order", a.broker.Cancel(ctx, demo.AgentsAccount, orders[0].Ref))
	noErr(t, "a round of the gateway", a.gateway.Run(ctx))
	a.agents.records[0].UID = "uid-two"
	_, err = a.ledger.Suspend(ctx, "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	_, err = a.ledger.Reapprove(ctx, "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeAutotrade})
	noErr(t, "leasing the fief to the later install", err)
	for _, install := range []string{"uid-one", "uid-two"} {
		id, bad := execution.NewIntentID("fief-1", install, "buy-1")
		noErr(t, "the intent's ID", bad)
		noErr(t, "telling of its fill", a.wakes.Receive(ctx, orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: orchestration.FillRef(string(id), "fill of "+install)}))
	}
	told := map[string]int{}
	runner := &runnertest.Runner{}
	runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		a.token = "two"
		got, bad := a.core.GetWake(ctx, connect.NewRequest(&agentv1.GetWakeRequest{WakeId: string(w.Name)}))
		if bad != nil {
			return bad //nolint:wrapcheck // the test sees it
		}
		for _, e := range got.Msg.GetWake().GetEvents() {
			if e.GetKind() == agentv1.WakeEventKind_WAKE_EVENT_KIND_FILLED {
				told[e.GetIntentId()]++
			}
		}
		return nil
	})
	a.wakes.Runner = runner
	noErr(t, "looking at the fief", a.wakes.Consider(ctx, "fief-1"))
	open, err := a.wakes.Store.OpenWake(ctx, "fief-1")
	noErr(t, "the wake", err)
	_, err = a.wakes.Run(ctx, open.ID)
	noErr(t, "the wake of the later install", err)
	if want := map[string]int{"": 1, "buy-1": 1}; !maps.Equal(told, want) {
		t.Errorf("the later install is told of fills of %v, want its own by its ID and the other without one", told)
	}
}

// TestAnAgentCantEndWhatTheOwnerPlaced has an agent in manual mode withdraw an order the owner
// placed by hand, which changes nothing and is no error, and one they haven't placed.
func TestAnAgentCantEndWhatTheOwnerPlaced(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	by := agenttools.Sender{Fief: "fief-1", Install: f.sender(t, "fief-1")}
	intents := executionpg.New(joined(f.pool))
	accounts, err := executionapp.NewStoredAccounts(f.store, func() []ledger.AccountID { return nil })
	noErr(t, "the accounts", err)
	gateway := executionapp.NewGateway(&executionapp.GatewayDeps{
		Ledger: f.ledger, Fiefs: f.store, Intents: intents, Store: intents, Accounts: accounts, Books: f.sources, Signers: f.sources, Outbox: f.outbox,
		Now: func() time.Time { return f.at },
	}, executionapp.GatewayParams{})
	tools := &agentIntents{taker: f.ledger, ends: gateway, sent: intents, log: quiet()}
	for _, id := range []string{"buy-1", "buy-2"} {
		own, err := execution.NewIntentID(by.Fief, by.Install, id)
		noErr(t, "the intent's ID", err)
		f.submit(t, "fief-1", string(own), execution.SideBuy, 2)
		if id == "buy-1" {
			f.mark(t, own)
		}
	}
	for id, want := range map[string]agenttools.Status{"buy-1": agenttools.StatusRouted, "buy-2": agenttools.StatusEnded} {
		noErr(t, "withdrawing", tools.Withdraw(t.Context(), by, id))
		if got, err := tools.Intent(t.Context(), by, id); err != nil || got.Status != want {
			t.Errorf("%s is %s, %v, want %s", id, got.Status, err, want)
		}
	}
}

// ownToken is a client whose every call carries an agent's token.
type ownToken struct{ token string }

// RoundTrip adds it.
func (o ownToken) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+o.token)
	return http.DefaultTransport.RoundTrip(req) //nolint:wrapcheck // a test's transport
}

// TestNoTradingServesNoAgent checks that a core without trading serves agents nothing, and says so
// to agents alone: the owner's script tokens learn no more than that they are no agent's.
func TestNoTradingServesNoAgent(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(withAgentTools(http.NotFoundHandler(), nil, tokens{"one": {Agent: "agent-1", Install: "uid-one"}}, quiet()))
	t.Cleanup(server.Close)
	nowhere := httptest.NewServer(withAgentTools(http.NotFoundHandler(), nil, agentCallers{}, quiet()))
	t.Cleanup(nowhere.Close)
	for _, tc := range []struct {
		core, token string
		want        connect.Code
	}{
		{server.URL, "one", connect.CodeUnimplemented},
		{server.URL, "another", connect.CodeUnauthenticated},
		{nowhere.URL, "one", connect.CodeUnauthenticated},
		{nowhere.URL, identity.SecretPrefix + "script", connect.CodePermissionDenied},
	} {
		_, err := agentv1connect.NewAgentToolsServiceClient(&http.Client{Transport: ownToken{tc.token}}, tc.core).GetWake(t.Context(), connect.NewRequest(&agentv1.GetWakeRequest{}))
		if connect.CodeOf(err) != tc.want {
			t.Errorf("a call with the token %s: %v, want %s", tc.token, err, tc.want)
		}
	}
}

// TestAgentsAreServedWithTheTrading starts the core with trading off and on: either way the
// plugins' port asks an agent who it is first, and nothing may store what it answers.
func TestAgentsAreServedWithTheTrading(t *testing.T) {
	t.Parallel()
	for _, mode := range []tradingMode{tradingOff, tradingSimulated} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			dsn := emptyDatabase(t)
			_, ports, _ := startCorePorts(t, dsn, nil, func(cfg *serveConfig) {
				cfg.Trading.Mode = mode
				cfg.offerApprovals()
				noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
				t.Cleanup(cfg.Trading.Pools.Close)
			})
			core := agentv1connect.NewAgentToolsServiceClient(ports.plugin.Client(), ports.plugin.URL)
			_, err := core.GetWake(t.Context(), connect.NewRequest(&agentv1.GetWakeRequest{WakeId: "wake-1"}))
			refused, ok := errors.AsType[*connect.Error](err)
			if !ok || refused.Code() != connect.CodeUnauthenticated || refused.Meta().Get("Cache-Control") != "no-store" {
				t.Errorf("a call: %v, want it refused as unauthenticated, which nothing stores", err)
			}
		})
	}
}
