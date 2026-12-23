package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// opinionsFixture is a loop over a route that may receive T0, T1 and T2, whose
// cards name EXMP and OTHR, with opinions in state.
func opinionsFixture(t *testing.T, state modelrouter.OpinionsStatus) *loopFixture {
	t.Helper()
	f := newLoopFixture(t, tierT0, tierT1, tierT2)
	f.showing("Example Corp (EXMP)", "Other Corp (OTHR)")
	f.port.opinionsAre = state
	return f
}

// readThenSay is a script: the model reads a card, then answers with content.
func readThenSay(content string) []modelrouter.Result {
	return []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}),
		{Content: content, Model: testModel()},
	}
}

// thesisReplies is a script: the model reads a card, answers in plain text, so the box
// asks for the structured answer, and then suggests a thesis.
func thesisReplies() []modelrouter.Result {
	return []modelrouter.Result{
		calling(modelrouter.ToolCall{ID: "1", Name: "value", ArgumentsJSON: `{}`}),
		{Content: "Example Corp looks interesting.", Model: testModel()},
		{Content: opinionsJSON(ask.KindThesis, "A thesis from your holdings.", []string{"c1"}, goodThesis()), Model: testModel()},
	}
}

func TestWithOpinionsOnTheModelSuggestsAThesisTheBoxShowsAsACard(t *testing.T) {
	t.Parallel()
	f := opinionsFixture(t, modelrouter.OpinionsOn)
	f.port.replies = thesisReplies()
	got, err := f.ask("suggest a thesis on EXMP")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != ask.KindThesis || got.Opinions != ask.OpinionsOn || got.Thesis == nil {
		t.Fatalf("card = kind %q, opinions %v, thesis %v; want a thesis answer given with opinions on", got.Kind, got.Opinions, got.Thesis)
	}
	if diff := cmp.Diff(goodThesis(), got.Thesis); diff != "" {
		t.Errorf("the thesis card (-want +got):\n%s", diff)
	}
	if len(got.Cards) != 1 {
		t.Errorf("the answer shows %d cards, want the one it names", len(got.Cards))
	}
}

// onlySchema fails t if a call asked for a schema other than want.
func onlySchema(t *testing.T, schemas []string, want string) {
	t.Helper()
	for i, schema := range schemas {
		if schema != "" && schema != want {
			t.Errorf("call %d asked for a schema other than the expected one", i)
		}
	}
}

func TestWithOpinionsOnTheModelGetsTheOpinionsPromptAndSchemaAndT1IsChecked(t *testing.T) {
	t.Parallel()
	f := opinionsFixture(t, modelrouter.OpinionsOn)
	f.port.replies = thesisReplies()
	if _, err := f.ask("suggest a thesis on EXMP"); err != nil {
		t.Fatal(err)
	}
	system := f.port.requests[0][0]
	if system.Role != modelrouter.MessageSystem || system.DataTier != tierInstructions || system.Content != ask.SystemPrompt(today(t), true) {
		t.Errorf("the first message = %+v, want the opinions prompt, which names no data", system)
	}
	onlySchema(t, f.port.schemas, ask.Schema(true))
	if !slices.Contains(f.port.schemas, ask.Schema(true)) {
		t.Errorf("no call asked for the opinions schema: %v", f.port.schemas)
	}
	// The thesis is T1 data in the conversation's tiers: the route is checked for it with the question and the card.
	for _, tiers := range f.port.permitted {
		if !slices.Contains(tiers, tierT1) {
			t.Errorf("a card was checked for tiers %v, want T1 among them in an opinions question", tiers)
		}
	}
}

func TestWithOpinionsOffTheModelKeepsTheR7PromptAndSchema(t *testing.T) {
	t.Parallel()
	f := opinionsFixture(t, modelrouter.OpinionsOff)
	f.port.replies = readThenSay(answerJSON(ask.KindRefuse, "I can't recommend what to buy.", nil, nil, nil))
	got, err := f.ask("should I buy EXMP?")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != ask.KindRefuse || got.Opinions != ask.OpinionsOff || got.Thesis != nil {
		t.Errorf("card = %+v, want the plain refusal of R-7 with opinions off", got)
	}
	if first := f.port.requests[0][0].Content; first != ask.SystemPrompt(today(t), false) || !strings.Contains(first, "advice on what to buy, sell or hold") {
		t.Errorf("the prompt is not the one that declines advice")
	}
	onlySchema(t, f.port.schemas, ask.Schema(false))
}

func TestAThesisAnswerIsNoAnswerWithOpinionsOff(t *testing.T) {
	t.Parallel()
	// It is retried, then the box says the model did not reply in its form.
	f := opinionsFixture(t, modelrouter.OpinionsOff)
	f.port.replies = slices.Repeat(readThenSay(opinionsJSON(ask.KindThesis, "t", []string{"c1"}, goodThesis()))[1:], 3)
	got, err := f.ask("suggest a thesis on EXMP")
	if err != nil {
		t.Fatal(err)
	}
	if got.Thesis != nil || got.Kind == ask.KindThesis || got.Outcome != ask.OutcomeBadForm {
		t.Errorf("a thesis with opinions off became %+v, want the box's own failure card", got)
	}
}

func TestAThesisMemberOnAPlainAnswerIsIgnoredWithOpinionsOffAndDroppedWithThemOn(t *testing.T) {
	t.Parallel()
	for _, state := range []modelrouter.OpinionsStatus{modelrouter.OpinionsOff, modelrouter.OpinionsOn} {
		f := opinionsFixture(t, state)
		f.port.replies = readThenSay(opinionsJSON(ask.KindAnswer, "You hold Example Corp.", []string{"c1"}, goodThesis()))
		got, err := f.ask("what do I hold?")
		if err != nil {
			t.Fatal(err)
		}
		if got.Kind != ask.KindAnswer || got.Thesis != nil {
			t.Errorf("state %v: card = kind %q thesis %v, want a plain answer with no thesis shown", state, got.Kind, got.Thesis)
		}
	}
}

func TestARouteThatKeepsOpinionsOffIsSaidToBe(t *testing.T) {
	t.Parallel()
	f := opinionsFixture(t, modelrouter.OpinionsRouteIneligible)
	f.port.replies = readThenSay(answerJSON(ask.KindRefuse, "I can't say whether to buy.", nil, nil, nil))
	got, err := f.ask("should I buy EXMP?")
	if err != nil {
		t.Fatal(err)
	}
	if got.Opinions != ask.OpinionsIneligible {
		t.Errorf("opinions = %q, want ineligible, so that the page can say why", got.Opinions)
	}
	if first := f.port.requests[0][0].Content; first != ask.SystemPrompt(today(t), false) {
		t.Error("an ineligible route's model got a prompt that allows opinions")
	}
}

func TestOpinionsThatCannotBeCheckedAreOff(t *testing.T) {
	t.Parallel()
	f := opinionsFixture(t, modelrouter.OpinionsOn)
	f.port.opinionsErr = errSecret
	f.port.replies = readThenSay(answerJSON(ask.KindRefuse, "I can't recommend.", nil, nil, nil))
	got, err := f.ask("should I buy EXMP?")
	if err != nil {
		t.Fatal(err)
	}
	if got.Opinions != ask.OpinionsOff || f.port.requests[0][0].Content != ask.SystemPrompt(today(t), false) {
		t.Error("opinions were given on a guess: the box never gives one without the router's word")
	}
}
