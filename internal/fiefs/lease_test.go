package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// want is a budget's expected usage, available amount and, for a sale or a
// top-up, what went back to the offensive sleeve. Amounts are PLN.
type want struct {
	reserved, cost, fees, losses, available, swept string
}

// check compares b, and swept when the case sets it, with w.
func (w *want) check(t *testing.T, b *fiefs.Budget, swept kernel.Money) {
	t.Helper()
	u := b.Usage()
	equalMoney(t, "reserved", u.Reserved, pln(t, w.reserved))
	equalMoney(t, "cost", u.Cost, pln(t, w.cost))
	equalMoney(t, "fees", u.Fees, pln(t, w.fees))
	equalMoney(t, "losses", u.Losses, pln(t, w.losses))
	equalMoney(t, "available", b.Available(), pln(t, w.available))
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
			want: want{"0", "0", "0", "0", "5000", ""},
		},
		{
			name: "a reservation is usage before any approval (P-13)",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				return must(t)(b.Reserve("i-1", pln(t, "1200"))), kernel.Money{}
			},
			want: want{"1200", "0", "0", "0", "3800", ""},
		},
		{
			name: "a denied, expired or killed intent releases its whole reservation",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1200")))
				out, released, err := b.Release("i-1")
				equalMoney(t, "released", released, pln(t, "1200"))
				return must(t)(out, err), kernel.Money{}
			},
			want: want{"0", "0", "0", "0", "5000", ""},
		},
		{
			name: "a partial fill moves its cost and fee from reserved to the holdings' cost and fees",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				return must(t)(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "400"), Fee: pln(t, "4")})), kernel.Money{}
			},
			want: want{"606", "400", "4", "0", "3990", ""},
		},
		{
			name: "cancelling after a partial fill releases only the unfilled remainder",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				b = must(t)(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "400"), Fee: pln(t, "4")}))
				return mustMoney(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "400", "4", "0", "4596", ""},
		},
		{
			name: "a final fill below the limit leaves the price improvement to release",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1010")))
				b = must(t)(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "400"), Fee: pln(t, "4")}))
				b = must(t)(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "590"), Fee: pln(t, "6")}))
				return mustMoney(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "990", "10", "0", "4000", ""},
		},
		{
			name: "fees shrink what is available",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = must(t)(b.Reserve("i-1", pln(t, "1000")))
				b = must(t)(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "990"), Fee: pln(t, "10")}))
				return mustMoney(t)(b.Release("i-1")), kernel.Money{}
			},
			want: want{"0", "990", "10", "0", "4000", ""},
		},
		{
			name: "a loss shrinks what the agent can redeploy",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "700"), Fee: pln(t, "0")})
				return must(t)(out, err), swept
			},
			want: want{"0", "0", "0", "300", "4700", "0"},
		},
		{
			name: "a sale's fee adds to the fees",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "1000"), Fee: pln(t, "5")})
				return must(t)(out, err), swept
			},
			want: want{"0", "0", "5", "0", "4995", "0"},
		},
		{
			name: "a gain returns the proceeds up to the lease and sweeps the rest to the sleeve",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "1500"), Fee: pln(t, "0")})
				return must(t)(out, err), swept
			},
			want: want{"0", "0", "0", "0", "5000", "500"},
		},
		{
			name: "a gain wins back the fees first and only sweeps what is left",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "10")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "1100"), Fee: pln(t, "10")})
				return must(t)(out, err), swept
			},
			want: want{"0", "0", "0", "0", "5000", "80"},
		},
		{
			name: "a gain wins back earlier losses before anything is swept",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				b = mustMoney(t)(b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "600"), Fee: pln(t, "0")}))
				b = buy(t, &b, "1000", "0")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "1300"), Fee: pln(t, "0")})
				return must(t)(out, err), swept
			},
			want: want{"0", "0", "0", "100", "4900", "0"},
		},
		{
			name: "selling part of the holdings keeps the rest's cost in usage",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				out, swept, err := b.Sell(&fiefs.Sale{LotsCost: pln(t, "400"), Proceeds: pln(t, "450"), Fee: pln(t, "0")})
				return must(t)(out, err), swept
			},
			want: want{"0", "600", "0", "0", "4400", "50"},
		},
		{
			name: "a top-up wins back losses and keeps the rest in the sleeve",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				b = mustMoney(t)(b.Sell(&fiefs.Sale{LotsCost: pln(t, "1000"), Proceeds: pln(t, "700"), Fee: pln(t, "0")}))
				out, rest, err := b.TopUp(pln(t, "500"))
				return must(t)(out, err), rest
			},
			want: want{"0", "0", "0", "0", "5000", "200"},
		},
		{
			name: "a lease increase adds to what is available",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				return must(t)(b.ChangeLease(lease(t, "6000"))), kernel.Money{}
			},
			want: want{"0", "1000", "0", "0", "5000", ""},
		},
		{
			name: "a lease decrease down to the usage leaves nothing available",
			run: func(t *testing.T, b fiefs.Budget) (fiefs.Budget, kernel.Money) {
				t.Helper()
				b = buy(t, &b, "1000", "0")
				return must(t)(b.ChangeLease(lease(t, "1000"))), kernel.Money{}
			},
			want: want{"0", "1000", "0", "0", "0", ""},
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

// buy reserves cost plus fee for one intent, fills it in one go and releases
// what is left.
func buy(t *testing.T, b *fiefs.Budget, cost, fee string) fiefs.Budget {
	t.Helper()
	id := fiefs.ReservationID("buy-" + cost + "-" + fee + "-" + b.Used().Amount().String())
	notional, err := pln(t, cost).Add(pln(t, fee))
	if err != nil {
		t.Fatal(err)
	}
	out := must(t)(b.Reserve(id, notional))
	out = must(t)(out.Commit(id, fiefs.Purchase{Cost: pln(t, cost), Fee: pln(t, fee)}))
	return mustMoney(t)(out.Release(id))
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
		{"a fill of an unknown reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			return errOf(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "1"), Fee: pln(t, "0")}))
		}, fiefs.ErrNoReservation},
		{"a fill above its reservation", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "100"), Fee: pln(t, "0.01")}))
		}, fiefs.ErrExceedsReservation},
		{"a fill of zero cost", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "0"), Fee: pln(t, "1")}))
		}, fiefs.ErrInvalidAmount},
		{"a negative fee", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			return errOf(b.Commit("i-1", fiefs.Purchase{Cost: pln(t, "10"), Fee: pln(t, "-1")}))
		}, fiefs.ErrInvalidAmount},
		{"a release of an unknown reservation", func(_ *testing.T, b fiefs.Budget) error {
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a release twice", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = must(t)(b.Reserve("i-1", pln(t, "100")))
			b = mustMoney(t)(b.Release("i-1"))
			return errOf2(b.Release("i-1"))
		}, fiefs.ErrNoReservation},
		{"a sale of more cost than the holdings carry", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, "100", "0")
			return errOf2(b.Sell(&fiefs.Sale{LotsCost: pln(t, "100.01"), Proceeds: pln(t, "200"), Fee: pln(t, "0")}))
		}, fiefs.ErrInvalidAmount},
		{"a sale whose fee is more than its proceeds and what is available", func(t *testing.T, b fiefs.Budget) error {
			t.Helper()
			b = buy(t, &b, "5000", "0")
			return errOf2(b.Sell(&fiefs.Sale{LotsCost: pln(t, "10"), Proceeds: pln(t, "0"), Fee: pln(t, "1")}))
		}, fiefs.ErrNotAvailable},
		{"a lease decrease below the usage", func(t *testing.T, b fiefs.Budget) error {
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
// lease's currency: no conversion happens in a fief's budget.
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
	b := must(t)(fresh.Reserve("i-1", pln(t, "100")))
	attempts := map[string]error{}
	_, attempts["reserve"] = b.Reserve("i-2", usd)
	_, attempts["commit"] = b.Commit("i-1", fiefs.Purchase{Cost: usd, Fee: pln(t, "0")})
	_, _, attempts["sell"] = b.Sell(&fiefs.Sale{LotsCost: pln(t, "0"), Proceeds: usd, Fee: pln(t, "0")})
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
	after := must(t)(before.Commit("i-1", fiefs.Purchase{Cost: pln(t, "60"), Fee: pln(t, "0")}))
	_ = mustMoney(t)(after.Release("i-1"))
	r, ok := before.Reservation("i-1")
	if !ok {
		t.Fatal("the reservation left the budget it was made in")
	}
	equalMoney(t, "reserved before", r.Notional, pln(t, "100"))
	equalMoney(t, "cost before", before.Usage().Cost, pln(t, "0"))
	if got := after.Reservations(); len(got) != 1 {
		t.Fatalf("after has %d reservations; want 1", len(got))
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
	b := buy(t, &fresh, "400", "4")
	if err := b.CheckLots([]ledger.Lot{lot("150"), lot("250")}); err != nil {
		t.Errorf("CheckLots of 400 PLN of lots = %v; want a match", err)
	}
	if err := b.CheckLots([]ledger.Lot{lot("150")}); !errors.Is(err, fiefs.ErrLotsMismatch) {
		t.Errorf("CheckLots of 150 PLN of lots = %v; want ErrLotsMismatch", err)
	}
}
