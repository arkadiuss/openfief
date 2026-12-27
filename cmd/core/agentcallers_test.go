package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/identity"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	orchestrationconnect "github.com/arkadiuss/openfief/internal/orchestration/connectapi"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// installedOn is when the plugins of callersWorld were installed.
func installedOn() time.Time { return time.Date(2026, time.March, 1, 6, 0, 0, 0, time.UTC) }

// issuedTo is a synthetic, unsigned token of the plugin name, issued at.
func issuedTo(name string, at time.Time) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"RS256"}`)) + "." + enc(fmt.Appendf(nil, `{"sub":%q,"iat":%d}`, name, at.Unix())) + ".c3ludGhldGlj"
}

// pluginOf is the resource of a plugin installed as uid, with the capabilities granted.
func pluginOf(name, uid string, created time.Time, caps ...any) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "openfief.io/v1alpha1", "kind": "Plugin",
		"metadata": map[string]any{"name": name, "namespace": "openfief", "uid": uid, "creationTimestamp": created.Format(time.RFC3339)},
		"status":   map[string]any{"effective": map[string]any{"capabilities": caps}},
	}}
}

// TestWhichAgentCalls has a cluster vouch for tokens: only an installed plugin's that was granted
// agent is an agent's, and it is told as the install the token is of.
func TestWhichAgentCalls(t *testing.T) {
	t.Parallel()
	leaving := pluginOf("leaving", "uid-4", installedOn(), "agent")
	leaving.SetDeletionTimestamp(&metav1.Time{Time: installedOn().Add(time.Hour)})
	leaving.SetFinalizers([]string{"made-up/finalizer"})
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ingestkube.PluginResource(): "PluginList"},
		pluginOf("trader", "uid-1", installedOn(), "agent"), pluginOf("ui", "uid-2", installedOn(), "view"), pluginOf("asks", "uid-3", installedOn()), leaving)
	later, users := installedOn().Add(time.Minute), map[string]string{}
	for _, name := range []string{"trader", "ui", "asks", "leaving", "gone"} {
		users[issuedTo(name, later)] = "system:serviceaccount:openfief:plugin-" + name
	}
	before := issuedTo("trader", installedOn().Add(-time.Second))
	users[before] = "system:serviceaccount:openfief:plugin-trader"
	users[issuedTo("core", later)] = "system:serviceaccount:openfief:openfief-core"
	client := fake.NewClientset()
	client.PrependReactor("create", "tokenreviews", reviewTokens(users))
	installed := viewskube.NewPlugins(dyn, "openfief", time.Hour)
	noErr(t, "watching the plugins", installed.Start(t.Context()))
	agents, err := newAgentCallers(&cluster{client: client, dynamic: dyn, namespace: "openfief"}, installed, time.Now, quiet())
	noErr(t, "the agents", err)
	for name, tc := range map[string]struct {
		token string
		want  error
	}{
		"an agent":                      {token: issuedTo("trader", later)},
		"an earlier install's":          {before, orchestrationconnect.ErrNotAuthenticated},
		"a view":                        {issuedTo("ui", later), orchestrationconnect.ErrNotAnAgent},
		"one not granted anything":      {issuedTo("asks", later), orchestrationconnect.ErrNotAnAgent},
		"one being uninstalled":         {issuedTo("leaving", later), orchestrationconnect.ErrNotAuthenticated},
		"one that isn't installed":      {issuedTo("gone", later), orchestrationconnect.ErrNotAuthenticated},
		"the core itself":               {issuedTo("core", later), orchestrationconnect.ErrNotAuthenticated},
		"a script token":                {identity.SecretPrefix + "made-up", orchestrationconnect.ErrNotAnAgent},
		"a token the cluster never saw": {issuedTo("trader", later.Add(time.Second)), orchestrationconnect.ErrNotAuthenticated},
	} {
		got, err := agents.VerifyAgent(t.Context(), tc.token)
		if tc.want == nil {
			if want := (agenttools.Caller{Agent: "trader", Install: "uid-1"}); err != nil || got != want {
				t.Errorf("%s: %+v, %v, want %+v", name, got, err, want)
			}
			continue
		}
		if !errors.Is(err, tc.want) || got != (agenttools.Caller{}) {
			t.Errorf("%s: %+v, %v, want %v", name, got, err, tc.want)
		}
	}
}

// TestAgentsBehindTheWatch has the API server know an install that the watch doesn't yet: which
// one calls can't be told, so nobody is let in, and the answer isn't that it isn't an agent.
func TestAgentsBehindTheWatch(t *testing.T) {
	t.Parallel()
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ingestkube.PluginResource(): "PluginList"}, pluginOf("trader", "uid-1", installedOn(), "agent"))
	token := issuedTo("trader", installedOn().Add(time.Minute))
	client := fake.NewClientset()
	client.PrependReactor("create", "tokenreviews", reviewTokens(map[string]string{token: "system:serviceaccount:openfief:plugin-trader"}))
	agents, err := newAgentCallers(&cluster{client: client, dynamic: dyn, namespace: "openfief"}, viewskube.NewPlugins(dyn, "openfief", time.Hour), time.Now, quiet())
	noErr(t, "the agents", err)
	got, err := agents.VerifyAgent(t.Context(), token)
	if !errors.Is(err, errInstallUnknown) || errors.Is(err, orchestrationconnect.ErrNotAuthenticated) {
		t.Errorf("a call: %+v, %v, want errInstallUnknown", got, err)
	}
	outside, err := newAgentCallers(nil, nil, time.Now, quiet())
	noErr(t, "outside a cluster", err)
	if _, err := outside.VerifyAgent(t.Context(), token); !errors.Is(err, orchestrationconnect.ErrNotAuthenticated) {
		t.Errorf("a call outside a cluster: %v, want ErrNotAuthenticated", err)
	}
}

// TestAgentsReadTheGatewaysCodes checks that each of the order gateway's codes is one of the tools'.
func TestAgentsReadTheGatewaysCodes(t *testing.T) {
	t.Parallel()
	for code, want := range map[executionapp.AgentCode]agenttools.Refusal{
		executionapp.AgentInvalid: agenttools.RefusalInvalid, executionapp.AgentIDTaken: agenttools.RefusalIDTaken, executionapp.AgentKilled: agenttools.RefusalKilled,
		executionapp.AgentDraftOnly: agenttools.RefusalDraftOnly, executionapp.AgentNotActive: agenttools.RefusalNotActive,
		executionapp.AgentUnavailable: agenttools.RefusalUnavailable, executionapp.AgentRateLimited: agenttools.RefusalRateLimited, executionapp.AgentFailed: agenttools.RefusalFailed,
	} {
		if agenttools.Refusal(code) != want {
			t.Errorf("the code %q isn't %q", code, want)
		}
	}
}

// TestWhereAnAgentsIntentStands checks what an agent is told of its intent in each state of it and
// of its order.
func TestWhereAnAgentsIntentStands(t *testing.T) {
	t.Parallel()
	order := func(state execution.OrderState, filled int64) *execution.Order {
		o := &execution.Order{State: state, Quantity: quantity(4)}
		if filled > 0 {
			o.Fills = []execution.Fill{{Quantity: quantity(filled), Price: zloty(t, "10"), Fee: zloty(t, "1")}}
		}
		return o
	}
	for name, tc := range map[string]struct {
		state execution.State
		order *execution.Order
		want  agenttools.Status
	}{
		"rejected":            {state: execution.StateRejected, want: agenttools.StatusRejected},
		"reserved":            {state: execution.StateReserved, want: agenttools.StatusReserved},
		"waits for the owner": {state: execution.StateAwaitingApproval, want: agenttools.StatusAwaitingOwner},
		"on its way":          {state: execution.StateRouted, want: agenttools.StatusRouted},
		"released":            {state: execution.StateReleased, want: agenttools.StatusEnded},
		"working":             {execution.StateRouted, order(execution.OrderWorking, 0), agenttools.StatusWorking},
		"partly filled":       {execution.StateRouted, order(execution.OrderPartiallyFilled, 1), agenttools.StatusPartlyFilled},
		"filled":              {execution.StateRouted, order(execution.OrderFilled, 4), agenttools.StatusFilled},
		"cancelled, some":     {execution.StateRouted, order(execution.OrderCancelled, 1), agenttools.StatusCancelled},
		"cancelled, none":     {execution.StateRouted, order(execution.OrderCancelled, 0), agenttools.StatusEnded},
		"booked, all":         {execution.StateRouted, order(execution.OrderCommitted, 4), agenttools.StatusFilled},
		"reconciled, some":    {execution.StateRouted, order(execution.OrderReconciled, 3), agenttools.StatusCancelled},
	} {
		got := agentIntentView(&executionapp.Placed{Intent: execution.Intent{State: tc.state}, Order: tc.order})
		if got.Status != tc.want {
			t.Errorf("%s is told as %s, want %s", name, got.Status, tc.want)
		}
		if tc.order != nil && (len(got.Fills) != len(tc.order.Fills) || got.Filled.Cmp(tc.order.Filled()) != 0) {
			t.Errorf("%s has %d fills of %s", name, len(got.Fills), got.Filled)
		}
	}
	denied := execution.PolicyDecision{Outcome: execution.OutcomeDeny, Rules: []execution.RuleID{execution.RulePriceBand}}
	for name, i := range map[string]execution.Intent{
		"at once": {State: execution.StateRejected, Decision: denied}, "before it was routed": {State: execution.StateReleased, RoutingDecision: denied},
	} {
		if got := agentIntentView(&executionapp.Placed{Intent: i}); fmt.Sprint(got.DeniedBy) != "["+string(execution.RulePriceBand)+"]" {
			t.Errorf("denied %s by %v", name, got.DeniedBy)
		}
	}
}
