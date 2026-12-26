package attention_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/attention"
)

// TestTradingKinds checks what holds of every kind of agent trading: the owner alone sees
// it, in the group of D-196 it belongs to, and it is tied to its account; and that only what happened
// once and stays so is the owner's to resolve.
func TestTradingKinds(t *testing.T) {
	t.Parallel()
	byHand := map[attention.Kind]bool{attention.KindDirectTrade: true, attention.KindOutsideFiefFill: true, attention.KindFeesPastReserved: true, attention.KindBrokerReportUnbooked: true, attention.KindAgentEventsSetAside: true, attention.KindBrokerDifferenceLeft: true, attention.KindFiefNotStarted: true}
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
	if len(seen) != 23 {
		t.Errorf("%d kinds are listed, want 23", len(seen))
	}
}
