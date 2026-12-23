package execution_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
)

// p25 is every edge of P-25's diagram, written out here so the test does not
// read the table it checks.
func p25() map[execution.State]map[execution.Event]execution.State {
	return map[execution.State]map[execution.Event]execution.State{
		execution.StateSubmitted: {
			execution.EventReject:  execution.StateRejected,
			execution.EventReserve: execution.StateReserved,
		},
		execution.StateReserved: {
			execution.EventAwaitApproval: execution.StateAwaitingApproval,
			execution.EventAutoApprove:   execution.StateRouted,
		},
		execution.StateAwaitingApproval: {
			execution.EventApprove: execution.StateRouted,
			execution.EventDeny:    execution.StateReleased,
			execution.EventExpire:  execution.StateReleased,
			execution.EventKill:    execution.StateReleased,
		},
		execution.StateRouted: {
			execution.EventBrokerAccept: execution.StateWorking,
			execution.EventBrokerReject: execution.StateReleased,
		},
		execution.StateWorking: {
			execution.EventPartialFill: execution.StatePartiallyFilled,
			execution.EventFinalFill:   execution.StateFilled,
			execution.EventCancel:      execution.StateCancelled,
			execution.EventKill:        execution.StateCancelled,
			execution.EventExpire:      execution.StateCancelled,
		},
		execution.StatePartiallyFilled: {
			execution.EventPartialFill: execution.StatePartiallyFilled,
			execution.EventFinalFill:   execution.StateFilled,
			execution.EventCancel:      execution.StateCancelled,
			execution.EventKill:        execution.StateCancelled,
			execution.EventExpire:      execution.StateCancelled,
		},
		execution.StateCancelled: {execution.EventRelease: execution.StateReleased},
		execution.StateFilled:    {execution.EventCommit: execution.StateCommitted},
		execution.StateCommitted: {execution.EventReconcile: execution.StateReconciled},
	}
}

// TestTransitionFollowsP25 checks every pair of a state and an event: each
// edge of P-25's diagram leads where the diagram says, and every other pair is
// refused with a *TransitionError naming it.
func TestTransitionFollowsP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.States() {
		for _, event := range execution.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				checkTransition(t, from, event)
			})
		}
	}
}

// checkTransition checks Transition(from, event) against P-25's edges.
func checkTransition(t *testing.T, from execution.State, event execution.Event) {
	t.Helper()
	got, err := execution.Transition(from, event)
	want, allowed := p25()[from][event]
	if allowed {
		if err != nil || got != want {
			t.Fatalf("Transition(%s, %s) = %q, %v; want %q", from, event, got, err, want)
		}
		return
	}
	te, ok := errors.AsType[*execution.TransitionError](err)
	if !ok || !errors.Is(err, execution.ErrTransition) || te.From != from || te.Event != event {
		t.Fatalf("Transition(%s, %s) = %q, %v; want a *TransitionError", from, event, got, err)
	}
}

// TestTransitionCountsP25Edges guards the cross product above: P-25 draws 23
// edges between states, and the final states have none out.
func TestTransitionCountsP25Edges(t *testing.T) {
	t.Parallel()
	allowed := 0
	for _, from := range execution.States() {
		for _, event := range execution.Events() {
			if _, err := execution.Transition(from, event); err == nil {
				allowed++
				if from.Final() {
					t.Errorf("final state %s has an edge out on %s", from, event)
				}
			}
		}
	}
	const p25Edges = 23
	if allowed != p25Edges {
		t.Fatalf("%d edges allowed; P-25 draws %d", allowed, p25Edges)
	}
}
