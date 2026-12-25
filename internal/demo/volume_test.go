package demo_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/demo"
)

// TestEveryDemoPriceHasAVolume checks that each synthetic price has a whole number of
// units traded, more than none, which differs from day to day and from instrument to
// instrument (D-273).
func TestEveryDemoPriceHasAVolume(t *testing.T) {
	t.Parallel()
	prices, err := demo.Prices(testSeed, date(t, "2026-01-01"), date(t, "2026-12-31"))
	if err != nil {
		t.Fatalf("Prices: %v", err)
	}
	seen := map[string]bool{}
	for i := range prices {
		p := &prices[i]
		if p.Volume == nil || p.Volume.Sign() <= 0 {
			t.Fatalf("%s on %s has no volume", p.Instrument, p.Date)
		}
		seen[p.Volume.String()] = true
	}
	if len(seen) < len(prices)*9/10 {
		t.Errorf("%d prices have %d different volumes", len(prices), len(seen))
	}
}

// TestVolumesGolden fixes the volumes of the demo's own seed, as TestPricesGolden does
// its prices.
func TestVolumesGolden(t *testing.T) {
	t.Parallel()
	const demoSeed = 20261028
	day := date(t, "2026-10-28")
	prices, err := demo.Prices(demoSeed, day, day)
	if err != nil {
		t.Fatalf("Prices: %v", err)
	}
	got := make([]string, 0, len(prices))
	for i := range prices {
		got = append(got, prices[i].Volume.String())
	}
	if diff := cmp.Diff([]string{"132213", "109318", "120256", "21944", "173601", "185176"}, got); diff != "" {
		t.Errorf("volumes on %s (-want +got):\n%s", day, diff)
	}
}
