package demo_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// TestCrossCheckPricesFlagOne checks that the dataset's IBKR mark prices,
// compared with its prices as the core compares them (D-111), give exactly
// one flagged price check at the default 1% (D-110), the latest of its
// instrument, and match everywhere else, so the demo's price checks page shows
// a flagged check whatever day the demo was loaded on.
func TestCrossCheckPricesFlagOne(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, today, want string
	}{
		{name: "in the middle of a month", today: testToday, want: testToday},
		{name: "on a month's first day", today: "2026-11-01", want: "2026-11-01"},
		{name: "on a month's last day, the day before", today: "2026-10-31", want: "2026-10-30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ds := generate(t, testSeed, tt.today)
			flagged := flaggedMarks(t, &ds)
			if len(flagged) != 1 || flagged[0].Date.String() != tt.want {
				t.Fatalf("flagged marks = %v, want one, on %s", flagged, tt.want)
			}
			for i := range ds.CrossCheckPrices {
				if p := &ds.CrossCheckPrices[i]; p.Instrument == flagged[0].Instrument && p.Date.After(flagged[0].Date) {
					t.Errorf("%s has a later mark, on %s, than its flagged one", p.Instrument, p.Date)
				}
			}
		})
	}
}

// flaggedMarks compares every IBKR mark of ds with the demo's prices and
// returns those that are flagged.
func flaggedMarks(t *testing.T, ds *demo.Dataset) []valuation.CrossCheckPrice {
	t.Helper()
	checks, err := valuation.CheckPrices(ds.Prices, ds.CrossCheckPrices, valuation.Thresholds{}, nil)
	if err != nil {
		t.Fatalf("CheckPrices: %v", err)
	}
	if len(checks) != len(ds.CrossCheckPrices) || len(checks) == 0 {
		t.Errorf("%d checks of %d cross-check prices; want every one compared", len(checks), len(ds.CrossCheckPrices))
	}
	var flagged []valuation.CrossCheckPrice
	for i := range checks {
		c := &checks[i]
		if c.CrossCheck.Source != demo.IBKRInstitution || c.Price.Source != demo.PriceSource {
			t.Errorf("check of %s on %s from %s against %s; want IBKR's mark against the demo's price",
				c.CrossCheck.Instrument, c.CrossCheck.Date, c.CrossCheck.Source, c.Price.Source)
		}
		if c.Status == valuation.PriceFlagged {
			flagged = append(flagged, c.CrossCheck)
		}
	}
	return flagged
}
