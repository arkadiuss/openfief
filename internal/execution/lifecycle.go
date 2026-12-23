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
// it, or starts cancelled when a kill or an expiry is confirmed before the
// broker accepted it (OrderStart). A cancelled or filled order still takes a
// late fill, which the broker made before its cancel took hold or reports
// after its final fill.
//
// The intent's path depends on its fief's mode (fiefs.Mode, D-235, D-249): in
// draft_only no intent is submitted at all; in approve_each and manual a
// reserved intent awaits the owner, who approves it with a passkey or, in
// manual, places its order by hand at an institution OpenFief has no trading
// connection to, and the order, handed in with its fills, starts working; in autotrade an allowed one is routed straight away.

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
	// approval in approve_each mode, or in autotrade when the policy needs
	// it, and their placing its order by hand in manual mode.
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
	// rest of the reservation released.
	OrderCommitted OrderState = "committed"
	// OrderReconciled: the fills match the broker's. Final.
	OrderReconciled OrderState = "reconciled"
)

// OrderStates returns every state of the order's machine, in D-249's order.
func OrderStates() []OrderState {
	return []OrderState{OrderWorking, OrderPartiallyFilled, OrderFilled, OrderCancelled, OrderCommitted, OrderReconciled}
}

// Final says whether no event leaves s: reconciled.
func (s OrderState) Final() bool { return s == OrderReconciled }

// Event is what moves an intent or its order from one state to another: one
// label of an edge of D-249's two machines. Kill and expiry release an
// unrouted intent's reservation outright, and cancel a routed or working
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
	EventPlaceByHand  Event = "place_by_hand"
	EventDeny         Event = "deny"
	EventExpire       Event = "expire"
	EventKill         Event = "kill"
	EventBrokerAccept Event = "broker_accept"
	EventBrokerReject Event = "broker_reject"
	// EventHandIn: in manual mode, the order the owner placed by hand is
	// handed in with its first fill. How an imported transaction is matched
	// to its intent is not decided (P-70), and nothing here matches.
	EventHandIn      Event = "hand_in"
	EventPartialFill Event = "partial_fill"
	EventFinalFill   Event = "final_fill"
	// EventLateFill: a fill reported after the order is cancelled or filled.
	EventLateFill  Event = "late_fill"
	EventCancel    Event = "cancel"
	EventCommit    Event = "commit"
	EventReconcile Event = "reconcile"
)

// Events returns every event, in the order of D-249's diagram.
func Events() []Event {
	return []Event{
		EventReject, EventReserve, EventAwaitApproval, EventAutoApprove, EventApprove, EventPlaceByHand,
		EventDeny, EventExpire, EventKill, EventBrokerAccept, EventBrokerReject, EventHandIn,
		EventPartialFill, EventFinalFill, EventLateFill, EventCancel, EventCommit, EventReconcile,
	}
}

// TransitionError is an event the intent's machine does not allow in a
// state under a fief's mode, or an intent's order cannot start with. It
// wraps ErrTransition.
type TransitionError struct {
	Mode  fiefs.Mode
	From  State
	Event Event
}

// Error names the mode, the state and the event.
func (e *TransitionError) Error() string {
	return fmt.Sprintf("%v: %s in state %s under mode %s", ErrTransition, e.Event, e.From, e.Mode)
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

// intentLifecycle is the intent's machine under mode: every edge, and the
// state it leads to (D-249). An edge that is not here is refused. In
// draft_only mode no intent is submitted, so it draws none, and neither does
// a mode outside the set.
func intentLifecycle(mode fiefs.Mode) map[edge]State {
	edges := map[edge]State{
		{StateSubmitted, EventReject}:        StateRejected,
		{StateSubmitted, EventReserve}:       StateReserved,
		{StateReserved, EventAwaitApproval}:  StateAwaitingApproval,
		{StateReserved, EventKill}:           StateReleased,
		{StateReserved, EventExpire}:         StateReleased,
		{StateAwaitingApproval, EventDeny}:   StateReleased,
		{StateAwaitingApproval, EventExpire}: StateReleased,
		{StateAwaitingApproval, EventKill}:   StateReleased,
		{StateRouted, EventBrokerReject}:     StateReleased,
	}
	switch mode {
	case fiefs.ModeManual:
		edges[edge{StateAwaitingApproval, EventPlaceByHand}] = StateRouted
	case fiefs.ModeApproveEach:
		edges[edge{StateAwaitingApproval, EventApprove}] = StateRouted
	case fiefs.ModeAutotrade:
		edges[edge{StateAwaitingApproval, EventApprove}] = StateRouted
		edges[edge{StateReserved, EventAutoApprove}] = StateRouted
	case fiefs.ModeDraftOnly:
		return nil
	default:
		return nil
	}
	return edges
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

// orderStarts is how a routed intent's order starts under mode: working when
// the broker accepts it, or in manual mode when the order the owner placed
// by hand is handed in, and cancelled when a kill or an expiry is
// confirmed before that.
func orderStarts(mode fiefs.Mode) map[Event]OrderState {
	starts := map[Event]OrderState{EventKill: OrderCancelled, EventExpire: OrderCancelled}
	switch mode {
	case fiefs.ModeManual:
		starts[EventHandIn] = OrderWorking
	case fiefs.ModeApproveEach, fiefs.ModeAutotrade:
		starts[EventBrokerAccept] = OrderWorking
	case fiefs.ModeDraftOnly:
		return nil
	default:
		return nil
	}
	return starts
}

// Transition returns the state that event leads an intent to, from the state
// from, under its fief's mode, following the intent's machine of D-249 with the
// path the mode gives it, or a *TransitionError for any edge it does not
// draw. It checks only the edge; the methods of Intent also check what an
// edge needs, such as the decision that fits it.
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

// OrderStart returns the state a routed intent's order starts in on event
// under its fief's mode, the edges that link D-249's two machines (D-249), or a
// *TransitionError from StateRouted for an event that starts no order.
func OrderStart(mode fiefs.Mode, event Event) (OrderState, error) {
	to, ok := orderStarts(mode)[event]
	if !ok {
		return "", &TransitionError{Mode: mode, From: StateRouted, Event: event}
	}
	return to, nil
}
