package ui

import (
	"strings"
	"testing"

	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

func TestAThesisInTheHistoryIsSummarisedForTheNextQuestion(t *testing.T) {
	t.Parallel()
	card := answerCard{Question: "suggest a thesis", Model: "p/m", Kind: answerKindThesis, Text: "Here is one.", Thesis: cardOfThesis(&modelsv1.AskThesis{
		Statement: "Services revenue keeps growing faster than hardware.", Instruments: []string{"EXMP"}, Horizon: thesisv1.Horizon_HORIZON_LONG_TERM,
		Invalidation: []string{"Services growth falls below hardware growth for two quarters."}, Sources: []string{"The market price card for EXMP."},
	})}
	turn, ok := turnOf(&card)
	if !ok {
		t.Fatal("a thesis answer adds no turn")
	}
	for _, want := range []string{"Here is one.", "Suggested thesis (Long-term)", "EXMP", "Wrong if", "market price card for EXMP"} {
		if !strings.Contains(turn.Answer, want) {
			t.Errorf("the turn's answer lacks %q: %q", want, turn.Answer)
		}
	}
}

func TestEveryModelAnswerSaysItIsNotAdviceAndOpinionsSaySMore(t *testing.T) {
	t.Parallel()
	if got := AskNote(false); got != "Not investment advice." {
		t.Errorf("AskNote(false) = %q", got)
	}
	got := AskNote(true)
	for _, want := range []string{"Not investment advice. ", "AI model's opinion", "never acts"} {
		if !strings.Contains(got, want) {
			t.Errorf("AskNote(true) = %q, lacks %q", got, want)
		}
	}
	if !strings.Contains(opinionsIneligibleNote, "Allow one on the Models page.") {
		t.Error("the ineligible note does not say what to do")
	}
	if !strings.Contains(thesisCardNote, "not investment advice") || !strings.Contains(thesisCardNote, "no lease size") {
		t.Error("the thesis card's note does not say it is not advice and holds no lease size")
	}
}
