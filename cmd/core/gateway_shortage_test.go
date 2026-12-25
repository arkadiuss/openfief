package main

import (
	"strconv"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// When an account is short of what its fiefs need (D-281), and what must not hide it or
// look like it.

// cashMoves has cash come to the account at the broker, or leave it, without a trade.
func (f *gatewayFixture) cashMoves(t *testing.T, amount string) {
	t.Helper()
	noErr(t, "moving cash", f.broker.MoveCash(zloty(t, amount)))
}

// imported has the account's ledger learn that it got that much cash in all besides fills.
func (f *gatewayFixture) imported(t *testing.T, amount string) {
	t.Helper()
	m := zloty(t, amount)
	f.knows(&execution.Amounts{Cash: map[kernel.Currency]kernel.Decimal{m.Currency(): m.Amount()}})
}

// knows has the account's ledger have just that besides fills.
func (f *gatewayFixture) knows(all *execution.Amounts) {
	f.sources.reading.Lock()
	defer f.sources.reading.Unlock()
	f.sources.besides = *all
}

// unaccounted has an order of fief-1 for n units get lost and the broker forget what became
// of it, which suspends the fief.
func (f *gatewayFixture) unaccounted(t *testing.T, side execution.Side, n int64) {
	t.Helper()
	f.placingFails(t, f.routed(t, "fief-1", "lost", side, n), brokertest.LoseRequest)
	f.clock.pass(time.Hour)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, time.Minute)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
}

// TestUnaccountedOrderHidesNoShortage has nobody know what became of an order, and then
// cash leave the account without the units a buy brings, or units without the cash a sale
// brings: that isn't the order's doing, so the other fief that lacks some is suspended.
func TestUnaccountedOrderHidesNoShortage(t *testing.T) {
	t.Parallel()
	for name, side := range map[string]execution.Side{"a buy, and cash leaves": execution.SideBuy, "a sale, and units leave": execution.SideSell} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-2")
			f.holds(t)
			f.routed(t, "fief-2", "bought-2", execution.SideBuy, 10)
			f.run(t)
			f.brokerFills(t, f.onlyOrder(t, ref("fief-2", "bought-2")), 10)
			f.runFor(t, time.Minute)
			f.wantFindings(t, "")
			if side == execution.SideBuy {
				f.unaccounted(t, side, 39)
				f.cashMoves(t, "-91000") // 6,998 PLN stay of the 7,998 that the two may spend.
			} else {
				f.unaccounted(t, side, 10)
				_, err := f.broker.ManualTrade(f.in, execution.SideSell, quantity(5), zloty(t, "0.01"))
				noErr(t, "taking units", err)
			}
			f.tryFor(t, 2*time.Minute)
			f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
		})
	}
}

// TestSteadyTradingHidesNoShortageForGood has nobody know what became of a buy of fief-1's,
// and 50 PLN too little on the account, while fief-2 buys a unit every ten seconds: each time
// that unit may be one the lost buy brought, for the cash that lacks. fief-2 trades on until
// that has lasted for InFlight, and is suspended then.
func TestSteadyTradingHidesNoShortageForGood(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-2")
	f.holds(t)
	f.unaccounted(t, execution.SideBuy, 39)
	buy := func(n int) {
		t.Helper()
		id := "steady-" + strconv.Itoa(n)
		noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", id, execution.SideBuy, 1)))
		f.brokerFills(t, f.onlyOrder(t, ref("fief-2", id)), 1)
		f.run(t)
		f.clock.pass(10 * time.Second)
	}
	buy(0)
	f.cashMoves(t, "-90050")
	for n := range 12 { // Two minutes, the fixture's InFlight, from the first of them on.
		buy(n + 1)
		f.wantFief(t, "fief-2", fiefs.StateActive, "")
	}
	f.run(t)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
}

// TestDepositNobodyImportedShortensNoFief has the owner deposit cash that the ledger lacks
// and spend some directly, so that by the ledger the account is short: the broker's cash
// covers every fief, also while its figures may not show the trade yet.
func TestDepositNobodyImportedShortensNoFief(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-2")
	f.holds(t)
	f.cashMoves(t, "50000")
	f.tradedDirectly(t, execution.SideBuy, 950) // The ledger has 3,998 PLN then, and the broker 53,998.
	f.runFor(t, 2*time.Minute)
	f.wantFindings(t, "other_cash  3998/53998")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.imported(t, "150000")
	f.runFor(t, time.Minute)
	f.wantFindings(t, "")
	f.cashMoves(t, "-50000")
	f.runFor(t, 2*time.Minute)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
}

// TestDepositImportedWhileTheBooksAreRead has a deposit be imported and a fief opened with
// it after a comparison read the account's cash and before it read the fiefs.
func TestDepositImportedWhileTheBooksAreRead(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.cashMoves(t, "-95000")
	f.imported(t, "5000")
	f.trading(t, "fief-1")
	f.sources.onBesides = func() {
		f.cashMoves(t, "5000")
		f.imported(t, "10000")
		f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	}
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "reconciling", err)
	if f.sources.onBesides != nil || len(c.Findings) != 1 || c.Findings[0].Kind != execution.DiffOtherCash {
		t.Errorf("found %+v, want the cash of the deposit", c.Findings)
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, "")
}
