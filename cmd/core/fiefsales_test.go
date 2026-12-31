package main

import (
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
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

// TestTheScopesExpiryStopsNoRoutedOrder has the scope expire with one order routed and
// never tried, and one whose first attempt the broker never got: both are placed later. The
// scope is asked about intents, so it takes no new one.
func TestTheScopesExpiryStopsNoRoutedOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.sources.params[execution.RuleScopeExpiry][execution.ParamExpires] = f.clock.now().Add(time.Minute).UTC().Format(time.RFC3339)
	f.placingFails(t, f.routed(t, "fief-1", "tried", execution.SideBuy, 1), brokertest.LoseRequest)
	f.routed(t, "fief-1", "waits", execution.SideBuy, 1)
	f.clock.pass(2 * time.Minute)
	i, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "late", execution.SideBuy, 1))
	noErr(t, "submitting", err)
	if !slices.Equal(i.Decision.Rules, []execution.RuleID{execution.RuleScopeExpiry}) {
		t.Errorf("a new intent is %s by %v, want the scope's expiry to reject it", i.State, i.Decision.Rules)
	}
	noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
	f.wantBroker(t, 2, 2)
	f.want(t, "tried", "routed working 0")
	f.want(t, "waits", "routed working 0")
}

// TestATighteningTouchesNoRoutedOrder has the owner tighten every rule that would deny a fief's
// orders, with one working at the broker, one whose first attempt the broker never got and one
// never tried: the first stays, and the others are placed later. Only a new intent is judged by
// the tighter rules (D-302).
func TestATighteningTouchesNoRoutedOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.ruled = true
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	f.placed(t, "works", execution.SideBuy, 2)
	f.placingFails(t, f.routed(t, "fief-1", "tried", execution.SideBuy, 2), brokertest.LoseRequest)
	f.routed(t, "fief-1", "waits", execution.SideBuy, 2)
	tight := f.rules(t, func(s *fiefs.RuleSpec) {
		s.Sides, s.MaxNotional, s.MaxIntents = []fiefs.Side{fiefs.SideSell}, zloty(t, "100"), 1
	})
	page, err := f.pages().Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	wantOpenOrders(t, &page, 3)
	noErr(t, "tightening", f.fiefs.TightenRules(t.Context(), "fief-1", seen(1, tight), ownerSessionID))
	i, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "late", execution.SideBuy, 2))
	noErr(t, "submitting", err)
	if i.State != execution.StateRejected || i.Decision.PolicyVersion != execution.PolicyVersion(2) {
		t.Errorf("a new intent is %s under %s, want the tighter rules to reject it", i.State, i.Decision.PolicyVersion)
	}
	f.clock.pass(2 * time.Minute)
	noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
	f.run(t)
	f.wantBroker(t, 3, 3)
	for _, id := range []string{"works", "tried", "waits"} {
		f.want(t, id, "routed working 0")
	}
}

// TestAFiefsPageCountsNoOrderBeingCancelled has the agent withdraw one of two orders while the
// broker doesn't answer the cancel: that one is open still, and a kill would cancel it, but it
// doesn't stay as it is, so the page leaves it out.
func TestAFiefsPageCountsNoOrderBeingCancelled(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "stays", execution.SideBuy, 2)
	f.placed(t, "goes", execution.SideBuy, 2)
	f.conn.Disconnect()
	if err := f.gateway.Cancel(t.Context(), "fief-1", "goes", execution.EventCancel); err != nil {
		t.Logf("the cancel is asked for and not made yet: %v", err)
	}
	page, err := f.pages().Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	wantOpenOrders(t, &page, 1)
	open, err := f.pages().intents.OpenOrders(t.Context(), "fief-1")
	noErr(t, "listing the open orders", err)
	if len(open.Cancel) != 2 {
		t.Errorf("a kill finds %d orders to cancel, want both", len(open.Cancel))
	}
}
