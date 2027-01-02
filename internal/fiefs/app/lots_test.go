package app_test

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

func TestConsumeLotsTakesTheOldestOfTheInstrument(t *testing.T) {
	t.Parallel()
	in, err := brokertest.Instruments(2)
	if err != nil {
		t.Fatal(err)
	}
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	units := func(n int64) kernel.Quantity { return kernel.NewQuantity(kernel.NewDecimal(n, 0)) }
	cost := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	var lots []ledger.Lot
	for i, l := range []struct {
		in          ledger.Instrument
		units, cost int64
	}{{in[0], 10, 100}, {in[1], 5, 50}, {in[0], 10, 200}} {
		day, err := kernel.NewDate(2026, 3, i+1)
		if err != nil {
			t.Fatal(err)
		}
		lots = app.OpenLot(lots, &fiefs.Purchase{ID: fiefs.FillID("exec-" + string(rune('a'+i))), Instrument: l.in, Units: units(l.units), Cost: cost(l.cost)}, day)
	}
	for name, tt := range map[string]struct {
		in         ledger.Instrument
		sold, cost int64
		left       int
	}{
		"part of the oldest":     {in[0], 5, 50, 3},
		"past the oldest":        {in[0], 15, 200, 2},
		"all":                    {in[0], 20, 300, 1},
		"more than are held":     {in[0], 25, 300, 1},
		"the other instrument":   {in[1], 5, 50, 2},
		"an instrument not held": {ledger.Instrument{Symbol: "NONE"}, 5, 0, 3},
	} {
		left, got, err := app.ConsumeLots(lots, nil, tt.in, units(tt.sold), pln)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !got.Equal(cost(tt.cost)) || len(left) != tt.left {
			t.Errorf("%s: another cost than wanted, or %d lots left, want %d", name, len(left), tt.left)
		}
	}
}

// TestConsumeLotsOfOneDayGoByTheirFills checks that of two lots opened on one day
// the one filled first is sold first, whatever the text of their keys.
func TestConsumeLotsOfOneDayGoByTheirFills(t *testing.T) {
	t.Parallel()
	in, err := brokertest.Instruments(1)
	if err != nil {
		t.Fatal(err)
	}
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	day, err := kernel.NewDate(2026, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	ten := kernel.NewQuantity(kernel.NewDecimal(10, 0))
	money := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	// Order 9 was filled at 50 and order 10 after it at 40. As text, 10 comes before 9.
	var lots []ledger.Lot
	for _, l := range []struct {
		id   fiefs.FillID
		cost int64
	}{{"sim-10-fill", 400}, {"sim-9-fill", 500}} {
		lots = app.OpenLot(lots, &fiefs.Purchase{ID: l.id, Instrument: in[0], Units: ten, Cost: money(l.cost)}, day)
	}
	first := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	for name, tt := range map[string]struct {
		filled map[fiefs.FillID]time.Time
		cost   int64
		left   fiefs.FillID
	}{
		"the one filled first":          {map[fiefs.FillID]time.Time{"sim-9-fill": first, "sim-10-fill": first.Add(time.Second)}, 500, "sim-10-fill"},
		"one instant goes by the key":   {map[fiefs.FillID]time.Time{"sim-9-fill": first, "sim-10-fill": first}, 400, "sim-9-fill"},
		"no time goes by the key":       {nil, 400, "sim-9-fill"},
		"one without a time goes first": {map[fiefs.FillID]time.Time{"sim-10-fill": first}, 500, "sim-10-fill"},
	} {
		left, got, err := app.ConsumeLots(lots, tt.filled, in[0], ten, pln)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !got.Equal(money(tt.cost)) || len(left) != 1 || left[0].Origin != app.LotOrigin(tt.left) {
			t.Errorf("%s: selling 10 cost %s and left %v, want %d and the lot of %s", name, got, left, tt.cost, tt.left)
		}
	}
}
