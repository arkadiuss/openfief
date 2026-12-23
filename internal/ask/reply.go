package ask

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The Ask box's model ends a question with a structured answer: a JSON object
// that says what kind of answer it is, what the person reads, which of the cards
// it read the answer rests on and, when a name could be more than one thing, the
// names to choose from. The commands a refusal offers instead are the box's own,
// never the model's (D-194). The page draws from these fields and from nothing
// else the model wrote, so what it shows is what was checked.

// Kind is the kind of a structured answer.
type Kind string

// The kinds of an answer.
const (
	// KindAnswer answers from the cards the model read.
	KindAnswer Kind = "answer"
	// KindClarify asks which of several things a name means.
	KindClarify Kind = "clarify"
	// KindRefuse declines: a change, advice, or a question outside the
	// portfolio.
	KindRefuse Kind = "refuse"
	// KindThesis suggests a thesis, a kind of answer only with opinions on
	// (D-225, D-229).
	KindThesis Kind = "thesis"
)

// The most a structured answer may hold, so a reply that rambles fails instead
// of filling the page.
const (
	maxAnswerCandidates = 8
	maxCandidateRunes   = 120
	maxAnswerCards      = 10
)

// answerSchemaJSON is the JSON Schema of the structured answer, the one
// definition: strict structured output sends it as the response format, and JSON
// mode shows the shape in the prompt and the reply is checked against it. It has
// no suggestions: the box attaches its own commands to a refusal (D-194).
const answerSchemaJSON = `{"type":"object","properties":{` +
	`"kind":{"type":"string","enum":["answer","clarify","refuse"]},` +
	`"text":{"type":"string"},` +
	`"cards":{"type":"array","items":{"type":"string"}},` +
	`"candidates":{"type":"array","items":{"type":"string"}}},` +
	`"required":["kind","text","cards","candidates"],"additionalProperties":false}`

// Schema returns the JSON Schema of the structured answer, with opinions on or
// off.
func Schema(opinions bool) string {
	if opinions {
		return opinionsSchemaJSON
	}
	return answerSchemaJSON
}

// Reply is the model's final answer as it writes it.
type Reply struct {
	Kind Kind `json:"kind"`
	// Text is what the person reads.
	Text string `json:"text"`
	// Cards are the ids of the cards the model read that the answer rests on.
	Cards []string `json:"cards"`
	// Candidates are the names a clarifying answer asks the person to choose
	// from.
	Candidates []string `json:"candidates"`
	// Thesis is the thesis a "thesis" answer suggests, and nothing for any other
	// kind. It is read only with opinions on (D-225): without them the member is
	// ignored, like "suggestions", and never shown.
	Thesis *Thesis `json:"thesis,omitempty"`
}

// Why a reply is not a structured answer. None quotes the reply: it is the
// person's data (GR-12), and the reason goes back to the model.
var (
	errAnswerNotJSON     = errors.New("it is not one JSON object with the four fields")
	errAnswerKind        = errors.New("kind is none of answer, clarify and refuse")
	errAnswerNoText      = errors.New("text is empty")
	errAnswerUnknownCard = errors.New("cards names a card you did not read")
	errAnswerNoChoices   = errors.New("a clarifying answer lists the names to choose from in candidates")
	errAnswerTooMany     = errors.New("a list holds more than the box shows")
)

// ParseReply reads content as the structured answer of a question whose tools
// made the cards read, with opinions on or off (D-225), and vets what it names
// against them: the kind is one it may be, the text says something, every card
// named is one read in this question, a clarifying answer's candidates are names
// a card holds, a thesis is one the box accepts (Thesis.check), and no list is
// longer than the page shows. A reply that breaks one is not an answer, and the
// error says which rule and quotes nothing of it (GR-12).
//
// A "suggestions" member, whatever it holds, is ignored: the box offers the
// commands itself (D-194), so a slip in it never fails a correct reply. So is a
// thesis member with opinions off.
func ParseReply(content string, read []Card, opinions bool) (Reply, error) {
	a, err := decodeReply(content, opinions)
	if err != nil {
		return Reply{}, err
	}
	if err := a.check(len(read), opinions); err != nil {
		return Reply{}, err
	}
	if opinions {
		if err := a.checkThesis(read); err != nil {
			return Reply{}, err
		}
	}
	if a.Kind == KindClarify {
		a.Candidates = readNames(a.Candidates, read)
		if len(a.Candidates) == 0 {
			return Reply{}, errAnswerNoChoices
		}
	}
	return a, nil
}

// decodeReply reads content as the JSON object of a reply. With opinions on it
// may have a thesis member, which is read; off, a thesis member is dropped
// before anything is read.
func decodeReply(content string, opinions bool) (Reply, error) {
	var members map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(content)))
	if err := dec.Decode(&members); err != nil || dec.More() {
		return Reply{}, errAnswerNotJSON
	}
	delete(members, answerSuggestionsMember)
	if !opinions {
		delete(members, answerThesisMember)
	}
	raw, err := json.Marshal(members)
	if err != nil {
		return Reply{}, errAnswerNotJSON
	}
	var a Reply
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&a); err != nil {
		return Reply{}, errAnswerNotJSON
	}
	a.Text = strings.TrimSpace(a.Text)
	return a, nil
}

// answerSuggestionsMember is the member older replies still write: the commands
// of a refusal, which the box now chooses (D-194) and the parser ignores.
const answerSuggestionsMember = "suggestions"

// answerThesisMember is the member that holds a thesis suggestion, which only
// an answer with opinions on has.
const answerThesisMember = "thesis"

// check returns why a is not a valid answer, or nil.
func (a *Reply) check(cards int, opinions bool) error {
	switch {
	case a.Kind == KindAnswer, a.Kind == KindClarify, a.Kind == KindRefuse:
	case a.Kind == KindThesis && opinions:
	default:
		return errAnswerKind
	}
	switch {
	case a.Text == "":
		return errAnswerNoText
	case len(a.Cards) > maxAnswerCards || len(a.Candidates) > maxAnswerCandidates:
		return errAnswerTooMany
	}
	return a.checkReferences(cards)
}

// checkReferences returns why what a points to is not valid, or nil: the cards
// it names are among the cards read, and its candidates are names, at least one
// for a clarifying answer.
func (a *Reply) checkReferences(cards int) error {
	switch {
	case slices.ContainsFunc(a.Cards, func(id string) bool { return !cardRead(id, cards) }):
		return errAnswerUnknownCard
	case slices.ContainsFunc(a.Candidates, notAName), a.Kind == KindClarify && len(a.Candidates) == 0:
		return errAnswerNoChoices
	}
	return nil
}

// notAName reports whether a candidate is empty or too long to be a name.
func notAName(c string) bool {
	return strings.TrimSpace(c) == "" || utf8.RuneCountInString(c) > maxCandidateRunes
}

// cardRead reports whether id names one of the first n cards of the question.
func cardRead(id string, n int) bool {
	number, ok := CardNumber(id)
	return ok && number <= n
}

// CardNumber returns the number a card id names, ok false for an id that is not
// c1, c2 and so on.
func CardNumber(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, "c")
	if !ok || rest == "" || rest[0] == '0' || len(rest) > 3 {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	return n, err == nil && n > 0
}

// RetryText is what the person's model is told when its reply is not an answer:
// the fixed reason and what to send, nothing of the reply. It fixes the form,
// not the content (D-205, D-217): the retry keeps the reply's meaning.
func RetryText(err error) string {
	return "Your reply was not accepted: " + err.Error() +
		". Fix only its form: reply again with only the JSON object, without changing its meaning or adding anything."
}

// finalText is what the model is told when it answered in plain text, or in a
// reply that was no valid answer, while the box wants the structured answer. It
// asks for the same reply in the schema's form and nothing new (D-205, D-217): a
// model told to "reply now" had turned a correct refusal into a greeting.
const finalText = "Put your previous reply into this schema without changing its meaning or adding anything."

// finalAnswerText is what the model is told when its last reply was empty (it
// only called tools, or stopped after a tool's result without a word): there is
// no reply to restate, and asking for one made models refuse. It asks for the
// answer itself, in the schema, from the cards read.
const finalAnswerText = "Answer the user's question in this schema, using only the cards above."

// FinalInstruction is what the final round tells the model after its reply that
// was not an answer: to put the reply into the schema as it is, or, when the
// reply was blank, to answer from the cards.
func FinalInstruction(reply string) string {
	if strings.TrimSpace(reply) == "" {
		return finalAnswerText
	}
	return finalText
}

// readNames returns the candidates that a card the model read names, in their
// order: a candidate is a name the person can choose, so one no card holds, which
// the model made up, is dropped (a clarifying answer left with none is no
// answer). A name matches without regard to case, in a card's title, text, or any
// of its rows' labels and details.
func readNames(candidates []string, cards []Card) []string {
	text := cardsText(cards, false)
	var out []string
	for _, name := range candidates {
		if n := strings.ToLower(strings.TrimSpace(name)); n != "" && strings.Contains(text, n) {
			out = append(out, name)
		}
	}
	return out
}
