package main

import (
	"errors"
	"strconv"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Orders placed by hand that the institution filled in parts (D-291).

// pair is buy-1 and the transaction id.
func pair(t *testing.T, id string) execution.HandMatch {
	t.Helper()
	return execution.HandMatch{Intent: "buy-1", Trade: trade(t, id)}
}

// inParts has buy-1, an order of ten units, marked as placed.
func inParts(t *testing.T) *handFixture {
	t.Helper()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.mark(t, "buy-1")
	return f
}

// fills is how many matches are stored and how many fills are booked, with their units.
func (f *handFixture) fills(t *testing.T, want string) {
	t.Helper()
	got := one[string](t, f.ledgerFixture, `
		SELECT concat_ws(' ', (SELECT count(*) FROM execution.hand_fill), (SELECT count(*) FROM execution.fill), (SELECT trim_scale(sum(units)) FROM execution.fill))`)
	if got != want {
		t.Errorf("matches, fills and their units are %s, want %s", got, want)
	}
}

// TestOrderByHandInParts checks that a part alone books nothing, and that once the import has the
// rest of the day the order is filled with both, each at its own price and fee.
func TestOrderByHandInParts(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	f.bought(t, "7", 3, 4, "396")
	wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldPart)})
	f.want(t, "buy-1", "routed")
	f.bought(t, "8", 3, 6, "600")
	shown, err := f.hand.Match(t.Context(), manualAccount)
	noErr(t, "matching", err)
	if len(shown.Fills) != 2 || len(shown.Held) > 0 {
		t.Errorf("matched %+v, want two fills", shown)
	}
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.fills(t, "2 2 10")
	if where := one[string](t, f.ledgerFixture, "SELECT state FROM execution.broker_order"); where != "committed" {
		t.Errorf("the order is %s, want it committed", where)
	}
	r := f.get(t, "fief-1")
	if r.Fief.State != fiefs.StateActive || len(r.Fief.Breaches) > 0 || len(r.Lots) != 2 || len(r.Fief.Budget.Reservations()) > 0 {
		t.Errorf("the fief is %s with the breaches %v, the lots %v and %d reservations, want it active with two lots", r.Fief.State, r.Fief.Breaches, r.Lots, len(r.Fief.Budget.Reservations()))
	}
	if err := f.hand.Cancel(t.Context(), "buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
		t.Errorf("cancelling the filled order: %v, want ErrMatched", err)
	}
}

// TestPartsImportedBeforeTheMarking checks that the owner is shown every part first.
func TestPartsImportedBeforeTheMarking(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 3, 6, "600")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	shown, err := f.hand.Fitting(t.Context(), "buy-1", marchDay(t, 2))
	noErr(t, "looking", err)
	if len(shown.Fills) != 2 || len(shown.Held) > 0 {
		t.Errorf("what fits is %v, want both parts", shown)
	}
	f.mark(t, "buy-1")
	f.fills(t, "2 2 10")
}

// TestCrashBetweenTheParts checks that the next run books the parts that one before matched and
// didn't book, also when the import has lost them by then, and that the order can't be cancelled
// in between.
func TestCrashBetweenTheParts(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 3, 6, "600")
	f.outbox.fails = "order.filled"
	if _, err := f.hand.Match(t.Context(), manualAccount); !errors.Is(err, errOutboxDown) {
		t.Fatalf("with the second part failing: %v, want errOutboxDown", err)
	}
	if got := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.fill"); got != 1 {
		t.Fatalf("%d fills are booked, want the first alone", got)
	}
	if err := f.hand.Cancel(t.Context(), "buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
		t.Errorf("cancelling it meanwhile: %v, want ErrMatched", err)
	}
	f.gone(t, "7")
	f.gone(t, "8")
	f.outbox.fails = ""
	f.match(t)
	f.fills(t, "2 2 10")
	f.state(t, "fief-1", fiefs.StateActive)
}

// TestEqualPartsUnderOtherNames has the import lose both of two equal parts and bring them back
// under other names: each stands for one of them, and none is a new fill.
func TestEqualPartsUnderOtherNames(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	f.bought(t, "7", 3, 5, "495")
	f.bought(t, "8", 3, 5, "495")
	f.match(t)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 10)
	f.mark(t, "buy-2")
	f.gone(t, "7")
	f.gone(t, "8")
	f.bought(t, "9", 3, 5, "495")
	f.bought(t, "10", 3, 5, "495")
	if got := f.match(t); len(got.Held) != 2 || len(got.Changed) != 2 || len(got.Fills) > 0 {
		t.Errorf("matched %+v, want both held as lost ones", got)
	}
	f.answer(t, pair(t, "9"), true)
	if got := f.match(t); len(got.Held) != 1 || len(got.Changed) != 1 {
		t.Errorf("after one answer matched %+v, want the other held", got)
	}
	f.answer(t, pair(t, "10"), true)
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.want(t, "buy-2", "routed")
	f.fills(t, "2 2 10")
	f.gone(t, "9")
	if got := f.match(t); len(got.Changed) != 1 {
		t.Errorf("with one of them lost again matched %+v, want one changed", got)
	}
}

// TestPartThatTheFiefsBooksCantTake checks that an order whose one part is booked and whose other
// one is kept can be cancelled once the owner has answered, and keeps the part it has.
func TestPartThatTheFiefsBooksCantTake(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	eur, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	tx, err := ledger.NewBuy(imported(t, "8", 3), f.in, quantity(6), zloty(t, "600"), kernel.NewMoney(kernel.NewDecimal(1, 0), eur))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	f.bought(t, "7", 3, 4, "396")
	f.match(t)
	f.want(t, "buy-1", "routed partially_filled 4 at 99 fee 1")
	if err = f.hand.Cancel(t.Context(), "buy-1", ownerSessionID); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("cancelling over the kept part: %v, want ErrFillKept", err)
	}
	_, err = f.ledger.NotTheFiefs(t.Context(), "fief-1", f.keptFor(t, "fief-1"), ownerSessionID)
	noErr(t, "answering", err)
	noErr(t, "cancelling", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
	f.match(t)
	f.want(t, "buy-1", "routed committed 4 at 99 fee 1")
	f.fills(t, "2 1 4")
	r := f.get(t, "fief-1")
	if left := r.Fief.Budget.Reservations(); len(left) > 0 {
		t.Errorf("%d reservations are left, want none", len(left))
	}
}

// buys has the import bring purchases of the sizes at 99 PLN each, whose names begin at the
// number from, and returns the names.
func (f *handFixture) buys(t *testing.T, day, from int, sizes []int64) []string {
	t.Helper()
	out := make([]string, len(sizes))
	for i, n := range sizes {
		out[i] = strconv.Itoa(from + i)
		f.bought(t, out[i], day, n, strconv.FormatInt(99*n, 10))
	}
	return out
}

// answersLost says yes to each of the transactions ids, and checks that those not answered yet
// are held and that none is a fill.
func (f *handFixture) answersLost(t *testing.T, ids []string) {
	t.Helper()
	for i, id := range ids {
		if got := f.match(t); len(got.Held) != len(ids)-i || len(got.Fills) > 0 {
			t.Errorf("before the answer for %s matched %+v, want those left held", id, got)
		}
		f.answer(t, pair(t, id), true)
	}
	if got := f.match(t); len(got.Held)+len(got.Fills) > 0 {
		t.Errorf("after the answers matched %+v, want nothing", got)
	}
}

// TestLostFillInOtherParts checks that a fill the import lost fills no other order when the bank
// brings it back in other parts, on another day: each is asked about until its units are there.
func TestLostFillInOtherParts(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ was, back []int64 }{
		"one as two":                {[]int64{10}, []int64{4, 6}},
		"two as one":                {[]int64{4, 6}, []int64{10}},
		"two as two of other sizes": {[]int64{4, 6}, []int64{3, 7}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := inParts(t)
			was := f.buys(t, 3, 20, tt.was)
			f.match(t)
			for _, id := range []string{"buy-2", "buy-3"} {
				f.submit(t, "fief-1", id, execution.SideBuy, 10)
				f.mark(t, execution.IntentID(id))
			}
			for _, id := range was {
				f.gone(t, id)
			}
			f.answersLost(t, f.buys(t, 4, 30, tt.back))
			f.want(t, "buy-2", "routed")
			f.bought(t, "40", 4, 10, "990")
			f.match(t)
			f.want(t, "buy-2", "routed committed 10 at 99 fee 1")
		})
	}
}

// TestPartsAskedAboutForAnotherFief checks that parts one of which the owner was asked about for
// another fief's intent fill nothing before they answer.
func TestPartsAskedAboutForAnotherFief(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "5000", fiefs.ModeManual)
	f.submit(t, "fief-2", "buy-2", execution.SideBuy, 4)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 3, 6, "600")
	f.match(t)
	f.told(t, "by_hand.held", 1)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if got := f.mark(t, "buy-1"); len(got.Fills) > 0 || len(got.Held) != 3 {
		t.Errorf("matched %+v, want both parts held, and one for the other fief as well", got)
	}
	f.answer(t, execution.HandMatch{Intent: "buy-2", Trade: trade(t, "7")}, false)
	f.fills(t, "2 2 10")
	f.want(t, "buy-2", "awaiting_approval")
}
