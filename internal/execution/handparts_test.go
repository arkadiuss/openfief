package execution_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// handPart is a purchase of n units at 100 PLN on a day of March, named id.
func handPart(t *testing.T, id fiefs.FillID, day int, n int64) execution.ImportedTrade {
	t.Helper()
	x := handTrade(t, id, day)
	x.Quantity, x.Total = units(n), money(t, n*100, "PLN")
	return x
}

// matchedAs says what became of each trade: "a=t" for the fill of the order a, and "a?t:why" for
// one held.
func matchedAs(m *execution.HandMatches) []string {
	out := make([]string, 0, len(m.Fills)+len(m.Held))
	for _, f := range m.Fills {
		out = append(out, fmt.Sprintf("%s=%s", f.Intent, f.Trade))
	}
	for i := range m.Held {
		h := &m.Held[i]
		out = append(out, fmt.Sprintf("%s?%s:%s", h.Intent, h.Trade, h.Why))
	}
	return out
}

// TestOrderFilledInParts checks that trades of one day that make up exactly an order of ten units
// are its fill, and that nothing is chosen wherever something else could be meant.
func TestOrderFilledInParts(t *testing.T) {
	t.Parallel()
	part := func(id fiefs.FillID, day int, n int64) execution.ImportedTrade { return handPart(t, id, day, n) }
	of := func(x execution.ImportedTrade, change func(*execution.ImportedTrade)) execution.ImportedTrade {
		change(&x)
		return x
	}
	order := func(id execution.IntentID, placed int, n int64, fief fiefs.ID) execution.HandOrder {
		o := handOrder(t, id, placed)
		o.Quantity, o.Fief = units(n), fief
		return o
	}
	a, four, six := order("a", 4, 10, "fief-1"), part("t", 4, 4), part("u", 4, 6)
	type trades = []execution.ImportedTrade
	for name, tt := range map[string]struct {
		more   []execution.HandOrder
		trades trades
		denied []execution.HandMatch
		want   []string
	}{
		"two parts":                       {trades: trades{six, four}, want: []string{"a=t", "a=u"}},
		"three parts":                     {trades: trades{part("t", 6, 1), part("u", 6, 2), part("v", 6, 7)}, want: []string{"a=t", "a=u", "a=v"}},
		"and a trade that is none":        {trades: trades{four, six, part("v", 4, 5)}, want: []string{"a=t", "a=u"}},
		"too few units":                   {trades: trades{four, part("u", 4, 5)}, want: []string{"a?t:part", "a?u:part"}},
		"too many units":                  {trades: trades{four, part("u", 4, 7)}, want: []string{"a?t:part", "a?u:part"}},
		"of two days":                     {trades: trades{four, part("u", 5, 6)}, want: []string{"a?t:part", "a?u:part"}},
		"after the fifth day":             {trades: trades{part("t", 10, 4), part("u", 10, 6)}, want: []string{"a?t:part_other_day", "a?u:part_other_day"}},
		"one in another currency":         {trades: trades{four, of(six, func(x *execution.ImportedTrade) { x.Total = money(t, 600, "EUR") })}, want: []string{"a?t:part", "a?u:other_currency"}},
		"one of the other side":           {trades: trades{four, of(six, func(x *execution.ImportedTrade) { x.Side = execution.SideSell })}, want: []string{"a?t:part"}},
		"one past the limit":              {trades: trades{four, of(six, func(x *execution.ImportedTrade) { x.Total = money(t, 601, "PLN") })}, want: []string{"a?t:part", "a?u:part_past_limit"}},
		"two sets of one day":             {trades: trades{part("t", 4, 5), part("u", 4, 5), part("v", 4, 5)}, want: []string{"a?t:part", "a?u:part", "a?v:part"}},
		"sets of two days":                {trades: trades{four, six, part("v", 5, 3), part("w", 5, 7)}, want: []string{"a?t:part", "a?u:part", "a?v:part", "a?w:part"}},
		"a whole one too":                 {trades: trades{four, six, part("v", 5, 10)}, want: []string{"a?t:part", "a?u:part", "a?v:several"}},
		"a whole one, the parts denied":   {trades: trades{four, six, part("v", 5, 10)}, denied: []execution.HandMatch{{Intent: "a", Trade: "t"}}, want: []string{"a=v"}},
		"one of two sets denied":          {trades: trades{part("t", 4, 5), part("u", 4, 5), part("v", 4, 5)}, denied: []execution.HandMatch{{Intent: "a", Trade: "u"}}, want: []string{"a=t", "a=v"}},
		"another order like it":           {more: []execution.HandOrder{order("b", 4, 10, "fief-1")}, trades: trades{four, six}, want: []string{"a?t:part", "b?t:part", "a?u:part", "b?u:part"}},
		"a larger order of another fief":  {more: []execution.HandOrder{order("b", 4, 20, "fief-2")}, trades: trades{four, six}, want: []string{"a?t:part", "b?t:part", "a?u:part", "b?u:part"}},
		"one is a whole order":            {more: []execution.HandOrder{order("b", 4, 4, "fief-1")}, trades: trades{four, six}, want: []string{"a?t:part", "b?t:several", "a?u:part", "b?u:more_units"}},
		"one may be a waiting intent's":   {more: []execution.HandOrder{order("w", 0, 4, "fief-1")}, trades: trades{four, six}, want: []string{"a?t:part", "w?t:waiting", "a?u:part", "w?u:more_units"}},
		"one is an order's of other days": {more: []execution.HandOrder{order("b", 6, 4, "fief-1")}, trades: trades{four, six}, want: []string{"a?t:part", "b?t:other_day", "a?u:part", "b?u:more_units"}},
		"others they hardly fit":          {more: []execution.HandOrder{order("b", 4, 3, "fief-2"), order("c", 6, 20, "fief-2"), order("w", 0, 20, "fief-2")}, trades: trades{four, six}, want: []string{"a=t", "a=u"}},
		"the other order denied":          {more: []execution.HandOrder{order("b", 4, 4, "fief-1")}, trades: trades{four, six}, denied: []execution.HandMatch{{Intent: "b", Trade: "t"}}, want: []string{"a=t", "a=u"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			book := execution.HandBook{Orders: append([]execution.HandOrder{a}, tt.more...), Trades: tt.trades, Denied: tt.denied}
			got := book.Match()
			if diff := cmp.Diff(tt.want, matchedAs(&got)); diff != "" {
				t.Errorf("matches (-want +got):\n%s", diff)
			}
		})
	}
}

// TestPartsRoundedPastTheLimit checks that parts each rounded up at the limit, which together
// come to more than the whole order may cost, aren't its fill by themselves.
func TestPartsRoundedPastTheLimit(t *testing.T) {
	t.Parallel()
	pln := func(n int64, places int32) kernel.Money { return money(t, 1, "PLN").Mul(kernel.NewDecimal(n, -places)) }
	for name, tt := range map[string]struct {
		second int64
		want   []string
	}{
		"at most what the order may cost": {20066, []string{"a=t", "a=u"}},
		"a grosz more":                    {20067, []string{"a?t:part", "a?u:part"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Three units at 100.332 may cost 301 PLN.
			o := handOrder(t, "a", 4)
			o.Quantity, o.Limit = units(3), pln(100332, 3)
			one, two := handPart(t, "t", 4, 1), handPart(t, "u", 4, 2)
			one.Total, two.Total = pln(10034, 2), pln(tt.second, 2)
			book := execution.HandBook{Orders: []execution.HandOrder{o}, Trades: []execution.ImportedTrade{one, two}}
			got := book.Match()
			if diff := cmp.Diff(tt.want, matchedAs(&got)); diff != "" {
				t.Errorf("matches (-want +got):\n%s", diff)
			}
		})
	}
}

// TestManyParts checks a day of many trades: all of them are an order's fill, and where there are
// too many sums to tell sets apart, nothing is.
func TestManyParts(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		grow     int64
		less     int64
		matching int
	}{
		"all of them": {1, 0, 40}, "too many sums": {2, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := handOrder(t, "a", 4)
			var (
				trades []execution.ImportedTrade
				all    int64
			)
			for i, n := 0, int64(1); i < 40; i, n = i+1, n*tt.grow {
				trades = append(trades, handPart(t, fiefs.FillID(fmt.Sprintf("t%02d", i)), 4, n))
				all += n
			}
			o.Quantity = units(all - tt.less)
			book := execution.HandBook{Orders: []execution.HandOrder{o}, Trades: trades}
			if got := book.Match(); len(got.Fills) != tt.matching {
				t.Errorf("%d trades are its fill, want %d", len(got.Fills), tt.matching)
			}
		})
	}
}
