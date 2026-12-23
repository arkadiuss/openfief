package execution_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
)

// p25Intent is every edge of the intent's machine of P-25, written out here
// so the test does not read the table it checks.
func p25Intent() map[execution.State]map[execution.Event]execution.State {
	return map[execution.State]map[execution.Event]execution.State{
		execution.StateSubmitted: {
			execution.EventReject:  execution.StateRejected,
			execution.EventReserve: execution.StateReserved,
		},
		execution.StateReserved: {
			execution.EventAwaitApproval: execution.StateAwaitingApproval,
			execution.EventAutoApprove:   execution.StateRouted,
			execution.EventKill:          execution.StateReleased,
			execution.EventExpire:        execution.StateReleased,
		},
		execution.StateAwaitingApproval: {
			execution.EventApprove: execution.StateRouted,
			execution.EventDeny:    execution.StateReleased,
			execution.EventExpire:  execution.StateReleased,
			execution.EventKill:    execution.StateReleased,
		},
		execution.StateRouted: {
			execution.EventBrokerReject: execution.StateReleased,
		},
	}
}

// p25Order is every edge of the order's machine of P-25, written out here so
// the test does not read the table it checks.
func p25Order() map[execution.OrderState]map[execution.Event]execution.OrderState {
	working := map[execution.Event]execution.OrderState{
		execution.EventPartialFill: execution.OrderPartiallyFilled,
		execution.EventFinalFill:   execution.OrderFilled,
		execution.EventCancel:      execution.OrderCancelled,
		execution.EventKill:        execution.OrderCancelled,
		execution.EventExpire:      execution.OrderCancelled,
	}
	return map[execution.OrderState]map[execution.Event]execution.OrderState{
		execution.OrderWorking:         working,
		execution.OrderPartiallyFilled: working,
		execution.OrderFilled: {
			execution.EventLateFill: execution.OrderFilled,
			execution.EventCommit:   execution.OrderCommitted,
		},
		execution.OrderCancelled: {
			execution.EventLateFill: execution.OrderCancelled,
			execution.EventCommit:   execution.OrderCommitted,
		},
		execution.OrderCommitted: {execution.EventReconcile: execution.OrderReconciled},
	}
}

// p25Start is how a routed intent's order starts, the edges that link the two
// machines.
func p25Start() map[execution.Event]execution.OrderState {
	return map[execution.Event]execution.OrderState{
		execution.EventBrokerAccept: execution.OrderWorking,
		execution.EventKill:         execution.OrderCancelled,
		execution.EventExpire:       execution.OrderCancelled,
	}
}

// TestTransitionFollowsP25 checks every pair of an intent's state and an
// event: each edge of the intent's machine leads where P-25 says, and every
// other pair is refused with a *TransitionError naming it.
func TestTransitionFollowsP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.States() {
		for _, event := range execution.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				got, err := execution.Transition(from, event)
				want, allowed := p25Intent()[from][event]
				checkEdge(t, got, err, want, allowed, func(err error) bool {
					te, ok := errors.AsType[*execution.TransitionError](err)
					return ok && te.From == from && te.Event == event
				})
			})
		}
	}
}

// TestOrderTransitionFollowsP25 checks every pair of an order's state and an
// event against the order's machine, as TestTransitionFollowsP25 does for
// the intent's.
func TestOrderTransitionFollowsP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.OrderStates() {
		for _, event := range execution.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				got, err := execution.OrderTransition(from, event)
				want, allowed := p25Order()[from][event]
				checkEdge(t, got, err, want, allowed, func(err error) bool {
					te, ok := errors.AsType[*execution.OrderTransitionError](err)
					return ok && te.From == from && te.Event == event
				})
			})
		}
	}
}

// TestOrderStartFollowsP25 checks every event against the edges from a
// routed intent to its order: a broker's acceptance starts it working, a kill
// or an expiry confirmed before the acceptance starts it cancelled, and every
// other event is refused with a *TransitionError from routed.
func TestOrderStartFollowsP25(t *testing.T) {
	t.Parallel()
	for _, event := range execution.Events() {
		t.Run(string(event), func(t *testing.T) {
			t.Parallel()
			got, err := execution.OrderStart(event)
			want, allowed := p25Start()[event]
			checkEdge(t, got, err, want, allowed, func(err error) bool {
				te, ok := errors.AsType[*execution.TransitionError](err)
				return ok && te.From == execution.StateRouted && te.Event == event
			})
		})
	}
}

// checkEdge checks one pair's outcome: the state it leads to when the
// machine draws the edge, and otherwise an error wrapping ErrTransition that
// refused says names the pair.
func checkEdge[S ~string](t *testing.T, got S, err error, want S, allowed bool, refused func(error) bool) {
	t.Helper()
	if allowed {
		if err != nil || got != want {
			t.Fatalf("= %q, %v; want %q", got, err, want)
		}
		return
	}
	if !errors.Is(err, execution.ErrTransition) || !refused(err) {
		t.Fatalf("= %q, %v; want a transition error naming the pair", got, err)
	}
}

// TestTransitionCountsP25Edges guards the cross products above: P-25's intent
// machine draws 11 edges, its order machine 15, a late fill in cancelled and
// in filled among them, and their link 3, and the final states have none out.
func TestTransitionCountsP25Edges(t *testing.T) {
	t.Parallel()
	intentEdges := countEdges(t, execution.States(), execution.Transition)
	orderEdges := countEdges(t, execution.OrderStates(), execution.OrderTransition)
	startEdges := 0
	for _, event := range execution.Events() {
		if _, err := execution.OrderStart(event); err == nil {
			startEdges++
		}
	}
	if intentEdges != 11 || orderEdges != 15 || startEdges != 3 {
		t.Fatalf("%d intent, %d order and %d linking edges; P-25 draws 11, 15 and 3", intentEdges, orderEdges, startEdges)
	}
}

// countEdges counts the pairs of states and events transition allows, and
// fails the test on an edge out of a final state.
func countEdges[S interface {
	~string
	Final() bool
}](t *testing.T, states []S, transition func(S, execution.Event) (S, error)) int {
	t.Helper()
	allowed := 0
	for _, from := range states {
		for _, event := range execution.Events() {
			if _, err := transition(from, event); err != nil {
				continue
			}
			allowed++
			if from.Final() {
				t.Errorf("final state %s has an edge out on %s", from, event)
			}
		}
	}
	return allowed
}
