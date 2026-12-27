package ui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// orderSaid returns what the page says of an order, asked for as the intent buy-1's, or false
// when it can't read it.
func orderSaid(t *testing.T, o *approvals.Order) (ApprovalWords, bool) {
	t.Helper()
	b, err := approvals.Encode(*o)
	if err != nil {
		t.Fatalf("Encode(%+v): %v", o, err)
	}
	v := viewsOfFiefs()[approvals.KindOrder]
	words, _, err := v.readSafely(approvals.OrderSubject("buy-1"), b)
	return words, err == nil && words.complete()
}

// TestOrderSaysAllThatIsSigned checks that the page says every part of an order that is
// signed, what it costs or brings, and which instrument to show prices of (D-244).
func TestOrderSaysAllThatIsSigned(t *testing.T) {
	t.Parallel()
	whole := approvals.Order{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: "thesis-1", Account: "account-1", Intent: `"buy-1"`, ThesisVersion: 2,
		Side: "buy", ISIN: "XX0000000001", Symbol: `"AAA"`, Units: "3", Limit: approvals.Amount{Amount: "101.5", Currency: "PLN"}, Fee: approvals.Amount{Amount: "5", Currency: "PLN"}, ExpiresAt: "2026-12-01T08:30:00.000120Z",
	}
	said, ok := orderSaid(t, &whole)
	if !ok || said.About != `Buy 3 of "AAA", for fief-1` ||
		!reflect.DeepEqual(said.Instruments, []approvals.Listed{{ISIN: "XX0000000001", Symbol: "AAA"}}) ||
		!reflect.DeepEqual(said.Facts, []ApprovalFact{
			{"Side", "Buy"},
			{"Instrument", `XX0000000001 ("AAA")`},
			{"Units", "3"},
			{"Limit price", "101.5 PLN"},
			{"Money it is about", "At most 304.5 PLN, and the broker's fee besides"},
			{"Set aside for the fee", "5 PLN, from the fief's lease. The broker may charge another fee"},
			{"Order expires", "2026-12-01 08:30:00.000120 UTC"},
			{"The fief", "fief-1"},
			{"Agent", "agent-1"},
			{"Sleeve", "sleeve-1"},
			{"Thesis", "thesis-1, written under version 2"},
			{"Account", "account-1"},
			{"The order's ID, which begins with the agent's name for it", `"buy-1"`},
		}) {
		t.Errorf("the page says %+v, %v", said, ok)
	}
	for name, change := range map[string]func(*approvals.Order){
		"fief":     func(o *approvals.Order) { o.Fief = "fief-2" },
		"agent":    func(o *approvals.Order) { o.Agent = "agent-2" },
		"sleeve":   func(o *approvals.Order) { o.Sleeve = "sleeve-2" },
		"thesis":   func(o *approvals.Order) { o.Thesis = "thesis-2" },
		"version":  func(o *approvals.Order) { o.ThesisVersion = 3 },
		"account":  func(o *approvals.Order) { o.Account = "account-2" },
		"side":     func(o *approvals.Order) { o.Side = "sell" },
		"ISIN":     func(o *approvals.Order) { o.ISIN = "XX0000000002" },
		"symbol":   func(o *approvals.Order) { o.Symbol = `"BBB"` },
		"units":    func(o *approvals.Order) { o.Units = "4" },
		"limit":    func(o *approvals.Order) { o.Limit.Amount = "101.51" },
		"currency": func(o *approvals.Order) { o.Limit.Currency, o.Fee.Currency = "EUR", "EUR" },
		"fee":      func(o *approvals.Order) { o.Fee.Amount = "500" },
		"expiry":   func(o *approvals.Order) { o.ExpiresAt = "" },
	} {
		other := whole
		change(&other)
		if words, ok := orderSaid(t, &other); !ok || reflect.DeepEqual(words.Facts, said.Facts) {
			t.Errorf("another %s: the page says %q, %v", name, words.About, ok)
		}
	}
	other := whole
	other.Intent = `"buy-2"`
	if words, ok := orderSaid(t, &other); ok {
		t.Errorf("the page reads another order than its request is about: %+v", words)
	}
}

// TestRefusedOrderSaysWhy checks the words for an order that wasn't sent, or that couldn't
// be checked (D-277).
func TestRefusedOrderSaysWhy(t *testing.T) {
	t.Parallel()
	for rule := range orderRules() {
		if says := refusedWords(rule); !strings.Contains(says, "isn't sent") {
			t.Errorf("denied by %s: %q", rule, says)
		}
	}
	for _, rule := range []string{"order_expired", "order_state"} {
		if says := refusedWords(rule); !strings.Contains(says, "Nothing was done") {
			t.Errorf("refused as %s: %q", rule, says)
		}
	}
	for _, why := range []*identityv1.ApprovalNotTaken{
		{Rule: "pre_trade_rules", Reason: "unavailable"},
		{Rule: "fief_state", Reason: "not_active"},
		{Rule: "price-band", Reason: "quote"},
		{Rule: "minimum-liquidity", Reason: "turnover"},
	} {
		if says := notTakenWords(why); !strings.Contains(says, "The order still waits") {
			t.Errorf("not taken for %s: %q", why.GetRule(), says)
		}
	}
	if says := notTakenWords(&identityv1.ApprovalNotTaken{Rule: "fief_state", Reason: "busy"}); strings.Contains(says, "order") {
		t.Errorf("a busy fief: %q", says)
	}
}
