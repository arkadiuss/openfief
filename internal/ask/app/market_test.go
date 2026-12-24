package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// TestTheMarketPriceToolIsOfferedWhereAConnectorRunsAndTheRouteMayReceiveT2
// checks D-226: on an install with a market-data connector and over a route
// whose models may receive the question's T0 and the card's T2, the model is
// told the market price tool with the others, the router is asked about the
// two tiers together before anything is sent, and a call of it shows its card,
// whose result goes to the model as T2.
func TestTheMarketPriceToolIsOfferedWhereAConnectorRunsAndTheRouteMayReceiveT2(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "market_price", ArgumentsJSON: `{"query":"NVDA"}`}),
		say("NVDA closed at the price on the card.", "c1"),
	}
	got, err := f.askQuotes(true)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(answer.Tools()); f.toolsTold() != want {
		t.Errorf("the model was told %d tools, want all %d, the market price tool among them", f.toolsTold(), want)
	}
	if diff := cmp.Diff([]modelrouter.DataTierSet{{tierT0, tierT2}, {tierT0, tierT2}}, f.port.permitted); diff != "" {
		t.Errorf("tiers asked about before the first call and for the card (-want +got):\n%s", diff)
	}
	if len(got.Cards) != 1 || len(got.Withheld) != 0 {
		t.Fatalf("cards shown %v, withheld %v; want the price card and none withheld", titles(got.Cards), got.Withheld)
	}
	tools := toolMessages(f.port.requests[1])
	if len(tools) != 1 || tools[0].DataTier != tierT2 || !strings.Contains(tools[0].Content, secretAsk) {
		t.Errorf("the tool result sent = %+v, want the card, tagged T2", tools)
	}
	if want := []answer.Command{answer.CommandQuote}; !slices.Equal(f.ran, want) {
		t.Errorf("ran %v, want the quote command", f.ran)
	}
}

// TestTheMarketPriceToolIsNotOfferedOverARouteThatMayNotReceiveT2 checks D-226's
// refusal: over a route whose models are allowed T0 and not T2, the tool is left
// out of what the model is told, the system prompt says that prices need a model
// cleared for market data, nothing runs, and the answer shows no price card.
func TestARouteAllowedT0OnlyAnswersAValueQuestion(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0)
	f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}), say("It is worth what the card says.", "c1")}
	got, err := f.askQuotes(true)
	if err != nil || got.Outcome != ask.OutcomeAnswered || len(got.Cards) != 1 {
		t.Fatalf("answer = %+v, %v; want the model's answer with the value card: the box's own text carries no tier, so a route allowed T0 alone is not refused", got, err)
	}
	if f.port.refused != 0 {
		t.Errorf("the router refused %d calls, want none", f.port.refused)
	}
}

// TestTheMarketPriceToolIsNotOfferedOverARouteThatMayNotReceiveT2 is D-226's refusal,
// next to the T0-only route that still answers everything else.
func TestTheMarketPriceToolIsNotOfferedOverARouteThatMayNotReceiveT2(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0)
	f.port.replies = []modelrouter.Result{say("Prices need a model cleared for market data, and the owner can allow it in Settings.")}
	got, err := f.askQuotes(true)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(answer.Tools()) - 1; f.toolsTold() != want {
		t.Errorf("the model was told %d tools, want %d: every tool but the market price one", f.toolsTold(), want)
	}
	first := f.port.requests[0][0]
	if first.Role != modelrouter.MessageSystem || !strings.Contains(first.Content, noMarketRouteNotice) || !strings.Contains(first.Content, "cleared for market data") {
		t.Errorf("the system message = %q, want the prompt and the notice that prices need a model cleared for market data", first.Content)
	}
	checkNoPriceCard(t, f, &got)
}

// checkNoPriceCard checks that nothing ran and no card was shown, that the router was asked once before
// the first call, and that the answer says prices need a model cleared for market data.
func checkNoPriceCard(t *testing.T, f *loopFixture, got *ask.Answer) {
	t.Helper()
	if len(f.ran) != 0 || len(got.Cards) != 0 {
		t.Errorf("ran %v and showed %v, want no tool run and no card: the tool was not offered", f.ran, titles(got.Cards))
	}
	if want := []modelrouter.DataTierSet{{tierT0, tierT2}}; !slices.EqualFunc(f.port.permitted, want, slices.Equal) {
		t.Errorf("tiers asked about = %v, want only the one before the first call", f.port.permitted)
	}
	if !strings.Contains(got.Text, "cleared for market data") {
		t.Errorf("the answer = %q, want the model's, that prices need a model cleared for market data", got.Text)
	}
}

// TestTheMarketPriceToolIsNotOfferedWhereNoConnectorAnswers checks that an
// install the read API's settings say has no market-data connector, such as a
// demo, is not told the tool either, nothing asks the router about T2 for it,
// and a call of the tool anyway is an unknown tool that runs nothing: the
// router's lists are no part of it.
func TestTheMarketPriceToolIsNotOfferedWhereNoConnectorAnswers(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "market_price", ArgumentsJSON: `{"query":"NVDA"}`}), say("I can't look prices up here.")}
	if _, err := f.askQuotes(false); err != nil {
		t.Fatal(err)
	}
	if tools := toolMessages(f.port.requests[1]); len(tools) != 1 || !strings.Contains(tools[0].Content, "there is no tool called market_price") || len(f.ran) != 0 {
		t.Errorf("tool results %+v, ran %v; want a call of the tool that was not offered answered as an unknown tool, run by nothing", tools, f.ran)
	}
	if want := len(answer.Tools()) - 1; f.toolsTold() != want {
		t.Errorf("the model was told %d tools, want %d", f.toolsTold(), want)
	}
	if first := f.port.requests[0][0]; first.Content != ask.SystemPrompt(today(t), false) {
		t.Errorf("the system message = %q, want the prompt alone: with no connector the box adds nothing", first.Content)
	}
	if len(f.port.permitted) != 0 {
		t.Errorf("the router was asked about %v, want nothing: there is no connector to ask for", f.port.permitted)
	}
}

// TestAMarketPriceCardIsWithheldWhenTheRouteStopsAllowingT2 checks D-206 per
// result, as for every tool: if the route may no longer receive T2 when the card
// comes back, the card is withheld, the model is told so without its data, the
// page names the card, and the price never joins the conversation.
func TestAMarketPriceCardIsWithheldWhenTheRouteStopsAllowingT2(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.flips = true
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "market_price", ArgumentsJSON: `{"query":"NVDA"}`}),
		say("I could not read the price."),
	}
	got, err := f.askQuotes(true)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]ask.Withheld{{Label: "Market price", Tier: string(tierT2), Data: tierWords(tierT2)}}, got.Withheld); diff != "" {
		t.Errorf("withheld (-want +got):\n%s", diff)
	}
	tools := toolMessages(f.port.requests[1])
	if len(tools) != 1 || !isRefusalWithoutData(&tools[0]) {
		t.Errorf("the tool result sent = %+v, want a refusal with no data", tools)
	}
	if len(got.Cards) != 0 {
		t.Errorf("cards shown = %v, want none", titles(got.Cards))
	}
}

// TestARouteAllowedT0OnlyIsOfferedCalcAndItsResultPasses checks that calc adds no
// data tier (D-228): over a route whose models are allowed T0 and not T2 the tool
// is told to the model, it runs, its card is shown, its result goes to the model
// tagged as the box's own text, and the router is never asked about a tier for it.
func TestARouteAllowedT0OnlyIsOfferedCalcAndItsResultPasses(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0)
	f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "calc", ArgumentsJSON: `{"expression":"0.1 + 0.2"}`}), say("It is 0.3.", "c1")}
	got, err := f.askQuotes(false)
	if err != nil || got.Outcome != ask.OutcomeAnswered || len(got.Cards) != 1 || len(got.Withheld) != 0 {
		t.Fatalf("answer = %+v, %v; want the model's answer with the calc card and nothing withheld", got, err)
	}
	tools := toolMessages(f.port.requests[1])
	if len(tools) != 1 || tools[0].DataTier != tierInstructions {
		t.Errorf("the tool result sent = %+v, want the calc card tagged %s", tools, tierInstructions)
	}
	for _, asked := range f.port.permitted {
		if slices.Contains(asked, tierT2) {
			t.Errorf("the router was asked about %v: calc needs no T2", asked)
		}
	}
	if f.port.refused != 0 {
		t.Errorf("the router refused %d calls, want none", f.port.refused)
	}
}
