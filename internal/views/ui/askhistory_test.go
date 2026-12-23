package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

func TestParseHistory(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		raw  string
		want []answer.Turn
	}{
		{name: "none", raw: "", want: nil},
		{name: "blank", raw: "  ", want: nil},
		{name: "one turn", raw: `[{"q":"How much?","a":"A lot.","c":["Value; 1 PLN"]}]`, want: []answer.Turn{{Question: "How much?", Answer: "A lot.", Cards: []string{"Value; 1 PLN"}}}},
		{name: "not JSON is dropped whole", raw: `not json`, want: nil},
		{name: "not an array is dropped whole", raw: `{"q":"x","a":"y"}`, want: nil},
		{name: "trailing text is dropped whole", raw: `[{"q":"x","a":"y"}] [{"q":"z"}]`, want: nil},
		{name: "wrong types are dropped whole", raw: `[{"q":5,"a":["y"]}]`, want: nil},
		{name: "more than a body may hold is dropped", raw: `[{"q":"` + strings.Repeat("x", maxAskBody) + `"}]`, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, parseHistory(tt.raw)); diff != "" {
				t.Errorf("parseHistory (-want +got):\n%s", diff)
			}
		})
	}
	t.Run("a long list is capped", func(t *testing.T) {
		t.Parallel()
		turns := make([]answer.Turn, 0, 40)
		for range 40 {
			turns = append(turns, answer.Turn{Question: "q", Answer: "a"})
		}
		raw, err := json.Marshal(turns)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(parseHistory(string(raw))); got != 6 {
			t.Errorf("parseHistory kept %d turns, want %d", got, 6)
		}
	})
}

func TestTurnOfKeepsAnAnswerAsCompactSummariesNeverHTML(t *testing.T) {
	t.Parallel()
	rows := []answerRow{
		{Label: "PLN", Detail: "cash", Figure: "10,00 PLN", Href: "/holdings?x=1"},
		{Label: "USD", Figure: "5,00 USD"},
	}
	t.Run("a command's card", func(t *testing.T) {
		t.Parallel()
		got, ok := turnOf(&answerCard{Question: "allocation by currency", Title: "By currency", Text: "Gross.", Rows: rows, Link: &answerLink{Href: "/h", Text: "Open"}})
		want := answer.Turn{Question: "allocation by currency", Answer: "By currency. Gross.", Cards: []string{"By currency; Gross.; PLN cash 10,00 PLN; USD 5,00 USD"}}
		if !ok || cmp.Diff(want, got) != "" {
			t.Errorf("turnOf = %+v, %v, want %+v", got, ok, want)
		}
	})
	t.Run("a model's answer keeps the cards it showed", func(t *testing.T) {
		t.Parallel()
		got, ok := turnOf(&answerCard{Question: "how am I doing?", Model: "p/m", Text: "Mostly PLN.", Used: []answerCard{{Title: "Value", Text: "t", Rows: rows[:1]}}})
		want := answer.Turn{Question: "how am I doing?", Answer: "Mostly PLN.", Cards: []string{"Value; t; PLN cash 10,00 PLN"}}
		if !ok || cmp.Diff(want, got) != "" {
			t.Errorf("turnOf = %+v, %v, want %+v", got, ok, want)
		}
	})
	for name, card := range map[string]answerCard{
		"a model that did not answer":      {Question: "q", Title: "The model didn't answer", Source: "The model gave no answer"},
		"a check that is still needed":     {Question: "q", Text: "x", CheckNeeded: true},
		"commands listed for a non-answer": {Question: "q", Text: "I don't know", Help: []askHelp{{Command: "show", Example: "show x"}}},
	} {
		if _, ok := turnOf(&card); ok {
			t.Errorf("%s adds a turn, want none", name)
		}
		if got := turnData(&card); got != "" {
			t.Errorf("%s has turn data %q, want none", name, got)
		}
	}
}
