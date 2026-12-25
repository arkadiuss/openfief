package main

import (
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestAFiefSellsWhatItHoldsInOneOrder has the owner take an instrument off the list and
// lower the maximum notional once the fief holds 20 units of it. It buys no more, and still
// sells all of them in one order. A sale of more, or of an instrument it doesn't hold, is
// rejected without the market data being asked for.
func TestAFiefSellsWhatItHoldsInOneOrder(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 10)
	f.buy(t, "fief-1", "buy-2", 10)
	isin, err := ledger.ParseISIN("PLTEST000028")
	noErr(t, "the ISIN", err)
	other := ledger.Instrument{ISIN: isin, Symbol: "TESTB"}
	narrow := f.rules(t, func(s *fiefs.RuleSpec) { s.Instruments, s.MaxNotional = []ledger.Instrument{other}, zloty(t, "99") })
	noErr(t, "changing the rules", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, narrow), newApproval()))
	asked := f.countsMarket()
	rejected := func(id string, side execution.Side, n int64, in ledger.Instrument, by ...execution.RuleID) {
		t.Helper()
		s := f.submission(t, "fief-1", id, side, n)
		s.Request.Instrument = in
		i, bad := f.ledger.Submit(t.Context(), s)
		noErr(t, "submitting", bad)
		if i.State != execution.StateRejected || !slices.Equal(i.Decision.Rules, by) {
			t.Errorf("%s is %s by %v, want %v to reject it", id, i.State, i.Decision.Rules, by)
		}
	}
	rejected("buy-3", execution.SideBuy, 1, f.in, execution.RuleScopeNotional, execution.RuleAllowList)
	rejected("too-many", execution.SideSell, 21, f.in, execution.RuleNoLeverage)
	rejected("not-held", execution.SideSell, 1, other, execution.RuleNoLeverage)
	if n := asked.Load(); n != 0 {
		t.Errorf("the market data was asked for %d times about intents that can't be", n)
	}
	i := f.place(t, "fief-1", "sell-1", execution.SideSell, 20)
	if _, err = f.fill(t, i, f.fillOf(t, "exec-sell-1", 20)); err != nil {
		t.Fatalf("filling the sale: %v", err)
	}
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling the sale", err)
	if lots := f.get(t, "fief-1").Lots; len(lots) != 0 {
		t.Errorf("sold whole, the fief still has %d lots", len(lots))
	}
	rejected("sell-2", execution.SideSell, 1, f.in, execution.RuleNoLeverage)
}

// TestAnApprovedSaleIgnoresAShorterList has a sale wait for the owner while they take its
// instrument off the list: approving it routes it.
func TestAnApprovedSaleIgnoresAShorterList(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 10)
	_, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeApproveEach, "")
	noErr(t, "changing the mode", err)
	f.submit(t, "fief-1", "sell-1", execution.SideSell, 10)
	f.changeRuleSets(t, "UPDATE fiefs.rule_set SET symbols = '{OTHER}', max_notional = 99")
	got, err := f.ledger.Approve(t.Context(), "sell-1", newApproval())
	noErr(t, "approving", err)
	if got.Result.Outcome != execution.ApprovalRouted {
		t.Errorf("the approval came out as %s by %v, want the sale routed", got.Result.Outcome, got.Result.Intent.RoutingDecision.Rules)
	}
}
