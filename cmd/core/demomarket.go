package main

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ simbroker.Closes = demoCloses{}

// demoCloses are the prices of the demo that seed made, as the simulated broker asks
// for them. It reads nothing: demo.Prices works each day's price out.
type demoCloses struct{ seed uint64 }

// Closes returns the demo's prices of the instrument from first to last
// (simbroker.Closes).
func (d demoCloses) Closes(_ context.Context, in ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	prices, err := demo.Prices(d.seed, first, last)
	if err != nil {
		return nil, fmt.Errorf("the demo's prices: %w", err)
	}
	var out []simbroker.Close
	for i := range prices {
		if p := &prices[i]; p.Instrument == in.String() {
			out = append(out, simbroker.Close{Day: p.Date, Price: p.Close})
		}
	}
	return out, nil
}
