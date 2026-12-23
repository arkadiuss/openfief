package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// p24 is every edge of D-239's diagram, and lowering a suspended fief's mode,
// written out here so the test does not read the table it checks.
func p24() map[fiefs.State]map[fiefs.Event]fiefs.State {
	return map[fiefs.State]map[fiefs.Event]fiefs.State{
		fiefs.StateProposed: {
			fiefs.EventApprove:  fiefs.StateApproved,
			fiefs.EventReject:   fiefs.StateClosed,
			fiefs.EventWithdraw: fiefs.StateClosed,
		},
		fiefs.StateApproved: {
			fiefs.EventActivate: fiefs.StateActive,
			fiefs.EventExpire:   fiefs.StateClosed,
		},
		fiefs.StateActive: {
			fiefs.EventChangeLease:    fiefs.StateActive,
			fiefs.EventChangeMode:     fiefs.StateActive,
			fiefs.EventChangeSettings: fiefs.StateActive,
			fiefs.EventSuspend:        fiefs.StateSuspended,
			fiefs.EventRevoke:         fiefs.StateRevoked,
			fiefs.EventClose:          fiefs.StateClosed,
		},
		fiefs.StateSuspended: {
			fiefs.EventChangeMode: fiefs.StateSuspended,
			fiefs.EventReapprove:  fiefs.StateActive,
			fiefs.EventRevoke:     fiefs.StateRevoked,
			fiefs.EventClose:      fiefs.StateClosed,
		},
	}
}

// TestTransitionFollowsP24 checks every pair of a state and an event: each
// edge of D-239's diagram leads where the diagram says, and every other pair
// is refused with a *TransitionError naming it.
func TestTransitionFollowsP24(t *testing.T) {
	t.Parallel()
	edges := p24()
	for _, from := range fiefs.States() {
		for _, event := range fiefs.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				checkTransition(t, edges, from, event)
			})
		}
	}
}

// checkTransition checks Transition(from, event) against D-239's edges.
func checkTransition(t *testing.T, edges map[fiefs.State]map[fiefs.Event]fiefs.State, from fiefs.State, event fiefs.Event) {
	t.Helper()
	got, err := fiefs.Transition(from, event)
	want, allowed := edges[from][event]
	if allowed {
		if err != nil || got != want {
			t.Fatalf("Transition(%s, %s) = %q, %v; want %q", from, event, got, err, want)
		}
		return
	}
	te, ok := errors.AsType[*fiefs.TransitionError](err)
	if !ok || !errors.Is(err, fiefs.ErrTransition) || te.From != from || te.Event != event {
		t.Fatalf("Transition(%s, %s) = %q, %v; want a *TransitionError", from, event, got, err)
	}
}

// TestTransitionCountsP24Edges guards the cross product above: D-239 draws 12
// edges between states and two more from active to active, a change of mode
// and of a setting, and a suspended fief's lowered mode adds one from suspended to suspended;
// the final states have none out.
func TestTransitionCountsP24Edges(t *testing.T) {
	t.Parallel()
	allowed := 0
	for _, from := range fiefs.States() {
		for _, event := range fiefs.Events() {
			if _, err := fiefs.Transition(from, event); err == nil {
				allowed++
				if from.Final() {
					t.Errorf("final state %s has an edge out on %s", from, event)
				}
			}
		}
	}
	const p24Edges = 15
	if allowed != p24Edges {
		t.Fatalf("%d edges allowed; D-239 draws %d", allowed, p24Edges)
	}
}

// TestTransitionRefusesUnknownStates checks that a state or an event outside
// the closed sets is refused, never mapped.
func TestTransitionRefusesUnknownStates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		from  fiefs.State
		event fiefs.Event
	}{
		{"empty state", "", fiefs.EventApprove},
		{"unknown state", "paused", fiefs.EventApprove},
		{"empty event", fiefs.StateProposed, ""},
		{"unknown event", fiefs.StateActive, "liquidate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := fiefs.Transition(tt.from, tt.event); !errors.Is(err, fiefs.ErrTransition) {
				t.Fatalf("Transition(%q, %q) = %v; want ErrTransition", tt.from, tt.event, err)
			}
		})
	}
}
