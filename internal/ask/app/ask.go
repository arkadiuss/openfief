package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// Config is what an Asker needs.
type Config struct {
	Router Router
	// Read is the core's read API, which the tools read with the asking
	// person's session token.
	Read answer.Reader
	// Today returns the date of a question; nil is the UTC date of the clock.
	Today func() kernel.Date
	// Limits are the limits of one question, D-208's for a zero field.
	Limits ask.Limits
	// Log takes a line for a question that failed for no known reason, never
	// anything of the question; nil discards it.
	Log *slog.Logger
}

// Asker answers the questions that go beyond the Ask box's commands with a
// model (D-203, D-231). The model may only call the commands' read-only
// answerers as tools. It holds nothing of a question beyond the call, logs
// none of it (GR-12) and changes nothing.
type Asker struct {
	router   Router
	read     answer.Reader
	commands *answer.Commands
	// run answers a tool's query, as commands does.
	run    func(ctx context.Context, who answer.Caller, q *answer.Query) (answer.Card, error)
	tools  []answer.Tool
	limits ask.Limits
	log    *slog.Logger
}

// New returns an Asker over cfg; it fails with ErrMissingDependency without a
// router or a read client.
func New(cfg *Config) (*Asker, error) {
	if cfg.Router == nil || cfg.Read == nil {
		return nil, ErrMissingDependency
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	commands := answer.NewCommands(cfg.Read, cfg.Today, answer.PageRefs{})
	return &Asker{
		router: cfg.Router, read: cfg.Read, commands: commands, run: commands.Run,
		tools: answer.Tools(), limits: cfg.Limits.WithDefaults(), log: log,
	}, nil
}

// Available reports whether the Ask box has a model for the person with the
// session.
func (a *Asker) Available(ctx context.Context, origin, sessionToken string) (bool, error) {
	ok, err := a.router.Available(ctx, origin, sessionToken)
	if err != nil {
		return false, fmt.Errorf("asking whether the Ask box has a model: %w", sessionError(err))
	}
	return ok, nil
}

// Ask answers q with the model (Run) and returns what the page shows.
func (a *Asker) Ask(ctx context.Context, q *Question) (ask.Answer, error) {
	run, err := a.Run(ctx, q)
	return run.Answer, err
}

// Run answers q with the model. It asks nothing for an install with no model,
// then has the router admit the question, which counts it, and runs the tool
// loop: at most Limits.ToolRounds rounds that may call tools and a last one that
// may not, each tool's result checked against the data tiers the route's models
// may receive before it joins the conversation. A card they may not receive is
// withheld, and the model is told so.
//
// The question is the person's own words, which may carry amounts or holdings,
// so it is T0 like a tool's result (D-206): a route whose models may not
// receive T0 is refused by the router before anything is sent. The same goes for
// the earlier turns, which go in the question's message as a transcript the
// browser sent, never as the model's own turns.
//
// A question that can't be answered is an Answer whose Outcome says why. It
// fails only with an error wrapping ErrNoSession, ErrInvalidQuestion, or the
// context's own when the person left.
func (a *Asker) Run(ctx context.Context, q *Question) (Run, error) {
	if !answer.FitsModel(q.Text) {
		return Run{}, ErrInvalidQuestion
	}
	ok, err := a.Available(ctx, q.Origin, q.SessionToken)
	if err != nil {
		return a.failed(ctx, err)
	}
	if !ok {
		return ended(ask.OutcomeNoModel), nil
	}
	who, err := a.caller(ctx, q.SessionToken)
	if err != nil {
		return a.failed(ctx, err)
	}
	if refused, stopped, admitErr := a.admit(ctx, q); admitErr != nil || stopped {
		return refused, admitErr
	}
	ctx, cancel := context.WithTimeout(ctx, a.limits.Deadline)
	defer cancel()
	c, err := a.start(ctx, q, who)
	if err != nil {
		return a.failed(ctx, err)
	}
	out, err := c.loop(ctx)
	if err != nil {
		failed, failErr := a.failed(ctx, err)
		if failErr == nil {
			c.logUnanswered(ctx, failed.Outcome)
		}
		return c.traced(&failed.Answer), failErr
	}
	c.logUnanswered(ctx, out.Outcome)
	return c.traced(&out), nil
}

// asker is the asking person as the tools read: the caller of the read API,
// and whether the install has a market-data connector.
type asker struct {
	caller answer.Caller
	quotes bool
}

// caller returns who the tools read as: the person's own session token, the
// number format of the owner's settings (D-113) and whether a market-data
// connector answers (D-226), as the read API tells that token.
func (a *Asker) caller(ctx context.Context, sessionToken string) (asker, error) {
	who := answer.Caller{Token: sessionToken}
	req := connect.NewRequest(&viewsv1.GetSettingsRequest{})
	req.Header().Set("Authorization", "Bearer "+sessionToken)
	resp, err := a.read.GetSettings(ctx, req)
	if err != nil {
		return asker{}, fmt.Errorf("reading the settings: %w", sessionError(err))
	}
	who.Format = answer.FormatOf(resp.Msg.GetNumberFormat())
	return asker{caller: who, quotes: resp.Msg.GetMarketQuotes()}, nil
}

// admit has the router decide whether q may go to the model (D-208). It returns
// the refusal, and true, or false for a question that goes on. A question the
// router could not decide on does not go: only a yes is a yes.
func (a *Asker) admit(ctx context.Context, q *Question) (Run, bool, error) {
	adm, err := a.router.Admit(ctx, q.Origin, q.SessionToken, q.ClientAddress)
	if err != nil {
		err = sessionError(err)
		if errors.Is(err, ErrNoSession) || ctx.Err() != nil {
			return Run{}, true, fmt.Errorf("admitting a question: %w", err)
		}
		a.log.WarnContext(ctx, "the Ask box's question could not be admitted", "error", kernel.LogSafe(err, context.DeadlineExceeded))
		return ended(ask.OutcomeNotAdmitted), true, nil
	}
	refused := func(o ask.Outcome) (Run, bool, error) {
		return Run{Answer: ask.Answer{Outcome: o, ResetsAt: adm.ResetsAt}}, true, nil
	}
	switch adm.Decision {
	case modelsapp.AdmitAllowed:
		return Run{}, false, nil
	case modelsapp.AdmitBudgetSpent:
		return refused(ask.OutcomeBudgetSpent)
	case modelsapp.AdmitSessionLimit:
		return refused(ask.OutcomeSessionLimit)
	case modelsapp.AdmitAddressLimit:
		return refused(ask.OutcomeAddressLimit)
	}
	return refused(ask.OutcomeNotAdmitted)
}

// start returns the conversation of q before the model's first message: the
// role's instructions for the day, the opinions the person may be given and the
// tools offered, then the person's own words.
func (a *Asker) start(ctx context.Context, q *Question, who asker) (*conversation, error) {
	c := &conversation{a: a, q: q, who: who.caller, opinions: a.opinions(ctx, q)}
	notice, err := c.offer(ctx, who.quotes)
	if err != nil {
		return nil, err
	}
	c.msgs = []modelrouter.Message{
		{Role: modelrouter.MessageSystem, Content: withNotice(ask.SystemPrompt(a.commands.Today(), c.opinions == ask.OpinionsOn), notice), DataTier: modelrouter.DataTierInstructions},
		{Role: modelrouter.MessageUser, Content: historyMessage(q.Earlier, bounded(q.Text)), DataTier: modelrouter.DataTierT0},
	}
	return c, nil
}

// opinions says whether the model may give opinions in q. Anything but an
// answer is off: the box never gives an opinion on a guess.
func (a *Asker) opinions(ctx context.Context, q *Question) ask.Opinions {
	status, err := a.router.Opinions(ctx, q.Origin, q.SessionToken)
	if err != nil {
		a.log.WarnContext(ctx, "the Ask box's opinions could not be checked", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
		return ask.OpinionsOff
	}
	switch status {
	case modelrouter.OpinionsOn:
		return ask.OpinionsOn
	case modelrouter.OpinionsRouteIneligible:
		return ask.OpinionsIneligible
	case modelrouter.OpinionsOff:
	}
	return ask.OpinionsOff
}

// bounded returns the question as it was typed, unless white space makes it
// longer than a model is asked: each run of it is then one space.
func bounded(question string) string {
	if utf8.RuneCountInString(question) <= answer.MaxQuestionRunes {
		return question
	}
	return strings.Join(strings.Fields(question), " ")
}

// ended is a question that ended with o before any model was asked.
func ended(o ask.Outcome) Run { return Run{Answer: ask.Answer{Outcome: o}} }

// failed turns an error that ended a question into its outcome; only the
// session's own end and the person leaving stay errors. An error of no known
// kind is logged by its safe text, never the question or any answer
// (GR-12).
func (a *Asker) failed(ctx context.Context, err error) (Run, error) {
	if errors.Is(err, ErrNoSession) || errors.Is(ctx.Err(), context.Canceled) {
		return Run{}, fmt.Errorf("answering a question: %w", err)
	}
	if spent, ok := errors.AsType[*modelrouter.BudgetSpentError](err); ok {
		return Run{Answer: ask.Answer{Outcome: ask.OutcomeBudgetSpent, ResetsAt: spent.ResetsAt}}, nil
	}
	if o, known := outcomeOf(err); known {
		return ended(o), nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) { // the question's time is up, whichever call noticed
		return ended(ask.OutcomeModelDown), nil
	}
	a.log.WarnContext(ctx, "the Ask box's question failed", "error", kernel.LogSafe(err, context.DeadlineExceeded, modelsapp.ErrProviderRejected))
	return ended(ask.OutcomeFailed), nil
}

// outcomeOf returns the outcome of an error of the model router's, or false for
// one of no known kind.
func outcomeOf(err error) (ask.Outcome, bool) {
	is := func(targets ...error) bool {
		for _, t := range targets {
			if errors.Is(err, t) {
				return true
			}
		}
		return false
	}
	switch {
	case is(modelrouter.ErrBudgetSpent):
		return ask.OutcomeBudgetSpent, true
	case is(modelsapp.ErrBusy):
		return ask.OutcomeBusy, true
	case is(modelrouter.ErrSwitchOff, modelrouter.ErrFeatureOff, modelrouter.ErrNoRoute, modelrouter.ErrUnpriceable):
		// The switch or the toggle went off, or the route was cleared, since
		// the question began, or no call can be priced: the box behaves as it
		// does with no model.
		return ask.OutcomeNoModel, true
	case is(modelrouter.ErrDataTierDenied, modelrouter.ErrNoCapableModel):
		return ask.OutcomeTierDenied, true
	case is(modelsapp.ErrNoAnswer, modelsapp.ErrProviderUnavailable, context.DeadlineExceeded):
		return ask.OutcomeModelDown, true
	}
	return "", false
}

// sessionError returns err wrapping ErrNoSession when it says the session is
// not valid: the router's own error, or the read API refusing the token.
func sessionError(err error) error {
	if errors.Is(err, modelsapp.ErrNoSession) || connect.CodeOf(err) == connect.CodeUnauthenticated {
		return fmt.Errorf("%w: %w", ErrNoSession, err)
	}
	return err
}
