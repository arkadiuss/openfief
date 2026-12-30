package ui

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// routedAnswerer is the Ask box's answerer (D-203): the fixed commands
// answer themselves, at once; with a model configured anything else goes to
// the core, which runs the whole conversation with the model (D-231); without
// one it gets the commands the box understands, as it did before there was a
// model.
//
// It sends the core the question and the tab's earlier turns, and nothing
// else, and renders what comes back. It holds no question or answer beyond one
// request, logs neither (GR-12) and changes nothing.
type routedAnswerer struct {
	commands commandAnswerer
	model    modelsv1connect.AskModelServiceClient
	today    func() kernel.Date
	// now is the clock a limit's end is told by.
	now func() time.Time
	log *slog.Logger
	// turnstile is the check a question to the model passes first (D-208); nil
	// is none.
	turnstile *turnstileCheck
}

// answer answers question with its command, or with the model.
func (a routedAnswerer) answer(r *http.Request, sess session, question string) (answerCard, error) {
	if answer.AnswersItself(question, a.today()) {
		return a.commands.answer(r, sess, question)
	}
	ok, err := askAvailable(r.Context(), a.model, sess)
	if err != nil {
		if connect.CodeOf(err) == connect.CodeUnauthenticated {
			return answerCard{}, fmt.Errorf("asking whether the Ask box has a model: %w", err)
		}
		// Without an answer the box behaves as it does with no model.
		a.log.WarnContext(r.Context(), "ask model check failed", "code", connect.CodeOf(err).String())
		return a.commands.answer(r, sess, question)
	}
	if !ok {
		return a.commands.answer(r, sess, question)
	}
	if r.Method != http.MethodPost {
		// Only the box's own POST, which the same-origin check covers, may
		// spend a question to the model: a link or a GET from another page of
		// the same site must not (the session cookie is SameSite=Strict, which
		// a sibling host on the same site still gets).
		return askFromTheBoxAnswer(question), nil
	}
	card, stopped, pass := a.checked(r, sess, question)
	if stopped {
		return card, nil
	}
	return a.ask(r, sess, question, pass)
}

// ask sends question to the core with the earlier turns of the tab's
// conversation (D-224) and returns its answer's card. pass is the Turnstile
// pass cookie the response sets for a question that reached the model.
func (a routedAnswerer) ask(r *http.Request, sess session, question string, pass *http.Cookie) (answerCard, error) {
	req := &modelsv1.AskQuestionRequest{Origin: sess.Origin, SessionToken: sess.Token, ClientAddress: clientAddress(r), Question: question}
	for _, t := range parseHistory(askValue(r, historyField)) {
		req.Earlier = append(req.Earlier, &modelsv1.AskTurn{Question: t.Question, Answer: t.Answer, Cards: t.Cards})
	}
	resp, err := a.model.AskQuestion(r.Context(), connect.NewRequest(req))
	if err != nil {
		return a.failure(r, question, fmt.Errorf("AskQuestion: %w", err))
	}
	if resp.Msg.GetOutcome() == modelsv1.AskOutcome_ASK_OUTCOME_ANSWERED {
		card := modelAnswerCard(question, resp.Msg)
		card.pass = pass
		return card, nil
	}
	card := outcomeCard(question, resp.Msg, a.now())
	if reachedTheModel(resp.Msg.GetOutcome()) {
		card.pass = pass
	}
	return card, nil
}

// failure turns an error of the call to the core into its answer: an error of
// the person's own session goes up to the page, which sends them to log in, and
// so does the person having left; every other one is a card that says what to
// do, with the commands the box still understands. It logs the call's Connect
// code only, never the question or any answer (GR-12).
func (a routedAnswerer) failure(r *http.Request, question string, err error) (answerCard, error) {
	code := connect.CodeOf(err)
	if code == connect.CodeUnauthenticated || r.Context().Err() != nil {
		return answerCard{}, err
	}
	a.log.WarnContext(r.Context(), "ask model call failed", "code", code.String())
	if code == connect.CodeUnimplemented {
		// The built-in UI is newer than the core: an upgrade that began with
		// the wrong one of the two (D-47).
		return modelCard(question, "The core is older than this page",
			"This version of the page asks the model through the core, and the core that runs now can't do that yet. Upgrade the core to "+
				"the same release. The commands answer from your own record."), nil
	}
	if code == connect.CodeUnavailable || code == connect.CodeDeadlineExceeded {
		return outcomeCard(question, &modelsv1.AskQuestionResponse{Outcome: modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN}, a.now()), nil
	}
	return outcomeCard(question, &modelsv1.AskQuestionResponse{Outcome: modelsv1.AskOutcome_ASK_OUTCOME_FAILED}, a.now()), nil
}

// askAvailable asks the core whether the Ask box has a model for sess.
func askAvailable(ctx context.Context, c modelsv1connect.AskModelServiceClient, sess session) (bool, error) {
	resp, err := c.GetAskModel(ctx, connect.NewRequest(&modelsv1.GetAskModelRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	if err != nil {
		return false, fmt.Errorf("GetAskModel: %w", err)
	}
	return resp.Msg.GetAvailable(), nil
}

// askModelState is what the core says of the Ask box's model.
type askModelState int

const (
	// askModelUnknown is without a model client, and when the core can't say: the box then
	// claims nothing it can't keep.
	askModelUnknown askModelState = iota
	// askModelOff is when no model answers here (D-312).
	askModelOff
	// askModelOn is when a question beyond the box's commands goes to a model.
	askModelOn
)

// askModelFor returns the state of the Ask box's model for sess, so the box can say where a
// question beyond its commands goes, or that AI answers are off.
func (s *server) askModelFor(r *http.Request, sess session) askModelState {
	if s.askModel == nil {
		return askModelUnknown
	}
	ok, err := askAvailable(r.Context(), s.askModel, sess)
	switch {
	case err != nil:
		s.log.WarnContext(r.Context(), "ask model check failed", "code", connect.CodeOf(err).String())
		return askModelUnknown
	case ok:
		return askModelOn
	default:
		return askModelOff
	}
}

// checked runs the Turnstile check, when the installation has one: the card that
// says why the question stops, and true, or false for one that goes on, with the
// pass cookie the response sets for one that does (D-208). A question from a
// session with a valid pass (usePass) goes on with no token and no call to
// Cloudflare, and its pass is renewed; any other is checked on the token the
// widget put in its request, and a pass is issued when it passes. A pass that
// fails to verify is no error: the question is checked as if it had none, and the
// no-token card sends the page to run the check. It comes before the core counts
// the question, so a bot that passes no check spends no one's allowance.
func (a routedAnswerer) checked(r *http.Request, sess session, question string) (answerCard, bool, *http.Cookie) {
	if a.turnstile == nil {
		return answerCard{}, false, nil
	}
	id := sess.Described.GetId()
	if checkedAt, ok := a.turnstile.usePass(r, id); ok {
		a.turnstile.log.InfoContext(r.Context(), "turnstile checked a question", "verdict", verdictPass, "path", labelNone)
		return answerCard{}, false, a.turnstile.issue(id, checkedAt)
	}
	outcome := a.turnstile.verify(r.Context(), askValue(r, turnstileField), clientAddress(r), r.Host)
	// The verdict and the path that made the token, both fixed words: nothing the browser typed is logged.
	a.turnstile.log.InfoContext(r.Context(), "turnstile checked a question",
		"verdict", outcome.verdict.String(), "path", checkPath(askValue(r, checkPathField)))
	if card, stopped := turnstileAnswer(question, outcome); stopped {
		return card, true, nil
	}
	return answerCard{}, false, a.turnstile.issue(id, a.turnstile.now())
}
