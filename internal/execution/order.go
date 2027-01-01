package execution

import (
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// BrokerOrderID is the broker's own ID of an order.
type BrokerOrderID string

// Fill is one execution against an order (glossary: Fill; P-26): the
// broker's execution ID, its quantity, its price per unit, its fee and when
// the broker made it. It is one record, booked at once, and its ID keys it:
// the same fill reported again changes nothing.
type Fill struct {
	ID       fiefs.FillID
	Quantity kernel.Quantity
	Price    kernel.Money
	Fee      kernel.Money
	At       time.Time
	// Total is what the units cost or brought in all, before the fee, where the report says
	// that and no price: Price is then only worked out from it, and rounded. It is the zero
	// value for a report that gives the price.
	Total kernel.Money
}

// Cost returns what the fill's units cost, or bring for a sale, before its
// fee: the total reported, or else its quantity times its price.
func (f *Fill) Cost() kernel.Money {
	if !f.Total.Currency().IsZero() {
		return f.Total
	}
	return f.Price.Mul(f.Quantity.Decimal())
}

// pastLimit says whether the fill of an order on side is priced past limit: a buy above it or a
// sale below it. A total is compared with what the units come to at the limit, rounded to the
// currency's minor unit in the order's favor, since an institution charges whole ones.
func (f *Fill) pastLimit(side Side, limit kernel.Money) bool {
	got, atLimit := f.Price, limit
	if !f.Total.Currency().IsZero() {
		got, atLimit = f.Total, limit.Mul(f.Quantity.Decimal())
		if side == SideBuy {
			atLimit = atLimit.MinorUp()
		} else {
			atLimit = atLimit.MinorDown()
		}
	}
	beyond := got.Amount().Cmp(atLimit.Amount())
	return (side == SideBuy && beyond > 0) || (side == SideSell && beyond < 0)
}

// Order is the broker order the gateway made of a routed intent (glossary:
// Order; P-26): the intent it was made of and its side, the broker's ID, the
// account, the quantity and the limit price, with where it is in the order's
// machine of D-249 and its fills. It is a value: every method
// returns a new Order and leaves the old one as it was.
type Order struct {
	Intent IntentID
	Side   Side
	// Instrument is set only of an order that a broker's report names, where the report
	// says what it is for, as Side is. An order's own instrument is its intent's.
	Instrument ledger.Instrument
	BrokerID   BrokerOrderID
	Account    ledger.AccountID
	Quantity   kernel.Quantity
	Limit      kernel.Money

	State OrderState
	Fills []Fill
	// ConfirmedFilled is the cumulative filled quantity the broker's cancel
	// confirmation carries: what it filled before the cancel took hold, as last
	// corrected (Correct).
	ConfirmedFilled kernel.Quantity
	// Confirmations are the broker's confirmations of the cancel, the first and
	// every later one taken (Correct), in the order they were taken. The last is
	// the newest, and ConfirmedFilled is its quantity.
	Confirmations []Confirmation
	// Settled says the owner settled the order at what was booked, so the fills
	// confirmed and never reported are awaited no longer (SettleAtBooked).
	Settled bool
	// ForReconciler marks an order the reconciler has to look at: one of its
	// fills was for more units than the order had, or than its cancel
	// confirmed, or its cancel confirmed fewer units than were already
	// reported, or more than the order had, or a correction confirmed more than
	// was still reserved.
	ForReconciler bool
}

// FillBooking is what booking one fill against an order did: the breaches it
// raises, for the fief to book with it (fiefs.Purchase.Breaches), or, for a
// fill already booked under its ID, Repeated, in which case nothing changed
// and nothing is to book, or OtherFigures, or Unexplained.
type FillBooking struct {
	Breaches []fiefs.Breach
	Repeated bool
	// OtherFigures says the fill's ID is booked to the order with other figures
	// (Order.Contradicts): nothing changed, and the caller keeps the report
	// apart, since it can't be booked (D-294).
	OtherFigures bool
	// Unexplained says the fill names an intent that was never routed, so no
	// order of it can be at the broker: nothing is booked, and the caller hands
	// the fill to the reconciler, which has to explain it (Intent.Fill).
	Unexplained bool
}

// Value returns what the order's fills cost in all with their fees, or brought after them
// for a sale, in the currency.
func (o *Order) Value(in kernel.Currency) kernel.Money {
	var sum kernel.Decimal
	for i := range o.Fills {
		f := &o.Fills[i]
		if o.Side == SideSell {
			sum = sum.Add(f.Cost().Amount()).Sub(f.Fee.Amount())
			continue
		}
		sum = sum.Add(f.Cost().Amount()).Add(f.Fee.Amount())
	}
	return kernel.NewMoney(sum, in)
}

// Filled returns how many units the fills have filled.
func (o *Order) Filled() kernel.Quantity {
	var q kernel.Quantity
	for j := range o.Fills {
		q = q.Add(o.Fills[j].Quantity)
	}
	return q
}

// Remaining returns how many units of the order are not filled, never less
// than none.
func (o *Order) Remaining() kernel.Quantity {
	left := o.Quantity.Sub(o.Filled())
	if left.Sign() < 0 {
		return kernel.Quantity{}
	}
	return left
}

// Fill books one fill of the order: a partial fill while units are left, the
// final fill when it fills the rest, and a late fill once the order is
// cancelled or filled, as a fill the broker made before a cancel took hold
// can be reported after the cancel's confirmation, or committed or reconciled
// since. The commit waits for every fill the cancel confirmed, so a fill after
// it is past the order (D-247). A fill is the broker's
// fact, so it is booked whatever its price or size; it returns the breaches
// it raises: one priced past the limit (a buy above it, a sale below it)
// raises fiefs.BreachPastLimit, and one for more units than are left, or,
// once the order is cancelled, whatever its state since, than are left of what
// its cancel confirmed filled, raises
// fiefs.BreachPastOrder and marks the order for the reconciler. A late fill
// within the confirmed quantity is normal and raises nothing. A fill whose ID
// is already booked changes nothing and comes back Repeated, or OtherFigures
// when it isn't the booked one (Contradicts). It fails only for
// a fill it cannot book: no ID, no units, no price, a negative fee or another
// currency.
func (o *Order) Fill(f *Fill) (Order, FillBooking, error) {
	if f.ID != "" && o.has(f.ID) {
		next := *o
		next.Fills = slices.Clone(o.Fills)
		differs := o.Contradicts(f)
		return next, FillBooking{Repeated: !differs, OtherFigures: differs}, nil
	}
	next, err := o.move(o.fillEvent(f))
	if err != nil {
		return Order{}, FillBooking{}, err
	}
	if err := o.checkFill(f); err != nil {
		return Order{}, FillBooking{}, err
	}
	var booking FillBooking
	if f.pastLimit(o.Side, o.Limit) {
		booking.Breaches = append(booking.Breaches, fiefs.BreachPastLimit)
	}
	if f.Quantity.Cmp(o.room()) > 0 {
		booking.Breaches = append(booking.Breaches, fiefs.BreachPastOrder)
		next.ForReconciler = true
	}
	next.Fills = append(next.Fills, *f)
	return next, booking, nil
}

// Cancel records the broker's confirmation that the rest of the working order
// is cancelled on the agent's request; c carries the cumulative filled
// quantity, and what tells it from a later one, which Correct takes. Only what it confirms unfilled is
// released (Unfilled); fills it confirmed and the broker has not reported yet
// are booked when they come (Pending). A confirmation of more units than the
// order had is the broker's fact, so it is accepted: it marks the order for
// the reconciler and returns fiefs.BreachPastOrder, which the gateway passes
// to fiefs.Fief.Raise to suspend the fief for a reconciliation mismatch. A
// negative filled quantity is refused with ErrInvalidConfirmation as invalid input:
// the broker adapter rejects such a confirmation at the boundary and raises an
// attention item, so the domain never sees one.
func (o *Order) Cancel(c *Confirmation) (Order, []fiefs.Breach, error) {
	return o.cancel(EventCancel, c)
}

// Kill records the broker's confirmation that a kill (D-245) cancelled the
// rest of the working order, as Cancel does.
func (o *Order) Kill(c *Confirmation) (Order, []fiefs.Breach, error) {
	return o.cancel(EventKill, c)
}

// Expire records the broker's confirmation that the rest of the working
// order is cancelled at its expiry, as Cancel does.
func (o *Order) Expire(c *Confirmation) (Order, []fiefs.Breach, error) {
	return o.cancel(EventExpire, c)
}

// Unfilled returns what a cancelled order's confirmation left unfilled, to
// release from its reservation (fiefs.Budget.ReleaseUnfilled): the units
// neither confirmed nor reported filled, and their notional at the limit
// price. It is nothing for an order that is not cancelled. It is for the cancel's
// first confirmation: what a later one releases on top is Corrected.Release.
func (o *Order) Unfilled() fiefs.Unfilled {
	var units kernel.Quantity
	if o.State == OrderCancelled {
		units = o.Quantity.Sub(larger(o.ConfirmedFilled, o.Filled()))
		if units.Sign() < 0 {
			units = kernel.Quantity{}
		}
	}
	return o.unfilled(units)
}

// Pending returns the units the confirmation of the order's cancel says are filled
// that the broker has not reported yet, counting no more than the order's
// quantity: what stays reserved until they are booked. A confirmation of more
// than the order had is the reconciler's to settle, and a fill past the
// order's quantity raises fiefs.BreachPastOrder. It is none for an order that
// was not cancelled, once the owner settled it at what is booked
// (SettleAtBooked), and once it is committed, as the commit waits for them,
// unless a later correction confirms more.
func (o *Order) Pending() kernel.Quantity {
	if o.Settled {
		return kernel.Quantity{}
	}
	return o.unreported()
}

// Confirmed says whether the order is confirmed done, cancelled, filled or
// reconciled, which a revoked fief's hand-over and a suspended fief's
// reactivation wait for (fiefs.Fief.HandOver, fiefs.Fief.ReapproveWith).
func (o *Order) Confirmed() bool {
	switch o.State {
	case OrderFilled, OrderCancelled, OrderCommitted, OrderReconciled:
		return true
	case OrderWorking, OrderPartiallyFilled:
		return false
	}
	return false
}

// Commit records that a filled or cancelled order's fills are booked to the
// ledger and the rest of its reservation released. A cancelled order whose
// confirmed fills are not all reported yet is refused with ErrFillsPending:
// its reservation stays held for them, as only what the broker confirms unfilled
// is released (D-249), so they are booked with no breach when they come, and the
// last of them lets the order commit, as do a correction by the broker (Correct)
// and the owner's settling (SettleAtBooked), and no timer. One cancelled with nothing filled is
// refused with ErrNothingFilled: it has nothing to commit, and its reservation is
// released (Intent.ReleaseCancelled).
func (o *Order) Commit() (Order, error) {
	next, err := o.move(EventCommit)
	if err != nil {
		return Order{}, err
	}
	if o.Pending().Sign() > 0 {
		return Order{}, ErrFillsPending
	}
	if o.Filled().IsZero() {
		return Order{}, ErrNothingFilled
	}
	return next, nil
}

// Reconcile records that a committed order's fills match the broker's.
func (o *Order) Reconcile() (Order, error) { return o.move(EventReconcile) }

// Contradicts says whether the order has a fill booked under f's ID with other
// figures: its units, what they cost or brought, or its fee. When the broker
// made it is no figure, as one report may say it more exactly than another.
func (o *Order) Contradicts(f *Fill) bool {
	return slices.ContainsFunc(o.Fills, func(b Fill) bool {
		return b.ID == f.ID && (!b.Quantity.Equal(f.Quantity) || !b.Cost().Equal(f.Cost()) || !b.Fee.Equal(f.Fee))
	})
}

// unreported returns the units the order's cancel confirmed filled, up to its
// quantity, that the broker has not reported, whether or not they are awaited.
func (o *Order) unreported() kernel.Quantity {
	left := smaller(o.ConfirmedFilled, o.Quantity).Sub(o.Filled())
	if left.Sign() < 0 {
		return kernel.Quantity{}
	}
	return left
}

// fillEvent is the event a fill is in the order's state: a partial or the final
// fill of a working order, and a late fill once it is cancelled or filled.
func (o *Order) fillEvent(f *Fill) Event {
	switch {
	case o.State != OrderWorking && o.State != OrderPartiallyFilled:
		return EventLateFill
	case f.Quantity.Cmp(o.Remaining()) >= 0:
		return EventFinalFill
	}
	return EventPartialFill
}

// room returns how many units the order can still be filled without a
// breach: what is left of it, or, once it is cancelled, what is left of what
// its cancel confirmed filled, after its commit or the owner's settling too. A filled order has nothing
// left, committed or not.
func (o *Order) room() kernel.Quantity {
	switch o.State {
	case OrderCancelled, OrderCommitted, OrderReconciled:
		return o.unreported()
	case OrderWorking, OrderPartiallyFilled, OrderFilled:
	}
	return o.Remaining()
}

// has says whether a fill with ID id is booked.
func (o *Order) has(id fiefs.FillID) bool {
	return slices.ContainsFunc(o.Fills, func(f Fill) bool { return f.ID == id })
}

// cancel records the broker's confirmation of a cancel on event, with the
// cumulative filled quantity it carries, which must not be negative. One below
// the units already reported marks the order for the reconciler; one above the
// order's quantity marks it too and returns fiefs.BreachPastOrder.
func (o *Order) cancel(event Event, c *Confirmation) (Order, []fiefs.Breach, error) {
	next, err := o.move(event)
	if err != nil {
		return Order{}, nil, err
	}
	if err := c.check(); err != nil {
		return Order{}, nil, err
	}
	next.ConfirmedFilled, next.Confirmations = c.Filled, []Confirmation{*c}
	if c.Filled.Cmp(o.Filled()) < 0 {
		next.ForReconciler = true
	}
	if c.Filled.Cmp(o.Quantity) > 0 {
		next.ForReconciler = true
		return next, []fiefs.Breach{fiefs.BreachPastOrder}, nil
	}
	return next, nil, nil
}

// checkFill checks that f can be booked against the order.
func (o *Order) checkFill(f *Fill) error {
	if f.ID == "" {
		return fmt.Errorf("%w: a fill needs the broker's execution ID", ErrInvalidFill)
	}
	if f.Quantity.Sign() <= 0 || f.Price.Sign() <= 0 || f.Fee.Sign() < 0 {
		return fmt.Errorf("%w: a fill needs a positive quantity and price and no negative fee", ErrInvalidFill)
	}
	if t := f.Total; !t.Currency().IsZero() && (t.Sign() <= 0 || !t.Currency().Equal(f.Price.Currency())) {
		return fmt.Errorf("%w: a fill's total is positive and in its price's currency", ErrInvalidFill)
	}
	if !f.Price.Currency().Equal(o.Limit.Currency()) || !f.Fee.Currency().Equal(o.Limit.Currency()) {
		return fmt.Errorf("%w: a fill is in the limit price's currency", ErrInvalidFill)
	}
	return nil
}

// move applies event to the order's state.
func (o *Order) move(event Event) (Order, error) {
	to, err := OrderTransition(o.State, event)
	if err != nil {
		return Order{}, err
	}
	next := *o
	next.Fills = slices.Clone(o.Fills)
	next.State = to
	return next, nil
}

// smaller returns the smaller of a and b.
func smaller(a, b kernel.Quantity) kernel.Quantity {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

// larger returns the larger of a and b.
func larger(a, b kernel.Quantity) kernel.Quantity {
	if a.Cmp(b) >= 0 {
		return a
	}
	return b
}
