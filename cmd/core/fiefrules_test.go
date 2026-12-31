package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// ruledSources are the fixture's sources with the fiefs' own rule sets.
type ruledSources struct {
	*ledgerSources
	*executionapp.FiefRules
}

func (s *ruledSources) Policy(ctx context.Context, fief fiefs.ID) (executionapp.Policy, error) {
	return s.FiefRules.Policy(ctx, fief) //nolint:wrapcheck // the rules' own error
}

func (s *ruledSources) PolicyVersion(ctx context.Context, fief fiefs.ID) (string, error) {
	return s.FiefRules.PolicyVersion(ctx, fief) //nolint:wrapcheck // the rules' own error
}

// reconciledRules are the gateway's sources with the fiefs' own rule sets.
type reconciledRules struct {
	reconciledSources

	rules *executionapp.FiefRules
}

func (s *reconciledRules) Policy(ctx context.Context, fief fiefs.ID) (executionapp.Policy, error) {
	return s.rules.Policy(ctx, fief) //nolint:wrapcheck // the rules' own error
}

func (s *reconciledRules) PolicyVersion(ctx context.Context, fief fiefs.ID) (string, error) {
	return s.rules.PolicyVersion(ctx, fief) //nolint:wrapcheck // the rules' own error
}

// newRuledFixture is the ledger's fixture with each fief judged by its own rule set.
func newRuledFixture(t *testing.T) *ledgerFixture {
	t.Helper()
	f := newLedgerFixture(t)
	sources := &ruledSources{ledgerSources: f.sources, FiefRules: executionapp.NewFiefRules(f.store)}
	f.ledger = executionapp.New(f.store, executionpg.New(joined(f.pool)), sources, f.fiefs, f.sources, f.outbox)
	return f
}

// wantRejected submits a buy of one unit in fief-1 and checks that rule alone rejects it, under
// the rule set's version.
func (f *ledgerFixture) wantRejected(t *testing.T, id string, rule execution.RuleID, version int) {
	t.Helper()
	i, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 1))
	noErr(t, "submitting", err)
	if i.State != execution.StateRejected || !slices.Equal(i.Decision.Rules, []execution.RuleID{rule}) || i.Decision.PolicyVersion != execution.PolicyVersion(version) {
		t.Errorf("intent %s is %s by %v under %s, want %s to reject it under version %d", id, i.State, i.Decision.Rules, i.Decision.PolicyVersion, rule, version)
	}
}

// seen is the change to the rule set to of an owner who saw the version.
func seen(version int, to *fiefs.RuleSet) *fiefs.RuleChange {
	return &fiefs.RuleChange{Seen: version, To: *to}
}

// TestFiefIsJudgedByItsRuleSet follows a fief's rule set from its approval through a
// tightening and a loosening: each intent is judged by the set that holds, and its
// stored decision names it.
func TestFiefIsJudgedByItsRuleSet(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	stored, err := f.fiefs.RuleSet(t.Context(), "fief-1")
	noErr(t, "reading the rule set", err)
	if !stored.Rules.Equal(f.rules(t, func(*fiefs.RuleSpec) {})) || stored.Version != 1 || stored.Approval == "" || !stored.SetAt.Equal(f.at) {
		t.Errorf("the fief has %+v", stored)
	}
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	if v := one[string](t, f, "SELECT policy_version FROM execution.policy_decision WHERE intent_id = 'buy-1'"); v != execution.PolicyVersion(1) {
		t.Errorf("the stored decision names %q", v)
	}

	small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "99") })
	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID))
	f.wantRejected(t, "buy-2", execution.RuleScopeNotional, 2)
	noErr(t, "tightening to the same", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID))
}

// TestLooseningNeedsAnApprovalUsedOnce tightens a fief's rule set and loosens it back:
// that takes the owner's approval, which works for that one change (D-244, D-276).
func TestLooseningNeedsAnApprovalUsedOnce(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "99") })
	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID))
	whole := f.rules(t, func(*fiefs.RuleSpec) {})
	if err := f.fiefs.TightenRules(t.Context(), "fief-1", seen(2, whole), ownerSessionID); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("loosening without an approval: %v, want ErrApprovalNeeded", err)
	}
	if err := f.fiefs.TightenRules(t.Context(), "fief-1", seen(2, small), ""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
		t.Errorf("tightening without the owner: %v, want ErrOwnerNeeded", err)
	}
	by := newApproval()
	noErr(t, "loosening", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(2, whole), by))
	noErr(t, "loosening again on the approval", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(2, whole), by))
	if err := f.fiefs.ChangeRules(t.Context(), "fief-1", seen(2, small), by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("another rule set on a used approval: %v, want ErrApprovalUsed", err)
	}
	if i := f.submit(t, "fief-1", "buy-3", execution.SideBuy, 1); i.Decision.PolicyVersion != execution.PolicyVersion(3) {
		t.Errorf("the decision names %q, want version 3", i.Decision.PolicyVersion)
	}

	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(3, small), ownerSessionID))
	if err := f.fiefs.ChangeRules(t.Context(), "fief-1", seen(2, whole), by); !errors.Is(err, fiefsapp.ErrApprovalSpent) {
		t.Errorf("the old approval once a tighter set holds: %v, want ErrApprovalSpent", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.rule_set WHERE fief_id = 'fief-1'"); n != 4 {
		t.Errorf("%d rule sets are kept, want 4", n)
	}
}

// TestScopeExpires has the clock reach the rule set's expiry: from then on no intent is
// taken, to sell neither, and one that waits is released when it is about to be routed or
// the owner approves it.
func TestScopeExpires(t *testing.T) {
	t.Parallel()
	for name, route := range map[fiefs.Mode]func(*testing.T, *ledgerFixture, execution.IntentID) error{
		fiefs.ModeAutotrade: func(t *testing.T, f *ledgerFixture, id execution.IntentID) error {
			t.Helper()
			_, err := f.ledger.Route(t.Context(), id)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
		fiefs.ModeApproveEach: func(t *testing.T, f *ledgerFixture, id execution.IntentID) error {
			t.Helper()
			got, err := f.ledger.Approve(t.Context(), id, newApproval())
			if got.Result.Outcome != execution.ApprovalDenied {
				t.Errorf("the approval came out as %s, want it denied", got.Result.Outcome)
			}
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
	} {
		t.Run(string(name), func(t *testing.T) {
			t.Parallel()
			f := newRuledFixture(t)
			f.openWith(t, func(s *fiefs.RuleSpec) { s.Expires = f.at.Add(time.Minute) })
			f.buy(t, "fief-1", "held", 2)
			_, err := f.ledger.ChangeMode(t.Context(), "fief-1", name, "")
			noErr(t, "changing the mode", err)
			waits := []execution.IntentID{
				f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1).ID, f.submit(t, "fief-1", "sell-1", execution.SideSell, 1).ID,
			}
			f.at = f.at.Add(time.Minute)
			f.wantRejected(t, "buy-2", execution.RuleScopeExpiry, 1)
			sale, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "sell-2", execution.SideSell, 1))
			noErr(t, "submitting a sale", err)
			if sale.State != execution.StateRejected || !slices.Equal(sale.Decision.Rules, []execution.RuleID{execution.RuleScopeExpiry}) {
				t.Errorf("the sale is %s by %v, want the scope's expiry to reject it", sale.State, sale.Decision.Rules)
			}
			for _, id := range waits {
				noErr(t, "routing "+string(id), route(t, f, id))
				if state := f.intentState(t, string(id)); state != string(execution.StateReleased) {
					t.Errorf("%s, which waited, is %s after the expiry, want it released", id, state)
				}
			}
		})
	}
}

// awaiting opens fief-1 with a scope that ends after a minute, and has an agent's intent and,
// as the owner's own sale, a second one await the owner, neither with an expiry its sender gave.
func (f *ledgerFixture) awaiting(t *testing.T) time.Time {
	t.Helper()
	ends := f.at.Add(time.Minute)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.Expires = ends })
	_, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeApproveEach, "")
	noErr(t, "changing the mode", err)
	f.submit(t, "fief-1", "agents", execution.SideBuy, 1)
	f.submit(t, "fief-1", "owners", execution.SideBuy, 1)
	f.byHand = true
	f.exec(t, "UPDATE execution.intent SET origin = 'sell_all', install_uid = NULL, expires_at = NULL WHERE intent_id = 'owners'")
	return ends
}

// wantExpired expires the intent and fails the test unless that released it, or left it
// awaiting the owner with its reservation.
func (f *ledgerFixture) wantExpired(t *testing.T, when string, id execution.IntentID, released bool) {
	t.Helper()
	before := f.get(t, "fief-1")
	out, err := f.ledger.Expire(t.Context(), id)
	noErr(t, "expiring", err)
	after := f.get(t, "fief-1")
	gone := len(before.Fief.Budget.Reservations()) - len(after.Fief.Budget.Reservations())
	state, want, less := f.intentState(t, string(id)), execution.StateAwaitingApproval, 0
	if released {
		want, less = execution.StateReleased, 1
	}
	if state != string(want) || gone != less || len(out.Released) != less {
		t.Errorf("%s expiring %s left it %s, released %v and gave back %d reservations; want it %s", when, id, state, out.Released, gone, want)
	}
	if n := one[int](t, f, `SELECT count(*) FROM river.river_job
		WHERE args->'event'->>'Kind' = 'intent.released' AND args->'event'->>'Intent' = $1 AND args->'event'->>'Cause' = 'expire'`, string(id)); n != less {
		t.Errorf("%s expiring %s told %d expiries, want %d", when, id, n, less)
	}
}

// TestAnIntentThatAwaitsTheOwnerCanEndWithTheScope has an intent with no expiry of its own
// await the owner when the scope expires. The list says when the scope ends, so whoever reads
// it can end the intent. The owner's own sale has no such end, and a fief whose rules can't be
// read keeps none from being listed, and ends none.
func TestAnIntentThatAwaitsTheOwnerCanEndWithTheScope(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		sql string
		end func(scope time.Time) time.Time
	}{
		"rules":    {"SELECT", func(scope time.Time) time.Time { return scope }},
		"no rules": {"DELETE FROM fiefs.rule_set", func(time.Time) time.Time { return time.Time{} }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newRuledFixture(t)
			ends := f.awaiting(t)
			f.changeRuleSets(t, tt.sql)
			got, err := f.ledger.Waiting(t.Context())
			noErr(t, "listing", err)
			if len(got) != 2 || !got[0].ScopeEndsAt.Equal(tt.end(ends)) || !got[0].ExpiresAt.Equal(f.sources.market.Closes) || !got[1].ScopeEndsAt.IsZero() {
				t.Errorf("the waiting intents are %+v, want the scope's end at %s for the agent's alone", got, tt.end(ends))
			}
			f.wantExpired(t, "in the scope", "agents", false)
			f.at = ends
			f.wantExpired(t, "after it", "owners", false)
			f.wantExpired(t, "after it", "agents", name == "rules")
		})
	}
}

// TestAScopeExtendedMeanwhileEndsNoIntent has the owner extend a scope that had expired when
// the waiting intents were listed, before the intent is ended: it keeps waiting until the
// later end.
func TestAScopeExtendedMeanwhileEndsNoIntent(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.at = f.awaiting(t)
	later := f.at.Add(time.Hour)
	longer := f.rules(t, func(s *fiefs.RuleSpec) { s.Expires = later })
	noErr(t, "extending the scope", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, longer), newApproval()))
	f.wantExpired(t, "once the scope is extended", "agents", false)
	f.at = later
	f.wantExpired(t, "at the later end", "agents", true)
}

// TestNoActivationWithoutApprovedRules checks every way a fief comes to have no rule set
// of its present approval: approved without one, and approved afresh without one after
// a kill voided the approval that gave it one.
func TestNoActivationWithoutApprovedRules(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	want := func(id fiefs.ID) {
		t.Helper()
		if err := f.fiefs.Activate(t.Context(), id); !errors.Is(err, fiefsapp.ErrNoRuleSet) {
			t.Errorf("activating %s: %v, want ErrNoRuleSet", id, err)
		}
	}
	f.propose(t, "fief-1", "1000")
	bare := terms(fiefs.ModeAutotrade)
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", bare))
	want("fief-1")
	if err := f.fiefs.ApproveWithRules(t.Context(), "fief-1", bare, f.rules(t, func(*fiefs.RuleSpec) {})); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("adding rules to an approval without any: %v, want ErrApprovalUsed", err)
	}

	f.approved(t, "fief-2", "agent-2", "sleeve-1")
	scope := fiefsapp.Scope{Agent: "agent-2"}
	_, err := ownerKills(t.Context(), f.ledger, scope)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, scope, newApproval()))
	noErr(t, "approving afresh without rules", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeDraftOnly)))
	want("fief-2")
}

// TestFirstRuleSetIsToldWithItsApproval checks that the approval a fief gets its first rule
// set on says so in an event of its own, once, also when it is repeated.
func TestFirstRuleSetIsToldWithItsApproval(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.propose(t, "fief-1", "10000")
	of, rules := terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})
	for range 2 {
		noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), "fief-1", of, rules))
	}
	if n := one[int](t, f, `SELECT count(*) FROM river.river_job
		WHERE args->'event'->>'Kind' = 'fief.change_rules' AND args->'event'->>'Fief' = 'fief-1' AND args->'event'->>'Approval' = $1
			AND (args->'event'->>'ThesisVersion')::int = $2`, string(of.Approval), of.Thesis.Number); n != 1 {
		t.Errorf("the approval told %d rule sets, want 1", n)
	}
}

func TestApproveWithRulesTakesAllOrNothing(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.propose(t, "fief-1", "1000")
	of := terms(fiefs.ModeAutotrade)
	rules := f.rules(t, func(*fiefs.RuleSpec) {})
	past := f.rules(t, func(s *fiefs.RuleSpec) { s.Expires = f.at })
	if err := f.fiefs.ApproveWithRules(t.Context(), "fief-1", of, past); !errors.Is(err, fiefsapp.ErrRuleSetExpired) {
		t.Errorf("approving an expired scope: %v, want ErrRuleSetExpired", err)
	}
	if err := f.fiefs.ApproveWithRules(t.Context(), "fief-1", of, &fiefs.RuleSet{}); !errors.Is(err, fiefs.ErrInvalidRuleSet) {
		t.Errorf("approving no rule set: %v, want ErrInvalidRuleSet", err)
	}
	if state := f.get(t, "fief-1").Fief.State; state != fiefs.StateProposed {
		t.Fatalf("a refused approval left the fief %s", state)
	}
	for range 2 {
		noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), "fief-1", of, rules))
	}
	other := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	if err := f.fiefs.ApproveWithRules(t.Context(), "fief-1", of, other); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("other rules on the same approval: %v, want ErrApprovalUsed", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.rule_set"); n != 1 {
		t.Errorf("%d rule sets are stored, want 1", n)
	}
}

// TestNoIntentWithoutARuleSet takes an active fief's rule set away, as a fief from before
// rule sets has none, and then gives it one that no rule set may be: nothing is taken.
func TestNoIntentWithoutARuleSet(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	refused := func(why string) {
		t.Helper()
		if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-"+why, execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("submitting with %s rule set: %v, want ErrUnavailable", why, err)
		}
	}
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{nonsense}'")
	refused("a-corrupt")
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{PLTEST000010}', currency = 'USD'")
	refused("another-currency")
	f.changeRuleSets(t, "DELETE FROM fiefs.rule_set")
	refused("no")

	// The owner's first approval of one is what it takes.
	rules := f.rules(t, func(*fiefs.RuleSpec) {})
	if err := f.fiefs.TightenRules(t.Context(), "fief-1", seen(0, rules), ownerSessionID); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("the first rule set without an approval: %v, want ErrApprovalNeeded", err)
	}
	noErr(t, "the first rule set", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(0, rules), newApproval()))
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
}

// TestNoQuoteNeverPasses: without a quote the band denies an agent's intent (D-243), and
// the owner's approval of one that waits isn't taken (D-277).
func TestNoQuoteNeverPasses(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	waits := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.sources.market.Quote = nil
	f.wantRejected(t, "buy-2", execution.RulePriceBand, 1)
	got, err := f.ledger.Approve(t.Context(), waits.ID, newApproval())
	noErr(t, "approving", err)
	if got.Result.Outcome != execution.ApprovalNotTaken || got.Result.Intent.State != execution.StateAwaitingApproval {
		t.Errorf("the approval came out as %s and left the intent %s, want it not taken", got.Result.Outcome, got.Result.Intent.State)
	}
}

// TestRuleSetsAreKept: the database changes and deletes none, and takes none out of range.
func TestRuleSetsAreKept(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	const again = `INSERT INTO fiefs.rule_set SELECT fief_id, version + 1, isins, symbols, sides, currency, max_notional, expires_at, band_percent,
		max_intents, window_seconds, min_turnover, approval_ref, set_at FROM fiefs.rule_set`
	for _, sql := range []string{
		"UPDATE fiefs.rule_set SET max_intents = 1", "DELETE FROM fiefs.rule_set", "TRUNCATE fiefs.rule_set",
	} {
		if _, err := f.pool.Exec(t.Context(), sql); err == nil {
			t.Errorf("the database took %q", sql)
		}
	}
	_, err := f.pool.Exec(t.Context(), again)
	noErr(t, "a second version", err)
	if err := f.store.AddRuleSet(t.Context(), "fief-1", &fiefsapp.StoredRuleSet{Rules: *f.rules(t, func(*fiefs.RuleSpec) {}), Version: 2, SetAt: f.at}); !errors.Is(err, fiefsapp.ErrStale) {
		t.Errorf("a version that is taken: %v, want ErrStale", err)
	}
}
