package execution

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var (
	// ErrInvalidConfirmation reports a confirmation without a reference or a
	// receive sequence of its own, or of a negative quantity.
	ErrInvalidConfirmation = errors.New("invalid confirmation")
	// ErrNoConfirmation reports a correction of an order whose cancel the
	// broker never confirmed: there is nothing to correct.
	ErrNoConfirmation = errors.New("the broker has confirmed no cancel of the order to correct")
	// ErrCorrectionBounds reports a correction to less than what is booked or
	// to more than the order's quantity.
	ErrCorrectionBounds = errors.New("a correction is no less than what is booked and no more than the order")
	// ErrStaleConfirmation reports a confirmation not seen before that is older
	// than the newest recorded: it changes nothing.
	ErrStaleConfirmation = errors.New("the confirmation is older than the newest recorded")
	// ErrNothingMissing reports settling an order that awaits no confirmed fill.
	ErrNothingMissing = errors.New("no confirmed fill of the order is missing")
)

// Confirmation is what the broker confirms filled of an order it cancelled: the
// cumulative filled quantity, and what says which of two is the newer (D-279).
//
// Reference names one confirmation, so the same one delivered again is known;
// where the broker gives none, the connector makes one that stays the same for a
// message delivered again. At is the broker's own time of it, zero when the
// broker gives none, and never the time it was read. Received is the order the
// connector received the order's confirmations in, from 1, and no two of them
// share one.
type Confirmation struct {
	Filled    kernel.Quantity
	Reference string
	At        time.Time
	Received  int64
}

// check fails with ErrInvalidConfirmation unless c is well formed.
func (c *Confirmation) check() error {
	if c.Reference == "" || c.Received < 1 || c.Filled.Sign() < 0 {
		return fmt.Errorf("%w: it needs a reference, a receive sequence from 1 and no negative quantity", ErrInvalidConfirmation)
	}
	return nil
}

// same says whether c and d are one confirmation, delivered twice: the same
// reference, quantity and broker's time. The receive sequence isn't compared, as
// a second delivery may get its own.
func (c *Confirmation) same(d *Confirmation) bool {
	return c.Reference == d.Reference && c.Filled.Equal(d.Filled) && c.At.Equal(d.At)
}

// after says whether c is newer than d, both with a broker's time or both
// without: by that time, and by the receive sequence where it is none or equal.
func (c *Confirmation) after(d *Confirmation) bool {
	if !c.At.Equal(d.At) {
		return c.At.After(d.At)
	}
	return c.Received > d.Received
}

// newest says whether c is newer than all of taken. The broker's time decides
// among the confirmations that have one, and the receive sequence among those
// that have none. The newest of each kind are then compared by their receive
// sequence, the one order they share. Comparing pair by pair instead could go
// round in a circle: a late one with an old broker's time would be newer than one
// with no time, that one newer than a third, and the third newer than the first.
func (c *Confirmation) newest(taken []Confirmation) bool {
	var other *Confirmation
	for j := range taken {
		d := &taken[j]
		switch {
		case d.At.IsZero() == c.At.IsZero():
			if !c.after(d) {
				return false
			}
		case other == nil || d.after(other):
			other = d
		}
	}
	return other == nil || c.Received > other.Received
}

// Correction is the record of one confirmation correcting the one before it:
// the filled quantity it was, and the confirmation that says what it is. The two
// are equal for a newer confirmation of the same quantity, which corrects
// nothing but is recorded, so that an older one arriving late can't undo it.
type Correction struct {
	Confirmation

	Was kernel.Quantity
}

// Corrected is what a later confirmation did: the correction to store and audit
// and what it releases of the order's reservation, on top of what was released
// before (fiefs.Fief.ReleaseUnfilled), which may be nothing; or Repeated, in
// which case nothing changed and nothing is to store.
type Corrected struct {
	Correction Correction
	Release    fiefs.Unfilled
	Repeated   bool
}

// Settlement is what the owner's settling of an order found, for its audit entry
// and the screen: the units booked, the units the broker's last confirmation says
// are filled, and the difference, which is missing.
type Settlement struct {
	Booked     kernel.Quantity
	Confirmed  kernel.Quantity
	Difference kernel.Quantity
}

// Correct takes a later confirmation from the broker for an order whose cancel it
// confirmed (D-279), which replaces the figure before it (ConfirmedFilled) and is
// recorded in Confirmations. It is refused with ErrCorrectionBounds below what is
// booked or above the order's quantity, and with ErrNoConfirmation for an order
// with no confirmed cancel.
//
// Only the newest one counts (Confirmation.newest). One recorded before and
// delivered again changes nothing and comes back Repeated, and one never seen
// that is older than the newest recorded changes nothing either and fails with
// ErrStaleConfirmation. So nothing is dropped without the caller being told.
//
// The state stays as it is. On a cancelled order, units no longer confirmed
// filled are released, once each: units a lower confirmation released before are
// not held again by a higher one. So a correction above what is still reserved
// marks the order for the reconciler, and its fills, though within what is
// confirmed, are past the reservation in the fief. A committed or reconciled
// order, or one the owner settled, has no reservation left: the correction is
// recorded, releases nothing, and marks the order for the reconciler when it
// confirms more. No correction takes a mark away.
func (o *Order) Correct(c *Confirmation) (Order, Corrected, error) {
	if err := c.check(); err != nil {
		return Order{}, Corrected{}, err
	}
	if !o.cancelConfirmed() {
		return Order{}, Corrected{}, ErrNoConfirmation
	}
	next := *o
	next.Fills = slices.Clone(o.Fills)
	next.Confirmations = slices.Clone(o.Confirmations)
	if slices.ContainsFunc(o.Confirmations, func(d Confirmation) bool { return c.same(&d) }) {
		return next, Corrected{Release: o.unfilled(kernel.Quantity{}), Repeated: true}, nil
	}
	if err := o.checkCorrection(c); err != nil {
		return Order{}, Corrected{}, err
	}
	var frees kernel.Quantity
	switch kept := o.kept(); {
	case c.Filled.Cmp(kept) > 0:
		next.ForReconciler = true
	case o.State == OrderCancelled && !o.Settled:
		frees = kept.Sub(c.Filled)
	}
	next.ConfirmedFilled = c.Filled
	next.Confirmations = append(next.Confirmations, *c)
	return next, Corrected{Correction: Correction{Was: o.ConfirmedFilled, Confirmation: *c}, Release: o.unfilled(frees)}, nil
}

// SettleAtBooked is the owner's settling of a cancelled order at what has been
// booked, when fills its cancel confirmed never came (D-279). The order awaits
// them no longer (Pending), so it commits (Commit), or its intent is released
// when nothing of it is booked (Intent.ReleaseCancelled), and the caller releases
// the rest of its reservation (fiefs.Fief.Release). What the broker confirmed
// stays recorded: a missing fill that turns up afterwards is within it, so it is
// not past the order, and it is booked past its reservation in the fief.
//
// It fails with fiefs.ErrOwnerNeeded without the owner, and with
// ErrNothingMissing for an order that isn't cancelled or awaits no fill, one
// settled already among them. Nothing settles an order by itself, on no timer.
func (o *Order) SettleAtBooked(by fiefs.OwnerActor) (Order, Settlement, error) {
	if by.Session() == "" {
		return Order{}, Settlement{}, fiefs.ErrOwnerNeeded
	}
	if o.State != OrderCancelled || o.Pending().IsZero() {
		return Order{}, Settlement{}, ErrNothingMissing
	}
	next := *o
	next.Fills = slices.Clone(o.Fills)
	next.Confirmations = slices.Clone(o.Confirmations)
	next.Settled = true
	booked := o.Filled()
	return next, Settlement{Booked: booked, Confirmed: o.ConfirmedFilled, Difference: o.ConfirmedFilled.Sub(booked)}, nil
}

// checkCorrection checks that c, which is not recorded, has a receive sequence of
// its own, is the newest, and is within what a correction may say.
func (o *Order) checkCorrection(c *Confirmation) error {
	switch {
	case slices.ContainsFunc(o.Confirmations, func(d Confirmation) bool { return d.Received == c.Received }):
		return fmt.Errorf("%w: another confirmation has its receive sequence", ErrInvalidConfirmation)
	case !c.newest(o.Confirmations):
		return ErrStaleConfirmation
	case c.Filled.Cmp(o.Filled()) < 0 || c.Filled.Cmp(o.Quantity) > 0:
		return ErrCorrectionBounds
	}
	return nil
}

// cancelConfirmed says whether the broker confirmed the order's cancel. A
// committed or reconciled order may have been filled instead: with no
// confirmation and nothing left of it, there is nothing to correct.
func (o *Order) cancelConfirmed() bool {
	switch o.State {
	case OrderCancelled:
		return true
	case OrderCommitted, OrderReconciled:
		return len(o.Confirmations) > 0 || !o.Remaining().IsZero()
	case OrderWorking, OrderPartiallyFilled, OrderFilled:
	}
	return false
}

// kept returns how many of the order's units its confirmations left reserved,
// those booked since included: the fewest any of them confirmed filled, as each
// released the rest, but never fewer than are booked nor more than the order.
func (o *Order) kept() kernel.Quantity {
	fewest := o.ConfirmedFilled
	for j := range o.Confirmations {
		fewest = smaller(fewest, o.Confirmations[j].Filled)
	}
	return larger(smaller(fewest, o.Quantity), o.Filled())
}

// unfilled returns units of the order as unfilled, with their notional at the
// limit price.
func (o *Order) unfilled(units kernel.Quantity) fiefs.Unfilled {
	return fiefs.Unfilled{Units: units, Notional: o.Limit.Mul(units.Decimal())}
}
