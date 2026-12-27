package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	identitykube "github.com/arkadiuss/openfief/internal/identity/kube"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationrpc "github.com/arkadiuss/openfief/internal/orchestration/connectrpc"
	"github.com/arkadiuss/openfief/sdk/go/telemetry"
)

// errNoAgentStarted is how every wake ends while nothing can start an agent.
var errNoAgentStarted = errors.New("no agent can be started outside a Kubernetes cluster")

// startsNobody is the runner of a core outside a cluster, where there is no agent: each wake ends
// as not_started, and the owner is told that the agent wasn't reached (Wakes.Unwoken).
type startsNobody struct{}

var _ orchestrationapp.Runner = startsNobody{}

// Run fails, and never says that the agent is awake.
func (startsNobody) Run(context.Context, *orchestrationapp.Wake, func()) error {
	return errNoAgentStarted
}

// Stop succeeds, since nothing of a wake ever runs.
func (startsNobody) Stop(context.Context, *orchestrationapp.Wake) error { return nil }

// newAgentRunner returns what wakes the agents of the cluster cl, each call with the core's own
// token as serviceAccount (D-59).
func newAgentRunner(cl *cluster, serviceAccount string, now func() time.Time) *orchestrationrpc.Runner {
	return orchestrationrpc.New(agentClient(), agentAddress(cl), identitykube.NewCoreTokens(cl.client, cl.namespace, serviceAccount, now))
}

// agentAddress finds an agent's plugin in the cluster at each call, so that no agent is taken for
// uninstalled by a watch that lags.
func agentAddress(cl *cluster) orchestrationrpc.Address {
	return func(ctx context.Context, agent fiefsapp.AgentID) (string, error) {
		_, err := cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace).Get(ctx, string(agent), metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			return "", orchestrationrpc.ErrNotInstalled
		}
		if err != nil {
			return "", fmt.Errorf("reading the agent's plugin: %w", err)
		}
		found, err := cl.client.CoreV1().Services(cl.namespace).List(ctx, metav1.ListOptions{
			LabelSelector: ingestkube.LabelName + "=" + ingestkube.PluginAppName + "," + ingestkube.LabelPlugin + "=" + string(agent),
		})
		if err != nil {
			return "", fmt.Errorf("finding the agent's Service: %w", err)
		}
		return addressOf(found.Items)
	}
}

// addressOf returns the URL of the first Service that has an address.
func addressOf(services []corev1.Service) (string, error) {
	for i := range services {
		if at, ok := ingestkube.ServiceAddress(&services[i]); ok {
			return "http://" + at, nil
		}
	}
	return "", ingestkube.ErrNoAddress
}

// agentClient is pluginClient for calls that stay open as long as a wake. It asks whether the
// agent's machine is still there while nothing comes, and goes nowhere an agent sends it.
func agentClient() *http.Client {
	const (
		quiet, answer = 30 * time.Second, 15 * time.Second
		maxHeader     = 16 << 10
	)
	var h2c http.Protocols
	h2c.SetUnencryptedHTTP2(true)
	return &http.Client{
		Transport: noChangeTransport{next: telemetry.Transport(&http.Transport{
			Protocols: &h2c, HTTP2: &http.HTTP2Config{SendPingTimeout: quiet, PingTimeout: answer}, MaxResponseHeaderBytes: maxHeader,
		})},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// storingAnEnd is how long the core has, once an agent stopped, to store how its wake ended.
const storingAnEnd = 5 * time.Second

// errShutdownTooShort reports a core that wouldn't have the time to stop an agent.
var errShutdownTooShort = errors.New("--shutdown-timeout is too short to stop an agent that is awake")

// stopsAgentsInTime fails unless the core has long enough to stop an awake agent when it shuts
// down. The wake would stay open otherwise, and its fief asleep, until it is overdue.
func (c *serveConfig) stopsAgentsInTime() error {
	need := orchestration.DefaultLimits().Stop + storingAnEnd
	if c.Trading.Mode == tradingOff || c.ShutdownTimeout >= need {
		return nil
	}
	return fmt.Errorf("%w: it is %s and has to be %s at least", errShutdownTooShort, c.ShutdownTimeout, need)
}
