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

// TestBudgetFollowsD236 walks the cases D-236, D-237, D-241 and D-249 spell out for a
// 5,000 PLN lease, each from a fresh budget.
func TestBudgetFollowsD236(t *testing.T) {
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
			name: "a reservation is usage before any approval (D-241)",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				return must(t)(b.Reserve("i-1", notional(t, "1200"), noFees())), kernel.Money{}
			},
			want: want{"1200", "0", "0", "3800", ""},
		},
		{
			name: "a denied, expired or killed intent releases its whole reservation",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", notional(t, "1200"), noFees()))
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
				b = must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "10"), noFees()))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4"), minFee()))
				return b, kernel.Money{}
			},
			want: want{"606", "400", "4", "3990", ""},
		},
		{
			name: "cancelling after a partial fill releases only the unfilled remainder",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "10"), noFees()))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4"), minFee()))
				return mustRelease(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "400", "4", "4596", ""},
		},
		{
			name: "a final fill below the limit leaves the price improvement to release",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "10"), noFees()))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 4, "400", "4"), minFee()))
				b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 6, "590", "6"), minFee()))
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
			name: "a buy's fee is the fee schedule's when the agent expects less, with the exit-fee reserve of selling its units",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				return must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "1"), minFee())), kernel.Money{}
			},
			want: want{"1020", "0", "0", "3980", ""},
		},
		{
			name: "a buy's fee is the agent's when it expects more than the fee schedule",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				return must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "15"), minFee())), kernel.Money{}
			},
			want: want{"1025", "0", "0", "3975", ""},
		},
		{
			name: "a sale reservation uses its whole estimated fee, nothing offset by its proceeds",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "5"), noFees())), kernel.Money{}
			},
			want: want{"5", "1000", "0", "3995", ""},
		},
		{
			name: "a sale's estimated fee is the fee schedule's when the agent expects less",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, 10, "1000", "0")
				return must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "5"), minFee())), kernel.Money{}
			},
			want: want{"10", "1000", "0", "3990", ""},
		},
		{
			name: "a fief that used its whole lease, its exit-fee reserve included, can still exit",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buyWith(t, &b, 996, "4980", "10", minFee())
				return must(t)(b.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee())), kernel.Money{}
			},
			want: want{"10", "4980", "10", "0", ""},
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
	return &fiefs.Purchase{ID: fillID(), Instrument: testa(t), Units: units(n), Price: priceOf(t, n, cost), Cost: pln(t, cost), Fee: pln(t, fee)}
}

// saleReservation returns a sale of n units of TESTA at a limit of limit PLN
// with fee PLN of fees.
func saleReservation(t *testing.T, n int64, limit, fee string) *fiefs.SaleReservation {
	t.Helper()
	return &fiefs.SaleReservation{Instrument: testa(t), Units: units(n), Limit: pln(t, limit), Fee: pln(t, fee)}
}

// sale returns a fill of a sale of n units of TESTA, priced at its proceeds
// per unit, or 0.01 PLN when they are none.
func sale(t *testing.T, n int64, lotsCost, proceeds, fee string) *fiefs.Sale {
	t.Helper()
	return &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: units(n), Price: priceOf(t, n, proceeds), LotsCost: pln(t, lotsCost), Proceeds: pln(t, proceeds), Fee: pln(t, fee)}
}

// priceOf returns proceeds PLN per unit of n, rounded down to 8 places, or
// 0.01 PLN when that is none.
func priceOf(t *testing.T, n int64, proceeds string) kernel.Money {
	t.Helper()
	if n <= 0 {
		return pln(t, "0.01")
	}
	d, err := pln(t, proceeds).Amount().Quo(kernel.NewDecimal(n, 0), 8, kernel.RoundDown)
	if err != nil {
		t.Fatal(err)
	}
	if d.Sign() <= 0 {
		return pln(t, "0.01")
	}
	return kernel.NewMoney(d, currency(t, "PLN"))
}

// limitOf returns the least limit price, to 8 places, at which n units cost
// at least cost PLN.
func limitOf(t *testing.T, n int64, cost string) kernel.Money {
	t.Helper()
	limit := priceOf(t, n, cost)
	if limit.Mul(kernel.NewDecimal(n, 0)).Amount().Cmp(pln(t, cost).Amount()) < 0 {
		limit = kernel.NewMoney(limit.Amount().Add(kernel.NewDecimal(1, -8)), limit.Currency())
	}
	return limit
}

// buy reserves cost plus fee for one intent buying n units of TESTA, with no
// exit-fee reserve, fills it in one go and releases what is left.
func buy(t *testing.T, b *fiefs.Budget, n int64, cost, fee string) fiefs.Budget {
	t.Helper()
	return buyWith(t, b, n, cost, fee, noFees())
}

// buyWith is buy with the exit-fee reserve fees estimates for n units at
// cost over n.
func buyWith(t *testing.T, b *fiefs.Budget, n int64, cost, fee string, fees fiefs.FeeSchedule) fiefs.Budget {
	t.Helper()
	id := fiefs.ReservationID("buy-" + cost + "-" + fee + "-" + b.Used().Amount().String())
	r := &fiefs.BuyReservation{Instrument: testa(t), Units: units(n), Limit: limitOf(t, n, cost), Fee: pln(t, fee)}
	out := must(t)(b.Reserve(id, r, fees))
	out, booking := mustBook(t)(out.Commit(id, purchase(t, n, cost, fee), flatFee(t, fee)))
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
	out := must(t)(b.ReserveSale(id, saleReservation(t, n, "0.01", fee), noFees()))
	out, booking := mustBook(t)(out.Sell(id, sale(t, n, lotsCost, proceeds, fee), flatFee(t, fee)))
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
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "99", "1"), minFee()))
		}, nil, "100"},
		{"a buy whose fee passes its reservation", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "100", "0.01"), minFee()))
		}, []fiefs.Breach{fiefs.BreachFeePastReservation}, "100.01"},
		{"a buy whose fee passes the lease", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", buyReservation(t, 50, "100", "0"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 50, "5000", "1"), minFee()))
		}, []fiefs.Breach{fiefs.BreachFeePastReservation}, "5001"},
		{"a buy whose cost passes the lease", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", buyReservation(t, 50, "100", "0"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 50, "5001", "0"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastReservation, fiefs.BreachPastLease}, "5001"},
		{"a buy the caller found past its limit", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			p := purchase(t, 1, "50", "0")
			p.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
			return mustBook(t)(b.Commit("i-1", p, minFee()))
		}, []fiefs.Breach{fiefs.BreachPastLimit}, "100"},
		{"a sale of more units than its reservation held", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 5, "100", "1"), noFees()))
			return mustBook(t)(b.Sell("s-1", sale(t, 7, "700", "700", "1"), flatFee(t, "1")))
		}, []fiefs.Breach{fiefs.BreachPastReservation}, "301"},
		{"a sale whose fee passes its reservation and the fee schedule", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1"), noFees()))
			return mustBook(t)(b.Sell("s-1", sale(t, 10, "1000", "1000", "2"), noFees()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "2"},
		{"a sale whose fee passes its reservation and its own proceeds", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1"), noFees()))
			return mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "100", "102"), noFees()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "1002"},
		{"a sale filled above its limit nets its larger fee against what it brought", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			// Reserved at a 100 PLN limit, the fee schedule's 10 PLN; filled
			// at 1,500 PLN, it charges 15 PLN, as the schedule does there,
			// and brings 14,000 PLN more than at its limit.
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "0"), minFee()))
			return mustBook(t)(b.Sell("s-1", sale(t, 10, "1000", "15000", "15"), minFee()))
		}, nil, "0"},
		{"a sale whose split fills each charge the fee schedule's minimum", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			// The schedule's 10 PLN for all 10 units is reserved; two fills
			// at the limit charge its 10 PLN minimum each.
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "0"), minFee()))
			b, _ = mustBook(t)(b.Sell("s-1", sale(t, 5, "500", "500", "10"), minFee()))
			return mustBook(t)(b.Sell("s-1", sale(t, 5, "500", "500", "10"), minFee()))
		}, []fiefs.Breach{fiefs.BreachFeePastReservation}, "20"},
		{"a buy filled under its limit nets its larger fee against its cost", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "90", "10"), minFee()))
		}, nil, "100"},
		{"a buy's fee past the fee schedule, within what the agent had it reserve", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			// The agent expects a fee of 500 PLN where the schedule charges
			// 10, and the broker takes them: the reservation covers it, and
			// the owner hears of it all the same.
			b = must(t)(b.Reserve("i-1", buyReservation(t, 2, "100", "500"), minFee()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 2, "200", "500"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "710"},
		{"a sale's fee past the fee schedule, within what the agent had it reserve", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "500"), minFee()))
			return mustBook(t)(b.Sell("s-1", sale(t, 10, "1000", "1000", "500"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "500"},
		{"a buy's fee past the fee schedule that a better price pays for", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "50", "30"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "100"},
		{"a buy whose fee passes its reservation and the fee schedule", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "100", "2"), noFees()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "102"},
		{"a buy's fee past its reservation, split at the fee schedule", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			// Reserved under a schedule that charged nothing, so 5 PLN, the
			// agent's estimate, for the fee; filled once the schedule makes
			// it 10 PLN: of the 12 PLN charged, 2 PLN pass the schedule and
			// 5 PLN within it pass the reservation.
			b = must(t)(b.Reserve("i-1", buyReservation(t, 1, "100", "5"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "100", "12"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule, fiefs.BreachFeePastReservation}, "112"},
		{"a buy reserves the fee schedule's fee whatever the agent expects", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			// The agent expects 5 PLN; the schedule's 10 PLN is reserved,
			// and of the 12 PLN charged only the 2 PLN past it breaches.
			b = must(t)(b.Reserve("i-1", buyReservation(t, 1, "100", "5"), minFee()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 1, "100", "12"), minFee()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule}, "122"},
		{"a sale of more units than the fief holds", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "100", "1"), noFees()))
			return mustBook(t)(b.Sell("s-1", sale(t, 12, "1000", "1200", "1"), flatFee(t, "1")))
		}, []fiefs.Breach{fiefs.BreachPastHoldings, fiefs.BreachPastReservation}, "1"},
		{"a fee no exit-fee reserve covers takes a whole lease past it", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			// Bought with a fee schedule that charges nothing, the holding
			// has no exit-fee reserve; its complete exit reserves what is
			// available, nothing, and the broker charges 10 PLN.
			b = buy(t, &b, 1000, "5000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1000, "5", "10"), noFees()))
			return mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10"), noFees()))
		}, []fiefs.Breach{fiefs.BreachPastFeeSchedule, fiefs.BreachPastLease}, "5005"},
		{"a buy's fill the caller found past its order", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			p := purchase(t, 2, "50", "0")
			p.Breaches = []fiefs.Breach{fiefs.BreachPastOrder}
			// The unit past the reservation reserves its own exit fee, 10 PLN.
			return mustBook(t)(b.Commit("i-1", p, minFee()))
		}, []fiefs.Breach{fiefs.BreachPastOrder, fiefs.BreachPastReservation}, "110"},
		{"a buy of more units than its reservation held, for less than it held", func(t *testing.T, b fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
			t.Helper()
			b = must(t)(b.Reserve("i-1", buyReservation(t, 5, "100", "0"), noFees()))
			return mustBook(t)(b.Commit("i-1", purchase(t, 7, "350", "0"), noFees()))
		}, []fiefs.Breach{fiefs.BreachPastReservation}, "500"},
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

// TestReleaseUnfilled checks what a confirmed cancel releases (D-249): only
// what the broker confirms unfilled, the rest staying reserved for the fills
// it confirmed and reports later, and never more of the usage.
func TestReleaseUnfilled(t *testing.T) {
	t.Parallel()
	t.Run("a buy keeps what its confirmed fills need, its exit-fee reserve pro rata", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = must(t)(b.Reserve("i-1", buyReservation(t, 10, "100", "10"), minFee()))
		b, _ = mustBook(t)(b.Commit("i-1", purchase(t, 3, "300", "10"), minFee()))
		// The cancel confirms 5 of the 10 units filled: 2 are not reported
		// yet, and 5 are unfilled at the 100 PLN limit.
		b, released, err := b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(5), Notional: pln(t, "500")})
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "released", released.Notional, pln(t, "500"))
		equalMoney(t, "released exit-fee reserve", released.Exit, pln(t, "5"))
		(&want{"202", "300", "10", "4485", ""}).check(t, &b, kernel.Money{})
		b, booking := mustBook(t)(b.Commit("i-1", purchase(t, 2, "200", "0"), minFee()))
		if booking.Breached() {
			t.Fatalf("the late fill breached: %v", booking.Breaches)
		}
		b = mustRelease(t)(b.Release("i-1"))
		(&want{"0", "500", "10", "4485", ""}).check(t, &b, kernel.Money{})
		equalMoney(t, "exit-fee reserve", b.ExitReserve(testa(t)), pln(t, "5"))
	})
	t.Run("a sale keeps the fee of a fill its cancel confirmed", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = buyWith(t, &b, 990, "4950", "0", minFee())
		b = must(t)(b.ReserveSale("s-1", saleReservation(t, 990, "5", "0"), minFee()))
		// The cancel confirms 1 unit filled, which the broker reports after
		// it: the sale's whole reserved fee, its 10 PLN exit-fee reserve,
		// stays reserved for it.
		b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(989)})
		if err != nil || !released.Returned.IsZero() || !released.Units.Equal(units(989)) {
			t.Fatalf("ReleaseUnfilled = %+v, %v", released, err)
		}
		b, booking := mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee()))
		if booking.Breached() {
			t.Fatalf("the late fill breached: %v", booking.Breaches)
		}
		b = mustRelease(t)(b.Release("s-1"))
		(&want{"0", "4945", "10", "45", ""}).check(t, &b, kernel.Money{})
	})
	t.Run("a sale cancelled before any fill gives the exit-fee reserve back", func(t *testing.T) {
		t.Parallel()
		b := newBudget(t)
		b = buyWith(t, &b, 990, "4950", "0", minFee())
		b = must(t)(b.ReserveSale("s-1", saleReservation(t, 990, "5", "0"), minFee()))
		b = mustRelease(t)(b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(990)}))
		equalMoney(t, "exit-fee reserve before the release", b.ExitReserve(testa(t)), pln(t, "0"))
		b, released, err := b.Release("s-1")
		if err != nil {
			t.Fatal(err)
		}
		equalMoney(t, "returned", released.Returned, pln(t, "10"))
		equalMoney(t, "exit-fee reserve", b.ExitReserve(testa(t)), pln(t, "10"))
		(&want{"0", "4950", "0", "40", ""}).check(t, &b, kernel.Money{})
	})
}

// TestCancelKeepsTheAgentsHigherFeeEstimate checks that a confirmed cancel's
// release of a sale's unfilled units keeps the agent's fee estimate where it
// is higher than the fee schedule's, whole, until the reservation is
// released.
func TestCancelKeepsTheAgentsHigherFeeEstimate(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buy(t, &b, 10, "1000", "0")
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "15"), minFee()))
	(&want{"15", "1000", "0", "3985", ""}).check(t, &b, kernel.Money{})
	// The agent's 15 PLN estimate, above the schedule's 10 PLN, stays
	// whole for the 6 units still to be reported.
	b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(4)})
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "released own fee", released.Notional, pln(t, "0"))
	(&want{"15", "1000", "0", "3985", ""}).check(t, &b, kernel.Money{})
	b = mustRelease(t)(b.Release("s-1"))
	(&want{"0", "1000", "0", "4000", ""}).check(t, &b, kernel.Money{})
}

// TestLateFillAfterACancelCarriesTheWholeMinimumFee checks that a confirmed
// cancel keeps a sale's whole reserved fee, the agent's estimate above the
// fee schedule's included, until the fills it confirmed are booked: two late
// 1-unit fills each carry the whole 10 PLN minimum fee, which the schedule's
// fee for the 2 units at the limit, 10 PLN, would not cover.
func TestLateFillAfterACancelCarriesTheWholeMinimumFee(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	// 20 units bought at a 100 PLN limit: the holding's exit-fee
	// reserve is the schedule's 10 PLN minimum. The agent expects its
	// sale to be split and reserves 30 PLN of fees.
	b = buyWith(t, &b, 20, "2000", "0", minFee())
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 20, "100", "30"), minFee()))
	b, _ = mustBook(t)(b.Sell("s-1", sale(t, 10, "1000", "1000", "10"), minFee()))
	// The cancel confirms 12 units filled: 2 are still to be reported,
	// and each of their 1-unit fills carries the whole 10 PLN minimum,
	// though the schedule charges 2 units at the limit 10 PLN only.
	b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(8)})
	if err != nil || !released.Notional.IsZero() || !released.Exit.IsZero() || !released.Returned.IsZero() {
		t.Fatalf("ReleaseUnfilled = %+v, %v", released, err)
	}
	for range 2 {
		var booking fiefs.Booking
		b, booking = mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "100", "10"), minFee()))
		if booking.Breached() {
			t.Fatalf("a late fill breached: %v", booking.Breaches)
		}
	}
	b, released, err = b.Release("s-1")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "released own fee", released.Notional, pln(t, "0"))
	equalMoney(t, "returned to the holding", released.Returned, pln(t, "0"))
	if !b.Units(testa(t)).Equal(units(8)) {
		t.Errorf("units = %s; want 8", b.Units(testa(t)))
	}
}

// TestExitFeeReserveCoversTheRoundTrip follows the round trip D-241 reserves.
// A buy of 996 units at a 5 PLN limit under a fee schedule of 0.1% with a
// 10 PLN minimum reserves its notional, 4,980 PLN, the schedule's 10 PLN fee
// of buying them, though the agent expects none, and the 10 PLN fee of
// selling them, which leaves the 5,000 PLN lease fully used; the buy's fill
// charges its 10 PLN fee and moves the exit-fee reserve to the holding. A
// sale of all 996 at a 5 PLN limit claims it and reserves nothing more. The
// broker fills 1 unit first and charges the whole 10 PLN fee on it, which
// the reserve pays: no breach. The order is cancelled: the end state is
// consistent, with nothing left of the reserve for the 995 units still held,
// whose complete exit reserves what is available, while a split order whose
// fee does not fit is refused.
func TestExitFeeReserveCoversTheRoundTrip(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = must(t)(b.Reserve("b-1", buyReservation(t, 996, "5", "0"), minFee()))
	(&want{"5000", "0", "0", "0", ""}).check(t, &b, kernel.Money{})
	b, booking := mustBook(t)(b.Commit("b-1", purchase(t, 996, "4980", "10"), minFee()))
	if booking.Breached() {
		t.Fatalf("the buy breached: %v", booking.Breaches)
	}
	b = mustRelease(t)(b.Release("b-1"))
	equalMoney(t, "exit-fee reserve", b.ExitReserve(testa(t)), pln(t, "10"))
	equalMoney(t, "used", b.Used(), pln(t, "5000"))

	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee()))
	r, _ := b.Reservation("s-1")
	equalMoney(t, "claimed", r.Exit, pln(t, "10"))
	equalMoney(t, "own fee", r.Notional, pln(t, "0"))
	equalMoney(t, "used with the sale reserved", b.Used(), pln(t, "5000"))

	b, booking = mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee()))
	if booking.Breached() {
		t.Fatalf("the partial fill breached: %v", booking.Breaches)
	}
	b, released, err := b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(995)})
	if err != nil || !released.Units.Equal(units(995)) || !released.Returned.IsZero() {
		t.Fatalf("the cancel: %+v, %v", released, err)
	}
	b = mustRelease(t)(b.Release("s-1"))
	(&want{"0", "4975", "20", "5", ""}).check(t, &b, kernel.Money{})
	if !b.Units(testa(t)).Equal(units(995)) || !b.ExitReserve(testa(t)).IsZero() || len(b.Reservations()) != 0 {
		t.Errorf("after the cancel: %s units, exit-fee reserve %s, %d reservations", b.Units(testa(t)), b.ExitReserve(testa(t)), len(b.Reservations()))
	}
	if _, err := b.ReserveSale("s-2", saleReservation(t, 500, "5", "0"), minFee()); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Errorf("a split order whose fee does not fit: err = %v; want ErrNotAvailable", err)
	}
	exit := must(t)(b.ReserveSale("s-2", saleReservation(t, 995, "5", "0"), minFee()))
	equalMoney(t, "the complete exit's own fee", exit.Usage().Reserved, pln(t, "5"))
}

// TestFiefCannotUseItsWholeLeaseWithoutItsExit checks that a buy whose
// notional fits the lease but whose own fee or exit-fee reserve does not is
// refused, so no fief reaches a fully used lease with the exit of what it
// bought uncovered: the agent's estimate of no fee does not lower the
// schedule's. A buy that leaves the lease fully used holds the reserve.
func TestFiefCannotUseItsWholeLeaseWithoutItsExit(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	if _, err := b.Reserve("b-1", buyReservation(t, 1000, "5", "0"), minFee()); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Fatalf("a buy of the whole lease with no room for its exit: err = %v; want ErrNotAvailable", err)
	}
	if _, err := b.Reserve("b-1", buyReservation(t, 998, "5", "0"), minFee()); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Fatalf("a buy with room for its exit but not for the schedule's fee of buying: err = %v; want ErrNotAvailable", err)
	}
	b = buyWith(t, &b, 996, "4980", "10", minFee())
	u := b.Usage()
	equalMoney(t, "exit-fee reserve", u.ExitReserve, pln(t, "10"))
	equalMoney(t, "available", b.Available(), pln(t, "0"))
}

// TestExitFeeReserveIsHeldPerHolding checks that the exit-fee reserve moves
// pro rata: a buy's partial fills move their units' share to the holding, a
// sale claims its units' share of what no other sale claimed, rounded up to the
// smallest unit of the currency, the rest staying exactly, and a sale of the last units
// releases what is left.
func TestExitFeeReserveIsHeldPerHolding(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = must(t)(b.Reserve("b-1", buyReservation(t, 3, "100", "0"), minFee()))
	b, _ = mustBook(t)(b.Commit("b-1", purchase(t, 1, "100", "0"), minFee()))
	// 10 PLN for 3 units: the 2 units still to buy keep 6.66666666 PLN.
	equalMoney(t, "holding after one unit", b.ExitReserve(testa(t)), pln(t, "3.33333334"))
	b, _ = mustBook(t)(b.Commit("b-1", purchase(t, 2, "200", "0"), minFee()))
	equalMoney(t, "holding after all three", b.ExitReserve(testa(t)), pln(t, "10"))
	b = mustRelease(t)(b.Release("b-1"))

	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "0"), noFees()))
	r, _ := b.Reservation("s-1")
	equalMoney(t, "claimed for one unit", r.Exit, pln(t, "3.34"))
	equalMoney(t, "left for two", b.ExitReserve(testa(t)), pln(t, "6.66"))
	b = must(t)(b.ReserveSale("s-2", saleReservation(t, 2, "100", "0"), noFees()))
	r, _ = b.Reservation("s-2")
	equalMoney(t, "claimed for the other two", r.Exit, pln(t, "6.66"))
	equalMoney(t, "left", b.ExitReserve(testa(t)), pln(t, "0"))

	b, _ = mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "100", "1"), noFees()))
	b, released, err := b.Release("s-1")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "released with the sold unit", released.Exit, pln(t, "2.34"))
	b, released, err = b.Release("s-2")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "returned with the unsold units", released.Returned, pln(t, "6.66"))
	equalMoney(t, "holding", b.ExitReserve(testa(t)), pln(t, "6.66"))
	b, _ = sellAll(t, &b)
	if !b.ExitReserve(testa(t)).IsZero() || !b.Settled() {
		t.Errorf("a holding sold to none keeps %s of exit-fee reserve", b.ExitReserve(testa(t)))
	}
}

// sellAll sells every unit of TESTA b holds, all its cost, at 100 PLN each
// with no fee, and returns what it led to.
func sellAll(t *testing.T, b *fiefs.Budget) (fiefs.Budget, fiefs.Booking) {
	t.Helper()
	n := b.Units(testa(t))
	out := must(t)(b.ReserveSale("s-all", &fiefs.SaleReservation{Instrument: testa(t), Units: n, Limit: pln(t, "100"), Fee: pln(t, "0")}, noFees()))
	u := out.Usage()
	s := &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: n, Price: pln(t, "100"), LotsCost: u.Cost, Proceeds: pln(t, "100").Mul(n.Decimal()), Fee: pln(t, "0")}
	out, booking := mustBook(t)(out.Sell("s-all", s, noFees()))
	return mustRelease(t)(out.Release("s-all")), booking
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
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 3, "100", "1"), noFees()))
	proceeds := pln(t, "1000.01")
	b, booking, err := b.Sell("s-1", &fiefs.Sale{ID: fillID(), Instrument: testa(t), Units: units(7), Price: pln(t, "142.85"), LotsCost: pln(t, "300"), Proceeds: proceeds, Fee: pln(t, "1")}, noFees())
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
	b = must(t)(b.Reserve("i-1", notional(t, "1000"), noFees()))
	p := purchase(t, 5, "500", "1")
	b, _ = mustBook(t)(b.Commit("i-1", p, minFee()))
	again, booking := mustBook(t)(b.Commit("i-1", p, minFee()))
	if !booking.Repeated || booking.Breached() || !again.Used().Equal(b.Used()) || !again.Units(testa(t)).Equal(units(5)) {
		t.Errorf("a repeated buy: repeated %t, used %s, units %s", booking.Repeated, again.Used(), again.Units(testa(t)))
	}
	b = mustRelease(t)(b.Release("i-1"))
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 5, "100", "1"), noFees()))
	s := sale(t, 2, "200", "250", "1")
	b, _ = mustBook(t)(b.Sell("s-1", s, noFees()))
	b = mustRelease(t)(b.Release("s-1"))
	for name, got := range map[string]func() (fiefs.Budget, fiefs.Booking, error){
		"buy":  func() (fiefs.Budget, fiefs.Booking, error) { return b.Commit("i-1", p, minFee()) },
		"sale": func() (fiefs.Budget, fiefs.Booking, error) { return b.Sell("s-1", s, noFees()) },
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
			b = must(t)(b.Reserve("i-1", notional(t, "3000"), noFees()))
			return errOf(b.Reserve("i-2", notional(t, "2000.01"), noFees()))
		}, fiefs.ErrNotAvailable},
		{"a reservation of zero", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", notional(t, "0"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a negative reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", notional(t, "-1"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a second reservation under one ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "1"), noFees()))
			return errOf(b.Reserve("i-1", notional(t, "1"), noFees()))
		}, fiefs.ErrReservationExists},
		{"a sale of units the fief does not hold", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
		}, fiefs.ErrUnitsNotAvailable},
		{"two sales of the same units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 6, "100", "1"), noFees()))
			return errOf(b.ReserveSale("s-2", saleReservation(t, 5, "100", "1"), noFees()))
		}, fiefs.ErrUnitsNotAvailable},
		{"a split exit whose fee is more than what is available, whatever its proceeds", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 50, "5000", "0")
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "100", "0.01"), noFees()))
		}, fiefs.ErrNotAvailable},
		{"a buy whose exit-fee reserve is more than what is available", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", buyReservation(t, 1000, "5", "0"), minFee()))
		}, fiefs.ErrNotAvailable},
		{"a buy of no units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", buyReservation(t, 0, "5", "0"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a buy with a negative fee allowance", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", buyReservation(t, 1, "5", "-1"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a fee schedule that charges a negative fee", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Reserve("i-1", buyReservation(t, 1, "5", "0"), badFees()))
		}, fiefs.ErrInvalidAmount},
		{"a fee schedule that fails", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "100", "0"), failingFees{}))
		}, errFeeSchedule},
		{"a buy's fill of another instrument", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			p := purchase(t, 1, "10", "0")
			p.Instrument.Symbol = "OTHER"
			return errOf2(b.Commit("i-1", p, minFee()))
		}, fiefs.ErrWrongReservation},
		{"a buy's fill carrying an unknown breach", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			p := purchase(t, 1, "10", "0")
			p.Breaches = []fiefs.Breach{"past_patience"}
			return errOf2(b.Commit("i-1", p, minFee()))
		}, fiefs.ErrInvalidFill},
		{"a sale's fill carrying an unknown breach", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
			s := sale(t, 1, "100", "100", "0")
			s.Breaches = []fiefs.Breach{"past_patience"}
			return errOf2(b.Sell("s-1", s, noFees()))
		}, fiefs.ErrInvalidFill},
		{"a sale's fill with no price", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
			s := sale(t, 1, "100", "100", "0")
			s.Price = pln(t, "0")
			return errOf2(b.Sell("s-1", s, noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a sale of no units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 0, "100", "1"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a sale with no limit price", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.ReserveSale("s-1", saleReservation(t, 1, "0", "1"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a fill that names no reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf2(b.Commit("", purchase(t, 1, "1", "0"), minFee()))
		}, fiefs.ErrNoReservation},
		{"a fill of zero cost", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return errOf2(b.Commit("i-1", purchase(t, 1, "0", "1"), minFee()))
		}, fiefs.ErrInvalidAmount},
		{"a fill of no units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return errOf2(b.Commit("i-1", purchase(t, 0, "10", "1"), minFee()))
		}, fiefs.ErrInvalidAmount},
		{"a negative fee", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return errOf2(b.Commit("i-1", purchase(t, 1, "10", "-1"), minFee()))
		}, fiefs.ErrInvalidAmount},
		{"a buy's fill booked to a sale reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
			return errOf2(b.Commit("s-1", purchase(t, 1, "10", "0"), minFee()))
		}, fiefs.ErrWrongReservation},
		{"a sale's fill booked to a buy reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return errOf2(b.Sell("i-1", sale(t, 1, "100", "100", "0"), noFees()))
		}, fiefs.ErrWrongReservation},
		{"a sale's fill of another instrument", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "1000", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
			s := sale(t, 1, "100", "100", "0")
			s.Instrument.Symbol = "OTHER"
			return errOf2(b.Sell("s-1", s, noFees()))
		}, fiefs.ErrWrongReservation},
		{"a release of an unknown reservation", func(_ *testing.T, b fiefs.Budget) error {
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a release twice", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			b = mustRelease(t)(b.Release("i-1"))
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a sale of more cost than the holdings carry", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "100", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "0"), noFees()))
			return errOf2(b.Sell("s-1", sale(t, 10, "100.01", "200", "0"), noFees()))
		}, fiefs.ErrInvalidAmount},
		{"a buy's fill without its execution ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			p := purchase(t, 1, "10", "0")
			p.ID = ""
			return errOf2(b.Commit("i-1", p, minFee()))
		}, fiefs.ErrInvalidFill},
		{"a sale's fill without its execution ID", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, 10, "100", "0")
			b = must(t)(b.ReserveSale("s-1", saleReservation(t, 10, "1", "0"), noFees()))
			s := sale(t, 1, "10", "20", "0")
			s.ID = ""
			return errOf2(b.Sell("s-1", s, noFees()))
		}, fiefs.ErrInvalidFill},
		{"releasing the unfilled part of an unknown reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf2(b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(1), Notional: pln(t, "1")}))
		}, fiefs.ErrNoReservation},
		{"releasing negative unfilled units", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
			return errOf2(b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(-1), Notional: pln(t, "1")}))
		}, fiefs.ErrInvalidAmount},
		{"a lease decrease below the usage (D-238)", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", notional(t, "1000"), noFees()))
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
// lease's currency: no conversion happens in a fief's budget (D-236).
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
	b = must(t)(b.Reserve("i-1", notional(t, "100"), noFees()))
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
	usdSale := sale(t, 1, "100", "100", "0")
	usdSale.Proceeds = usd
	usdLimit := saleReservation(t, 1, "100", "1")
	usdLimit.Limit = usd
	usdFee := saleReservation(t, 1, "100", "1")
	usdFee.Fee = usd
	attempts := map[string]error{}
	usdBuy := notional(t, "1")
	usdBuy.Limit = usd
	usdBuyFee := notional(t, "1")
	usdBuyFee.Fee = usd
	_, attempts["reserve"] = b.Reserve("i-2", usdBuy, noFees())
	_, attempts["reserve a buy's fee"] = b.Reserve("i-2", usdBuyFee, noFees())
	_, attempts["a fee schedule in another currency"] = b.Reserve("i-2", notional(t, "1"), usdFees{})
	_, attempts["reserve a sale's limit"] = b.ReserveSale("s-2", usdLimit, noFees())
	_, attempts["reserve a sale's fee"] = b.ReserveSale("s-2", usdFee, noFees())
	_, _, attempts["commit"] = b.Commit("i-1", &fiefs.Purchase{ID: fillID(), Instrument: testa(t), Units: units(1), Price: usd, Cost: usd, Fee: pln(t, "0")}, minFee())
	_, _, attempts["release unfilled"] = b.ReleaseUnfilled("i-1", &fiefs.Unfilled{Notional: usd})
	_, _, attempts["sell"] = b.Sell("s-1", usdSale, noFees())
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
	before := must(t)(fresh.Reserve("i-1", notional(t, "100"), noFees()))
	after, _ := mustBook(t)(before.Commit("i-1", purchase(t, 1, "60", "0"), minFee()))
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
// notional and the fees makes up its usage (D-236, D-237), against the ledger's lots.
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
// when its cost is theirs, and reports a mismatch otherwise (D-247).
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

// percentFee is a synthetic fee schedule of 1% of an execution's value, with
// no minimum.
func percentFee() feeTable { return feeTable{rate: kernel.NewDecimal(1, -2)} }

// TestCompleteExitAboveItsLimitNeverBreaches checks that a fill is judged on
// its net effect, its proceeds less its fee. A fief buys 49 units at a 100 PLN
// limit under a 1% fee: 4,900 PLN, a 49 PLN fee and a 49 PLN exit-fee
// reserve, estimated at the buy's limit, use its 4,998 PLN lease to the last
// grosz. Its complete exit at a 100 PLN limit claims the 49 PLN and reserves
// nothing more. Filled at 110 PLN, the broker charges 1% of 5,390 PLN, 53.90
// PLN, as the schedule does: 4.90 PLN past the reserve, which the fill's 490
// PLN above its limit pays. No breach, and the usage falls.
func TestCompleteExitAboveItsLimitNeverBreaches(t *testing.T) {
	t.Parallel()
	b := fiefs.NewBudget(lease(t, "4998"))
	b = must(t)(b.Reserve("b-1", buyReservation(t, 49, "100", "49"), percentFee()))
	b, booking := mustBook(t)(b.Commit("b-1", purchase(t, 49, "4900", "49"), percentFee()))
	if booking.Breached() {
		t.Fatalf("the buy breached: %v", booking.Breaches)
	}
	b = mustRelease(t)(b.Release("b-1"))
	equalMoney(t, "exit-fee reserve", b.ExitReserve(testa(t)), pln(t, "49"))
	equalMoney(t, "available", b.Available(), pln(t, "0"))

	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 49, "100", "0"), percentFee()))
	used := b.Used()
	b, booking = mustBook(t)(b.Sell("s-1", sale(t, 49, "4900", "5390", "53.90"), percentFee()))
	if booking.Breached() {
		t.Fatalf("the complete exit above its limit breached: %v", booking.Breaches)
	}
	if b.Used().Amount().Cmp(used.Amount()) >= 0 {
		t.Errorf("used = %s; want less than %s", b.Used(), used)
	}
	b = mustRelease(t)(b.Release("s-1"))
	if !b.Settled() {
		t.Errorf("after the exit: %+v; want settled", b.Usage())
	}
}

// TestExitShortfalls checks what a holding's exit-fee reserve lacks once a
// sale's fill spent it on its fee and a cancel gave the unsold units back:
// the 10 PLN spent less the sold unit's share of the 10 PLN claimed, rounded
// down, with none held. Restoring it takes what is available and is refused
// when that is not enough.
func TestExitShortfalls(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buyWith(t, &b, 996, "4980", "10", minFee())
	if gaps := b.ExitShortfalls(); len(gaps) != 0 {
		t.Fatalf("a whole reserve lacks %v", gaps)
	}
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee()))
	if gaps := b.ExitShortfalls(); len(gaps) != 0 {
		t.Fatalf("a reserve a sale claimed lacks %v", gaps)
	}
	b, _ = mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee()))
	b = mustRelease(t)(b.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(995)}))
	b = mustRelease(t)(b.Release("s-1"))
	gaps := b.ExitShortfalls()
	if len(gaps) != 1 || gaps[0].Instrument != testa(t) || !gaps[0].Units.Equal(units(995)) {
		t.Fatalf("ExitShortfalls = %+v; want one, of 995 units of TESTA", gaps)
	}
	equalMoney(t, "reserve", gaps[0].Reserve, pln(t, "0"))
	equalMoney(t, "lacks", gaps[0].Lacks, pln(t, "9.98995984"))
	equalMoney(t, "available", b.Available(), pln(t, "5"))
	if _, _, err := b.RestoreExitReserve(); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Errorf("restoring more than is available: err = %v; want ErrNotAvailable", err)
	}
	b = must(t)(b.ChangeLease(lease(t, "5010")))
	restored, given, err := b.RestoreExitReserve()
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "given", given, pln(t, "9.98995984"))
	equalMoney(t, "exit-fee reserve", restored.ExitReserve(testa(t)), pln(t, "9.98995984"))
	if gaps := restored.ExitShortfalls(); len(gaps) != 0 {
		t.Errorf("after restoring: %+v", gaps)
	}
}

// TestRestoreExitReserveNeedsSettledBooks checks that a sale still reserved
// counts what it spent past its sold units' share as soon as its fill is
// booked, and that restoring the exit-fee reserve is refused while it is
// still reserved, however much is available.
func TestRestoreExitReserveNeedsSettledBooks(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buyWith(t, &b, 996, "4980", "10", minFee())
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee()))
	b, _ = mustBook(t)(b.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee()))
	if gaps := b.ExitShortfalls(); len(gaps) != 1 || !gaps[0].Lacks.Equal(pln(t, "9.98995984")) {
		t.Errorf("with the sale still reserved: %+v; want 9.98995984 PLN lacking", gaps)
	}
	b = must(t)(b.ChangeLease(lease(t, "6000")))
	if _, _, err := b.RestoreExitReserve(); !errors.Is(err, fiefs.ErrNotSettled) {
		t.Errorf("restoring with the sale still reserved: err = %v; want ErrNotSettled", err)
	}
}

// TestExitShortfallsHaveNoRoundingDust checks that a holding whose sales paid
// no fee from its exit-fee reserve lacks nothing, however its shares were
// rounded: 10 PLN for 3 units, claimed 6.67 PLN for 2 and the rest for
// 1, which sells, and then for the other 2, which are cancelled.
func TestExitShortfallsHaveNoRoundingDust(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	b = buyWith(t, &b, 3, "300", "0", minFee())
	b = must(t)(b.ReserveSale("s-2", saleReservation(t, 2, "100", "0"), noFees()))
	b = must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "0"), noFees()))
	b, _ = mustBook(t)(b.Sell("s-1", sale(t, 1, "100", "100", "0"), noFees()))
	b = mustRelease(t)(b.Release("s-1"))
	b = mustRelease(t)(b.ReleaseUnfilled("s-2", &fiefs.Unfilled{Units: units(2)}))
	b = mustRelease(t)(b.Release("s-2"))
	if gaps := b.ExitShortfalls(); len(gaps) != 0 {
		t.Errorf("ExitShortfalls = %+v; want none", gaps)
	}
	equalMoney(t, "exit-fee reserve", b.ExitReserve(testa(t)), pln(t, "6.67"))
}

// TestFillWithoutAFeeSchedule checks that a fill past its reservation is booked
// with the broker's fee when the fee schedule can't be read (D-247), a buy's and
// a sale's alike, with fee_not_checked, and with past_reservation too for what
// even its whole fee doesn't explain. One within its reservation raises nothing.
func TestFillWithoutAFeeSchedule(t *testing.T) {
	t.Parallel()
	unchecked, past := fiefs.BreachFeeNotChecked, fiefs.BreachPastReservation
	tests := []struct {
		name string
		book func(t *testing.T, b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error)
		fee  string
		want []fiefs.Breach
	}{
		{"a buy within its reservation", commitUnscheduled("100", "0"), "0", nil},
		{"a buy's fee past it", commitUnscheduled("100", "3"), "3", []fiefs.Breach{unchecked}},
		{"a buy's cost and fee past it", commitUnscheduled("101", "3"), "3", []fiefs.Breach{unchecked, past}},
		{"a sale within its reservation", sellUnscheduled("1"), "1", nil},
		{"a sale's fee past it", sellUnscheduled("2"), "2", []fiefs.Breach{unchecked}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := newBudget(t)
			b = buy(t, &b, 10, "1000", "0")
			got, booking, err := tt.book(t, &b)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(booking.Breaches, tt.want) {
				t.Errorf("breaches = %v; want %v", booking.Breaches, tt.want)
			}
			equalMoney(t, "shortfall", got.Usage().Shortfall, pln(t, tt.fee))
		})
	}
}

// commitUnscheduled books a buy's fill of 1 unit for cost and fee against a
// reservation of 1 unit at 100 PLN and no fee, with no fee schedule to ask.
func commitUnscheduled(cost, fee string) func(*testing.T, *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) {
	return func(t *testing.T, b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) {
		t.Helper()
		held := must(t)(b.Reserve("i-1", buyReservation(t, 1, "100", "0"), noFees()))
		return held.Commit("i-1", purchase(t, 1, cost, fee), failingFees{})
	}
}

// sellUnscheduled books a sale's fill of 1 unit at its limit and at its cost,
// 100 PLN, with fee against a reservation with a fee of 1 PLN, with no fee
// schedule to ask.
func sellUnscheduled(fee string) func(*testing.T, *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) {
	return func(t *testing.T, b *fiefs.Budget) (fiefs.Budget, fiefs.Booking, error) {
		t.Helper()
		held := must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
		return held.Sell("s-1", sale(t, 1, "100", "100", fee), failingFees{})
	}
}

// TestFeesOfAnOrderAreJudgedTogether books the fills of one order, a buy's and a sale's, whose
// fees the broker splits as it likes: only what the fees come to beyond the schedule's fee for
// the whole order, and beyond its fees for the fills so far, is a breach, and once.
func TestFeesOfAnOrderAreJudgedTogether(t *testing.T) {
	t.Parallel()
	const past = fiefs.BreachPastFeeSchedule
	type chargedFill struct {
		units int64
		price string
		fee   string
		want  []fiefs.Breach
	}
	for name, tt := range map[string]struct {
		fees  feeTable
		units int64
		sale  bool
		fills []chargedFill
	}{
		"the whole order's fee with a buy's first fill": {percentFee(), 10, false, []chargedFill{{4, "100", "10", nil}, {6, "100", "0", nil}}},
		"the whole order's fee with a sale's first":     {percentFee(), 10, true, []chargedFill{{4, "100", "10", nil}, {6, "100", "0", nil}}},
		"a sale's at a price above its limit":           {percentFee(), 10, true, []chargedFill{{4, "110", "11", nil}, {6, "110", "0", nil}}},
		"a fee rounded up":                              {feeTable{rate: kernel.NewDecimal(1234, -6)}, 10, false, []chargedFill{{10, "100", "1.24", nil}}},
		"a flat minimum with the first fill":            {minFee(), 10, false, []chargedFill{{1, "100", "10", nil}, {9, "100", "0", nil}}},
		// The reservation holds one minimum, so the second passes it by its fee alone.
		"a minimum with every fill":          {minFee(), 10, false, []chargedFill{{5, "100", "10", nil}, {5, "100", "10", []fiefs.Breach{fiefs.BreachFeePastReservation}}}},
		"a charge past all of it":            {percentFee(), 10, false, []chargedFill{{4, "100", "10.01", []fiefs.Breach{past}}}},
		"a second fee after the whole one":   {percentFee(), 10, false, []chargedFill{{4, "90", "10", nil}, {6, "90", "6", []fiefs.Breach{past}}}},
		"a fill after a charge told of once": {percentFee(), 10, false, []chargedFill{{4, "90", "12", []fiefs.Breach{past}}, {6, "90", "0", nil}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBudget(t)
			if tt.sale {
				b = buyWith(t, &b, tt.units, "1000", "0", tt.fees)
				b = must(t)(b.ReserveSale("i-1", saleReservation(t, tt.units, "100", "0"), tt.fees))
			} else {
				b = must(t)(b.Reserve("i-1", buyReservation(t, tt.units, "100", "0"), tt.fees))
			}
			order := fiefs.OrderFees{Units: units(tt.units), Limit: pln(t, "100")}
			for i, f := range tt.fills {
				var got []fiefs.Breach
				b, got = bookOf(t, &b, &order, tt.sale, tt.fees, f.units, f.price, f.fee)
				if !slices.Equal(got, f.want) {
					t.Errorf("fill %d: breaches = %v; want %v", i+1, got, f.want)
				}
			}
		})
	}
}

// bookOf books the next fill of the reservation i-1, a buy's, or a sale's of units that cost 100
// PLN each, adds it to order's fills and returns its breaches.
func bookOf(t *testing.T, b *fiefs.Budget, order *fiefs.OrderFees, sells bool, fees fiefs.FeeSchedule, n int64, price, fee string) (fiefs.Budget, []fiefs.Breach) {
	t.Helper()
	worth := func(price string) string { return pln(t, price).Mul(units(n).Decimal()).Amount().String() }
	var (
		out     fiefs.Budget
		booking fiefs.Booking
	)
	if sells {
		s := sale(t, n, worth("100"), worth(price), fee)
		s.Order = *order
		out, booking = mustBook(t)(b.Sell("i-1", s, fees))
	} else {
		p := purchase(t, n, worth(price), fee)
		p.Order = *order
		out, booking = mustBook(t)(b.Commit("i-1", p, fees))
	}
	order.Earlier = append(order.Earlier, fiefs.Filled{Units: units(n), Price: pln(t, price), Fee: pln(t, fee)})
	return out, booking.Breaches
}

// TestOrderFeeIsWhatIsReservedForIt checks what a reservation holds for its order's own fee,
// which the owner signs: the larger of the agent's estimate and the schedule's fee, without the
// exit-fee reserve a buy holds besides, and for a sale what its holding's reserve pays of it too.
func TestOrderFeeIsWhatIsReservedForIt(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		reserve func(b *fiefs.Budget) (fiefs.Budget, error)
		want    string
	}{
		"a buy by the schedule": {func(b *fiefs.Budget) (fiefs.Budget, error) {
			return b.Reserve("i-1", buyReservation(t, 2, "100", "1"), minFee())
		}, "10"},
		"a buy by the agent's estimate": {func(b *fiefs.Budget) (fiefs.Budget, error) {
			return b.Reserve("i-1", buyReservation(t, 2, "100", "500"), minFee())
		}, "500"},
		"a sale its reserve pays": {func(b *fiefs.Budget) (fiefs.Budget, error) {
			return b.ReserveSale("i-1", saleReservation(t, 20, "100", "0"), minFee())
		}, "10"},
		"a sale by the agent's estimate": {
			func(b *fiefs.Budget) (fiefs.Budget, error) {
				return b.ReserveSale("i-1", saleReservation(t, 5, "100", "500"), minFee())
			}, "500",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBudget(t)
			b = buyWith(t, &b, 20, "2000", "0", minFee())
			got := must(t)(tt.reserve(&b))
			r, ok := got.Reservation("i-1")
			if !ok {
				t.Fatal("nothing is reserved")
			}
			equalMoney(t, "the fee", r.OrderFee(), pln(t, tt.want))
		})
	}
}
