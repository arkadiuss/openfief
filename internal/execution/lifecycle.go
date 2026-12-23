package execution

import (
	"errors"
	"fmt"
)

// ErrTransition reports an event that the intent, order and fill lifecycle
// (P-25) does not allow in the intent's state. The error is a
// *TransitionError.
var ErrTransition = errors.New("transition not allowed by the intent lifecycle")

// State is where an intent, and the order made of it, is in the lifecycle of
// P-25 (not decided): one diagram for both, since an order exists only for an
// intent.
type State string

// The states of P-25's diagram, a closed set.
const (
	// StateSubmitted: the agent called the submit-intent tool.
	StateSubmitted State = "submitted"
	// StateRejected: the token or its scope was invalid, the policy denied
	// the intent, or the lease could not reserve it. Final.
	StateRejected State = "rejected"
	// StateReserved: the policy allowed the intent and its notional is
	// reserved against the fief's lease (P-13).
	StateReserved State = "reserved"
	// StateAwaitingApproval: the approval tier needs the owner.
	StateAwaitingApproval State = "awaiting_approval"
	// StateReleased: the reservation is released; nothing more happens.
	// Final.
	StateReleased State = "released"
	// StateRouted: the order is sent to the broker.
	StateRouted State = "routed"
	// StateWorking: the broker accepted the order.
	StateWorking State = "working"
	// StatePartiallyFilled: some of the order is filled.
	StatePartiallyFilled State = "partially_filled"
	// StateFilled: all of the order is filled.
	StateFilled State = "filled"
	// StateCancelled: the rest of the order is cancelled; its unfilled
	// notional is still to release.
	StateCancelled State = "cancelled"
	// StateCommitted: the fills are booked to the ledger: the reservation
	// became the cost of the fief's holdings.
	StateCommitted State = "committed"
	// StateReconciled: the fills match the broker's. Final.
	StateReconciled State = "reconciled"
)

// States returns every state, in the order of P-25's diagram.
func States() []State {
	return []State{
		StateSubmitted, StateRejected, StateReserved, StateAwaitingApproval, StateReleased, StateRouted,
		StateWorking, StatePartiallyFilled, StateFilled, StateCancelled, StateCommitted, StateReconciled,
	}
}

// Final says whether no event leaves s: rejected, released and reconciled.
func (s State) Final() bool {
	return s == StateRejected || s == StateReleased || s == StateReconciled
}

// Event is what moves an intent from one state to another: one label of an
// edge of P-25's diagram. Kill and expiry end an intent awaiting approval and
// cancel a working order, the same event leading to different states.
type Event string

// The events of P-25's diagram, a closed set.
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
	EventCancel        Event = "cancel"
	EventRelease       Event = "release"
	EventCommit        Event = "commit"
	EventReconcile     Event = "reconcile"
)

// Events returns every event, in the order of P-25's diagram.
func Events() []Event {
	return []Event{
		EventReject, EventReserve, EventAwaitApproval, EventAutoApprove, EventApprove, EventDeny,
		EventExpire, EventKill, EventBrokerAccept, EventBrokerReject, EventPartialFill, EventFinalFill,
		EventCancel, EventRelease, EventCommit, EventReconcile,
	}
}

// TransitionError is an event the lifecycle does not allow in a state. It
// wraps ErrTransition.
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

// edge is one edge of P-25's diagram.
type edge struct {
	from  State
	event Event
}

// lifecycle is P-25's diagram: every edge, and the state it leads to. An edge
// that is not here is refused.
func lifecycle() map[edge]State {
	return map[edge]State{
		{StateSubmitted, EventReject}:            StateRejected,
		{StateSubmitted, EventReserve}:           StateReserved,
		{StateReserved, EventAwaitApproval}:      StateAwaitingApproval,
		{StateReserved, EventAutoApprove}:        StateRouted,
		{StateAwaitingApproval, EventApprove}:    StateRouted,
		{StateAwaitingApproval, EventDeny}:       StateReleased,
		{StateAwaitingApproval, EventExpire}:     StateReleased,
		{StateAwaitingApproval, EventKill}:       StateReleased,
		{StateRouted, EventBrokerAccept}:         StateWorking,
		{StateRouted, EventBrokerReject}:         StateReleased,
		{StateWorking, EventPartialFill}:         StatePartiallyFilled,
		{StatePartiallyFilled, EventPartialFill}: StatePartiallyFilled,
		{StateWorking, EventFinalFill}:           StateFilled,
		{StatePartiallyFilled, EventFinalFill}:   StateFilled,
		{StateWorking, EventCancel}:              StateCancelled,
		{StateWorking, EventKill}:                StateCancelled,
		{StateWorking, EventExpire}:              StateCancelled,
		{StatePartiallyFilled, EventCancel}:      StateCancelled,
		{StatePartiallyFilled, EventKill}:        StateCancelled,
		{StatePartiallyFilled, EventExpire}:      StateCancelled,
		{StateCancelled, EventRelease}:           StateReleased,
		{StateFilled, EventCommit}:               StateCommitted,
		{StateCommitted, EventReconcile}:         StateReconciled,
	}
}

// Transition returns the state event leads to from from, following P-25's
// diagram (not decided), or a *TransitionError for any edge the diagram does
// not draw. It checks only the edge; the methods of Intent also check what an
// edge needs, such as a fill's quantity.
func Transition(from State, event Event) (State, error) {
	to, ok := lifecycle()[edge{from, event}]
	if !ok {
		return "", &TransitionError{From: from, Event: event}
	}
	return to, nil
}
