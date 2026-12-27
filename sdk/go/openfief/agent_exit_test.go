package openfief

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

// anyWake lets every wake be read and gives it a lasting time, none when it is zero.
type anyWake struct {
	agentv1connect.UnimplementedAgentToolsServiceHandler

	lasts time.Duration
}

func (a anyWake) GetWake(context.Context, *connect.Request[agentv1.GetWakeRequest]) (*connect.Response[agentv1.GetWakeResponse], error) {
	wake := &agentv1.Wake{}
	if a.lasts > 0 {
		wake.EndsAt = timestamppb.New(time.Now().Add(a.lasts))
	}
	return connect.NewResponse(&agentv1.GetWakeResponse{Wake: wake}), nil
}

type anyCaller struct{}

func (anyCaller) VerifyCore(context.Context, string) error { return nil }

// fromCore returns a request as the core sends it.
func fromCore[T any](msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer any")
	return req
}

// exitingAgent serves wake in wakes that last as long as lasts says, and returns its
// server. It closes exited instead of exiting.
func exitingAgent(t *testing.T, lasts time.Duration, exited chan<- struct{}, wake WakeFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(agentv1connect.NewAgentToolsServiceHandler(anyWake{lasts: lasts}))
	core := httptest.NewServer(mux)
	t.Cleanup(core.Close)
	svc := &agentService{
		wake:        wake,
		tools:       agentv1connect.NewAgentToolsServiceClient(core.Client(), core.URL),
		stopTimeout: 200 * time.Millisecond,
		exit:        func() { close(exited) },
	}
	agent := httptest.NewServer(newAgentServer("", svc, anyCaller{}).Handler)
	t.Cleanup(agent.Close)
	return agent
}

// TestAnAgentThatGoesOnExits: a WakeFunc that ignores the end of its context takes the
// process with it, whatever ended it: a stop, also when the core gave up waiting for the
// answer, the wake's time, or a stream that broke, as when the core restarts.
func TestAnAgentThatGoesOnExits(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		lasts time.Duration
		end   func(t *testing.T, client agentv1connect.AgentServiceClient, breakStream func())
	}{
		"a stop": {0, func(t *testing.T, client agentv1connect.AgentServiceClient, _ func()) {
			t.Helper()
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer cancel()
			if _, err := client.Stop(ctx, fromCore(&agentv1.StopRequest{WakeId: "w-1"})); err == nil {
				t.Error("Stop answered while the wake still ran")
			}
		}},
		"its time":        {50 * time.Millisecond, func(*testing.T, agentv1connect.AgentServiceClient, func()) {}},
		"a broken stream": {0, func(_ *testing.T, _ agentv1connect.AgentServiceClient, breakStream func()) { breakStream() }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			release := make(chan struct{})
			exited := make(chan struct{})
			agent := exitingAgent(t, tt.lasts, exited, func(context.Context, *Wake) error { <-release; return nil })
			client := agentv1connect.NewAgentServiceClient(agent.Client(), agent.URL)
			t.Cleanup(func() { close(release) }) // before the servers close, which wait for the wake
			ctx, breakStream := context.WithCancel(t.Context())
			defer breakStream()
			stream, err := client.Wake(ctx, fromCore(&agentv1.WakeRequest{WakeId: "w-1"}))
			if err != nil || !stream.Receive() {
				t.Fatalf("Wake: %v, %v", err, stream.Err())
			}
			tt.end(t, client, breakStream)
			<-exited
		})
	}
}

// TestAnAgentThatReturnsInTimeStays: neither a wake that is done nor one that heeds the
// end of its time ends the process, and the next wake runs.
func TestAnAgentThatReturnsInTimeStays(t *testing.T) {
	t.Parallel()
	exited := make(chan struct{})
	agent := exitingAgent(t, 50*time.Millisecond, exited, func(ctx context.Context, w *Wake) error {
		if w.id == "w-done" {
			return nil
		}
		<-ctx.Done()
		return ctx.Err()
	})
	client := agentv1connect.NewAgentServiceClient(agent.Client(), agent.URL)
	for _, id := range []string{"w-done", "w-late", "w-done"} {
		stream, err := client.Wake(t.Context(), fromCore(&agentv1.WakeRequest{WakeId: id}))
		if err != nil || !stream.Receive() || stream.Receive() || (stream.Err() == nil) != (id == "w-done") {
			t.Fatalf("wake %s: %v, %v", id, err, stream.Err())
		}
	}
	select {
	case <-exited:
		t.Error("the agent exited")
	case <-time.After(400 * time.Millisecond): // twice the time a wake has to return
	}
}
