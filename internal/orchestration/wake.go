package orchestration

import (
	"errors"
	"fmt"
	"time"
)

// WakeState is how far a wake has come.
type WakeState string

// The states of a wake, a closed set. A wake is recorded before anything starts,
// and ends once, in one of the last three.
const (
	WakeRecorded WakeState = "recorded"
	WakeRunning  WakeState = "running"
	WakeDone     WakeState = "done"
	WakeFailed   WakeState = "failed"
	WakeTimedOut WakeState = "timed_out"
)

// Ended says whether the state is one a wake ends in.
func (s WakeState) Ended() bool { return s == WakeDone || s == WakeFailed || s == WakeTimedOut }

// Failure is why a wake failed.
type Failure string

// The failures, a closed set.
const (
	// FailureBlocked is a wake that was in the way of a Block (which says why): it never
	// started, since the agent couldn't be woken any more once its turn came, or it was
	// stopped.
	FailureBlocked Failure = "blocked"
	// FailureAgent is an agent that couldn't be started or ended in an error.
	FailureAgent Failure = "agent"
	// FailureCoreStopped is a wake cut short because the core was shutting down.
	FailureCoreStopped Failure = "core_stopped"
)

// BlamesEvents says whether a wake that ended so may have failed for what the agent was
// told: it failed or hung by itself, and nobody stopped it.
func BlamesEvents(state WakeState, failure Failure) bool {
	return state == WakeTimedOut || (state == WakeFailed && failure == FailureAgent)
}

// ErrWakeTransition reports a step a wake can't take from its state.
var ErrWakeTransition = errors.New("the wake can't go from its state to that one")

// CheckTransition fails with ErrWakeTransition unless a wake may go from one state
// to the other. One that never started ends as failed only.
func CheckTransition(from, to WakeState) error {
	switch from {
	case WakeRecorded:
		if to == WakeRunning || to == WakeFailed {
			return nil
		}
	case WakeRunning:
		if to.Ended() {
			return nil
		}
	case WakeDone, WakeFailed, WakeTimedOut:
	}
	return fmt.Errorf("%w: from %q to %q", ErrWakeTransition, from, to)
}

// Limits are how long the parts of a wake may take.
type Limits struct {
	// Start is how long a recorded wake waits to be started before it is asked for
	// again.
	Start time.Duration
	// Run is how long an agent may work in one wake.
	Run time.Duration
	// Stop is how long stopping it may take. A wake still running that long after its
	// time is one whose core crashed, and any other replica ends it.
	Stop time.Duration
}

// ErrInvalidLimits reports limits that leave no time.
var ErrInvalidLimits = errors.New("a wake's limits are above zero")

// Check fails with ErrInvalidLimits unless every limit is above zero.
func (l Limits) Check() error {
	if l.Start <= 0 || l.Run <= 0 || l.Stop <= 0 {
		return ErrInvalidLimits
	}
	return nil
}

// Overdue returns when a wake that got to the state at `at` is overdue: one that
// should have started, or that should have ended.
func (l Limits) Overdue(state WakeState, at time.Time) time.Time {
	if state == WakeRunning {
		return at.Add(l.Run + l.Stop)
	}
	return at.Add(l.Start)
}
