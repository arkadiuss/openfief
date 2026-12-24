package main

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// wantTaken reports the fill of i's order twice, whose execution ID another order
// has: it is kept once with its event, and its fief is suspended with nothing booked.
func (f *ledgerFixture) wantTaken(t *testing.T, fief fiefs.ID, i execution.IntentID, order *execution.Order, fill *execution.Fill) {
	t.Helper()
	before, events := f.usage(t, fief), f.fillEvents(t, "fill.execution_id_taken", fill.ID)
	for n := range 2 {
		got, err := f.ledger.Fill(t.Context(), i, order, fill)
		noErr(t, "filling", err)
		if (got.Unbooked == executionapp.WhyTaken) != (n == 0) || got.Repeated != (n == 1) {
			t.Errorf("%s: report %d left %+v (repeated: %t), want it kept once as taken", fief, n, got.Outcome, got.Repeated)
		}
	}
	if after := f.usage(t, fief); after != before {
		t.Errorf("%s: usage went from %s to %s", fief, before, after)
	}
	if got := f.get(t, fief).Fief; got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("%s is %s for %q, want it suspended for the reconciler", fief, got.State, got.Suspension)
	}
	if n := f.fillEvents(t, "fill.execution_id_taken", fill.ID) - events; n != 1 {
		t.Errorf("%s: %d events say the fill is kept, want 1", fief, n)
	}
	kept := one[int](t, f, `SELECT count(*) FROM execution.unbooked_fill WHERE why = 'execution_id_taken' AND intent_id = $1 AND execution_id = $2
		AND fief_id = $3 AND broker_order_id = $4 AND units = $5::numeric`, string(i), string(fill.ID), string(fief), string(order.BrokerID), fill.Quantity.String())
	if kept != 1 {
		t.Errorf("%s: %d fills are kept for %s, want 1", fief, kept, i)
	}
}

// TestFillUnderATakenIDIsKept reports a fill under the execution ID of another
// order's, of the same fief and of another one: each is kept, and its fief suspended,
// since it may hold what its books lack (D-247).
func TestFillUnderATakenIDIsKept(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 1)
	for fief, id := range map[fiefs.ID]string{"fief-1": "buy-2", "fief-2": "buy-3"} {
		i := f.route(t, fief, id, execution.SideBuy, 1)
		f.wantTaken(t, fief, i.ID, orderOf(&i), f.fillOf(t, "exec-buy-1", 1))
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.fill WHERE execution_id = 'exec-buy-1' AND intent_id = 'buy-1'"); n != 1 {
		t.Errorf("%d fills are booked under the ID, want the first alone", n)
	}
}

// TestFillUnderATakenIDIsKeptWhateverElseIsWrong takes the ID with a report that
// couldn't be booked for another reason either.
func TestFillUnderATakenIDIsKeptWhateverElseIsWrong(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*execution.Order, *execution.Fill){
		"a rebate":                func(_ *execution.Order, x *execution.Fill) { x.Fee = zloty(t, "-1") },
		"no time":                 func(_ *execution.Order, x *execution.Fill) { x.At = time.Time{} },
		"another quantity":        func(o *execution.Order, _ *execution.Fill) { o.Quantity = quantity(7) },
		"no figures of the order": func(o *execution.Order, _ *execution.Fill) { o.Quantity = kernel.NewQuantity(kernel.NewDecimal(-1, 0)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.buy(t, "fief-1", "buy-1", 1)
			i := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
			order, fill := orderOf(&i), f.fillOf(t, "exec-buy-1", 1)
			change(order, fill)
			f.wantTaken(t, "fief-1", i.ID, order, fill)
		})
	}
}

// TestBookedFillReportedForAnotherIntentIsARepeat reports a booked fill again for its
// own broker's order, naming another intent and an unknown one: it is that fill, so
// nothing is kept and no fief suspended. Under an unknown intent and another order it
// is kept.
func TestBookedFillReportedForAnotherIntentIsARepeat(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
	for _, id := range []execution.IntentID{"buy-2", "buy-9"} {
		got, err := f.ledger.Fill(t.Context(), id, order, f.fillOf(t, "exec-first", 1))
		noErr(t, "filling", err)
		if !got.Repeated || got.Unbooked != "" {
			t.Errorf("for %s it left %+v (repeated: %t), want a repeat", id, got.Outcome, got.Repeated)
		}
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill"); n != 0 || f.get(t, "fief-1").Fief.State != fiefs.StateActive {
		t.Errorf("%d fills are kept, or the fief is suspended, want none and it active", n)
	}
	order.BrokerID = "order-unknown"
	got, err := f.ledger.Fill(t.Context(), "buy-9", order, f.fillOf(t, "exec-first", 1))
	noErr(t, "filling", err)
	if got.Unbooked != executionapp.WhyUnknownIntent {
		t.Errorf("of another order it left %+v, want it kept for its unknown intent", got.Outcome)
	}
}

// keptFills are fills of 10 units that buy-1's order of 10 made and no fief can book,
// by why. The fief has another order, buy-2, with exec-buy-2.
func keptFills(t *testing.T, f *ledgerFixture) map[executionapp.Why]*execution.Fill {
	t.Helper()
	rebate, timeless := f.fillOf(t, "exec-1", 10), f.fillOf(t, "exec-1", 10)
	rebate.Fee, timeless.At = zloty(t, "-1"), time.Time{}
	return map[executionapp.Why]*execution.Fill{
		executionapp.WhyFee: rebate, executionapp.WhyNoTime: timeless, executionapp.WhyTaken: f.fillOf(t, "exec-buy-2", 10),
	}
}

// TestNothingSettlesOverAKeptFill has the broker fill an order whole with a fill that
// can't be booked and confirm its cancel: neither the order is settled nor the fief
// approved again, or revoked and handed over, while it is kept, though another order of
// the fief is. Reported in order it is booked, and all of it goes through.
func TestNothingSettlesOverAKeptFill(t *testing.T) {
	t.Parallel()
	for _, why := range []executionapp.Why{executionapp.WhyFee, executionapp.WhyNoTime, executionapp.WhyTaken} {
		t.Run(string(why), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			other := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
			_, err := f.fill(t, other, f.fillOf(t, "exec-buy-2", 1))
			noErr(t, "filling the other order", err)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
			kept, err := f.fill(t, i, keptFills(t, f)[why])
			noErr(t, "filling", err)
			f.confirm(t, i, 10)
			if kept.Unbooked != why {
				t.Fatalf("the fill was kept as %q, want %s", kept.Unbooked, why)
			}
			f.wantNotSettled(t, i)
			_, err = f.ledger.Settle(t.Context(), other)
			noErr(t, "settling the other order", err)
			f.wantHeldBack(t)
			if why == executionapp.WhyTaken {
				return
			}
			_, err = f.fill(t, i, f.fillOf(t, "exec-1", 10))
			noErr(t, "filling in order", err)
			_, err = f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
			noErr(t, "approving again", reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", newApproval()))
		})
	}
}

// wantNotSettled checks that the order of i can't be settled, by the caller or the
// owner, and keeps its reservation.
func (f *ledgerFixture) wantNotSettled(t *testing.T, i execution.IntentID) {
	t.Helper()
	before := f.everything(t)
	if _, err := f.ledger.SettleAtBooked(t.Context(), i, ownerSessionID); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("the owner settling at what is booked: %v, want ErrFillKept", err)
	}
	if after := f.everything(t); after != before {
		t.Error("a refused settling changed something")
	}
}

// wantHeldBack checks that fief-1, whose orders are ended by hand, is neither approved
// again nor handed over while a fill of it is kept.
func (f *ledgerFixture) wantHeldBack(t *testing.T) {
	t.Helper()
	by := newApproval()
	if err := reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", by); err == nil {
		t.Error("the fief was approved again over a kept fill")
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("the fief is %s, want it suspended", got)
	}
}

// TestFillKeptAfterTheEndHoldsBackTheFief keeps a fill of an order that is settled
// already, so the fief has nothing open: it isn't approved again, nor handed over
// once revoked, until the fill is reported in order. A hand-over made before stands.
func TestFillKeptAfterTheEndHoldsBackTheFief(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := settled(t, f)
	late := f.fillOf(t, "exec-late", 1)
	late.Fee = zloty(t, "-1")
	_, err := f.fill(t, i, late)
	noErr(t, "filling", err)
	if err = reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", newApproval()); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("approving again over the kept fill: %v, want ErrFillKept", err)
	}
	_, err = f.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
	noErr(t, "revoking", err)
	if _, err = f.ledger.HandOver(t.Context(), "fief-1"); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("handing over with the kept fill: %v, want ErrFillKept", err)
	}
	_, err = f.fill(t, i, f.fillOf(t, "exec-late", 1))
	noErr(t, "filling in order", err)
	_, err = f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
	held, err := f.ledger.HandOver(t.Context(), "fief-1")
	noErr(t, "handing over", err)
	if !held.Units[f.in].Equal(quantity(1)) {
		t.Error("the unit of the late fill wasn't handed over")
	}
	late.ID = "exec-later"
	_, err = f.fill(t, i, late)
	noErr(t, "filling once it is handed over", err)
	_, err = f.ledger.HandOver(t.Context(), "fief-1")
	noErr(t, "handing over again", err)
}

// TestKeptFillStaysWhenAnotherOrderGetsItsID books a fill to another order under the
// execution ID of a kept one: that may be another fill, so the kept one still holds its
// order and its fief back.
func TestKeptFillStaysWhenAnotherOrderGetsItsID(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	i := settled(t, f)
	late := f.fillOf(t, "exec-late", 1)
	late.Fee = zloty(t, "-1")
	_, err := f.fill(t, i, late)
	noErr(t, "filling", err)
	f.route(t, "fief-2", "buy-2", execution.SideBuy, 1)
	_, err = f.fill(t, "buy-2", f.fillOf(t, "exec-late", 1))
	noErr(t, "filling the other order", err)
	if err = reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", newApproval()); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("approving again over the kept fill: %v, want ErrFillKept", err)
	}
}

// TestReportThatNamedTheWrongOrderIsDone checks that a fill kept for an order it
// can't be of holds the fief back until it is booked to the right one.
func TestReportThatNamedTheWrongOrderIsDone(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	other := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
	f.confirm(t, other, 0)
	_, err := f.ledger.Fill(t.Context(), other, order, f.fillOf(t, "exec-rest", 4))
	noErr(t, "filling for the wrong intent", err)
	// By what the broker confirms at first, buy-1 has no fill to come either.
	f.confirm(t, "buy-1", 1)
	for _, id := range []execution.IntentID{other, "buy-1"} {
		if _, err = f.ledger.Settle(t.Context(), id); !errors.Is(err, executionapp.ErrFillKept) {
			t.Errorf("settling %s over the kept fill: %v, want ErrFillKept", id, err)
		}
	}
	_, err = f.ledger.ConfirmCancel(t.Context(), "buy-1", f.confirms(2, 5))
	noErr(t, "correcting the cancel", err)
	_, err = f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-rest", 4))
	noErr(t, "filling for the right one", err)
	for _, id := range []execution.IntentID{other, "buy-1"} {
		_, err = f.ledger.Settle(t.Context(), id)
		noErr(t, "settling "+string(id), err)
	}
	noErr(t, "approving again", reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", newApproval()))
}

// TestOrderIsNotReconciledOverAKeptFill keeps a fill of an order that is committed.
func TestOrderIsNotReconciledOverAKeptFill(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 1)
	order, rebate := orderOf(&i), f.fillOf(t, "exec-2", 1)
	rebate.Fee = zloty(t, "-1")
	_, err := f.ledger.Fill(t.Context(), i.ID, order, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling", err)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling", err)
	_, err = f.ledger.Fill(t.Context(), i.ID, order, rebate)
	noErr(t, "filling again", err)
	if _, err := f.ledger.Reconcile(t.Context(), i.ID); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("reconciling: %v, want ErrFillKept", err)
	}
}
