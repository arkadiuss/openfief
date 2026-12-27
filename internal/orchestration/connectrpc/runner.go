// Package connectrpc wakes agent plugins over their side of the agent contract
// (proto/openfief/agent/v1/agent.proto, AgentService). It tells an agent the name of its wake and
// nothing else: the agent reads the rest from the core, which refuses a wake that is over. What an
// agent says of a failure reaches no error of this package, only the code (GR-12).
package connectrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
)

const (
	// awakeWithin is how long an agent has to say that it is awake, which takes it one call to the
	// core.
	awakeWithin = time.Minute
	// againAfter is how long a stop that failed waits before it is asked for again: an agent that
	// doesn't stop in time ends its process, and is there again within seconds.
	againAfter = time.Second
	// maxAnswerBytes caps a message of an agent's: each is empty, or an error.
	maxAnswerBytes = 4 << 10
)

var (
	// ErrNotInstalled is what an Address fails with for an agent whose plugin isn't installed.
	ErrNotInstalled = errors.New("the agent's plugin isn't installed")
	// ErrNotAwake reports a wake whose agent never said that it was awake.
	ErrNotAwake = errors.New("the agent didn't say that it is awake")
	// ErrFailed reports a wake that the agent, or what broke its stream, ended.
	ErrFailed = errors.New("the agent's wake failed")
	// ErrSaysTooMuch reports an agent that said that it is awake more than once.
	ErrSaysTooMuch = errors.New("the agent sent more than the contract allows")
	// ErrNotStopped reports a stop that no agent answered.
	ErrNotStopped = errors.New("the agent didn't confirm that it stopped")
)

// Tokens are the core's own for each plugin: identity/kube's CoreTokens.
type Tokens interface {
	TokenFor(ctx context.Context, instance string) (string, error)
}

// Address returns the URL that the core reaches an agent's plugin at, such as its Service's.
type Address func(ctx context.Context, agent fiefsapp.AgentID) (string, error)

// Runner is app.Runner over the contract. A stopped wake never starts, since an agent that is
// called late can't read it any more, on any replica.
type Runner struct {
	http    connect.HTTPClient
	address Address
	tokens  Tokens
}

var _ app.Runner = (*Runner)(nil)

// New returns a runner that calls over client, which must not end a call by itself: a wake may
// take as long as its limits let it.
func New(client connect.HTTPClient, address Address, tokens Tokens) *Runner {
	return &Runner{http: client, address: address, tokens: tokens}
}

// Run calls the agent and returns once it has ended the wake, ctx has ended or a minute went by
// without the agent awake.
func (r *Runner) Run(ctx context.Context, w *app.Wake, awake func()) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	late := time.AfterFunc(awakeWithin, cancel)
	defer late.Stop()
	agent, err := r.agent(ctx, w.Agent)
	if err != nil {
		return err
	}
	req := connect.NewRequest(&agentv1.WakeRequest{WakeId: string(w.Name)})
	req.Header().Set("Authorization", agent.token)
	stream, err := agent.Wake(ctx, req)
	if err != nil {
		return failed(ErrNotAwake, err)
	}
	// The context ends first, or closing would wait for what the agent still sends.
	defer func() { cancel(); _ = stream.Close() }() //nolint:errcheck // nothing more is read of it
	if !stream.Receive() || !late.Stop() {
		return failed(ErrNotAwake, stream.Err())
	}
	awake()
	if stream.Receive() {
		return ErrSaysTooMuch
	}
	if err := stream.Err(); err != nil {
		return failed(ErrFailed, err)
	}
	return nil
}

// Stop asks the agent to stop the wake until it has, or ctx ends. An agent that isn't installed
// runs nothing: what is left of its pod is ending, and the core refuses its calls.
func (r *Runner) Stop(ctx context.Context, w *app.Wake) error {
	for {
		err := r.askToStop(ctx, w)
		if err == nil || errors.Is(err, ErrNotInstalled) {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(againAfter):
		}
	}
}

func (r *Runner) askToStop(ctx context.Context, w *app.Wake) error {
	agent, err := r.agent(ctx, w.Agent)
	if err != nil {
		return err
	}
	req := connect.NewRequest(&agentv1.StopRequest{WakeId: string(w.Name)})
	req.Header().Set("Authorization", agent.token)
	if _, err := agent.Stop(ctx, req); err != nil {
		return failed(ErrNotStopped, err)
	}
	return nil
}

// called is an agent's service, and the header that shows the core to it.
type called struct {
	agentv1connect.AgentServiceClient

	token string
}

// agent returns how to call the agent.
func (r *Runner) agent(ctx context.Context, id fiefsapp.AgentID) (*called, error) {
	url, err := r.address(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("where the agent is: %w", err)
	}
	token, err := r.tokens.TokenFor(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("the core's token for the agent: %w", err)
	}
	return &called{agentv1connect.NewAgentServiceClient(r.http, url, connect.WithReadMaxBytes(maxAnswerBytes)), "Bearer " + token}, nil
}

// failed returns what with the code of err alone, whose text may be the agent's.
func failed(what, err error) error {
	if err == nil {
		return what
	}
	return fmt.Errorf("%w: %s", what, connect.CodeOf(err))
}
