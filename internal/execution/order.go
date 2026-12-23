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

// Fill is one execution against an order (glossary: Fill; P-26): its
// quantity, its price per unit, its fee and when the broker made it.
type Fill struct {
	Quantity kernel.Quantity
	Price    kernel.Money
	Fee      kernel.Money
	At       time.Time
}

// Cost returns what the fill's units cost, or bring for a sale, before its
// fee: its quantity times its price.
func (f *Fill) Cost() kernel.Money { return f.Price.Mul(f.Quantity.Decimal()) }

// Order is the broker order the gateway made of a routed intent (glossary:
// Order; P-26): the intent it was made of and its side, the broker's ID, the
// account, the quantity and the limit price, with where it is in the order's
// machine of P-25 (not decided) and its fills. It is a value: every method
// returns a new Order and leaves the old one as it was.
type Order struct {
	Intent   IntentID
	Side     Side
	BrokerID BrokerOrderID
	Account  ledger.AccountID
	Quantity kernel.Quantity
	Limit    kernel.Money

	State OrderState
	Fills []Fill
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

// Fill books one fill of the working order: a partial fill while units are
// left, the final fill when it fills the rest. A fill is the broker's fact,
// so it is booked whatever its price or size; it returns the breaches it
// raises, for the fief to book with it (fiefs.Purchase.Breaches): one priced
// past the limit (a buy above it, a sale below it) raises
// fiefs.BreachPastLimit, and one for more units than are left
// fiefs.BreachPastOrder. It fails only for a fill it cannot book: no units, no
// price, a negative fee or another currency.
func (o *Order) Fill(f *Fill) (Order, []fiefs.Breach, error) {
	event := EventPartialFill
	if f.Quantity.Cmp(o.Remaining()) >= 0 {
		event = EventFinalFill
	}
	next, err := o.move(event)
	if err != nil {
		return Order{}, nil, err
	}
	if err := o.checkFill(f); err != nil {
		return Order{}, nil, err
	}
	var breaches []fiefs.Breach
	beyond := f.Price.Amount().Cmp(o.Limit.Amount())
	if (o.Side == SideBuy && beyond > 0) || (o.Side == SideSell && beyond < 0) {
		breaches = append(breaches, fiefs.BreachPastLimit)
	}
	if f.Quantity.Cmp(o.Remaining()) > 0 {
		breaches = append(breaches, fiefs.BreachPastOrder)
	}
	next.Fills = append(next.Fills, *f)
	return next, breaches, nil
}

// Cancel records the broker's confirmation that the rest of the working order
// is cancelled on the agent's request.
func (o *Order) Cancel() (Order, error) { return o.move(EventCancel) }

// Kill records the broker's confirmation that a kill (P-17) cancelled the
// rest of the working order. Only what the broker confirms unfilled is
// released.
func (o *Order) Kill() (Order, error) { return o.move(EventKill) }

// Expire records the broker's confirmation that the rest of the working
// order is cancelled at its expiry.
func (o *Order) Expire() (Order, error) { return o.move(EventExpire) }

// Commit records that a filled or cancelled order's fills are booked to the
// ledger and the unfilled rest of its reservation released.
func (o *Order) Commit() (Order, error) { return o.move(EventCommit) }

// Reconcile records that a committed order's fills match the broker's.
func (o *Order) Reconcile() (Order, error) { return o.move(EventReconcile) }

// checkFill checks that f can be booked against the order.
func (o *Order) checkFill(f *Fill) error {
	if f.Quantity.Sign() <= 0 || f.Price.Sign() <= 0 || f.Fee.Sign() < 0 {
		return fmt.Errorf("%w: a fill needs a positive quantity and price and no negative fee", ErrInvalidFill)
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
