package fiefs_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestSettlingJudgesTheFeesOfWhatFilled settles orders whose rest was cancelled or whose fees
// nobody could judge as they were booked: a fee beyond what the units that filled explain is told
// of then, once, and suspends an active fief.
func TestSettlingJudgesTheFeesOfWhatFilled(t *testing.T) {
	t.Parallel()
	const past, unchecked = fiefs.BreachPastFeeSchedule, fiefs.BreachFeeNotChecked
	fill := func(id string, n int64, fee string) fiefs.Filled {
		return fiefs.Filled{ID: fiefs.FillID(id), Units: units(n), Price: pln(t, "100"), Fee: pln(t, fee)}
	}
	told := func(kind fiefs.Breach, fill fiefs.FillID) []fiefs.BreachRecord {
		return []fiefs.BreachRecord{{Kind: kind, Cause: kind.Cause(), Fill: fill}}
	}
	for name, tt := range map[string]struct {
		fees   fiefs.FeeSchedule
		sale   bool
		state  fiefs.State
		before []fiefs.BreachRecord
		fills  []fiefs.Filled
		want   []fiefs.BreachRecord
	}{
		"a fee of what filled":                   {percentFee(), false, fiefs.StateActive, nil, []fiefs.Filled{fill("e-1", 4, "4")}, nil},
		"the whole order's fee, the rest gone":   {percentFee(), false, fiefs.StateActive, nil, []fiefs.Filled{fill("e-1", 4, "10")}, told(past, "e-1")},
		"a sale's":                               {percentFee(), true, fiefs.StateActive, nil, []fiefs.Filled{fill("e-1", 3, "9"), fill("e-2", 1, "0")}, told(past, "e-2")},
		"a minimum with every fill":              {minFee(), false, fiefs.StateActive, nil, []fiefs.Filled{fill("e-1", 2, "10"), fill("e-2", 2, "10")}, nil},
		"told of already":                        {percentFee(), false, fiefs.StateSuspended, told(past, "e-1"), []fiefs.Filled{fill("e-1", 4, "10")}, told(past, "e-1")},
		"another order's told of":                {percentFee(), false, fiefs.StateSuspended, told(past, "e-0"), []fiefs.Filled{fill("e-1", 4, "10")}, slices.Concat(told(past, "e-0"), told(past, "e-1"))},
		"no schedule":                            {failingFees{}, false, fiefs.StateActive, nil, []fiefs.Filled{fill("e-1", 4, "10")}, nil},
		"no schedule, known":                     {failingFees{}, false, fiefs.StateSuspended, told(unchecked, "e-1"), []fiefs.Filled{fill("e-1", 4, "4")}, told(unchecked, "e-1")},
		"not checked then and too large":         {percentFee(), false, fiefs.StateSuspended, told(unchecked, "e-1"), []fiefs.Filled{fill("e-1", 4, "5")}, slices.Concat(told(unchecked, "e-1"), told(past, "e-1"))},
		"a revoked fief's is on its history too": {percentFee(), false, fiefs.StateRevoked, nil, []fiefs.Filled{fill("e-1", 4, "10")}, told(past, "e-1")},
		"nothing of a fief that is over":         {percentFee(), false, fiefs.StateClosed, nil, []fiefs.Filled{fill("e-1", 4, "10")}, nil},
		"nothing filled":                         {failingFees{}, false, fiefs.StateActive, nil, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := fiefIn(t, tt.state)
			f.Breaches = tt.before
			// The order was for 10 units.
			next, err := f.SettleFees(&fiefs.OrderFees{Units: units(10), Limit: pln(t, "100"), Earlier: tt.fills}, tt.sale, tt.fees)
			if err != nil || !slices.Equal(next.Breaches, tt.want) {
				t.Fatalf("breaches = %v, %v; want %v", next.Breaches, err, tt.want)
			}
			want := tt.state
			if tt.state == fiefs.StateActive && len(tt.want) > 0 {
				want = fiefs.StateSuspended
			}
			if next.State != want {
				t.Errorf("the fief is %s, want %s", next.State, want)
			}
		})
	}
}

// TestPartOfAHoldingIsSoldAtAFullLease sells a holding of 3 units whose exit costs 1 PLN one by
// one, with nothing available: the first sale is charged 0.34 PLN, a grosz's fraction more than
// its share, and isn't refused for it. What is left covers one complete exit still.
func TestPartOfAHoldingIsSoldAtAFullLease(t *testing.T) {
	t.Parallel()
	b := newBudget(t)
	third := feeTable{rate: pln(t, "0.00333333").Amount()}
	b = must(t)(b.Reserve("b-1", buyReservation(t, 3, "100", "0"), third))
	b, _ = mustBook(t)(b.Commit("b-1", purchase(t, 3, "300", "1"), third))
	b = mustRelease(t)(b.Release("b-1"))
	b = must(t)(b.Reserve("b-2", &fiefs.BuyReservation{Instrument: testa(t), Units: units(1), Limit: b.Available(), Fee: pln(t, "0")}, noFees()))
	equalMoney(t, "available", b.Available(), pln(t, "0"))
	first := must(t)(b.ReserveSale("s-1", saleReservation(t, 1, "100", "0"), third))
	r, _ := first.Reservation("s-1")
	equalMoney(t, "claimed", r.Exit, pln(t, "0.34"))
	equalMoney(t, "left for the others", first.ExitReserve(testa(t)), pln(t, "0.66"))
	if _, err := first.ReserveSale("s-2", saleReservation(t, 1, "100", "0"), third); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Errorf("a second order of part of it: %v, want ErrNotAvailable, since three fees are more than one", err)
	}
	must(t)(first.ReserveSale("s-2", saleReservation(t, 2, "100", "0"), third))
}
