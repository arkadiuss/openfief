package execution_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// confirmedAt is when the broker sent a synthetic confirmation, n hours after
// the first.
func confirmedAt(n int) time.Time { return time.Date(2026, 12, 1, 12+n, 0, 0, 0, time.UTC) }

// confirms returns the broker's confirmation of filled units under reference ref,
// sent n hours after the first.
func confirms(filled int64, ref string, n int) *execution.Confirmation {
	return &execution.Confirmation{Filled: units(filled), Reference: ref, At: confirmedAt(n)}
}

// overReported returns an order of 10 units in state, with booked units filled
// and confirmed the figure its cancel's confirmation carried.
func overReported(t *testing.T, state execution.OrderState, confirmed, booked int64) *execution.Order {
	t.Helper()
	o := working(t, request(t))
	o.State, o.ConfirmedFilled = state, units(confirmed)
	if booked > 0 {
		o.Fills = []execution.Fill{*fill(t, booked, "100")}
	}
	return o
}

// TestCorrect checks a later confirmation of the broker's for a cancelled order
// (P-82): it corrects the one before to anything from what is booked to the
// order's quantity, is recorded, and releases what it no longer confirms filled
// of what was still to come. One that confirms more has no reservation left for
// it, and marks the order for the reconciler.
func TestCorrect(t *testing.T) {
	t.Parallel()
	cancelled, committed, reconciled := execution.OrderCancelled, execution.OrderCommitted, execution.OrderReconciled
	tests := []struct {
		name            string
		state           execution.OrderState
		was, booked, is int64
		pending, frees  int64
		marked          bool
	}{
		{"down to what is booked", cancelled, 6, 4, 4, 0, 2, false},
		{"down, with some still to come", cancelled, 8, 4, 5, 1, 3, false},
		{"down to nothing", cancelled, 6, 0, 0, 0, 6, false},
		{"from more than the order", cancelled, 12, 4, 6, 2, 4, false},
		{"up to the whole order", cancelled, 6, 4, 10, 6, 0, true},
		{"up to what is booked", cancelled, 3, 4, 4, 0, 0, false},
		{"up once committed", committed, 4, 4, 6, 2, 0, true},
		{"up once reconciled", reconciled, 4, 4, 6, 2, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := overReported(t, tt.state, tt.was, tt.booked)
			got, done, err := o.Correct(confirms(tt.is, "ref-1", 1))
			if err != nil || done.Repeated {
				t.Fatalf("Correct = %+v, %v", done, err)
			}
			want := execution.Correction{Was: units(tt.was), Is: units(tt.is), At: confirmedAt(1), Reference: "ref-1"}
			checkRecorded(t, o, &got, &done.Correction, &want)
			if !done.Release.Units.Equal(units(tt.frees)) || !done.Release.Notional.Equal(o.Limit.Mul(units(tt.frees).Decimal())) {
				t.Errorf("releases %s units, %s; want %d at the limit", done.Release.Units, done.Release.Notional, tt.frees)
			}
			if got.State != tt.state || !got.ConfirmedFilled.Equal(units(tt.is)) || !got.Pending().Equal(units(tt.pending)) || got.ForReconciler != tt.marked {
				t.Errorf("%s, confirmed %s, pending %s, for the reconciler %t; want %s, %d, %d, %t", got.State, got.ConfirmedFilled, got.Pending(), got.ForReconciler, tt.state, tt.is, tt.pending, tt.marked)
			}
		})
	}
}

// checkRecorded checks that a correction of before was want, that after records it
// alone and that before is as it was.
func checkRecorded(t *testing.T, before, after *execution.Order, got, want *execution.Correction) {
	t.Helper()
	if len(after.Corrections) != 1 || len(before.Corrections) != 0 {
		t.Fatalf("%d corrections on the order, %d before; want 1 and none", len(after.Corrections), len(before.Corrections))
	}
	if !sameCorrection(got, want) || !sameCorrection(&after.Corrections[0], want) {
		t.Errorf("recorded %+v, on the order %+v; want %+v", got, after.Corrections[0], want)
	}
}

// sameCorrection says whether a and b record the same correction.
func sameCorrection(a, b *execution.Correction) bool {
	return a.Was.Equal(b.Was) && a.Is.Equal(b.Is) && a.At.Equal(b.At) && a.Reference == b.Reference
}

// TestCorrectRepeats checks that a repeat of the confirmation the order has, or
// of one recorded before, changes nothing, and that one older than the last
// correction, such as the first confirmation delivered again, undoes nothing.
func TestCorrectRepeats(t *testing.T) {
	t.Parallel()
	o := overReported(t, execution.OrderCancelled, 8, 4)
	once := corrected(t, o, confirms(6, "ref-1", 1))
	twice := corrected(t, once, confirms(5, "ref-2", 2))
	for name, tt := range map[string]struct {
		order *execution.Order
		again *execution.Confirmation
	}{
		"the first confirmation again, before any correction": {o, confirms(8, "ref-0", 0)},
		"the current figure under another reference":          {twice, confirms(5, "ref-3", 3)},
		"the last correction again":                           {twice, confirms(5, "ref-2", 2)},
		"an earlier correction again":                         {twice, confirms(6, "ref-1", 1)},
	} {
		got, done, err := tt.order.Correct(tt.again)
		if err != nil || !done.Repeated || len(got.Corrections) != len(tt.order.Corrections) || !got.ConfirmedFilled.Equal(tt.order.ConfirmedFilled) || !done.Release.Units.IsZero() {
			t.Errorf("%s: %+v, %v; want nothing changed", name, done, err)
		}
	}
	if _, _, err := twice.Correct(confirms(8, "ref-0", 0)); !errors.Is(err, execution.ErrStaleConfirmation) {
		t.Errorf("the first confirmation again, once corrected: err = %v; want ErrStaleConfirmation", err)
	}
}

// corrected returns o corrected by c, or fails the test.
func corrected(t *testing.T, o *execution.Order, c *execution.Confirmation) *execution.Order {
	t.Helper()
	got, done, err := o.Correct(c)
	if err != nil || done.Repeated {
		t.Fatalf("Correct = %+v, %v", done, err)
	}
	return &got
}

// TestCorrectRefuses checks the confirmations that correct nothing: outside what
// is booked and the order's quantity, malformed, or for an order whose cancel
// the broker never confirmed.
func TestCorrectRefuses(t *testing.T) {
	t.Parallel()
	cancelled := overReported(t, execution.OrderCancelled, 6, 4)
	for name, tt := range map[string]struct {
		order *execution.Order
		c     *execution.Confirmation
		want  error
	}{
		"below what is booked":            {cancelled, confirms(3, "ref-1", 1), execution.ErrCorrectionBounds},
		"more than the order":             {cancelled, confirms(11, "ref-1", 1), execution.ErrCorrectionBounds},
		"below what is booked, committed": {overReported(t, execution.OrderCommitted, 4, 4), confirms(3, "ref-1", 1), execution.ErrCorrectionBounds},
		"a negative figure":               {cancelled, confirms(-1, "ref-1", 1), execution.ErrInvalidConfirmation},
		"no reference":                    {cancelled, confirms(4, "", 1), execution.ErrInvalidConfirmation},
		"no time":                         {cancelled, &execution.Confirmation{Filled: units(4), Reference: "ref-1"}, execution.ErrInvalidConfirmation},
		"a working order":                 {working(t, request(t)), confirms(4, "ref-1", 1), execution.ErrNoConfirmation},
		"a filled order":                  {orderIn(t, execution.OrderFilled), confirms(10, "ref-1", 1), execution.ErrNoConfirmation},
		"a filled order, committed":       {orderIn(t, execution.OrderCommitted), confirms(10, "ref-1", 1), execution.ErrNoConfirmation},
	} {
		if _, _, err := tt.order.Correct(tt.c); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v; want %v", name, err, tt.want)
		}
	}
}

// ownerActor returns the owner acting in a synthetic session.
func ownerActor(t *testing.T) fiefs.OwnerActor {
	t.Helper()
	o, err := fiefs.NewOwnerActor("0011223344aabbcc")
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// TestSettleAtBooked checks the owner's settling of a cancelled order whose
// confirmed fills never came (P-82): it says what was booked, confirmed and
// missing, and nothing is awaited any more, though the broker's confirmation
// stays as it was.
func TestSettleAtBooked(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ confirmed, booked, missing int64 }{
		"some booked":              {6, 4, 2},
		"nothing booked":           {6, 0, 6},
		"confirmed past the order": {12, 4, 8},
	} {
		o := overReported(t, execution.OrderCancelled, tt.confirmed, tt.booked)
		got, s, err := o.SettleAtBooked(ownerActor(t))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !s.Booked.Equal(units(tt.booked)) || !s.Confirmed.Equal(units(tt.confirmed)) || !s.Difference.Equal(units(tt.missing)) {
			t.Errorf("%s: %+v; want %d booked, %d confirmed, %d missing", name, s, tt.booked, tt.confirmed, tt.missing)
		}
		if !got.Settled || o.Settled || !got.Pending().IsZero() || !got.ConfirmedFilled.Equal(units(tt.confirmed)) {
			t.Errorf("%s: %s, pending %s, confirmed %s; want cancelled with nothing pending", name, got.State, got.Pending(), got.ConfirmedFilled)
		}
	}
}

// TestSettleAtBookedRefuses checks that only the owner settles an order, and
// only a cancelled one with confirmed fills missing.
func TestSettleAtBookedRefuses(t *testing.T) {
	t.Parallel()
	missing := overReported(t, execution.OrderCancelled, 6, 4)
	settled, _, err := missing.SettleAtBooked(ownerActor(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		order *execution.Order
		by    fiefs.OwnerActor
		want  error
	}{
		"no owner":          {missing, fiefs.OwnerActor{}, fiefs.ErrOwnerNeeded},
		"nothing missing":   {overReported(t, execution.OrderCancelled, 4, 4), ownerActor(t), execution.ErrNothingMissing},
		"settled already":   {&settled, ownerActor(t), execution.ErrNothingMissing},
		"a working order":   {working(t, request(t)), ownerActor(t), execution.ErrNothingMissing},
		"a committed order": {overReported(t, execution.OrderCommitted, 6, 4), ownerActor(t), execution.ErrNothingMissing},
	} {
		if _, _, err := tt.order.SettleAtBooked(tt.by); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v; want %v", name, err, tt.want)
		}
	}
}

// TestCorrectAfterSettling checks that a correction of an order the owner
// settled is recorded and releases nothing more, and that settling stands: what
// the broker now confirms is not awaited again.
func TestCorrectAfterSettling(t *testing.T) {
	t.Parallel()
	settled, _, err := overReported(t, execution.OrderCancelled, 6, 4).SettleAtBooked(ownerActor(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range []int64{4, 8} {
		got, done, err := settled.Correct(confirms(is, "ref-1", 1))
		if err != nil || !done.Release.Units.IsZero() || !got.Pending().IsZero() || len(got.Corrections) != 1 || got.ForReconciler != (is > 6) {
			t.Errorf("corrected to %d: %+v, pending %s, %v; want it recorded alone", is, done, got.Pending(), err)
		}
	}
}

// stuck returns a manual fief, suspended, and its placed intent of 10 units, with
// booked of them filled and an order cancelled with 6 confirmed filled, whose
// other fills never come: the fief's reservation is still open for them.
func stuck(t *testing.T, booked int64) (*fiefs.Fief, *execution.Intent, *execution.Order) {
	t.Helper()
	f, i := placedByHand(t)
	o, err := i.HandIn(brokerOrder(i))
	if err != nil {
		t.Fatal(err)
	}
	if booked > 0 {
		f, o = bookOn(t, f, &o, fill(t, booked, "100"))
	}
	o = *cancelled(t)(o.Kill(units(6)))
	unfilled := o.Unfilled()
	next, _, err := f.ReleaseUnfilled("res-1", &unfilled)
	if err != nil {
		t.Fatal(err)
	}
	if next, err = next.Suspend(fiefs.SuspensionKill); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Commit(); !errors.Is(err, execution.ErrFillsPending) {
		t.Fatalf("Commit: err = %v; want ErrFillsPending", err)
	}
	return &next, i, &o
}

// bookOn books f on o and with its breaches on the fief, against reservation
// res-1, and returns both.
func bookOn(t *testing.T, fief *fiefs.Fief, o *execution.Order, f *execution.Fill) (*fiefs.Fief, execution.Order) {
	t.Helper()
	next, _, order := bookedOn(t, fief, o, f)
	return next, order
}

// bookedOn is bookOn with what the fief's booking did.
func bookedOn(t *testing.T, fief *fiefs.Fief, o *execution.Order, f *execution.Fill) (*fiefs.Fief, fiefs.Booking, execution.Order) {
	t.Helper()
	order, fb, err := o.Fill(f)
	if err != nil {
		t.Fatal(err)
	}
	next, booking, err := fief.Commit("res-1", &fiefs.Purchase{
		ID: f.ID, Instrument: instrument(t), Units: f.Quantity, Price: f.Price, Cost: f.Cost(), Fee: f.Fee, Breaches: fb.Breaches,
	}, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	return &next, booking, order
}

// end ends o as the gateway does once nothing is awaited: it commits it, or
// releases its intent when nothing of it was booked, and releases what the
// reservation still held.
func end(t *testing.T, f *fiefs.Fief, i *execution.Intent, o *execution.Order) (*fiefs.Fief, *execution.Order) {
	t.Helper()
	ended := *o
	if o.Filled().IsZero() {
		if released, err := i.ReleaseCancelled(o); err != nil || released.State != execution.StateReleased {
			t.Fatalf("ReleaseCancelled = %s, %v", released.State, err)
		}
	} else {
		var err error
		if ended, err = o.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	next, _, err := f.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	return &next, &ended
}

// TestStuckOrderEnds checks both ways out of a stuck order, the broker's
// correction and the owner's settling, with some of it booked and with nothing
// (P-82): the fief's reservation ends, so it can be reactivated, or revoked and
// handed over, or closed once it holds nothing,
// which its open reservation refused.
func TestStuckOrderEnds(t *testing.T) {
	t.Parallel()
	ways := map[string]func(t *testing.T, o *execution.Order, booked int64) execution.Order{
		"corrected": func(t *testing.T, o *execution.Order, booked int64) execution.Order {
			t.Helper()
			return *corrected(t, o, confirms(booked, "ref-1", 1))
		},
		"settled by the owner": func(t *testing.T, o *execution.Order, _ int64) execution.Order {
			t.Helper()
			got, _, err := o.SettleAtBooked(ownerActor(t))
			if err != nil {
				t.Fatal(err)
			}
			return got
		},
	}
	for name, way := range ways {
		for _, booked := range []int64{4, 0} {
			t.Run(name+" at "+units(booked).String(), func(t *testing.T) {
				t.Parallel()
				f, i, o := stuck(t, booked)
				checkUnblocked(t, f, o, fiefs.ErrNotSettled)
				unblocked := way(t, o, booked)
				f, ended := end(t, f, i, &unblocked)
				checkUnblocked(t, f, ended, nil)
			})
		}
	}
}

// checkUnblocked checks that reactivating f, handing it over, revoked, and closing
// it when it holds nothing each fail with want, or work when it is nil.
func checkUnblocked(t *testing.T, f *fiefs.Fief, o *execution.Order, want error) {
	t.Helper()
	orders := []fiefs.BrokerOrder{o}
	worth := &fiefs.Valuation{Value: pln(t, "5000"), Peak: pln(t, "5000")}
	if _, err := f.Reapprove("passkey-2", fiefs.ConnectionNone, worth, orders); !errors.Is(err, want) {
		t.Errorf("reactivating: err = %v; want %v", err, want)
	}
	revoked, err := f.Revoke(ownerActor(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := revoked.HandOver(confirmedAt(2), orders); !errors.Is(err, want) {
		t.Errorf("handing over: err = %v; want %v", err, want)
	}
	if !f.Budget.Units(instrument(t)).IsZero() {
		return // closing waits for its holdings to be sold, whatever became of the order
	}
	if _, err := f.Close(ownerActor(t)); !errors.Is(err, want) {
		t.Errorf("closing: err = %v; want %v", err, want)
	}
}

// settledAndActive returns stuck's fief and order once the owner settled the order
// at booked units, it ended, and the fief is active again.
func settledAndActive(t *testing.T, booked int64) (*fiefs.Fief, *execution.Order) {
	t.Helper()
	f, i, o := stuck(t, booked)
	settled, _, err := o.SettleAtBooked(ownerActor(t))
	if err != nil {
		t.Fatal(err)
	}
	f, o = end(t, f, i, &settled)
	active, err := f.Reapprove("passkey-2", fiefs.ConnectionNone, &fiefs.Valuation{Value: pln(t, "5000"), Peak: pln(t, "5000")}, []fiefs.BrokerOrder{o})
	if err != nil {
		t.Fatal(err)
	}
	return &active, o
}

// TestMissingFillTurnsUp checks a fill that turns up after the owner settled its
// order without it (P-82), reported by the broker or read from the account's
// imported transactions: it is within what the broker confirmed, so not past the
// order, and booked to the fief past its reservation, which suspends it when it
// is active again. The same execution ID from the other source changes nothing.
func TestMissingFillTurnsUp(t *testing.T) {
	t.Parallel()
	for _, booked := range []int64{4, 0} {
		t.Run(units(booked).String()+" booked", func(t *testing.T) {
			t.Parallel()
			active, o := settledAndActive(t, booked)
			imported := &execution.Fill{ID: "exec-late", Quantity: units(2), Price: pln(t, "100"), Fee: pln(t, "1"), At: confirmedAt(5)}
			late, booking, order := bookedOn(t, active, o, imported)
			if !slices.Equal(booking.Breaches, []fiefs.Breach{fiefs.BreachPastReservation}) || order.ForReconciler || late.State != fiefs.StateSuspended {
				t.Errorf("breaches %v, for the reconciler %t, %s; want past_reservation alone, suspended", booking.Breaches, order.ForReconciler, late.State)
			}
			if !late.Budget.Units(instrument(t)).Equal(units(booked+2)) || !order.Filled().Equal(units(booked+2)) {
				t.Errorf("holds %s, filled %s; want %d", late.Budget.Units(instrument(t)), order.Filled(), booked+2)
			}
			if _, again, err := order.Fill(&execution.Fill{ID: "exec-late", Quantity: units(2), Price: pln(t, "100"), Fee: pln(t, "1"), At: confirmedAt(6)}); err != nil || !again.Repeated {
				t.Errorf("the same execution from the other source: %+v, %v; want it repeated", again, err)
			}
		})
	}
}

// TestCorrectionsReleaseOnce checks that corrections down, up and down again
// release each unit once (P-82): the fief still holds what the last one confirms,
// and its fill is booked with no breach.
func TestCorrectionsReleaseOnce(t *testing.T) {
	t.Parallel()
	f, _, o := stuck(t, 3)
	for n, step := range []struct{ is, frees int64 }{{5, 1}, {6, 0}, {5, 0}, {4, 1}} {
		got, done, err := o.Correct(confirms(step.is, "ref", n+1))
		if err != nil || !done.Release.Units.Equal(units(step.frees)) {
			t.Fatalf("corrected to %d: releases %s units, %v; want %d", step.is, done.Release.Units, err, step.frees)
		}
		next, released, err := f.ReleaseUnfilled("res-1", &done.Release)
		if err != nil || !released.Units.Equal(units(step.frees)) {
			t.Fatalf("the fief releases %s units, %v; want %d", released.Units, err, step.frees)
		}
		f, o = &next, &got
	}
	_, booking, order := bookedOn(t, f, o, fill(t, 1, "99")) // below the limit, as its own fee is not reserved
	if booking.Breached() || !order.Pending().IsZero() {
		t.Errorf("the last confirmed fill: %v, pending %s; want no breach and none", booking.Breaches, order.Pending())
	}
}
