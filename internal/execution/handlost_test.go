package execution_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// decimal is the number s.
func decimal(t *testing.T, s string) kernel.Decimal {
	t.Helper()
	d, err := kernel.ParseDecimal(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// lostOf is what the import lost of the order a: parts of these sizes, of 4 March.
func lostOf(t *testing.T, sizes ...int64) execution.LostTrade {
	t.Helper()
	all := int64(0)
	out := execution.LostTrade{Intent: "a"}
	for _, n := range sizes {
		all += n
		out.Fills = append(out.Fills, handPart(t, "lost", 4, n))
	}
	out.Trade = handPart(t, "lost", 4, all)
	return out
}

// TestLostFillsBesideTheRest checks which trades are asked about as lost fills of an order of
// which some units are left, and that nothing is matched to it before the owner has answered.
func TestLostFillsBesideTheRest(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		lost, back []int64
		left       int64
		notLost    []execution.HandMatch
		want       []string
	}{
		"the same units and the rest":      {lost: []int64{6}, back: []int64{6, 4}, left: 4, want: []string{"a?t:lost", "a?u:part"}},
		"two the same and the rest":        {lost: []int64{4, 3}, back: []int64{3, 2, 4}, left: 3, want: []string{"a?t:lost", "a?v:lost", "a?u:part"}},
		"two alike for one":                {lost: []int64{4}, back: []int64{4, 4}, left: 6, want: []string{"a?t:lost", "a?u:lost"}},
		"one of them denied":               {lost: []int64{4}, back: []int64{4, 4}, left: 6, notLost: []execution.HandMatch{{Intent: "a", Trade: "t"}}, want: []string{"a?u:lost", "a?t:part"}},
		"it denied, the rest is there":     {lost: []int64{4}, back: []int64{4, 6}, left: 6, notLost: []execution.HandMatch{{Intent: "a", Trade: "t"}}, want: []string{"a?u:merged", "a?t:part"}},
		"both denied":                      {lost: []int64{4}, back: []int64{4, 6}, left: 6, notLost: []execution.HandMatch{{Intent: "a", Trade: "t"}, {Intent: "a", Trade: "u"}}, want: []string{"a=u"}},
		"two in one, and one like the one": {lost: []int64{4, 3}, back: []int64{7, 4}, left: 4, want: []string{"a?t:lost", "a?u:part"}},
		"in other parts":                   {lost: []int64{6}, back: []int64{2, 3}, left: 4, want: []string{"a?t:lost", "a?u:lost"}},
		"all in one":                       {lost: []int64{4, 3}, back: []int64{10}, left: 3, want: []string{"a?t:merged"}},
		"more, but not all":                {lost: []int64{4}, back: []int64{7}, left: 6, want: []string{"a?t:merged"}},
		"with a part of the rest":          {lost: []int64{4}, back: []int64{6}, left: 6, want: []string{"a?t:merged"}},
		"with a part, and one like it":     {lost: []int64{4}, back: []int64{4, 7}, left: 6, want: []string{"a?t:lost", "a?u:merged"}},
		"more than all":                    {lost: []int64{4}, back: []int64{11}, left: 6, want: []string{"a?t:more_units"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := handOrder(t, "a", 4)
			o.Quantity = units(tt.left)
			b := execution.HandBook{Orders: []execution.HandOrder{o}, Lost: []execution.LostTrade{lostOf(t, tt.lost...)}, NotLost: tt.notLost}
			for i, n := range tt.back {
				b.Trades = append(b.Trades, handPart(t, []fiefs.FillID{"t", "u", "v"}[i], 4, n))
			}
			got := b.Match()
			if diff := cmp.Diff(tt.want, matchedAs(&got)); diff != "" {
				t.Errorf("matched (-want +got):\n%s", diff)
			}
		})
	}
}

// TestMergedForLessThanTheLostFill checks that a trade that has the units of a lost fill and more,
// but cost less than that one, isn't taken as the rest of the order without a question.
func TestMergedForLessThanTheLostFill(t *testing.T) {
	t.Parallel()
	o, x := handOrder(t, "a", 4), handPart(t, "t", 4, 6)
	o.Quantity, x.Total = units(6), money(t, 399, "PLN")
	b := execution.HandBook{Orders: []execution.HandOrder{o}, Lost: []execution.LostTrade{lostOf(t, 4)}, Trades: []execution.ImportedTrade{x}}
	got := b.Match()
	if diff := cmp.Diff([]string{"a?t:part"}, matchedAs(&got)); diff != "" {
		t.Errorf("matched (-want +got):\n%s", diff)
	}
}

// TestRestOfAMergedTrade checks what is left of a trade besides the lost fills in it: the units,
// what they cost and the fee, and that some trades can't be them.
func TestRestOfAMergedTrade(t *testing.T) {
	t.Parallel()
	of := func(units int64, total, fee, currency string) execution.ImportedTrade {
		x := handPart(t, "t", 4, units)
		x.Total, x.Fee = kernel.NewMoney(decimal(t, total), x.Total.Currency()), money(t, 0, currency)
		x.Fee = kernel.NewMoney(decimal(t, fee), x.Fee.Currency())
		return x
	}
	lost := lostOf(t, 4)
	lost.Fills[0].Fee = money(t, 2, "PLN")
	for name, tt := range map[string]struct {
		in   execution.ImportedTrade
		want string
	}{
		"the rest at its own price":       {of(10, "1000.01", "5", "PLN"), "6 for 600.01 PLN, fee 3 PLN"},
		"a fee less than the lost one's":  {of(10, "1000", "1", "PLN"), "6 for 600 PLN, fee 0 PLN"},
		"a fee in another currency":       {of(10, "1000", "1", "EUR"), "6 for 600 PLN, fee 1 EUR"},
		"no more units than were lost":    {of(4, "1000", "1", "PLN"), ""},
		"it cost less than the lost ones": {of(10, "399", "1", "PLN"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := ""
			if x, ok := lost.Rest(&tt.in); ok {
				got = x.Quantity.String() + " for " + x.Total.String() + ", fee " + x.Fee.String()
			}
			if got != tt.want {
				t.Errorf("the rest is %q, want %q", got, tt.want)
			}
		})
	}
	named := lostOf(t, 4)
	named.Trade.Quantity = units(3)
	if x := of(10, "1000", "1", "PLN"); func() bool { _, ok := named.Rest(&x); return ok }() {
		t.Error("a trade is the rest though a part of the lost fill has another name")
	}
}
