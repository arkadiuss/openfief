//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	connectrpc "connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/plugins"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

const (
	// demoAgentPlugin is the demo's agent (deploy/demo/history), whose history the demo-seed Job plays, and agentImage
	// the scripted agent's image in the suite's registry.
	demoAgentPlugin = "demo-agent"
	agentImage      = "agent-scripted"
	// agentDigestEnv holds the digest of that image, in the core and in the run that plays the history.
	agentDigestEnv = "OPENFIEF_SCRIPTED_AGENT_DIGEST"

	// tradingAgent is the agent TestAgentTradesUntilItIsKilled installs, and tradingFief the fief it is leased.
	tradingAgent = "e2e-agent"
	tradingFief  = "e2e-agent-fief"
	// tradingLease is less than what the demo's own fief leaves free of the practice account.
	tradingLease = "2000"

	// agentTimeout bounds each wait for the core and the agent: an approved fief becomes active within seconds, its agent
	// is woken at the next look, a minute apart, and its orders are sent and filled within seconds.
	agentTimeout = 6 * time.Minute
	// quietFor is longer than the minute between two looks for an agent to wake.
	quietFor = 75 * time.Second
	// fiefPagesTimeout bounds the wait for the page that proposes a fief to offer the new agent.
	fiefPagesTimeout = 2 * time.Minute
)

// TestAgentTradesUntilItIsKilled runs an agent as the demo and an owner do, in a pod of its own
// (SCEN-e2e-agent-trades-until-killed): the owner installs the scripted agent with the CLI, saves a thesis, proposes a
// fief on it in the built-in UI and approves it with their passkey. The core then wakes the agent, which reads its fief and
// sends 50 orders at once, together worth more than the lease; the order gateway places those the lease has room for at the
// simulated broker and denies the others, and what fills is booked to the fief. The owner then kills the agent with their
// passkey: the fief is suspended and no order stays open.
//
// On a day the made-up market trades every order is filled before the kill, so the kill has none to cancel; on another day
// none fills, and the kill cancels them. That an order in a wake that still runs is refused for the kill is
// TestARefusedCallSaysWhy's, in cmd/core: here the wake is over by then.
func TestAgentTradesUntilItIsKilled(t *testing.T) {
	t.Parallel()
	k := mustConnect(t)
	diagnoseOnFailure(t, k)
	waitCoreAvailable(t, k)
	waitPluginReady(t, k, uiPlugin)
	reg, err := registryFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	installDataPath(t, k, reg, []dataPathInstance{{name: tradingAgent, image: agentImage, config: map[string]any{"script": "burst"}}})
	o := signInOwner(t, k)
	// The history left the agents' own toggle on; an earlier test may have turned the switch over it off.
	o.postForm(t, "/settings/models/switch", map[string]string{"enabled": "1"})
	leaseFief(t, o)
	waitFiefSays(t, k, "the approved fief to become active", `SELECT state || ' ' || suspension FROM fiefs.fief`, "active")
	wake := waitTraded(t, k)
	killAgent(t, k, o)
	checkEndedWakeTakesNoOrder(t, k, wake)
	checkAgentStaysAsleep(t, k)
}

// leaseFief saves a thesis, proposes the fief on it and approves it.
func leaseFief(t *testing.T, o *owner) {
	t.Helper()
	instruments := zlotyInstruments(t)
	saved := o.post(t, &ownerRequest{Path: "/settings/theses", Form: map[string]string{
		"statement": "A made-up thesis of the end-to-end suite: these companies keep growing for some weeks.",
		"horizon":   "short_term", "instruments": strings.Join(instruments, "\n"),
		"invalidation": "The fief falls to its drawdown limit.", "sources": "The demo's own made-up closes.",
	}})
	thesis, isThesis := strings.CutPrefix(saved.Path, "/settings/theses/")
	if saved.Status != http.StatusOK || !isThesis {
		t.Fatalf("saving the thesis: status %d at %s; want its page:\n%s", saved.Status, saved.Path, excerpt(saved.Body))
	}
	form := map[string]string{
		"id": tradingFief, "thesis": thesis, "agent": tradingAgent, "sleeve": string(demo.OffensiveSleeve),
		"account": "PLN/" + string(demo.AgentsAccount), "lease": tradingLease, "mode": "autotrade", "gains": "sweep", "ceiling": "",
		"drawdown": "50", "instruments": strings.Join(instruments, "\n"), "largest": "1000", "band": "5", "rate": "100", "turnover": "0",
		"until": time.Now().AddDate(0, 1, 0).Format(time.DateOnly), "buy": "1", "sell": "1",
	}
	// The core learns of a new plugin from a watch, so the form may not offer the agent yet.
	var asked ownerAnswer
	err := waitFor(t.Context(), fiefPagesTimeout, func(context.Context) (string, bool, error) {
		asked = o.post(t, &ownerRequest{Path: "/fiefs/new", Form: form})
		return fmt.Sprintf("status %d at %s:\n%s", asked.Status, asked.Path, excerpt(asked.Body)), strings.HasPrefix(asked.Path, "/inbox/approvals/"), nil
	})
	if err != nil {
		t.Fatalf("proposing the fief: %v", err)
	}
	o.sign(t, "approve", asked.Path)
}

// zlotyInstruments are the demo's instruments that the fief may trade, as the pages take them.
func zlotyInstruments(t *testing.T) []string {
	t.Helper()
	all, err := demo.Instruments()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := range all {
		if all[i].Currency.String() == "PLN" {
			out = append(out, all[i].Instrument.ISIN.String()+" "+all[i].Instrument.Symbol)
		}
	}
	return out
}

// sign opens path as the owner and confirms with their passkey what its button of the kind asks for. It fails t unless the
// page took it, and returns where that led.
func (o *owner) sign(t *testing.T, kind, path string) ownerAnswer {
	t.Helper()
	a := o.post(t, &ownerRequest{Path: path, Sign: kind})
	if a.Status != http.StatusOK || strings.Contains(a.Path, "unsure") {
		t.Fatalf("signing %q on %s: status %d, at %s; want it taken:\n%s", kind, path, a.Status, a.Path, excerpt(a.Body))
	}
	t.Logf("signed %q on %s, which led to %s", kind, path, a.Path)
	return a
}

// ofTradingFief limits a query to the fief.
const ofTradingFief = " WHERE fief_id = '" + tradingFief + "'"

// waitFiefSays waits until the query, for the fief, prints a line that starts with want.
func waitFiefSays(t *testing.T, k *kube, what, query, want string) string {
	t.Helper()
	var last string
	err := waitFor(t.Context(), agentTimeout, func(ctx context.Context) (string, bool, error) {
		lines, err := queryLinesCtx(ctx, k, query+ofTradingFief)
		if err != nil {
			return "", false, fmt.Errorf("%w: %w", errRetry, err)
		}
		last = strings.Join(lines, "; ")
		return fmt.Sprintf("%q", last), strings.HasPrefix(last, want), nil
	})
	if err != nil {
		t.Fatalf("waiting for %s: %v", what, err)
	}
	t.Logf("%s: %s", what, last)
	return last
}

// openOrders are the fief's orders that may still fill.
const openOrders = `(SELECT count(*) FROM execution.broker_order b JOIN execution.intent i USING (intent_id)
	WHERE i.fief_id = '` + tradingFief + `' AND b.state IN ('working', 'partially_filled'))`

// waitTraded waits until the agent was woken, sent its orders and ended its wake, and until the gateway dealt with each.
// It checks that some were sent and some denied, that the fief stays within its lease, and, while the made-up market
// trades, that what was sent filled and is booked. It returns the agent's name for the wake.
func waitTraded(t *testing.T, k *kube) string {
	t.Helper()
	started := time.Now()
	name := waitFiefSays(t, k, "the agent's first wake to end well",
		`SELECT string_agg(state || ' ' || cause || ' ' || failure || ' ' || block || ' ' || name, '; ' ORDER BY wake_id) FROM orchestration.wake`, "done activation")
	first, _, _ := strings.Cut(name, ";")
	wake := first[strings.LastIndex(first, " ")+1:]

	waitFiefSays(t, k, "the gateway to have sent or denied every order", `SELECT CASE WHEN count(*) FILTER (WHERE state IN ('reserved', 'awaiting_approval')) = 0
		AND count(*) FILTER (WHERE state = 'routed') > 0 AND count(*) FILTER (WHERE state = 'rejected') > 0 THEN 'dealt with ' ELSE 'waiting ' END
		|| (SELECT string_agg(state || ' ' || n, ', ') FROM (SELECT state, count(*) AS n FROM execution.intent`+ofTradingFief+` GROUP BY state) s)
		FROM execution.intent`, "dealt with")
	waitFiefSays(t, k, "the fief to stay within its lease", `SELECT CASE WHEN cost + reserved <= lease THEN 'within' ELSE 'past' END || ' its lease: cost ' || cost || ', reserved ' || reserved || ', lease ' || lease
		FROM fiefs.fief`, "within")
	if !marketTrades(t, started) || !marketTrades(t, time.Now()) {
		t.Log("NOT CHECKED: that the orders fill and are booked. The made-up market is closed today, or its day changes, so they stay open until the kill")
		t.Log("To check it, run the suite on a day from Monday to Friday, before 23:00 in UTC")
		return wake
	}
	waitFiefSays(t, k, "every order to be filled and booked to the fief", `SELECT CASE WHEN count(*) > 0 AND `+openOrders+` = 0 AND count(*) =
		(SELECT count(*) FROM execution.fill f JOIN execution.intent i USING (intent_id) WHERE i.fief_id = '`+tradingFief+`') THEN 'booked ' ELSE 'waiting ' END
		|| count(*) || ', open ' || `+openOrders+` FROM fiefs.booking`, "booked")
	return wake
}

// marketTrades reports whether the simulated venue trades at the time now, and the day is the same in Warsaw, where the
// venue is, as in UTC, in which the agent asks for its prices: only then does a buy at the last close fill at once.
func marketTrades(t *testing.T, now time.Time) bool {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	day, err := kernel.ParseDate(now.In(loc).Format(time.DateOnly))
	if err != nil {
		t.Fatal(err)
	}
	return day.String() == now.UTC().Format(time.DateOnly) && execution.SimulatedTradingDay(day)
}

// killAgent kills the agent as the owner does, and waits until the kill is done with its fief.
func killAgent(t *testing.T, k *kube, o *owner) {
	t.Helper()
	did := o.sign(t, "kill", "/fiefs/kill?scope=agent&id="+tradingAgent)
	if !strings.HasPrefix(did.Path, "/fiefs/kills/") {
		t.Fatalf("the kill led to %s, want the page of the kill:\n%s", did.Path, excerpt(did.Body))
	}
	waitFiefSays(t, k, "the kill to suspend the fief", `SELECT state || ' ' || suspension FROM fiefs.fief`, "suspended kill")
	waitFiefSays(t, k, "the kill to leave no order open", `SELECT 'open ' || `+openOrders+` || ', waiting ' ||
		count(*) FILTER (WHERE state IN ('reserved', 'awaiting_approval')) FROM execution.intent`, "open 0, waiting 0")
}

// checkEndedWakeTakesNoOrder checks that a wake that is over takes no order, though it comes with the agent's own token.
// It would be refused without the kill too.
func checkEndedWakeTakesNoOrder(t *testing.T, k *kube, wake string) {
	t.Helper()
	pod, err := k.runningPod(t.Context(), namespace, coreDeployment)
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + k.forwardPod(t, namespace, podPort{pod: pod, port: corePluginPort})
	token := k.token(t, plugins.ServiceAccountName(tradingAgent), plugins.CoreAudience)
	core := agentv1connect.NewAgentToolsServiceClient(http.DefaultClient, base, connectrpc.WithInterceptors(withBearer(token)))
	isin, symbol, _ := strings.Cut(zlotyInstruments(t)[0], " ")
	_, err = core.SubmitIntent(t.Context(), connectrpc.NewRequest(&agentv1.SubmitIntentRequest{
		WakeId: wake, IntentId: "after-the-kill", Instrument: &agentv1.Instrument{Isin: isin, Symbol: symbol}, Side: agentv1.Side_SIDE_BUY,
		Quantity: "1", LimitPrice: &agentv1.Money{Amount: "1", Currency: "PLN"}, ThesisVersion: 1,
	}))
	if why, _ := openfief.CallRefusal(err); why != agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER {
		t.Errorf("an order in a wake that is over: %v (%v), want it refused as one", why, err)
	}
}

// checkAgentStaysAsleep is a smoke check: for longer than the core takes between two looks, no wake of the killed agent
// starts and no order comes. Nothing may have been there to wake it for. That a kill holds what would wake an agent is
// TestDecide's, in internal/orchestration.
func checkAgentStaysAsleep(t *testing.T, k *kube) {
	t.Helper()
	seen, err := agentTraces(t.Context(), k)
	if err != nil {
		t.Fatal(err)
	}
	quiet := time.Now().Add(quietFor)
	err = waitFor(t.Context(), agentTimeout, func(ctx context.Context) (string, bool, error) {
		now, readErr := agentTraces(ctx, k)
		if readErr != nil {
			return "", false, fmt.Errorf("%w: %w", errRetry, readErr)
		}
		if !slices.Equal(now, seen) {
			t.Fatalf("after the kill the agent's wakes and orders went from %v to %v, want them as they were", seen, now)
		}
		return "quiet", time.Now().After(quiet), nil
	})
	if err != nil {
		t.Fatalf("watching the killed agent: %v", err)
	}
}

// agentTraces are how often the fief's agent was awake, and how many orders it has sent.
func agentTraces(ctx context.Context, k *kube) ([]string, error) {
	return queryLinesCtx(ctx, k, `SELECT (SELECT count(*) FROM orchestration.wake`+ofTradingFief+` AND awake_at IS NOT NULL) || ' wakes, ' ||
		(SELECT count(*) FROM execution.intent`+ofTradingFief+`) || ' orders'`)
}
