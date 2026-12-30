package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// TestModelLoopShowsExactlyTheCardsUsed checks that the answer is the model's
// text with the cards its tool calls produced, in the order it called them,
// and no other.
func TestModelLoopShowsExactlyTheCardsUsed(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "allocation", ArgumentsJSON: `{"by":"currency"}`}, modelrouter.ToolCall{ID: "2", Name: "value", ArgumentsJSON: `{}`}),
		calling(modelrouter.ToolCall{ID: "3", Name: "show", ArgumentsJSON: `{"name":"bonds"}`}),
		say("  Mostly PLN.  ", "c1", "c2", "c3"),
	}
	got, err := f.ask("how am I doing?")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"Mostly PLN.", "p/m", "answered"}, []string{got.Text, got.Model, string(got.Outcome)}); diff != "" {
		t.Errorf("answer's text, model and outcome, want the model's trimmed text under its name (-want +got):\n%s", diff)
	}
	wantCmds := []answer.Command{answer.CommandAllocation, answer.CommandValue, answer.CommandShow}
	if diff := cmp.Diff(wantCmds, f.ran); diff != "" {
		t.Errorf("commands run (-want +got):\n%s", diff)
	}
	wantTitles := []string{fmt.Sprintf("Card %d", answer.CommandAllocation), fmt.Sprintf("Card %d", answer.CommandValue), fmt.Sprintf("Card %d", answer.CommandShow)}
	if diff := cmp.Diff(wantTitles, titles(got.Cards)); diff != "" {
		t.Errorf("cards shown (-want +got):\n%s", diff)
	}
	if len(got.Withheld) != 0 || len(f.port.requests) != 3 {
		t.Fatalf("withheld %v and the model asked %d times, want none and 3", got.Withheld, len(f.port.requests))
	}
	// Every card the model was sent is one the page shows, and the other way round.
	shown := make([]string, 0, len(got.Cards))
	for i := range f.made {
		shown = append(shown, answer.CardResult(&f.made[i], answer.CardID(i+1)))
	}
	sent := make([]string, 0, 4)
	for _, m := range toolMessages(f.port.requests[2]) {
		sent = append(sent, m.Content)
	}
	if diff := cmp.Diff(shown, sent); diff != "" {
		t.Errorf("tool results sent against cards shown (-shown +sent):\n%s", diff)
	}
}

// TestModelLoopTagsEveryMessageWithATier checks the tiers the router gets
// (D-206): the system prompt is the box's own text and the question T0, each tool result
// carries its tool's tier, a refusal carries none of the data's, and what the
// model said after it read the portfolio carries the most sensitive tier.
func TestModelLoopTagsEveryMessageWithATier(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "2", Name: "nope", ArgumentsJSON: `{}`}),
		say("ok"),
	}
	if _, err := f.ask("value?"); err != nil {
		t.Fatal(err)
	}
	want := []string{"system:instructions", "user:T0", "assistant:T0", "tool:T0", "tool:instructions"}
	if diff := cmp.Diff(want, roleTiers(f.port.requests[1])); diff != "" {
		t.Errorf("messages of the second round (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"system:instructions", "user:T0"}, roleTiers(f.port.requests[0])); diff != "" {
		t.Errorf("messages of the first round (-want +got):\n%s", diff)
	}
}

// TestModelLoopRefusesEachToolResultAboveWhatTheRouteAllows checks D-206 per
// tool result: with a model that may receive T0 and public data but not one
// fief's data (TF), the card of the TF tool is withheld, the model is told so
// without any of its data, the page names the card, and a T0 card still goes
// through. The question is T0, so a route with no T0 is refused before this
// (TestTheRoutersErrorsAreOutcomes).
func TestModelLoopRefusesEachToolResultAboveWhatTheRouteAllows(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "what_needs_me", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "2", Name: "sync_status", ArgumentsJSON: `{"connector":"xtb"}`}),
		say("I could not read the sync status.", "c1"),
	}
	got, err := f.ask("what is wrong?")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]ask.Withheld{{Label: "Sync status", Tier: string(tierTF), Data: tierWords(tierTF)}}, got.Withheld); diff != "" {
		t.Errorf("withheld (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{fmt.Sprintf("Card %d", answer.CommandNeeds)}, titles(got.Cards)); diff != "" {
		t.Errorf("cards shown (-want +got):\n%s", diff)
	}
	tools := toolMessages(f.port.requests[1])
	if len(tools) != 2 {
		t.Fatalf("%d tool results sent, want 2", len(tools))
	}
	shown, refused := tools[0], tools[1]
	if !isRefusalWithoutData(&refused) {
		t.Errorf("the refused tool result = %+v, want a refusal with no data, tagged public", refused)
	}
	if !strings.Contains(shown.Content, secretAsk) || shown.DataTier != tierT0 {
		t.Errorf("the shown tool result = %+v, want the card's data", shown)
	}
	// The router is asked about the conversation's tiers together, per result.
	wantAsked := []modelrouter.DataTierSet{{tierT0}, {tierT0, tierTF}}
	if diff := cmp.Diff(wantAsked, f.port.permitted); diff != "" {
		t.Errorf("tiers asked about (-want +got):\n%s", diff)
	}
}

// TestModelLoopIsBounded checks the loop's limits (D-203, D-208): up to five
// calls of the model that offer the tools and one last that offers none so
// the model must answer, and at most ten tools run, the calls beyond that
// refused; once the model has asked for ten, no round offers tools again.
func TestModelLoopIsBounded(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	one := modelrouter.ToolCall{ID: "c", Name: "value", ArgumentsJSON: `{}`}
	for range 10 {
		f.port.replies = append(f.port.replies, calling(one, one, one))
	}
	got, err := f.ask("endless")
	if err != nil {
		t.Fatal(err)
	}
	limits := ask.DefaultLimits()
	// Each round offers the tools while the model has asked for fewer than ten
	// calls, three a round: rounds 1 to 4; the rest offer none.
	wantOffered := []int{f.toldWithoutPrices(), f.toldWithoutPrices(), f.toldWithoutPrices(), f.toldWithoutPrices(), 0, 0}
	if diff := cmp.Diff(wantOffered, f.port.offered); diff != "" {
		t.Errorf("tools offered per round (-want +got):\n%s", diff)
	}
	if len(f.ran) != limits.ToolCalls {
		t.Errorf("%d tools ran, want at most %d for one question", len(f.ran), limits.ToolCalls)
	}
	if got.Outcome != ask.OutcomeUnfinished || got.Model != "" {
		t.Errorf("answer = %+v, want the card of a model that didn't finish", got)
	}
	// The calls over the limit still got an answer: a refusal the model can read.
	if !slices.ContainsFunc(toolMessages(f.port.requests[limits.ToolRounds]), func(m modelrouter.Message) bool {
		return strings.Contains(m.Content, "too many tool calls")
	}) {
		t.Errorf("no tool call was refused for the limit")
	}
}

// TestModelLoopOffersToolsForFiveRoundsUnderTheCallLimit checks that a model
// that asks for one tool a round is offered the tools for the five rounds and
// not after.
func TestModelLoopOffersToolsForFiveRoundsUnderTheCallLimit(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	one := modelrouter.ToolCall{ID: "c", Name: "value", ArgumentsJSON: `{}`}
	for range 10 {
		f.port.replies = append(f.port.replies, calling(one))
	}
	if _, err := f.ask("endless"); err != nil {
		t.Fatal(err)
	}
	told := f.toldWithoutPrices()
	if diff := cmp.Diff([]int{told, told, told, told, told, 0}, f.port.offered); diff != "" {
		t.Errorf("tools offered per round (-want +got):\n%s", diff)
	}
}

// TestModelLoopStopsAtTheOutputTokenLimit checks D-208's 800 tokens per
// question: each call is limited to what is left of them, and once the
// calls have used them all no more are made, however many rounds remain.
func TestModelLoopStopsAtTheOutputTokenLimit(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.used = 300
	one := modelrouter.ToolCall{ID: "c", Name: "value", ArgumentsJSON: `{}`}
	for range 10 {
		f.port.replies = append(f.port.replies, calling(one))
	}
	got, err := f.ask("endless")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]int64{800, 500, 200}, f.port.maxTokens); diff != "" {
		t.Errorf("token limit of each call (-want +got):\n%s", diff)
	}
	if got.Outcome != ask.OutcomeOutOfTokens {
		t.Errorf("answer = %+v, want the card of a model that spent its tokens", got)
	}
}

// TestModelLoopLimitsAreConfigurable checks that the limits a loop is given
// are the ones it keeps, not the defaults.
func TestModelLoopLimitsAreConfigurable(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.a.limits = ask.Limits{ToolRounds: 1, ToolCalls: 1, OutputTokens: 50, Deadline: time.Minute, CallTimeout: time.Minute}
	one := modelrouter.ToolCall{ID: "c", Name: "value", ArgumentsJSON: `{}`}
	f.port.replies = []modelrouter.Result{calling(one, one), say("ok")}
	if _, err := f.ask("two tools"); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]int{f.toldWithoutPrices(), 0}, f.port.offered); diff != "" {
		t.Errorf("tools offered per round (-want +got):\n%s", diff)
	}
	if len(f.ran) != 1 {
		t.Errorf("%d tools ran, want the configured 1", len(f.ran))
	}
	if diff := cmp.Diff([]int64{50, 50}, f.port.maxTokens); diff != "" {
		t.Errorf("token limit of each call (-want +got):\n%s", diff)
	}
}

func TestModelLoopBadCallsGetAFailureAndRunNothing(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(
			modelrouter.ToolCall{ID: "1", Name: "delete_everything", ArgumentsJSON: `{}`},
			modelrouter.ToolCall{ID: "2", Name: "show", ArgumentsJSON: `{"name":"` + secretAsk + `","kind":"nonsense"}`},
			modelrouter.ToolCall{ID: "3", Name: "value", ArgumentsJSON: `not json`},
		),
		say("I could not."),
	}
	got, err := f.ask("do something")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.ran) != 0 || len(got.Cards) != 0 {
		t.Errorf("ran %v and showed %d cards, want nothing: no call was valid", f.ran, len(got.Cards))
	}
	for _, m := range toolMessages(f.port.requests[1]) {
		if !strings.HasPrefix(m.Content, `{"error":`) || m.DataTier != tierInstructions || strings.Contains(m.Content, secretAsk) {
			t.Errorf("tool result %+v, want a failure that holds none of the arguments", m)
		}
	}
	if got.Text != "I could not." || got.Model != "p/m" {
		t.Errorf("answer = %+v", got)
	}
}

func TestModelLoopToolReadFailures(t *testing.T) {
	t.Parallel()
	t.Run("a failed read is a failure the model reads, with none of the error", func(t *testing.T) {
		t.Parallel()
		f := newLoopFixture(t, tierT0, tierT2)
		f.fail[answer.CommandValue] = fmt.Errorf("GetThing: %w", connect.NewError(connect.CodeNotFound, errSecret))
		f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}), say("no")}
		got, err := f.ask("value?")
		if err != nil {
			t.Fatal(err)
		}
		tool := toolMessages(f.port.requests[1])[0]
		if tool.Content != `{"error":"the data could not be read"}` || len(got.Cards) != 0 {
			t.Errorf("tool result %q, cards %d; want the plain failure and no card", tool.Content, len(got.Cards))
		}
	})
	t.Run("a session that ended ends the question", func(t *testing.T) {
		t.Parallel()
		f := newLoopFixture(t, tierT0, tierT2)
		f.fail[answer.CommandValue] = connect.NewError(connect.CodeUnauthenticated, nil)
		f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`})}
		if _, err := f.ask("value?"); !errors.Is(err, ErrNoSession) {
			t.Errorf("error = %v, want ErrNoSession", err)
		}
	})
	t.Run("a router that fails the tier check ends the question", func(t *testing.T) {
		t.Parallel()
		f := newLoopFixture(t, tierT0, tierT2)
		f.port.permitErr = modelsapp.ErrProviderUnavailable
		f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`})}
		got, err := f.ask("value?")
		if err != nil || got.Outcome != ask.OutcomeModelDown {
			t.Errorf("answer = %+v, %v; want the card of a model that didn't answer", got, err)
		}
	})
}

// TestModelQuestionIsT0 checks the author's correction of D-206 for the Ask
// box: the question is the owner's own words, which may carry amounts or
// holdings, so it is T0 like a tool's result. A route whose models may not
// receive T0 is refused, with nothing sent and no tool run, however public
// the rest is; one that may receive it is asked.
func TestModelQuestionIsT0(t *testing.T) {
	t.Parallel()
	testQuestionRefusedWithoutT0(t)
	t.Run("a route with T0 is asked, the question tagged T0", func(t *testing.T) {
		t.Parallel()
		f := newLoopFixture(t, tierT0, tierT2)
		got, err := f.ask("what is my value?")
		if err != nil || got.Text != "done" {
			t.Fatalf("answer = %+v, %v", got, err)
		}
		if diff := cmp.Diff([]string{"system:instructions", "user:T0"}, roleTiers(f.port.requests[0])); diff != "" {
			t.Errorf("messages (-want +got):\n%s", diff)
		}
	})
}

// testQuestionRefusedWithoutT0 is the refusal half of TestModelQuestionIsT0.
func testQuestionRefusedWithoutT0(t *testing.T) {
	t.Helper()
	t.Run("a route without T0 is refused before anything is sent", func(t *testing.T) {
		t.Parallel()
		f := newLoopFixture(t, tierT2)
		got, err := f.ask("I hold 1 000,00 PLN of X, is that too much?")
		if err != nil {
			t.Fatal(err)
		}
		if got.Outcome != ask.OutcomeTierDenied || got.Text != "" {
			t.Errorf("answer = %+v, want tier-denied and no text", got)
		}
		if f.port.refused != 1 || len(f.ran) != 0 || len(f.port.permitted) != 0 {
			t.Errorf("refused %d times, ran %v, asked about tiers %v; want one refusal and nothing else", f.port.refused, f.ran, f.port.permitted)
		}
	})
}

// TestModelAnswerNeverLogsTheQuestionOrTheAnswer runs a whole question with a
// secret in the question, the model's tool arguments and answer, and a card,
// and checks no log line holds it (GR-12).
func TestModelAnswerNeverLogsTheQuestionOrTheAnswer(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.fail[answer.CommandShow] = errSecret
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "2", Name: "show", ArgumentsJSON: `{"name":"` + secretAsk + `"}`}),
		say("the answer is "+secretAsk, "c1"),
	}
	got, err := f.ask("my question is " + secretAsk)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Text, secretAsk) {
		t.Errorf("answer text = %q", got.Text)
	}
	if f.logs.Len() != 0 {
		t.Errorf("a normal question logged %q, want nothing", f.logs.String())
	}
}

func TestModelAnswerText(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	long := strings.Repeat("é", 4010)
	tests := []struct {
		name, reply, want string
	}{
		{"trimmed", "  hello  ", "hello"},
		{"cut at the limit", long, strings.Repeat("é", 4000) + "…"},
	}
	for _, tt := range tests {
		f.port.replies = []modelrouter.Result{say(tt.reply)}
		got, err := f.ask("q")
		if err != nil || got.Text != tt.want {
			t.Errorf("%s: text = %q, %v; want %q", tt.name, got.Text, err, tt.want)
		}
	}
}

// TestTheModelsPeriodCallsAskWhatTheTypedCommandsAsk checks that the model's
// value and performance tools, called for a period, run the very query a typed
// command of the same period makes (D-203): the box's tools are its commands'
// answerers and nothing more.
func TestTheModelsPeriodCallsAskWhatTheTypedCommandsAsk(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	var mu sync.Mutex
	var ran []answer.Query
	run := f.a.run
	f.a.run = func(ctx context.Context, who answer.Caller, q *answer.Query) (answer.Card, error) {
		mu.Lock()
		ran = append(ran, *q)
		mu.Unlock()
		return run(ctx, who, q)
	}
	f.port.replies = []modelrouter.Result{
		calling(
			modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{"period":{"from":"2025-11-01","to":"2025-11-30"}}`},
			modelrouter.ToolCall{ID: "2", Name: "performance", ArgumentsJSON: `{"month":"2025-11"}`},
			modelrouter.ToolCall{ID: "3", Name: "performance", ArgumentsJSON: `{"from":"2025-11-01","to":"2025-11-30"}`},
		),
		say("done", "c1", "c2", "c3"),
	}
	if _, err := f.ask("how did November go?"); err != nil {
		t.Fatal(err)
	}
	day := today(t)
	want := make([]answer.Query, 0, 3)
	for _, typed := range []string{"value change from 2025-11-01 to 2025-11-30", "performance in november 2025", "performance from 2025-11-01 to 2025-11-30"} {
		q, ok := answer.Parse(typed, day)
		if !ok {
			t.Fatalf("answer.Parse(%q) is no command", typed)
		}
		want = append(want, q)
	}
	order := func(qs []answer.Query) {
		slices.SortFunc(qs, func(a, b answer.Query) int {
			return int(a.Command)*100 + int(a.Period.Kind) - int(b.Command)*100 - int(b.Period.Kind)
		})
	}
	order(want)
	order(ran)
	if diff := cmp.Diff(want, ran); diff != "" {
		t.Errorf("queries run by the tools against the typed commands' (-typed +tools):\n%s", diff)
	}
}
