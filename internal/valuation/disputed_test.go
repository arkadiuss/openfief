package valuation_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// TestDisputedDays checks that a day is disputed when a check of it is flagged and the owner
// hasn't acknowledged it (D-112).
func TestDisputedDays(t *testing.T) {
	t.Parallel()
	first, err := kernel.NewDate(2026, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	check := func(instrument string, day kernel.Date, status valuation.PriceCheckStatus, acknowledged bool) valuation.PriceCheck {
		return valuation.PriceCheck{Price: valuation.Price{Instrument: instrument, Date: day}, Status: status, Acknowledged: acknowledged}
	}
	got := valuation.DisputedDays([]valuation.PriceCheck{
		check("a", first, valuation.PriceFlagged, false),
		check("a", first.AddDays(1), valuation.PriceFlagged, true),
		check("a", first.AddDays(2), valuation.PriceMatched, false),
		check("a", first.AddDays(3), valuation.PriceFlagged, false),
		check("b", first, valuation.PriceCurrencyMismatch, false),
		check("c", first, valuation.PriceFlagged, false),
		check("c", first, valuation.PriceMatched, false),
	})
	want := map[string]map[kernel.Date]bool{"a": {first: true, first.AddDays(3): true}, "c": {first: true}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("DisputedDays (-want +got):\n%s", diff)
	}
}
