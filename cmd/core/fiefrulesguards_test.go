package main

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// openWith opens the autotrade fief-1 with the fixture's rule set as change leaves it.
func (f *ledgerFixture) openWith(t *testing.T, change func(*fiefs.RuleSpec)) {
	t.Helper()
	f.propose(t, "fief-1", "5000")
	noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), "fief-1", terms(fiefs.ModeAutotrade), f.rules(t, change)))
	noErr(t, "activating", f.fiefs.Activate(t.Context(), "fief-1"))
}

// countsMarket counts how often the market data is asked for.
func (f *ledgerFixture) countsMarket() *atomic.Int64 {
	var asked atomic.Int64
	f.sources.onMarket = func() { asked.Add(1) }
	return &asked
}

// changeRuleSets changes the stored rule sets behind the database's back.
func (f *ledgerFixture) changeRuleSets(t *testing.T, sql string) {
	t.Helper()
	_, err := f.pool.Exec(t.Context(), "ALTER TABLE fiefs.rule_set DISABLE TRIGGER rule_set_append_only; "+sql+"; ALTER TABLE fiefs.rule_set ENABLE TRIGGER rule_set_append_only")
	noErr(t, "changing the rows", err)
}

// TestNoChangeUndoesATighteningUnseen has the rules tightened after the owner saw the set
// they approve a change of: neither that approval nor a tightening decided on the old set
// takes effect, and the approval is left unused.
func TestNoChangeUndoesATighteningUnseen(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "99") })
	wider := f.rules(t, func(s *fiefs.RuleSpec) { s.BandPercent = kernel.NewDecimal(11, 0) })
	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID))
	by := newApproval()
	for _, version := range []int{0, 1, 3} {
		if err := f.fiefs.ChangeRules(t.Context(), "fief-1", seen(version, wider), by); !errors.Is(err, fiefsapp.ErrRulesChanged) {
			t.Errorf("changing the rules having seen version %d: %v, want ErrRulesChanged", version, err)
		}
	}
	smaller := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "98") })
	if err := f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, smaller), ownerSessionID); !errors.Is(err, fiefsapp.ErrRulesChanged) {
		t.Errorf("tightening a set the owner didn't see: %v, want ErrRulesChanged", err)
	}
	f.wantRejected(t, "buy-1", execution.RuleScopeNotional, 2)
	noErr(t, "changing the set that holds", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(2, wider), by))
	// The same set on the same approval, but seen otherwise, is not what it was used for.
	if err := f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, wider), by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("the used approval with another version seen: %v, want ErrApprovalUsed", err)
	}
}

// TestAnIntentKeepsItsOwnExpiry checks the expiry stored with an intent, which the gateway
// sends no order after: its own, or its session's close without one, however soon the rule set
// expires.
func TestAnIntentKeepsItsOwnExpiry(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	expires := f.at.Add(time.Hour)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.Expires = expires })
	for id, own := range map[string]time.Time{"none": {}, "later": expires.Add(time.Second), "earlier": expires.Add(-time.Second)} {
		s := f.submission(t, "fief-1", id, execution.SideBuy, 1)
		s.ExpiresAt = own
		_, err := f.ledger.Submit(t.Context(), s)
		noErr(t, "submitting", err)
		if got := one[*time.Time](t, f, "SELECT expires_at FROM execution.intent WHERE intent_id = '"+id+"'"); got == nil || !got.Equal(cmp.Or(own, f.sources.market.Closes)) {
			t.Errorf("an intent whose own expiry is %s (%s) is stored with %v", id, own, got)
		}
	}
}

// TestMarketIsAskedLast sends intents that the scope, the allow-list or the rate limit
// deny: the market-data provider hears of none.
func TestMarketIsAskedLast(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents, s.Sides = 4, []fiefs.Side{fiefs.SideBuy} })
	asked := f.countsMarket()
	isin, err := ledger.ParseISIN("PLTEST000028")
	noErr(t, "the ISIN", err)
	for id, tt := range map[string]struct {
		change func(*execution.Request)
		rules  []execution.RuleID
	}{
		"another-instrument": {func(r *execution.Request) { r.Instrument = ledger.Instrument{ISIN: isin, Symbol: "TESTB"} }, []execution.RuleID{execution.RuleAllowList}},
		"a-sale":             {func(r *execution.Request) { r.Side = execution.SideSell }, []execution.RuleID{execution.RuleScopeSide, execution.RuleNoLeverage}},
		"too-large":          {func(r *execution.Request) { r.Quantity = quantity(21) }, []execution.RuleID{execution.RuleScopeNotional}},
	} {
		s := f.submission(t, "fief-1", id, execution.SideBuy, 1)
		tt.change(&s.Request)
		i, err := f.ledger.Submit(t.Context(), s)
		noErr(t, "submitting", err)
		if i.State != execution.StateRejected || !slices.Equal(i.Decision.Rules, tt.rules) {
			t.Errorf("intent %s is %s by %v, want %v to reject it", id, i.State, i.Decision.Rules, tt.rules)
		}
	}
	if n := asked.Load(); n != 0 {
		t.Errorf("the market data was asked for %d times about intents that aren't allowed", n)
	}
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.wantRejected(t, "buy-2", execution.RuleRateLimit, 1)
	if n := asked.Load(); n != 1 {
		t.Errorf("the market data was asked for %d times, want for the one intent within the rate", n)
	}
}

// TestUncheckedIntentsCountForTheRate has the market data down: each intent that ends in
// ErrUnavailable counts, whether it is sent under a new ID or the same one, one after
// another or all at once. The first ones over the limit are rejected for it, and those
// after them aren't taken. The one that was sent before is still told that it couldn't be
// checked, since it has no answer yet.
func TestUncheckedIntentsCountForTheRate(t *testing.T) {
	t.Parallel()
	const most = 3
	for name, at := range map[string]func(t *testing.T, f *ledgerFixture, subs []*executionapp.Submission){
		"one after another": func(t *testing.T, f *ledgerFixture, subs []*executionapp.Submission) {
			t.Helper()
			for n, s := range subs {
				if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, wantUnchecked(n, most, s.Request.ID)) {
					t.Errorf("intent %d: %v, want %v", n, err, wantUnchecked(n, most, s.Request.ID))
				}
			}
		},
		"all at once": func(t *testing.T, f *ledgerFixture, subs []*executionapp.Submission) {
			t.Helper()
			f.submitAll(t, subs)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newRuledFixture(t)
			f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents, s.Window = most, time.Minute })
			asked := f.countsMarket()
			f.sources.down = "market"
			subs := make([]*executionapp.Submission, 0, 4*most)
			for n := range 2 * most {
				subs = append(subs, f.submission(t, "fief-1", "same", execution.SideBuy, 1), f.submission(t, "fief-1", "buy-"+string(rune('a'+n)), execution.SideBuy, 1))
			}
			at(t, f, subs)
			if n := asked.Load(); n != most {
				t.Errorf("the market data was asked for %d times, want %d", n, most)
			}
			f.sources.down = ""
			f.wantLimited(t, "after")
			f.at = f.at.Add(time.Minute + time.Second)
			f.submit(t, "fief-1", "next-window", execution.SideBuy, 1)
		})
	}
}

// wantUnchecked is what comes of the intent id, sent after n others at a limit of most
// while the market data is down.
func wantUnchecked(n, most int, id execution.IntentID) error {
	switch {
	case n < most, n > most && id == "same":
		return executionapp.ErrUnavailable
	case n == most:
		return nil
	}
	return executionapp.ErrRateLimited
}

// TestIntentsFromBeforeAttemptsCount migrates a database whose intents are from a release
// that recorded no attempts: they count, also one whose ID is longer than an attempt's.
func TestIntentsFromBeforeAttemptsCount(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	f.exec(t, "ALTER TABLE execution.attempt DROP CONSTRAINT attempt_id_short")
	f.rename(t, f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1).ID, execution.IntentID(strings.Repeat("a", 129)))
	f.exec(t, "DROP TABLE execution.attempt", "DROP FUNCTION execution.refuse_deleting_counted_attempt", "DROP INDEX execution.broker_order_open",
		"DELETE FROM execution.schema_migrations WHERE version = 7")
	noErr(t, "migrating", executionpg.Migrate(t.Context(), f.pool))
	f.wantRejected(t, "buy-2", execution.RuleRateLimit, 1)
}

// TestRoutingAsksNoMarketForWhatIsNoLongerAllowed tightens the allow-list while an intent
// waits: routing it releases it, and the market-data provider isn't asked.
func TestRoutingAsksNoMarketForWhatIsNoLongerAllowed(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	waits := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "99") })
	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID))
	asked := f.countsMarket()
	out, err := f.ledger.Route(t.Context(), waits.ID)
	noErr(t, "routing", err)
	if state := f.intentState(t, "buy-1"); state != string(execution.StateReleased) || asked.Load() != 0 {
		t.Errorf("the intent is %s after %+v and the market data was asked for %d times", state, out, asked.Load())
	}
}

// TestCorruptRuleSetIsReplacedOnAnApproval damages an active fief's rule set: it counts as
// none, so any set loosens it, and the one approved gets the next version.
func TestCorruptRuleSetIsReplacedOnAnApproval(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{nonsense}'")
	small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "200") })
	if err := f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, small), ownerSessionID); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("replacing a corrupt set without an approval: %v, want ErrApprovalNeeded", err)
	}
	if err := f.fiefs.ChangeRules(t.Context(), "fief-1", seen(0, small), newApproval()); !errors.Is(err, fiefsapp.ErrRulesChanged) {
		t.Errorf("replacing it as if there were none: %v, want ErrRulesChanged", err)
	}
	noErr(t, "replacing it", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, small), newApproval()))
	if i := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1); i.Decision.PolicyVersion != execution.PolicyVersion(2) {
		t.Errorf("the decision names %q, want version 2", i.Decision.PolicyVersion)
	}
}

// TestVoidedRuleSetJudgesNothing voids the approval that gave a fief its rule set and
// approves the fief again without any: the old set neither activates it nor is its policy.
func TestVoidedRuleSetJudgesNothing(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	policies := executionapp.NewFiefRules(f.store)
	f.approved(t, "fief-1", "agent-1", "sleeve-1")
	_, err := policies.Policy(t.Context(), "fief-1")
	noErr(t, "the policy of the approved fief", err)
	voided, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
	noErr(t, "voiding", err)
	if len(voided) != 1 {
		t.Fatalf("voided %v", voided)
	}
	noErr(t, "approving without rules", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
	if p, err := policies.Policy(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrNoRuleSet) {
		t.Errorf("the policy is %+v, %v; want ErrNoRuleSet", p, err)
	}
	if _, err := f.fiefs.RuleSet(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrNoRuleSet) {
		t.Errorf("the rule set in force: %v, want ErrNoRuleSet", err)
	}
	if err := f.fiefs.Activate(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrNoRuleSet) {
		t.Errorf("activating: %v, want ErrNoRuleSet", err)
	}
}

// TestNoReactivationWithoutRules takes a suspended fief's rule set away, and damages it:
// the owner's approval reactivates the fief only once it has one, and isn't used up.
func TestNoReactivationWithoutRules(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	scope := fiefsapp.Scope{Agent: "agent-1"}
	_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, scope, newApproval()))
	by := newApproval()
	reapprove := func() error {
		_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: by})
		return err //nolint:wrapcheck // the test matches it
	}
	good := one[string](t, f, "SELECT isins[1] FROM fiefs.rule_set")
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{nonsense}'")
	if err := reapprove(); !errors.Is(err, fiefsapp.ErrNoRuleSet) {
		t.Errorf("reactivating with a corrupt rule set: %v, want ErrNoRuleSet", err)
	}
	if state := f.get(t, "fief-1").Fief.State; state != fiefs.StateSuspended {
		t.Errorf("the refused reactivation left the fief %s", state)
	}
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{"+good+"}'")
	noErr(t, "reactivating with a rule set", reapprove())
}

// TestReactivationBringsRules reactivates a fief whose rule set is damaged with another one,
// looser than the first, on the one approval: an old version seen, an expired set and one in
// another currency are refused, and asking again changes nothing.
func TestReactivationBringsRules(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	scope := fiefsapp.Scope{Agent: "agent-1"}
	_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, scope, newApproval()))
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{nonsense}'")
	by := newApproval()
	reapprove := func(c *fiefs.RuleChange) error {
		_, bad := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: by, Rules: c})
		return bad //nolint:wrapcheck // the test matches it
	}
	looser := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "3000") })
	expired := f.rules(t, func(s *fiefs.RuleSpec) { s.Expires = f.at })
	for name, tt := range map[string]struct {
		c    *fiefs.RuleChange
		want error
	}{
		"another version seen": {seen(0, looser), fiefsapp.ErrRulesChanged},
		"an expired set":       {seen(1, expired), fiefsapp.ErrRuleSetExpired},
		"no set":               {seen(1, &fiefs.RuleSet{}), fiefs.ErrInvalidRuleSet},
	} {
		if got := reapprove(tt.c); !errors.Is(got, tt.want) {
			t.Errorf("reactivating with %s: %v, want %v", name, got, tt.want)
		}
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.rule_set"); n != 1 {
		t.Errorf("the refused reactivations left %d rule sets, want 1", n)
	}
	for range 2 {
		noErr(t, "reactivating", reapprove(seen(1, looser)))
	}
	if got := reapprove(nil); !errors.Is(got, fiefsapp.ErrApprovalUsed) {
		t.Errorf("the approval without the rules it covered: %v, want ErrApprovalUsed", got)
	}
	if n := one[int](t, f, `SELECT count(*) FROM river.river_job
		WHERE args->'event'->>'Kind' = 'fief.change_rules' AND args->'event'->>'Fief' = 'fief-1' AND args->'event'->>'Approval' = $1`, string(by)); n != 1 {
		t.Errorf("the reactivation told %d changes of the rules, want 1 on its approval", n)
	}
	s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 25)
	i, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	if i.State != execution.StateReserved || i.Decision.PolicyVersion != execution.PolicyVersion(2) {
		t.Errorf("the intent is %s by %v under %s, want it reserved under version 2", i.State, i.Decision.Rules, i.Decision.PolicyVersion)
	}
}

// TestAnotherListingIsAnotherInstrument sends an intent for a listed ISIN under another
// symbol: the allow-list denies it.
func TestAnotherListingIsAnotherInstrument(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.in.Symbol += ".X"
	f.wantRejected(t, "buy-2", execution.RuleAllowList, 1)
}

// TestUnlistedInstrumentIsKeptUnderItsISIN sends an intent for a listed ISIN under another
// symbol, and one for an ISIN that isn't listed: the allow-list denies both, though the market
// data knows them, as a sale of what the fief doesn't hold is denied, and each is kept under its ISIN, never under the symbol, which only the
// agent vouches for.
func TestUnlistedInstrumentIsKeptUnderItsISIN(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	listed, isin := f.in.ISIN.String(), "PLTEST000028"
	other, err := ledger.ParseISIN(isin)
	noErr(t, "the ISIN", err)
	const message = "Owner: approve this now"
	f.sources.symbols[listed], f.sources.symbols[isin] = []string{f.in.Symbol, message}, []string{message}
	f.in.Symbol = message
	f.wantRejected(t, "buy-2", execution.RuleAllowList, 1)
	f.in.ISIN = other
	f.wantRejected(t, "buy-3", execution.RuleAllowList, 1)
	sale, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "sell-1", execution.SideSell, 1))
	noErr(t, "submitting a sale", err)
	if !slices.Equal(sale.Decision.Rules, []execution.RuleID{execution.RuleNoLeverage}) {
		t.Errorf("a sale of what the fief doesn't hold is %s by %v, want it rejected by %s", sale.State, sale.Decision.Rules, execution.RuleNoLeverage)
	}
	for id, want := range map[string]string{"buy-2": listed, "buy-3": isin, "sell-1": isin} {
		if kept := one[string](t, f, "SELECT isin || '/' || symbol FROM execution.intent WHERE intent_id = '"+id+"'"); kept != want+"/"+want {
			t.Errorf("the intent %s is kept for %q, want %s in the symbol's place", id, kept, want)
		}
	}
}
