package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// errNoCopy reports a copy of an intent that is none, which none is.
var errNoCopy = errors.New("a copy of an intent is no intent")

// agentRPC calls an RPC of AgentToolsService naming the wake, and the intent if it takes one.
type agentRPC func(ctx context.Context, a *awakeAgent, wake, intent string, buy *agentv1.SubmitIntentRequest) error

// agentRPCs are the calls of every RPC of AgentToolsService, by its name.
func agentRPCs(t *testing.T) map[string]agentRPC {
	t.Helper()
	return map[string]agentRPC{
		"GetWake": func(ctx context.Context, a *awakeAgent, wake, _ string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.GetWake(ctx, connect.NewRequest(&agentv1.GetWakeRequest{WakeId: wake})))
		},
		"GetFief": func(ctx context.Context, a *awakeAgent, wake, _ string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.GetFief(ctx, connect.NewRequest(&agentv1.GetFiefRequest{WakeId: wake})))
		},
		"GetThesis": func(ctx context.Context, a *awakeAgent, wake, _ string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.GetThesis(ctx, connect.NewRequest(&agentv1.GetThesisRequest{WakeId: wake})))
		},
		"ListPrices": func(ctx context.Context, a *awakeAgent, wake, _ string, buy *agentv1.SubmitIntentRequest) error {
			today := dateOf(t, time.Now().UTC())
			return errOfCall(a.core.ListPrices(ctx, connect.NewRequest(&agentv1.ListPricesRequest{
				WakeId: wake, Instrument: buy.GetInstrument(), From: today.AddDays(-30).String(), To: today.String(),
			})))
		},
		"SubmitIntent": func(ctx context.Context, a *awakeAgent, wake, intent string, buy *agentv1.SubmitIntentRequest) error {
			m, ok := proto.Clone(buy).(*agentv1.SubmitIntentRequest)
			if !ok {
				return connect.NewError(connect.CodeInternal, errNoCopy)
			}
			m.WakeId, m.IntentId = wake, intent
			return errOfCall(a.core.SubmitIntent(ctx, connect.NewRequest(m)))
		},
		"GetIntent": func(ctx context.Context, a *awakeAgent, wake, intent string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.GetIntent(ctx, connect.NewRequest(&agentv1.GetIntentRequest{WakeId: wake, IntentId: intent})))
		},
		"ListIntents": func(ctx context.Context, a *awakeAgent, wake, _ string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.ListIntents(ctx, connect.NewRequest(&agentv1.ListIntentsRequest{WakeId: wake})))
		},
		"WriteReview": func(ctx context.Context, a *awakeAgent, wake, _ string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.WriteReview(ctx, connect.NewRequest(&agentv1.WriteReviewRequest{WakeId: wake, Review: aReview("A condition.")})))
		},
		"WithdrawIntent": func(ctx context.Context, a *awakeAgent, wake, intent string, _ *agentv1.SubmitIntentRequest) error {
			return errOfCall(a.core.WithdrawIntent(ctx, connect.NewRequest(&agentv1.WithdrawIntentRequest{WakeId: wake, IntentId: intent})))
		},
	}
}

// secondAgent gives agent-2 a fief of its own on the same account, and returns the wake it is
// awake in.
func (a *awakeAgent) secondAgent(t *testing.T) string {
	t.Helper()
	installed := a.agents.records[0]
	installed.Instance = "agent-2"
	a.agents.records = append(a.agents.records, installed)
	lease, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", a.fiefs.Propose(t.Context(), &fiefsapp.Proposal{
		ID: "fief-2", Agent: "agent-2", Sleeve: agentSleeve, Thesis: fiefThesis, Lease: lease, Account: demo.AgentsAccount, Session: ownerSessionID,
	}))
	noErr(t, "approving", a.approves(t, "fief-2", demoBank(t)))
	noErr(t, "activating", a.fiefs.Activate(t.Context(), "fief-2"))
	noErr(t, "looking at the fief", a.wakes.Consider(t.Context(), "fief-2"))
	woken, done, ended := make(chan string, 1), make(chan struct{}), make(chan struct{})
	runner := &runnertest.Runner{}
	runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		woken <- string(w.Name)
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	a.wakes.Runner = runner
	open, err := a.wakes.Store.OpenWake(t.Context(), "fief-2")
	noErr(t, "the wake", err)
	go func() {
		defer close(ended)
		_, _ = a.wakes.Run(context.WithoutCancel(t.Context()), open.ID) //nolint:errcheck // the test calls in the wake
	}()
	name := <-woken
	t.Cleanup(func() { close(done); <-ended })
	return name
}

// everyAgentRPCIsCalled fails for an RPC of AgentToolsService without a call, and for a call of
// none.
func everyAgentRPCIsCalled(t *testing.T, calls map[string]agentRPC) {
	t.Helper()
	methods := agentv1.File_openfief_agent_v1_agent_proto.Services().ByName("AgentToolsService").Methods()
	served := make([]string, 0, methods.Len())
	for i := range methods.Len() {
		name := string(methods.Get(i).Name())
		served = append(served, name)
		if calls[name] == nil {
			t.Errorf("AgentToolsService has %s: add it to agentRPCs, and say here what another agent gets", name)
		}
	}
	for name := range calls {
		if !slices.Contains(served, name) {
			t.Errorf("AgentToolsService has no %s", name)
		}
	}
}

// TestNoAgentReachesAnothers has other agents call every RPC of AgentToolsService: naming the
// wake of fief-1's agent each is refused, and from an agent's own wake the other's intent is one
// there isn't. Nothing of fief-1 changes. An RPC this doesn't call fails it.
func TestNoAgentReachesAnothers(t *testing.T) {
	t.Parallel()
	a, ctx := wakesAnAgent(t), t.Context()
	calls := agentRPCs(t)
	everyAgentRPCIsCalled(t, calls)
	buy := a.buys(t, "buy-1", demoBank(t))
	a.submits(t, buy)
	noErr(t, "placing the order", a.gateway.Run(ctx))
	before, listed := a.intent(t, "buy-1"), a.lists(t, &agentv1.ListIntentsRequest{})

	for who, token := range map[string]string{"another agent": "other", "another install of the agent": "two"} {
		a.token = token
		for name, call := range calls {
			if err := call(ctx, a, a.wake, "buy-1", buy); connect.CodeOf(err) != connect.CodePermissionDenied {
				t.Errorf("%s by %s in the agent's wake: %v, want it refused", name, who, err)
			}
		}
	}

	own := a.secondAgent(t)
	a.token = "other"
	for _, name := range []string{"GetIntent", "WithdrawIntent"} {
		if err := calls[name](ctx, a, own, "buy-1", buy); connect.CodeOf(err) != connect.CodeNotFound {
			t.Errorf("%s of the other agent's intent: %v, want one there isn't", name, err)
		}
	}
	theirs, err := a.core.ListIntents(ctx, connect.NewRequest(&agentv1.ListIntentsRequest{WakeId: own}))
	noErr(t, "its own intents", err)
	if n := len(theirs.Msg.GetIntents()); n != 0 {
		t.Errorf("another agent lists %d intents, want none", n)
	}
	// The same ID in its own fief is its own intent.
	noErr(t, "its own intent by the same ID", calls["SubmitIntent"](ctx, a, own, "buy-1", buy))
	noErr(t, "its own withdrawal", calls["WithdrawIntent"](ctx, a, own, "buy-1", buy))

	noErr(t, "a round of the gateway", a.gateway.Run(ctx))
	a.token = "one"
	if after := a.intent(t, "buy-1"); !proto.Equal(after, before) {
		t.Errorf("the intent is %v, want %v", after, before)
	}
	if after := a.lists(t, &agentv1.ListIntentsRequest{}); after != listed {
		t.Errorf("the agent's intents are %q, want %q", after, listed)
	}
}

// errOfCall is a call's error alone.
func errOfCall[T any](_ *connect.Response[T], err error) error { return err }
