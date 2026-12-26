package fiefs

import (
	"errors"
	"fmt"
)

// ErrTransition reports an event that the fief lifecycle (D-239) does not allow
// in the fief's state. The error is a *TransitionError.
var ErrTransition = errors.New("transition not allowed by the fief lifecycle")

// State is where a fief is in its lifecycle, following D-239.
type State string

// The states of D-239's diagram, a closed set.
const (
	// StateProposed: the owner or an agent proposed a thesis and a lease. No
	// scope, no reservation.
	StateProposed State = "proposed"
	// StateApproved: the owner approved the fief; it is not active yet.
	StateApproved State = "approved"
	// StateActive: the scope is set and the lease opened. The only state in
	// which the agent's intents are accepted and a reservation can be made.
	StateActive State = "active"
	// StateSuspended: intents are refused and working orders cancelled;
	// holdings are kept, and only the owner's sell-all sells them. Every way
	// out needs the owner.
	StateSuspended State = "suspended"
	// StateRevoked: authority withdrawn for good; holdings left pass to the
	// owner, outside any fief, unless the owner's sell-all sells them first.
	// Final.
	StateRevoked State = "revoked"
	// StateClosed: an orderly end; the capital is back in the offensive
	// sleeve. Final.
	StateClosed State = "closed"
)

// States returns every state, in the order of D-239's diagram.
func States() []State {
	return []State{StateProposed, StateApproved, StateActive, StateSuspended, StateRevoked, StateClosed}
}

// Final says whether no event leaves s: revoked and closed.
func (s State) Final() bool { return s == StateRevoked || s == StateClosed }

// Event is what moves a fief from one state to another: one label of an edge
// of D-239's diagram.
type Event string

// The events of D-239's diagram, a closed set.
const (
	// EventApprove: the owner approves a proposed fief.
	EventApprove Event = "approve"
	// EventReject: the owner rejects a proposed fief.
	EventReject Event = "reject"
	// EventWithdraw: whoever proposed the fief withdraws it.
	EventWithdraw Event = "withdraw"
	// EventActivate: the scope is set and the lease opened in the budget
	// ledger.
	EventActivate Event = "activate"
	// EventExpire: an approved fief was not activated before its approval
	// expired.
	EventExpire Event = "expire"
	// EventVoidApproval: a kill, or the removal of the passkey that approved it,
	// voids an approved fief's approval (Voiding says which).
	EventVoidApproval Event = "void_approval"
	// EventChangeLease: the owner approved a change of an active fief's lease.
	EventChangeLease Event = "change_lease"
	// EventChangeMode: the owner changes an active fief's mode, with a
	// passkey approval when it raises it, or lowers a suspended fief's
	// (Fief.ChangeMode; D-235, D-239).
	EventChangeMode Event = "change_mode"
	// EventChangeSettings: the owner changes an active fief's gains setting,
	// ceiling or drawdown limit, with a passkey approval when it loosens one
	// (Fief.ChangeSettings; D-265).
	EventChangeSettings Event = "change_settings"
	// EventSuspend: a kill, a lease breach, the fief's drawdown limit or a
	// reconciliation mismatch suspends an active fief (Suspension says which).
	EventSuspend Event = "suspend"
	// EventReapprove: the owner approves a suspended fief again.
	EventReapprove Event = "reapprove"
	// EventRevoke: the owner revokes the fief for good.
	EventRevoke Event = "revoke"
	// EventClose: the fief's holdings are exited and its capital returned.
	EventClose Event = "close"
)

// Events returns every event, in the order of D-239's diagram.
func Events() []Event {
	return []Event{
		EventApprove, EventReject, EventWithdraw, EventActivate, EventExpire, EventVoidApproval,
		EventChangeLease, EventChangeMode, EventChangeSettings, EventSuspend, EventReapprove, EventRevoke, EventClose,
	}
}

// Suspension is why a fief was suspended: one of D-239's four causes.
type Suspension string

// The causes of a suspension, a closed set.
const (
	// SuspensionKill: the owner's kill.
	SuspensionKill Suspension = "kill"
	// SuspensionLeaseBreach: a fill took the usage past the lease
	// (BreachPastLease) or past what its reservation held
	// (BreachPastReservation), by more than fees the fee schedule explains.
	SuspensionLeaseBreach Suspension = "lease_breach"
	// SuspensionDrawdownLimit: the fief's value fell its drawdown limit below
	// its peak (Fief.CheckDrawdown; D-246).
	SuspensionDrawdownLimit Suspension = "drawdown_limit"
	// SuspensionReconciliation: the broker's report disagrees with what the
	// fief and its orders recorded: a fill past its limit (BreachPastLimit),
	// past its order or a cancel's confirmation of more than the order had
	// (BreachPastOrder), past the fief's holdings (BreachPastHoldings), or a
	// fee past the fee schedule (BreachPastFeeSchedule). It
	// takes precedence over a lease breach raised with it (SuspensionFor).
	SuspensionReconciliation Suspension = "reconciliation_mismatch"
)

// Suspensions returns every cause of a suspension.
func Suspensions() []Suspension {
	return []Suspension{SuspensionKill, SuspensionLeaseBreach, SuspensionDrawdownLimit, SuspensionReconciliation}
}

// Voiding is why an approval not yet acted on was voided (D-239, D-275, D-276).
type Voiding string

// The causes of a voiding, a closed set.
const (
	// VoidingKill: a kill with the fief in its scope.
	VoidingKill Voiding = "kill"
	// VoidingPasskeyRemoved: the passkey that signed the approval was removed.
	VoidingPasskeyRemoved Voiding = "passkey_removed"
	// VoidingTakenBack: the owner took their approvals back as they signed out everywhere.
	VoidingTakenBack Voiding = "taken_back"
)

// Voidings returns every cause of a voiding.
func Voidings() []Voiding { return []Voiding{VoidingKill, VoidingPasskeyRemoved, VoidingTakenBack} }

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

// edge is one edge of D-239's diagram.
type edge struct {
	from  State
	event Event
}

// lifecycle is D-239's diagram: every edge, and the state it leads to. Lowering
// a suspended fief's mode and tightening its settings leave it suspended
// (D-270). An edge that is not here is refused.
func lifecycle() map[edge]State {
	return map[edge]State{
		{StateProposed, EventApprove}:         StateApproved,
		{StateProposed, EventReject}:          StateClosed,
		{StateProposed, EventWithdraw}:        StateClosed,
		{StateApproved, EventActivate}:        StateActive,
		{StateApproved, EventExpire}:          StateClosed,
		{StateApproved, EventVoidApproval}:    StateProposed,
		{StateActive, EventChangeLease}:       StateActive,
		{StateActive, EventChangeMode}:        StateActive,
		{StateActive, EventChangeSettings}:    StateActive,
		{StateActive, EventSuspend}:           StateSuspended,
		{StateSuspended, EventChangeMode}:     StateSuspended,
		{StateSuspended, EventChangeSettings}: StateSuspended,
		{StateSuspended, EventReapprove}:      StateActive,
		{StateActive, EventRevoke}:            StateRevoked,
		{StateSuspended, EventRevoke}:         StateRevoked,
		{StateActive, EventClose}:             StateClosed,
		{StateSuspended, EventClose}:          StateClosed,
	}
}

// Transition returns the state event leads to from from, following D-239's
// diagram with a suspended fief's change of mode, or a *TransitionError for
// any other edge. It checks only the edge; Fief.Apply also checks what an edge needs
// of the fief's lease.
func Transition(from State, event Event) (State, error) {
	to, ok := lifecycle()[edge{from, event}]
	if !ok {
		return "", &TransitionError{From: from, Event: event}
	}
	return to, nil
}
