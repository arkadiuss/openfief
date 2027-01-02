package main

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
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
	_, err = f.ledger.Revoke(t.Context(), revoking("fief-1"))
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

// TestFillThatIsNotKeptIsNotRefused holds a fief once a fill was found to be none of
// its order's, or its rows unreadable, and before it is kept: the error says that the
// ledger was busy and nothing else a caller could act on, so the fill is reported
// again and kept then.
func TestFillThatIsNotKeptIsNotRefused(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		change func(*testing.T, *ledgerFixture, *execution.Order, *execution.Fill)
		why    executionapp.Why
	}{
		"a taken execution ID": {func(_ *testing.T, _ *ledgerFixture, _ *execution.Order, x *execution.Fill) { x.ID = "exec-held" }, executionapp.WhyTaken},
		"another order": {func(_ *testing.T, _ *ledgerFixture, o *execution.Order, _ *execution.Fill) {
			o.BrokerID = "order-other"
		}, executionapp.WhyInvalidOrder},
		"unreadable rows": {func(t *testing.T, f *ledgerFixture, _ *execution.Order, _ *execution.Fill) {
			t.Helper()
			f.exec(t, damages()["the fief's totals"].do...)
		}, executionapp.WhyUnreadable},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.RuntimeParams["lock_timeout"] = "100ms" })
			order := f.openWithOrder(t)
			fill := f.fillOf(t, "exec-late", 1)
			tt.change(t, f, order, fill)
			var (
				locks int
				letGo func()
			)
			f.store.locking = func(id fiefs.ID) {
				locks++
				if locks == 2 {
					letGo = f.holdRow(t, id)
				}
			}
			_, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
			f.store.locking = nil
			letGo()
			f.wantBusyAlone(t, err)
			got, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
			noErr(t, "filling again", err)
			if got.Unbooked != tt.why {
				t.Errorf("reported again it is kept as %q, want %s", got.Unbooked, tt.why)
			}
		})
	}
}

// wantBusyAlone checks that err, of a fill of which nothing is stored, is ErrBusy and
// matches nothing that says the fill is refused.
func (f *ledgerFixture) wantBusyAlone(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, fiefsapp.ErrBusy) {
		t.Errorf("filling: %v, want ErrBusy", err)
	}
	for _, other := range []error{
		fiefsapp.ErrFillElsewhere, fiefsapp.ErrCorrupt, executionapp.ErrCorrupt, executionapp.ErrOtherAccount,
		execution.ErrInvalidOrder, execution.ErrInvalidFill, fiefs.ErrInvalidFill,
	} {
		if errors.Is(err, other) {
			t.Errorf("the error matches %q as well: %v", other, err)
		}
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill"); n != 0 {
		t.Errorf("%d fills are kept, want none", n)
	}
}

// TestFiefIsNotClosedOverAKeptFill keeps a late fill of a fief that holds and reserves
// nothing by its books: the owner can't close it until the fill is booked.
func TestFiefIsNotClosedOverAKeptFill(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := settled(t, f)
	late := f.fillOf(t, "exec-late", 10)
	late.Fee = zloty(t, "-1")
	_, err := f.fill(t, i, late)
	noErr(t, "filling", err)
	before := f.everything(t)
	if err = f.fiefs.Close(t.Context(), "fief-1", ownerSessionID); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("closing over the kept fill: %v, want ErrFillKept", err)
	}
	if after := f.everything(t); after != before {
		t.Error("a refused close changed something")
	}
	_, err = f.fill(t, i, f.fillOf(t, "exec-late", 10))
	noErr(t, "filling in order", err)
	if err = f.fiefs.Close(t.Context(), "fief-1", ownerSessionID); err == nil || errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("closing once it is booked: %v, want it refused for what the fief holds", err)
	}
}

// wrongIntents are the intents a fill of fief-1's order buy-1 is reported for by
// mistake: one of another fief, and one there is none of.
func wrongIntents() []execution.IntentID { return []execution.IntentID{"buy-2", "buy-9"} }

// TestFillKeptElsewhereHoldsItsOrderBack reports a fill of fief-1's order for a wrong
// intent, with its account and without: wherever it is kept, neither that order is
// settled nor fief-1 closed until the fill is reported in order.
func TestFillKeptElsewhereHoldsItsOrderBack(t *testing.T) {
	t.Parallel()
	for _, wrong := range wrongIntents() {
		for _, account := range []ledger.AccountID{"account-1", ""} {
			t.Run(fmt.Sprintf("%s on %q", wrong, account), func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
				f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
				i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 10)
				order := orderOf(&i)
				_, err := f.ledger.Accept(t.Context(), i.ID, order)
				noErr(t, "accepting", err)
				f.place(t, "fief-2", "buy-2", execution.SideBuy, 1)
				named := *order
				named.Account = account
				_, err = f.ledger.Fill(t.Context(), wrong, &named, f.fillOf(t, "exec-1", 10))
				noErr(t, "filling for the wrong intent", err)
				f.confirm(t, i.ID, 10)
				f.wantNotSettled(t, i.ID)
				_, err = f.ledger.Fill(t.Context(), i.ID, order, f.fillOf(t, "exec-1", 10))
				noErr(t, "filling for the right one", err)
				_, err = f.ledger.Settle(t.Context(), i.ID)
				noErr(t, "settling", err)
			})
		}
	}
}

// TestFillKeptElsewhereHoldsItsFiefBack is TestFillKeptElsewhereHoldsItsOrderBack for
// an order that is settled already: fief-1 is neither closed nor revoked and handed
// over. Another account's order of the same ID holds nothing back.
func TestFillKeptElsewhereHoldsItsFiefBack(t *testing.T) {
	t.Parallel()
	for _, wrong := range wrongIntents() {
		t.Run(string(wrong), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
			i := settled(t, f)
			f.place(t, "fief-2", "buy-2", execution.SideBuy, 1)
			placed, err := executionpg.New(joined(f.pool)).Intent(t.Context(), i)
			noErr(t, "reading the intent", err)
			order := orderOf(&placed.Intent)
			elsewhere := *order
			elsewhere.Account = "account-2"
			_, err = f.ledger.Fill(t.Context(), wrong, &elsewhere, f.fillOf(t, "exec-other", 10))
			noErr(t, "filling on another account", err)
			_, err = f.ledger.Revoke(t.Context(), revoking("fief-1"))
			noErr(t, "revoking", err)
			_, err = f.ledger.Fill(t.Context(), wrong, order, f.fillOf(t, "exec-1", 10))
			noErr(t, "filling for the wrong intent", err)
			if _, err = f.ledger.HandOver(t.Context(), "fief-1"); !errors.Is(err, executionapp.ErrFillKept) {
				t.Errorf("handing over: %v, want ErrFillKept", err)
			}
			_, err = f.ledger.Fill(t.Context(), i, order, f.fillOf(t, "exec-1", 10))
			noErr(t, "filling for the right one", err)
			_, err = f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
			_, err = f.ledger.HandOver(t.Context(), "fief-1")
			noErr(t, "handing over once it is booked", err)
		})
	}
}

// TestFillKeptWithoutAnAccountIsDone reports a fill with no account, for the wrong
// intent of its fief: once it is booked to the order it named, on whatever account
// that is, it holds nothing back (D-247).
func TestFillKeptWithoutAnAccountIsDone(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	other := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
	named := *order
	named.Account = ""
	_, err := f.ledger.Fill(t.Context(), other, &named, f.fillOf(t, "exec-rest", 4))
	noErr(t, "filling for the wrong intent", err)
	f.confirm(t, other, 0)
	if _, err = f.ledger.Settle(t.Context(), other); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("settling over the kept fill: %v, want ErrFillKept", err)
	}
	_, err = f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-rest", 4))
	noErr(t, "filling for the right one", err)
	for _, id := range []execution.IntentID{other, "buy-1"} {
		_, err = f.ledger.Settle(t.Context(), id)
		noErr(t, "settling "+string(id), err)
	}
	noErr(t, "approving again", reapproveIn(fiefs.ModeAutotrade)(t.Context(), t, f, "fief-1", newApproval()))
}

// TestAFillReportedWithOtherFiguresIsKeptApart checks that a booked fill reported
// again with other figures changes no books (D-247): it is kept once as
// other_figures, its fief is suspended, and neither approved again nor handed over
// until the owner answered for it, which books nothing (D-294).
func TestAFillReportedWithOtherFiguresIsKeptApart(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(t *testing.T, x *execution.Fill){
		"another price":              func(t *testing.T, x *execution.Fill) { t.Helper(); x.Price = zloty(t, "99") },
		"another fee":                func(t *testing.T, x *execution.Fill) { t.Helper(); x.Fee = zloty(t, "2") },
		"a rebate, which none takes": func(t *testing.T, x *execution.Fill) { t.Helper(); x.Fee = zloty(t, "-1") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 1)
			_, err := f.fill(t, i, f.fillOf(t, "exec-1", 1))
			noErr(t, "filling", err)
			before, usage := f.booked(t), f.usage(t, "fief-1")
			changed := f.fillOf(t, "exec-1", 1)
			change(t, changed)
			f.wantKeptForOtherFigures(t, i, changed)
			if f.booked(t) != before || f.usage(t, "fief-1") != usage {
				t.Errorf("the books are %s and the usage %s, want %s and %s", f.booked(t), f.usage(t, "fief-1"), before, usage)
			}
			if r := f.get(t, "fief-1").Fief; r.State != fiefs.StateSuspended || r.Suspension != fiefs.SuspensionReconciliation {
				t.Errorf("the fief is %s, %s; want it suspended for a mismatch", r.State, r.Suspension)
			}
			if n := f.fillEvents(t, "fill.other_figures", "exec-1"); n != 1 {
				t.Errorf("%d events tell of the kept fill, want 1", n)
			}
			f.wantAnsweredOtherFigures(t, i, before)
		})
	}
}

// wantAnsweredOtherFigures checks that the kept report of exec-1 holds back fief-1
// and its order i until the owner answers, and that the answer leaves the books as
// they were before it.
func (f *ledgerFixture) wantAnsweredOtherFigures(t *testing.T, i execution.IntentID, before string) {
	t.Helper()
	kept := f.keptFor(t, "fief-1")
	if _, err := f.ledger.Settle(t.Context(), i); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("settling over the kept fill: %v, want ErrFillKept", err)
	}
	if got := f.answers(t, "fief-1", kept); got.Booked || got.Waits || f.outside(t) != "" || f.booked(t) != before {
		t.Errorf("the answer did %+v, booked outside %q", got, f.outside(t))
	}
	if left, unread := executionpg.New(joined(f.pool)).Unresolved(t.Context(), "fief-1"); unread != nil || len(left) != 0 {
		t.Errorf("after the answer the fief keeps %v, %v", left, unread)
	}
	_, err := f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
	_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeAutotrade, AnsweredFills: []fiefs.FillID{"exec-1"}})
	noErr(t, "approving again, naming the answered fill", err)
}

// wantKeptForOtherFigures reports changed to i twice and checks that it is kept once.
func (f *ledgerFixture) wantKeptForOtherFigures(t *testing.T, i execution.IntentID, changed *execution.Fill) {
	t.Helper()
	for n := range 2 {
		got, err := f.fill(t, i, changed)
		noErr(t, "filling with other figures", err)
		if (got.Unbooked == executionapp.WhyOtherFigures) != (n == 0) || got.Repeated != (n == 1) {
			t.Errorf("report %d left %+v (repeated: %t), want it kept once as other_figures", n, got.Outcome, got.Repeated)
		}
	}
}
