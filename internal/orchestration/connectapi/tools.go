// Package connectapi serves the core's half of the agent contract
// (proto/openfief/agent/v1/agent.proto, AgentToolsService) over Connect. Every call must carry an
// agent plugin's projected ServiceAccount token (audience openfief-core, D-27), checked by the
// Agents port, and what the agent may do then is agenttools' to say. Neither an error text nor a
// log line quotes what an agent sent or is told, its intents' IDs included (GR-12).
package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

const (
	// maxRequestBytes caps one request message before the caller is checked (D-184). The largest
	// is a review, whose texts are 12000 characters at most (orchestration.MaxReviewRunes).
	maxRequestBytes = 64 << 10
	// callTime is how long one call may take: a broker may be slow to take an order.
	callTime = time.Minute
)

var (
	// ErrNotAuthenticated reports a caller whose token doesn't verify.
	ErrNotAuthenticated = errors.New("the caller has no valid token")
	// ErrNotAnAgent reports a plugin that may not act as an agent.
	ErrNotAnAgent = errors.New("the caller is no agent")
)

// Agents verifies the bearer token of a call: an agent plugin's projected ServiceAccount token. It
// returns which install of which plugin it is, or an error wrapping ErrNotAuthenticated or
// ErrNotAnAgent. Any other error is that it can't be told now.
type Agents interface {
	VerifyAgent(ctx context.Context, token string) (agenttools.Caller, error)
}

// Tools is what an agent may do: *agenttools.Tools.
type Tools interface {
	Wake(ctx context.Context, c agenttools.Caller, name string) (agenttools.Wake, error)
	Fief(ctx context.Context, c agenttools.Caller, wake string) (agenttools.Fief, error)
	Thesis(ctx context.Context, c agenttools.Caller, wake string) (agenttools.Thesis, error)
	Closes(ctx context.Context, c agenttools.Caller, wake string, in agenttools.Instrument, from, to kernel.Date) ([]agenttools.Price, error)
	Submit(ctx context.Context, c agenttools.Caller, wake string, i *agenttools.NewIntent) (agenttools.Answer, error)
	Intent(ctx context.Context, c agenttools.Caller, wake, id string) (agenttools.Intent, error)
	List(ctx context.Context, c agenttools.Caller, wake string, p agenttools.Page) ([]agenttools.Intent, bool, error)
	Withdraw(ctx context.Context, c agenttools.Caller, wake, id string) (agenttools.Intent, error)
	WriteReview(ctx context.Context, c agenttools.Caller, wake string, r *orchestration.Review) error
}

var _ Tools = (*agenttools.Tools)(nil)

// New returns the AgentToolsService's path and HTTP handler over tools, for the callers that agents
// verifies.
func New(tools Tools, agents Agents, log *slog.Logger) (string, http.Handler) {
	s := &toolsService{tools: tools, agents: agents, log: log}
	return agentv1connect.NewAgentToolsServiceHandler(s,
		connect.WithInterceptors(connect.UnaryInterceptorFunc(s.admit)), connect.WithReadMaxBytes(maxRequestBytes))
}

// NewUnserved is New for a core without trading: whom agents verifies is told that nothing of it is
// served, and everybody else what New's handler tells them.
func NewUnserved(agents Agents, log *slog.Logger) (string, http.Handler) {
	s := &toolsService{agents: agents, log: log}
	return agentv1connect.NewAgentToolsServiceHandler(agentv1connect.UnimplementedAgentToolsServiceHandler{},
		connect.WithInterceptors(connect.UnaryInterceptorFunc(s.admit)), connect.WithReadMaxBytes(maxRequestBytes))
}

// toolsService serves AgentToolsService.
type toolsService struct {
	tools  Tools
	agents Agents
	log    *slog.Logger
}

var _ agentv1connect.AgentToolsServiceHandler = (*toolsService)(nil)

// callerKey carries the caller that admit verified.
type callerKey struct{}

// callerOf returns the caller of ctx, none if nobody verified one.
func callerOf(ctx context.Context) agenttools.Caller {
	c, _ := ctx.Value(callerKey{}).(agenttools.Caller) //nolint:errcheck // the zero Caller has no wake
	return c
}

// GetWake returns why the agent was woken and what happened since.
func (s *toolsService) GetWake(ctx context.Context, req *connect.Request[agentv1.GetWakeRequest]) (*connect.Response[agentv1.GetWakeResponse], error) {
	w, err := s.tools.Wake(ctx, callerOf(ctx), req.Msg.GetWakeId())
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.GetWakeResponse{Wake: wakeProto(&w), LastReview: writtenReviewProto(w.LastReview)}), nil
}

// WriteReview writes the agent's review in the wake. One the contract doesn't allow is left for
// the tools to refuse, once they know that the caller may ask at all.
func (s *toolsService) WriteReview(ctx context.Context, req *connect.Request[agentv1.WriteReviewRequest]) (*connect.Response[agentv1.WriteReviewResponse], error) {
	if err := s.tools.WriteReview(ctx, callerOf(ctx), req.Msg.GetWakeId(), reviewOf(req.Msg.GetReview())); err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.WriteReviewResponse{}), nil
}

// GetFief returns the agent's fief.
func (s *toolsService) GetFief(ctx context.Context, req *connect.Request[agentv1.GetFiefRequest]) (*connect.Response[agentv1.GetFiefResponse], error) {
	f, err := s.tools.Fief(ctx, callerOf(ctx), req.Msg.GetWakeId())
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.GetFiefResponse{Fief: fiefProto(&f)}), nil
}

// GetThesis returns the latest version of the fief's thesis.
func (s *toolsService) GetThesis(ctx context.Context, req *connect.Request[agentv1.GetThesisRequest]) (*connect.Response[agentv1.GetThesisResponse], error) {
	t, err := s.tools.Thesis(ctx, callerOf(ctx), req.Msg.GetWakeId())
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.GetThesisResponse{Thesis: thesisProto(&t)}), nil
}

// ListPrices returns the closes of an instrument of the fief's. A day that is none is left for the
// tools to refuse, once they know that the caller may ask at all.
func (s *toolsService) ListPrices(ctx context.Context, req *connect.Request[agentv1.ListPricesRequest]) (*connect.Response[agentv1.ListPricesResponse], error) {
	from, badFrom := kernel.ParseDate(req.Msg.GetFrom())
	to, badTo := kernel.ParseDate(req.Msg.GetTo())
	if badFrom != nil || badTo != nil {
		from, to = kernel.Date{}, kernel.Date{}
	}
	closes, err := s.tools.Closes(ctx, callerOf(ctx), req.Msg.GetWakeId(), instrumentOf(req.Msg.GetInstrument()), from, to)
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	out := &agentv1.ListPricesResponse{}
	for _, p := range closes {
		out.Prices = append(out.Prices, &agentv1.DailyPrice{Date: p.Day.String(), Close: moneyProto(p.Close)})
	}
	return connect.NewResponse(out), nil
}

// SubmitIntent sends an intent to the order gateway.
func (s *toolsService) SubmitIntent(ctx context.Context, req *connect.Request[agentv1.SubmitIntentRequest]) (*connect.Response[agentv1.SubmitIntentResponse], error) {
	i, bad := newIntentOf(req.Msg)
	if bad != nil {
		i = nil // which the tools refuse, once they know that the caller may ask at all
	}
	answer, err := s.tools.Submit(ctx, callerOf(ctx), req.Msg.GetWakeId(), i)
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	if answer.Intent == nil {
		refusal, ok := refusals()[answer.Refusal]
		if !ok {
			return nil, errNoRefusal
		}
		return connect.NewResponse(&agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Refusal{Refusal: refusal}}), nil
	}
	return connect.NewResponse(&agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Intent{Intent: intentProto(answer.Intent)}}), nil
}

// GetIntent returns one of the agent's intents.
func (s *toolsService) GetIntent(ctx context.Context, req *connect.Request[agentv1.GetIntentRequest]) (*connect.Response[agentv1.GetIntentResponse], error) {
	i, err := s.tools.Intent(ctx, callerOf(ctx), req.Msg.GetWakeId(), req.Msg.GetIntentId())
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.GetIntentResponse{Intent: intentProto(&i)}), nil
}

// ListIntents returns a page of them. Its token is the ID of the last one on the page before.
func (s *toolsService) ListIntents(ctx context.Context, req *connect.Request[agentv1.ListIntentsRequest]) (*connect.Response[agentv1.ListIntentsResponse], error) {
	page, more, err := s.tools.List(ctx, callerOf(ctx), req.Msg.GetWakeId(),
		agenttools.Page{Open: req.Msg.GetOpenOnly(), After: req.Msg.GetPageToken(), Limit: int(req.Msg.GetPageSize())})
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	out := &agentv1.ListIntentsResponse{}
	for i := range page {
		out.Intents = append(out.Intents, intentProto(&page[i]))
	}
	if more {
		out.NextPageToken = page[len(page)-1].ID
	}
	return connect.NewResponse(out), nil
}

// WithdrawIntent takes an intent back.
func (s *toolsService) WithdrawIntent(ctx context.Context, req *connect.Request[agentv1.WithdrawIntentRequest]) (*connect.Response[agentv1.WithdrawIntentResponse], error) {
	i, err := s.tools.Withdraw(ctx, callerOf(ctx), req.Msg.GetWakeId(), req.Msg.GetIntentId())
	if err != nil {
		return nil, err //nolint:wrapcheck // admit says what the agent is told
	}
	return connect.NewResponse(&agentv1.WithdrawIntentResponse{Intent: intentProto(&i)}), nil
}

// admit lets a call through once its caller is known, and logs it: the procedure, the plugin and
// the outcome alone.
func (s *toolsService) admit(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		ctx, cancel := context.WithTimeout(ctx, callTime)
		defer cancel()
		procedure := slog.String("procedure", req.Spec().Procedure)
		c, refused := s.verify(ctx, req.Header().Get("Authorization"))
		if refused != nil {
			s.log.LogAttrs(ctx, slog.LevelWarn, "an agent's call was refused", procedure, slog.String("code", refused.Code().String()))
			return nil, refused
		}
		resp, err := next(context.WithValue(ctx, callerKey{}, c), req)
		if err != nil {
			told := s.answer(ctx, err)
			s.log.LogAttrs(ctx, slog.LevelInfo, "agent call", procedure, slog.String("plugin", string(c.Agent)), slog.String("code", told.Code().String()))
			return nil, told
		}
		s.log.LogAttrs(ctx, slog.LevelInfo, "agent call", procedure, slog.String("plugin", string(c.Agent)), slog.String("code", "ok"))
		return resp, nil
	}
}

// errNoRefusal reports an answer to an intent that has neither the intent nor a refusal the contract
// knows. It is a fault of the core's, and says nothing of the intent.
var errNoRefusal = errors.New("the answer to an intent names no refusal")

// What an agent reads in an error: fixed texts.
var (
	errNoToken     = kernel.PublicText("the caller has no valid token")
	errMayNot      = kernel.PublicText("the caller may not do that")
	errNotNow      = kernel.PublicText("the agent may not call now")
	errMalformed   = kernel.PublicText("the request is malformed")
	errNoIntent    = kernel.PublicText("no such intent")
	errNotServed   = kernel.PublicText("this core runs without agent trading")
	errTooMany     = kernel.PublicText("too many calls")
	errUnavailable = kernel.PublicText("that can't be checked now")
)

// verify returns who the bearer token of the header proves.
func (s *toolsService) verify(ctx context.Context, header string) (agenttools.Caller, *connect.Error) {
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return agenttools.Caller{}, connect.NewError(connect.CodeUnauthenticated, errNoToken)
	}
	c, err := s.agents.VerifyAgent(ctx, strings.TrimSpace(header[len(prefix):]))
	switch {
	case err == nil:
		return c, nil
	case errors.Is(err, ErrNotAuthenticated):
		return agenttools.Caller{}, connect.NewError(connect.CodeUnauthenticated, errNoToken)
	case errors.Is(err, ErrNotAnAgent):
		return agenttools.Caller{}, connect.NewError(connect.CodePermissionDenied, errMayNot)
	}
	return agenttools.Caller{}, s.failed(ctx, err)
}

// answer returns what the agent is told of err.
func (s *toolsService) answer(ctx context.Context, err error) *connect.Error {
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return connect.NewError(connect.CodeUnimplemented, errNotServed)
	}
	if refused, ok := errors.AsType[*agenttools.NotNowError](err); ok {
		out := connect.NewError(connect.CodeFailedPrecondition, errNotNow)
		detail, bad := connect.NewErrorDetail(&agentv1.CallRefusal{Reason: reasons()[refused.Reason]})
		if bad != nil {
			return s.failed(ctx, bad)
		}
		out.AddDetail(detail)
		return out
	}
	if errors.Is(err, orchestration.ErrInvalidReview) {
		// The text says which part is over, and quotes nothing of it.
		return connect.NewError(connect.CodeInvalidArgument, kernel.PublicTextOf(err))
	}
	if errors.Is(err, orchestration.ErrReviewWritten) {
		return connect.NewError(connect.CodeAlreadyExists, kernel.PublicTextOf(err))
	}
	for _, c := range []struct {
		is   error
		code connect.Code
		text kernel.PublicText
	}{
		{agenttools.ErrMayNot, connect.CodePermissionDenied, errMayNot},
		{agenttools.ErrMalformed, connect.CodeInvalidArgument, errMalformed},
		{agenttools.ErrUnknownIntent, connect.CodeNotFound, errNoIntent},
		{agenttools.ErrTooMany, connect.CodeResourceExhausted, errTooMany},
	} {
		if errors.Is(err, c.is) {
			return connect.NewError(c.code, c.text)
		}
	}
	return s.failed(ctx, err)
}

// failed logs an error nothing tells the agent of, and says that the call may be made again.
func (s *toolsService) failed(ctx context.Context, err error) *connect.Error {
	s.log.LogAttrs(ctx, slog.LevelWarn, "an agent's call failed",
		slog.String("error", kernel.LogSafe(err, app.ErrNotKnown, errNoRefusal, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeUnavailable, errUnavailable)
}
