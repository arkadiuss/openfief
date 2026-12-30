// Package ask is the Ask box's conversation with its model (D-203, D-231): the
// fixed instructions of its role, the form of the model's answer and the checks
// it must pass, a thesis suggestion's rules (D-229), the limits of one question
// (D-208), and how a question ended. It is pure: the loop that talks to the
// model router and runs the tools is internal/ask/app.
//
// The core runs the whole conversation, so nothing outside it says what the
// model is told, what a tool returned or which data tier a piece of data has.
// The Ask box bench (tools/askbench) drives the same packages, so what it
// measures is what ships.
package ask

import (
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// D-208's limits of one question.
const (
	defaultToolRounds   = 5
	defaultToolCalls    = 10
	defaultOutputTokens = 800
	defaultDeadline     = 2 * time.Minute
	defaultCallTimeout  = 45 * time.Second
)

// The most an installation may let one question take: well above D-208's
// numbers, and below what would let a question run a tool loop without end. The
// tokens leave room for a model that thinks before it answers, since its
// thinking counts as output.
const (
	maxToolRounds   = 10
	maxToolCalls    = 50
	maxOutputTokens = 16000
	minDeadline     = 10 * time.Second
	maxDeadline     = 5 * time.Minute
)

// ErrLimits reports limits of one question outside what an installation may set.
var ErrLimits = errors.New("invalid limits of one question")

// Limits are the limits of one question sent to a model (D-203, D-208): a
// bounded tool loop, a token budget and a deadline. The core enforces them.
type Limits struct {
	// ToolRounds is how many rounds may call tools. One more round follows
	// with no tools offered, so the model has to answer with what it read.
	ToolRounds int
	// ToolCalls is how many tool calls one question runs in all; a call
	// beyond it gets a refusal and runs nothing, and once the model has asked
	// for as many, the next round is the last, without tools.
	ToolCalls int
	// OutputTokens is the most tokens the model may write for one question,
	// all its calls together: each call is limited to what is left, and no
	// call is made once it is spent.
	OutputTokens int64
	// Deadline bounds the whole question.
	Deadline time.Duration
	// CallTimeout bounds one call to the model router within the question, which
	// may try several models. A model that has to be loaded first may need more
	// than the default.
	CallTimeout time.Duration
}

// DefaultLimits returns the limits D-208 sets: five rounds that may call
// tools then a final one without, ten tool calls, 800 output tokens and two
// minutes, 45 seconds of them for one call.
func DefaultLimits() Limits {
	return Limits{
		ToolRounds: defaultToolRounds, ToolCalls: defaultToolCalls, OutputTokens: defaultOutputTokens, Deadline: defaultDeadline,
		CallTimeout: defaultCallTimeout,
	}
}

// WithDefaults returns l with each field that is not positive replaced by its
// default.
func (l Limits) WithDefaults() Limits {
	d := DefaultLimits()
	if l.ToolRounds <= 0 {
		l.ToolRounds = d.ToolRounds
	}
	if l.ToolCalls <= 0 {
		l.ToolCalls = d.ToolCalls
	}
	if l.OutputTokens <= 0 {
		l.OutputTokens = d.OutputTokens
	}
	if l.Deadline <= 0 {
		l.Deadline = d.Deadline
	}
	if l.CallTimeout <= 0 {
		l.CallTimeout = d.CallTimeout
	}
	return l
}

// Validate returns an error wrapping ErrLimits unless each limit is at least one
// and at most ten rounds, fifty tool calls and 16000 output tokens, and the
// deadline and the time of one call are from ten seconds to five minutes.
func (l Limits) Validate() error {
	for _, c := range []struct {
		name     string
		got, max int64
	}{
		{"tool rounds", int64(l.ToolRounds), maxToolRounds},
		{"tool calls", int64(l.ToolCalls), maxToolCalls},
		{"output tokens", l.OutputTokens, maxOutputTokens},
	} {
		if c.got < 1 || c.got > c.max {
			return fmt.Errorf("%w: %s from 1 to %d", ErrLimits, c.name, c.max)
		}
	}
	if l.Deadline < minDeadline || l.Deadline > maxDeadline {
		return fmt.Errorf("%w: a deadline from %s to %s", ErrLimits, minDeadline, maxDeadline)
	}
	if l.CallTimeout < minDeadline || l.CallTimeout > maxDeadline {
		return fmt.Errorf("%w: a call from %s to %s", ErrLimits, minDeadline, maxDeadline)
	}
	return nil
}

// Outcome is how a question ended. Every one but OutcomeAnswered says why
// there is no answer; the page words it.
type Outcome string

// The outcomes of a question.
const (
	// OutcomeAnswered: the model gave a valid structured answer.
	OutcomeAnswered Outcome = "answered"
	// OutcomeNoModel: the box has no model: the switch or its toggle is off, or
	// its route has none.
	OutcomeNoModel Outcome = "no-model"
	// OutcomeNotAdmitted: the core could not decide whether the question may go
	// to the model, so it did not.
	OutcomeNotAdmitted Outcome = "not-admitted"
	// OutcomeBudgetSpent: the day's budget for model calls is spent.
	OutcomeBudgetSpent Outcome = "budget-spent"
	// OutcomeSessionLimit and OutcomeAddressLimit: the session, or the browser's
	// address, asked as many questions as it may.
	OutcomeSessionLimit Outcome = "session-limit"
	OutcomeAddressLimit Outcome = "address-limit"
	// OutcomeBusy: the model's calls at once were all taken for the whole wait.
	OutcomeBusy Outcome = "busy"
	// OutcomeModelDown: every model on the route was down or too slow.
	OutcomeModelDown Outcome = "model-down"
	// OutcomeTierDenied: no model on the route may receive the question's data
	// (D-206).
	OutcomeTierDenied Outcome = "tier-denied"
	// OutcomeBadForm: the model's reply, after the retry, was not the
	// structured answer.
	OutcomeBadForm Outcome = "bad-form"
	// OutcomeOutOfTokens: the model spent the question's output tokens before
	// it answered.
	OutcomeOutOfTokens Outcome = "out-of-tokens"
	// OutcomeUnfinished: the model kept asking for tools through the last round.
	OutcomeUnfinished Outcome = "unfinished"
	// OutcomeFailed: anything else.
	OutcomeFailed Outcome = "failed"
)

// Opinions is whether the model could give opinions and suggest a thesis in a
// question (D-225, D-229).
type Opinions string

// The states of opinions.
const (
	// OpinionsOff: the box declines to recommend (R-7) and says nothing more.
	OpinionsOff Opinions = "off"
	// OpinionsOn: the model may give opinions and suggest a thesis.
	OpinionsOn Opinions = "on"
	// OpinionsIneligible: the owner turned opinions on but no model of the route
	// may receive T0, T1 and T2 together; they stay off and the box says why.
	OpinionsIneligible Opinions = "ineligible"
)

// Card is a card a tool made, as the model read it and the page shows it.
type Card struct {
	// Tool is the tool that made it.
	Tool  string
	Title string
	Text  string
	Rows  []Row
	// Link is where the page the card summarizes is; nil when there is none.
	Link *Link
}

// Row is a row of a card's table.
type Row struct {
	Label, Detail, Figure string
	// Link is where the row leads; nil when nowhere. Its Text is empty.
	Link *Link
}

// Link names a page of the product a card points at: the kind of page, what it
// shows there and the link's words. It holds no address: the pages are the
// UI's, which knows where each is.
type Link struct {
	Page, Argument, Text string
}

// Withheld is a card the model asked for and did not get, because no model of
// the route may receive its data tier (D-206). It holds none of the card's
// data.
type Withheld struct {
	// Label is the tool that makes the card, as the person knows it, Tier the
	// data tier that kept it back and Data what the tier is, in words.
	Label, Tier, Data string
}

// Answer is how a question ended and, when the model answered, what the page
// shows.
type Answer struct {
	Outcome Outcome
	// ResetsAt is when the limit of a budget-spent, session-limit or
	// address-limit outcome ends; the zero time when it is not known.
	ResetsAt time.Time
	// The rest is set for OutcomeAnswered alone.
	//
	// Model is the model that wrote Text, as "provider/model".
	Model string
	// Served is where Model was served, as its provider instance said; with
	// opinions on, the page names the model evaluated only where it passed the
	// opinions eval (D-225).
	Served modelrouter.Served
	Kind   Kind
	Text   string
	// Cards are the cards the answer names among those the model read, in the
	// order it names them.
	Cards []Card
	// Candidates are the names a clarifying answer asks the person to choose
	// from, each one a card the model read holds; Suggestions are the commands
	// a refusing answer offers instead, the box's own (D-194).
	Candidates  []string
	Suggestions []string
	// Thesis is the thesis a KindThesis answer suggests; nil for any other.
	Thesis   *Thesis
	Opinions Opinions
	Withheld []Withheld
}

// maxAnswerRunes caps the text of a model's answer shown.
const maxAnswerRunes = 4000

// CapAnswer returns the text of a model's answer cut to what the page shows.
func CapAnswer(text string) string {
	if r := []rune(text); len(r) > maxAnswerRunes {
		return string(r[:maxAnswerRunes]) + "…"
	}
	return text
}
