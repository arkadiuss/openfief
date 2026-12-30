// Package app runs the Ask box's conversation with its model in the core
// (D-203, D-231). It assembles what the model sees: the role's instructions
// (internal/ask), the person's own words, and the results of the read-only
// tools it runs with the asking person's own session, so their grants limit
// what a tool shows (D-209). It sets the data tier of each piece from where the
// piece came (D-206), holds the question to the role's limits (D-208) and calls
// the model router. Whoever asks sends a question and the earlier turns of the
// tab's conversation (D-224), and nothing else: no message, tool result,
// instruction, tier or limit is ever taken from outside.
//
// It keeps and logs no question, answer, argument or card (GR-12).
package app

import (
	"context"
	"errors"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer"

	"github.com/arkadiuss/openfief/internal/kernel"
)

var (
	// ErrMissingDependency reports an Asker built without a router or a read
	// client.
	ErrMissingDependency = errors.New("a dependency is missing")
	// ErrNoSession reports a question asked with no valid session.
	ErrNoSession error = &kernel.RefusalError{
		Text:   "no valid session",
		Public: kernel.TextNoSession,
	}
	// ErrInvalidQuestion reports a question that is empty or longer than a
	// model is asked. It quotes nothing of it (GR-12).
	ErrInvalidQuestion error = &kernel.RefusalError{
		Text:   "the question is empty or too long",
		Public: "The question is empty or too long, so it wasn't asked. Shorten it and ask again.",
	}
)

// Router is the model router as the Ask box's loop uses it, for the Ask box's
// role alone; *modelsapp.Ask implements it. Every call names the asking
// person's origin and session, which it checks again each time (an error
// wrapping modelsapp.ErrNoSession): a session that ends, ends its question.
type Router interface {
	// Available reports whether the Ask box has a model.
	Available(ctx context.Context, origin, sessionToken string) (bool, error)
	// Opinions says whether the box may give this person opinions (D-225).
	Opinions(ctx context.Context, origin, sessionToken string) (modelrouter.OpinionsStatus, error)
	// Admit decides, once for each question, whether it may go to the model, and
	// counts it when it may (D-208).
	Admit(ctx context.Context, origin, sessionToken, address string) (modelsapp.Admission, error)
	// Permits reports whether a model of the route may receive data of every
	// one of tiers together, with tools (D-206).
	Permits(ctx context.Context, origin, sessionToken string, tiers modelrouter.DataTierSet) (bool, error)
	// Generate asks the route's models for the next message of req, whose data
	// is of tiers.
	Generate(ctx context.Context, origin, sessionToken string, tiers modelrouter.DataTierSet, req *modelrouter.Request) (modelrouter.Result, error)
}

// Question is what a person asks: who they are, their words, and the earlier
// turns of the conversation as their browser sent them (D-224). It is all the
// caller can say.
type Question struct {
	// Origin and SessionToken are the asking person's own. The tools read with
	// the token, never with an identity of the core's or a plugin's.
	Origin, SessionToken string
	// ClientAddress is the browser's address as the core's front door found it;
	// empty when unknown.
	ClientAddress string
	Text          string
	Earlier       []answer.Turn
}

// Run is a question's answer with how the loop got there, for the bench: the
// page needs only the Answer.
type Run struct {
	ask.Answer

	// Read are all the cards the model's tool calls produced, in the order the
	// tools ran.
	Read []ask.Card
	// Calls are the tool calls the model asked for, in order, and Rounds how
	// many times the model was called.
	Calls  []Call
	Rounds int
	// Rejected says why each reply that was not a structured answer was turned
	// down, in order, a retried one included: fixed words, never the reply.
	Rejected []error
}

// Call is a tool call of the model: the tool, its arguments as the model wrote
// them, and how it ended.
type Call struct {
	Name, Args string
	Outcome    CallOutcome
}

// CallOutcome is how a tool call of the model ended.
type CallOutcome string

// The outcomes of a tool call.
const (
	CallRan         CallOutcome = "ran"
	CallUnknownTool CallOutcome = "unknown-tool"
	CallOverLimit   CallOutcome = "over-limit"
	CallBadArgs     CallOutcome = "bad-arguments"
	CallReadFailed  CallOutcome = "read-failed"
	CallWithheld    CallOutcome = "withheld"
)
