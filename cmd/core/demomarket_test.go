package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// demoCloses are the demo's seeded prices as the simulated broker's market asks
// for them.
type demoCloses struct{ seed uint64 }

func (d demoCloses) Closes(_ context.Context, in ledger.Instrument, first, last kernel.Date) ([]brokertest.Close, error) {
	prices, err := demo.Prices(d.seed, first, last)
	if err != nil {
		return nil, fmt.Errorf("the demo's prices: %w", err)
	}
	var out []brokertest.Close
	for i := range prices {
		if p := &prices[i]; p.Instrument == in.String() {
			out = append(out, brokertest.Close{Day: p.Date, Price: p.Close})
		}
	}
	return out, nil
}

// TestTheSimulatedBrokerTradesTheDemosPrices buys one of the demo's instruments a
// little under its price and waits: the order fills on the first later trading day
// whose price in the demo is low enough, at the price a dataset of a later day
// shows for it.
func TestTheSimulatedBrokerTradesTheDemosPrices(t *testing.T) {
	t.Parallel()
	ins, err := demo.Instruments()
	if err != nil {
		t.Fatalf("Instruments: %v", err)
	}
	energy := &ins[4]
	account := ledger.AccountID("demo-practice")
	clock := coreNow()
	amount := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, -2), energy.Currency) }
	m, err := brokertest.NewMarket(t.Context(), &brokertest.Config{
		Account: account, Cash: amount(1_000_000), Fee: amount(100), Instruments: []ledger.Instrument{energy.Instrument},
	}, demoCloses{seed: demoSeed}, func() time.Time { return clock })
	if err != nil {
		t.Fatalf("NewMarket: %v", err)
	}
	today, err := demo.Prices(demoSeed, demoDate(t, "2026-10-28"), demoDate(t, "2026-10-28"))
	if err != nil {
		t.Fatalf("Prices: %v", err)
	}
	limit := kernel.NewMoney(today[4].Close.Amount().Mul(kernel.NewDecimal(98, -2)), energy.Currency)
	if _, err = m.Place(t.Context(), &executionapp.PlaceOrder{
		Ref: "ref", Account: account, Instrument: energy.Instrument, Side: execution.SideBuy, Quantity: kernel.NewQuantity(kernel.NewDecimal(3, 0)), Limit: limit,
	}); err != nil {
		t.Fatalf("Place: %v", err)
	}
	fill := firstFill(t, m, account, func() { clock = clock.AddDate(0, 0, 1) })
	ds, err := demo.Generate(demoSeed, demoDate(t, "2027-03-01"))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	checkFirstLowEnough(t, &ds, energy.Instrument.String(), fill, limit)
}

// firstFill returns the first fill the market reports of its one order, passing a
// day after each time it is asked.
func firstFill(t *testing.T, m *brokertest.Market, account ledger.AccountID, pass func()) *execution.Fill {
	t.Helper()
	for range 120 {
		all, _, err := m.Events(t.Context(), account, "")
		if err != nil {
			t.Fatalf("Events: %v", err)
		}
		if last := &all[len(all)-1]; last.Kind == executionapp.EventFill {
			return &last.Fill
		}
		pass()
	}
	t.Fatal("the order didn't fill in 120 days")
	return nil
}

// checkFirstLowEnough checks that the fill is at the first price of ds after
// 2026-10-28 that is at or under limit, on its day.
func checkFirstLowEnough(t *testing.T, ds *demo.Dataset, instrument string, f *execution.Fill, limit kernel.Money) {
	t.Helper()
	for i := range ds.Prices {
		p := &ds.Prices[i]
		if p.Instrument != instrument || !p.Date.After(demoDate(t, "2026-10-28")) || p.Close.Amount().Cmp(limit.Amount()) > 0 {
			continue
		}
		if f.At.Format(time.DateOnly) != p.Date.String() || f.Price.String() != p.Close.String() {
			t.Errorf("filled at %s on %s, want %s on %s", f.Price, f.At.Format(time.DateOnly), p.Close, p.Date)
		}
		return
	}
	t.Error("no price of the dataset reaches the limit")
}
