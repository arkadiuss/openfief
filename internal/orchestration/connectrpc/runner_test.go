package connectrpc_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/connectrpc"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

var errSecret = errors.New("the owner's secret plan")

type sent = connect.ServerStream[agentv1.WakeResponse]

// agent is an agent's side of the contract, which does what the test says.
type agent struct {
	wake  func(ctx context.Context, out *sent) error
	stop  func() error
	asked atomic.Int32
	token atomic.Value
}

func (a *agent) Wake(ctx context.Context, req *connect.Request[agentv1.WakeRequest], out *sent) error {
	a.token.Store(req.Header().Get("Authorization") + " " + req.Msg.GetWakeId())
	return a.wake(ctx, out)
}

func (a *agent) Stop(_ context.Context, req *connect.Request[agentv1.StopRequest]) (*connect.Response[agentv1.StopResponse], error) {
	a.asked.Add(1)
	a.token.Store(req.Header().Get("Authorization") + " " + req.Msg.GetWakeId())
	if err := a.stop(); err != nil {
		return nil, err
	}
	return connect.NewResponse(&agentv1.StopResponse{}), nil
}

// tokens gives each instance a token of its name.
type tokens struct{}

func (tokens) TokenFor(_ context.Context, instance string) (string, error) {
	return "for-" + instance, nil
}

// inProcess serves requests without a network, so that a test's time may be made up.
type inProcess struct{ h http.Handler }

func (p inProcess) Do(req *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, req)
	return w.Result(), req.Context().Err()
}

func (a *agent) handler() http.Handler {
	_, h := agentv1connect.NewAgentServiceHandler(a)
	return h
}

// runner calls the agent over a server.
func (a *agent) runner(t *testing.T) *connectrpc.Runner {
	t.Helper()
	server := httptest.NewServer(a.handler())
	t.Cleanup(server.Close)
	return connectrpc.New(server.Client(), at(server.URL, nil), tokens{})
}

func at(url string, err error) connectrpc.Address {
	return func(context.Context, fiefsapp.AgentID) (string, error) { return url, err }
}

func wake() *app.Wake { return &app.Wake{ID: 7, Name: "wake-1", Agent: "agent-1"} }

func says(times int, end error) func(context.Context, *sent) error {
	return func(_ context.Context, out *sent) error {
		for range times {
			if err := out.Send(&agentv1.WakeResponse{}); err != nil {
				return err //nolint:wrapcheck // a test's agent
			}
		}
		return end
	}
}

// TestHowAWakeEnds has agents end a wake in each way. The core says who it is and the wake's name
// alone, and nothing an agent says of a failure is in the error.
func TestHowAWakeEnds(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		wake  func(context.Context, *sent) error
		awake int
		want  error
	}{
		"done":                   {wake: says(1, nil), awake: 1},
		"failed":                 {wake: says(1, errSecret), awake: 1, want: connectrpc.ErrFailed},
		"never awake":            {wake: says(0, nil), want: connectrpc.ErrNotAwake},
		"couldn't read its wake": {wake: says(0, connect.NewError(connect.CodeAborted, errSecret)), want: connectrpc.ErrNotAwake},
		"awake twice":            {wake: says(2, nil), awake: 1, want: connectrpc.ErrSaysTooMuch},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, awake := &agent{wake: tc.wake}, 0
			err := a.runner(t).Run(t.Context(), wake(), func() { awake++ })
			if !errors.Is(err, tc.want) || awake != tc.awake {
				t.Errorf("the wake ended with %v, awake %d times, want %v and %d", err, awake, tc.want, tc.awake)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("the error has the agent's text: %v", err)
			}
			if got := a.token.Load(); got != "Bearer for-agent-1 wake-1" {
				t.Errorf("the agent was called with %q", got)
			}
		})
	}
}

// TestAWakeReturnsWithItsContext has an agent that goes on, whether it is awake, sends without end
// or was never heard of: Run returns as its context ends, and the agent's call ends too.
func TestAWakeReturnsWithItsContext(t *testing.T) {
	t.Parallel()
	for name, first := range map[string]int{"awake": 1, "silent": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ended := make(chan struct{})
			called := make(chan struct{})
			a := &agent{wake: func(ctx context.Context, out *sent) error {
				defer close(ended)
				err := says(first, nil)(ctx, out)
				close(called)
				<-ctx.Done()
				return errors.Join(err, ctx.Err())
			}}
			ctx, cancel := context.WithCancel(t.Context())
			go func() { <-called; cancel() }()
			if err := a.runner(t).Run(ctx, wake(), func() {}); err == nil {
				t.Error("a wake that was cut short ended without an error")
			}
			<-ended
		})
	}
}

// TestAStopIsAskedForUntilItIsDone has an agent that fails its first stops, as one whose process
// ends: it is asked again until it answers, or the time is up.
func TestAStopIsAskedForUntilItIsDone(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := &agent{}
		a.stop = func() error {
			if a.asked.Load() < 3 {
				return errSecret
			}
			return nil
		}
		r := connectrpc.New(inProcess{a.handler()}, at("http://agent", nil), tokens{})
		if err := r.Stop(t.Context(), wake()); err != nil || a.asked.Load() != 3 {
			t.Errorf("stopping: %v after %d calls, want it done at the third", err, a.asked.Load())
		}
		a.stop = func() error { return errSecret }
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		if err := r.Stop(ctx, wake()); !errors.Is(err, connectrpc.ErrNotStopped) || strings.Contains(err.Error(), "secret") {
			t.Errorf("stopping one that never stops: %v, want ErrNotStopped without its text", err)
		}
	})
}

// TestAnAgentThatIsGone has an agent whose plugin was uninstalled: it can't be woken and nothing of
// it is left to stop. One that can't be found for another reason may still run.
func TestAnAgentThatIsGone(t *testing.T) {
	t.Parallel()
	gone := connectrpc.New(http.DefaultClient, at("", connectrpc.ErrNotInstalled), tokens{})
	if err := gone.Run(t.Context(), wake(), func() { t.Error("it says that it is awake") }); !errors.Is(err, connectrpc.ErrNotInstalled) {
		t.Errorf("waking it: %v, want ErrNotInstalled", err)
	}
	if err := gone.Stop(t.Context(), wake()); err != nil {
		t.Errorf("stopping it: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := connectrpc.New(http.DefaultClient, at("", errSecret), tokens{}).Stop(ctx, wake()); !errors.Is(err, errSecret) {
		t.Errorf("stopping one that wasn't found: %v, want why", err)
	}
}
