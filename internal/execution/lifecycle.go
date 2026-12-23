package execution

import (
	"errors"
	"fmt"
)

// ErrTransition reports an event that the intent's or the order's lifecycle
// (P-25) does not allow in its state. The error is a *TransitionError or an
// *OrderTransitionError.
var ErrTransition = errors.New("transition not allowed by the intent or order lifecycle")

// P-25 (not decided) is two machines linked by the order: the intent's, from
// its submission until it is routed to the broker or its reservation is
// released, and the order's, from the broker's answer until its fills are
// reconciled. A routed intent's order starts working when the broker accepts
// it, or starts cancelled when a kill or an expiry is confirmed before the
// broker accepted it (OrderStart). A cancelled or filled order still takes a
// late fill, which the broker made before its cancel took hold or reports
// after its final fill.

// State is where an intent is in its lifecycle, the first of P-25's two
// machines.
type State string

// The states of the intent's machine, a closed set.
const (
	// StateSubmitted: the agent called the submit-intent tool.
	StateSubmitted State = "submitted"
	// StateRejected: the token or its scope was invalid, the policy denied
	// the intent, or the lease could not reserve it. Final.
	StateRejected State = "rejected"
	// StateReserved: the policy allowed the intent and the lease reserved it
	// (P-13).
	StateReserved State = "reserved"
	// StateAwaitingApproval: the approval tier needs the owner.
	StateAwaitingApproval State = "awaiting_approval"
	// StateReleased: the reservation is released outright, before any order
	// reached the broker; nothing more happens. Final.
	StateReleased State = "released"
	// StateRouted: the order is sent to the broker. The order's machine takes
	// over once the broker accepts it or confirms its cancel; a broker
	// rejection releases the reservation.
	StateRouted State = "routed"
)

// States returns every state of the intent's machine, in P-25's order.
func States() []State {
	return []State{StateSubmitted, StateRejected, StateReserved, StateAwaitingApproval, StateReleased, StateRouted}
}

// Final says whether no event leaves s: rejected and released.
func (s State) Final() bool { return s == StateRejected || s == StateReleased }

// OrderState is where an order is in its lifecycle, the second of P-25's two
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
	// rest of the reservation released.
	OrderCommitted OrderState = "committed"
	// OrderReconciled: the fills match the broker's. Final.
	OrderReconciled OrderState = "reconciled"
)

// OrderStates returns every state of the order's machine, in P-25's order.
func OrderStates() []OrderState {
	return []OrderState{OrderWorking, OrderPartiallyFilled, OrderFilled, OrderCancelled, OrderCommitted, OrderReconciled}
}

// Final says whether no event leaves s: reconciled.
func (s OrderState) Final() bool { return s == OrderReconciled }

// Event is what moves an intent or its order from one state to another: one
// label of an edge of P-25's two machines. Kill and expiry release an
// unrouted intent's reservation outright, and cancel a routed or working
// order, the same event leading to different states.
type Event string

// The events of P-25's two machines, a closed set.
const (
	EventReject        Event = "reject"
	EventReserve       Event = "reserve"
	EventAwaitApproval Event = "await_approval"
	EventAutoApprove   Event = "auto_approve"
	EventApprove       Event = "approve"
	EventDeny          Event = "deny"
	EventExpire        Event = "expire"
	EventKill          Event = "kill"
	EventBrokerAccept  Event = "broker_accept"
	EventBrokerReject  Event = "broker_reject"
	EventPartialFill   Event = "partial_fill"
	EventFinalFill     Event = "final_fill"
	// EventLateFill: a fill reported after the order is cancelled or filled.
	EventLateFill  Event = "late_fill"
	EventCancel    Event = "cancel"
	EventCommit    Event = "commit"
	EventReconcile Event = "reconcile"
)

// Events returns every event, in the order of P-25's diagram.
func Events() []Event {
	return []Event{
		EventReject, EventReserve, EventAwaitApproval, EventAutoApprove, EventApprove, EventDeny,
		EventExpire, EventKill, EventBrokerAccept, EventBrokerReject, EventPartialFill, EventFinalFill,
		EventLateFill, EventCancel, EventCommit, EventReconcile,
	}
}

// TransitionError is an event the intent's machine does not allow in a
// state, or a routed intent's order cannot start with. It wraps ErrTransition.
type TransitionError struct {
	From  State
	Event Event
}

// Error names the state and the event.
func (e *TransitionError) Error() string {
	return fmt.Sprintf("%v: %s in state %s", ErrTransition, e.Event, e.From)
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

// intentLifecycle is the intent's machine: every edge, and the state it leads
// to. An edge that is not here is refused.
func intentLifecycle() map[edge]State {
	return map[edge]State{
		{StateSubmitted, EventReject}:         StateRejected,
		{StateSubmitted, EventReserve}:        StateReserved,
		{StateReserved, EventAwaitApproval}:   StateAwaitingApproval,
		{StateReserved, EventAutoApprove}:     StateRouted,
		{StateReserved, EventKill}:            StateReleased,
		{StateReserved, EventExpire}:          StateReleased,
		{StateAwaitingApproval, EventApprove}: StateRouted,
		{StateAwaitingApproval, EventDeny}:    StateReleased,
		{StateAwaitingApproval, EventExpire}:  StateReleased,
		{StateAwaitingApproval, EventKill}:    StateReleased,
		{StateRouted, EventBrokerReject}:      StateReleased,
	}
}

// orderEdge is one edge of the order's machine.
type orderEdge struct {
	from  OrderState
	event Event
}

// orderLifecycle is the order's machine: every edge, and the state it leads
// to. An edge that is not here is refused.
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
		{OrderCommitted, EventReconcile}:         OrderReconciled,
	}
}

// orderStarts is how a routed intent's order starts: working when the broker
// accepts it, cancelled when a kill or an expiry is confirmed before the
// broker accepted it.
func orderStarts() map[Event]OrderState {
	return map[Event]OrderState{
		EventBrokerAccept: OrderWorking,
		EventKill:         OrderCancelled,
		EventExpire:       OrderCancelled,
	}
}

// Transition returns the state event leads an intent to from from, following
// the intent's machine of P-25 (not decided), or a *TransitionError for any
// edge it does not draw. It checks only the edge; the methods of Intent also
// check what an edge needs, such as the decision that fits it.
func Transition(from State, event Event) (State, error) {
	to, ok := intentLifecycle()[edge{from, event}]
	if !ok {
		return "", &TransitionError{From: from, Event: event}
	}
	return to, nil
}

// OrderTransition returns the state event leads an order to from from,
// following the order's machine of P-25 (not decided), or an
// *OrderTransitionError for any edge it does not draw.
func OrderTransition(from OrderState, event Event) (OrderState, error) {
	to, ok := orderLifecycle()[orderEdge{from, event}]
	if !ok {
		return "", &OrderTransitionError{From: from, Event: event}
	}
	return to, nil
}

// OrderStart returns the state a routed intent's order starts in on event,
// the edge that links P-25's two machines, or a *TransitionError from
// StateRouted for an event that starts no order.
func OrderStart(event Event) (OrderState, error) {
	to, ok := orderStarts()[event]
	if !ok {
		return "", &TransitionError{From: StateRouted, Event: event}
	}
	return to, nil
}
