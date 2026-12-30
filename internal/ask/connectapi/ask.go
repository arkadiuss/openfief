// Package connectapi serves the Ask box's questions to the built-in UI: the
// AskModelService over the core's own conversation loop (internal/ask/app,
// D-231). A request holds the person's session, their question and the browser
// tab's earlier turns, and the contract has nowhere to put anything else the
// model would be told.
package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/ask/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// maxRequestBytes caps a request: a question and the few capped turns before
// it are far below it.
const maxRequestBytes = 128 << 10

// The texts of a question nobody waits for any more.
//
//nolint:errname // texts to show (kernel.PublicText)
const (
	textCanceled kernel.PublicText = "The question was stopped before it had an answer. Ask it again."
	textTooLong  kernel.PublicText = "The answer took too long, so the question was stopped. Ask it again, or ask for less at once."
)

// Asker answers the Ask box's questions; *app.Asker implements it.
type Asker interface {
	Available(ctx context.Context, origin, sessionToken string) (bool, error)
	Ask(ctx context.Context, q *app.Question) (ask.Answer, error)
}

// New returns the AskModelService's path and HTTP handler over asker, with
// callers in front of every call to admit the built-in UI only, logging to
// log.
func New(asker Asker, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return modelsv1connect.NewAskModelServiceHandler(&service{asker: asker, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxRequestBytes))
}

// service implements modelsv1connect.AskModelServiceHandler.
type service struct {
	asker Asker
	log   *slog.Logger
}

// GetAskModel says whether the Ask box has a model.
func (s *service) GetAskModel(ctx context.Context, req *connect.Request[modelsv1.GetAskModelRequest]) (*connect.Response[modelsv1.GetAskModelResponse], error) {
	ok, err := s.asker.Available(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.GetAskModelResponse{Available: ok}), nil
}

// AskQuestion answers one question with the model.
func (s *service) AskQuestion(ctx context.Context, req *connect.Request[modelsv1.AskQuestionRequest]) (*connect.Response[modelsv1.AskQuestionResponse], error) {
	q := &app.Question{
		Origin: req.Msg.GetOrigin(), SessionToken: req.Msg.GetSessionToken(), ClientAddress: req.Msg.GetClientAddress(), Text: req.Msg.GetQuestion(),
	}
	for _, t := range req.Msg.GetEarlier() {
		q.Earlier = append(q.Earlier, answer.Turn{Question: t.GetQuestion(), Answer: t.GetAnswer(), Cards: t.GetCards()})
	}
	got, err := s.asker.Ask(ctx, q)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(answerTo(&got)), nil
}

// fail maps err to its Connect error, by the error's kind and never its text.
// Neither the question nor the answer reaches a log line (GR-12): an
// unexpected failure is logged by its safe text only.
func (s *service) fail(ctx context.Context, err error) *connect.Error {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.NewError(connect.CodeUnauthenticated, kernel.PublicTextOf(err))
	case errors.Is(err, app.ErrInvalidQuestion):
		return connect.NewError(connect.CodeInvalidArgument, kernel.PublicTextOf(err))
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, textCanceled)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeDeadlineExceeded, textTooLong)
	}
	s.log.LogAttrs(ctx, slog.LevelError, "an Ask box question failed", slog.String("error", kernel.LogSafe(err)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// answerTo translates how a question ended.
func answerTo(a *ask.Answer) *modelsv1.AskQuestionResponse {
	out := &modelsv1.AskQuestionResponse{
		Outcome: outcomeTo(a.Outcome), Model: a.Model, Kind: kindTo(a.Kind), Text: a.Text,
		Candidates: a.Candidates, Suggestions: a.Suggestions, Thesis: thesisTo(a.Thesis), Opinions: opinionsTo(a.Opinions),
		BaseUrl: a.Served.BaseURL, Hosts: a.Served.Hosts,
	}
	if !a.ResetsAt.IsZero() {
		out.ResetsAt = timestamppb.New(a.ResetsAt)
	}
	for i := range a.Cards {
		out.Cards = append(out.Cards, cardTo(&a.Cards[i]))
	}
	for _, w := range a.Withheld {
		out.Withheld = append(out.Withheld, &modelsv1.AskWithheld{Label: w.Label, Tier: w.Tier, Data: w.Data})
	}
	return out
}

// outcomeTo translates an outcome; one this contract does not know is a
// failure.
func outcomeTo(o ask.Outcome) modelsv1.AskOutcome {
	known := map[ask.Outcome]modelsv1.AskOutcome{
		ask.OutcomeAnswered:     modelsv1.AskOutcome_ASK_OUTCOME_ANSWERED,
		ask.OutcomeNoModel:      modelsv1.AskOutcome_ASK_OUTCOME_NO_MODEL,
		ask.OutcomeNotAdmitted:  modelsv1.AskOutcome_ASK_OUTCOME_NOT_ADMITTED,
		ask.OutcomeBudgetSpent:  modelsv1.AskOutcome_ASK_OUTCOME_BUDGET_SPENT,
		ask.OutcomeSessionLimit: modelsv1.AskOutcome_ASK_OUTCOME_SESSION_LIMIT,
		ask.OutcomeAddressLimit: modelsv1.AskOutcome_ASK_OUTCOME_ADDRESS_LIMIT,
		ask.OutcomeBusy:         modelsv1.AskOutcome_ASK_OUTCOME_BUSY,
		ask.OutcomeModelDown:    modelsv1.AskOutcome_ASK_OUTCOME_MODEL_DOWN,
		ask.OutcomeTierDenied:   modelsv1.AskOutcome_ASK_OUTCOME_TIER_DENIED,
		ask.OutcomeBadForm:      modelsv1.AskOutcome_ASK_OUTCOME_BAD_FORM,
		ask.OutcomeOutOfTokens:  modelsv1.AskOutcome_ASK_OUTCOME_OUT_OF_TOKENS,
		ask.OutcomeUnfinished:   modelsv1.AskOutcome_ASK_OUTCOME_UNFINISHED,
		ask.OutcomeFailed:       modelsv1.AskOutcome_ASK_OUTCOME_FAILED,
	}
	if out, ok := known[o]; ok {
		return out
	}
	return modelsv1.AskOutcome_ASK_OUTCOME_FAILED
}

// kindTo translates the kind of a model's answer.
func kindTo(k ask.Kind) modelsv1.AskAnswerKind {
	switch k {
	case ask.KindAnswer:
		return modelsv1.AskAnswerKind_ASK_ANSWER_KIND_ANSWER
	case ask.KindClarify:
		return modelsv1.AskAnswerKind_ASK_ANSWER_KIND_CLARIFY
	case ask.KindRefuse:
		return modelsv1.AskAnswerKind_ASK_ANSWER_KIND_REFUSE
	case ask.KindThesis:
		return modelsv1.AskAnswerKind_ASK_ANSWER_KIND_THESIS
	}
	return modelsv1.AskAnswerKind_ASK_ANSWER_KIND_UNSPECIFIED
}

// opinionsTo translates whether the model could give opinions.
func opinionsTo(o ask.Opinions) modelsv1.AskOpinions {
	switch o {
	case ask.OpinionsOn:
		return modelsv1.AskOpinions_ASK_OPINIONS_ON
	case ask.OpinionsIneligible:
		return modelsv1.AskOpinions_ASK_OPINIONS_ROUTE_INELIGIBLE
	case ask.OpinionsOff:
	}
	return modelsv1.AskOpinions_ASK_OPINIONS_UNSPECIFIED
}

// thesisTo translates a suggested thesis, nil for none.
func thesisTo(t *ask.Thesis) *modelsv1.AskThesis {
	if t == nil {
		return nil
	}
	horizon := thesisv1.Horizon_HORIZON_LONG_TERM
	if t.Horizon == ask.HorizonShortTerm {
		horizon = thesisv1.Horizon_HORIZON_SHORT_TERM
	}
	return &modelsv1.AskThesis{Statement: t.Statement, Horizon: horizon, Instruments: t.Instruments, Invalidation: t.Invalidation, Sources: t.Sources}
}

// cardTo translates a card a tool made.
func cardTo(c *ask.Card) *modelsv1.AskCard {
	out := &modelsv1.AskCard{Title: c.Title, Text: c.Text, Link: linkTo(c.Link)}
	for i := range c.Rows {
		r := &c.Rows[i]
		out.Rows = append(out.Rows, &modelsv1.AskCardRow{Label: r.Label, Detail: r.Detail, Figure: r.Figure, Link: linkTo(r.Link)})
	}
	return out
}

// linkTo translates a link, nil for none and for a page this contract does not
// name.
func linkTo(l *ask.Link) *modelsv1.AskLink {
	if l == nil {
		return nil
	}
	pages := map[answer.Page]modelsv1.AskPage{
		answer.PageInbox:       modelsv1.AskPage_ASK_PAGE_INBOX,
		answer.PageInboxItem:   modelsv1.AskPage_ASK_PAGE_INBOX_ITEM,
		answer.PagePlugins:     modelsv1.AskPage_ASK_PAGE_PLUGINS,
		answer.PageAccount:     modelsv1.AskPage_ASK_PAGE_ACCOUNT,
		answer.PageSleeve:      modelsv1.AskPage_ASK_PAGE_SLEEVE,
		answer.PageInstrument:  modelsv1.AskPage_ASK_PAGE_INSTRUMENT,
		answer.PageAllocation:  modelsv1.AskPage_ASK_PAGE_ALLOCATION,
		answer.PageOverview:    modelsv1.AskPage_ASK_PAGE_OVERVIEW,
		answer.PagePerformance: modelsv1.AskPage_ASK_PAGE_PERFORMANCE,
	}
	page, ok := pages[answer.Page(l.Page)]
	if !ok {
		return nil
	}
	return &modelsv1.AskLink{Page: page, Argument: l.Argument, Text: l.Text}
}
