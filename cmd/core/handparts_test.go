package main

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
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

// TestPartsImportedBeforeTheMarking checks that parts are held for an intent that waits, and that
// the owner is shown every part before the marking makes them its fill.
func TestPartsImportedBeforeTheMarking(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 3, 6, "600")
	if got := f.match(t); len(got.Fills) > 0 || len(got.Held) != 2 {
		t.Errorf("before the marking matched %+v, want both parts held", got)
	}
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

// partBooked has a part of buy-1's ten units booked, which the import then loses.
func partBooked(t *testing.T, units int64) *handFixture {
	t.Helper()
	f := inParts(t)
	f.buys(t, 3, 7, []int64{units})
	f.match(t)
	f.answer(t, first(t), true)
	f.gone(t, "7")
	return f
}

// asks checks what the owner is asked: of each transaction why it is held, by their names.
func (f *handFixture) asks(t *testing.T, want map[string]execution.HeldWhy) {
	t.Helper()
	got, names := map[string]execution.HeldWhy{}, map[fiefs.FillID]string{}
	for n := range 30 {
		names[trade(t, strconv.Itoa(20+n))] = strconv.Itoa(20 + n)
	}
	for _, h := range f.match(t).Held {
		got[names[h.Trade]] = h.Why
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the owner is asked (-want +got):\n%s", diff)
	}
}

// TestLostPartBesideTheRest has the import bring back a booked part of six units under another
// name together with the other four: each is asked about as the lost one, since either may have
// units of it, and true answers book ten units, in either order.
func TestLostPartBesideTheRest(t *testing.T) {
	t.Parallel()
	for name, restFirst := range map[string]bool{"the lost one first": false, "the rest first": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := partBooked(t, 6)
			f.buys(t, 3, 20, []int64{4, 6})
			f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldLost, "21": execution.HeldLost})
			if restFirst {
				_, err := f.hand.Answer(t.Context(), pair(t, "20"), execution.HeldLost, false, ownerSessionID)
				noErr(t, "answering", err)
				f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldPart, "21": execution.HeldLost})
				f.answer(t, pair(t, "20"), true)
				f.fills(t, "2 2 10")
			}
			f.answer(t, pair(t, "21"), true)
			f.fills(t, "2 2 10")
			f.asks(t, map[string]execution.HeldWhy{})
			f.state(t, "fief-1", fiefs.StateActive)
		})
	}
}

// TestNoToALostPartIsNoNoToTheRest has the owner say that a transaction isn't the lost part: it is
// asked about, or taken, as what is left of the order, and the same no again changes nothing.
func TestNoToALostPartIsNoNoToTheRest(t *testing.T) {
	t.Parallel()
	f := partBooked(t, 6)
	f.buys(t, 3, 20, []int64{3})
	f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldLost})
	for range 2 {
		_, err := f.hand.Answer(t.Context(), pair(t, "20"), execution.HeldLost, false, ownerSessionID)
		noErr(t, "answering", err)
		f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldPart})
	}
	if _, err := f.hand.Answer(t.Context(), pair(t, "20"), execution.HeldLost, true, ownerSessionID); !errors.Is(err, executionapp.ErrNotHeld) {
		t.Errorf("a yes to the question before: %v, want ErrNotHeld", err)
	}
	f.answer(t, pair(t, "20"), true)
	f.fills(t, "2 2 9")
	f.answersLostAndLeft(t)
}

// answersLostAndLeft checks that nothing is asked and that one unit is left of the order, which a
// transaction fills once the owner said that it isn't of the lost part either.
func (f *handFixture) answersLostAndLeft(t *testing.T) {
	t.Helper()
	f.asks(t, map[string]execution.HeldWhy{})
	if n := f.reservations(t); n != 1 {
		t.Errorf("%d reservations are left, want that of the last unit", n)
	}
	f.buys(t, 3, 30, []int64{1})
	f.asks(t, map[string]execution.HeldWhy{"30": execution.HeldLost})
	_, err := f.hand.Answer(t.Context(), pair(t, "30"), execution.HeldLost, false, ownerSessionID)
	noErr(t, "answering", err)
	f.fills(t, "3 3 10")
}

// TestPartsMergedIntoOne has the import replace a booked part of four units by one transaction of
// all ten: a yes books the other six, for what is left of its cost and fee, and a no nothing. It
// fills no other order meanwhile.
func TestPartsMergedIntoOne(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		is bool
		// fee is that of one part, as the schedule has it, or of two.
		fee string
	}{"yes": {true, "2"}, "no": {false, "1"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := partBooked(t, 4)
			f.submit(t, "fief-1", "buy-2", execution.SideBuy, 10)
			f.mark(t, "buy-2")
			tx, err := ledger.NewBuy(imported(t, "20", 3), f.in, quantity(10), zloty(t, "996"), zloty(t, tt.fee))
			noErr(t, "the purchase", err)
			f.imported(t, tx)
			f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldMerged})
			f.want(t, "buy-2", "routed")
			got := f.answer(t, pair(t, "20"), tt.is)
			f.state(t, "fief-1", fiefs.StateActive)
			if !tt.is {
				f.want(t, "buy-1", "routed partially_filled 4 at 99 fee 1")
				f.want(t, "buy-2", "routed committed 10 at 99.6 fee 1")
				return
			}
			wantMatched(t, got, &executionapp.Matched{})
			f.want(t, "buy-1", "routed committed 4 at 99 fee 1, 6 at 100 fee 1")
			f.want(t, "buy-2", "routed")
			f.told(t, "by_hand.import_changed", 1)
			f.gone(t, "20")
			f.buys(t, 3, 21, []int64{10})
			f.asks(t, map[string]execution.HeldWhy{"21": execution.HeldLost})
		})
	}
}

// TestPartMergedWithMoreOfTheRest has the import replace a booked part of four units by one
// transaction of more, but not of all ten: it is asked about as both, a yes books only what it has
// besides the part, and a no says nothing of whether it is another part. While nothing is lost,
// the same transaction is no such question.
func TestPartMergedWithMoreOfTheRest(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		units int64
		is    bool
		want  string
		asks  map[string]execution.HeldWhy
	}{
		"seven units, yes":       {7, true, "routed partially_filled 4 at 99 fee 1, 3 at 99 fee 1", map[string]execution.HeldWhy{}},
		"seven units, no":        {7, false, "routed partially_filled 4 at 99 fee 1", map[string]execution.HeldWhy{"20": execution.HeldMoreUnits}},
		"units of the rest, yes": {6, true, "routed partially_filled 4 at 99 fee 1, 2 at 99 fee 1", map[string]execution.HeldWhy{}},
		"units of the rest, no":  {6, false, "routed committed 4 at 99 fee 1, 6 at 99 fee 1", map[string]execution.HeldWhy{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := partBooked(t, 4)
			tx, err := ledger.NewBuy(imported(t, "20", 3), f.in, quantity(tt.units), zloty(t, strconv.FormatInt(99*tt.units, 10)), zloty(t, map[bool]string{true: "2", false: "1"}[tt.is]))
			noErr(t, "the purchase", err)
			f.imported(t, tx)
			f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldMerged})
			f.want(t, "buy-1", "routed partially_filled 4 at 99 fee 1")
			for range 2 {
				_, err := f.hand.Answer(t.Context(), pair(t, "20"), execution.HeldMerged, tt.is, ownerSessionID)
				noErr(t, "answering", err)
				f.asks(t, tt.asks)
				f.want(t, "buy-1", tt.want)
			}
			f.told(t, "by_hand.import_changed", 1)
			f.state(t, "fief-1", fiefs.StateActive)
		})
	}
	t.Run("nothing lost", func(t *testing.T) {
		t.Parallel()
		f := inParts(t)
		f.buys(t, 3, 7, []int64{4})
		f.match(t)
		f.answer(t, first(t), true)
		f.buys(t, 3, 20, []int64{6})
		f.asks(t, map[string]execution.HeldWhy{})
		f.want(t, "buy-1", "routed committed 4 at 99 fee 1, 6 at 99 fee 1")
	})
}

// TestMergedWithAFeeInAnotherCurrency has the import replace a booked part of four units, with its
// fee of 1 PLN, by one transaction of six with a fee in euro. What the two others cost in fees
// can't be told: a yes is refused, in words for the owner, and books and keeps nothing. The
// owner can then cancel what is left of the order, as they are told.
func TestMergedWithAFeeInAnotherCurrency(t *testing.T) {
	t.Parallel()
	f := partBooked(t, 4)
	euro, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	tx, err := ledger.NewBuy(imported(t, "20", 3), f.in, quantity(6), zloty(t, "594"), kernel.NewMoney(kernel.NewDecimal(1, 0), euro))
	noErr(t, "the purchase", err)
	f.imported(t, tx)
	for range 2 {
		f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldMerged})
		_, err = f.hand.Answer(t.Context(), pair(t, "20"), execution.HeldMerged, true, ownerSessionID)
		if told := kernel.PublicTextOf(err); !errors.Is(err, executionapp.ErrRestUntold) || told == kernel.TextFailed {
			t.Errorf("a yes: %v, told as %q, want ErrRestUntold with a text", err, told)
		}
	}
	f.want(t, "buy-1", "routed partially_filled 4 at 99 fee 1")
	noErr(t, "cancelling the rest", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
	f.asks(t, map[string]execution.HeldWhy{})
	f.fills(t, "1 1 4")
	f.state(t, "fief-1", fiefs.StateActive)
	if n := f.reservations(t); n != 0 {
		t.Errorf("%d reservations are left, want none", n)
	}
}

// TestANoIsAboutTheFillsLostByThen has the owner say that a transaction isn't the lost part, and yes
// to one that merges both. Once the import has the first two again, the same transaction is asked
// about anew, since it may be what was booked from the merged one. That is a question to the
// router too, and a yes books nothing.
func TestANoIsAboutTheFillsLostByThen(t *testing.T) {
	t.Parallel()
	f := partBooked(t, 4)
	later := func() { f.at = f.at.Add(time.Minute) }
	says := func(why execution.HeldWhy, id string, is bool) {
		t.Helper()
		later()
		_, err := f.hand.Answer(t.Context(), pair(t, id), why, is, ownerSessionID)
		noErr(t, "answering", err)
		later()
	}
	f.buys(t, 3, 20, []int64{3})
	f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldLost})
	says(execution.HeldLost, "20", false)
	f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldPart})
	f.gone(t, "20")
	merged, err := ledger.NewBuy(imported(t, "21", 3), f.in, quantity(7), zloty(t, "693"), zloty(t, "2"))
	noErr(t, "the purchase", err)
	f.imported(t, merged)
	f.asks(t, map[string]execution.HeldWhy{"21": execution.HeldMerged})
	says(execution.HeldMerged, "21", true)
	f.fills(t, "2 2 7")
	f.gone(t, "21")
	f.buys(t, 3, 7, []int64{4})
	f.buys(t, 3, 20, []int64{3})
	f.asks(t, map[string]execution.HeldWhy{"20": execution.HeldLost})
	held, err := executionpg.New(joined(f.pool)).HeldByHand(t.Context(), "buy-1")
	noErr(t, "looking for what is held", err)
	page, err := f.byHand().Waiting(t.Context(), "fief-1")
	noErr(t, "reading what waits", err)
	if !held || len(page.Held) != 1 {
		t.Errorf("held is %t, and the page has %+v, want the question on both", held, page.Held)
	}
	says(execution.HeldLost, "20", true)
	f.asks(t, map[string]execution.HeldWhy{})
	f.fills(t, "2 2 7")
}

// TestTwoPartsMergedIntoOne has the import replace two booked parts by one transaction, with the
// rest of the order and without: once the owner said yes, they aren't told that it changed.
func TestTwoPartsMergedIntoOne(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		units int64
		why   execution.HeldWhy
		fills string
	}{"with the rest": {10, execution.HeldMerged, "3 3 10"}, "without": {7, execution.HeldLost, "2 2 7"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := partBooked(t, 4)
			f.buys(t, 3, 28, []int64{3})
			f.asks(t, map[string]execution.HeldWhy{"28": execution.HeldLost})
			_, err := f.hand.Answer(t.Context(), pair(t, "28"), execution.HeldLost, false, ownerSessionID)
			noErr(t, "answering", err)
			f.answer(t, pair(t, "28"), true)
			f.gone(t, "28")
			f.buys(t, 3, 20, []int64{tt.units})
			f.asks(t, map[string]execution.HeldWhy{"20": tt.why})
			f.told(t, "by_hand.import_changed", 2)
			f.answer(t, pair(t, "20"), true)
			f.fills(t, tt.fills)
			f.asks(t, map[string]execution.HeldWhy{})
			f.told(t, "by_hand.import_changed", 2)
		})
	}
}

// TestTheRestIsToldOfAgain checks that the owner is told once more that an order isn't in the
// import in full, after a part of it was booked since they were told first.
func TestTheRestIsToldOfAgain(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	noErr(t, "the import's later day", f.laterDay(t, 9))
	f.match(t)
	f.told(t, "by_hand.missing", 1)
	f.bought(t, "7", 3, 4, "396")
	f.match(t)
	f.answer(t, first(t), true)
	f.match(t)
	if got := one[string](t, f.ledgerFixture, "SELECT string_agg(says, ' / ' ORDER BY seq) FROM execution.hand_told WHERE kind = 'by_hand.missing' AND trade_id = ''"); got != "2026-03-02, 10 left / 2026-03-02, 6 left" {
		t.Errorf("the owner was told of %q, want the order and then the rest", got)
	}
}

// TestPartsAskedAboutForAnotherFief checks that parts the owner was asked about for another fief's
// intent, as the whole and as more than its order, fill nothing before they answer.
func TestPartsAskedAboutForAnotherFief(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.open(t, "fief-2", "5000", fiefs.ModeManual)
	f.submit(t, "fief-2", "buy-2", execution.SideBuy, 4)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 3, 6, "600")
	f.match(t)
	f.told(t, "by_hand.held", 2)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if got := f.mark(t, "buy-1"); len(got.Fills) > 0 || len(got.Held) != 4 {
		t.Errorf("matched %+v, want both parts held for either fief", got)
	}
	f.answer(t, execution.HandMatch{Intent: "buy-2", Trade: trade(t, "7")}, false)
	f.fills(t, "0 0")
	f.answer(t, execution.HandMatch{Intent: "buy-2", Trade: trade(t, "8")}, false)
	f.fills(t, "2 2 10")
	f.want(t, "buy-2", "awaiting_approval")
}

// TestYesToAPart checks that a part the owner says is the order's is a partial fill, of an order
// they marked and of an intent that waited, that the rest keeps its reservation, that the owner is
// told when it doesn't come, and that it is matched as an order is.
func TestYesToAPart(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		marked bool
		why    execution.HeldWhy
	}{
		"of a marked order": {true, execution.HeldPart}, "of an intent that waits": {false, execution.HeldWaitingPart},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newHandFixture(t)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
			if tt.marked {
				f.mark(t, "buy-1")
			}
			f.partSaidYes(t, tt.why)
			f.restComes(t)
		})
	}
}

// partSaidYes imports four of the ten units of buy-1, held for the reason why, and checks that the
// owner's yes books them once and keeps the rest reserved.
func (f *handFixture) partSaidYes(t *testing.T, why execution.HeldWhy) {
	t.Helper()
	f.bought(t, "7", 3, 4, "396")
	wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), why)})
	for range 2 {
		wantMatched(t, f.answer(t, first(t), true), &executionapp.Matched{})
		f.want(t, "buy-1", "routed partially_filled 4 at 99 fee 1")
	}
	f.told(t, "intent.routed", 1)
	f.state(t, "fief-1", fiefs.StateActive)
	if n := f.reservations(t); n != 1 {
		t.Errorf("%d reservations are left, want that of the rest", n)
	}
}

// restComes checks that the owner is told once that the other six units of buy-1 are missing, and
// that two parts of a later day then fill them.
func (f *handFixture) restComes(t *testing.T) {
	t.Helper()
	noErr(t, "the import's later day", f.laterDay(t, 9))
	for range 2 {
		wantMatched(t, f.match(t), &executionapp.Matched{Missing: []executionapp.MissingTrade{{Intent: "buy-1"}}})
	}
	f.told(t, "by_hand.missing", 1)
	f.bought(t, "8", 5, 2, "200")
	f.bought(t, "9", 5, 4, "400")
	if got := f.match(t); len(got.Fills) != 2 || len(got.Held)+len(got.Missing) > 0 {
		t.Errorf("with the rest matched %+v, want its two parts", got)
	}
	f.fills(t, "3 3 10")
	f.state(t, "fief-1", fiefs.StateActive)
	if n := f.reservations(t); n != 0 {
		t.Errorf("%d reservations are left, want none", n)
	}
}

// reservations is how many reservations fief-1 has.
func (f *handFixture) reservations(t *testing.T) int {
	t.Helper()
	r := f.get(t, "fief-1")
	return len(r.Fief.Budget.Reservations())
}

// laterDay has the import say what cash there was on a day of March.
func (f *handFixture) laterDay(t *testing.T, day int) error {
	t.Helper()
	_, err := f.imports.Import(t.Context(), nil, []ledger.BalanceAssertion{ledger.CashAssertion(manualAccount, marchDay(t, day), zloty(t, "0"))})
	return err //nolint:wrapcheck // the test reads the use case's own error
}

// TestCancelOfTheRest checks that the owner can end what is left of an order filled in part, which
// keeps the part, and that a transaction imported after that is their own.
func TestCancelOfTheRest(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	f.bought(t, "7", 3, 4, "396")
	f.match(t)
	f.answer(t, first(t), true)
	if _, err := f.hand.CorrectDay(t.Context(), "buy-1", marchDay(t, 1), ownerSessionID); !errors.Is(err, executionapp.ErrMatched) {
		t.Errorf("correcting its day: %v, want ErrMatched", err)
	}
	noErr(t, "cancelling the rest", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
	f.want(t, "buy-1", "routed committed 4 at 99 fee 1")
	if n := f.reservations(t); n != 0 {
		t.Errorf("%d reservations are left, want none", n)
	}
	f.bought(t, "8", 3, 6, "600")
	wantMatched(t, f.match(t), &executionapp.Matched{})
	f.fills(t, "1 1 4")
}

// TestPartsOfAnIntentThatEnded checks that the owner can say yes to each part they were asked
// about before a suspension ended the intent, and that all are booked.
func TestPartsOfAnIntentThatEnded(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.bought(t, "7", 3, 4, "396")
	f.bought(t, "8", 4, 6, "600")
	f.match(t)
	f.told(t, "by_hand.held", 2)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	f.want(t, "buy-1", "released")
	wantMatched(t, f.answer(t, first(t), true), &executionapp.Matched{Held: f.holds(pair(t, "8"), execution.HeldWaiting)})
	f.want(t, "buy-1", "released committed 4 at 99 fee 1")
	f.bought(t, "9", 4, 6, "600")
	wantMatched(t, f.answer(t, pair(t, "8"), true), &executionapp.Matched{})
	f.fills(t, "2 2 10")
	f.told(t, "by_hand.the_order_late", 2)
	wantMatched(t, f.match(t), &executionapp.Matched{})
}

// TestYesToWhatIsNoFillOfTheOrder checks that a transaction of more units is booked, which
// suspends the fief, and that one in another currency is kept for the owner.
func TestYesToWhatIsNoFillOfTheOrder(t *testing.T) {
	t.Parallel()
	t.Run("more units", func(t *testing.T) {
		t.Parallel()
		f := inParts(t)
		f.bought(t, "7", 3, 11, "1100")
		wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldMoreUnits)})
		f.state(t, "fief-1", fiefs.StateActive)
		f.answer(t, first(t), true)
		f.want(t, "buy-1", "routed committed 11 at 100 fee 1")
		f.state(t, "fief-1", fiefs.StateSuspended)
	})
	t.Run("another currency", func(t *testing.T) {
		t.Parallel()
		f := inParts(t)
		eur, err := kernel.ParseCurrency("EUR")
		noErr(t, "the currency", err)
		euro := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), eur) }
		tx, err := ledger.NewBuy(imported(t, "7", 3), f.in, quantity(10), euro(230), euro(1))
		noErr(t, "the purchase", err)
		f.imported(t, tx)
		wantMatched(t, f.match(t), &executionapp.Matched{Held: f.holds(first(t), execution.HeldOtherCurrency)})
		f.answer(t, first(t), true)
		f.want(t, "buy-1", "routed")
		f.fills(t, "1 0")
		f.state(t, "fief-1", fiefs.StateSuspended)
		_, err = f.ledger.NotTheFiefs(t.Context(), "fief-1", f.keptFor(t, "fief-1"), ownerSessionID)
		noErr(t, "answering", err)
		noErr(t, "cancelling", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
		f.want(t, "buy-1", "released cancelled")
	})
}
