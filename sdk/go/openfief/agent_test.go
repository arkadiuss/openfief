package openfief_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
	"github.com/arkadiuss/openfief/sdk/go/openfief/agenttest"
)

// synthetic is an instrument that doesn't exist.
func synthetic() *agentv1.Instrument {
	return &agentv1.Instrument{Isin: "XX0000000001", Symbol: "SYN"}
}

func money(amount string) *agentv1.Money {
	return &agentv1.Money{Amount: amount, Currency: "PLN"}
}

// newIntent is a well-formed intent.
func newIntent(id string) *openfief.NewIntent {
	return &openfief.NewIntent{
		ID: id, Instrument: synthetic(), Side: agentv1.Side_SIDE_BUY, Quantity: "2",
		LimitPrice: money("10.50"), ThesisVersion: 1,
	}
}

// TestAgentWakeCallsTheCore runs one wake that makes every call, over HTTP, and
// checks that each reaches the core in that wake and brings its answer back.
func TestAgentWakeCallsTheCore(t *testing.T) {
	t.Parallel()
	setup := agenttest.Setup{
		Fief: &agentv1.Fief{
			Instruments: []*agentv1.Instrument{synthetic()},
			Limits: &agentv1.FiefLimits{
				Sides: []agentv1.Side{agentv1.Side_SIDE_BUY}, MaxBuy: money("800"), PriceBandPercent: "5",
				RateLimit:   &agentv1.RateLimit{MaxIntents: 20, Window: durationpb.New(time.Hour)},
				MinTurnover: money("0"), DrawdownLimitPercent: "20",
			},
		},
		Thesis: &agentv1.Thesis{Version: 1, Statement: "A synthetic thesis."},
		Prices: map[string][]*agentv1.DailyPrice{"XX0000000001": {
			{Date: "2026-01-05", Close: money("10")}, {Date: "2026-01-06", Close: money("11")},
		}},
	}
	expires := time.Date(2026, time.January, 7, 16, 0, 0, 0, time.UTC)
	core := agenttest.NewCore(t, setup, func(ctx context.Context, w *openfief.Wake) error {
		if got := w.Details().GetCause(); got != agentv1.WakeCause_WAKE_CAUSE_SCHEDULE {
			t.Errorf("cause = %v, want the schedule", got)
		}
		readsWhatItIsTold(ctx, t, w, &setup)
		tradesAndWithdraws(ctx, t, w, expires)
		return nil
	})
	if err := core.Run(t.Context(), &agentv1.Wake{Cause: agentv1.WakeCause_WAKE_CAUSE_SCHEDULE}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []*agentv1.SubmitIntentRequest{{
		WakeId: "wake-1", IntentId: "a-1", Instrument: synthetic(), Side: agentv1.Side_SIDE_BUY, Quantity: "2",
		LimitPrice: money("10.50"), ThesisVersion: 1, ExpiresAt: timestamppb.New(expires),
	}}
	if diff := cmp.Diff(want, core.Sent(), protocmp.Transform()); diff != "" {
		t.Errorf("sent (-want +got):\n%s", diff)
	}
}

// readsWhatItIsTold checks the calls that change nothing.
func readsWhatItIsTold(ctx context.Context, t *testing.T, w *openfief.Wake, setup *agenttest.Setup) {
	t.Helper()
	fief, err := w.Fief(ctx)
	if diff := cmp.Diff(setup.Fief, fief, protocmp.Transform()); err != nil || diff != "" {
		t.Errorf("Fief: %v (-want +got):\n%s", err, diff)
	}
	thesis, err := w.Thesis(ctx)
	if diff := cmp.Diff(setup.Thesis, thesis, protocmp.Transform()); err != nil || diff != "" {
		t.Errorf("Thesis: %v (-want +got):\n%s", err, diff)
	}
	prices, err := w.Prices(ctx, synthetic(), "2026-01-06", "2026-01-06")
	if diff := cmp.Diff(setup.Prices["XX0000000001"][1:], prices, protocmp.Transform()); err != nil || diff != "" {
		t.Errorf("Prices: %v (-want +got):\n%s", err, diff)
	}
}

// tradesAndWithdraws checks the calls about an intent, a-1.
func tradesAndWithdraws(ctx context.Context, t *testing.T, w *openfief.Wake, expires time.Time) {
	t.Helper()
	in := newIntent("a-1")
	in.ExpiresAt = expires
	if got, err := w.Submit(ctx, in); err != nil || got.GetStatus() != agentv1.IntentStatus_INTENT_STATUS_RESERVED {
		t.Errorf("Submit = %v, %v; want it reserved", got, err)
	}
	if open, err := w.OpenIntents(ctx); err != nil || len(open) != 1 || open[0].GetId() != "a-1" {
		t.Errorf("OpenIntents = %v, %v; want a-1", open, err)
	}
	if _, err := w.Withdraw(ctx, "a-1"); err != nil {
		t.Errorf("Withdraw: %v", err)
	}
	if got, err := w.Intent(ctx, "a-1"); err != nil || got.GetEndReason() != agentv1.IntentEndReason_INTENT_END_REASON_WITHDRAWN {
		t.Errorf("Intent = %v, %v; want it withdrawn", got, err)
	}
}

// TestSubmitRefused: an intent the core didn't take is an IntentRefusedError
// that says why, and one a rule denied is not an error.
func TestSubmitRefused(t *testing.T) {
	t.Parallel()
	setup := agenttest.Setup{Verdict: func(req *agentv1.SubmitIntentRequest) *agentv1.SubmitIntentResponse {
		in := agenttest.Taken(req, agentv1.IntentStatus_INTENT_STATUS_REJECTED)
		in.DeniedBy = []string{"price-band"}
		return &agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Intent{Intent: in}}
	}}
	core := agenttest.NewCore(t, setup, func(ctx context.Context, w *openfief.Wake) error {
		got, err := w.Submit(ctx, newIntent("a-1"))
		if err != nil || len(got.GetDeniedBy()) != 1 {
			t.Errorf("Submit = %v, %v; want the intent with the rule that denied it", got, err)
		}
		_, err = w.Submit(ctx, newIntent("a-1"))
		if refused, ok := errors.AsType[*openfief.IntentRefusedError](err); !ok || refused.Refusal != agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN {
			t.Errorf("Submit under a taken ID = %v, want the refusal", err)
		}
		return nil
	})
	if err := core.Run(t.Context(), nil); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

// TestAgentStartsNothingTheCoreRefuses: a wake the core lets the agent not read,
// since it is over, never reaches the agent's own code.
func TestAgentStartsNothingTheCoreRefuses(t *testing.T) {
	t.Parallel()
	core := agenttest.NewCore(t, agenttest.Setup{}, func(context.Context, *openfief.Wake) error {
		t.Error("the agent worked on a wake it couldn't read")
		return nil
	})
	core.Refuse(agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER)
	if err := core.Run(t.Context(), nil); connect.CodeOf(err) != connect.CodeAborted {
		t.Errorf("Run = %v, want ABORTED", err)
	}
}

// TestCallRefusal: an agent can tell why the core refuses its calls.
func TestCallRefusal(t *testing.T) {
	t.Parallel()
	var core *agenttest.Core
	core = agenttest.NewCore(t, agenttest.Setup{}, func(ctx context.Context, w *openfief.Wake) error {
		core.Refuse(agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED)
		_, err := w.Fief(ctx)
		if got, ok := openfief.CallRefusal(err); !ok || got != agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED {
			t.Errorf("CallRefusal(%v) = %v, %v; want the kill", err, got, ok)
		}
		core.Refuse(agentv1.CallRefusalReason_CALL_REFUSAL_REASON_UNSPECIFIED)
		_, err = w.Intent(ctx, "never-sent")
		if _, ok := openfief.CallRefusal(err); ok || connect.CodeOf(err) != connect.CodeNotFound {
			t.Errorf("CallRefusal(%v) = true, want a plain NOT_FOUND", err)
		}
		return nil
	})
	if err := core.Run(t.Context(), nil); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

// TestStopEndsTheWake: Stop answers once the agent's code has returned, and the
// wake ends as a failed one.
func TestStopEndsTheWake(t *testing.T) {
	t.Parallel()
	awake, returned := make(chan struct{}), make(chan struct{})
	core := agenttest.NewCore(t, agenttest.Setup{}, func(ctx context.Context, _ *openfief.Wake) error {
		close(awake)
		<-ctx.Done()
		close(returned)
		return ctx.Err()
	})
	ran := make(chan error, 1)
	go func() { ran <- core.Run(t.Context(), nil) }()
	<-awake
	if err := core.Stop(t.Context()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	select {
	case <-returned:
	default:
		t.Error("Stop answered before the agent's code returned")
	}
	if err := <-ran; connect.CodeOf(err) != connect.CodeCanceled {
		t.Errorf("Run = %v, want CANCELED", err)
	}
}

// TestAgentEndsItsWakeWithItsTime: the context ends when the wake's time is up.
func TestAgentEndsItsWakeWithItsTime(t *testing.T) {
	t.Parallel()
	core := agenttest.NewCore(t, agenttest.Setup{}, func(ctx context.Context, _ *openfief.Wake) error {
		<-ctx.Done()
		return ctx.Err()
	})
	wake := &agentv1.Wake{EndsAt: timestamppb.New(time.Now().Add(100 * time.Millisecond))}
	if err := core.Run(t.Context(), wake); connect.CodeOf(err) != connect.CodeUnknown {
		t.Errorf("Run = %v, want a failed wake", err)
	}
}

// testAgent is a client of a served agent.
type testAgent struct {
	agentv1connect.AgentServiceClient
}

// agentServer serves wake over HTTP/1.1 and HTTP/2 to a core that lets every wake
// be read, and returns a client of it that speaks one of them.
func agentServer(t *testing.T, http2 bool, wake openfief.WakeFunc) testAgent {
	t.Helper()
	core := httptest.NewServer(muxOf(agentv1connect.NewAgentToolsServiceHandler(readableWake{})))
	t.Cleanup(core.Close)
	srv := openfief.NewAgentServer("", wake, agentv1connect.NewAgentToolsServiceClient(core.Client(), core.URL), fakeVerifier{})
	agent := httptest.NewUnstartedServer(srv.Handler)
	agent.Config.Protocols, agent.Config.ReadTimeout = srv.Protocols, readTimeout
	agent.Start()
	t.Cleanup(agent.Close)
	var p http.Protocols
	p.SetHTTP1(!http2)
	p.SetUnencryptedHTTP2(http2)
	return testAgent{agentv1connect.NewAgentServiceClient(&http.Client{Transport: &http.Transport{Protocols: &p}}, agent.URL)}
}

// asCore returns a request with the core's token.
func asCore[T any](msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+coreToken)
	return req
}

// TestAgentEndsAWakeWhoseStreamBroke: when the core is gone, so is the wake.
func TestAgentEndsAWakeWhoseStreamBroke(t *testing.T) {
	t.Parallel()
	for _, http2 := range []bool{false, true} {
		ended := make(chan struct{})
		client := agentServer(t, http2, func(ctx context.Context, _ *openfief.Wake) error {
			<-ctx.Done()
			close(ended)
			return ctx.Err()
		})
		ctx, cancel := context.WithCancel(t.Context())
		stream, err := client.Wake(ctx, asCore(&agentv1.WakeRequest{WakeId: "w-1"}))
		if err != nil {
			t.Fatalf("Wake: %v", err)
		}
		if !stream.Receive() {
			t.Fatalf("the agent didn't awake: %v", stream.Err())
		}
		cancel()
		<-ended
	}
}

// TestAgentHasOneWakeAtATime: another wake is refused while one runs, and a stop
// of another touches neither. After the first, a new one runs.
func TestAgentHasOneWakeAtATime(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	client := agentServer(t, true, func(ctx context.Context, _ *openfief.Wake) error {
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	first := awake(t, client, "w-1")
	for _, id := range []string{"w-2", "w-1"} {
		if err := wakeError(t, client, id); connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Errorf("wake %s beside w-1 = %v, want FAILED_PRECONDITION", id, err)
		}
	}
	if _, err := client.Stop(t.Context(), asCore(&agentv1.StopRequest{WakeId: "w-2"})); err != nil {
		t.Errorf("Stop of a wake that doesn't run: %v", err)
	}
	close(release)
	if ended := !first.Receive(); !ended || first.Err() != nil {
		t.Errorf("the first wake ended with %v, want it done", first.Err())
	}
	if err := wakeError(t, client, "w-3"); err != nil {
		t.Errorf("a wake after the first = %v, want it done", err)
	}
}

// awake wakes the agent and returns the wake's stream once the agent is awake.
func awake(t *testing.T, client testAgent, id string) *connect.ServerStreamForClient[agentv1.WakeResponse] {
	t.Helper()
	stream, err := client.Wake(t.Context(), asCore(&agentv1.WakeRequest{WakeId: id}))
	if err != nil {
		t.Fatalf("wake %s: %v", id, err)
	}
	if !stream.Receive() {
		t.Fatalf("wake %s: the agent didn't awake: %v", id, stream.Err())
	}
	return stream
}

// wakeError wakes the agent and returns how the wake ended.
func wakeError(t *testing.T, client testAgent, id string) error {
	t.Helper()
	stream, err := client.Wake(t.Context(), asCore(&agentv1.WakeRequest{WakeId: id}))
	if err != nil {
		return err //nolint:wrapcheck // the test reads its code
	}
	for stream.Receive() { // One message; the end is what counts.
	}
	return stream.Err() //nolint:wrapcheck // the test reads its code
}

// TestAgentServerIsForTheCoreOnly: no one but the core wakes or stops an agent.
func TestAgentServerIsForTheCoreOnly(t *testing.T) {
	t.Parallel()
	client := agentServer(t, true, func(context.Context, *openfief.Wake) error {
		t.Error("a stranger woke the agent")
		return nil
	})
	stream, err := client.Wake(t.Context(), connect.NewRequest(&agentv1.WakeRequest{WakeId: "w-1"}))
	if err == nil {
		stream.Receive()
		err = stream.Err()
	}
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("Wake without a token = %v, want UNAUTHENTICATED", err)
	}
	if _, err := client.Stop(t.Context(), connect.NewRequest(&agentv1.StopRequest{WakeId: "w-1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("Stop without a token = %v, want UNAUTHENTICATED", err)
	}
}

// TestAgentCallsNeedAWake: a call that names no wake is malformed.
func TestAgentCallsNeedAWake(t *testing.T) {
	t.Parallel()
	client := agentServer(t, true, func(context.Context, *openfief.Wake) error { return nil })
	if err := wakeError(t, client, ""); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("Wake = %v, want INVALID_ARGUMENT", err)
	}
	if _, err := client.Stop(t.Context(), asCore(&agentv1.StopRequest{})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("Stop = %v, want INVALID_ARGUMENT", err)
	}
}

// secret is what an agent of TestAWakesTextStaysInTheAgent knows.
const secret = "synthetic-secret"

var errAgentKnows = errors.New("the agent holds " + secret)

// TestAWakesTextStaysInTheAgent checks that neither the core nor a log gets a word
// of what an agent's error or panic says, nor an intent's ID (GR-12). It isn't
// parallel: it takes the process's logger.
//
//nolint:paralleltest // it replaces slog's default logger
func TestAWakesTextStaysInTheAgent(t *testing.T) {
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })
	ends := map[string]openfief.WakeFunc{
		"an error":         func(context.Context, *openfief.Wake) error { return errAgentKnows },
		"a panic":          func(context.Context, *openfief.Wake) error { panic("I hold " + secret) },
		"a refused intent": func(ctx context.Context, w *openfief.Wake) error { return submitTwice(ctx, w, secret) },
	}
	for name, wake := range ends {
		err := agenttest.NewCore(t, agenttest.Setup{}, wake).Run(t.Context(), nil)
		if connect.CodeOf(err) != connect.CodeUnknown || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: Run = %v, want a failed wake that says no more", name, err)
		}
	}
	if got := logged.String(); strings.Contains(got, secret) || strings.Count(got, "a wake failed") != len(ends) {
		t.Errorf("logged\n%s\nwant one line a wake and nothing the agent wrote", got)
	}
}

// submitTwice sends one intent twice and returns the refusal of the second.
func submitTwice(ctx context.Context, w *openfief.Wake, id string) error {
	_, first := w.Submit(ctx, newIntent(id))
	_, second := w.Submit(ctx, newIntent(id))
	return errors.Join(first, second)
}
