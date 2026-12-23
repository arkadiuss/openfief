package execution_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// p25Intent is every edge of the intent's machine of D-249 under mode, the
// path the fief's mode gives it (D-235), written out here so the test does
// not read the table it checks. Draft-only mode submits no intent, so it
// draws none, and neither does a mode outside the set.
func p25Intent(mode fiefs.Mode) map[execution.State]map[execution.Event]execution.State {
	awaiting := map[execution.Event]execution.State{
		execution.EventDeny:   execution.StateReleased,
		execution.EventExpire: execution.StateReleased,
		execution.EventKill:   execution.StateReleased,
	}
	reserved := map[execution.Event]execution.State{
		execution.EventAwaitApproval: execution.StateAwaitingApproval,
		execution.EventKill:          execution.StateReleased,
		execution.EventExpire:        execution.StateReleased,
	}
	switch mode {
	case fiefs.ModeManual:
		awaiting[execution.EventPlaceByHand] = execution.StateRouted
	case fiefs.ModeApproveEach:
		awaiting[execution.EventApprove] = execution.StateRouted
	case fiefs.ModeAutotrade:
		awaiting[execution.EventApprove] = execution.StateRouted
		reserved[execution.EventAutoApprove] = execution.StateRouted
	case fiefs.ModeDraftOnly:
		return nil
	default:
		return nil
	}
	return map[execution.State]map[execution.Event]execution.State{
		execution.StateSubmitted: {
			execution.EventReject:  execution.StateRejected,
			execution.EventReserve: execution.StateReserved,
		},
		execution.StateReserved:         reserved,
		execution.StateAwaitingApproval: awaiting,
		execution.StateRouted:           {execution.EventBrokerReject: execution.StateReleased},
	}
}

// modes is every fief mode and one outside the set, under which the intent's
// machine draws no edge.
func modes() []fiefs.Mode { return append(fiefs.Modes(), "yolo") }

// p25Order is every edge of the order's machine of D-249, written out here so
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

// p25Start is how a routed intent's order starts under mode, the edges that
// link the two machines: working once the broker accepts it, or in manual
// mode once the order placed by hand is handed in, and cancelled on a kill
// or an expiry confirmed before that.
func p25Start(mode fiefs.Mode) map[execution.Event]execution.OrderState {
	starts := map[execution.Event]execution.OrderState{
		execution.EventKill:   execution.OrderCancelled,
		execution.EventExpire: execution.OrderCancelled,
	}
	switch mode {
	case fiefs.ModeManual:
		starts[execution.EventHandIn] = execution.OrderWorking
	case fiefs.ModeApproveEach, fiefs.ModeAutotrade:
		starts[execution.EventBrokerAccept] = execution.OrderWorking
	case fiefs.ModeDraftOnly:
		return nil
	default:
		return nil
	}
	return starts
}

// TestTransitionFollowsP25 checks every triple of a fief's mode, an intent's
// state and an event: each edge of the intent's machine leads where D-249 and
// the mode's path say, and every other triple is refused with a
// *TransitionError naming it.
func TestTransitionFollowsP25(t *testing.T) {
	t.Parallel()
	for _, mode := range modes() {
		for _, from := range execution.States() {
			for _, event := range execution.Events() {
				t.Run(string(mode)+"/"+string(from)+"/"+string(event), func(t *testing.T) {
					t.Parallel()
					got, err := execution.Transition(mode, from, event)
					want, allowed := p25Intent(mode)[from][event]
					checkEdge(t, got, err, want, allowed, func(err error) bool {
						te, ok := errors.AsType[*execution.TransitionError](err)
						return ok && te.Mode == mode && te.From == from && te.Event == event
					})
				})
			}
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

// TestOrderStartFollowsP25 checks every pair of a fief's mode and an event
// against the edges from a routed intent to its order, and that every other
// pair is refused with a *TransitionError from routed naming it.
func TestOrderStartFollowsP25(t *testing.T) {
	t.Parallel()
	for _, mode := range modes() {
		for _, event := range execution.Events() {
			t.Run(string(mode)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				got, err := execution.OrderStart(mode, event)
				want, allowed := p25Start(mode)[event]
				checkEdge(t, got, err, want, allowed, func(err error) bool {
					te, ok := errors.AsType[*execution.TransitionError](err)
					return ok && te.Mode == mode && te.From == execution.StateRouted && te.Event == event
				})
			})
		}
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

// TestTransitionCountsP25Edges guards the cross products above: the intent's
// machine draws D-249's 10 edges in manual and approve_each, 11 in
// autotrade and none in draft_only or a mode outside the set; the order's
// machine draws 15, a late fill in cancelled and in filled among them; and
// their link 3 in each mode that submits intents; and the final states have
// none out.
func TestTransitionCountsP25Edges(t *testing.T) {
	t.Parallel()
	want := map[fiefs.Mode][2]int{
		fiefs.ModeDraftOnly: {0, 0}, fiefs.ModeManual: {10, 3}, fiefs.ModeApproveEach: {10, 3}, fiefs.ModeAutotrade: {11, 3}, "yolo": {0, 0},
	}
	for _, mode := range modes() {
		transition := func(from execution.State, event execution.Event) (execution.State, error) {
			return execution.Transition(mode, from, event)
		}
		starts := 0
		for _, event := range execution.Events() {
			if _, err := execution.OrderStart(mode, event); err == nil {
				starts++
			}
		}
		if got := [2]int{countEdges(t, execution.States(), transition), starts}; got != want[mode] {
			t.Errorf("%s: %d intent and %d linking edges; want %d and %d", mode, got[0], got[1], want[mode][0], want[mode][1])
		}
	}
	if orderEdges := countEdges(t, execution.OrderStates(), execution.OrderTransition); orderEdges != 15 {
		t.Fatalf("%d order edges; want 15", orderEdges)
	}
}

// countEdges counts the pairs of states and events transition allows, and
// fails the test on an edge out of a final state.
func countEdges[S interface {
	~string
	Final() bool
}, T any](t *testing.T, states []S, transition func(S, execution.Event) (T, error)) int {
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
