package execution_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// flatFee is a synthetic fee schedule, no broker's: 1 PLN an execution.
type flatFee struct{}

// Fee returns 1 PLN.
func (flatFee) Fee(_ kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	return kernel.NewMoney(kernel.NewDecimal(1, 0), price.Currency()), nil
}

// fiefWith returns an active fief of a 5,000 PLN lease, f-1, approved in
// mode.
func fiefWith(t *testing.T, mode fiefs.Mode) *fiefs.Fief {
	t.Helper()
	l, err := fiefs.NewLease(pln(t, "5000"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := fiefs.Propose("f-1", l)
	if err != nil {
		t.Fatal(err)
	}
	if f, err = f.Approve(&fiefs.Terms{Approval: "passkey-0", Mode: mode, DrawdownLimit: kernel.NewDecimal(50, 0)}); err != nil {
		t.Fatal(err)
	}
	if f, err = f.Activate(); err != nil {
		t.Fatal(err)
	}
	return &f
}

// TestManualIntentIsBookedFromAFillHandedIn drives a buy of a fief in manual
// mode, with no trading connection (D-235, D-249): it reserves, awaits the
// owner, who places its order by hand, and the order, handed in, starts
// working, its fill booked against the reservation as a routed order's is.
// Nothing here matches an import to the intent (P-70).
func TestManualIntentIsBookedFromAFillHandedIn(t *testing.T) {
	t.Parallel()
	reserved, i := placedByHand(t)
	o, err := i.HandIn(&execution.Order{BrokerID: "import-7", Quantity: i.Quantity, Limit: i.Limit})
	if err != nil || o.State != execution.OrderWorking {
		t.Fatalf("HandIn = %s, %v", o.State, err)
	}
	booked := bookHandedIn(t, reserved, &o)
	if got := booked.Budget.Units(instrument(t)); !got.Equal(units(10)) || !booked.Budget.Usage().Cost.Equal(pln(t, "990")) {
		t.Errorf("after the fill: %s units at a cost of %s", got, booked.Budget.Usage().Cost)
	}
}

// bookHandedIn books a fill of all 10 units of the order o, handed in, at
// 99 PLN with a 1 PLN fee, to the order and to the fief f against
// reservation res-1, commits the order and releases the reservation.
func bookHandedIn(t *testing.T, f *fiefs.Fief, o *execution.Order) *fiefs.Fief {
	t.Helper()
	fill := &execution.Fill{ID: fillID(), Quantity: units(10), Price: pln(t, "99"), Fee: pln(t, "1")}
	filled, fb, err := o.Fill(fill)
	if err != nil || len(fb.Breaches) != 0 || filled.State != execution.OrderFilled {
		t.Fatalf("Fill = %s, %+v, %v", filled.State, fb, err)
	}
	p := &fiefs.Purchase{ID: fill.ID, Instrument: instrument(t), Units: fill.Quantity, Price: fill.Price, Cost: fill.Cost(), Fee: fill.Fee}
	booked, booking, err := f.Commit("res-1", p, flatFee{})
	if err != nil || booking.Breached() {
		t.Fatalf("Commit = %+v, %v", booking, err)
	}
	if _, err = filled.Commit(); err != nil {
		t.Fatal(err)
	}
	if booked, _, err = booked.Release("res-1"); err != nil {
		t.Fatal(err)
	}
	return &booked
}

// placedByHand returns a manual fief with a buy of the request's reserved,
// and its intent, which the owner placed by hand: routed.
func placedByHand(t *testing.T) (*fiefs.Fief, *execution.Intent) {
	t.Helper()
	r := request(t)
	r.Mode = fiefs.ModeManual
	i, err := execution.Submit(r)
	if err != nil {
		t.Fatal(err)
	}
	buy, err := i.ToReserve(pln(t, "1"))
	if err != nil {
		t.Fatal(err)
	}
	reserved, err := fiefWith(t, fiefs.ModeManual).Reserve("res-1", &buy, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	d := reservedDecision(t)
	for _, step := range []func(*execution.Intent) (execution.Intent, error){
		func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&d) },
		(*execution.Intent).AwaitApproval,
		(*execution.Intent).PlaceByHand,
	} {
		if i, err = step(&i); err != nil {
			t.Fatal(err)
		}
	}
	if i.State != execution.StateRouted {
		t.Fatalf("placed by hand: %s; want routed", i.State)
	}
	return &reserved, &i
}

// TestDraftOnlySubmitsNothing checks that a fief in draft_only mode submits
// no intent and reserves nothing (D-235, D-249).
func TestDraftOnlySubmitsNothing(t *testing.T) {
	t.Parallel()
	r := request(t)
	r.Mode = fiefs.ModeDraftOnly
	if _, err := execution.Submit(r); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("Submit: err = %v; want fiefs.ErrDraftOnly", err)
	}
	buy := fiefs.BuyReservation{Instrument: r.Instrument, Units: r.Quantity, Limit: r.Limit, Fee: pln(t, "1")}
	if _, err := fiefWith(t, fiefs.ModeDraftOnly).Reserve("res-1", &buy, flatFee{}); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("Reserve: err = %v; want ErrDraftOnly", err)
	}
}

// holding returns a fief, in mode, suspended by a kill, holding 10 units of
// TESTA bought at 100 PLN each before its mode was set.
func holding(t *testing.T, mode fiefs.Mode) *fiefs.Fief {
	t.Helper()
	f := fiefWith(t, fiefs.ModeApproveEach)
	steps := []func(fiefs.Fief) (fiefs.Fief, error){
		func(f fiefs.Fief) (fiefs.Fief, error) {
			return f.Reserve("b-1", &fiefs.BuyReservation{Instrument: instrument(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "1")}, flatFee{})
		},
		func(f fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.Commit("b-1", &fiefs.Purchase{ID: fillID(), Instrument: instrument(t), Units: units(10), Price: pln(t, "100"), Cost: pln(t, "1000"), Fee: pln(t, "1")}, flatFee{})
			return next, wrap("committing", err)
		},
		func(f fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.Release("b-1")
			return next, wrap("releasing", err)
		},
		func(f fiefs.Fief) (fiefs.Fief, error) { return f.ChangeMode(mode, "passkey-1") },
		func(f fiefs.Fief) (fiefs.Fief, error) { return f.Suspend(fiefs.SuspensionKill) },
	}
	for _, step := range steps {
		next, err := step(*f)
		if err != nil {
			t.Fatal(err)
		}
		f = &next
	}
	return f
}

// TestSellAll checks the sale intents of the owner's sell-all (D-245): one
// complete exit of each holding, allowed by the owner's own confirmation,
// which is its approval: a manual fief's intents await the owner, who places
// them by hand, and any other fief's are routed. A sell-all without the
// owner's approval makes no intent.
func TestSellAll(t *testing.T) {
	t.Parallel()
	want := map[fiefs.Mode]execution.State{
		fiefs.ModeDraftOnly:   execution.StateRouted,
		fiefs.ModeManual:      execution.StateAwaitingApproval,
		fiefs.ModeApproveEach: execution.StateRouted,
		fiefs.ModeAutotrade:   execution.StateRouted,
	}
	limits := map[ledger.Instrument]kernel.Money{instrument(t): pln(t, "90")}
	for _, mode := range fiefs.Modes() {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			next, intents, err := execution.SellAll(holding(t, mode), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", Limits: limits}, flatFee{})
			if err != nil || len(intents) != 1 {
				t.Fatalf("SellAll = %v, %v", intents, err)
			}
			checkSellAllIntent(t, &intents[0], want[mode])
			if _, ok := next.Budget.Reservation("sa-1/PLTEST000010"); !ok || next.State != fiefs.StateSuspended {
				t.Errorf("the fief: %s, reservations %v", next.State, next.Budget.Reservations())
			}
		})
	}
	if _, intents, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", Limits: limits}, flatFee{}); !errors.Is(err, fiefs.ErrApprovalNeeded) || intents != nil {
		t.Errorf("a sell-all with no approval: %v, %v; want ErrApprovalNeeded and no intent", intents, err)
	}
}

// checkSellAllIntent checks a sell-all's intent: a sale of the 10 units of
// TESTA at 90 PLN, in state want, allowed by the owner's sell-all and naming
// its reservation.
func checkSellAllIntent(t *testing.T, i *execution.Intent, want execution.State) {
	t.Helper()
	if i.State != want || i.Side != execution.SideSell || !i.Quantity.Equal(units(10)) || !i.Limit.Equal(pln(t, "90")) || i.Fief != "f-1" {
		t.Errorf("intent %+v; want a sale of 10 units at 90 PLN in %s", i, want)
	}
	d := i.Decision
	if d.Outcome != execution.OutcomeAllow || len(d.Rules) != 1 || d.Rules[0] != execution.SellAllRule || d.Reservation != "sa-1/PLTEST000010" {
		t.Errorf("decision %+v; want the owner's sell-all naming its reservation", d)
	}
}

// wrap names what failed, for an error of what, or returns nil.
func wrap(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}
