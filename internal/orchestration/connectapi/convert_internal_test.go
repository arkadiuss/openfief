package connectapi

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// says checks that the words of the contract's enum are each said once, but for the first, which
// says nothing, and those in never, which the core never says.
func says[K comparable, V interface {
	~int32
	protoreflect.Enum
}](t *testing.T, words map[K]V, never ...V) {
	t.Helper()
	said := map[protoreflect.EnumNumber]int{}
	for _, v := range words {
		said[v.Number()]++
	}
	var one V
	all := one.Descriptor().Values()
	for i := 1; i < all.Len(); i++ {
		n, want := all.Get(i).Number(), 1
		if slices.ContainsFunc(never, func(v V) bool { return v.Number() == n }) {
			want = 0
		}
		if said[n] != want {
			t.Errorf("%s is said for %d words, want %d", all.Get(i).Name(), said[n], want)
		}
	}
	if said[0] > 0 {
		t.Errorf("a word of %s says nothing", one.Descriptor().Name())
	}
}

// TestTheContractHasAWordForEach checks the tables of words against the contract's.
func TestTheContractHasAWordForEach(t *testing.T) {
	t.Parallel()
	says(t, reasons())
	says(t, causes())
	says(t, eventKinds())
	says(t, modes())
	says(t, horizons())
	says(t, sides())
	// It would promise that nothing is kept of an intent, which the core knows only with a reason.
	says(t, refusals(), agentv1.IntentRefusal_INTENT_REFUSAL_FAILED)
	says(t, statuses())
}

// TestOnlyWhatTheContractAllowsIsSent checks that an intent the contract doesn't allow is none.
func TestOnlyWhatTheContractAllowsIsSent(t *testing.T) {
	t.Parallel()
	good := func() *agentv1.SubmitIntentRequest {
		return &agentv1.SubmitIntentRequest{
			IntentId: "buy-1", Instrument: &agentv1.Instrument{Isin: "PLTEST000001", Symbol: "TST"}, Side: agentv1.Side_SIDE_SELL,
			Quantity: "1.5", LimitPrice: &agentv1.Money{Amount: "10.20", Currency: "PLN"}, ThesisVersion: 2,
		}
	}
	i, err := newIntentOf(good())
	if err != nil || i.Side != fiefs.SideSell || i.Quantity.String() != "1.5" || i.Limit.Amount().String() != "10.2" || i.ThesisVersion != 2 || !i.Expires.IsZero() {
		t.Fatalf("the intent is %+v, %v", i, err)
	}
	for name, spoil := range map[string]func(m *agentv1.SubmitIntentRequest){
		"no limit price":       func(m *agentv1.SubmitIntentRequest) { m.LimitPrice = nil },
		"no currency":          func(m *agentv1.SubmitIntentRequest) { m.LimitPrice.Currency = "" },
		"a limit price of 0":   func(m *agentv1.SubmitIntentRequest) { m.LimitPrice.Amount = "0" },
		"a price below 0":      func(m *agentv1.SubmitIntentRequest) { m.LimitPrice.Amount = "-1" },
		"a price in exponents": func(m *agentv1.SubmitIntentRequest) { m.LimitPrice.Amount = "1e2" },
		"no quantity":          func(m *agentv1.SubmitIntentRequest) { m.Quantity = "" },
		"a quantity of 0":      func(m *agentv1.SubmitIntentRequest) { m.Quantity = "0.0" },
		"a signed quantity":    func(m *agentv1.SubmitIntentRequest) { m.Quantity = "+1" },
		"half a number":        func(m *agentv1.SubmitIntentRequest) { m.Quantity = "1." },
		"no side":              func(m *agentv1.SubmitIntentRequest) { m.Side = 0 },
		"a side there isn't":   func(m *agentv1.SubmitIntentRequest) { m.Side = 9 },
		"no thesis version":    func(m *agentv1.SubmitIntentRequest) { m.ThesisVersion = 0 },
	} {
		m := good()
		spoil(m)
		if got, bad := newIntentOf(m); bad == nil {
			t.Errorf("%s: %+v, want none", name, got)
		}
	}
}

// TestNoIntentIsToldWithdrawn checks that an intent that ended isn't told as withdrawn, whatever
// ended it, since the core doesn't keep that: the broker may have cancelled its order by itself.
func TestNoIntentIsToldWithdrawn(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		intent agenttools.Intent
		want   agentv1.IntentEndReason
	}{
		"ended":          {agenttools.Intent{Status: agenttools.StatusEnded}, agentv1.IntentEndReason_INTENT_END_REASON_UNSPECIFIED},
		"denied later":   {agenttools.Intent{Status: agenttools.StatusEnded, DeniedBy: []string{"price-band"}}, agentv1.IntentEndReason_INTENT_END_REASON_RULE_DENIED},
		"denied at once": {agenttools.Intent{Status: agenttools.StatusRejected, DeniedBy: []string{"price-band"}}, agentv1.IntentEndReason_INTENT_END_REASON_UNSPECIFIED},
		"cancelled":      {agenttools.Intent{Status: agenttools.StatusCancelled}, agentv1.IntentEndReason_INTENT_END_REASON_UNSPECIFIED},
	} {
		if got := intentProto(&tc.intent).GetEndReason(); got != tc.want {
			t.Errorf("%s is told as %s, want %s", name, got, tc.want)
		}
	}
}
