package execution

import (
	"errors"
	"fmt"
	"slices"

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
	// ErrInvalidFill reports a fill that cannot be booked: one without the
	// broker's execution ID, of no units or no price, with a negative fee, or
	// in another currency. A fill past the limit or the order's remaining
	// units is booked with a breach instead.
	ErrInvalidFill = errors.New("invalid fill")
	// ErrFillsPending reports committing a cancelled order whose cancel
	// confirmed fills the broker has not reported yet.
	ErrFillsPending = errors.New("the order's confirmed fills are not all booked")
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

// Request is what an agent asks for when it submits an intent (P-26): the
// fief, the instrument, the side, the quantity and the limit price, every
// order being a limit order (D-242), and the thesis version it acts on,
// with the fief's mode when it was submitted, which gives the intent its path
// (Transition) for good: a mode lowered later governs the intents submitted
// after it. The
// other attributes P-26 lists, such as its time in force, invalidation
// conditions and source references, come with the code that uses them.
type Request struct {
	ID            IntentID
	Fief          fiefs.ID
	Instrument    ledger.Instrument
	Side          Side
	Quantity      kernel.Quantity
	Limit         kernel.Money
	ThesisVersion int
	Mode          fiefs.Mode
}

// Intent is an agent's structured request to trade (glossary: Intent), with
// where it is in the intent's machine of D-249 and the policy
// decision on it. Once routed, its Order carries on. It is a value: every
// method returns a new Intent and leaves the old one as it was.
type Intent struct {
	Request

	State    State
	Decision PolicyDecision
}

// Submit returns a submitted intent for r, which must name an ID, a fief and
// a valid instrument, buy or sell, one of the fief modes, and have a positive
// quantity and limit price. A fief in draft_only mode submits no intent
// (D-249): its agent writes up what it would do, outside this machine, and
// Submit fails with fiefs.ErrDraftOnly.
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
	if err := checkMode(r.Mode); err != nil {
		return Intent{}, err
	}
	return Intent{Request: *r, State: StateSubmitted}, nil
}

// checkMode fails for a mode outside the set, and for draft_only, in which no
// intent is submitted.
func checkMode(m fiefs.Mode) error {
	switch {
	case !m.Valid():
		return fmt.Errorf("%w: the fief's mode is one of the four", ErrInvalidIntent)
	case m == fiefs.ModeDraftOnly:
		return fmt.Errorf("%w: in draft_only mode no intent is submitted", fiefs.ErrDraftOnly)
	}
	return nil
}

// Notional returns the intent's quantity times its limit price: the most its
// units can cost, or the least they can bring.
func (i *Intent) Notional() kernel.Money { return i.Limit.Mul(i.Quantity.Decimal()) }

// ToReserve returns what the fief's lease reserves for a buy (D-241): its units
// at its limit price and maxFee, the fee the agent expects its fills to
// charge. maxFee is in the limit price's currency. It is a label: the lease
// reserves the larger of it and its fee schedule's fee for the units at the
// limit, and adds the exit-fee reserve of the units, which its fee schedule
// estimates (fiefs.Budget.Reserve). A sale reserves through
// ToReserveSale.
func (i *Intent) ToReserve(maxFee kernel.Money) (fiefs.BuyReservation, error) {
	if i.Side != SideBuy {
		return fiefs.BuyReservation{}, fmt.Errorf("%w: a sale reserves through ToReserveSale", ErrInvalidIntent)
	}
	if maxFee.Sign() < 0 {
		return fiefs.BuyReservation{}, fmt.Errorf("%w: a negative fee", ErrInvalidIntent)
	}
	if !maxFee.Currency().Equal(i.Limit.Currency()) {
		return fiefs.BuyReservation{}, &kernel.CurrencyMismatchError{Left: i.Limit.Currency(), Right: maxFee.Currency()}
	}
	return fiefs.BuyReservation{Instrument: i.Instrument, Units: i.Quantity, Limit: i.Limit, Fee: maxFee}, nil
}

// ToReserveSale returns what the fief's lease reserves for a sale (D-241): the
// units it sells, so no other sale sells them, each bringing at least the
// limit price, and maxFee, the fee the agent expects its fills to charge. The
// lease takes the larger of that and its fee schedule's fee, pays it from the
// exit-fee reserve of the units first, and refuses a split exit whose fee
// beyond that reserve is more than what is available
// (fiefs.Budget.ReserveSale).
func (i *Intent) ToReserveSale(maxFee kernel.Money) (fiefs.SaleReservation, error) {
	if i.Side != SideSell {
		return fiefs.SaleReservation{}, fmt.Errorf("%w: a buy reserves through ToReserve", ErrInvalidIntent)
	}
	if maxFee.Sign() < 0 {
		return fiefs.SaleReservation{}, fmt.Errorf("%w: a negative fee", ErrInvalidIntent)
	}
	if !maxFee.Currency().Equal(i.Limit.Currency()) {
		return fiefs.SaleReservation{}, &kernel.CurrencyMismatchError{Left: i.Limit.Currency(), Right: maxFee.Currency()}
	}
	return fiefs.SaleReservation{Instrument: i.Instrument, Units: i.Quantity, Limit: i.Limit, Fee: maxFee}, nil
}

// Reject ends a submitted intent with the decision that denied it: a policy
// deny, or a deny naming the scope or lease rule that failed.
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
// reservation (D-241).
func (i *Intent) Reserve(d *PolicyDecision) (Intent, error) {
	if err := d.validate(); err != nil {
		return Intent{}, err
	}
	if d.Outcome == OutcomeDeny || d.Reservation == "" {
		return Intent{}, fmt.Errorf("%w: a reservation needs an allow or a needs-approval naming it", ErrDecisionMismatch)
	}
	return i.decide(EventReserve, d)
}

// AwaitApproval sends a reserved intent to the owner, as approve_each and
// manual mode always do, and autotrade mode does when the policy needs the
// owner. In manual mode the owner is shown its order to place by hand.
func (i *Intent) AwaitApproval() (Intent, error) { return i.move(EventAwaitApproval) }

// AutoApprove routes a reserved intent of a fief in autotrade mode, within
// the lease and the rules, without the owner. An intent whose policy
// decision needs approval is refused with ErrDecisionMismatch, and one of a
// fief in any other mode with a *TransitionError.
func (i *Intent) AutoApprove() (Intent, error) {
	if i.Decision.Outcome == OutcomeNeedsApproval {
		return Intent{}, fmt.Errorf("%w: the policy needs the owner's approval", ErrDecisionMismatch)
	}
	return i.move(EventAutoApprove)
}

// Approve routes an intent the owner approved with a passkey, in
// approve_each or autotrade mode.
func (i *Intent) Approve() (Intent, error) { return i.move(EventApprove) }

// PlaceByHand records that the owner placed a manual-mode intent's order by
// hand at the institution: it is routed, and its order starts once it is
// handed in (HandIn). Its reservation stays until then.
func (i *Intent) PlaceByHand() (Intent, error) { return i.move(EventPlaceByHand) }

// Deny ends an intent the owner denied, or in manual mode dismissed without
// placing it; its reservation is to release.
func (i *Intent) Deny() (Intent, error) { return i.move(EventDeny) }

// Expire ends an intent whose approval expired, or that expired before it
// was routed; its reservation is released outright. A routed intent's
// expiry cancels its order: CancelBeforeAccept, or Order.Expire.
func (i *Intent) Expire() (Intent, error) { return i.move(EventExpire) }

// Kill ends an intent awaiting approval or not yet routed, as a kill does
// (D-245); its reservation is released outright. A routed intent's kill
// cancels its order: CancelBeforeAccept, or Order.Kill.
func (i *Intent) Kill() (Intent, error) { return i.move(EventKill) }

// BrokerReject ends a routed intent the broker refused; its reservation is
// released outright.
func (i *Intent) BrokerReject() (Intent, error) { return i.move(EventBrokerReject) }

// Accept returns the working order the broker accepted for a routed intent,
// which must be for the intent's quantity and limit price (D-249's link from
// the intent's machine to the order's).
func (i *Intent) Accept(o *Order) (Order, error) {
	if o.BrokerID == "" || !o.Quantity.Equal(i.Quantity) || !o.Limit.Equal(i.Limit) {
		return Order{}, fmt.Errorf("%w: the broker's order is not the intent's", ErrInvalidOrder)
	}
	return i.start(EventBrokerAccept, o)
}

// HandIn returns the working order of a routed intent of a fief in manual
// mode, which the owner placed by hand: the order under the ID its import
// gives it, for the intent's quantity and limit price, whose fills, handed
// in, are booked against the intent's reservation as a routed order's are.
// Which imported transaction is the order is decided outside this package,
// and how is not decided (P-70): nothing here matches.
func (i *Intent) HandIn(o *Order) (Order, error) {
	if o.BrokerID == "" || !o.Quantity.Equal(i.Quantity) || !o.Limit.Equal(i.Limit) {
		return Order{}, fmt.Errorf("%w: the imported order is not the intent's", ErrInvalidOrder)
	}
	return i.start(EventHandIn, o)
}

// CancelBeforeAccept returns the cancelled order of a routed intent whose kill
// or expiry (event) the broker confirmed before it accepted the order. Nothing
// is filled, so committing it releases the whole reservation.
func (i *Intent) CancelBeforeAccept(event Event) (Order, error) {
	return i.start(event, &Order{Quantity: i.Quantity, Limit: i.Limit})
}

// start returns the order the intent starts on event.
func (i *Intent) start(event Event, o *Order) (Order, error) {
	if i.State != StateRouted {
		return Order{}, &TransitionError{Mode: i.Mode, From: i.State, Event: event}
	}
	state, err := OrderStart(i.Mode, event)
	if err != nil {
		return Order{}, err
	}
	out := *o
	out.Intent, out.Side, out.State, out.Fills = i.ID, i.Side, state, nil
	return out, nil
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
	to, err := Transition(i.Mode, i.State, event)
	if err != nil {
		return Intent{}, err
	}
	next := *i
	next.Decision.Rules = slices.Clone(i.Decision.Rules)
	next.State = to
	return next, nil
}
