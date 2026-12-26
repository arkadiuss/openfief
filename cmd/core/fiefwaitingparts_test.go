package main

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/views"
)

// What a fief's page says of an order placed by hand that was filled in parts.

// TestTheRestOfAnOrderWaitsOnTheFiefsPage has a part of an order booked and the import go past the
// days of the rest: the page says how many units have no transaction until they do.
func TestTheRestOfAnOrderWaitsOnTheFiefsPage(t *testing.T) {
	t.Parallel()
	f := inParts(t)
	f.bought(t, "7", 3, 4, "396")
	f.match(t)
	f.answer(t, first(t), true)
	pages := f.byHand()
	wantWaiting(t, pages, "fief-1", &views.FiefWaiting{})
	noErr(t, "the import's later day", f.laterDay(t, 9))
	f.match(t)
	missing := func(units int64) *views.FiefWaiting {
		return &views.FiefWaiting{Missing: []views.FiefMissingTransaction{{Order: "buy-1", Placed: marchDay(t, 2), Left: quantity(units)}}}
	}
	wantWaiting(t, pages, "fief-1", missing(6))
	f.bought(t, "8", 5, 5, "495")
	f.match(t)
	f.answer(t, execution.HandMatch{Intent: "buy-1", Trade: trade(t, "8")}, true)
	wantWaiting(t, pages, "fief-1", missing(1))
	f.bought(t, "9", 5, 1, "99")
	f.match(t)
	wantWaiting(t, pages, "fief-1", &views.FiefWaiting{})
}

// TestANoToALostPartWaitsAsAPart has the owner say that a transaction isn't the part the import
// lost: whether it is another part of the order is a new question, and the page has it.
func TestANoToALostPartWaitsAsAPart(t *testing.T) {
	t.Parallel()
	f := partBooked(t, 6)
	f.buys(t, 3, 20, []int64{3})
	f.match(t)
	for _, want := range []execution.HeldWhy{execution.HeldLost, execution.HeldPart, ""} {
		got, err := f.byHand().Waiting(t.Context(), "fief-1")
		noErr(t, "reading what waits", err)
		if want == "" {
			if len(got.Held) > 0 {
				t.Errorf("held after both answers: %+v", got.Held)
			}
			break
		}
		if len(got.Held) != 1 || got.Held[0].Reason != string(want) {
			t.Errorf("held %+v, want one as %q", got.Held, want)
		}
		f.answer(t, pair(t, "20"), false)
	}
}

// TestPartsMergedAreAsTheyWereBooked has the owner say that one transaction is a booked part and the
// rest of its order: the import says of them what is booked, so the page has nothing of it.
func TestPartsMergedAreAsTheyWereBooked(t *testing.T) {
	t.Parallel()
	f := partBooked(t, 4)
	f.buys(t, 3, 20, []int64{10})
	f.match(t)
	f.answer(t, pair(t, "20"), true)
	f.fills(t, "2 2 10")
	wantWaiting(t, f.byHand(), "fief-1", &views.FiefWaiting{})
}
