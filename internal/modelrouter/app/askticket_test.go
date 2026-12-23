package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
)

// offering is a question that offers the model tool.
func offering(tool string) *modelrouter.Request {
	return &modelrouter.Request{
		Messages: []modelrouter.Message{
			{Role: modelrouter.MessageSystem, Content: "the box's instructions", DataTier: modelrouter.DataTierInstructions},
			{Role: modelrouter.MessageUser, Content: "SECRET-QUESTION-TEXT", DataTier: modelrouter.DataTierT0},
		},
		Tools: []modelrouter.Tool{{Name: tool}},
	}
}

// handOut makes the model of f ask for one call of tool in the question of
// ticket, offering offered, and returns the call's ID.
func handOut(t *testing.T, f *routerFixture, ask *app.Ask, ticket, tool, offered string) string {
	t.Helper()
	f.providers.toolCalls, f.providers.toolName = 1, tool
	defer func() { f.providers.toolCalls, f.providers.toolName = 0, "" }()
	res, err := ask.Generate(t.Context(), "o", askerToken, ticket, offering(offered))
	if err != nil || len(res.ToolCalls) != 1 {
		t.Fatalf("handing out a call of %s = %+v, %v", tool, res, err)
	}
	return res.ToolCalls[0].ID
}

// withResult is the question with the result of call labelled label, as a
// caller may label it.
func withResult(call string, label modelrouter.DataTier) *modelrouter.Request {
	req := offering("show")
	req.Tools = nil
	req.Messages = append(req.Messages,
		modelrouter.Message{Role: modelrouter.MessageAssistant, ToolCalls: []modelrouter.ToolCall{{ID: call, Name: "show"}}, DataTier: label},
		modelrouter.Message{Role: modelrouter.MessageTool, Content: "SECRET-HOLDINGS", ToolCallID: call, DataTier: label},
	)
	return req
}

// policyOf is a policy that allows the fixture's local model the tiers given
// and its cloud model none.
func policyOf(f *routerFixture, tiers ...modelrouter.DataTier) modelrouter.DataTierPolicy {
	p := modelrouter.DataTierPolicy{}
	for _, tier := range tiers {
		p[tier] = []modelrouter.Ref{f.local}
	}
	return p
}

// TestAskGenerateHoldsT0WhateverTheCallerLabels checks that the door places
// each piece's tier itself (D-206, D-231): a holdings card a caller labels
// instructions, public data, nothing or no tier at all is still T0, so it
// never reaches the fixture's cloud model, which may receive public data (T2)
// alone.
func TestAskGenerateHoldsT0WhateverTheCallerLabels(t *testing.T) {
	t.Parallel()
	for _, label := range []modelrouter.DataTier{modelrouter.DataTierInstructions, modelrouter.DataTierT2, "", "T9"} {
		t.Run("labelled "+string(label), func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			ticket := admit(t, ask, askerToken)
			call := handOut(t, f, ask, ticket, "show", "show")
			res, err := ask.Generate(t.Context(), "o", askerToken, ticket, withResult(call, label))
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if res.Model != f.local || f.providers.called[len(f.providers.called)-1] != f.local.String() {
				t.Errorf("answered by %s after calling %v, want only %s: the cloud model may not receive T0", res.Model, f.providers.called, f.local)
			}
		})
	}
}

// TestAskGenerateTiersEachPieceByWhereItCameFrom checks D-231 over a route
// whose one model may receive what the case allows: a question and a holdings
// card are T0 alone, so a route allowed T0 only answers them, as the design
// ruled for D-226; a market price adds T2, which such a route refuses; the
// calculator reads nothing and adds no tier; a tool the core's catalog doesn't
// list counts as T2 as well, failing closed; and a tool the call did not offer
// ran nothing and adds no tier.
func TestAskGenerateTiersEachPieceByWhereItCameFrom(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, tool, offered string
		allowed             []modelrouter.DataTier
		wantErr             error
	}{
		{name: "a holdings card over a route allowed T0 only", tool: "show", offered: "show", allowed: []modelrouter.DataTier{modelrouter.DataTierT0}},
		{name: "a market price over a route allowed T0 only", tool: "quote", offered: "quote", allowed: []modelrouter.DataTier{modelrouter.DataTierT0}, wantErr: modelrouter.ErrDataTierDenied},
		{name: "a market price over a route allowed T0 and T2", tool: "quote", offered: "quote", allowed: []modelrouter.DataTier{modelrouter.DataTierT0, modelrouter.DataTierT2}},
		{name: "the calculator over a route allowed T0 only", tool: "calc", offered: "calc", allowed: []modelrouter.DataTier{modelrouter.DataTierT0}},
		{name: "a tool the catalog doesn't list over a route allowed T0 only", tool: "mystery", offered: "mystery", allowed: []modelrouter.DataTier{modelrouter.DataTierT0}, wantErr: modelrouter.ErrDataTierDenied},
		{name: "a tool the catalog doesn't list over a route allowed T0 and T2", tool: "mystery", offered: "mystery", allowed: []modelrouter.DataTier{modelrouter.DataTierT0, modelrouter.DataTierT2}},
		{name: "a market price the call did not offer", tool: "quote", offered: "show", allowed: []modelrouter.DataTier{modelrouter.DataTierT0}},
		{name: "a holdings card over a route allowed public data only", tool: "show", offered: "show", allowed: []modelrouter.DataTier{modelrouter.DataTierT2}, wantErr: modelrouter.ErrDataTierDenied},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			ticket := admit(t, ask, askerToken)
			call := handOut(t, f, ask, ticket, tt.tool, tt.offered)
			f.store.settings.Policy = policyOf(f, tt.allowed...)
			called := len(f.providers.called)
			_, err := ask.Generate(t.Context(), "o", askerToken, ticket, withResult(call, modelrouter.DataTierInstructions))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Generate = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && len(f.providers.called) != called {
				t.Errorf("a refused call reached %v", f.providers.called[called:])
			}
		})
	}
}

// TestAskGenerateRefusesAResultOfACallItNeverHandedOut checks that a tool
// result answering no call the core handed out in the question, one made up or
// one of another question, is refused and audited, and nothing is called.
func TestAskGenerateRefusesAResultOfACallItNeverHandedOut(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	other := admit(t, ask, askerToken)
	elsewhere := handOut(t, f, ask, other, "quote", "quote")
	ticket := admit(t, ask, askerToken)
	for _, call := range []string{"made-up", elsewhere} {
		called, results := len(f.providers.called), len(f.audit.results)
		_, err := ask.Generate(t.Context(), "o", askerToken, ticket, withResult(call, modelrouter.DataTierT0))
		if !errors.Is(err, modelrouter.ErrUnknownAskToolCall) {
			t.Errorf("a result of %q = %v, want ErrUnknownAskToolCall", call, err)
		}
		if len(f.providers.called) != called || len(f.audit.results) != results+1 || f.audit.results[results].Outcome != app.OutcomeRefused {
			t.Errorf("a result of %q called %v and audited %+v, want one refusal and no call", call, f.providers.called[called:], f.audit.results[results:])
		}
	}
}

// TestAskGenerateNeverLetsALaterCallRenameAMarketPrice checks D-231 against a
// model that reuses a call's ID: once the core handed out a market price's
// call, an answer that asks for the calculator or a tool not offered under
// the same ID is withheld and audited as a refusal, and the price's result
// still holds T2, so a route allowed T0 alone refuses it and calls nothing.
func TestAskGenerateNeverLetsALaterCallRenameAMarketPrice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, tool, offered string
	}{
		{name: "the calculator", tool: "calc", offered: "calc"},
		{name: "a tool not offered", tool: "mystery", offered: "quote"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			ticket := admit(t, ask, askerToken)
			f.providers.toolCallIDs = []string{"same"}
			price := handOut(t, f, ask, ticket, "quote", "quote")
			f.providers.toolCalls, f.providers.toolName = 1, tt.tool
			res, err := ask.Generate(t.Context(), "o", askerToken, ticket, offering(tt.offered))
			if !errors.Is(err, modelrouter.ErrAskToolCallID) || len(res.ToolCalls) != 0 {
				t.Fatalf("an answer that reuses the price's call ID = %+v, %v; want it withheld with ErrAskToolCallID", res, err)
			}
			if last := f.audit.results[len(f.audit.results)-1]; last.Outcome != app.OutcomeRefused {
				t.Errorf("last audit result = %+v, want the refusal", last)
			}
			f.providers.toolCalls, f.providers.toolName = 0, ""
			f.store.settings.Policy = policyOf(f, modelrouter.DataTierT0)
			called := len(f.providers.called)
			_, err = ask.Generate(t.Context(), "o", askerToken, ticket, withResult(price, modelrouter.DataTierT0))
			if !errors.Is(err, modelrouter.ErrDataTierDenied) {
				t.Errorf("the price's result over a route allowed T0 only = %v, want ErrDataTierDenied: it is T2", err)
			}
			if len(f.providers.called) != called {
				t.Errorf("a refused call reached %v", f.providers.called[called:])
			}
		})
	}
}

// TestAskGenerateRefusesAToolCallWithoutAnID checks that an answer with a
// tool call that has no ID is withheld: no result could be placed by it.
func TestAskGenerateRefusesAToolCallWithoutAnID(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	ticket := admit(t, ask, askerToken)
	f.providers.toolCalls, f.providers.toolName, f.providers.toolCallIDs = 1, "quote", []string{""}
	res, err := ask.Generate(t.Context(), "o", askerToken, ticket, offering("quote"))
	if !errors.Is(err, modelrouter.ErrAskToolCallID) || len(res.ToolCalls) != 0 {
		t.Errorf("an answer with a tool call without an ID = %+v, %v; want it withheld with ErrAskToolCallID", res, err)
	}
}

// TestAskGenerateHoldsT1WhenOpinionsWereOn checks that a question admitted
// with opinions on holds a thesis's text (T1) on every call, even once the
// route no longer allows it, whatever its messages say.
func TestAskGenerateHoldsT1WhenOpinionsWereOn(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	f.store.settings.Opinions = true
	ticket := admit(t, ask, askerToken)
	if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, offering("show")); err != nil {
		t.Fatalf("Generate with T1 allowed: %v", err)
	}
	delete(f.store.settings.Policy, modelrouter.DataTierT1)
	_, err := ask.Generate(t.Context(), "o", askerToken, ticket, offering("show"))
	if !errors.Is(err, modelrouter.ErrDataTierDenied) {
		t.Errorf("Generate once T1 is no longer allowed = %v, want ErrDataTierDenied: the question may hold a thesis", err)
	}
	// A viewer never gets opinions (D-225): its question holds T0 only.
	if _, err := ask.Generate(t.Context(), "o", readerToken, admit(t, ask, readerToken), offering("show")); err != nil {
		t.Errorf("a viewer's question without T1 allowed: %v", err)
	}
}

// TestAskGenerateNeedsTheQuestionsTicket checks that every call presents the
// ticket Admit issued to its own session for its question, unexpired: a call
// without one is refused and audited, and nothing is called.
func TestAskGenerateNeedsTheQuestionsTicket(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		ticket func(t *testing.T, f *routerFixture, ask *app.Ask) string
	}{
		{name: "no ticket", ticket: func(*testing.T, *routerFixture, *app.Ask) string { return "" }},
		{name: "a ticket the core never issued", ticket: func(*testing.T, *routerFixture, *app.Ask) string { return "MADEUPTICKETVALUE" }},
		{name: "another session's ticket", ticket: func(t *testing.T, _ *routerFixture, ask *app.Ask) string {
			t.Helper()
			return admit(t, ask, readerToken)
		}},
		{name: "an expired ticket", ticket: func(t *testing.T, f *routerFixture, ask *app.Ask) string {
			t.Helper()
			ticket := admit(t, ask, askerToken)
			f.clock.t = f.clock.t.Add(3 * time.Minute)
			return ticket
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			_, err := ask.Generate(t.Context(), "o", askerToken, tt.ticket(t, f, ask), request(modelrouter.DataTierT0))
			if !errors.Is(err, modelrouter.ErrNoAskTicket) {
				t.Errorf("Generate = %v, want ErrNoAskTicket", err)
			}
			if len(f.providers.called) != 0 || len(f.audit.sent) != 0 {
				t.Errorf("called %v and audited %v, want no call", f.providers.called, f.audit.sent)
			}
			if len(f.audit.results) != 1 || f.audit.results[0].Outcome != app.OutcomeRefused || f.audit.results[0].Actor.ID != "session-owner" {
				t.Errorf("audit results = %+v, want one refusal for the asking session", f.audit.results)
			}
		})
	}
}

// TestAskGenerateCapsTheOutputTokens checks that the door sets every call's
// output limit (D-208): what the question has left of its 800 tokens when the
// caller asks for none or for more.
func TestAskGenerateCapsTheOutputTokens(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	f.providers.outputTokens = 300
	ticket := admit(t, ask, askerToken)
	for _, limit := range []int64{0, 5000, 100} {
		req := request(modelrouter.DataTierT0)
		req.MaxOutputTokens = limit
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, req); err != nil {
			t.Fatalf("Generate(%d): %v", limit, err)
		}
	}
	// 800, then 500 left of 800, then the 100 asked for.
	if diff := cmp.Diff([]int64{800, 500, 100}, f.providers.limits); diff != "" {
		t.Errorf("output limits sent (-want +got):\n%s", diff)
	}
	// 300 + 300 + 300 used: none left of 800.
	checkCap(t, f, ask, ticket, request(modelrouter.DataTierT0), modelrouter.CapOutputTokens)
}

// withTools is a request that offers the model a tool.
func withTools() *modelrouter.Request {
	req := request(modelrouter.DataTierT0)
	req.Tools = []modelrouter.Tool{{Name: "show"}}
	return req
}

// TestAskGenerateCapsRounds checks the caps of model calls a question may make
// (D-208): five rounds that offer tools and seven calls in all; past each the
// call is refused with its cap and nothing is called.
func TestAskGenerateCapsRounds(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	f.providers.outputTokens = 1
	ticket := admit(t, ask, askerToken)
	for i := range 5 {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, withTools()); err != nil {
			t.Fatalf("round %d with tools: %v", i+1, err)
		}
	}
	checkCap(t, f, ask, ticket, withTools(), modelrouter.CapToolRounds)
	for i := range 2 {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, request(modelrouter.DataTierT0)); err != nil {
			t.Fatalf("call %d without tools: %v", 6+i, err)
		}
	}
	checkCap(t, f, ask, ticket, request(modelrouter.DataTierT0), modelrouter.CapModelCalls)
}

// TestAskGenerateCapsToolCalls checks that no call of a question offers tools
// once the model asked for ten tool calls, and that a last call without tools
// still goes.
func TestAskGenerateCapsToolCalls(t *testing.T) {
	t.Parallel()
	f, ask := newAskFixture(t)
	f.providers.toolCalls = 6
	ticket := admit(t, ask, askerToken)
	for i := range 2 {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, withTools()); err != nil {
			t.Fatalf("round %d: %v", i+1, err)
		}
	}
	checkCap(t, f, ask, ticket, withTools(), modelrouter.CapToolCalls)
	f.providers.toolCalls = 0
	if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, request(modelrouter.DataTierT0)); err != nil {
		t.Errorf("the last round, without tools: %v", err)
	}
}

// checkCap checks that a call of the question with ticket is refused with cap,
// audited as a refusal, and calls nothing.
func checkCap(t *testing.T, f *routerFixture, ask *app.Ask, ticket string, req *modelrouter.Request, want modelrouter.AskCap) {
	t.Helper()
	called := len(f.providers.called)
	_, err := ask.Generate(t.Context(), "o", askerToken, ticket, req)
	capErr, ok := errors.AsType[*modelrouter.AskCapError](err)
	if !ok || capErr.Cap != want || !errors.Is(err, modelrouter.ErrAskQuestionSpent) {
		t.Errorf("Generate past the cap = %v, want %s", err, want)
	}
	if len(f.providers.called) != called {
		t.Errorf("a call past the cap reached %v", f.providers.called[called:])
	}
	if last := f.audit.results[len(f.audit.results)-1]; last.Outcome != app.OutcomeRefused {
		t.Errorf("last audit result = %+v, want the refusal", last)
	}
}

// TestAskAdmitIssuesATicketOnlyToAnAllowedQuestion checks that a refused
// question gets no ticket and that each allowed one gets its own.
func TestAskAdmitIssuesATicketOnlyToAnAllowedQuestion(t *testing.T) {
	t.Parallel()
	qs := &fakeQuestions{}
	_, ask := newAdmitFixture(t, app.Guards{}, qs, modelrouter.QuestionLimits{PerHour: 2, PerDay: 30})
	first, second := admit(t, ask, askerToken), admit(t, ask, askerToken)
	if first == second {
		t.Errorf("two questions got the same ticket")
	}
	refused, err := ask.Admit(t.Context(), "o", askerToken, "")
	if err != nil || refused.Decision != app.AdmitSessionLimit || refused.Ticket != "" {
		t.Errorf("a refused question = %+v, %v; want the session limit and no ticket", refused, err)
	}
}

// TestAskGenerateRefusesACallOfAnotherConversation checks that a question's
// ticket serves the conversation its first call starts: a call that presents
// the ticket with another question, or drops the messages before it, is
// refused as one without a valid ticket, audited and sent nowhere, and the
// question's own next round still goes.
func TestAskGenerateRefusesACallOfAnotherConversation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		req  func() *modelrouter.Request
	}{
		{name: "another question", req: func() *modelrouter.Request {
			req := offering("show")
			req.Messages[1].Content = "SECRET-OTHER-QUESTION"
			return req
		}},
		{name: "the system prompt changed", req: func() *modelrouter.Request {
			req := offering("show")
			req.Messages[0].Content = "other instructions"
			return req
		}},
		{name: "a new conversation of one message", req: func() *modelrouter.Request {
			req := offering("show")
			req.Messages = req.Messages[1:]
			return req
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			ticket := admit(t, ask, askerToken)
			call := handOut(t, f, ask, ticket, "show", "show")
			called, audited := len(f.providers.called), len(f.audit.results)
			_, err := ask.Generate(t.Context(), "o", askerToken, ticket, tt.req())
			if !errors.Is(err, modelrouter.ErrAskOtherConversation) || !errors.Is(err, modelrouter.ErrNoAskTicket) {
				t.Errorf("Generate = %v, want ErrAskOtherConversation, an ErrNoAskTicket", err)
			}
			if len(f.providers.called) != called {
				t.Errorf("a call of another conversation reached %v", f.providers.called[called:])
			}
			if got := f.audit.results[audited:]; len(got) != 1 || got[0].Outcome != app.OutcomeRefused {
				t.Errorf("audit results = %+v, want one refusal", got)
			}
			if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, withResult(call, modelrouter.DataTierT0)); err != nil {
				t.Errorf("the question's own next round: %v", err)
			}
		})
	}
}

// TestAskGenerateGivesBackACallTheRouterNeverSent checks that a call the
// router refuses before it sends anything (the switch, the data tiers, the
// day's budget, a price it can't count) gives back to the question the model
// call, round and output tokens it took, so the question still has all seven
// calls once the refusal is over, and that a call a provider was sent stays
// counted however it ends.
func TestAskGenerateGivesBackACallTheRouterNeverSent(t *testing.T) {
	t.Parallel()
	today := "2026-01-02"
	tests := []struct {
		name   string
		refuse func(t *testing.T, f *routerFixture, usage *fakeUsage) (undo func())
	}{
		{name: "the switch is off", refuse: func(_ *testing.T, f *routerFixture, _ *fakeUsage) func() {
			f.store.settings.Switch.Enabled = false
			return func() { f.store.settings.Switch.Enabled = true }
		}},
		{name: "no model may take the question's data", refuse: func(_ *testing.T, f *routerFixture, _ *fakeUsage) func() {
			policy := f.store.settings.Policy
			f.store.settings.Policy = policyOf(f)
			return func() { f.store.settings.Policy = policy }
		}},
		{name: "the day's budget is spent", refuse: func(t *testing.T, _ *routerFixture, usage *fakeUsage) func() {
			t.Helper()
			usage.mu.Lock()
			defer usage.mu.Unlock()
			usage.byDay = map[string]kernel.Decimal{today: decimalOf(t, "1")}
			return func() {
				usage.mu.Lock()
				defer usage.mu.Unlock()
				usage.byDay = nil
			}
		}},
		{name: "the budget can't price the model", refuse: func(_ *testing.T, f *routerFixture, _ *fakeUsage) func() {
			locations := f.providers.locations
			f.providers.locations = nil
			return func() { f.providers.locations = locations }
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			usage := &fakeUsage{}
			f := guardedFixture(t, app.Guards{Budget: budgetOf(t, "1"), Usage: usage})
			f.providers.outputTokens = 1
			ask := app.NewAsk(fakeAskers{askerToken: {Kind: app.ActorOwner, ID: "session-owner"}}, f.store, f.router).WithToolTiers(toolTiers())
			ticket := admit(t, ask, askerToken)
			undo := tt.refuse(t, f, usage)
			checkRefused(t, f, ask, ticket, 8)
			undo()
			checkAllCallsLeft(t, f, ask, ticket)
		})
	}
	t.Run("a call a provider was sent stays counted", func(t *testing.T) {
		t.Parallel()
		f, ask := newAskFixture(t)
		f.providers.answers["ollama/qwen3:8b"] = errBoom
		ticket := admit(t, ask, askerToken)
		for i := range 7 {
			if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, request(modelrouter.DataTierT0)); err == nil {
				t.Fatalf("call %d to a failing provider answered", i+1)
			}
		}
		checkCap(t, f, ask, ticket, request(modelrouter.DataTierT0), modelrouter.CapModelCalls)
	})
}

// checkRefused checks that n calls of the question of ticket that offer tools
// are each refused and none reaches a provider.
func checkRefused(t *testing.T, f *routerFixture, ask *app.Ask, ticket string, n int) {
	t.Helper()
	for i := range n {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, withTools()); err == nil {
			t.Fatalf("refused call %d went", i+1)
		}
	}
	if len(f.providers.called) != 0 {
		t.Fatalf("refused calls reached %v", f.providers.called)
	}
}

// checkAllCallsLeft checks that the question of ticket still has all its
// calls: five rounds that offer tools and two that don't, and no more.
func checkAllCallsLeft(t *testing.T, f *routerFixture, ask *app.Ask, ticket string) {
	t.Helper()
	for i := range 5 {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, withTools()); err != nil {
			t.Fatalf("round %d with tools: %v", i+1, err)
		}
	}
	for i := range 2 {
		if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, request(modelrouter.DataTierT0)); err != nil {
			t.Fatalf("call %d without tools: %v", 6+i, err)
		}
	}
	checkCap(t, f, ask, ticket, request(modelrouter.DataTierT0), modelrouter.CapModelCalls)
}
