package execution

import (
	"errors"
	"fmt"
	"slices"
	"strings"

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
	// ErrIntentText reports an intent of an agent's whose ID or symbol is no short plain
	// text (Request.CheckSent).
	ErrIntentText = errors.New("an intent's ID is 1 to 128 letters, digits, '.', '_' and '-', and starts with a letter or a digit, " +
		"and its symbol is 1 to 64 plain characters")
	// ErrOtherSymbol reports an intent that names an instrument by another symbol than those
	// OpenFief knows for its ISIN (Request.CheckInstrument).
	ErrOtherSymbol = errors.New("the symbol isn't one OpenFief knows for the instrument's ISIN")
	// ErrNoSymbol reports an intent for an instrument OpenFief knows no symbol for
	// (Request.CheckInstrument).
	ErrNoSymbol = errors.New("OpenFief knows no symbol for the instrument's ISIN, so it can't check the intent's")
	// ErrDecisionMismatch reports a decision that does not fit the event: a
	// reservation without an allow naming it, or a rejection without a deny.
	ErrDecisionMismatch = errors.New("the policy decision does not allow this")
	// ErrWrongFief reports a step taken with another fief than the intent's.
	ErrWrongFief = errors.New("the intent belongs to another fief")
	// ErrIntentMissing reports a lowered mode whose caller left out the intent
	// of one of the fief's open reservations.
	ErrIntentMissing = errors.New("an open reservation's intent is missing")
	// ErrIntentWaits reports a move out of manual while an intent still awaits
	// the owner, who may have placed its order by hand already.
	ErrIntentWaits = errors.New("an intent still awaits the owner, who may have placed it by hand")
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
	// ErrNothingFilled reports committing a cancelled order nothing of which is
	// filled: its reservation is released instead (Intent.ReleaseCancelled).
	ErrNothingFilled = errors.New("nothing of the cancelled order is filled")
	// ErrThesisVersion reports an intent written under a version of the thesis that its fief never
	// followed. It is an ErrInvalidIntent too.
	ErrThesisVersion = errors.New("the fief never followed that version of its thesis")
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
// order being a limit order (D-242), and the thesis version it acts on. It
// doesn't carry the fief's mode, which is read when the intent would route.
// The other attributes P-26 lists, such as its time in force, invalidation
// conditions and source references, come with the code that uses them.
type Request struct {
	ID            IntentID
	Fief          fiefs.ID
	Instrument    ledger.Instrument
	Side          Side
	Quantity      kernel.Quantity
	Limit         kernel.Money
	ThesisVersion int
}

// maxSymbol is how many bytes the symbol of an agent's intent may have.
const maxSymbol = 64

// CheckSent fails with ErrIntentText, and ErrInvalidIntent, unless the texts an agent chose
// are short and plain: the ID is one of a record (kernel.IsRecordID), and the symbol has at
// most maxSymbol printable ASCII characters, with no space at either end. The owner reads
// them on pages, in the audit log and in what they sign, so none can be too long or show as
// something it isn't. A plain symbol can still be a message, or another company's:
// CheckInstrument refuses those. An intent stored with others before stays as it is.
func (r *Request) CheckSent() error {
	s := r.Instrument.Symbol
	odd := s == "" || len(s) > maxSymbol || strings.TrimSpace(s) != s || strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c > '~' })
	if odd || !kernel.IsRecordID(string(r.ID)) {
		return fmt.Errorf("%w: %w", ErrInvalidIntent, ErrIntentText)
	}
	return nil
}

// CheckInstrument fails with ErrInvalidIntent, and why, unless OpenFief itself calls the
// intent's instrument by the symbol the agent sent: known are the symbols it knows for the
// ISIN, which no agent may have a say in. The owner approves an order, or places it by hand,
// under that name. What the fief holds needs none, so that it can always be sold: it was
// bought under a symbol that was checked.
func (r *Request) CheckInstrument(known []string, f *fiefs.Fief) error {
	switch {
	case slices.Contains(known, r.Instrument.Symbol) || f.Budget.Units(r.Instrument).Sign() > 0:
		return nil
	case len(known) == 0:
		return fmt.Errorf("%w: %w", ErrInvalidIntent, ErrNoSymbol)
	default:
		return fmt.Errorf("%w: %w", ErrInvalidIntent, ErrOtherSymbol)
	}
}

// Origin says who an intent comes from.
type Origin string

// The origins, a closed set.
const (
	// OriginAgent: the fief's agent submitted it, so the fief's mode gives it
	// its path.
	OriginAgent Origin = "agent"
	// OriginSellAll: it is an exit of the owner's sell-all (SellAll), which
	// the fief's mode doesn't apply to.
	OriginSellAll Origin = "sell_all"
)

// Intent is an agent's structured request to trade (glossary: Intent), with
// where it is in the intent's machine of D-249 and the policy
// decision on it. Once routed, its Order carries on. It is a value: every
// method returns a new Intent and leaves the old one as it was.
//
// An intent never holds its fief's mode. Every step towards an order, Reserve,
// AwaitApproval, AutoApprove, Approve and PlaceByHand, takes the fief itself
// and reads its mode then, so none can be routed under a mode it no longer
// has, nor by a caller that forgot to ask. The steps that end an intent take
// no fief: they always go through.
type Intent struct {
	Request

	// Origin is who the intent comes from. Anything but OriginSellAll follows
	// the fief's mode.
	Origin Origin
	State  State
	// Route is how the intent was routed, empty until it is.
	Route Route
	// Decision is the policy's decision when the intent was submitted, which
	// names its reservation.
	Decision PolicyDecision
	// RoutingDecision is the policy's second decision, made when the owner
	// approved the intent (Approve): an allow for one that was routed, or the
	// deny, naming its rules, that released it. It is empty for any other.
	RoutingDecision PolicyDecision
}

// ApprovalOutcome is what came of the owner's approval of an intent.
type ApprovalOutcome string

// The outcomes of an approval, a closed set.
const (
	// ApprovalRouted: every rule still allows the intent, and it is routed.
	ApprovalRouted ApprovalOutcome = "routed"
	// ApprovalDenied: a rule denies the intent now. It is released, and its
	// reservation is to release.
	ApprovalDenied ApprovalOutcome = "denied"
	// ApprovalNotTaken: a rule couldn't be checked for want of data. The intent
	// keeps waiting with its reservation, and the owner has to approve it again.
	ApprovalNotTaken ApprovalOutcome = "not_taken"
)

// ApprovalResult is what Intent.Approve did: its outcome, and the intent after it.
// The intent's RoutingDecision has the second decision for a routed or a denied
// one, whose rules the agent and the owner are told. Missing has, for an approval
// not taken, each rule that couldn't be checked and the data it lacked, for the
// screen to show.
type ApprovalResult struct {
	Outcome ApprovalOutcome
	Intent  Intent
	Missing []Missing
}

// Submit returns a submitted intent of the agent of the fief f for r, which
// must name an ID, f and a valid instrument, buy or sell, and have a positive
// quantity and limit price. Only an active fief's intents are accepted
// (D-239), or Submit fails with fiefs.ErrNotActive. A fief in draft_only mode
// submits no intent (D-249): its agent writes up what it would do, outside
// this machine, and Submit fails with fiefs.ErrDraftOnly.
func Submit(r *Request, f *fiefs.Fief) (Intent, error) {
	if err := r.CheckSent(); err != nil {
		return Intent{}, err
	}
	i, err := newIntent(r, OriginAgent)
	if err != nil {
		return Intent{}, err
	}
	mode, err := i.modeIn(f)
	if err != nil {
		return Intent{}, err
	}
	switch {
	case !mode.Valid():
		return Intent{}, fmt.Errorf("%w: the fief's mode is one of the four", ErrInvalidIntent)
	case mode == fiefs.ModeDraftOnly:
		return Intent{}, fmt.Errorf("%w: in draft_only mode no intent is submitted", fiefs.ErrDraftOnly)
	}
	return i, nil
}

// newIntent returns a submitted intent of origin for r, checked as Submit
// says.
func newIntent(r *Request, origin Origin) (Intent, error) {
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
	return Intent{Request: *r, Origin: origin, State: StateSubmitted}, nil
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
	return i.decide("", EventReject, d)
}

// Reserve records that the policy allowed the intent, and that the lease
// reserved its notional under the decision's reservation (D-241). f is the intent's fief as it is now.
func (i *Intent) Reserve(d *PolicyDecision, f *fiefs.Fief) (Intent, error) {
	if err := d.validate(); err != nil {
		return Intent{}, err
	}
	if d.Outcome != OutcomeAllow || d.Reservation == "" {
		return Intent{}, fmt.Errorf("%w: a reservation needs an allow naming it", ErrDecisionMismatch)
	}
	mode, err := i.modeIn(f)
	if err != nil {
		return Intent{}, err
	}
	return i.decide(mode, EventReserve, d)
}

// AwaitApproval sends a reserved intent to the owner, as approve_each and
// manual mode always do and no other mode does. In manual mode the owner is
// shown its order to place by hand. f is the intent's fief as it is now.
func (i *Intent) AwaitApproval(f *fiefs.Fief) (Intent, error) {
	return i.moveIn(f, EventAwaitApproval, "")
}

// AutoApprove routes a reserved intent whose fief f is in autotrade mode now,
// within the lease and the rules, without the owner. The rules aren't checked
// again, as it hasn't waited: its decision was just made. One of a fief in any
// other mode is refused with a *TransitionError, and one of a fief that isn't
// active with fiefs.ErrNotActive.
func (i *Intent) AutoApprove(f *fiefs.Fief) (Intent, error) {
	return i.moveIn(f, EventAutoApprove, RouteBroker)
}

// Approve takes the owner's passkey approval of an awaiting intent, whose fief
// s.Fief is in approve_each mode now, or in autotrade since the mode was raised
// while the intent awaited the owner: a raise never routes it for them (D-268).
//
// The intent has waited, so p, the fief's policy, checks it once more on s, the
// state as it is now (D-277, Policy.EvaluateAtRouting). What came of it is the
// result's outcome: ApprovalRouted when every rule allows it, and it routes at
// once; ApprovalDenied when a rule denies it, on the edge an awaiting intent denied
// by its owner takes; or ApprovalNotTaken when none denies and one can't be
// checked for want of data. The approval then has no effect, and the owner approves
// again later. An evaluation that fails is an error, with nothing changed either.
func (i *Intent) Approve(p *Policy, s *RuleState) (ApprovalResult, error) {
	if s == nil {
		return ApprovalResult{}, fmt.Errorf("%w: no state to evaluate", ErrInvalidDecision)
	}
	next, err := i.moveIn(s.Fief, EventApprove, RouteBroker)
	if err != nil {
		return ApprovalResult{}, err
	}
	d, missing, err := p.EvaluateAtRouting(i, s)
	if err != nil {
		return ApprovalResult{}, err
	}
	if len(missing) > 0 {
		return ApprovalResult{Outcome: ApprovalNotTaken, Intent: *i, Missing: missing}, nil
	}
	outcome := ApprovalRouted
	if d.Outcome == OutcomeDeny {
		outcome = ApprovalDenied
		if next, err = i.Deny(); err != nil {
			return ApprovalResult{}, err
		}
	}
	next.RoutingDecision = d
	return ApprovalResult{Outcome: outcome, Intent: next}, nil
}

// PlaceByHand records that the owner placed an awaiting intent's order by hand
// at the institution, its fief f being in manual mode now, or the intent being
// a sell-all's of an account with no trading connection, whatever f's mode:
// it is routed, and its order starts once it is handed in (HandIn). Its
// reservation stays until then.
//
// The rules don't check it again here: the order is at the institution already, so
// a deny would only release the reservation its fills need. A screen that shows an
// awaiting intent to place can ask Policy.EvaluateAtRouting first, as a warning.
func (i *Intent) PlaceByHand(f *fiefs.Fief) (Intent, error) {
	return i.moveIn(f, EventPlaceByHand, RouteByHand)
}

// Deny ends an intent the owner denied, or in manual mode dismissed without
// placing it; its reservation is to release. One the rules deny when the owner
// approves it ends the same way (Approve), with a RoutingDecision that says so.
func (i *Intent) Deny() (Intent, error) { return i.move("", EventDeny) }

// Expire ends an intent whose approval expired, or that expired before it
// was routed; its reservation is released outright. A routed intent's
// expiry cancels its order: CancelBeforeAccept, or Order.Expire.
func (i *Intent) Expire() (Intent, error) { return i.move("", EventExpire) }

// RuleAgentReplaced names the rule that an agent's order goes out only while the install of the
// agent that sent it is there and has the fief (D-307).
const RuleAgentReplaced RuleID = "agent.replaced"

// RuleAgentEval names the rule that an agent's order goes out only while the version that the
// agent runs has passed the agent eval (D-256).
const RuleAgentEval RuleID = "agent.eval"

// AgentUnfit ends an intent that isn't routed yet and whose agent may send no order by the rule by
// now: RuleAgentReplaced or RuleAgentEval. It ends as one that expired, never as one the owner
// denied, with a RoutingDecision that names the rule, by the rules it was judged by first: none of
// them is asked.
func (i *Intent) AgentUnfit(rule RuleID) (Intent, error) {
	next, err := i.Expire()
	if err != nil {
		return Intent{}, err
	}
	next.RoutingDecision, err = NewPolicyDecision(OutcomeDeny, i.Decision.PolicyVersion, rule)
	return next, err
}

// Withdraw ends an intent its agent withdrew before it was routed; its
// reservation is released outright. A routed intent's withdrawal cancels its
// order: CancelBeforeAccept, or Order.Cancel.
func (i *Intent) Withdraw() (Intent, error) { return i.move("", EventCancel) }

// Kill ends an intent awaiting approval or not yet routed, as a kill does
// (D-245); its reservation is released outright. A routed intent's kill
// cancels its order: CancelBeforeAccept, or Order.Kill.
func (i *Intent) Kill() (Intent, error) { return i.move("", EventKill) }

// BrokerReject ends a routed intent the broker refused; its reservation is
// released outright.
func (i *Intent) BrokerReject() (Intent, error) { return i.move("", EventBrokerReject) }

// ReleaseCancelled ends a routed intent whose order o is cancelled with nothing
// filled (D-249): there is nothing to commit, so the intent is released, as one
// the broker rejected is, and the caller releases the whole reservation
// (fiefs.Budget.Release). The order stays cancelled, which is confirmed done
// (Order.Confirmed). A fill the broker still reports for it is booked by
// Order.Fill, past the order, and the order is then committed.
//
// It fails with ErrFillsPending while the broker confirmed fills it has not
// reported, and with ErrInvalidOrder for an order that is not the intent's, not
// cancelled, or filled in part, which is committed instead (Order.Commit).
func (i *Intent) ReleaseCancelled(o *Order) (Intent, error) {
	next, err := i.move("", EventNothingFilled)
	switch {
	case err != nil:
		return Intent{}, err
	case o.Intent != i.ID || o.State != OrderCancelled || !o.Filled().IsZero():
		return Intent{}, fmt.Errorf("%w: not the intent's order, cancelled with nothing filled", ErrInvalidOrder)
	case o.Pending().Sign() > 0:
		return Intent{}, ErrFillsPending
	}
	return next, nil
}

// Accept returns the working order the broker accepted for a routed intent,
// which must be for the intent's quantity and limit price (D-249's link from
// the intent's machine to the order's).
func (i *Intent) Accept(o *Order) (Order, error) {
	if o.BrokerID == "" || !o.Quantity.Equal(i.Quantity) || !o.Limit.Equal(i.Limit) {
		return Order{}, fmt.Errorf("%w: the broker's order is not the intent's", ErrInvalidOrder)
	}
	return i.start(EventBrokerAccept, o)
}

// HandIn returns the working order of an intent the owner placed by hand,
// whatever its fief's mode became since: the order under the ID its import
// gives it, for the intent's quantity and limit price, whose fills, handed
// in, are booked against the intent's reservation as a routed order's are.
// Which imported transaction is the order is HandBook.Match's to say (D-291).
func (i *Intent) HandIn(o *Order) (Order, error) {
	if o.BrokerID == "" || !o.Quantity.Equal(i.Quantity) || !o.Limit.Equal(i.Limit) {
		return Order{}, fmt.Errorf("%w: the imported order is not the intent's", ErrInvalidOrder)
	}
	return i.start(EventHandIn, o)
}

// PlacedAfterAll returns an intent that ended while it waited for the owner, once they said that
// they had placed its order by hand all the same (D-291). It stays released: its reservation is
// gone, so its fill is booked with the breaches that calls for (Fill).
func (i *Intent) PlacedAfterAll() (Intent, error) {
	if i.State != StateReleased || i.Route != "" {
		return Intent{}, &TransitionError{Route: i.Route, From: i.State, Event: EventPlaceByHand}
	}
	next := *i
	next.Route = RouteByHand
	return next, nil
}

// CancelBeforeAccept returns the cancelled order of a routed intent whose kill,
// expiry or withdrawal by its agent (event) was confirmed, as c, before the broker
// accepted the order.
// Nothing is filled, so the whole reservation is released (ReleaseCancelled). Any
// other event is refused with a *TransitionError, and a c that confirms units
// filled with ErrInvalidConfirmation: those prove the broker accepted the order, so
// the caller takes the acceptance first (Accept) and then the cancel.
func (i *Intent) CancelBeforeAccept(event Event, c *Confirmation) (Order, error) {
	if event != EventKill && event != EventExpire && event != EventCancel {
		return Order{}, &TransitionError{Route: i.Route, From: i.State, Event: event}
	}
	if err := c.check(); err != nil {
		return Order{}, err
	}
	if !c.Filled.IsZero() {
		return Order{}, fmt.Errorf("%w: an order never accepted has nothing filled", ErrInvalidConfirmation)
	}
	return i.start(event, &Order{Quantity: i.Quantity, Limit: i.Limit, Confirmations: []Confirmation{*c}})
}

// Fill books a fill the broker reports for an intent that has no order yet, and
// returns the order that takes it. A fill is always booked (D-247), so it isn't
// refused for arriving out of turn. o is the broker's order the fill names, as
// Accept and HandIn take it; once the intent has an order, Order.Fill books its
// fills.
//
// A routed intent's fill arrived before the broker's acceptance, or before the
// owner handed in the order they placed by hand. It proves the order is at the
// broker, so the order starts as Accept or HandIn starts it and takes the fill,
// which raises no breach by that alone. The acceptance that follows starts no
// second order: the caller keeps this one.
//
// An intent the broker rejected has released its reservation, and the broker
// filled its order all the same. The order starts cancelled with nothing
// confirmed filled, so the fill raises fiefs.BreachPastOrder and marks it for
// the reconciler, and the fief books it with fiefs.BreachPastReservation.
//
// An intent never routed has no order the broker could fill: the fill comes
// back Unexplained, with no order and nothing booked. A fill that is none, or
// an order that isn't the intent's, stays an error.
func (i *Intent) Fill(o *Order, f *Fill) (Order, FillBooking, error) {
	if i.Route == "" {
		if err := (&Order{Limit: i.Limit}).checkFill(f); err != nil {
			return Order{}, FillBooking{}, err
		}
		return Order{}, FillBooking{Unexplained: true}, nil
	}
	started, err := i.startFilled(o)
	if err != nil {
		return Order{}, FillBooking{}, err
	}
	return started.Fill(f)
}

// startFilled returns the order that takes the fill of a routed intent, or of
// one the broker rejected since (Fill).
func (i *Intent) startFilled(o *Order) (Order, error) {
	routed := *i
	routed.State = StateRouted
	accept := routed.Accept
	if i.Route == RouteByHand {
		accept = routed.HandIn
	}
	started, err := accept(o)
	if err != nil {
		return Order{}, err
	}
	if i.State != StateRouted {
		started.State = OrderCancelled
	}
	return started, nil
}

// start returns the order the intent starts on event.
func (i *Intent) start(event Event, o *Order) (Order, error) {
	if i.State != StateRouted {
		return Order{}, &TransitionError{Route: i.Route, From: i.State, Event: event}
	}
	state, err := OrderStart(i.Route, event)
	if err != nil {
		return Order{}, err
	}
	out := *o
	out.Intent, out.Side, out.State, out.Fills = i.ID, i.Side, state, nil
	return out, nil
}

// decide applies event under mode and records d.
func (i *Intent) decide(mode fiefs.Mode, event Event, d *PolicyDecision) (Intent, error) {
	next, err := i.move(mode, event)
	if err != nil {
		return Intent{}, err
	}
	next.Decision = *d
	next.Decision.Rules = slices.Clone(d.Rules)
	return next, nil
}

// modeIn returns the mode that gives the intent its path now: its fief f's,
// which must be active, the only state its agent's intents are accepted in
// (D-239). A sell-all's intent isn't the agent's, so neither f's mode nor its
// state applies: one that awaits the owner is one of an account with no
// trading connection (SellAll), and takes the manual path.
func (i *Intent) modeIn(f *fiefs.Fief) (fiefs.Mode, error) {
	switch {
	case f == nil || f.ID != i.Fief:
		return "", ErrWrongFief
	case i.Origin == OriginSellAll:
		return fiefs.ModeManual, nil
	case f.State != fiefs.StateActive:
		return "", fmt.Errorf("%w: %s", fiefs.ErrNotActive, f.State)
	}
	return f.Mode, nil
}

// moveIn applies event under the mode the fief f has now, and records the
// route if the event routes the intent.
func (i *Intent) moveIn(f *fiefs.Fief, event Event, route Route) (Intent, error) {
	mode, err := i.modeIn(f)
	if err != nil {
		return Intent{}, err
	}
	next, err := i.move(mode, event)
	if err != nil {
		return Intent{}, err
	}
	next.Route = route
	return next, nil
}

// move applies event to the intent's state under mode, empty for an event no
// mode changes.
func (i *Intent) move(mode fiefs.Mode, event Event) (Intent, error) {
	to, err := Transition(mode, i.State, event)
	if err != nil {
		return Intent{}, err
	}
	next := *i
	next.Decision.Rules = slices.Clone(i.Decision.Rules)
	next.RoutingDecision.Rules = slices.Clone(i.RoutingDecision.Rules)
	next.State = to
	return next, nil
}
