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
// sent n hours after the first and received n after it.
func confirms(filled int64, ref string, n int) *execution.Confirmation {
	return &execution.Confirmation{Filled: units(filled), Reference: ref, At: confirmedAt(n), Received: int64(n) + 1}
}

// untimed returns a confirmation the broker gave no time.
func untimed(filled int64, ref string, received int64) *execution.Confirmation {
	return &execution.Confirmation{Filled: units(filled), Reference: ref, Received: received}
}

// overReported returns an order of 10 units in state, with booked units filled
// and confirmed the figure its cancel's confirmation carried.
func overReported(t *testing.T, state execution.OrderState, confirmed, booked int64) *execution.Order {
	t.Helper()
	o := working(t, request(t))
	o.State, o.ConfirmedFilled, o.Confirmations = state, units(confirmed), []execution.Confirmation{*confirms(confirmed, "ref-0", 0)}
	if booked > 0 {
		o.Fills = []execution.Fill{*fill(t, booked, "100")}
	}
	return o
}

// TestCorrect checks a later confirmation of the broker's for a cancelled order
// (D-279): it corrects the one before to anything from what is booked to the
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
			want := execution.Correction{Was: units(tt.was), Confirmation: *confirms(tt.is, "ref-1", 1)}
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

// checkRecorded checks that a correction of before was want, that after records its
// confirmation after the first, and that before is as it was.
func checkRecorded(t *testing.T, before, after *execution.Order, got, want *execution.Correction) {
	t.Helper()
	if len(after.Confirmations) != 2 || len(before.Confirmations) != 1 {
		t.Fatalf("%d confirmations on the order, %d before; want 2 and 1", len(after.Confirmations), len(before.Confirmations))
	}
	if !got.Was.Equal(want.Was) || !sameConfirmation(&got.Confirmation, &want.Confirmation) || !sameConfirmation(&after.Confirmations[1], &want.Confirmation) {
		t.Errorf("corrected %+v, on the order %+v; want %+v", got, after.Confirmations[1], want)
	}
}

// sameConfirmation says whether a and b are equal in every field.
func sameConfirmation(a, b *execution.Confirmation) bool {
	return a.Filled.Equal(b.Filled) && a.At.Equal(b.At) && a.Reference == b.Reference && a.Received == b.Received
}

// nextConfirmation is a confirmation an order is given, whether it is applied,
// repeated or stale, and the units the order has confirmed after it.
type nextConfirmation struct {
	c    *execution.Confirmation
	want string
	now  int64
}

// TestNewestConfirmationCounts checks which of an order's confirmations is the
// newer (D-279): by the broker's time between two that have one, by the receive
// sequence otherwise or at the same time. The first confirms 6 of 10 units with 2
// booked; each case takes the others in turn.
func TestNewestConfirmationCounts(t *testing.T) {
	t.Parallel()
	timed := func(filled int64, ref string, hours int, received int64) *execution.Confirmation {
		c := untimed(filled, ref, received)
		c.At = confirmedAt(hours)
		return c
	}
	const applied, repeated, stale = "applied", "repeated", "stale"
	tests := []struct {
		name  string
		first *execution.Confirmation
		steps []nextConfirmation
	}{
		{"both timed, the later sent received first", timed(6, "a", 0, 1), []nextConfirmation{{timed(4, "c", 2, 2), applied, 4}, {timed(5, "b", 1, 3), stale, 4}}},
		{"both timed, sent at once", timed(6, "a", 0, 1), []nextConfirmation{{timed(4, "b", 0, 3), applied, 4}, {timed(5, "c", 0, 2), stale, 4}}},
		{"none timed", untimed(6, "a", 1), []nextConfirmation{{untimed(4, "c", 3), applied, 4}, {untimed(5, "b", 2), stale, 4}}},
		{"only the first timed", timed(6, "a", 0, 1), []nextConfirmation{{untimed(4, "b", 2), applied, 4}}},
		{"only the later timed", untimed(6, "a", 1), []nextConfirmation{{timed(4, "b", -5, 2), applied, 4}}},
		{"one with no time, received before a timed one", timed(6, "a", 0, 2), []nextConfirmation{{untimed(4, "b", 1), stale, 6}}},
		{"one timed, received before one with no time", untimed(6, "a", 2), []nextConfirmation{{timed(4, "b", 9, 1), stale, 6}}},
		{"an old timed one after one with no time", timed(6, "a", 1, 1), []nextConfirmation{{untimed(4, "b", 2), applied, 4}, {timed(5, "c", 0, 3), stale, 4}, {timed(3, "d", 2, 4), applied, 3}}},
		{"the first delivered again, once corrected", untimed(6, "a", 1), []nextConfirmation{{untimed(4, "b", 2), applied, 4}, {untimed(6, "a", 3), repeated, 4}}},
		{"the last delivered again", timed(6, "a", 0, 1), []nextConfirmation{{timed(4, "b", 1, 2), applied, 4}, {timed(4, "b", 1, 3), repeated, 4}}},
		{"back to the first quantity, in a new confirmation", timed(6, "a", 0, 1), []nextConfirmation{{timed(4, "b", 1, 2), applied, 4}, {timed(6, "a", 2, 3), applied, 6}}},
		{"a newer one of the same quantity holds off an older one", untimed(6, "a", 1), []nextConfirmation{{untimed(6, "c", 3), applied, 6}, {untimed(4, "b", 2), stale, 6}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := cancelled(t)(mustOrder(t)(working(t, request(t)).Fill(fill(t, 2, "100"))).Kill(tt.first))
			for n, s := range tt.steps {
				o = checkTaken(t, n, o, s.c, s.want == repeated, s.want == stale)
				if !o.ConfirmedFilled.Equal(units(s.now)) {
					t.Fatalf("step %d: confirmed %s; want %d", n, o.ConfirmedFilled, s.now)
				}
			}
		})
	}
}

// checkTaken corrects o with c, checks that it is a repeat, stale or neither, and
// that only one that is neither is recorded, and returns the order.
func checkTaken(t *testing.T, step int, o *execution.Order, c *execution.Confirmation, repeated, stale bool) *execution.Order {
	t.Helper()
	got, done, err := o.Correct(c)
	if stale {
		if !errors.Is(err, execution.ErrStaleConfirmation) {
			t.Fatalf("step %d: %v; want ErrStaleConfirmation", step, err)
		}
		return o
	}
	if err != nil || done.Repeated != repeated {
		t.Fatalf("step %d: %+v, %v; want repeated %t", step, done, err, repeated)
	}
	more := 1
	if repeated {
		more = 0
	}
	if len(got.Confirmations) != len(o.Confirmations)+more {
		t.Fatalf("step %d: %d confirmations recorded, %d before", step, len(got.Confirmations), len(o.Confirmations))
	}
	return &got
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
		"below what is booked":                    {cancelled, confirms(3, "ref-1", 1), execution.ErrCorrectionBounds},
		"more than the order":                     {cancelled, confirms(11, "ref-1", 1), execution.ErrCorrectionBounds},
		"below what is booked, committed":         {overReported(t, execution.OrderCommitted, 4, 4), confirms(3, "ref-1", 1), execution.ErrCorrectionBounds},
		"a negative figure":                       {cancelled, confirms(-1, "ref-1", 1), execution.ErrInvalidConfirmation},
		"no reference":                            {cancelled, confirms(4, "", 1), execution.ErrInvalidConfirmation},
		"no receive sequence":                     {cancelled, untimed(4, "ref-1", 0), execution.ErrInvalidConfirmation},
		"another confirmation's receive sequence": {cancelled, untimed(4, "ref-1", 1), execution.ErrInvalidConfirmation},
		"a working order":                         {working(t, request(t)), confirms(4, "ref-1", 1), execution.ErrNoConfirmation},
		"a filled order":                          {orderIn(t, execution.OrderFilled), confirms(10, "ref-1", 1), execution.ErrNoConfirmation},
		"a filled order, committed":               {orderIn(t, execution.OrderCommitted), confirms(10, "ref-1", 1), execution.ErrNoConfirmation},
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

// TestCancelBeforeAcceptRefuses checks that a cancel before the acceptance
// carries a well-formed confirmation of nothing filled.
func TestCancelBeforeAcceptRefuses(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]*execution.Confirmation{"units filled": confirms(1, "ref-0", 0), "no reference": confirms(0, "", 0)} {
		if _, err := intentIn(t, execution.StateRouted).CancelBeforeAccept(execution.EventKill, c); !errors.Is(err, execution.ErrInvalidConfirmation) {
			t.Errorf("%s: err = %v; want ErrInvalidConfirmation", name, err)
		}
	}
}

// TestSettleAtBooked checks the owner's settling of a cancelled order whose
// confirmed fills never came (D-279): it says what was booked, confirmed and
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
		if err != nil || !done.Release.Units.IsZero() || !got.Pending().IsZero() || len(got.Confirmations) != 2 || got.ForReconciler != (is > 6) {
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
	o = *cancelled(t)(o.Kill(confirms(6, "ref-0", 0)))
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
// (D-279): the fief's reservation ends, so it can be reactivated, or revoked and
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
// order without it (D-279), reported by the broker or read from the account's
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
// release each unit once (D-279): the fief still holds what the last one confirms,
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
