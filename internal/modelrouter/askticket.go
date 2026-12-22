package modelrouter

import (
	"errors"
	"slices"
	"time"
)

// Errors of a question's admission ticket.
var (
	// ErrNoAskTicket reports a call of the Ask box's door without a valid
	// admission ticket: none, one the core never issued, one that has
	// expired or one issued to another session.
	ErrNoAskTicket = errors.New("the question has no valid admission ticket")
	// ErrAskQuestionSpent reports a call past one of a question's caps
	// (AskCapError): the question has made as many model calls, rounds that
	// offer tools or tool calls as one question may, or used its output
	// tokens.
	ErrAskQuestionSpent = errors.New("the question has used what one question may")
	// ErrAskToolCallID reports an answer of the Ask box's model with a tool
	// call that has no ID, or an ID the question already holds, from the same
	// answer or an earlier one: a tool result names its call by ID alone, so
	// the core could no longer say which tool made it (AskRequestTiers), and
	// the answer is withheld.
	ErrAskToolCallID = errors.New("a tool call of the model's answer has no ID or one the question already holds")
)

// AskCap names one of the caps of a question.
type AskCap string

// The caps of a question.
const (
	CapModelCalls   AskCap = "model-calls"
	CapToolRounds   AskCap = "tool-rounds"
	CapToolCalls    AskCap = "tool-calls"
	CapOutputTokens AskCap = "output-tokens"
)

// AskCapError is a call refused because the question reached Cap. It is
// ErrAskQuestionSpent.
type AskCapError struct {
	Cap AskCap
}

func (e *AskCapError) Error() string {
	return "the question reached its cap of " + string(e.Cap)
}

// Is reports whether target is ErrAskQuestionSpent.
func (e *AskCapError) Is(target error) bool { return target == ErrAskQuestionSpent }

// D-208's limits of one question, which the core holds the Ask box's calls
// to whatever the plugin itself asks for.
const (
	// defaultAskToolRounds is D-208's 5 tool rounds.
	defaultAskToolRounds = 5
	// defaultAskModelCalls is the tool rounds, the last round without tools,
	// and the one retry of a reply that was not the structured answer: the
	// most calls the built-in UI's loop makes for one question.
	defaultAskModelCalls = defaultAskToolRounds + 2
	// defaultAskToolCalls is the built-in UI's limit of tool calls in one
	// question (D-208).
	defaultAskToolCalls = 10
	// defaultAskOutputTokens is D-208's 800 output tokens a question.
	defaultAskOutputTokens = 800
	// defaultAskLifetime is D-208's two minutes a question, and half a minute
	// for the checks the box makes between its admission and its first call.
	defaultAskLifetime = 2*time.Minute + 30*time.Second
)

// AskCaps are the most one question of the Ask box may use (D-208), counted
// by the core against its admission ticket whatever the plugin that asks
// sends: model calls, of which rounds that offer tools, tool calls the model
// asked for, output tokens in all, and how long the ticket lasts.
type AskCaps struct {
	ModelCalls   int
	ToolRounds   int
	ToolCalls    int
	OutputTokens int64
	Lifetime     time.Duration
}

// DefaultAskCaps returns D-208's caps: 800 output tokens, 5 rounds that may
// call tools and 10 tool calls, 7 model calls in all (the tool rounds, a last
// round without tools and one retry of a reply that was not the structured
// answer), and two and a half minutes.
func DefaultAskCaps() AskCaps {
	return AskCaps{
		ModelCalls: defaultAskModelCalls, ToolRounds: defaultAskToolRounds, ToolCalls: defaultAskToolCalls,
		OutputTokens: defaultAskOutputTokens, Lifetime: defaultAskLifetime,
	}
}

// AskTicket is one admitted question of the Ask box (D-208): the session it was
// admitted for, whether the question may hold a thesis (T1) because opinions
// were on for that session when it was admitted (D-225), when it was issued
// and expires, its caps and what it has used so far. OutputTokens counts the
// tokens of answered calls and those reserved by calls in flight.
type AskTicket struct {
	Session  string
	Opinions bool
	Issued   time.Time
	Expires  time.Time
	Caps     AskCaps
	// What the question has used.
	ModelCalls   int
	ToolRounds   int
	ToolCalls    int
	OutputTokens int64
	// HandedCalls are the tool calls the core handed the plugin in the
	// question's answers, by call ID: the tool's name, or "" for a tool the call
	// that produced it did not offer. A tool result is believed to answer only
	// one of them (AskRequestTiers).
	HandedCalls map[string]string
}

// NewAskTicket returns the ticket of a question session asks at now, under
// caps.
func NewAskTicket(session string, opinions bool, now time.Time, caps AskCaps) AskTicket {
	return AskTicket{Session: session, Opinions: opinions, Issued: now, Expires: now.Add(caps.Lifetime), Caps: caps}
}

// AskCall is one call a ticket let through: the most output tokens it may
// use, which it reserved.
type AskCall struct {
	MaxOutputTokens int64
}

// Take decides one call of the question at now, by session, that offers tools
// or not and asks for at most requested output tokens (zero or less for none
// of its own). When it may go, it counts the call in t, reserves its output
// tokens and returns it, its limit what the question has left when requested
// is zero or more than that: a call is never unbounded. It refuses a ticket of
// another session or one that has expired (ErrNoAskTicket), and a call past a
// cap (*AskCapError): the model calls, the rounds that offer tools, tool calls
// once the question has had as many as it may (a call without tools still
// lets the model answer), and output tokens once none are left. A refused call
// leaves t as it was.
func (t *AskTicket) Take(now time.Time, session string, offersTools bool, requested int64) (AskCall, error) {
	if err := t.refusal(now, session, offersTools); err != nil {
		return AskCall{}, err
	}
	call := AskCall{MaxOutputTokens: t.Caps.OutputTokens - t.OutputTokens}
	if requested > 0 && requested < call.MaxOutputTokens {
		call.MaxOutputTokens = requested
	}
	t.ModelCalls++
	if offersTools {
		t.ToolRounds++
	}
	t.OutputTokens += call.MaxOutputTokens
	return call, nil
}

// Settle records in t what an answered call used: the tool calls the model
// asked for, which it keeps by ID with the tool's name when offered lists it,
// and its output tokens in place of those the call reserved. A provider that
// reports more than the call's limit is counted at what it reports.
//
// A tool call without an ID, or with one the question already holds, from
// this answer or an earlier one, refuses the answer (ErrAskToolCallID): a
// result is placed by its call's ID (AskRequestTiers), so a second call under
// one ID would tier the first one's result by the second's tool. The call was
// made, so it stays counted, its tool calls and output tokens as for an
// answer, but none of its tool calls is kept: no result of them is believed.
func (t *AskTicket) Settle(call AskCall, offered []Tool, toolCalls []ToolCall, outputTokens int64) error {
	t.ToolCalls += len(toolCalls)
	t.OutputTokens += max(outputTokens, 0) - call.MaxOutputTokens
	seen := make(map[string]bool, len(toolCalls))
	for _, tc := range toolCalls {
		if _, held := t.HandedCalls[tc.ID]; tc.ID == "" || held || seen[tc.ID] {
			return ErrAskToolCallID
		}
		seen[tc.ID] = true
	}
	if len(toolCalls) > 0 && t.HandedCalls == nil {
		t.HandedCalls = make(map[string]string, len(toolCalls))
	}
	for _, tc := range toolCalls {
		name := ""
		if slices.ContainsFunc(offered, func(tool Tool) bool { return tool.Name == tc.Name }) {
			name = tc.Name
		}
		t.HandedCalls[tc.ID] = name
	}
	return nil
}

// refusal returns why a call may not go now, or nil.
func (t *AskTicket) refusal(now time.Time, session string, offersTools bool) error {
	switch {
	case session == "" || session != t.Session || !now.Before(t.Expires):
		return ErrNoAskTicket
	case t.ModelCalls >= t.Caps.ModelCalls:
		return &AskCapError{Cap: CapModelCalls}
	case offersTools && t.ToolRounds >= t.Caps.ToolRounds:
		return &AskCapError{Cap: CapToolRounds}
	case offersTools && t.ToolCalls >= t.Caps.ToolCalls:
		return &AskCapError{Cap: CapToolCalls}
	case t.OutputTokens >= t.Caps.OutputTokens:
		return &AskCapError{Cap: CapOutputTokens}
	}
	return nil
}
