package execution_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// d249Intent is every edge of the intent's machine of D-249, and its agent's
// withdrawal of it before it is routed, under mode, the path the fief's mode
// gives it (D-235), written out here so the test does not read the table it
// checks. Under any mode, and one outside the set, an
// intent can end; draft_only mode only releases what a higher one left. Only
// approve_each and manual lead to the owner; under autotrade an approval routes
// an intent that awaited them before the mode was raised.
func d249Intent(mode fiefs.Mode) map[execution.State]map[execution.Event]execution.State {
	submitted := map[execution.Event]execution.State{execution.EventReject: execution.StateRejected}
	reserved := map[execution.Event]execution.State{
		execution.EventKill:   execution.StateReleased,
		execution.EventExpire: execution.StateReleased,
		execution.EventCancel: execution.StateReleased,
	}
	awaiting := map[execution.Event]execution.State{
		execution.EventDeny:   execution.StateReleased,
		execution.EventExpire: execution.StateReleased,
		execution.EventKill:   execution.StateReleased,
		execution.EventCancel: execution.StateReleased,
	}
	if slices.Contains([]fiefs.Mode{fiefs.ModeManual, fiefs.ModeApproveEach, fiefs.ModeAutotrade}, mode) {
		submitted[execution.EventReserve] = execution.StateReserved
	}
	switch mode {
	case fiefs.ModeDraftOnly:
		reserved[execution.EventDraftOnly] = execution.StateReleased
		awaiting[execution.EventDraftOnly] = execution.StateReleased
	case fiefs.ModeManual:
		reserved[execution.EventAwaitApproval] = execution.StateAwaitingApproval
		awaiting[execution.EventPlaceByHand] = execution.StateRouted
	case fiefs.ModeApproveEach:
		reserved[execution.EventAwaitApproval] = execution.StateAwaitingApproval
		awaiting[execution.EventApprove] = execution.StateRouted
	case fiefs.ModeAutotrade:
		awaiting[execution.EventApprove] = execution.StateRouted
		reserved[execution.EventAutoApprove] = execution.StateRouted
	}
	return map[execution.State]map[execution.Event]execution.State{
		execution.StateSubmitted:        submitted,
		execution.StateReserved:         reserved,
		execution.StateAwaitingApproval: awaiting,
		execution.StateRouted: {
			execution.EventBrokerReject:  execution.StateReleased,
			execution.EventNothingFilled: execution.StateReleased,
		},
	}
}

// modes is every fief mode and one outside the set, under which an intent can
// only end.
func modes() []fiefs.Mode { return append(fiefs.Modes(), "yolo") }

// d249Order is every edge of the order's machine of D-249, written out here so
// the test does not read the table it checks.
func d249Order() map[execution.OrderState]map[execution.Event]execution.OrderState {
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
		execution.OrderCommitted: {
			execution.EventLateFill:  execution.OrderCommitted,
			execution.EventReconcile: execution.OrderReconciled,
		},
		execution.OrderReconciled: {execution.EventLateFill: execution.OrderReconciled},
	}
}

// routes is every route and one outside the set.
func routes() []execution.Route { return append(execution.Routes(), "pigeon", "") }

// d249Start is how a routed intent's order starts, given its route, the edges
// that link the two machines: working once the broker accepts it, or once the
// order placed by hand is handed in, and cancelled on a kill, an expiry or the
// agent's withdrawal confirmed before that.
func d249Start(route execution.Route) map[execution.Event]execution.OrderState {
	starts := map[execution.Event]execution.OrderState{
		execution.EventKill:   execution.OrderCancelled,
		execution.EventExpire: execution.OrderCancelled,
		execution.EventCancel: execution.OrderCancelled,
	}
	switch route {
	case execution.RouteByHand:
		starts[execution.EventHandIn] = execution.OrderWorking
	case execution.RouteBroker:
		starts[execution.EventBrokerAccept] = execution.OrderWorking
	default:
		return nil
	}
	return starts
}

// TestTransitionFollowsD249 checks every triple of a fief's mode, an intent's
// state and an event: each edge of the intent's machine leads where D-249 and
// the mode's path say, and every other triple is refused with a
// *TransitionError naming it.
func TestTransitionFollowsD249(t *testing.T) {
	t.Parallel()
	for _, mode := range modes() {
		for _, from := range execution.States() {
			for _, event := range execution.Events() {
				t.Run(string(mode)+"/"+string(from)+"/"+string(event), func(t *testing.T) {
					t.Parallel()
					got, err := execution.Transition(mode, from, event)
					want, allowed := d249Intent(mode)[from][event]
					checkEdge(t, got, err, want, allowed, func(err error) bool {
						te, ok := errors.AsType[*execution.TransitionError](err)
						return ok && te.Mode == mode && te.From == from && te.Event == event
					})
				})
			}
		}
	}
}

// TestOrderTransitionFollowsD249 checks every pair of an order's state and an
// event against the order's machine, as TestTransitionFollowsD249 does for
// the intent's.
func TestOrderTransitionFollowsD249(t *testing.T) {
	t.Parallel()
	for _, from := range execution.OrderStates() {
		for _, event := range execution.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				got, err := execution.OrderTransition(from, event)
				want, allowed := d249Order()[from][event]
				checkEdge(t, got, err, want, allowed, func(err error) bool {
					te, ok := errors.AsType[*execution.OrderTransitionError](err)
					return ok && te.From == from && te.Event == event
				})
			})
		}
	}
}

// TestOrderStartFollowsD249 checks every pair of an intent's route and an event
// against the edges from a routed intent to its order, and that every other
// pair is refused with a *TransitionError from routed naming it.
func TestOrderStartFollowsD249(t *testing.T) {
	t.Parallel()
	for _, route := range routes() {
		for _, event := range execution.Events() {
			t.Run(string(route)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				got, err := execution.OrderStart(route, event)
				want, allowed := d249Start(route)[event]
				checkEdge(t, got, err, want, allowed, func(err error) bool {
					te, ok := errors.AsType[*execution.TransitionError](err)
					return ok && te.Route == route && te.From == execution.StateRouted && te.Event == event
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

// TestTransitionCountsD249Edges guards the cross products above: the intent's
// machine draws 13 edges in manual, approve_each and autotrade, D-249's 11 and the
// agent's withdrawal from reserved and awaiting approval; 10 of them end an intent
// under any mode, one outside the set included, and 2 more do in draft_only, which
// release what a higher mode left; the order's machine draws 17, a late fill in
// cancelled, filled, committed and reconciled among them; their link 4 for each
// route, the withdrawal among them; and no edge leads out of a final state.
func TestTransitionCountsD249Edges(t *testing.T) {
	t.Parallel()
	want := map[fiefs.Mode]int{
		fiefs.ModeDraftOnly: 12, fiefs.ModeManual: 13, fiefs.ModeApproveEach: 13, fiefs.ModeAutotrade: 13, "yolo": 10,
	}
	for _, mode := range modes() {
		transition := func(from execution.State, event execution.Event) (execution.State, error) {
			return execution.Transition(mode, from, event)
		}
		if got := countEdges(t, execution.States(), transition); got != want[mode] {
			t.Errorf("%s: %d intent edges; want %d", mode, got, want[mode])
		}
	}
	for _, route := range execution.Routes() {
		starts := 0
		for _, event := range execution.Events() {
			if _, err := execution.OrderStart(route, event); err == nil {
				starts++
			}
		}
		if starts != 4 {
			t.Errorf("%s: %d linking edges; want 4", route, starts)
		}
	}
	if orderEdges := countEdges(t, execution.OrderStates(), execution.OrderTransition); orderEdges != 17 {
		t.Fatalf("%d order edges; want 17", orderEdges)
	}
}

// countEdges counts the pairs of states and events transition allows, and
// fails the test on an edge that leads out of a final state to another one.
func countEdges[S interface {
	~string
	Final() bool
}](t *testing.T, states []S, transition func(S, execution.Event) (S, error)) int {
	t.Helper()
	allowed := 0
	for _, from := range states {
		for _, event := range execution.Events() {
			to, err := transition(from, event)
			if err != nil {
				continue
			}
			allowed++
			if from.Final() && to != from {
				t.Errorf("final state %s has an edge out on %s", from, event)
			}
		}
	}
	return allowed
}
