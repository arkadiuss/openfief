package fiefs_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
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

// partFees is a fee schedule for each way a broker's fee for a part of an order comes to more
// than the part's share of the whole order's: its minimum charged each time, and its rounding.
func partFees() map[string]feeTable {
	return map[string]feeTable{"a minimum": minFee(), "rounding": {rate: kernel.NewDecimal(12345, -7)}}
}

// TestTheFeeOfEachPartSuspendsNothing books an order in 5 parts of 2 units at its limit, each
// charged what the fee schedule says, which together passes the one fee reserved for it (D-247),
// a buy's and a sale's, of a fief with room in its lease and of one that uses all of it. Every
// part is booked, the fief stays active and settling the order finds nothing. With no room a
// buy's fees take the usage past the lease: then nothing is available, another buy is refused,
// and the holding still sells whole in one order. A sale's don't, since each part gives back
// what its units cost.
func TestTheFeeOfEachPartSuspendsNothing(t *testing.T) {
	t.Parallel()
	for kind, fees := range partFees() {
		for name, tt := range map[string]struct{ sells, full bool }{
			"a buy": {false, false}, "a buy at a used lease": {false, true}, "a sale": {true, false}, "a sale at a used lease": {true, true},
		} {
			t.Run(kind+", "+name, func(t *testing.T) {
				t.Parallel()
				partsAreExplained(t, fees, tt.sells, tt.full)
			})
		}
	}
}

// partsAreExplained books the order in parts and checks what the fief is then.
func partsAreExplained(t *testing.T, fees feeTable, sells, full bool) {
	t.Helper()
	f, order := inParts(t, fees, sells, full)
	if !slices.ContainsFunc(f.Breaches, func(r fiefs.BreachRecord) bool { return r.Kind == fiefs.BreachFeePastReservation }) {
		t.Error("no part passed the reservation")
	}
	settled := then(t)(f.SettleFees(order, sells, fees))
	if settled.State != fiefs.StateActive || len(settled.Breaches) != len(f.Breaches) {
		t.Errorf("settled: %s with %v; want active with %v", settled.State, settled.Breaches, f.Breaches)
	}
	over := f.Budget.Used().Amount().Cmp(f.Budget.Lease().Amount().Amount()) > 0
	if over != (full && !sells) {
		t.Errorf("it uses %s of %s", f.Budget.Used(), f.Budget.Lease().Amount())
	}
	if over {
		overItsLeaseByFees(t, settled, fees)
	}
}

// inParts returns an active fief that booked its order of 10 units of TESTA in 5 parts, and
// the order's fees; full has it use the rest of its lease before the first.
func inParts(t *testing.T, fees feeTable, sells, full bool) (*fiefs.Fief, *fiefs.OrderFees) {
	t.Helper()
	f := fiefIn(t, fiefs.StateActive)
	if sells {
		// Bought at no fee, and with the reserve of its exit.
		f.Budget = must(t)(f.Budget.Reserve("b-1", buyReservation(t, 10, "100", "0"), fees))
		f.Budget, _ = mustBook(t)(f.Budget.Commit("b-1", purchase(t, 10, "1000", "0"), fees))
		f.Budget = mustRelease(t)(f.Budget.Release("b-1"))
		f = then(t)(f.ReserveSale("i-1", saleReservation(t, 10, "100", "0"), fees))
	} else {
		f = then(t)(f.Reserve("i-1", buyReservation(t, 10, "100", "0"), fees))
	}
	if full {
		f = then(t)(f.Reserve("i-2", &fiefs.BuyReservation{Instrument: testb(t), Units: units(1), Limit: f.Budget.Available(), Fee: pln(t, "0")}, noFees()))
		equalMoney(t, "available", f.Budget.Available(), pln(t, "0"))
	}
	order := &fiefs.OrderFees{Units: units(10), Limit: pln(t, "100")}
	for range 5 {
		fee := feeOf(t, fees, units(2), pln(t, "100")).MinorUp()
		part := fiefs.Filled{ID: fillID(), Units: units(2), Price: pln(t, "100"), Fee: fee}
		f = bookPart(t, f, &part, order, sells, fees)
		order.Earlier = append(order.Earlier, part)
	}
	charged := pln(t, "0").Amount()
	for i := range order.Earlier {
		charged = charged.Add(order.Earlier[i].Fee.Amount())
	}
	equalMoney(t, "the fees paid", f.Budget.Usage().Shortfall, kernel.NewMoney(charged, order.Limit.Currency()))
	return f, order
}

// bookPart books part of the order i-1 at the price its units cost, and checks that it raises
// fee_past_reservation at most and leaves the fief active.
func bookPart(t *testing.T, f *fiefs.Fief, part *fiefs.Filled, order *fiefs.OrderFees, sells bool, fees feeTable) *fiefs.Fief {
	t.Helper()
	next, breaches := bookAt(t, f, part, order, sells, fees)
	if next.State != fiefs.StateActive || slices.ContainsFunc(breaches, func(b fiefs.Breach) bool { return b != fiefs.BreachFeePastReservation }) {
		t.Fatalf("a part of the order: %s, breaches %v; want active, past its reservation by its fee at most", next.State, breaches)
	}
	return next
}

// bookAt books part of the order i-1 and returns the fief and the breaches.
func bookAt(t *testing.T, f *fiefs.Fief, part *fiefs.Filled, order *fiefs.OrderFees, sells bool, fees fiefs.FeeSchedule) (*fiefs.Fief, []fiefs.Breach) {
	t.Helper()
	var (
		next    fiefs.Fief
		booking fiefs.Booking
		err     error
	)
	worth := part.Price.Mul(part.Units.Decimal())
	if sells {
		next, booking, err = f.Sell("i-1", &fiefs.Sale{
			ID: part.ID, Instrument: testa(t), Units: part.Units, Price: part.Price, LotsCost: worth, Proceeds: worth, Fee: part.Fee, Order: *order,
		}, fees)
	} else {
		next, booking, err = f.Commit("i-1", &fiefs.Purchase{
			ID: part.ID, Instrument: testa(t), Units: part.Units, Price: part.Price, Cost: worth, Fee: part.Fee, Order: *order,
		}, fees)
	}
	if err != nil {
		t.Fatal(err)
	}
	return &next, booking.Breaches
}

// overItsLeaseByFees checks what the active fief f, whose order i-1 is over and whose fees took it past its
// lease, may still do: buy nothing, and sell a whole holding in one order that raises no breach.
func overItsLeaseByFees(t *testing.T, f *fiefs.Fief, fees feeTable) {
	t.Helper()
	f = then(t)(f.Release("i-1"))
	equalMoney(t, "available", f.Budget.Available(), pln(t, "0"))
	if _, err := f.Reserve("i-3", buyReservation(t, 1, "0.01", "0"), noFees()); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Errorf("a buy of a grosz: %v, want ErrNotAvailable", err)
	}
	held := f.Budget.Units(testa(t))
	f = then(t)(f.ReserveSale("s-1", &fiefs.SaleReservation{Instrument: testa(t), Units: held, Limit: pln(t, "100"), Fee: pln(t, "0")}, fees))
	f = sellWhole(t, f, &fiefs.Exit{Reservation: "s-1", Instrument: testa(t), Units: held, Limit: pln(t, "100")}, fees)
	if f.State != fiefs.StateActive {
		t.Errorf("the fief is %s after its exit, want active", f.State)
	}
}

// TestTheBoundOfAFeePastItsReservation checks where fee_past_reservation ends (feeBreaches), a
// grosz on either side: the overrun is no more than the fees of the order so far that the
// schedule explains, a buy isn't priced past its limit, and what the schedule doesn't explain
// is told of as before. Beyond the bound the fief is suspended.
func TestTheBoundOfAFeePastItsReservation(t *testing.T) {
	t.Parallel()
	const byFee, past, schedule = fiefs.BreachFeePastReservation, fiefs.BreachPastReservation, fiefs.BreachPastFeeSchedule
	for name, tt := range map[string]struct {
		sells bool
		// holds is the fee the reservation holds.
		holds string
		// told are the fees of the two parts before, as the order's record has them; each took
		// 10 PLN.
		told      [2]string
		cost, fee string
		want      []fiefs.Breach
	}{
		"a buy's overrun of all the fees":               {false, "0", [2]string{"10", "10"}, "100", "10", []fiefs.Breach{byFee}},
		"a buy's, a grosz more than the fees explain":   {false, "0", [2]string{"10", "9.99"}, "100", "10", []fiefs.Breach{past}},
		"a buy's, priced a grosz past its limit":        {false, "5", [2]string{"10", "10"}, "100.01", "10", []fiefs.Breach{past}},
		"a buy's fee, a grosz more than the schedule's": {false, "0", [2]string{"10", "10"}, "100", "10.01", []fiefs.Breach{schedule, byFee}},
		"a sale's fee": {true, "0", [2]string{"10", "10"}, "100", "10", []fiefs.Breach{byFee}},
		"a sale's fee, a grosz more than the schedule's": {true, "0", [2]string{"10", "10"}, "100", "10.01", []fiefs.Breach{schedule, byFee}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, order := twoOfThree(t, tt.sells, tt.holds, tt.told)
			last := fiefs.Filled{ID: fillID(), Units: units(1), Price: pln(t, tt.cost), Fee: pln(t, tt.fee)}
			next, breaches := bookAt(t, f, &last, order, tt.sells, minFee())
			if !slices.Equal(breaches, tt.want) {
				t.Fatalf("breaches = %v; want %v", breaches, tt.want)
			}
			want := fiefs.StateSuspended
			if slices.Equal(tt.want, []fiefs.Breach{byFee}) {
				want = fiefs.StateActive
			}
			if next.State != want {
				t.Errorf("the fief is %s, want %s", next.State, want)
			}
		})
	}
}

// twoOfThree returns a fief that booked two parts of its order of 3 units, for a fee of 10 PLN
// each, with holds PLN reserved for the order's fee, and the order, whose record has told as
// their fees.
func twoOfThree(t *testing.T, sells bool, holds string, told [2]string) (*fiefs.Fief, *fiefs.OrderFees) {
	t.Helper()
	f := fiefIn(t, fiefs.StateActive)
	if sells {
		f.Budget = buy(t, &f.Budget, 3, "300", "0")
		f = then(t)(f.ReserveSale("i-1", saleReservation(t, 3, "100", holds), noFees()))
	} else {
		f = then(t)(f.Reserve("i-1", buyReservation(t, 3, "100", holds), noFees()))
	}
	order := &fiefs.OrderFees{Units: units(3), Limit: pln(t, "100")}
	for _, fee := range told {
		part := fiefs.Filled{ID: fillID(), Units: units(1), Price: pln(t, "100"), Fee: pln(t, "10")}
		f = bookPart(t, f, &part, order, sells, minFee())
		part.Fee = pln(t, fee)
		order.Earlier = append(order.Earlier, part)
	}
	return f, order
}

// byOwner is a schedule that the owner set.
type byOwner struct{ fiefs.FeeSchedule }

func (byOwner) SetByOwner() bool { return true }

// TestAFeePastTheOwnersRuleSuspendsNothing books the last part of an order, of 3 units at 100 PLN
// whose parts before took 10 PLN each, by a rule the owner set, with the usage at the lease: what the
// rule doesn't explain is told of and suspends nothing, however large, nor does what it can't be
// asked about (D-291). What isn't a fee's does, as everywhere.
func TestAFeePastTheOwnersRuleSuspendsNothing(t *testing.T) {
	t.Parallel()
	const byFee, past, rule = fiefs.BreachFeePastReservation, fiefs.BreachPastReservation, fiefs.BreachPastFeeRule
	explained := [2]string{"10", "10"}
	for name, tt := range map[string]struct {
		sells     bool
		cost, fee string
		fees      fiefs.FeeSchedule
		want      []fiefs.Breach
		suspended bool
	}{
		"as the rule says":                 {false, "100", "10", minFee(), []fiefs.Breach{byFee}, false},
		"a grosz more":                     {false, "100", "10.01", minFee(), []fiefs.Breach{rule, byFee}, false},
		"a grosz more, a sale's":           {true, "100", "10.01", minFee(), []fiefs.Breach{rule, byFee}, false},
		"many times more":                  {false, "100", "90", minFee(), []fiefs.Breach{rule, byFee}, false},
		"more, and priced past the limit":  {false, "100.01", "11", minFee(), []fiefs.Breach{rule, past}, true},
		"the rule can't be read":           {false, "100", "10", failingFees{}, []fiefs.Breach{rule}, false},
		"it can't be read, past the limit": {false, "120", "10", failingFees{}, []fiefs.Breach{rule, past}, true},
		"it can't be read, a sale's":       {true, "100", "10", failingFees{}, []fiefs.Breach{rule}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, order := twoOfThree(t, tt.sells, "0", explained)
			last := fiefs.Filled{ID: fillID(), Units: units(1), Price: pln(t, tt.cost), Fee: pln(t, tt.fee)}
			f = then(t)(f.Reserve("full", &fiefs.BuyReservation{Instrument: testb(t), Units: units(1), Limit: f.Budget.Available(), Fee: pln(t, "0")}, noFees()))
			next, breaches := bookAt(t, f, &last, order, tt.sells, byOwner{tt.fees})
			breaches = slices.DeleteFunc(breaches, func(b fiefs.Breach) bool { return b == fiefs.BreachPastLease && tt.suspended })
			if !slices.Equal(breaches, tt.want) {
				t.Errorf("breaches = %v; want %v", breaches, tt.want)
			}
			if want := map[bool]fiefs.State{false: fiefs.StateActive, true: fiefs.StateSuspended}[tt.suspended]; next.State != want {
				t.Errorf("the fief is %s, want %s", next.State, want)
			}
		})
	}
}

// TestLaterPartsAfterAFeePastTheOwnersRule books an order in three parts of which the first was
// charged far past the owner's rule, so that nothing of its reservation is left for the others: none
// of them suspends the fief, with the rule read or not, and each says what it is past (D-291).
func TestLaterPartsAfterAFeePastTheOwnersRule(t *testing.T) {
	t.Parallel()
	for name, later := range map[string]fiefs.FeeSchedule{"read": minFee(), "not read": failingFees{}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := then(t)(fiefIn(t, fiefs.StateActive).Reserve("i-1", buyReservation(t, 3, "100", "10"), minFee()))
			order := &fiefs.OrderFees{Units: units(3), Limit: pln(t, "100")}
			fees := fiefs.FeeSchedule(minFee())
			for _, fee := range []string{"250", "10", "10"} {
				part := fiefs.Filled{ID: fillID(), Units: units(1), Price: pln(t, "100"), Fee: pln(t, fee)}
				next, breaches := bookAt(t, f, &part, order, false, byOwner{fees})
				if next.State != fiefs.StateActive || !slices.Contains(breaches, fiefs.BreachPastFeeRule) {
					t.Fatalf("a part with a fee of %s: %s with %v; want active, past the rule", fee, next.State, breaches)
				}
				order.Earlier = append(order.Earlier, part)
				f, fees = next, later
			}
		})
	}
}

// TestSettlingByTheOwnersRule settles an order whose rest was cancelled and whose first part was
// charged as the whole: the fee past the owner's rule is told of once, and the fief stays active.
func TestSettlingByTheOwnersRule(t *testing.T) {
	t.Parallel()
	order := &fiefs.OrderFees{Units: units(10), Limit: pln(t, "100"), Earlier: []fiefs.Filled{{ID: "e-1", Units: units(4), Price: pln(t, "100"), Fee: pln(t, "10")}}}
	f := fiefIn(t, fiefs.StateActive)
	want := []fiefs.BreachRecord{{Kind: fiefs.BreachPastFeeRule, Fill: "e-1"}}
	for range 2 {
		f = then(t)(f.SettleFees(order, false, byOwner{percentFee()}))
		if f.State != fiefs.StateActive || !slices.Equal(f.Breaches, want) {
			t.Fatalf("settled: %s with %v; want active with %v", f.State, f.Breaches, want)
		}
	}
	if f = then(t)(fiefIn(t, fiefs.StateActive).SettleFees(order, false, byOwner{failingFees{}})); len(f.Breaches) != 0 {
		t.Errorf("settled while the rule can't be read: %v, want nothing told", f.Breaches)
	}
}
