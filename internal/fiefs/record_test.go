package fiefs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestRestoredBudgetBehavesAsTheRecordedOne records and restores the budget
// after every step of random sequences, and carries on with the restored one:
// it must keep the invariants, and be recorded the same.
func TestRestoredBudgetBehavesAsTheRecordedOne(t *testing.T) {
	t.Parallel()
	r := &rng{state: propertySeed}
	for c := range propertyCases {
		b := newBudget(t)
		h := &history{}
		for step := range propertySteps {
			got := randomStep(t, r, &b, r.intn(opCount), h, fmt.Sprintf("r-%d-%d", c, step))
			record := got.next.Record()
			restored, err := fiefs.RestoreBudget(&record)
			if err != nil {
				t.Fatalf("seed %d, case %d, step %d: %v", propertySeed, c, step, err)
			}
			if msg := brokenInvariant(t, &b, &got); msg != "" {
				t.Fatalf("seed %d, case %d, step %d: %s", propertySeed, c, step, msg)
			}
			if diff := cmp.Diff(record, restored.Record(), equalValues()...); diff != "" {
				t.Fatalf("seed %d, case %d, step %d (-recorded +restored):\n%s", propertySeed, c, step, diff)
			}
			b = restored
		}
	}
}

// equalValues compares the kernel's values by value.
func equalValues() []cmp.Option {
	return []cmp.Option{
		cmp.Comparer(kernel.Money.Equal), cmp.Comparer(kernel.Quantity.Equal), cmp.Comparer(kernel.Decimal.Equal),
		cmp.Comparer(func(a, b ledger.Instrument) bool { return a == b }),
		cmp.FilterPath(func(p cmp.Path) bool { return p.Last().String() == ".claimed" || p.Last().String() == ".claimedUnits" }, cmp.Ignore()),
	}
}

func TestRestoreBudgetRefusesWhatNoBudgetHas(t *testing.T) {
	t.Parallel()
	eur, err := kernel.ParseMoney("1", currency(t, "EUR"))
	if err != nil {
		t.Fatal(err)
	}
	reservation := fiefs.ReservationRecord{
		Reservation: fiefs.Reservation{ID: "r-1", Instrument: testa(t), Units: units(1), Limit: pln(t, "10"), Notional: pln(t, "10"), Exit: pln(t, "0")},
		Claimed:     pln(t, "0"),
	}
	holding := fiefs.HoldingRecord{Instrument: testa(t), Units: units(1), Exit: pln(t, "0"), Lacks: pln(t, "0")}
	var mismatch *kernel.CurrencyMismatchError
	for name, damage := range map[string]func(*fiefs.BudgetRecord){
		"no lease":              func(r *fiefs.BudgetRecord) { r.Lease = pln(t, "0") },
		"a negative cost":       func(r *fiefs.BudgetRecord) { r.Cost = pln(t, "-1") },
		"another currency":      func(r *fiefs.BudgetRecord) { r.Shortfall = eur },
		"a reservation twice":   func(r *fiefs.BudgetRecord) { r.Reservations = append(r.Reservations, reservation) },
		"a reservation unnamed": func(r *fiefs.BudgetRecord) { r.Reservations[0].ID = "" },
		"negative units":        func(r *fiefs.BudgetRecord) { r.Reservations[0].Units = units(-1) },
		"a negative notional":   func(r *fiefs.BudgetRecord) { r.Reservations[0].Notional = pln(t, "-1") },
		"a holding twice":       func(r *fiefs.BudgetRecord) { r.Holdings = append(r.Holdings, holding) },
		"a holding of none":     func(r *fiefs.BudgetRecord) { r.Holdings[0].Units = units(0) },
		"a negative reserve":    func(r *fiefs.BudgetRecord) { r.Holdings[0].Exit = pln(t, "-1") },
		"a fill twice":          func(r *fiefs.BudgetRecord) { r.Booked = []fiefs.FillID{"x", "x"} },
		"a fill unnamed":        func(r *fiefs.BudgetRecord) { r.Booked = []fiefs.FillID{""} },
	} {
		record := fiefs.BudgetRecord{
			Lease: pln(t, "5000"), Cost: pln(t, "10"), Shortfall: pln(t, "0"),
			Reservations: []fiefs.ReservationRecord{reservation}, Holdings: []fiefs.HoldingRecord{holding}, Booked: []fiefs.FillID{"x"},
		}
		if _, err := fiefs.RestoreBudget(&record); err != nil {
			t.Fatalf("%s: undamaged, the record is refused: %v", name, err)
		}
		damage(&record)
		if _, err := fiefs.RestoreBudget(&record); !errors.Is(err, fiefs.ErrInvalidRecord) && !errors.As(err, &mismatch) {
			t.Errorf("%s: %v, want it refused", name, err)
		}
	}
}
