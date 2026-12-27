package main

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
)

// TestTheOwnerSignsWhatAgentsTradeWith goes through the approvals as serve makes them: the
// owner signs a new fief in approve-each mode, which the activation makes active, and then the
// order of its agent, which the core put before them by itself, and which then goes to the
// broker (D-244).
func TestTheOwnerSignsWhatAgentsTradeWith(t *testing.T) {
	t.Parallel()
	b, ctx, in := buildTradingOn(t), t.Context(), demoBank(t)
	b.loads(t)
	b.savesThesis(t)
	b.proposes(t, "fief-2")
	rules := tradingRules(t, in)
	id, err := b.asking.AskNewFief(ctx, ownerSessionID, "fief-2", &fiefsapp.FiefTerms{
		ThesisVersion: 1, Account: demo.AgentsAccount, Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(20, 0), Rules: *rules,
	})
	noErr(t, "asking for the fief", err)
	b.signs(t, identity.ApprovalID(id))
	b.activation.round(ctx)
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	taken, err := b.intents.Submit(ctx, b.asks(t, "fief-2", "buy", in))
	noErr(t, "an intent", err)
	if taken.State != execution.StateAwaitingApproval {
		t.Fatalf("the intent is %s by %v, want awaiting_approval", taken.State, taken.Decision.Rules)
	}
	noErr(t, "a run before the approval", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 0)
	b.driver.round(ctx)
	var order identity.ApprovalID
	noErr(t, "the request", b.pool.QueryRow(ctx, "SELECT id FROM identity.approvals WHERE kind = $1 AND state = 'open'", approvals.KindOrder).Scan(&order))
	b.signs(t, order)
	noErr(t, "placing the order", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 1)
}

// savesThesis stores the thesis of the fiefs under test.
func (b *builtTrading) savesThesis(t *testing.T) {
	t.Helper()
	noErr(t, "saving the thesis", thesispg.New(joined(b.pool)).Save(t.Context(), fiefThesis, 0, time.Now(), draftSaying(t, "Demand lasts."), nil))
}

// signs has the owner sign the request id.
func (b *builtTrading) signs(t *testing.T, id identity.ApprovalID) {
	t.Helper()
	a, err := b.owner.auth.Approval(t.Context(), localUI, b.owner.session, id)
	noErr(t, "reading the request", err)
	b.owner.approves(t, &a.Request)
}

// tradingRules let an agent trade in for a day.
func tradingRules(t *testing.T, in ledger.Instrument) *fiefs.RuleSet {
	t.Helper()
	rules, err := fiefs.NewRuleSet(&fiefs.RuleSpec{
		Instruments: []ledger.Instrument{in}, Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: zloty(t, "2000"),
		Expires: time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour), BandPercent: kernel.NewDecimal(10, 0), MaxIntents: 100, Window: time.Hour, MinTurnover: zloty(t, "1000"),
	}, zloty(t, "0").Currency())
	noErr(t, "the rules", err)
	return &rules
}

// TestNoTradingWithoutTheOwnersApproval builds the trading without the approvals, which would
// leave every order in approve-each mode waiting for nobody: it fails.
func TestNoTradingWithoutTheOwnersApproval(t *testing.T) {
	t.Parallel()
	cfg := &serveConfig{Trading: tradingConfig{Mode: tradingSimulated}}
	if _, _, err := buildTrading(t.Context(), nil, cfg, nil, nil, nil, time.Now, quiet()); !errors.Is(err, errNoApprovals) {
		t.Errorf("trading without approvals: %v, want errNoApprovals", err)
	}
}

// TestApprovalsAreServedWithTheTrading starts the core with trading off and on: only with it are
// there kinds of approval, every one there is, and the service the UI shows them from.
func TestApprovalsAreServedWithTheTrading(t *testing.T) {
	t.Parallel()
	for mode, want := range map[tradingMode][]identity.ApprovalKind{
		tradingOff: nil,
		tradingSimulated: {
			approvals.KindLeaseChange, approvals.KindModeChange, approvals.KindNewFief, approvals.KindOrder,
			approvals.KindReapproval, approvals.KindRuleChange, approvals.KindSettingsChange, approvals.KindKillClear,
		},
	} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			dsn := emptyDatabase(t)
			var kinds []identity.ApprovalKind
			_, ports, _ := startCorePorts(t, dsn, nil, func(cfg *serveConfig) {
				cfg.Trading.Mode = mode
				cfg.offerApprovals()
				noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
				t.Cleanup(cfg.Trading.Pools.Close)
				kinds = slices.Sorted(maps.Keys(cfg.Auth.ApprovalKinds))
			})
			slices.Sort(want)
			if diff := cmp.Diff(want, kinds); diff != "" {
				t.Errorf("kinds of approval (-want +got):\n%s", diff)
			}
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ports.plugin.URL+identityv1connect.ApprovalServiceListApprovalsProcedure, http.NoBody)
			noErr(t, "the request", err)
			resp, err := ports.plugin.Client().Do(req)
			noErr(t, "asking the service", err)
			noErr(t, "closing the answer", resp.Body.Close())
			if there := resp.StatusCode != http.StatusNotFound; there != (mode == tradingSimulated) {
				t.Errorf("the service answers %d", resp.StatusCode)
			}
		})
	}
}
