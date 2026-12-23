package app_test

import (
	"testing"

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
		left, got, err := app.ConsumeLots(lots, tt.in, units(tt.sold), pln)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !got.Equal(cost(tt.cost)) || len(left) != tt.left {
			t.Errorf("%s: another cost than wanted, or %d lots left, want %d", name, len(left), tt.left)
		}
	}
}
