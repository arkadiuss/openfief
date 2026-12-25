package demo_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// seriesDay names one instrument's price on one day.
type seriesDay struct {
	instrument string
	date       string
}

// marketData returns every figure of ds a visitor sees as market data, by
// series and day: its prices, IBKR's marks and the CPI readings.
func marketData(ds *demo.Dataset) map[seriesDay]string {
	out := map[seriesDay]string{}
	for i := range ds.Prices {
		p := &ds.Prices[i]
		out[seriesDay{p.Instrument, p.Date.String()}] = p.Close.String()
		if p.Volume != nil {
			out[seriesDay{"volume of " + p.Instrument, p.Date.String()}] = p.Volume.String()
		}
	}
	for i := range ds.CrossCheckPrices {
		p := &ds.CrossCheckPrices[i]
		out[seriesDay{"mark of " + p.Instrument, p.Date.String()}] = p.Close.String()
	}
	for _, r := range ds.CPI {
		out[seriesDay{"CPI", fmt.Sprintf("%d-%02d", r.Year, r.Month)}] = r.Value.String()
	}
	return out
}

// TestADaysMarketDataNeverChanges checks that datasets of one seed made on
// different days agree on every figure of market data both have, whichever way
// the window moved: a reseed never rewrites a price the demo has shown.
func TestADaysMarketDataNeverChanges(t *testing.T) {
	t.Parallel()
	base := generate(t, testSeed, testToday)
	want := marketData(&base)
	tests := []struct {
		name, today string
		shared      int
	}{
		{name: "the next day", today: "2026-10-29", shared: 1500},
		{name: "after a weekend", today: "2026-11-02", shared: 1500},
		{name: "on a month's last day", today: "2026-10-31", shared: 1500},
		{name: "a month later", today: "2026-11-30", shared: 1400},
		{name: "half a year later", today: "2027-04-28", shared: 700},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ds := generate(t, testSeed, tt.today)
			shared := 0
			for k, got := range marketData(&ds) {
				w, ok := want[k]
				if !ok {
					continue
				}
				shared++
				if got != w {
					t.Errorf("%s on %s = %s in the dataset of %s, %s in that of %s", k.instrument, k.date, got, tt.today, w, testToday)
				}
			}
			if shared < tt.shared {
				t.Errorf("the datasets share %d figures, want at least %d", shared, tt.shared)
			}
		})
	}
}

// TestPricesGolden fixes the walk of the demo's own seed. A failure means that
// every price the demo has shown changes: that needs a fresh demo database
// (docs/dev/demo.md), so change these values only together with one.
func TestPricesGolden(t *testing.T) {
	t.Parallel()
	const demoSeed = 20261028
	tests := []struct {
		day  string
		want []string
	}{
		{day: "2025-10-21", want: []string{"100 USD", "180 USD", "45 EUR", "60 PLN", "25 PLN", "32 PLN"}},
		{day: "2026-10-28", want: []string{"121.33 USD", "274.53 USD", "44.88 EUR", "58.93 PLN", "17.84 PLN", "32.32 PLN"}},
		{day: "2030-01-02", want: []string{"131.73 USD", "601.94 USD", "40.76 EUR", "80.47 PLN", "11 PLN", "31.46 PLN"}},
	}
	for _, tt := range tests {
		t.Run(tt.day, func(t *testing.T) {
			t.Parallel()
			day := date(t, tt.day)
			if diff := cmp.Diff(tt.want, pricesOf(t, demoSeed, day, day)); diff != "" {
				t.Errorf("prices on %s (-want +got):\n%s", tt.day, diff)
			}
		})
	}
}

// pricesOf returns seed's closes from first to last as text, in Prices' order.
func pricesOf(t *testing.T, seed uint64, first, last kernel.Date) []string {
	t.Helper()
	ps, err := demo.Prices(seed, first, last)
	if err != nil {
		t.Fatalf("Prices(%d, %s, %s): %v", seed, first, last, err)
	}
	out := make([]string, 0, len(ps))
	for i := range ps {
		out = append(out, ps[i].Close.String())
	}
	return out
}

// TestPricesAreTheDatasets checks that Prices gives the prices of a dataset of
// its seed, and goes on past the dataset's last day.
func TestPricesAreTheDatasets(t *testing.T) {
	t.Parallel()
	ds := generate(t, testSeed, testToday)
	got, err := demo.Prices(testSeed, ds.GoLive.AddDays(-7), ds.Today)
	if err != nil {
		t.Fatalf("Prices: %v", err)
	}
	if diff := cmp.Diff(ds.Prices, got); diff != "" {
		t.Errorf("Prices of the dataset's days (-dataset +got):\n%s", diff)
	}
	tests := []struct {
		name, first, last string
		days              int
	}{
		{name: "the next trading day", first: "2026-10-29", last: "2026-10-29", days: 1},
		{name: "a week", first: "2026-10-29", last: "2026-11-04", days: 5},
		{name: "a weekend has none", first: "2026-10-31", last: "2026-11-01"},
		{name: "none before the walks start", first: "2025-10-01", last: "2025-10-20"},
		{name: "no days", first: "2026-10-29", last: "2026-10-28"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := pricesOf(t, testSeed, date(t, tt.first), date(t, tt.last)); len(got) != tt.days*len(ds.Instruments) {
				t.Errorf("%d prices from %s to %s, want %d of each of %d instruments", len(got), tt.first, tt.last, tt.days, len(ds.Instruments))
			}
		})
	}
}

// TestPricesStayPlausible walks ten years: no price may sink to pennies or run
// away, since the walks start on a fixed day and only get longer.
func TestPricesStayPlausible(t *testing.T) {
	t.Parallel()
	first, last := date(t, "2025-10-21"), date(t, "2035-10-19")
	low, high := kernel.NewDecimal(3, -1), kernel.NewDecimal(15, 0)
	for _, seed := range []uint64{testSeed, 1, 2, 3, 4, 5} {
		ps, err := demo.Prices(seed, first, last)
		if err != nil {
			t.Fatalf("Prices: %v", err)
		}
		start := map[string]kernel.Decimal{}
		for i := range ps {
			p := &ps[i]
			at := p.Close.Amount()
			if _, ok := start[p.Instrument]; !ok {
				start[p.Instrument] = at
			}
			if from := start[p.Instrument]; at.Cmp(from.Mul(low)) < 0 || at.Cmp(from.Mul(high)) > 0 {
				t.Errorf("seed %d: %s on %s is %s, from %s; want within %s and %s times it", seed, p.Instrument, p.Date, at, from, low, high)
				break
			}
		}
	}
}
