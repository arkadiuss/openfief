package fiefs_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// want is a budget's expected usage, available amount and, for a sale or a
// top-up, what went back to the offensive sleeve. Amounts are PLN.
type want struct {
	reserved, cost, shortfall, available, swept string
}

// check compares b, and swept when the case sets it, with w.
func (w *want) check(t *testing.T, b *fiefs.Budget, swept kernel.Money) {
	t.Helper()
	u := b.Usage()
	equalMoney(t, "reserved", u.Reserved, pln(t, w.reserved))
	equalMoney(t, "cost", u.Cost, pln(t, w.cost))
	equalMoney(t, "shortfall", u.Shortfall, pln(t, w.shortfall))
	equalMoney(t, "available", b.Available(), pln(t, w.available))
	equalMoney(t, "lease", b.Lease().Amount(), pln(t, "5000"))
	if w.swept != "" {
		equalMoney(t, "swept", swept, pln(t, w.swept))
	}
}

// TestBudgetFollowsP12 walks the cases P-12, P-13 and P-25 spell out for a
// 5,000 PLN lease, each from a fresh budget.
func TestBudgetFollowsP12(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money)
		want want
	}{
		{
			name: "a fresh lease is all available",
			run:  func(_ *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) { return b, kernel.Money{} },
			want: want{"0", "0", "0", "5000", ""},
		},
		{
			name: "a reservation is usage before any approval (P-13)",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				return must(t)(b.Reserve("i-1", pln(t, "1200"))), kernel.Money{}
			},
			want: want{"1200", "0", "0", "3800", ""},
		},
		{
			name: "a denied, expired or killed intent releases its whole reservation",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1200")))
				out, released, err := b.Release("i-1")
				equalMoney(t, "released", released.Notional, pln(t, "1200"))
				return must(t)(out, err), kernel.Money{}
			},
			want: want{"0", "0", "0", "5000", ""},
		},
		{
			name: "a partial fill moves its cost and fee from reserved to the holdings' cost and the shortfall",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4")))
				return b, kernel.Money{}
			},
			want: want{"606", "400", "4", "3990", ""},
		},
		{
			name: "cancelling after a partial fill releases only the unfilled remainder",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4")))
				return mustRelease(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "400", "4", "4596", ""},
		},
		{
			name: "a final fill below the limit leaves the price improvement to release",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4")))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 6, "590", "6")))
				return mustRelease(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "990", "10", "4000", ""},
		},
		{
			name: "a loss shrinks what the agent can redeploy",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return sell(t, &b, 10, "1000", "700", "0")
			},
			want: want{"0", "0", "300", "4700", "0"},
		},
		{
			name: "a sale's fee adds to the shortfall",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return sell(t, &b, 10, "1000", "1000", "5")
			},
			want: want{"0", "0", "5", "4995", "0"},
		},
		{
			name: "a gain returns the proceeds up to the lease and sweeps the rest to the sleeve",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return sell(t, &b, 10, "1000", "1500", "0")
			},
			want: want{"0", "0", "0", "5000", "500"},
		},
		{
			name: "a gain fills the shortfall of fees first and only sweeps what is left",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "10")
				return sell(t, &b, 10, "1000", "1100", "10")
			},
			want: want{"0", "0", "0", "5000", "80"},
		},
		{
			name: "a gain fills the shortfall of earlier losses before anything is swept",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				b, _ = sell(t, &b, 10, "1000", "600", "0")
				b = buy(t, &b, 10, "1000", "0")
				return sell(t, &b, 10, "1000", "1300", "0")
			},
			want: want{"0", "0", "100", "4900", "0"},
		},
		{
			name: "losses and fees are one shortfall that one gain fills",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "10")
				b, _ = sell(t, &b, 5, "500", "300", "5")
				return sell(t, &b, 5, "500", "800", "5")
			},
			want: want{"0", "0", "0", "5000", "80"},
		},
		{
			name: "selling part of the holdings keeps the rest's cost in usage",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return sell(t, &b, 4, "400", "450", "0")
			},
			want: want{"0", "600", "0", "4400", "50"},
		},
		{
			name: "a sale reservation uses only the fee its proceeds at the limit would not pay",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "0.10", "5"))), kernel.Money{}
			},
			want: want{"4", "1000", "0", "3996", ""},
		},
		{
			name: "a fief that used its whole lease can still sell when the proceeds pay the fee",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 50, "5000", "0")
				return must(t)(b.ReserveSale("s-1", saleReservation(t, 50, "90", "5"))), kernel.Money{}
			},
			want: want{"0", "5000", "0", "0", ""},
		},
		{
			name: "a top-up fills the shortfall, keeps the rest in the sleeve and leaves the lease as it was",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				b, _ = sell(t, &b, 10, "1000", "700", "0")
				out, rest, err := b.TopUp(pln(t, "500"))
				return must(t)(out, err), rest
			},
			want: want{"0", "0", "0", "5000", "200"},
		},
		{
			name: "a lease decrease down to the usage leaves nothing available",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				b = must(t)(b.ChangeLease(lease(t, "1000")))
				return must(t)(b.ChangeLease(lease(t, "5000"))), kernel.Money{}
			},
			want: want{"0", "1000", "0", "4000", ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, swept := tt.run(t, newBudget(t))
			tt.want.check(t, &b, swept)
		})
	}
}

// TestBudgetLeaseIncrease checks that a lease change, unlike a top-up, adds
// to what is available.
func TestBudgetLeaseIncrease(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buy(t, &b, 10, "1000", "0")
	b = must(t)(b.ChangeLease(lease(t, "6000")))
	equalMoney(t, "available", b.Available(), pln(t, "5000"))
}

// purchase returns a fill of n units of TESTA, with its cost and fee in PLN.
func purchase(t *testing.T, n int64, cost, fee string) *fiefs.Purchase {
	t.Helper()
	return &fiefs.Purchase{ID: fillID(), Instrument: testa(t), Units: units(n), Cost: pln(t, cost), Fee: pln(t, fee)}
}

// saleReservation returns a sale of n units of TESTA at a limit of limit PLN
// with fee PLN of fees.
func saleReservation(t *testing.T, n int64, limit, fee string) *fiefs.SaleReservation {
	t.Helper()
	return &fiefs.SaleReservation{Instrument: testa(t), Units: units(n), Limit: pln(t, limit), Fee: pln(t, fee)}
}

// sale returns a fill of a sale of n units of TESTA.
func sale(t *testing.T, n int64, lotsCost, proceeds, fee string) *fiefs.Sale {
	t.Helper()
	return &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: units(n), LotsCost: pln(t, lotsCost), Proceeds: pln(t, proceeds), Fee: pln(t, fee)}
}

// buy reserves cost plus fee for one intent buying n units of TESTA, fills it
// in one go and releases what is left.
func buy(t *testing.T, b *fiefs.Budget, n int64, cost, fee string) fiefs.Budget {
	t.Helper()
	id := fiefs.ReservationID("buy-" + cost + "-" + fee + "-" + b.Used().Amount().String())
	notional, err := pln(t, cost).Add(pln(t, fee))
	if err != nil {
		t.Fatal(err)
	}
	out := must(t)(b.Reserve(id, notional))
	out, booking := mustBook(t)(out.Commit(id, purchase(t, n, cost, fee)))
	if booking.Breached() {
		t.Fatalf("buying: %v", booking.Breaches)
	}
	return mustRelease(t)(out.Release(id))
}

// sell reserves a sale of n units of TESTA with its fee, at a limit its
// proceeds reach, fills it in one go, releases what is left and returns what
// it swept.
func sell(t *testing.T, b *fiefs.Budget, n int64, lotsCost, proceeds, fee string) (fiefs.Budget, kernel.Money) {
	t.Helper()
	id := fiefs.ReservationID("sell-" + lotsCost + "-" + proceeds + "-" + b.Used().Amount().String())
	out := must(t)(b.ReserveSale(id, saleReservation(t, n, "0.01", fee)))
	out, booking := mustBook(t)(out.Sell(id, sale(t, n, lotsCost, proceeds, fee)))
	if booking.Breached() {
		t.Fatalf("selling: %v", booking.Breaches)
	}
	return mustRelease(t)(out.Release(id)), booking.Swept
}

// TestBudgetBooksBreaches checks that a fill is the broker's fact: one past
// its reservation or the lease is booked, never refused, and its booking says
// which breach it raised, the caller's first.
func TestBudgetBooksBreaches(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		run      func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking)
		breaches []fiefs.Breach
		used     string
	}{
		{"a buy within its reservation", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "99", "1")))
		}, nil, "100"},
		{"a buy whose cost and fee pass its reservation", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "100", "0.01")))
		}, []fiefs.Breach{fiefs.BreachPastReservation}, "100.01"},
		{"a buy that passes the lease", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "5000")))
			return mustBook(t)(b.Commit("i-1", purchase(t, 50, "5000", "1")))
		}, []fiefs.Breach{fiefs.BreachPastReservation, fiefs.BreachPastLease}, "5001"},
		{"a buy the caller found past its limit", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			p := purchase(t, 1, "50", "0")
			p.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
			return mustBook(t)(b.Commit("i-1", p))
		}, []fiefs.Breach{fiefs.BreachPastLimit}, "100"},
		{"a sale of more units than its reservation held", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 5, "100", "1")))
			return mustBook(t)(b.Sell("s-1", sale(t, 7, "700", "700", "1")))
		}, []fiefs.Breach{fiefs.BreachPastReservation}, "301"},
		{"a sale whose fee passes its reserved fee nets the excess against its own proceeds", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1")))
			return mustBook(t)(b.Sell("s-1", sale(t, 10, "1000", "1000", "2")))
		}, nil, "2"},
		{"a sale whose fee passes its reserved fee and its own proceeds", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1")))
			return mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "100", "102")))
		}, []fiefs.Breach{fiefs.BreachPastReservation}, "1002"},
		{"a sale of more units than the fief holds", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1")))
			return mustBook(t)(b.Sell("s-1", sale(t, 12, "1000", "1200", "1")))
		}, []fiefs.Breach{fiefs.BreachPastHoldings, fiefs.BreachPastReservation}, "1"},
		{"a sale whose fee passes its proceeds and what is available", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 50, "5000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1")))
			return mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "0.5", "1")))
		}, []fiefs.Breach{fiefs.BreachPastLease}, "5000.5"},
		{"a partial sale whose paid fee takes a whole lease past it", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 1000, "5000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1000, "5", "10")))
			return mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10")))
		}, []fiefs.Breach{fiefs.BreachPastLease}, "5005"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, booking := tt.run(t, newBudget(t))
			if !slices.Equal(booking.Breaches, tt.breaches) || booking.Breached() != (len(tt.breaches) > 0) {
				t.Errorf("breaches = %v; want %v", booking.Breaches, tt.breaches)
			}
			equalMoney(t, "used", b.Used(), pln(t, tt.used))
		})
	}
}

// TestPartialSaleFeeNetsAgainstItsOwnFill follows a partial sale whose fee is
// more than its own fill's proceeds. A fief that used 4,950 PLN of its 5,000
// PLN lease on 990 units at 5 PLN reserves their sale at a 5 PLN limit with a
// 10 PLN fee, which their proceeds at the limit pay. The broker fills 1 unit
// first and charges the whole fee on it. The fill is one record: the reserved
// fee covers the fee, which is reserved usage in full from this fill on
// (Reservation.FeePaid), and the fill is judged on its net effect, within the
// lease. The rest's gain wins the fee back, and the whole sale ends where one
// fill of all of it would. With no room for the fee, the same fill breaches
// (TestBudgetBooksBreaches): breaches are judged on fills.
func TestPartialSaleFeeNetsAgainstItsOwnFill(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buy(t, &b, 990, "4950", "0")
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 990, "5", "10")))
	equalMoney(t, "available before", b.Available(), pln(t, "50"))

	b, booking := mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10")))
	if booking.Breached() {
		t.Fatalf("the partial fill breached: %v", booking.Breaches)
	}
	equalMoney(t, "used after the partial fill", b.Used(), pln(t, "4955"))
	r, _ := b.Reservation("s-1")
	equalMoney(t, "fee paid", r.FeePaid, pln(t, "10"))

	b, booking = mustBook(t)(b.Sell("s-1", sale(t, 989, "4945", "4964.98", "0")))
	if booking.Breached() {
		t.Fatalf("the final fill breached: %v", booking.Breaches)
	}
	equalMoney(t, "swept", booking.Swept, pln(t, "9.98"))
	b, released, err := b.Release("s-1")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "fee paid at the release", released.FeePaid, pln(t, "0"))
	(&want{"0", "0", "0", "5000", ""}).check(t, &b, kernel.Money{})
}

// TestReleaseUnfilled checks what a confirmed cancel releases (P-25): only
// what the broker confirms unfilled, the rest staying reserved for the fills
// it confirmed and reports later; and that releasing a cancelled sale, its
// unfilled units, its unpaid fee allowance and the fee its fill paid, leaves
// the usage as it was.
func TestReleaseUnfilled(t *testing.T) {
	t.Parallel()
	t.Run("a buy keeps what its confirmed fills need", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = must(t)(b.Reserve("i-1", pln(t, "1010")))
		b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 3, "300", "10")))
		// The cancel confirms 5 of the 10 units filled: 2 are not reported
		// yet, and 5 are unfilled at the 100 PLN limit.
		b, released, err := b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(5), Notional: pln(t, "500")})
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "released", released.Notional, pln(t, "500"))
		(&want{"200", "300", "10", "4490", ""}).check(t, &b, kernel.Money{})
		b, booking := mustBook(t)(b.Commit("i-1", purchase(t, 2, "200", "0")))
		if booking.Breached() {
			t.Fatalf("the late fill breached: %v", booking.Breaches)
		}
		b = mustRelease(t)(b.Release("i-1"))
		(&want{"0", "500", "10", "4490", ""}).check(t, &b, kernel.Money{})
	})
	t.Run("a sale's paid fee moves to the shortfall", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = buy(t, &b, 990, "4950", "0")
		b = must(t)(b.ReserveSale("s-1", saleReservation(t, 990, "5", "10")))
		b, _ = mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10")))
		b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(989)})
		if err != nil || !released.Units.Equal(units(989)) {
			t.Fatalf("ReleaseUnfilled = %s units, %v; want 989", released.Units, err)
		}
		(&want{"10", "4945", "0", "45", ""}).check(t, &b, kernel.Money{})
		b, released, err = b.Release("s-1")
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "fee paid", released.FeePaid, pln(t, "10"))
		(&want{"0", "4945", "10", "45", ""}).check(t, &b, kernel.Money{})
	})
	t.Run("a sale's unpaid fee allowance follows its unfilled units", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = buy(t, &b, 10, "1000", "0")
		// 10 units at a 1 PLN limit bring 10 PLN of the 15 PLN fee: the sale
		// uses 5.
		b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "15")))
		(&want{"5", "1000", "0", "3995", ""}).check(t, &b, kernel.Money{})
		b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(4)})
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "released allowance", released.Notional, pln(t, "4"))
		(&want{"5", "1000", "0", "3995", ""}).check(t, &b, kernel.Money{})
		b = mustRelease(t)(b.Release("s-1"))
		(&want{"0", "1000", "0", "4000", ""}).check(t, &b, kernel.Money{})
	})
}

// TestSalePastHoldingsAttributesProRata checks a sale of 7 units by a fief
// that holds 3: the fief's share of the proceeds is 3/7 of them, computed
// exactly and rounded once, down, to 8 places, it keeps the whole fee, and
// the unattributed remainder is the rest of the broker's proceeds exactly,
// so the share and the remainder add up to the fill to the last digit.
func TestSalePastHoldingsAttributesProRata(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buy(t, &b, 3, "300", "0")
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 3, "100", "1")))
	proceeds := pln(t, "1000.01")
	b, booking, err := b.Sell("s-1", &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: units(7), LotsCost: pln(t, "300"), Proceeds: proceeds, Fee: pln(t, "1")})
	if err != nil {
		t.Fatal(err)
	}
	if !booking.Unattributed.Units.Equal(units(4)) {
		t.Errorf("unattributed units = %s; want 4", booking.Unattributed.Units)
	}
	// 1000.01 * 3 / 7 = 428.575714285714..., rounded down to 428.57571428.
	equalMoney(t, "unattributed proceeds", booking.Unattributed.Proceeds, pln(t, "571.43428572"))
	// The fief's share less its lots' cost and the fee it keeps is its gain,
	// swept as its shortfall is empty.
	equalMoney(t, "swept", booking.Swept, pln(t, "127.57571428"))
	share := booking.Swept.Amount().Add(pln(t, "300").Amount()).Add(pln(t, "1").Amount())
	if !share.Add(booking.Unattributed.Proceeds.Amount()).Equal(proceeds.Amount()) {
		t.Errorf("share %s and remainder %s do not add up to %s", share, booking.Unattributed.Proceeds, proceeds)
	}
	equalMoney(t, "used", b.Used(), pln(t, "0"))
}

// TestRepeatedFillChangesNothing checks that a fill is booked once: the same
// execution ID again, a buy's or a sale's, comes back Repeated and changes
// nothing, even after its reservation is released.
func TestRepeatedFillChangesNothing(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = must(t)(b.Reserve("i-1", pln(t, "1000")))
	p := purchase(t, 5, "500", "1")
	b, _ = mustBook(t)(b.Commit("i-1", p))
	again, booking := mustBook(t)(b.Commit("i-1", p))
	if !booking.Repeated || booking.Breached() || !again.Used().Equal(b.Used()) || !again.Units(testa(t)).Equal(units(5)) {
		t.Errorf("a repeated buy: repeated %t, used %s, units %s", booking.Repeated, again.Used(), again.Units(testa(t)))
	}
	b = mustRelease(t)(b.Release("i-1"))
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 5, "100", "1")))
	s := sale(t, 2, "200", "250", "1")
	b, _ = mustBook(t)(b.Sell("s-1", s))
	b = mustRelease(t)(b.Release("s-1"))
	for name, got := range map[string]func() (fiefs.Budget, fiefs.Booking, error){
		"buy":  func() (fiefs.Budget, fiefs.Booking, error) { return b.Commit("i-1", p) },
		"sale": func() (fiefs.Budget, fiefs.Booking, error) { return b.Sell("s-1", s) },
	} {
		after, booking, err := got()
		if err != nil || !booking.Repeated || !after.Used().Equal(b.Used()) || !after.Units(testa(t)).Equal(units(3)) {
			t.Errorf("a repeated %s after its release: %v, repeated %t, used %s", name, err, booking.Repeated, after.Used())
		}
	}
}

// TestBudgetRefuses checks every refusal of the lease arithmetic, each leaving
// the budget it started from as it was.
func TestBudgetRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(t *testing.T, b fiefs.Budget) error
		want error
	}{
		{"a reservation above what is available", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "3000")))
			return errOf(b.Reserve("i-2", pln(t, "2000.01")))
		}, fiefs.ErrNotAvailable},
		{"a reservation of zero", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", pln(t, "0")))
		}, fiefs.ErrInvalidAmount},
		{"a negative reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", pln(t, "-1")))
		}, fiefs.ErrInvalidAmount},
		{"a second reservation under one ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "1")))
			return errOf(b.Reserve("i-1", pln(t, "1")))
		}, fiefs.ErrReservationExists},
		{"a sale of units the fief does not hold", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1")))
		}, fiefs.ErrUnitsNotAvailable},
		{"two sales of the same units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 6, "100", "1")))
			return errOf(b.ReserveSale("s-2", saleReservation(t, 5, "100", "1")))
		}, fiefs.ErrUnitsNotAvailable},
		{"a sale whose fee is more than its proceeds at the limit and what is available", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 50, "5000", "0")
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "1", "1.01")))
		}, fiefs.ErrNotAvailable},
		{"a sale of no units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 0, "100", "1")))
		}, fiefs.ErrInvalidAmount},
		{"a sale with no limit price", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "0", "1")))
		}, fiefs.ErrInvalidAmount},
		{"a fill of an unknown reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf2(b.Commit("i-1", purchase(t, 1, "1", "0")))
		}, fiefs.ErrNoReservation},
		{"a fill of zero cost", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf2(b.Commit("i-1", purchase(t, 1, "0", "1")))
		}, fiefs.ErrInvalidAmount},
		{"a fill of no units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf2(b.Commit("i-1", purchase(t, 0, "10", "1")))
		}, fiefs.ErrInvalidAmount},
		{"a negative fee", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf2(b.Commit("i-1", purchase(t, 1, "10", "-1")))
		}, fiefs.ErrInvalidAmount},
		{"a buy's fill booked to a sale reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1")))
			return errOf2(b.Commit("s-1", purchase(t, 1, "10", "0")))
		}, fiefs.ErrWrongReservation},
		{"a sale's fill booked to a buy reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf2(b.Sell("i-1", sale(t, 1, "100", "100", "0")))
		}, fiefs.ErrWrongReservation},
		{"a sale's fill of another instrument", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1")))
			s := sale(t, 1, "100", "100", "0")
			s.Instrument.Symbol = "OTHER"
			return errOf2(b.Sell("s-1", s))
		}, fiefs.ErrWrongReservation},
		{"a release of an unknown reservation", func(_ *testing.T, b fiefs.Budget) error {
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a release twice", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			b = mustRelease(t)(b.Release("i-1"))
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a sale of more cost than the holdings carry", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "100", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "0")))
			return errOf2(b.Sell("s-1", sale(t, 10, "100.01", "200", "0")))
		}, fiefs.ErrInvalidAmount},
		{"a buy's fill without its execution ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			p := purchase(t, 1, "10", "0")
			p.ID = ""
			return errOf2(b.Commit("i-1", p))
		}, fiefs.ErrInvalidFill},
		{"a sale's fill without its execution ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "100", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "0")))
			s := sale(t, 1, "10", "20", "0")
			s.ID = ""
			return errOf2(b.Sell("s-1", s))
		}, fiefs.ErrInvalidFill},
		{"releasing the unfilled part of an unknown reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf2(b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(1), Notional: pln(t, "1")}))
		}, fiefs.ErrNoReservation},
		{"releasing negative unfilled units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf2(b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(-1), Notional: pln(t, "1")}))
		}, fiefs.ErrInvalidAmount},
		{"a lease decrease below the usage (Q22)", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "1000")))
			return errOf(b.ChangeLease(lease(t, "999.99")))
		}, fiefs.ErrNotAvailable},
		{"a top-up of zero", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf2(b.TopUp(pln(t, "0")))
		}, fiefs.ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.run(t, newBudget(t)); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestBudgetRefusesOtherCurrencies checks that every amount must be in the
// lease's currency: no conversion happens in a fief's budget (Q21).
func TestBudgetRefusesOtherCurrencies(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseMoney("10", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	usdLease, err := fiefs.NewLease(usd)
	if err != nil {
		t.Fatal(err)
	}
	fresh := newBudget(t)
	b := buy(t, &fresh, 10, "1000", "0")
	b = must(t)(b.Reserve("i-1", pln(t, "100")))
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1")))
	usdSale := sale(t, 1, "100", "100", "0")
	usdSale.Proceeds = usd
	usdLimit := saleReservation(t, 1, "100", "1")
	usdLimit.Limit = usd
	usdFee := saleReservation(t, 1, "100", "1")
	usdFee.Fee = usd
	attempts := map[string]error{}
	_, attempts["reserve"] = b.Reserve("i-2", usd)
	_, attempts["reserve a sale's limit"] = b.ReserveSale("s-2", usdLimit)
	_, attempts["reserve a sale's fee"] = b.ReserveSale("s-2", usdFee)
	_, _, attempts["commit"] = b.Commit("i-1", &fiefs.Purchase{ID: fillID(), Instrument: testa(t), Units: units(1), Cost: usd, Fee: pln(t, "0")})
	_, _, attempts["release unfilled"] = b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Notional: usd})
	_, _, attempts["sell"] = b.Sell("s-1", usdSale)
	_, _, attempts["top-up"] = b.TopUp(usd)
	_, attempts["change lease"] = b.ChangeLease(usdLease)
	for name, err := range attempts {
		if !isMismatch(err) {
			t.Errorf("%s: err = %v; want a *kernel.CurrencyMismatchError", name, err)
		}
	}
}

// TestBudgetIsAValue checks that an operation never changes the budget it was
// called on, so a refused one changes nothing.
func TestBudgetIsAValue(t *testing.T) {
	t.Parallel()
	fresh := newBudget(t)
	before := must(t)(fresh.Reserve("i-1", pln(t, "100")))
	after, _ := mustBook(t)(before.Commit("i-1", purchase(t, 1, "60", "0")))
	_ = mustRelease(t)(after.Release("i-1"))
	r, ok := before.Reservation("i-1")
	if !ok {
		t.Fatal("the reservation left the budget it was made in")
	}
	equalMoney(t, "reserved before", r.Notional, pln(t, "100"))
	equalMoney(t, "cost before", before.Usage().Cost, pln(t, "0"))
	if !before.Units(testa(t)).IsZero() || len(before.Holdings()) != 0 {
		t.Errorf("the units bought joined the budget before: %v", before.Holdings())
	}
	if got := after.Reservations(); len(got) != 1 || !after.Units(testa(t)).Equal(units(1)) {
		t.Fatalf("after has %d reservations and %s units; want 1 and 1", len(got), after.Units(testa(t)))
	}
}

// TestNewLeaseRefusesNonPositive checks that a lease is a positive amount in
// a currency.
func TestNewLeaseRefusesNonPositive(t *testing.T) {
	t.Parallel()
	for _, amount := range []kernel.Money{pln(t, "0"), pln(t, "-5"), {}} {
		if _, err := fiefs.NewLease(amount); !errors.Is(err, fiefs.ErrInvalidLease) {
			t.Errorf("NewLease(%s) = %v; want ErrInvalidLease", amount, err)
		}
	}
}

// TestLotsCost checks the cost of a fief's lots, which with the reserved
// notional and the fees makes up its usage (P-12), against the ledger's lots.
func TestLotsCost(t *testing.T) {
	t.Parallel()
	isin, err := ledger.ParseISIN("PLTEST000010")
	if err != nil {
		t.Fatal(err)
	}
	in := ledger.Instrument{ISIN: isin, Symbol: "TESTA"}
	lot := func(cost kernel.Money, id string) ledger.Lot {
		return ledger.Lot{Instrument: in, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0)), Cost: cost, Origin: ledger.TransactionKey{Source: "test", ExternalID: id}}
	}
	usd, err := kernel.ParseMoney("1", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		lots    []ledger.Lot
		want    string
		wantErr bool
	}{
		{"no lots", nil, "0", false},
		{"one lot", []ledger.Lot{lot(pln(t, "400"), "t-1")}, "400", false},
		{"two lots", []ledger.Lot{lot(pln(t, "400"), "t-1"), lot(pln(t, "590.50"), "t-2")}, "990.50", false},
		{"a lot in another currency", []ledger.Lot{lot(pln(t, "400"), "t-1"), lot(usd, "t-2")}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := fiefs.LotsCost(tt.lots, currency(t, "PLN"))
			if tt.wantErr {
				if !isMismatch(err) {
					t.Fatalf("err = %v; want a *kernel.CurrencyMismatchError", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			equalMoney(t, "LotsCost", got, pln(t, tt.want))
		})
	}
}

// TestCheckLots checks that a budget matches the fief's lots in the ledger only
// when its cost is theirs, and reports a mismatch otherwise (P-15).
func TestCheckLots(t *testing.T) {
	t.Parallel()
	isin, err := ledger.ParseISIN("PLTEST000010")
	if err != nil {
		t.Fatal(err)
	}
	lot := func(cost string) ledger.Lot {
		return ledger.Lot{Instrument: ledger.Instrument{ISIN: isin, Symbol: "TESTA"}, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0)), Cost: pln(t, cost)}
	}
	fresh := newBudget(t)
	b := buy(t, &fresh, 4, "400", "4")
	if err := b.CheckLots([]ledger.Lot{lot("150"), lot("250")}); err != nil {
		t.Errorf("CheckLots of 400 PLN of lots = %v; want a match", err)
	}
	if err := b.CheckLots([]ledger.Lot{lot("150")}); !errors.Is(err, fiefs.ErrLotsMismatch) {
		t.Errorf("CheckLots of 150 PLN of lots = %v; want ErrLotsMismatch", err)
	}
}
