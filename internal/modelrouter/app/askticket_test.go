package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
)

// labelled is a request whose messages carry the labels a caller chose: the
// question and a card of holdings, each labelled as the caller pleases.
func labelled(question, card modelrouter.DataTier) *modelrouter.Request {
	return &modelrouter.Request{Messages: []modelrouter.Message{
		{Role: modelrouter.MessageSystem, Content: "the box's instructions", DataTier: modelrouter.DataTierInstructions},
		{Role: modelrouter.MessageUser, Content: "SECRET-QUESTION-TEXT", DataTier: question},
		{Role: modelrouter.MessageTool, Content: "SECRET-HOLDINGS", ToolCallID: "c1", DataTier: card},
	}}
}

// TestAskGenerateHoldsT0WhateverTheCallerLabels checks that the door decides
// the tiers of a call itself (D-206): holdings a caller labels instructions or
// public data still hold T0, so they never reach a model the owner allowed for
// public data only. The fixture's cloud model may receive T2 alone, and the
// local one T0 and T2.
func TestAskGenerateHoldsT0WhateverTheCallerLabels(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		question, card modelrouter.DataTier
	}{
		{name: "holdings labelled instructions, the question public", question: modelrouter.DataTierT2, card: modelrouter.DataTierInstructions},
		{name: "everything labelled public", question: modelrouter.DataTierT2, card: modelrouter.DataTierT2},
		{name: "everything labelled instructions", question: modelrouter.DataTierInstructions, card: modelrouter.DataTierInstructions},
		{name: "no labels at all", question: "", card: ""},
		{name: "labels that are no tier", question: "T9", card: "secret"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			res, err := ask.Generate(t.Context(), "o", askerToken, admit(t, ask, askerToken), labelled(tt.question, tt.card))
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if res.Model != f.local || len(f.providers.called) != 1 {
				t.Errorf("answered by %s after calling %v, want only %s: the cloud model may not receive T0", res.Model, f.providers.called, f.local)
			}
		})
	}
}

func TestAskGenerateIsRefusedWhenNoModelMayReceiveT0AndT2(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		policy func(f *routerFixture) modelrouter.DataTierPolicy
	}{
		{name: "public data only", policy: func(f *routerFixture) modelrouter.DataTierPolicy {
			return modelrouter.DataTierPolicy{modelrouter.DataTierT2: {f.cloud, f.local}}
		}},
		{name: "the portfolio only", policy: func(f *routerFixture) modelrouter.DataTierPolicy {
			return modelrouter.DataTierPolicy{modelrouter.DataTierT0: {f.local}}
		}},
		{name: "each on another model", policy: func(f *routerFixture) modelrouter.DataTierPolicy {
			return modelrouter.DataTierPolicy{modelrouter.DataTierT0: {f.local}, modelrouter.DataTierT2: {f.cloud}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, ask := newAskFixture(t)
			ticket := admit(t, ask, askerToken)
			f.store.settings.Policy = tt.policy(f)
			_, err := ask.Generate(t.Context(), "o", askerToken, ticket, labelled(modelrouter.DataTierT2, modelrouter.DataTierInstructions))
			if !errors.Is(err, modelrouter.ErrDataTierDenied) {
				t.Errorf("Generate = %v, want ErrDataTierDenied", err)
			}
			if len(f.providers.called) != 0 {
				t.Errorf("called %v, want no model", f.providers.called)
			}
		})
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
	if _, err := ask.Generate(t.Context(), "o", askerToken, ticket, labelled(modelrouter.DataTierT2, modelrouter.DataTierT2)); err != nil {
		t.Fatalf("Generate with T1 allowed: %v", err)
	}
	delete(f.store.settings.Policy, modelrouter.DataTierT1)
	_, err := ask.Generate(t.Context(), "o", askerToken, ticket, labelled(modelrouter.DataTierT2, modelrouter.DataTierT2))
	if !errors.Is(err, modelrouter.ErrDataTierDenied) {
		t.Errorf("Generate once T1 is no longer allowed = %v, want ErrDataTierDenied: the question may hold a thesis", err)
	}
	// A viewer never gets opinions (D-225): its question holds T0 and T2 only.
	if _, err := ask.Generate(t.Context(), "o", readerToken, admit(t, ask, readerToken), labelled(modelrouter.DataTierT2, modelrouter.DataTierT2)); err != nil {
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
