package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The digests of two made-up images of an agent.
const (
	scriptedDigest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	otherDigest    = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
)

// TestOnlyTheScriptedAgentNeedsNoEval asks for images that look like OpenFief's scripted agent,
// and for its own on other accounts: only its exact digest at the simulated broker may trade.
func TestOnlyTheScriptedAgentNeedsNoEval(t *testing.T) {
	t.Parallel()
	const own = "registry.example/agent@" + scriptedDigest
	for name, tt := range map[string]struct {
		image   string
		account ledger.AccountID
		listed  digestList
		want    bool
	}{
		"its own":                       {own, "simulated", digestList{otherDigest, scriptedDigest}, true},
		"from another registry":         {"mirror.example/copy@" + scriptedDigest, "simulated", digestList{scriptedDigest}, true},
		"none listed":                   {own, "simulated", nil, false},
		"another digest":                {"registry.example/agent@" + otherDigest, "simulated", digestList{scriptedDigest}, false},
		"a tag beside the digest":       {"registry.example/agent:1@" + scriptedDigest, "simulated", digestList{scriptedDigest}, false},
		"a tag":                         {"registry.example/agent:1", "simulated", digestList{scriptedDigest}, false},
		"the digest alone":              {scriptedDigest, "simulated", digestList{scriptedDigest}, false},
		"nothing runs":                  {"", "simulated", digestList{scriptedDigest}, false},
		"another broker":                {own, "real", digestList{scriptedDigest}, false},
		"an account without connection": {own, "bank", digestList{scriptedDigest}, false},
		"no account":                    {own, "", digestList{scriptedDigest}, false},
	} {
		evals := agentEvals{scripted: tt.listed, connections: tradingConnections{{account: "simulated", simulated: true}, {account: "real"}}}
		if got, err := evals.MayTrade(t.Context(), tt.image, tt.account); got != tt.want || err != nil {
			t.Errorf("%s: %t, %v; want %t", name, got, err, tt.want)
		}
	}
}

// TestAnOrderWaitsForItsAgentsVersion has an approved order wait while its agent's version is being
// replaced: nobody knows then what the agent will run, so the order is held, not ended, and a new
// intent isn't taken and may be sent again. It goes out once the version is one that may trade.
func TestAnOrderWaitsForItsAgentsVersion(t *testing.T) {
	t.Parallel()
	b, ctx, in := buildTradingOn(t), t.Context(), demoBank(t)
	b.loads(t)
	b.opens(t, in)
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	runs := b.agents.records[0].Running
	taken, err := b.ledger.Submit(ctx, b.asks(t, "fief-1", "waits", in))
	noErr(t, "sending the intent", err)
	b.agents.records[0].Running = ""
	if _, err = b.ledger.Route(ctx, taken.ID); !errors.Is(err, executionapp.ErrUnavailable) || !errors.Is(err, fiefsapp.ErrAgentNotRunning) {
		t.Errorf("routing while no version runs: %v, want ErrUnavailable for ErrAgentNotRunning", err)
	}
	_, refused := b.intents.Submit(ctx, b.asks(t, "fief-1", "later", in))
	if code := executionapp.ForAgent("", nil, refused).Code; code != executionapp.AgentUnavailable {
		t.Errorf("a new intent meanwhile: %v, which the agent is told as %q, want unavailable", refused, code)
	}
	b.agents.records[0].Running = runs
	_, err = b.ledger.Route(ctx, taken.ID)
	noErr(t, "routing once it runs", err)
	kept, err := executionpg.New(joined(b.pool)).List(ctx, "fief-1", false, "", 10)
	noErr(t, "reading the intent", err)
	if len(kept) != 1 || kept[0].State != execution.StateRouted {
		t.Errorf("once it runs the intents are %+v, want the first alone, routed", kept)
	}
}

// TestAnUpgradedAgentTradesByItsDigest upgrades the scripted agent, under the same install, to an
// image that isn't listed: with the parts that serve makes its intents are refused as drafts from
// then on, though nobody changed the fief, and the image from before trades again.
func TestAnUpgradedAgentTradesByItsDigest(t *testing.T) {
	t.Parallel()
	b, ctx, in := buildTradingOn(t), t.Context(), demoBank(t)
	b.loads(t)
	b.opens(t, in)
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	b.agents.records[0].Running = "registry.example/agent@" + otherDigest
	if _, err := b.intents.Submit(ctx, b.asks(t, "fief-1", "upgraded", in)); !errors.Is(err, fiefs.ErrDraftOnly) || !errors.Is(err, fiefsapp.ErrNotEvaluated) {
		t.Errorf("an intent of the upgraded agent: %v, want ErrDraftOnly for ErrNotEvaluated", err)
	}
	b.proposes(t, "fief-2")
	if err := b.approves(t, "fief-2", in); !errors.Is(err, fiefsapp.ErrNotEvaluated) {
		t.Errorf("approving another fief for it: %v, want ErrNotEvaluated", err)
	}
	b.agents.records[0].Running = "registry.example/agent@" + scriptedDigest
	taken, err := b.intents.Submit(ctx, b.asks(t, "fief-1", "back", in))
	if err != nil || taken.State != execution.StateRouted {
		t.Errorf("an intent of the image from before is %s, %v; want it routed", taken.State, err)
	}
	if !strings.HasPrefix(string(taken.ID), "back.") || taken.Fief != "fief-1" {
		t.Errorf("the intent is %s of %s", taken.ID, taken.Fief)
	}
}

// TestNotEvaluatedAgentsModes has an agent whose version passed no eval, or of which nobody knows,
// get each mode in each way there is: it gets none but draft_only, and is lowered as ever.
func TestNotEvaluatedAgentsModes(t *testing.T) {
	t.Parallel()
	unknown := func(f *ledgerFixture) { f.sources.down = "evals" }
	for name, tt := range map[string]struct {
		set  func(*ledgerFixture)
		want error
	}{
		"not evaluated": {func(f *ledgerFixture) { f.sources.drafts = true }, fiefsapp.ErrNotEvaluated},
		"not known":     {unknown, fiefsapp.ErrAgentUnknown},
		"runs nothing":  {func(f *ledgerFixture) { f.sources.agent = &fiefsapp.AgentInstall{UID: "uid-of-agent-1"} }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "1000", fiefs.ModeApproveEach)
			f.open(t, "fief-2", "1000", fiefs.ModeDraftOnly)
			f.propose(t, "fief-3", "1000")
			tt.set(f)
			change := func(fief fiefs.ID, to fiefs.Mode) error {
				_, err := f.ledger.ChangeMode(t.Context(), fief, to, newApproval())
				return err //nolint:wrapcheck // the test matches the error itself
			}
			refused := map[string]error{
				"raising to autotrade":       change("fief-1", fiefs.ModeAutotrade),
				"raising a fief that drafts": change("fief-2", fiefs.ModeApproveEach),
				"approving for each order":   f.fiefs.Approve(t.Context(), "fief-3", terms(fiefs.ModeApproveEach)),
			}
			for what, err := range refused {
				if want := tt.want; (want == nil && err == nil) || !errors.Is(err, want) && want != nil {
					t.Errorf("%s: %v, want %v", what, err, want)
				}
			}
			noErr(t, "lowering", change("fief-1", fiefs.ModeDraftOnly))
			if tt.want != nil {
				noErr(t, "approving for drafts", f.fiefs.Approve(t.Context(), "fief-3", terms(fiefs.ModeDraftOnly)))
			}
		})
	}
}

// TestNotEvaluatedAgentIsNotMadeActiveAgain has the owner approve a suspended fief again after its
// agent was upgraded to a version that passed no eval: only to draft.
func TestNotEvaluatedAgentIsNotMadeActiveAgain(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "1000", fiefs.ModeAutotrade)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	f.sources.drafts = true
	for _, mode := range []fiefs.Mode{"", fiefs.ModeApproveEach} {
		if _, bad := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: mode}); !errors.Is(bad, fiefsapp.ErrNotEvaluated) {
			t.Errorf("making it active again in %q: %v, want ErrNotEvaluated", mode, bad)
		}
	}
	_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeDraftOnly})
	noErr(t, "making it active again to draft", err)
}

// TestNotEvaluatedAgentsOrders upgrades an agent to a version that passed no eval while its orders
// wait: they are refused and released as they are routed or approved, and nothing happens to them
// while nobody knows.
func TestNotEvaluatedAgentsOrders(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		mode fiefs.Mode
		do   func(context.Context, *ledgerFixture) error
	}{
		"routed": {fiefs.ModeAutotrade, func(ctx context.Context, f *ledgerFixture) error {
			_, err := f.ledger.Route(ctx, "buy-1")
			return err //nolint:wrapcheck // the test matches the error itself
		}},
		"approved": {fiefs.ModeApproveEach, func(ctx context.Context, f *ledgerFixture) error {
			_, err := f.ledger.Approve(ctx, "buy-1", newApproval())
			return err //nolint:wrapcheck // the test matches the error itself
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", tt.mode)
			was := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			f.sources.down = "evals"
			if err := tt.do(t.Context(), f); !errors.Is(err, executionapp.ErrUnavailable) {
				t.Errorf("while nobody knows: %v, want ErrUnavailable", err)
			}
			if got := f.placedOf(t, "buy-1").Intent.State; got != was.State {
				t.Errorf("while nobody knows the intent is %s, want it %s", got, was.State)
			}
			f.sources.down, f.sources.drafts = "", true
			noErr(t, "once it is known", tt.do(t.Context(), f))
			f.wantEndedBy(t, "buy-1", execution.RuleAgentEval)
		})
	}
}

// TestNotEvaluatedAgentsIntents has a version that passed no eval send an intent, one nobody knows
// of, and another install than the fief's: none is taken, nothing is reserved, and each is told why
// by a code of its own.
func TestNotEvaluatedAgentsIntents(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set  func(*ledgerFixture, *executionapp.Submission)
		want error
		code executionapp.AgentCode
	}{
		"not evaluated":   {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.drafts = true }, fiefs.ErrDraftOnly, executionapp.AgentDraftOnly},
		"not known":       {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.down = "evals" }, executionapp.ErrUnavailable, executionapp.AgentUnavailable},
		"another install": {func(_ *ledgerFixture, s *executionapp.Submission) { s.Install = "uid-old" }, fiefsapp.ErrAgentReplaced, executionapp.AgentNotActive},
		"uninstalled":     {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.agent = &fiefsapp.AgentInstall{} }, fiefsapp.ErrAgentNotInstalled, executionapp.AgentNotActive},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2)
			tt.set(f, s)
			_, err := f.ledger.Submit(t.Context(), s)
			if !errors.Is(err, tt.want) {
				t.Errorf("submitting: %v, want %v", err, tt.want)
			}
			if got := executionapp.ForAgent(s.Request.ID, nil, err).Code; got != tt.code {
				t.Errorf("the agent is told %s, want %s", got, tt.code)
			}
			if usage := f.usage(t, "fief-1"); usage != "0 0 0 0" {
				t.Errorf("fief-1 has %s in use, want nothing", usage)
			}
		})
	}
}

// TestSentAgainIsTaken has an intent taken whose answer the agent never got, then has the fief
// take none any more, for each reason: sent again it is told that its ID is taken, and a new
// intent is told the reason.
func TestSentAgainIsTaken(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set  func(*testing.T, *ledgerFixture)
		code executionapp.AgentCode
	}{
		"a kill": {func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
			noErr(t, "killing", err)
		}, executionapp.AgentKilled},
		"no eval": {func(_ *testing.T, f *ledgerFixture) { f.sources.drafts = true }, executionapp.AgentDraftOnly},
		"draft-only mode": {func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			_, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, "")
			noErr(t, "lowering the mode", err)
		}, executionapp.AgentDraftOnly},
		"uninstalled":       {func(_ *testing.T, f *ledgerFixture) { f.sources.agent = &fiefsapp.AgentInstall{} }, executionapp.AgentNotActive},
		"it expired":        {func(_ *testing.T, f *ledgerFixture) { f.at = f.at.Add(2 * time.Hour) }, executionapp.AgentInvalid},
		"the thesis is new": {func(_ *testing.T, f *ledgerFixture) { f.sources.followed = []int{2} }, executionapp.AgentInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			first := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2)
			first.ExpiresAt = f.at.Add(time.Hour)
			_, err := f.ledger.Submit(t.Context(), first)
			noErr(t, "submitting", err)
			tt.set(t, f)
			another := *first
			another.Request.ID = "buy-2"
			for s, want := range map[*executionapp.Submission]executionapp.AgentCode{first: executionapp.AgentIDTaken, &another: tt.code} {
				_, err := f.ledger.Submit(t.Context(), s)
				if got := executionapp.ForAgent(s.Request.ID, nil, err).Code; got != want {
					t.Errorf("%s is told %q for %v, want %q", s.Request.ID, got, err, want)
				}
			}
		})
	}
}

// unfoundIntents is the store of the intents that can't say whose an ID is.
type unfoundIntents struct {
	*executionpg.Store
}

// Fief fails.
func (unfoundIntents) Fief(context.Context, execution.IntentID) (fiefs.ID, error) {
	return "", errSourceDown
}

// TestSentAgainUnderAnothersID refuses an intent with the reason though another fief has one of
// its ID, and says that nobody can tell when that can't be read.
func TestSentAgainUnderAnothersID(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	_, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2))
	noErr(t, "submitting", err)
	f.sources.drafts = true
	blind := executionapp.New(f.store, unfoundIntents{executionpg.New(joined(f.pool))}, f.sources, f.fiefs, f.sources, f.outbox)
	for want, l := range map[executionapp.AgentCode]*executionapp.BudgetLedger{executionapp.AgentDraftOnly: f.ledger, executionapp.AgentUnavailable: blind} {
		_, err := l.Submit(t.Context(), f.submission(t, "fief-2", "buy-1", execution.SideBuy, 2))
		if got := executionapp.ForAgent("buy-1", nil, err).Code; got != want {
			t.Errorf("fief-2 is told %q for %v, want %q", got, err, want)
		}
	}
}

// TestOwnersSaleNeedsNoEval has the owner sell what a suspended fief holds whose agent passed no
// eval: the sale is theirs, and goes out.
func TestOwnersSaleNeedsNoEval(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.sources.drafts = true
	f.saleOpen(t)
	if f.openSale() == "" {
		t.Error("the owner's sale isn't at the broker")
	}
}
