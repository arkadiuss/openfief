package fiefs_test

import (
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestUnreservedUnitsReserveTheirExit checks that the exit-fee reserve covers
// every unit the fief ends up holding (D-241), those its buy's reservation
// didn't hold too: more units than it had left, and all of a fill whose
// reservation is gone. Their reserve is the fee schedule's fee at the larger of
// the buy's limit and the fill's price, or the broker's own fee for the fill
// when the schedule can't be read, which raises fee_not_checked.
func TestUnreservedUnitsReserveTheirExit(t *testing.T) {
	t.Parallel()
	past, unchecked, over := fiefs.BreachPastReservation, fiefs.BreachFeeNotChecked, fiefs.BreachPastLease
	held := func(t *testing.T) fiefs.Budget {
		t.Helper()
		b := newBudget(t)
		return must(t)(b.Reserve("i-1", buyReservation(t, 20, "100", "0"), percentFee()))
	}
	gone := func(t *testing.T) fiefs.Budget {
		t.Helper()
		b := held(t)
		return mustRelease(t)(b.Release("i-1"))
	}
	tests := []struct {
		name string
		from func(t *testing.T) fiefs.Budget
		fill *fiefs.Purchase
		fees fiefs.FeeSchedule
		exit string
		want []fiefs.Breach
	}{
		{"the units it reserved", held, purchase(t, 20, "2000", "20"), percentFee(), "20", nil},
		{"10 units more, below the limit", held, purchase(t, 30, "2700", "27"), percentFee(), "30", []fiefs.Breach{past}},
		{"10 units more, above the limit", held, purchase(t, 30, "3300", "33"), percentFee(), "31", []fiefs.Breach{past}},
		{"a reservation that is gone", gone, purchase(t, 10, "900", "9"), percentFee(), "9", []fiefs.Breach{past}},
		{"a reservation that is gone, past the lease", gone, purchase(t, 49, "4900", "60"), percentFee(), "49", []fiefs.Breach{fiefs.BreachPastFeeSchedule, past, over}},
		{"10 units more, with no fee schedule", held, purchase(t, 30, "2700", "27"), failingFees{}, "47", []fiefs.Breach{unchecked, past}},
		{"a reservation that is gone, with no fee schedule", gone, purchase(t, 10, "900", "9"), failingFees{}, "9", []fiefs.Breach{unchecked, past}},
		{"units it paid for but didn't reserve, with no fee schedule", held, purchase(t, 21, "1890", "3"), failingFees{}, "23", []fiefs.Breach{unchecked, past}},
		{"a schedule that charges less than nothing", gone, purchase(t, 10, "900", "9"), badFees(), "9", []fiefs.Breach{unchecked, past}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := tt.from(t)
			got, booking, err := b.Commit("i-1", tt.fill, tt.fees)
			if err != nil {
				t.Fatal(err)
			}
			equalMoney(t, "the exit-fee reserve", got.ExitReserve(testa(t)), pln(t, tt.exit))
			if !slices.Equal(slices.Sorted(slices.Values(booking.Breaches)), slices.Sorted(slices.Values(tt.want))) {
				t.Errorf("breaches = %v; want %v", booking.Breaches, tt.want)
			}
		})
	}
}

// TestOverItsLeaseSellsEachHoldingInOneOrder checks that a fief that fills took
// past its lease still sells each holding whole in one order, through the
// owner's sell-all, and that each sale, filled at the price its units were
// bought at, pays its whole fee from the exit-fee reserve (D-241): it reserves
// nothing more of the lease and raises no breach over its fee.
func TestOverItsLeaseSellsEachHoldingInOneOrder(t *testing.T) {
	t.Parallel()
	for name, fees := range map[string]feeTable{"1%": percentFee(), "0.1%, at least 10 PLN": minFee()} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := overItsLease(t, fees)
			r := fiefs.SellAllRequest{
				ID: "sa-1", Approval: "passkey-2", BelowPercent: fiefs.DefaultSalePercent(),
				Confirmed: map[ledger.Instrument]kernel.Money{testa(t): pln(t, "100"), testb(t): pln(t, "100")},
			}
			before := f.Budget.Used()
			next, exits, unpriced, err := f.SellAll(&r, fees)
			if err != nil || len(exits) != 2 || len(unpriced) != 0 {
				t.Fatalf("SellAll = %v, %v, %v; want both holdings sold", exits, unpriced, err)
			}
			equalMoney(t, "usage with both reserved", next.Budget.Used(), before)
			for i := range exits {
				next = *sellWhole(t, &next, &exits[i], fees)
			}
			if !next.Budget.Settled() || len(next.Budget.ExitShortfalls()) != 0 {
				t.Errorf("usage = %+v; want no holding left", next.Budget.Usage())
			}
		})
	}
}

// overItsLease returns a suspended fief of a 5,000 PLN lease that holds 40 units
// of TESTA and 30 of TESTB at 100 PLN each: a buy of 20 units filled with 25 in
// all, a fill of 15 after its reservation was released, and one of all of
// TESTB's with no reservation left.
func overItsLease(t *testing.T, fees feeTable) *fiefs.Fief {
	t.Helper()
	f := then(t)(fiefIn(t, fiefs.StateActive).Reserve("i-1", buyReservation(t, 20, "100", "0"), fees))
	book := func(in ledger.Instrument, n int64) {
		t.Helper()
		p := purchase(t, n, pln(t, "100").Mul(kernel.NewDecimal(n, 0)).Amount().String(), "0")
		p.Instrument, p.Fee = in, feeOf(t, fees, units(n), pln(t, "100"))
		next, _, err := f.Commit("i-1", p, fees)
		if err != nil {
			t.Fatal(err)
		}
		f = &next
	}
	book(testa(t), 10)
	book(testa(t), 15)
	f = then(t)(f.Release("i-1"))
	book(testa(t), 15)
	book(testb(t), 30)
	if f.State != fiefs.StateSuspended || f.Budget.Used().Amount().Cmp(f.Budget.Lease().Amount().Amount()) <= 0 {
		t.Fatalf("%s, using %s; want a suspended fief over its lease", f.State, f.Budget.Used())
	}
	return f
}

// sellWhole books the one fill of the exit e, at its limit, and checks that it
// sells the whole holding and raises no breach but for the usage still past the
// lease.
func sellWhole(t *testing.T, f *fiefs.Fief, e *fiefs.Exit, fees feeTable) *fiefs.Fief {
	t.Helper()
	if !e.Units.Equal(f.Budget.Units(e.Instrument)) {
		t.Errorf("%s sells %s units; want the whole holding", e.Reservation, e.Units)
	}
	brought := e.Limit.Mul(e.Units.Decimal())
	next, booking, err := f.Sell(e.Reservation, &fiefs.Sale{
		ID: fillID(), Instrument: e.Instrument, Units: e.Units, Price: e.Limit,
		LotsCost: brought, Proceeds: brought, Fee: feeOf(t, fees, e.Units, e.Limit),
	}, fees)
	if err != nil || slices.ContainsFunc(booking.Breaches, func(b fiefs.Breach) bool { return b != fiefs.BreachPastLease }) {
		t.Fatalf("selling %s: %v, %v; want no breach over its fee", e.Reservation, booking.Breaches, err)
	}
	return then(t)(next.Release(e.Reservation))
}

// feeOf returns the fee fees charges, or fails the test.
func feeOf(t *testing.T, fees feeTable, n kernel.Quantity, price kernel.Money) kernel.Money {
	t.Helper()
	fee, err := fees.Fee(n, price)
	if err != nil {
		t.Fatal(err)
	}
	return fee
}
