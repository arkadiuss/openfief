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
	// ErrInvalidConfirmation reports a confirmation without the broker's
	// reference or time, or of a negative quantity.
	ErrInvalidConfirmation = errors.New("invalid confirmation")
	// ErrNoConfirmation reports a correction of an order whose cancel the
	// broker never confirmed: there is nothing to correct.
	ErrNoConfirmation = errors.New("the broker has confirmed no cancel of the order to correct")
	// ErrCorrectionBounds reports a correction to less than what is booked or
	// to more than the order's quantity.
	ErrCorrectionBounds = errors.New("a correction is no less than what is booked and no more than the order")
	// ErrStaleConfirmation reports a confirmation the broker sent before the
	// last correction, such as the first one delivered again.
	ErrStaleConfirmation = errors.New("the confirmation is older than the last correction")
	// ErrNothingMissing reports settling an order that awaits no confirmed fill.
	ErrNothingMissing = errors.New("no confirmed fill of the order is missing")
)

// Confirmation is a later confirmation from the broker for an order it already
// confirmed cancelled (P-82): the cumulative filled quantity it carries, the
// broker's reference for it, and when the broker sent it, not when it was read.
type Confirmation struct {
	Filled    kernel.Quantity
	Reference string
	At        time.Time
}

// Correction is the record of one confirmation correcting the one before it:
// the filled quantity it was and is, when the broker sent it and its reference.
type Correction struct {
	Was       kernel.Quantity
	Is        kernel.Quantity
	At        time.Time
	Reference string
}

// Corrected is what a later confirmation did: the correction to store and audit
// and what it releases of the order's reservation, on top of what was released
// before (fiefs.Fief.ReleaseUnfilled), which may be nothing; or Repeated, in
// which case nothing changed.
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
// confirmed (P-82), which replaces the figure before it (ConfirmedFilled) and is
// recorded in Corrections. It is refused with ErrCorrectionBounds below what is
// booked or above the order's quantity, with ErrNoConfirmation for an order with
// no confirmed cancel, and with ErrStaleConfirmation when the broker sent it
// before the last correction. The current figure again, or a recorded correction
// delivered again, changes nothing and comes back Repeated.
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
	if err := o.checkConfirmation(c); err != nil {
		return Order{}, Corrected{}, err
	}
	next := *o
	next.Fills = slices.Clone(o.Fills)
	next.Corrections = slices.Clone(o.Corrections)
	if o.repeats(c) {
		return next, Corrected{Release: o.unfilled(kernel.Quantity{}), Repeated: true}, nil
	}
	if err := o.checkCorrection(c); err != nil {
		return Order{}, Corrected{}, err
	}
	done := Corrected{Correction: Correction{Was: o.ConfirmedFilled, Is: c.Filled, At: c.At, Reference: c.Reference}}
	var frees kernel.Quantity
	switch kept := o.kept(); {
	case c.Filled.Cmp(kept) > 0:
		next.ForReconciler = true
	case o.State == OrderCancelled && !o.Settled:
		frees = kept.Sub(c.Filled)
	}
	done.Release = o.unfilled(frees)
	next.ConfirmedFilled = c.Filled
	next.Corrections = append(next.Corrections, done.Correction)
	return next, done, nil
}

// SettleAtBooked is the owner's settling of a cancelled order at what has been
// booked, when fills its cancel confirmed never came (P-82). The order awaits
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
	next.Corrections = slices.Clone(o.Corrections)
	next.Settled = true
	booked := o.Filled()
	return next, Settlement{Booked: booked, Confirmed: o.ConfirmedFilled, Difference: o.ConfirmedFilled.Sub(booked)}, nil
}

// checkConfirmation checks that c is well formed and that the order has a
// confirmation before it.
func (o *Order) checkConfirmation(c *Confirmation) error {
	if c.Reference == "" || c.At.IsZero() || c.Filled.Sign() < 0 {
		return fmt.Errorf("%w: it needs the broker's reference and time and no negative quantity", ErrInvalidConfirmation)
	}
	if !o.cancelConfirmed() {
		return ErrNoConfirmation
	}
	return nil
}

// checkCorrection checks that c, which is no repeat, was sent no earlier than the
// last correction and is within what a correction may say.
func (o *Order) checkCorrection(c *Confirmation) error {
	if n := len(o.Corrections); n > 0 && c.At.Before(o.Corrections[n-1].At) {
		return ErrStaleConfirmation
	}
	if c.Filled.Cmp(o.Filled()) < 0 || c.Filled.Cmp(o.Quantity) > 0 {
		return ErrCorrectionBounds
	}
	return nil
}

// cancelConfirmed says whether the broker confirmed the order's cancel. A
// committed or reconciled order may have been filled instead: with nothing ever
// confirmed and nothing left of it, a confirmation has nothing to correct.
func (o *Order) cancelConfirmed() bool {
	switch o.State {
	case OrderCancelled:
		return true
	case OrderCommitted, OrderReconciled:
		return !o.ConfirmedFilled.IsZero() || len(o.Corrections) > 0 || !o.Remaining().IsZero()
	case OrderWorking, OrderPartiallyFilled, OrderFilled:
	}
	return false
}

// repeats says whether c is the order's current figure or a recorded correction
// delivered again.
func (o *Order) repeats(c *Confirmation) bool {
	return c.Filled.Equal(o.ConfirmedFilled) || slices.ContainsFunc(o.Corrections, func(r Correction) bool {
		return r.Reference == c.Reference && r.At.Equal(c.At) && r.Is.Equal(c.Filled)
	})
}

// kept returns how many of the order's units its confirmations left reserved,
// those booked since included: the fewest any of them confirmed filled, as each
// released the rest, but never fewer than are booked nor more than the order.
func (o *Order) kept() kernel.Quantity {
	fewest := o.ConfirmedFilled
	for j := range o.Corrections {
		fewest = smaller(fewest, o.Corrections[j].Was)
	}
	return larger(smaller(fewest, o.Quantity), o.Filled())
}

// unfilled returns units of the order as unfilled, with their notional at the
// limit price.
func (o *Order) unfilled(units kernel.Quantity) fiefs.Unfilled {
	return fiefs.Unfilled{Units: units, Notional: o.Limit.Mul(units.Decimal())}
}
