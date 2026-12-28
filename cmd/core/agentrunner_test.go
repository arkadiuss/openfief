package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/kernel"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationrpc "github.com/arkadiuss/openfief/internal/orchestration/connectrpc"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

var errNotTheCore = errors.New("not the core")

// theCore is the core as a test's agent knows it, and the token it gives itself for each.
type theCore struct{}

// VerifyCore knows the core's one token.
func (theCore) VerifyCore(_ context.Context, token string) error {
	if token != "core-token" {
		return errNotTheCore
	}
	return nil
}

// TokenFor returns it.
func (theCore) TokenFor(context.Context, string) (string, error) { return "core-token", nil }

// servedAgent is the trading with an agent that is served at url.
type servedAgent struct {
	*builtTrading

	url string
}

// withAnAgent makes the trading with fief-1 active and its agent running as the SDK serves one, and
// has the core wake it over the contract.
func withAnAgent(t *testing.T, work openfief.WakeFunc) *servedAgent {
	t.Helper()
	b := startsAFief(t)
	noErr(t, "comparing the account", b.gateway.Run(t.Context()))
	core := httptest.NewServer(withAgentTools(http.NotFoundHandler(), b.trading, tokens{"one": {Agent: "agent-1", Install: "uid-one"}}, quiet()))
	t.Cleanup(core.Close)
	tools := agentv1connect.NewAgentToolsServiceClient(&http.Client{Transport: ownToken{"one"}}, core.URL)
	serves := openfief.NewAgentServer("", work, tools, theCore{})
	agent := httptest.NewUnstartedServer(serves.Handler)
	agent.Config.Protocols = serves.Protocols
	agent.Start()
	t.Cleanup(agent.Close)
	b.wakes.Runner = orchestrationrpc.New(agentClient(), func(_ context.Context, id fiefsapp.AgentID) (string, error) {
		if id != "agent-1" {
			return "", orchestrationrpc.ErrNotInstalled
		}
		return agent.URL, nil
	}, theCore{})
	return &servedAgent{b, agent.URL}
}

// wakesUp has the core look at fief-1 and run the wake it decided on.
func (b *builtTrading) wakesUp(t *testing.T) (orchestrationapp.Wake, error) {
	t.Helper()
	noErr(t, "looking at the fief", b.wakes.Consider(t.Context(), "fief-1"))
	open, err := b.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "the wake", err)
	return b.wakes.Run(t.Context(), open.ID)
}

// TestTheCoreWakesAnAgentThatTrades has the core wake an agent that the SDK serves. The agent reads
// its fief and sends an intent, which becomes an order at the broker, and ends its wake. Called
// once more for that wake it starts nothing, since the core doesn't let it read it.
func TestTheCoreWakesAnAgentThatTrades(t *testing.T) {
	t.Parallel()
	in, pln, works := demoBank(t), zloty(t, "0").Currency(), 0
	b := withAnAgent(t, func(ctx context.Context, w *openfief.Wake) error {
		works++
		fief, err := w.Fief(ctx)
		if err != nil {
			return err //nolint:wrapcheck // the wake fails, which the test sees
		}
		today := time.Now().UTC()
		closes, err := w.Prices(ctx, fief.GetInstruments()[0], today.AddDate(0, 0, -30).Format(time.DateOnly), today.Format(time.DateOnly))
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		latest, err := kernel.ParseMoney(closes[len(closes)-1].GetClose().GetAmount(), pln)
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		_, err = w.Submit(ctx, &openfief.NewIntent{
			ID: "buy-1", Instrument: fief.GetInstruments()[0], Side: agentv1.Side_SIDE_BUY, Quantity: "2", LimitPrice: &agentv1.Money{Amount: belowMarket(latest).Amount().String(), Currency: "PLN"}, ThesisVersion: 1,
		})
		return err //nolint:wrapcheck // as above
	})
	ended, err := b.wakesUp(t)
	noErr(t, "the wake", err)
	noErr(t, "placing the order", b.gateway.Run(t.Context()))
	b.wantOpenOrders(t, 1)
	orders, err := b.broker.OpenOrders(t.Context(), "demo-agents")
	noErr(t, "the open orders", err)
	if orders[0].Instrument != in {
		t.Errorf("the order is for %s", orders[0].Instrument)
	}
	req := connect.NewRequest(&agentv1.WakeRequest{WakeId: string(ended.Name)})
	req.Header().Set("Authorization", "Bearer core-token")
	late, err := agentv1connect.NewAgentServiceClient(agentClient(), b.url).Wake(t.Context(), req)
	noErr(t, "calling the agent late", err)
	defer func() { noErr(t, "closing", late.Close()) }()
	if late.Receive() || connect.CodeOf(late.Err()) != connect.CodeAborted || works != 1 {
		t.Errorf("a late call ended with %v, and the agent worked %d times, want ABORTED and once", late.Err(), works)
	}
}

// TestAKillStopsAnAwakeAgent has the owner kill an agent that is awake and goes on for as long as
// it may: at the core's next look it stops, its calls having been refused since the kill, and its
// wake ends for it.
func TestAKillStopsAnAwakeAgent(t *testing.T) {
	t.Parallel()
	awake, refused := make(chan struct{}), make(chan agentv1.CallRefusalReason, 1)
	killed := make(chan struct{})
	b := withAnAgent(t, func(ctx context.Context, w *openfief.Wake) error {
		close(awake)
		<-killed
		_, err := w.Fief(ctx)
		why, _ := openfief.CallRefusal(err)
		refused <- why
		<-ctx.Done()
		return ctx.Err()
	})
	ended := make(chan struct{})
	go func() { defer close(ended); _, _ = b.wakesUp(t) }() //nolint:errcheck // the test looks at the wake
	<-awake
	_, err := b.gateway.Kill(t.Context(), ownerSigned(fiefsapp.Scope{Agent: "agent-1"}))
	noErr(t, "the kill", err)
	close(killed)
	if why := <-refused; why != agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED {
		t.Errorf("its call was refused as %s", why)
	}
	noErr(t, "looking at the fief", b.wakes.Consider(t.Context(), "fief-1"))
	running, err := b.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "the wake", err)
	noErr(t, "stopping the agent", b.wakes.Stop(t.Context(), running.ID))
	<-ended
	if got := b.wakesOf(t); !slices.Equal(got, []string{"activation failed blocked"}) {
		t.Errorf("the wakes are %q", got)
	}
}

// TestWhereAnAgentIs checks how the core finds an agent in the cluster.
func TestWhereAnAgentIs(t *testing.T) {
	t.Parallel()
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ingestkube.PluginResource(): "PluginList"},
		pluginOf("trader", "uid-1", installedOn(), "agent"), pluginOf("starting", "uid-2", installedOn(), "agent"))
	service := func(name, plugin, ip string) *corev1.Service {
		return &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "openfief", Labels: map[string]string{
				ingestkube.LabelName: ingestkube.PluginAppName, ingestkube.LabelPlugin: plugin,
			}},
			Spec: corev1.ServiceSpec{ClusterIP: ip, Ports: []corev1.ServicePort{{Name: ingestkube.PortName, Port: 8080}}},
		}
	}
	client := fake.NewClientset(service("plugin-trader", "trader", "10.0.0.7"), service("plugin-other", "other", "10.0.0.8"))
	address := agentAddress(&cluster{client: client, dynamic: dyn, namespace: "openfief"})
	for agent, want := range map[fiefsapp.AgentID]struct {
		url string
		err error
	}{
		"trader": {url: "http://10.0.0.7:8080"}, "starting": {err: ingestkube.ErrNoAddress}, "other": {err: orchestrationrpc.ErrNotInstalled},
	} {
		if got, err := address(t.Context(), agent); got != want.url || !errors.Is(err, want.err) {
			t.Errorf("%s is at %q, %v, want %q, %v", agent, got, err, want.url, want.err)
		}
	}
}

// TestTheCoreHasTimeToStopAgents checks that a core that wakes agents doesn't start with less time
// to shut down than stopping one takes.
func TestTheCoreHasTimeToStopAgents(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		mode    tradingMode
		timeout time.Duration
		want    error
	}{
		{tradingSimulated, defaultShutdownTimeout, nil},
		{tradingSimulated, 20 * time.Second, nil},
		{tradingSimulated, 19 * time.Second, errShutdownTooShort},
		{tradingOff, time.Second, nil},
	} {
		cfg := &serveConfig{Trading: tradingConfig{Mode: tc.mode}, ShutdownTimeout: tc.timeout}
		if err := cfg.stopsAgentsInTime(); !errors.Is(err, tc.want) {
			t.Errorf("%s with %s: %v, want %v", tc.mode, tc.timeout, err, tc.want)
		}
	}
}

// TestAgentsAreWokenWhereTheOwnerCanKill starts the core with trading, as it wakes agents: the
// owner's kill is served there too, so no agent runs that the owner can't stop.
func TestAgentsAreWokenWhereTheOwnerCanKill(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	c, ports, _ := startCorePorts(t, dsn, nil, func(cfg *serveConfig) {
		cfg.Trading.Mode, cfg.Trading.Runner = tradingSimulated, startsNobody{}
		cfg.offerApprovals()
		noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
		t.Cleanup(cfg.Trading.Pools.Close)
	})
	if c.trading.wakes.Runner != orchestrationapp.Runner(startsNobody{}) {
		t.Error("the wakes don't use the runner that serve sets")
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ports.plugin.URL+viewsv1connect.KillServiceBeginKillProcedure, strings.NewReader("{}"))
	noErr(t, "the request", err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := ports.plugin.Client().Do(req)
	noErr(t, "asking for a kill", err)
	defer func() { noErr(t, "closing", resp.Body.Close()) }()
	if resp.StatusCode != http.StatusForbidden || c.kills.killer != c.trading.gateway {
		t.Errorf("a stranger's kill: %d, want it served and refused, by the trading's gateway", resp.StatusCode)
	}
}
