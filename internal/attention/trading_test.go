package attention_test

import (
	"cmp"
	"maps"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/attention"
)

// TestTradingKinds checks what holds of every kind of agent trading: the owner alone sees
// it, in the group of D-196 it belongs to, and it is tied to its account; and that only what happened
// once and stays so is the owner's to resolve.
func TestTradingKinds(t *testing.T) {
	t.Parallel()
	byHand := map[attention.Kind]bool{attention.KindDirectTrade: true, attention.KindOutsideFiefFill: true, attention.KindFeesPastReserved: true, attention.KindFeesPastRule: true, attention.KindSaleUnsold: true, attention.KindBrokerReportUnbooked: true, attention.KindAgentEventsSetAside: true, attention.KindBrokerDifferenceLeft: true, attention.KindFiefNotStarted: true}
	noAccount := []attention.Kind{attention.KindKillStands, attention.KindAgentNotStopped, attention.KindAgentEventsSetAside, attention.KindAgentFailing, attention.KindAgentNotWoken, attention.KindOrderNotAsked}
	groups := map[attention.Kind]attention.Group{
		attention.KindComparisonLate:   attention.GroupDataComingIn,
		attention.KindBrokerDifference: attention.GroupNumbersToCheck, attention.KindBrokerDifferenceLeft: attention.GroupNumbersToCheck,
	}
	seen := map[attention.Kind]bool{}
	for _, k := range attention.TradingKinds() {
		if seen[k] {
			t.Errorf("%s is listed twice", k)
		}
		seen[k] = true
		if !attention.OwnerOnly(k) || attention.GroupOf(k) != cmp.Or(groups[k], attention.GroupDecisions) {
			t.Errorf("%s: the owner's alone: %t, in group %v", k, attention.OwnerOnly(k), attention.GroupOf(k))
		}
		if attention.OwnerResolves(k) != byHand[k] {
			t.Errorf("%s: the owner resolves it: %t", k, attention.OwnerResolves(k))
		}
		want := "account-1"
		if slices.Contains(noAccount, k) {
			want = ""
		}
		whole, part := attention.ScopeOf(&attention.Item{Kind: k, Subject: "account-1"}), attention.ScopeOf(&attention.Item{Kind: k, Subject: "account-1/units/PLX/ETF1"})
		if whole.Account != want || part != whole {
			t.Errorf("%s is tied to account %q, and part of it to %q, want %q", k, whole.Account, part.Account, want)
		}
	}
	if len(seen) != 25 {
		t.Errorf("%d kinds are listed, want 25", len(seen))
	}
}

// TestEachTradingItemNamesItsFief checks which fief or order the subject of each kind names, and that
// no kind was forgotten: the fief's page says that nothing waits for the owner by it.
func TestEachTradingItemNamesItsFief(t *testing.T) {
	t.Parallel()
	left := map[attention.Kind]bool{}
	for _, k := range attention.TradingKinds() {
		left[k] = true
	}
	fief, order, neither := attention.Named{Fief: "fief-1"}, attention.Named{Intent: "intent-1"}, attention.Named{}
	for k, tt := range map[attention.Kind]struct {
		subject string
		names   attention.Named
	}{
		attention.KindFiefSuspended:        {"account-1/fief-1", fief},
		attention.KindIntentsStuck:         {"account-1/fief-1", fief},
		attention.KindFiefAgentLost:        {"account-1/fief-1", fief},
		attention.KindFiefNotStarted:       {"account-1/fief-1", fief},
		attention.KindOrderNotAsked:        {"fief-1", fief},
		attention.KindFiefUnvalued:         {"account-1/fief-1", fief},
		attention.KindFiefUnwatched:        {"account-1/fief-1", fief},
		attention.KindFiefUnjudged:         {"account-1/fief-1/2026-03-02", fief},
		attention.KindAgentNotStopped:      {"fief-1", fief},
		attention.KindAgentEventsSetAside:  {"fief-1", fief},
		attention.KindAgentFailing:         {"fief-1", fief},
		attention.KindAgentNotWoken:        {"fief-1", fief},
		attention.KindOutsideFiefFill:      {"account-1/intent-1", order},
		attention.KindOrderUnaccounted:     {"account-1/intent-1", order},
		attention.KindFeesPastReserved:     {"account-1/intent-1", order},
		attention.KindFeesPastRule:         {"account-1/intent-1", order},
		attention.KindSaleUnsold:           {"account-1/intent-1", order},
		attention.KindFillKept:             {"account-1/fill-1", neither},
		attention.KindDirectTrade:          {"account-1/order-1", neither},
		attention.KindBrokerReportUnbooked: {"account-1/order-1", neither},
		attention.KindComparisonLate:       {"account-1", neither},
		attention.KindOrdersUnwatched:      {"account-1", neither},
		attention.KindBrokerDifference:     {"account-1/order/order-1", neither},
		attention.KindBrokerDifferenceLeft: {"account-1/order/order-1", neither},
		attention.KindKillStands:           {"agent/agent-1", neither},
		attention.KindTickerUnconfirmed:    {"instance/SYM", neither},
	} {
		if got := attention.NamedBy(k, tt.subject); got != tt.names {
			t.Errorf("%s names %+v, want %+v", k, got, tt.names)
		}
		delete(left, k)
	}
	if len(left) > 0 {
		t.Errorf("this test doesn't say what these kinds name: %v", slices.Collect(maps.Keys(left)))
	}
}
