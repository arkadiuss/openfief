package execution

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ErrTransition reports an event that the intent's or the order's lifecycle
// (D-249) does not allow in its state. The error is a *TransitionError or an
// *OrderTransitionError.
var ErrTransition = errors.New("transition not allowed by the intent or order lifecycle")

// D-249 is two machines linked by the order: the intent's, from
// its submission until it is routed to the broker or its reservation is
// released, and the order's, from the broker's answer until its fills are
// reconciled. A routed intent's order starts working when the broker accepts
// it, or starts cancelled when a kill, an expiry or its agent's withdrawal is
// confirmed before the
// broker accepted it (OrderStart). A cancelled or filled order still takes a
// late fill, which the broker made before its cancel took hold or reports
// after its final fill.
//
// The intent's path depends on its fief's mode (fiefs.Mode, D-235, D-249),
// which the intent doesn't carry: it is read when a step is taken. In
// draft_only no intent is submitted, and one left from a higher mode is
// released; in approve_each and manual a reserved intent awaits the owner, who
// approves it with a passkey, when the rules check it once more (D-277), or, in manual, places its order by hand at an
// institution OpenFief has no trading connection to, and the order, handed in
// with its fills, starts working; in autotrade a reserved one is routed
// straight away. How an intent was routed (Route) is a fact, which no later
// mode changes.

// State is where an intent is in its lifecycle, the first of D-249's two
// machines.
type State string

// The states of the intent's machine, a closed set.
const (
	// StateSubmitted: the agent called the submit-intent tool.
	StateSubmitted State = "submitted"
	// StateRejected: the intent was outside the fief's scope, the policy denied
	// the intent, or the lease could not reserve it. Final.
	StateRejected State = "rejected"
	// StateReserved: the policy allowed the intent and the lease reserved it
	// (D-241).
	StateReserved State = "reserved"
	// StateAwaitingApproval: the intent awaits the owner: their passkey
	// approval in approve_each mode, and their placing its order by hand in
	// manual mode. It is reached in those two alone, and an intent stays in it
	// when the mode is raised to autotrade.
	StateAwaitingApproval State = "awaiting_approval"
	// StateReleased: the reservation is released outright, before any order
	// reached the broker; nothing more happens. Final.
	StateReleased State = "released"
	// StateRouted: the order is sent to the broker, or in manual mode placed
	// by hand. The order's machine takes over once the broker accepts it, or
	// the order placed by hand is handed in, or its cancel is
	// confirmed; a broker rejection releases the reservation.
	StateRouted State = "routed"
)

// States returns every state of the intent's machine, in D-249's order.
func States() []State {
	return []State{StateSubmitted, StateRejected, StateReserved, StateAwaitingApproval, StateReleased, StateRouted}
}

// Route is how a routed intent's order reaches the institution. It is recorded
// when the intent is routed and stays, whatever the fief's mode becomes.
type Route string

// The routes, a closed set.
const (
	// RouteBroker: the gateway sends the order to the broker.
	RouteBroker Route = "broker"
	// RouteByHand: the owner placed the order by hand.
	RouteByHand Route = "by_hand"
)

// Routes returns every route.
func Routes() []Route { return []Route{RouteBroker, RouteByHand} }

// Final says whether no event leaves s: rejected and released.
func (s State) Final() bool { return s == StateRejected || s == StateReleased }

// OrderState is where an order is in its lifecycle, the second of D-249's two
// machines.
type OrderState string

// The states of the order's machine, a closed set.
const (
	// OrderWorking: the broker accepted the order.
	OrderWorking OrderState = "working"
	// OrderPartiallyFilled: some of the order is filled.
	OrderPartiallyFilled OrderState = "partially_filled"
	// OrderFilled: all of the order is filled. A fill reported after that is
	// still booked, past the order.
	OrderFilled OrderState = "filled"
	// OrderCancelled: the broker confirmed the cancel of the rest of the
	// order, with the cumulative quantity it filled; what it left unfilled is
	// to release, and a fill it confirmed but reports later is still booked.
	OrderCancelled OrderState = "cancelled"
	// OrderCommitted: the fills are booked to the ledger and the unfilled
	// rest of the reservation released. A fill reported after that, or after
	// the order is reconciled, is still booked, past the order.
	OrderCommitted OrderState = "committed"
	// OrderReconciled: the fills match the broker's. Final: a fill reported later
	// still is booked and marks the order for the reconciler.
	OrderReconciled OrderState = "reconciled"
)

// OrderStates returns every state of the order's machine, in D-249's order.
func OrderStates() []OrderState {
	return []OrderState{OrderWorking, OrderPartiallyFilled, OrderFilled, OrderCancelled, OrderCommitted, OrderReconciled}
}

// Final says whether no event leads s to another state: reconciled.
func (s OrderState) Final() bool { return s == OrderReconciled }

// Event is what moves an intent or its order from one state to another: one
// label of an edge of D-249's two machines. Kill, expiry and the agent's cancel
// release an unrouted intent's reservation outright, and cancel a routed or working
// order, the same event leading to different states.
type Event string

// The events of D-249's two machines, a closed set.
const (
	EventReject        Event = "reject"
	EventReserve       Event = "reserve"
	EventAwaitApproval Event = "await_approval"
	EventAutoApprove   Event = "auto_approve"
	EventApprove       Event = "approve"
	// EventPlaceByHand: in manual mode, the owner placed the order by hand.
	EventPlaceByHand Event = "place_by_hand"
	EventDeny        Event = "deny"
	EventExpire      Event = "expire"
	EventKill        Event = "kill"
	// EventDraftOnly: the fief's mode was lowered to draft_only, which
	// releases an intent not yet routed (ChangeMode).
	EventDraftOnly    Event = "draft_only"
	EventBrokerAccept Event = "broker_accept"
	EventBrokerReject Event = "broker_reject"
	// EventNothingFilled: the intent's order is cancelled with nothing filled,
	// which releases its reservation.
	EventNothingFilled Event = "nothing_filled"
	// EventHandIn: in manual mode, the order the owner placed by hand is
	// handed in with its first fill. How an imported transaction is matched
	// to its intent is not decided (P-70), and nothing here matches.
	EventHandIn      Event = "hand_in"
	EventPartialFill Event = "partial_fill"
	EventFinalFill   Event = "final_fill"
	// EventLateFill: a fill reported after the order is cancelled or filled, or
	// committed or reconciled since.
	EventLateFill Event = "late_fill"
	// EventCancel: the agent withdraws its intent, at any point before it is filled.
	EventCancel    Event = "cancel"
	EventCommit    Event = "commit"
	EventReconcile Event = "reconcile"
)

// Events returns every event, in the order of D-249's diagram.
func Events() []Event {
	return []Event{
		EventReject, EventReserve, EventAwaitApproval, EventAutoApprove, EventApprove, EventPlaceByHand,
		EventDeny, EventExpire, EventKill, EventDraftOnly, EventBrokerAccept, EventBrokerReject, EventNothingFilled, EventHandIn,
		EventPartialFill, EventFinalFill, EventLateFill, EventCancel, EventCommit, EventReconcile,
	}
}

// TransitionError is an event the intent's machine does not allow in a
// state, or an intent's order cannot start with. Mode is the fief's mode the
// step was taken under, empty for a step no mode changes, and Route the route
// of an intent whose order did not start. It wraps ErrTransition.
type TransitionError struct {
	Mode  fiefs.Mode
	Route Route
	From  State
	Event Event
}

// Error names the state and the event, and the mode or route if there is one.
func (e *TransitionError) Error() string {
	msg := fmt.Sprintf("%v: %s in state %s", ErrTransition, e.Event, e.From)
	if e.Mode != "" {
		msg += fmt.Sprintf(" under mode %s", e.Mode)
	}
	if e.Route != "" {
		msg += fmt.Sprintf(" routed %s", e.Route)
	}
	return msg
}

// Unwrap returns ErrTransition.
func (e *TransitionError) Unwrap() error { return ErrTransition }

// OrderTransitionError is an event the order's machine does not allow in a
// state. It wraps ErrTransition.
type OrderTransitionError struct {
	From  OrderState
	Event Event
}

// Error names the state and the event.
func (e *OrderTransitionError) Error() string {
	return fmt.Sprintf("%v: %s in order state %s", ErrTransition, e.Event, e.From)
}

// Unwrap returns ErrTransition.
func (e *OrderTransitionError) Unwrap() error { return ErrTransition }

// edge is one edge of the intent's machine.
type edge struct {
	from  State
	event Event
}

// anyMode is the part of the intent's machine no mode changes: an intent is
// rejected, denied, expired, killed or withdrawn by its agent, and the broker rejects one routed
// before, or its order is cancelled with nothing filled, whatever the fief's mode is now. None of these edges routes.
func anyMode() map[edge]State {
	return map[edge]State{
		{StateSubmitted, EventReject}:        StateRejected,
		{StateReserved, EventKill}:           StateReleased,
		{StateReserved, EventExpire}:         StateReleased,
		{StateReserved, EventCancel}:         StateReleased,
		{StateAwaitingApproval, EventDeny}:   StateReleased,
		{StateAwaitingApproval, EventExpire}: StateReleased,
		{StateAwaitingApproval, EventKill}:   StateReleased,
		{StateAwaitingApproval, EventCancel}: StateReleased,
		{StateRouted, EventBrokerReject}:     StateReleased,
		{StateRouted, EventNothingFilled}:    StateReleased,
	}
}

// intentLifecycle is the intent's machine under mode: every edge, and the
// state it leads to (D-249). An edge that is not here is refused. In
// draft_only mode nothing is reserved, awaits or routes, and what a higher
// mode left is released; a mode outside the set adds no edge, so it routes
// nothing either.
func intentLifecycle(mode fiefs.Mode) map[edge]State {
	edges := anyMode()
	switch mode {
	case fiefs.ModeManual:
		edges[edge{StateReserved, EventAwaitApproval}] = StateAwaitingApproval
		edges[edge{StateAwaitingApproval, EventPlaceByHand}] = StateRouted
	case fiefs.ModeApproveEach:
		edges[edge{StateReserved, EventAwaitApproval}] = StateAwaitingApproval
		edges[edge{StateAwaitingApproval, EventApprove}] = StateRouted
	case fiefs.ModeAutotrade:
		// Only an intent that awaited the owner before the raise is there.
		edges[edge{StateAwaitingApproval, EventApprove}] = StateRouted
		edges[edge{StateReserved, EventAutoApprove}] = StateRouted
	case fiefs.ModeDraftOnly:
		edges[edge{StateReserved, EventDraftOnly}] = StateReleased
		edges[edge{StateAwaitingApproval, EventDraftOnly}] = StateReleased
		return edges
	default:
		return edges
	}
	edges[edge{StateSubmitted, EventReserve}] = StateReserved
	return edges
}

// orderEdge is one edge of the order's machine.
type orderEdge struct {
	from  OrderState
	event Event
}

// orderLifecycle is the order's machine: every edge, and the state it leads
// to. A late fill keeps the state it finds, since a fill is always booked
// (D-247). An edge that is not here is refused.
func orderLifecycle() map[orderEdge]OrderState {
	return map[orderEdge]OrderState{
		{OrderWorking, EventPartialFill}:         OrderPartiallyFilled,
		{OrderPartiallyFilled, EventPartialFill}: OrderPartiallyFilled,
		{OrderWorking, EventFinalFill}:           OrderFilled,
		{OrderPartiallyFilled, EventFinalFill}:   OrderFilled,
		{OrderWorking, EventCancel}:              OrderCancelled,
		{OrderWorking, EventKill}:                OrderCancelled,
		{OrderWorking, EventExpire}:              OrderCancelled,
		{OrderPartiallyFilled, EventCancel}:      OrderCancelled,
		{OrderPartiallyFilled, EventKill}:        OrderCancelled,
		{OrderPartiallyFilled, EventExpire}:      OrderCancelled,
		{OrderCancelled, EventLateFill}:          OrderCancelled,
		{OrderFilled, EventLateFill}:             OrderFilled,
		{OrderFilled, EventCommit}:               OrderCommitted,
		{OrderCancelled, EventCommit}:            OrderCommitted,
		{OrderCommitted, EventLateFill}:          OrderCommitted,
		{OrderCommitted, EventReconcile}:         OrderReconciled,
		{OrderReconciled, EventLateFill}:         OrderReconciled,
	}
}

// orderStarts is how an intent's order starts, given the route the intent
// took: working when the broker accepts it, or when the order the owner placed
// by hand is handed in, and cancelled when a kill, an expiry or the agent's
// withdrawal is confirmed before that. The fief's mode plays no part: it may have changed since.
func orderStarts(route Route) map[Event]OrderState {
	starts := map[Event]OrderState{EventKill: OrderCancelled, EventExpire: OrderCancelled, EventCancel: OrderCancelled}
	switch route {
	case RouteBroker:
		starts[EventBrokerAccept] = OrderWorking
	case RouteByHand:
		starts[EventHandIn] = OrderWorking
	default:
		return nil
	}
	return starts
}

// Transition returns the state that event leads an intent to, from the state
// from, under the mode its fief has now, following the intent's machine of
// D-249 with the path the mode gives it, or a *TransitionError for any edge it
// does not draw. It checks only the edge; the methods of Intent also check
// what an edge needs, such as the decision that fits it.
func Transition(mode fiefs.Mode, from State, event Event) (State, error) {
	to, ok := intentLifecycle(mode)[edge{from, event}]
	if !ok {
		return "", &TransitionError{Mode: mode, From: from, Event: event}
	}
	return to, nil
}

// OrderTransition returns the state event leads an order to from from,
// following the order's machine of D-249, or an
// *OrderTransitionError for any edge it does not draw.
func OrderTransition(from OrderState, event Event) (OrderState, error) {
	to, ok := orderLifecycle()[orderEdge{from, event}]
	if !ok {
		return "", &OrderTransitionError{From: from, Event: event}
	}
	return to, nil
}

// OrderStart returns the state a routed intent's order starts in on event,
// given the route the intent took, the edges that link D-249's two machines,
// or a *TransitionError from StateRouted for an event that starts no order.
func OrderStart(route Route, event Event) (OrderState, error) {
	to, ok := orderStarts(route)[event]
	if !ok {
		return "", &TransitionError{Route: route, From: StateRouted, Event: event}
	}
	return to, nil
}
