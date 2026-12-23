package execution

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors about an intent beyond its lifecycle's edges. None quotes an amount
// or a quantity (GR-12).
var (
	// ErrInvalidIntent reports an intent missing its ID, fief or instrument,
	// with a side that is neither buy nor sell, or with a quantity or limit
	// price that is not positive.
	ErrInvalidIntent = errors.New("invalid intent")
	// ErrDecisionMismatch reports a decision that does not fit the event: a
	// reservation without an allow or needs-approval naming it, a rejection
	// without a deny, or an auto-approval of an intent whose policy needs the
	// owner.
	ErrDecisionMismatch = errors.New("the policy decision does not allow this")
	// ErrInvalidOrder reports a broker order without its broker ID, or for
	// another quantity or limit price than the intent's.
	ErrInvalidOrder = errors.New("invalid order")
	// ErrInvalidFill reports a fill that is not positive, that is in another
	// currency, that fills more than the order has left, or whose price is
	// beyond the limit.
	ErrInvalidFill = errors.New("invalid fill")
)

// IntentID identifies an intent.
type IntentID string

// Side says whether an intent buys or sells.
type Side string

// The sides, a closed set.
const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// BrokerOrderID is the broker's own ID of an order.
type BrokerOrderID string

// Request is what an agent asks for when it submits an intent (P-26): the
// fief, the instrument, the side, the quantity and the limit price, every
// order being a limit order (P-11 (d)), and the thesis version it acts on. The
// other attributes P-26 lists, such as its time in force, invalidation
// conditions, source references and token, come with the code that uses them.
type Request struct {
	ID            IntentID
	Fief          fiefs.ID
	Instrument    ledger.Instrument
	Side          Side
	Quantity      kernel.Quantity
	Limit         kernel.Money
	ThesisVersion int
}

// Order is the broker order the gateway made of an approved intent
// (glossary: Order; P-26): the broker's ID, the account, the quantity and the
// limit price.
type Order struct {
	BrokerID BrokerOrderID
	Account  ledger.AccountID
	Quantity kernel.Quantity
	Limit    kernel.Money
}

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

// Intent is an agent's structured request to trade (glossary: Intent), with
// where it is in P-25's lifecycle (not decided): the policy decision on it,
// the broker order made of it and its fills. It is a value: every method
// returns a new Intent and leaves the old one as it was.
type Intent struct {
	Request

	State    State
	Decision PolicyDecision
	Order    Order
	Fills    []Fill
}

// Submit returns a submitted intent for r, which must name an ID, a fief and
// a valid instrument, buy or sell, and have a positive quantity and limit
// price.
func Submit(r *Request) (Intent, error) {
	switch {
	case r.ID == "" || r.Fief == "":
		return Intent{}, fmt.Errorf("%w: an intent names its ID and fief", ErrInvalidIntent)
	case r.Instrument.Validate() != nil:
		return Intent{}, fmt.Errorf("%w: %w", ErrInvalidIntent, r.Instrument.Validate())
	case r.Side != SideBuy && r.Side != SideSell:
		return Intent{}, fmt.Errorf("%w: the side is buy or sell", ErrInvalidIntent)
	case r.Quantity.Sign() <= 0 || r.Limit.Sign() <= 0 || r.Limit.Currency().IsZero():
		return Intent{}, fmt.Errorf("%w: a limit order needs a positive quantity and limit price", ErrInvalidIntent)
	}
	return Intent{Request: *r, State: StateSubmitted}, nil
}

// Notional returns the intent's quantity times its limit price: the most its
// units can cost, or the least they can bring.
func (i *Intent) Notional() kernel.Money { return i.Limit.Mul(i.Quantity.Decimal()) }

// ToReserve returns what the fief's lease reserves for the intent (P-13): for
// a buy its notional plus maxFee, the most its fills may charge, so every
// fill's cost and fee fit in the reservation; for a sell only maxFee, since
// selling held units needs no buying power. maxFee is in the limit price's
// currency.
func (i *Intent) ToReserve(maxFee kernel.Money) (kernel.Money, error) {
	if maxFee.Sign() < 0 {
		return kernel.Money{}, fmt.Errorf("%w: a negative fee", ErrInvalidIntent)
	}
	if i.Side == SideSell {
		if !maxFee.Currency().Equal(i.Limit.Currency()) {
			return kernel.Money{}, &kernel.CurrencyMismatchError{Left: i.Limit.Currency(), Right: maxFee.Currency()}
		}
		return maxFee, nil
	}
	total, err := i.Notional().Add(maxFee)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("reserving for intent %s: %w", i.ID, err)
	}
	return total, nil
}

// Filled returns how many units the fills have filled.
func (i *Intent) Filled() kernel.Quantity {
	var q kernel.Quantity
	for j := range i.Fills {
		q = q.Add(i.Fills[j].Quantity)
	}
	return q
}

// Remaining returns how many units of the intent are not filled.
func (i *Intent) Remaining() kernel.Quantity { return i.Quantity.Sub(i.Filled()) }

// Reject ends a submitted intent with the decision that denied it: a policy
// deny, or a deny naming the token, scope or lease rule that failed.
func (i *Intent) Reject(d *PolicyDecision) (Intent, error) {
	if err := d.validate(); err != nil {
		return Intent{}, err
	}
	if d.Outcome != OutcomeDeny {
		return Intent{}, fmt.Errorf("%w: a rejection needs a deny", ErrDecisionMismatch)
	}
	return i.decide(EventReject, d)
}

// Reserve records that the policy allowed the intent, or needs the owner for
// it, and that the lease reserved its notional under the decision's
// reservation (P-13).
func (i *Intent) Reserve(d *PolicyDecision) (Intent, error) {
	if err := d.validate(); err != nil {
		return Intent{}, err
	}
	if d.Outcome == OutcomeDeny || d.Reservation == "" {
		return Intent{}, fmt.Errorf("%w: a reservation needs an allow or a needs-approval naming it", ErrDecisionMismatch)
	}
	return i.decide(EventReserve, d)
}

// AwaitApproval sends a reserved intent to the owner, whose approval tier
// needs them.
func (i *Intent) AwaitApproval() (Intent, error) { return i.move(EventAwaitApproval) }

// AutoApprove routes a reserved intent that its approval tier lets through
// without the owner. An intent whose policy decision needs approval is
// refused with ErrDecisionMismatch.
func (i *Intent) AutoApprove() (Intent, error) {
	if i.Decision.Outcome == OutcomeNeedsApproval {
		return Intent{}, fmt.Errorf("%w: the policy needs the owner's approval", ErrDecisionMismatch)
	}
	return i.move(EventAutoApprove)
}

// Approve routes an intent the owner approved with a passkey.
func (i *Intent) Approve() (Intent, error) { return i.move(EventApprove) }

// Deny ends an intent the owner denied; its reservation is to release.
func (i *Intent) Deny() (Intent, error) { return i.move(EventDeny) }

// Expire ends an intent whose approval expired, or cancels its working order
// at its expiry.
func (i *Intent) Expire() (Intent, error) { return i.move(EventExpire) }

// Kill ends an intent awaiting approval, or cancels its working order, as a
// kill does (P-17).
func (i *Intent) Kill() (Intent, error) { return i.move(EventKill) }

// Cancel cancels the intent's working order on the agent's request.
func (i *Intent) Cancel() (Intent, error) { return i.move(EventCancel) }

// BrokerAccept records the broker's acceptance of the routed order, which
// must be for the intent's quantity and limit price.
func (i *Intent) BrokerAccept(o *Order) (Intent, error) {
	if o.BrokerID == "" || !o.Quantity.Equal(i.Quantity) || !o.Limit.Equal(i.Limit) {
		return Intent{}, fmt.Errorf("%w: the broker's order is not the intent's", ErrInvalidOrder)
	}
	next, err := i.move(EventBrokerAccept)
	if err != nil {
		return Intent{}, err
	}
	next.Order = *o
	return next, nil
}

// BrokerReject ends a routed intent the broker refused; its reservation is to
// release.
func (i *Intent) BrokerReject() (Intent, error) { return i.move(EventBrokerReject) }

// Fill records one fill of the working order: a partial fill while units are
// left, the final fill when it fills the rest. A fill must be positive, in the
// limit price's currency and within the limit (a buy at or below it, a sale at
// or above it), and never fill more than is left.
func (i *Intent) Fill(f *Fill) (Intent, error) {
	event := EventPartialFill
	if f.Quantity.Cmp(i.Remaining()) >= 0 {
		event = EventFinalFill
	}
	next, err := i.move(event)
	if err != nil {
		return Intent{}, err
	}
	if err := i.checkFill(f); err != nil {
		return Intent{}, err
	}
	if f.Quantity.Cmp(i.Remaining()) > 0 {
		return Intent{}, fmt.Errorf("%w: it fills more than the order has left", ErrInvalidFill)
	}
	next.Fills = append(next.Fills, *f)
	return next, nil
}

// Release ends a cancelled intent once its unfilled notional is released.
func (i *Intent) Release() (Intent, error) { return i.move(EventRelease) }

// Commit records that a filled intent's fills are booked to the ledger.
func (i *Intent) Commit() (Intent, error) { return i.move(EventCommit) }

// Reconcile records that a committed intent's fills match the broker's.
func (i *Intent) Reconcile() (Intent, error) { return i.move(EventReconcile) }

// checkFill checks f against the intent's limit price.
func (i *Intent) checkFill(f *Fill) error {
	if f.Quantity.Sign() <= 0 || f.Price.Sign() <= 0 || f.Fee.Sign() < 0 {
		return fmt.Errorf("%w: a fill needs a positive quantity and price and no negative fee", ErrInvalidFill)
	}
	if !f.Price.Currency().Equal(i.Limit.Currency()) || !f.Fee.Currency().Equal(i.Limit.Currency()) {
		return fmt.Errorf("%w: a fill is in the limit price's currency", ErrInvalidFill)
	}
	beyond := f.Price.Amount().Cmp(i.Limit.Amount())
	if (i.Side == SideBuy && beyond > 0) || (i.Side == SideSell && beyond < 0) {
		return fmt.Errorf("%w: its price is beyond the limit", ErrInvalidFill)
	}
	return nil
}

// decide applies event and records d.
func (i *Intent) decide(event Event, d *PolicyDecision) (Intent, error) {
	next, err := i.move(event)
	if err != nil {
		return Intent{}, err
	}
	next.Decision = *d
	next.Decision.Rules = slices.Clone(d.Rules)
	return next, nil
}

// move applies event to the intent's state.
func (i *Intent) move(event Event) (Intent, error) {
	to, err := Transition(i.State, event)
	if err != nil {
		return Intent{}, err
	}
	next := *i
	next.Fills = slices.Clone(i.Fills)
	next.State = to
	return next, nil
}
