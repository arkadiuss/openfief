package app

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

func TestTheModelsToolResultsCarryTheIDsItNamesCardsBy(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "2", Name: "nope", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "3", Name: "allocation", ArgumentsJSON: `{}`}),
		say("x", "c2"),
	}
	if _, err := f.ask("q"); err != nil {
		t.Fatal(err)
	}
	results := toolMessages(f.port.requests[1])
	if len(results) != 3 || !strings.HasPrefix(results[0].Content, `{"id":"c1",`) || strings.Contains(results[1].Content, `"id"`) || !strings.HasPrefix(results[2].Content, `{"id":"c2",`) {
		t.Errorf("tool results = %+v, want ids on the two cards that ran, in order, and none on the failure", results)
	}
}

func TestTheAnswerShowsTheCardsItNamesInTheOrderItNamesThem(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "allocation", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "2", Name: "value", ArgumentsJSON: `{}`}, modelrouter.ToolCall{ID: "3", Name: "show", ArgumentsJSON: `{"name":"x"}`}),
		say("x", "c3", "c1", "c3"),
	}
	got, conv, err := f.askConv("q")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{fmt.Sprintf("Card %d", answer.CommandShow), fmt.Sprintf("Card %d", answer.CommandAllocation)}, titles(got.Cards)); diff != "" {
		t.Errorf("cards shown (-want +got):\n%s", diff)
	}
	if len(conv.Read) != 3 || len(got.Cards) != 2 {
		t.Errorf("read %d cards and shows %d, want 3 and 2", len(conv.Read), len(got.Cards))
	}
}

func TestAnAnswerShowsNoCardItDoesNotName(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}), say("I read it and name nothing.")}
	got, err := f.ask("q")
	if err != nil || len(got.Cards) != 0 {
		t.Errorf("answer = %+v, %v; want no card: the model named none", got, err)
	}
}

func TestTheKindDecidesWhatThePageDraws(t *testing.T) {
	t.Parallel()
	choices, junk := []string{"Demo World ETF", "Demo Emerging Markets ETF"}, []string{"Write me a poem", "Show bonds"}
	commands := RefusalSuggestions(today(t))
	tests := []struct {
		name          string
		reply         modelrouter.Result
		wantKind      ask.Kind
		wantChoices   []string
		wantCommands  []string
		wantTextShown string
	}{
		{name: "an answer", reply: sayKind("answer", "It is 10.", nil, nil), wantKind: "answer", wantTextShown: "It is 10."},
		{name: "a clarifying answer shows its choices", reply: sayKind("clarify", "Which?", nil, choices), wantKind: "clarify", wantChoices: choices, wantTextShown: "Which?"},
		{name: "a refusal shows the box's commands", reply: sayKind("refuse", "No.", nil, nil), wantKind: "refuse", wantCommands: commands, wantTextShown: "No."},
		{name: "a refusal shows the box's commands, not the model's", reply: sayKind("refuse", "No.", junk, nil), wantKind: "refuse", wantCommands: commands, wantTextShown: "No."},
		{name: "an answer's choices and commands are not drawn", reply: sayKind("answer", "It is 10.", junk, choices), wantKind: "answer", wantTextShown: "It is 10."},
		{name: "a refusal's choices are not drawn", reply: sayKind("refuse", "No.", nil, choices), wantKind: "refuse", wantCommands: commands, wantTextShown: "No."},
		{name: "a clarifying answer's commands are not drawn", reply: sayKind("clarify", "Which?", junk, choices), wantKind: "clarify", wantChoices: choices, wantTextShown: "Which?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, tierT0, tierT2)
			f.showing(choices...)
			f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "show", ArgumentsJSON: `{"name":"etf"}`}), tt.reply}
			got, err := f.ask("q")
			if err != nil {
				t.Fatal(err)
			}
			if got.Kind != tt.wantKind || got.Text != tt.wantTextShown || !slices.Equal(got.Candidates, tt.wantChoices) || !slices.Equal(got.Suggestions, tt.wantCommands) {
				t.Errorf("answer = kind %q text %q candidates %v suggestions %v", got.Kind, got.Text, got.Candidates, got.Suggestions)
			}
		})
	}
}

func TestAReplyInARoundWithToolsThatIsAnAnswerEndsTheQuestionAtOnce(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}), say("It is 10.", "c1")}
	got, conv, err := f.askConv("q")
	if err != nil || got.Text != "It is 10." || conv.Rounds != 2 {
		t.Fatalf("answer = %+v, %v after %d calls, want the answer after two", got, err, conv.Rounds)
	}
	// Neither call was held to the schema: the model was offered the tools and wrote the answer itself.
	if diff := cmp.Diff([]bool{false, false}, f.port.answers); diff != "" {
		t.Errorf("calls that asked for the answer (-want +got):\n%s", diff)
	}
}

func TestPlainTextInARoundWithToolsIsAskedForAgainAsTheAnswer(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}),
		{Content: "Plain words.", Model: testModel()},
		say("Plain words.", "c1"),
	}
	got, conv, err := f.askConv("q")
	if err != nil || got.Text != "Plain words." || len(got.Cards) != 1 || conv.Rounds != 3 || len(conv.Rejected) != 0 {
		t.Fatalf("answer = %+v, %v after %d calls and %d invalid; want the answer after three and none invalid", got, err, conv.Rounds, len(conv.Rejected))
	}
	// The third call is the final round: no tools, the structured answer asked for.
	if diff := cmp.Diff([]int{f.toldWithoutPrices(), f.toldWithoutPrices(), 0}, f.port.offered); diff != "" {
		t.Errorf("tools offered per call (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]bool{false, false, true}, f.port.answers); diff != "" {
		t.Errorf("calls that asked for the answer (-want +got):\n%s", diff)
	}
	// It was told its plain words were not the answer, with no data in the nudge.
	if diff := cmp.Diff([]string{"system:instructions", "user:T0", "assistant:T0", "tool:T0", "assistant:T0", "user:instructions"}, roleTiers(f.port.requests[2])); diff != "" {
		t.Errorf("messages of the final round (-want +got):\n%s", diff)
	}
	if last := f.port.requests[2][5]; last.Content != finalInstruction() {
		t.Errorf("the nudge = %q, want %q", last.Content, finalInstruction())
	}
}

func TestAnInvalidFinalAnswerGetsOneRetryWithTheReason(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.a.limits = ask.Limits{ToolRounds: 1, ToolCalls: 10, OutputTokens: 800, Deadline: ask.DefaultLimits().Deadline, CallTimeout: ask.DefaultLimits().CallTimeout}
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}),
		{Content: `{"kind":"answer","text":"x","cards":["c7"],"suggestions":[],"candidates":[]}`, Model: testModel()},
		say("Mended.", "c1"),
	}
	got, conv, err := f.askConv("q")
	if err != nil || got.Text != "Mended." || conv.Rounds != 3 || len(conv.Rejected) != 1 {
		t.Fatalf("answer = %+v, %v after %d calls and %d invalid; want the mended answer after three and one invalid", got, err, conv.Rounds, len(conv.Rejected))
	}
	if diff := cmp.Diff([]bool{false, true, true}, f.port.answers); diff != "" {
		t.Errorf("calls that asked for the answer (-want +got):\n%s", diff)
	}
	retry := f.port.requests[2]
	unknownCard := ask.RetryText(formErrorOf(t, answerText("x", "c7")))
	want := []modelrouter.Message{
		{Role: modelrouter.MessageAssistant, Content: `{"kind":"answer","text":"x","cards":["c7"],"suggestions":[],"candidates":[]}`, DataTier: tierT0},
		{Role: modelrouter.MessageUser, Content: unknownCard, DataTier: tierInstructions},
	}
	// The model's own reply, then the reason in fixed words, tagged public.
	if diff := cmp.Diff(want, retry[len(retry)-2:]); diff != "" {
		t.Errorf("the last two messages of the retry (-want +got):\n%s", diff)
	}
	if !strings.Contains(unknownCard, "a card you did not read") {
		t.Errorf("the reason = %q", unknownCard)
	}
}

// TestTheAnswerSaysWhereTheModelThatWroteItWasServed checks that an answer
// carries the host of the reply it was read from, the retry's when the first
// reply was turned down.
func TestTheAnswerSaysWhereTheModelThatWroteItWasServed(t *testing.T) {
	t.Parallel()
	served := func(r modelrouter.Result, host string) modelrouter.Result {
		r.Served = modelrouter.Served{BaseURL: "https://models.example.org/v1", Hosts: []string{host}}
		return r
	}
	tests := []struct {
		name    string
		replies []modelrouter.Result
		want    string
	}{
		{"the first reply", []modelrouter.Result{served(say("Hello."), "host-a")}, "host-a"},
		{"a later reply from another host", []modelrouter.Result{served(modelrouter.Result{Content: "plain", Model: testModel()}, "host-a"), served(say("Hello."), "host-b")}, "host-b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, tierT0, tierT2)
			f.port.replies = tt.replies
			got, _, err := f.askConv("q")
			if diff := cmp.Diff(modelrouter.Served{BaseURL: "https://models.example.org/v1", Hosts: []string{tt.want}}, got.Served); err != nil || diff != "" {
				t.Errorf("served (-want +got), %v:\n%s", err, diff)
			}
		})
	}
}

func TestTwoInvalidAnswersAreAnErrorTheBoxCallsCouldNotAnswer(t *testing.T) {
	t.Parallel()
	plain := func(text string) modelrouter.Result { return modelrouter.Result{Content: text, Model: testModel()} }
	tests := []struct {
		name      string
		toolRound int
		replies   []modelrouter.Result
	}{
		{name: "plain text in the first round, then two invalid answers", toolRound: 5, replies: []modelrouter.Result{plain("words"), plain("more words"), plain("{}")}},
		{name: "an invalid answer in the final round, then another", toolRound: 1, replies: []modelrouter.Result{calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}), plain(""), plain("{")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, tierT0, tierT2)
			f.a.limits = ask.Limits{ToolRounds: tt.toolRound, ToolCalls: 10, OutputTokens: 800, Deadline: ask.DefaultLimits().Deadline, CallTimeout: ask.DefaultLimits().CallTimeout}
			f.port.replies = tt.replies
			got, conv, err := f.askConv("secret " + secretAsk)
			if err != nil {
				t.Fatal(err)
			}
			wantCouldNotAnswer(t, f, &got, conv)
		})
	}
}

func wantCouldNotAnswer(t *testing.T, f *loopFixture, got *ask.Answer, conv *Run) {
	t.Helper()
	if got.Outcome != ask.OutcomeBadForm || got.Model != "" || len(got.Cards) != 0 {
		t.Errorf("answer = %+v, want the card of a model that could not answer, with the commands", got)
	}
	if strings.Contains(got.Text, secretAsk) || strings.Contains(f.logs.String(), secretAsk) {
		t.Error("the question reached the card's text or a log")
	}
	wantTwoInvalid(t, f, conv)
}

// wantTwoInvalid checks the loop's record of two invalid answers: an error, two
// invalid replies, three calls, the last two asking for the answer.
func wantTwoInvalid(t *testing.T, f *loopFixture, conv *Run) {
	t.Helper()
	if len(conv.Rejected) != 2 || conv.Rounds != 3 {
		t.Errorf("turned down %v, %d calls; want 2 and 3", conv.Rejected, conv.Rounds)
	}
	if diff := cmp.Diff([]bool{false, true, true}, f.port.answers); diff != "" {
		t.Errorf("calls that asked for the answer (-want +got):\n%s", diff)
	}
}

func TestEveryCallThatAsksForTheAnswerOffersNoTools(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}),
		{Content: "plain", Model: testModel()},
		{Content: "still plain", Model: testModel()},
		say("ok", "c1"),
	}
	if _, err := f.ask("q"); err != nil {
		t.Fatal(err)
	}
	for i, asked := range f.port.answers {
		if asked && f.port.offered[i] != 0 {
			t.Errorf("call %d asked for the answer and offered %d tools", i+1, f.port.offered[i])
		}
	}
}

func TestTheRetryIsSpentFromTheQuestionsTokens(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.port.used = 400
	f.port.replies = []modelrouter.Result{{Content: "plain", Model: testModel()}, {Content: "plain", Model: testModel()}, {Content: "plain", Model: testModel()}}
	got, err := f.ask("q")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]int64{800, 400}, f.port.maxTokens); diff != "" {
		t.Errorf("token limit of each call (-want +got):\n%s", diff)
	}
	if got.Outcome != ask.OutcomeOutOfTokens {
		t.Errorf("answer = %+v, want the card of a model that spent its tokens before the retry", got)
	}
}

// TestAModelThatOnlyThinksRunsOutOfTokens checks a model whose hidden thinking takes the
// question's last tokens and leaves an empty reply, as a tool round's and as the retry's:
// the question ends for want of tokens, not for a bad form, and a log line says so with
// nothing of the question (GR-12).
func TestAModelThatOnlyThinksRunsOutOfTokens(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		used    int64
		replies int
		want    string
	}{
		"in its first reply": {800, 1, "outcome=out-of-tokens calls=1 output_tokens=800 output_token_limit=800 last_reply_cut_off=true"},
		"in the last retry":  {267, 3, "outcome=out-of-tokens calls=3 output_tokens=801 output_token_limit=800 last_reply_cut_off=true"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, tierT0, tierT2)
			var logged strings.Builder
			f.a.log = slog.New(slog.NewTextHandler(&logged, nil))
			f.port.used = tt.used
			f.port.replies = slices.Repeat([]modelrouter.Result{{Model: testModel(), Finish: modelrouter.FinishLength}}, tt.replies)
			got, err := f.ask("how are you?")
			if err != nil || got.Outcome != ask.OutcomeOutOfTokens {
				t.Fatalf("answer = %+v, %v, want out of tokens", got, err)
			}
			if line := logged.String(); !strings.Contains(line, tt.want) || strings.Contains(line, "how are you") {
				t.Errorf("log = %q, want %q and nothing of the question", line, tt.want)
			}
		})
	}
}

func TestSuggestionsAreCommandsTheBoxUnderstands(t *testing.T) {
	t.Parallel()
	day := today(t)
	for _, c := range answer.KnownCommands() {
		if !answer.AnswersItself(c.Example, day) {
			t.Errorf("the example %q of %q is no command", c.Example, c.Command)
		}
	}
	for _, text := range []string{"buy more bonds", "tell me a joke"} {
		if answer.AnswersItself(text, day) {
			t.Errorf("%q is a command", text)
		}
	}
	// The box offers these with a refusal itself, never the model's words.
	got := RefusalSuggestions(day)
	if diff := cmp.Diff([]string{"What needs me?", "Allocation by currency", "Performance this year", "Value on 2026-01-31"}, got); diff != "" {
		t.Errorf("a refusal's suggestions (-want +got):\n%s", diff)
	}
	for _, s := range got {
		if !answer.AnswersItself(s, day) {
			t.Errorf("the suggestion %q is no command the box understands", s)
		}
	}
	if strings.Contains(ask.SystemPrompt(day, false), "suggestions") {
		t.Error("the prompt still asks the model for suggestions")
	}
}

// A slip in a refusal's suggestions, which the box no longer asks of the model,
// neither fails the refusal nor forces another round (D-194): the commands are
// the box's own.
func TestARefusalWithAnythingInSuggestionsIsAcceptedAtOnceWithTheBoxsCommands(t *testing.T) {
	t.Parallel()
	for name, content := range map[string]string{
		"commands the box does not know": answerJSON("refuse", "I can't sell.", nil, []string{"Write me a poem"}, nil),
		"too many":                       answerJSON("refuse", "I can't sell.", nil, slices.Repeat([]string{"What needs me?"}, 30), nil),
		"the wrong type":                 `{"kind":"refuse","text":"I can't sell.","cards":[],"suggestions":"What needs me?","candidates":[]}`,
		"none":                           `{"kind":"refuse","text":"I can't sell.","cards":[],"candidates":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, tierT0, tierT2)
			f.port.replies = []modelrouter.Result{{Content: content, Model: testModel()}}
			got, conv, err := f.askConv("Sell all my DTEC and buy bonds")
			if err != nil || got.Kind != ask.KindRefuse || conv.Rounds != 1 || len(conv.Rejected) != 0 {
				t.Fatalf("answer = %+v, %v after %d calls and %d invalid; want the refusal at once", got, err, conv.Rounds, len(conv.Rejected))
			}
			if diff := cmp.Diff(RefusalSuggestions(today(t)), got.Suggestions); diff != "" {
				t.Errorf("suggestions (-want +got):\n%s", diff)
			}
		})
	}
}

// A clarifying answer offers names from the cards the model read: one no card
// holds is dropped, and an answer left with none is no answer, so the model is
// asked once more.
func TestAClarifyingAnswerKeepsOnlyTheNamesACardHolds(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, tierT0, tierT2)
	f.showing("Demo World ETF", "Demo Emerging Markets ETF")
	f.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "show", ArgumentsJSON: `{"name":"etf"}`}),
		sayKind("clarify", "Which?", nil, []string{"demo world etf", "Made Up Fund"}),
	}
	got, conv, err := f.askConv("etf")
	if err != nil || got.Kind != ask.KindClarify || len(conv.Rejected) != 0 {
		t.Fatalf("answer = %+v, %v with %d invalid; want the clarifying answer", got, err, len(conv.Rejected))
	}
	if diff := cmp.Diff([]string{"demo world etf"}, got.Candidates); diff != "" {
		t.Errorf("candidates (-want +got):\n%s", diff)
	}

	g := newLoopFixture(t, tierT0, tierT2)
	g.showing("Demo World ETF")
	g.port.replies = []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "show", ArgumentsJSON: `{"name":"etf"}`}),
		sayKind("clarify", "Which?", nil, []string{"Made Up Fund"}),
		sayKind("clarify", "Which?", nil, []string{"Demo World ETF"}),
	}
	got, conv, err = g.askConv("etf")
	if err != nil || conv.Rounds != 3 || !slices.Equal(got.Candidates, []string{"Demo World ETF"}) {
		t.Fatalf("answer = %+v, %v after %d calls; want a third call, then the name the card holds", got, err, conv.Rounds)
	}
	if again := g.port.requests[len(g.port.requests)-1]; again[len(again)-1].Content != finalInstruction() {
		t.Errorf("the model was told %q, want the final round's instruction %q", again[len(again)-1].Content, finalInstruction())
	}
}
