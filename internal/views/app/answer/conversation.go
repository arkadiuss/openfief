package answer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The Ask box holds a conversation (D-224). It lives only in the browser tab,
// which sends the earlier turns with each question; the page and the core cap
// what arrives by the same rules here, and keep and log none of it (D-203,
// GR-12). The turns are the browser's word, so they are untrusted: the core
// shows them to the model as a transcript the browser sent, never as the
// model's own turns or a tool's result.
const (
	// MaxQuestionRunes caps a question sent to the model, and an earlier turn's.
	MaxQuestionRunes = 300
	// maxTurns is how many earlier turns a question carries; the oldest are
	// dropped first.
	maxTurns = 6
	// maxTurnsRunes is the characters all the earlier turns hold together
	// (questions, answers and card summaries); the oldest turns are dropped
	// first until they fit.
	maxTurnsRunes = 4000
	// maxTurnAnswerRunes caps one earlier answer's text.
	maxTurnAnswerRunes = 800
	// maxTurnCards and maxTurnCardRunes cap the compact summaries of the cards
	// an earlier answer showed.
	maxTurnCards     = 4
	maxTurnCardRunes = 240
)

// Turn is one earlier turn of the conversation as the browser sends it: the
// question, the answer's text and the compact summaries of the cards it showed.
type Turn struct {
	Question string   `json:"q"`
	Answer   string   `json:"a"`
	Cards    []string `json:"c,omitempty"`
}

// runes is the characters the turn holds toward maxTurnsRunes.
func (t *Turn) runes() int {
	n := utf8.RuneCountInString(t.Question) + utf8.RuneCountInString(t.Answer)
	for _, c := range t.Cards {
		n += utf8.RuneCountInString(c)
	}
	return n
}

// tidy returns s as one line of at most limit characters: invalid UTF-8,
// control and format characters (a line break among them) and runs of spaces
// become one space, and a longer text ends in an ellipsis. A line cannot
// imitate the start of another message or close the transcript the model is
// shown.
func tidy(s string, limit int) string {
	s = strings.ToValidUTF8(s, " ")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > limit {
		s = strings.TrimSpace(string([]rune(s)[:limit-1])) + "…"
	}
	return s
}

// CapTurns returns turns as the model may be shown them, whatever the
// browser sent: each field tidied and shortened, empty turns and cards dropped,
// at most maxTurns turns kept, the most recent, and then the oldest
// dropped until the characters fit maxTurnsRunes. It is idempotent, so a
// caller can apply it again to what it was handed.
func CapTurns(turns []Turn) []Turn {
	var out []Turn
	for i := range turns {
		if t := capTurn(&turns[i]); t.Question != "" || t.Answer != "" {
			out = append(out, t)
		}
	}
	if len(out) > maxTurns {
		out = out[len(out)-maxTurns:]
	}
	total := 0
	for i := range out {
		total += out[i].runes()
	}
	for len(out) > 0 && total > maxTurnsRunes {
		total -= out[0].runes()
		out = out[1:]
	}
	return out
}

// capTurn returns t with each field tidied and shortened to its cap, and the
// cards that are empty or past the fourth dropped.
func capTurn(t *Turn) Turn {
	out := Turn{Question: tidy(t.Question, MaxQuestionRunes), Answer: tidy(t.Answer, maxTurnAnswerRunes)}
	for _, c := range t.Cards {
		if c = tidy(c, maxTurnCardRunes); c != "" && len(out.Cards) < maxTurnCards {
			out.Cards = append(out.Cards, c)
		}
	}
	return out
}

// AnswersItself reports whether the box answers question on today without its
// model (D-203): it is one of the fixed commands, or it is empty or longer than
// a model is asked, so it gets the commands the box understands. A harness that
// grades the model leaves such a question out, since in production it never
// reaches it.
func AnswersItself(question string, today kernel.Date) bool {
	if _, isCommand := Parse(question, today); isCommand {
		return true
	}
	return !FitsModel(question)
}

// FitsModel reports whether question says something and is no longer than a
// model is asked.
func FitsModel(question string) bool {
	q := NormalizeQuestion(question)
	return q != "" && utf8.RuneCountInString(q) <= MaxQuestionRunes
}
