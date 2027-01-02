package openfief

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

// agentStopTimeout is how long a WakeFunc may take to return once its context has
// ended, for whatever reason, before the agent's process exits. It is shorter than
// the core waits for a stop's answer.
const agentStopTimeout = 10 * time.Second

// What an agent tells the core when it doesn't do what it was asked: fixed
// texts, since an agent's own could hold what it knows of the owner (GR-12).
var (
	errNoWakeID    = errors.New("wake_id is required")
	errWakeRunning = errors.New("the agent already works on a wake")
	errWakeNotRead = errors.New("the agent couldn't read its wake")
	errWakeFailed  = errors.New("the wake failed")
	errWakeStopped = errors.New("the wake was stopped")
)

// errWakePanicked stands for a panic of a WakeFunc, whose value is dropped.
var errWakePanicked = errors.New("the agent panicked")

// WakeFunc is an agent's work in one wake. It ends the wake by returning: with
// nil when it is done and an error when it failed. Its context ends when the
// core stops the wake, when the wake's time is up, when the stream to the core
// breaks and when the plugin shuts down. It must then return soon, together with
// every goroutine it started: the process exits when it hasn't 10 seconds later,
// since a stopped agent must not go on, and one that hangs takes no other wake.
// The error's text goes nowhere: neither the core nor a log gets more than its
// kind (LogSafe).
type WakeFunc func(ctx context.Context, w *Wake) error

// ServeAgent serves the agent contract (D-253) to the core until ctx is done,
// the way ServeConnector serves a connector, and runs wake for each wake, one at
// a time. A wake that runs when ctx is done is ended.
func ServeAgent(ctx context.Context, wake WakeFunc) error {
	addr, err := ListenAddress()
	if err != nil {
		return err
	}
	coreURL, err := CoreURL()
	if err != nil {
		return err
	}
	v, err := NewCoreVerifier()
	if err != nil {
		return err
	}
	tools := agentv1connect.NewAgentToolsServiceClient(CoreHTTPClient(TokenFile{}), coreURL)
	return withTelemetry(ctx, func() error {
		srv := NewAgentServer(addr, wake, tools, v)
		srv.BaseContext = func(net.Listener) context.Context { return ctx }
		return serveUntilDone(ctx, srv)
	})
}

// NewAgentServer returns a server on addr, such as ListenAddress gives, that
// serves the agent contract to the core only (RequireCore) and runs wake for each
// wake, with tools as the core's side of the contract. ServeAgent is the same
// with what the plugin's environment holds. Like NewConnectorServer it speaks
// HTTP/1.1 and HTTP/2 without TLS and bounds how long a request may take to
// arrive, but not how long a wake may take.
func NewAgentServer(addr string, wake WakeFunc, tools agentv1connect.AgentToolsServiceClient, v CoreVerifier) *http.Server {
	return newAgentServer(addr, &agentService{wake: wake, tools: tools, stopTimeout: agentStopTimeout, exit: func() { os.Exit(1) }}, v)
}

func newAgentServer(addr string, svc *agentService, v CoreVerifier) *http.Server {
	path, h := agentv1connect.NewAgentServiceHandler(svc, connect.WithReadMaxBytes(MaxMessageBytes))
	return newCoreServer(addr, path, h, v)
}

// agentService runs an agent's wakes, one at a time.
type agentService struct {
	wake  WakeFunc
	tools agentv1connect.AgentToolsServiceClient
	// stopTimeout is how long a wake may still run before exit once its context ended.
	stopTimeout time.Duration
	exit        func()

	mu      sync.Mutex
	running *runningWake
}

// runningWake is the wake an agent works on.
type runningWake struct {
	id string
	// stop ends the wake's context.
	stop context.CancelCauseFunc
	// ended is closed once the WakeFunc has returned.
	ended chan struct{}
}

// Wake reads the wake from the core, says that the agent is awake and runs it.
func (s *agentService) Wake(ctx context.Context, req *connect.Request[agentv1.WakeRequest], stream *connect.ServerStream[agentv1.WakeResponse]) error {
	id := req.Msg.GetWakeId()
	if id == "" {
		return refusal(connect.CodeInvalidArgument, errNoWakeID)
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	run := &runningWake{id: id, stop: stop, ended: make(chan struct{})}
	if !s.start(run) {
		return refusal(connect.CodeFailedPrecondition, errWakeRunning)
	}
	defer s.end(run)

	resp, err := s.tools.GetWake(ctx, connect.NewRequest(&agentv1.GetWakeRequest{WakeId: id}))
	if err != nil {
		logWake(ctx, "the agent couldn't read its wake", err)
		return refusal(connect.CodeAborted, errWakeNotRead)
	}
	if stream.Send(&agentv1.WakeResponse{}) != nil {
		return refusal(connect.CodeCanceled, errWakeStopped)
	}
	err = s.work(ctx, &Wake{id: id, details: resp.Msg.GetWake(), last: resp.Msg.GetLastReview(), tools: s.tools})
	if err == nil {
		return nil
	}
	logWake(ctx, "a wake failed", err)
	if errors.Is(context.Cause(ctx), errWakeStopped) {
		return refusal(connect.CodeCanceled, errWakeStopped)
	}
	return refusal(connect.CodeUnknown, errWakeFailed)
}

// Stop ends the wake's context and answers once its WakeFunc has returned. One
// that doesn't return in time takes the process with it (exitUnless), also when the
// core no longer waits.
func (s *agentService) Stop(ctx context.Context, req *connect.Request[agentv1.StopRequest]) (*connect.Response[agentv1.StopResponse], error) {
	id := req.Msg.GetWakeId()
	if id == "" {
		return nil, refusal(connect.CodeInvalidArgument, errNoWakeID)
	}
	s.mu.Lock()
	run := s.running
	s.mu.Unlock()
	if run == nil || run.id != id {
		return connect.NewResponse(&agentv1.StopResponse{}), nil
	}
	run.stop(errWakeStopped)
	select {
	case <-run.ended:
		return connect.NewResponse(&agentv1.StopResponse{}), nil
	case <-ctx.Done():
		return nil, refusal(connect.CodeCanceled, errWakeStopped)
	}
}

// exitUnless ends the process when the WakeFunc hasn't returned, which closes
// returned, stopTimeout from now: the kubelet starts the agent anew, with no wake.
func (s *agentService) exitUnless(returned <-chan struct{}) {
	timer := time.NewTimer(s.stopTimeout)
	defer timer.Stop()
	select {
	case <-returned:
	case <-timer.C:
		slog.Error("a wake that is over still runs: the agent exits")
		s.exit()
	}
}

// work runs the agent's WakeFunc until the wake's time is up at most. Whatever ends
// its context, the WakeFunc has to return soon after (exitUnless). A panic fails the
// wake: its value, which may quote anything, is dropped.
func (s *agentService) work(ctx context.Context, w *Wake) (err error) {
	defer func() {
		if recover() != nil {
			err = errWakePanicked
		}
	}()
	if ends := w.details.GetEndsAt(); ends != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, ends.AsTime())
		defer cancel()
	}
	returned := make(chan struct{})
	defer close(returned)
	defer context.AfterFunc(ctx, func() { s.exitUnless(returned) })()
	return s.wake(ctx, w)
}

// start makes run the running wake, unless there is one.
func (s *agentService) start(run *runningWake) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running != nil {
		return false
	}
	s.running = run
	return true
}

// end says that nothing of run runs any more.
func (s *agentService) end(run *runningWake) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = nil
	close(run.ended)
}

// refusal is the error the core gets, with one of the fixed texts above.
func refusal(code connect.Code, text error) *connect.Error { return connect.NewError(code, text) }

// logWake logs msg with the kind of err alone: its text may quote what the agent
// knows or wrote (GR-12).
func logWake(ctx context.Context, msg string, err error) {
	args := []any{"error", LogSafe(err, errWakePanicked, context.Canceled, context.DeadlineExceeded)}
	if ce, ok := errors.AsType[*connect.Error](err); ok {
		args = append(args, "code", ce.Code().String())
	}
	slog.ErrorContext(ctx, msg, args...)
}

// Wake is one wake of an agent, with the calls the agent may make in it. The core
// refuses each of them once the wake is over (CallRefusal).
type Wake struct {
	id      string
	details *agentv1.Wake
	last    *agentv1.WrittenReview
	tools   agentv1connect.AgentToolsServiceClient
}

// Details says why the agent was woken and what happened since.
func (w *Wake) Details() *agentv1.Wake { return w.details }

// LastReview returns the latest review that this install wrote of its fief, nil before the first:
// where the agent starts from (D-298).
func (w *Wake) LastReview() *agentv1.WrittenReview { return w.last }

// WriteReview writes the wake's review, which an agent ends a wake with (D-298). A wake has one:
// the same one again succeeds, so a call whose answer got lost is made again, and another one
// fails. One over a limit of the contract fails with a text that says which part.
func (w *Wake) WriteReview(ctx context.Context, r *agentv1.Review) error {
	if _, err := w.tools.WriteReview(ctx, connect.NewRequest(&agentv1.WriteReviewRequest{WakeId: w.id, Review: r})); err != nil {
		return fmt.Errorf("write a review: %w", err)
	}
	return nil
}

// Fief returns the agent's fief as it is now.
func (w *Wake) Fief(ctx context.Context) (*agentv1.Fief, error) {
	resp, err := w.tools.GetFief(ctx, connect.NewRequest(&agentv1.GetFiefRequest{WakeId: w.id}))
	if err != nil {
		return nil, fmt.Errorf("get the fief: %w", err)
	}
	return resp.Msg.GetFief(), nil
}

// Thesis returns the latest version of the thesis the agent works on.
func (w *Wake) Thesis(ctx context.Context) (*agentv1.Thesis, error) {
	resp, err := w.tools.GetThesis(ctx, connect.NewRequest(&agentv1.GetThesisRequest{WakeId: w.id}))
	if err != nil {
		return nil, fmt.Errorf("get the thesis: %w", err)
	}
	return resp.Msg.GetThesis(), nil
}

// Prices returns the daily closes of an instrument the fief may buy or holds,
// from one day to another ("YYYY-MM-DD"), oldest first.
func (w *Wake) Prices(ctx context.Context, instrument *agentv1.Instrument, from, to string) ([]*agentv1.DailyPrice, error) {
	resp, err := w.tools.ListPrices(ctx, connect.NewRequest(&agentv1.ListPricesRequest{
		WakeId: w.id, Instrument: instrument, From: from, To: to,
	}))
	if err != nil {
		return nil, fmt.Errorf("list prices: %w", err)
	}
	return resp.Msg.GetPrices(), nil
}

// NewIntent is an intent an agent sends. The fields are those of
// agentv1.SubmitIntentRequest.
type NewIntent struct {
	ID         string
	Instrument *agentv1.Instrument
	Side       agentv1.Side
	// Quantity is a decimal string, such as "3".
	Quantity      string
	LimitPrice    *agentv1.Money
	ThesisVersion int32
	// ExpiresAt is when the intent ends; the zero time is the close of the
	// trading session it is meant for.
	ExpiresAt time.Time
}

// IntentRefusedError reports an intent the core didn't take, and of which it
// keeps nothing.
type IntentRefusedError struct {
	Refusal agentv1.IntentRefusal
}

// Error names the refusal.
func (e *IntentRefusedError) Error() string { return "the intent was refused: " + e.Refusal.String() }

// Submit asks to trade and returns the intent with the rules' verdict, which may
// be INTENT_STATUS_REJECTED. An intent that wasn't taken is an
// *IntentRefusedError. After any other error, such as UNAVAILABLE, the agent can't
// know whether it was. Submit doesn't try again by itself: the agent sends the
// same intent again, under the same ID, and INTENT_REFUSAL_ID_TAKEN then says that
// it was. Under another ID it could become a second order.
func (w *Wake) Submit(ctx context.Context, in *NewIntent) (*agentv1.Intent, error) {
	msg := &agentv1.SubmitIntentRequest{
		WakeId: w.id, IntentId: in.ID, Instrument: in.Instrument, Side: in.Side, Quantity: in.Quantity,
		LimitPrice: in.LimitPrice, ThesisVersion: in.ThesisVersion,
	}
	if !in.ExpiresAt.IsZero() {
		msg.ExpiresAt = timestamppb.New(in.ExpiresAt)
	}
	resp, err := w.tools.SubmitIntent(ctx, connect.NewRequest(msg))
	if err != nil {
		return nil, fmt.Errorf("submit an intent: %w", err)
	}
	if intent := resp.Msg.GetIntent(); intent != nil {
		return intent, nil
	}
	return nil, &IntentRefusedError{Refusal: resp.Msg.GetRefusal()}
}

// Intent returns one of the agent's intents with its fills.
func (w *Wake) Intent(ctx context.Context, id string) (*agentv1.Intent, error) {
	resp, err := w.tools.GetIntent(ctx, connect.NewRequest(&agentv1.GetIntentRequest{WakeId: w.id, IntentId: id}))
	if err != nil {
		return nil, fmt.Errorf("get an intent: %w", err)
	}
	return resp.Msg.GetIntent(), nil
}

// OpenIntents returns every intent of the agent that may still be filled, also
// those of earlier wakes, the latest first.
func (w *Wake) OpenIntents(ctx context.Context) ([]*agentv1.Intent, error) {
	var (
		out  []*agentv1.Intent
		page string
	)
	for {
		resp, err := w.tools.ListIntents(ctx, connect.NewRequest(&agentv1.ListIntentsRequest{
			WakeId: w.id, OpenOnly: true, PageSize: maxIntentPage, PageToken: page,
		}))
		if err != nil {
			return nil, fmt.Errorf("list intents: %w", err)
		}
		out = append(out, resp.Msg.GetIntents()...)
		if page = resp.Msg.GetNextPageToken(); page == "" {
			return out, nil
		}
	}
}

// maxIntentPage is the most intents a page may hold.
const maxIntentPage = 100

// Withdraw takes back an intent that isn't filled yet and returns it as it is
// then.
func (w *Wake) Withdraw(ctx context.Context, id string) (*agentv1.Intent, error) {
	resp, err := w.tools.WithdrawIntent(ctx, connect.NewRequest(&agentv1.WithdrawIntentRequest{WakeId: w.id, IntentId: id}))
	if err != nil {
		return nil, fmt.Errorf("withdraw an intent: %w", err)
	}
	return resp.Msg.GetIntent(), nil
}

// CallRefusal returns why the core refused a call of a Wake, and whether err
// says so. No call of the same wake will succeed after one.
func CallRefusal(err error) (agentv1.CallRefusalReason, bool) {
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok || ce.Code() != connect.CodeFailedPrecondition {
		return agentv1.CallRefusalReason_CALL_REFUSAL_REASON_UNSPECIFIED, false
	}
	for _, d := range ce.Details() {
		if v, err := d.Value(); err == nil {
			if r, ok := v.(*agentv1.CallRefusal); ok {
				return r.GetReason(), true
			}
		}
	}
	return agentv1.CallRefusalReason_CALL_REFUSAL_REASON_UNSPECIFIED, false
}
