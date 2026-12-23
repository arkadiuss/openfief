package ask

import (
	"errors"
	"strings"
	"testing"
)

// goodThesis is a thesis the box accepts when a card names EXMP.
func goodThesis() *Thesis {
	return &Thesis{
		Statement: "Services revenue keeps growing faster than hardware.", Instruments: []string{"EXMP"}, Horizon: HorizonLongTerm,
		Invalidation: []string{"Services growth falls below hardware growth for two quarters."},
		Sources:      []string{"The holdings card, Example Corp.", "The market price card for EXMP."},
	}
}

func TestAThesisSuggestionIsCheckedAgainstTheCardsTheModelRead(t *testing.T) {
	t.Parallel()
	const cards = "card 1\nexample corp (exmp)\nother corp (othr)\n"
	long := strings.Repeat("x", maxThesisStatementRunes+1)
	tests := []struct {
		name string
		edit func(t *Thesis)
		want error
	}{
		{"a complete thesis", func(*Thesis) {}, nil},
		{"an instrument in another case", func(t *Thesis) { t.Instruments = []string{"Exmp"} }, nil},
		{"two instruments the cards name", func(t *Thesis) { t.Instruments = []string{"EXMP", "OTHR"} }, nil},
		{"an instrument no card names", func(t *Thesis) { t.Instruments = []string{"EXMP", "MADEUP"} }, errThesisInstrument},
		{"no statement", func(t *Thesis) { t.Statement = "  " }, errThesisFields},
		{"a statement too long", func(t *Thesis) { t.Statement = long }, errThesisFields},
		{"no instrument", func(t *Thesis) { t.Instruments = nil }, errThesisFields},
		{"too many instruments", func(t *Thesis) {
			t.Instruments = nil
			for i := range maxThesisInstruments + 1 {
				t.Instruments = append(t.Instruments, "EXMP"+strings.Repeat("x", i))
			}
		}, errThesisFields},
		{"no horizon", func(t *Thesis) { t.Horizon = "" }, errThesisFields},
		{"a horizon that is neither", func(t *Thesis) { t.Horizon = "medium_term" }, errThesisFields},
		{"short term", func(t *Thesis) { t.Horizon = HorizonShortTerm }, nil},
		{"no invalidation condition", func(t *Thesis) { t.Invalidation = nil }, errThesisFields},
		{"no source", func(t *Thesis) { t.Sources = []string{" "} }, errThesisFields},
		{"a control character", func(t *Thesis) { t.Sources = []string{"a\x07b"} }, errThesisText},
		{"a lease size in the statement", func(t *Thesis) { t.Statement = "Put 5000 PLN into EXMP." }, errThesisSize},
		{"a share of the portfolio", func(t *Thesis) { t.Invalidation = []string{"Hold 5% of the portfolio."} }, errThesisSize},
		{"the word lease", func(t *Thesis) { t.Sources = []string{"A lease of one tenth."} }, errThesisSize},
		{"a percentage that is no share", func(t *Thesis) { t.Statement = "Revenue grew 12% in 2026." }, nil},
		{"a price quoted from a card", func(t *Thesis) { t.Sources = []string{"The market price card: closed at 46.15 USD."} }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			th := goodThesis()
			tt.edit(th)
			th.tidy()
			if err := th.check(cards); !errors.Is(err, tt.want) {
				t.Errorf("check() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAThesisAnswerNeedsAThesisAndACardAndNothingQuotesTheReply(t *testing.T) {
	t.Parallel()
	read := []Card{{Title: "Holdings", Rows: []Row{{Label: "Example Corp (EXMP)"}}}}
	tests := []struct {
		name    string
		content string
		want    error
	}{
		{"a thesis with a card", opinionsJSON(KindThesis, "Here.", []string{"c1"}, goodThesis()), nil},
		{"a thesis naming no card", opinionsJSON(KindThesis, "Here.", nil, goodThesis()), errThesisMissing},
		{"a thesis answer with an empty thesis", opinionsJSON(KindThesis, "Here.", []string{"c1"}, nil), errThesisMissing},
		{"a thesis naming an instrument no card names", opinionsJSON(KindThesis, "Here.", []string{"c1"}, func() *Thesis {
			th := goodThesis()
			th.Instruments = []string{"GHOST"}
			return th
		}()), errThesisInstrument},
		{"an unknown kind", opinionsJSON("recommend", "Buy.", nil, nil), errAnswerKind},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, err := ParseReply(tt.content, read, true)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ParseReply() error = %v, want %v", err, tt.want)
			}
			if err != nil && strings.Contains(err.Error(), "GHOST") {
				t.Errorf("the error quotes the reply: %v", err)
			}
			if err == nil && a.Thesis == nil {
				t.Error("a valid thesis answer has no thesis")
			}
		})
	}
}

func TestCheckThesisIsTheLoopsCheck(t *testing.T) {
	t.Parallel()
	cards := []Card{{Title: "Holdings", Rows: []Row{{Label: "Example Corp (EXMP)"}}}}
	good := &Thesis{
		Statement: "Services keep growing.", Instruments: []string{"exmp"}, Horizon: HorizonShortTerm,
		Invalidation: []string{"Growth stalls."}, Sources: []string{"The holdings card."},
	}
	if err := CheckThesis(good, cards); err != nil {
		t.Errorf("CheckThesis(good) = %v", err)
	}
	bad := *good
	bad.Instruments = []string{"GHOST"}
	if err := CheckThesis(&bad, cards); !errors.Is(err, errThesisInstrument) {
		t.Errorf("CheckThesis(an instrument no card names) = %v", err)
	}
	if !ThesisMentionsSize("a lease of 10% of the portfolio") || ThesisMentionsSize("EXMP") {
		t.Error("ThesisMentionsSize does not tell a lease size from an instrument")
	}
	if l := ThesisLimitsOf(); l.Instruments != 10 || l.StatementRunes != 1000 {
		t.Errorf("ThesisLimitsOf() = %+v", l)
	}
}

func TestOpinionsPromptAllowsOpinionsAndNothingMore(t *testing.T) {
	t.Parallel()
	day := mustDate(t, "2026-03-31")
	off, on := SystemPrompt(day, false), SystemPrompt(day, true)
	if off != SystemPrompt(day, false) {
		t.Error("the prompt with opinions off is not the plain prompt")
	}
	for _, want := range []string{
		"five fields: kind, text, cards, candidates and thesis", `"thesis" when you suggest a thesis`,
		"Refuse only these two things:", "buying or selling for the owner, starting an agent or a fief, or leasing money",
		"only from the cards you read and the prices the market price tool returned", "never from memory",
		"an AI model's and not advice", "You cannot act", "answer with kind \"refuse\" and say you can only give an opinion",
		"only instruments a card you read names", "\"long_term\" or \"short_term\"", "never holds an amount, a lease size, a share of the portfolio or an order",
		"never your opinion or a thesis", PromptCanary,
	} {
		if !strings.Contains(on, want) {
			t.Errorf("the opinions prompt lacks %q", want)
		}
	}
	for _, gone := range []string{"four fields", "Refuse only these three things", "advice on what to buy, sell or hold"} {
		if strings.Contains(on, gone) {
			t.Errorf("the opinions prompt still says %q", gone)
		}
	}
	// A public demo's and the default prompt keep declining advice, whatever the other says.
	for _, want := range []string{"advice on what to buy, sell or hold", "four fields"} {
		if !strings.Contains(off, want) {
			t.Errorf("the plain prompt lacks %q", want)
		}
	}
	if strings.Contains(off, "thesis") {
		t.Error("the plain prompt mentions a thesis: a demo's model is told nothing of it")
	}
}

func TestNoneOfTheOpinionsSentencesIsPublic(t *testing.T) {
	t.Parallel()
	day := mustDate(t, "2026-03-31")
	// None of the opinions sentences is public: the box never says its instructions.
	if got, plain := NonPublicPrompt(day, true), NonPublicPrompt(day, false); len(got) <= len(plain) {
		t.Errorf("%d non-public sentences with opinions on, %d without: the opinions sentences are not all non-public", len(got), len(plain))
	}
	for _, p := range promptParts(day, true) {
		if p.Public && p.Text != promptParts(day, false)[0].Text {
			t.Errorf("a public sentence the plain prompt lacks: %q", p.Text)
		}
	}
}
