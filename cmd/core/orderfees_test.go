package main

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// onePercent is a synthetic fee schedule, no real broker's: 1% of what an execution is worth.
type onePercent struct{}

// Fee returns the hundredth part of units at price.
func (onePercent) Fee(units kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	return price.Mul(units.Decimal()).Mul(kernel.NewDecimal(1, -2)), nil
}

// TestFillIsJudgedByItsOrdersFees books the fills of a buy and of a sale whose whole fee the
// broker charges with the first: the fief goes on, and is suspended only once a later fill is
// charged more on top (D-241, D-247).
func TestFillIsJudgedByItsOrdersFees(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.schedule = onePercent{}
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	fills := func(side execution.Side, id string, state fiefs.State, fees ...string) {
		t.Helper()
		i := f.place(t, "fief-1", id, side, 10)
		for n, fee := range fees {
			fill := f.fillOf(t, id+"-"+fee, []int64{4, 6}[n])
			fill.Fee = zloty(t, fee)
			_, err := f.fill(t, i, fill)
			noErr(t, "filling", err)
		}
		if got := f.get(t, "fief-1").Fief; got.State != state {
			t.Errorf("after %s the fief is %s with %v, want %s", id, got.State, got.Breaches, state)
		}
		_, err := f.ledger.Settle(t.Context(), i)
		noErr(t, "settling", err)
	}
	fills(execution.SideBuy, "buy-1", fiefs.StateActive, "10", "0")
	fills(execution.SideSell, "sell-1", fiefs.StateActive, "10", "0")
	fills(execution.SideBuy, "buy-2", fiefs.StateSuspended, "10", "6")
}
