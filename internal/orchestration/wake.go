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
	// FailureAgent is an agent that was told what the wake says and ended in an error.
	FailureAgent Failure = "agent"
	// FailureNotStarted is an agent that the runner never said was awake: it couldn't be
	// started, and was told nothing.
	FailureNotStarted Failure = "not_started"
	// FailureCoreLost is a wake whose core was gone before it could end it, so how far the
	// agent came isn't known.
	FailureCoreLost Failure = "core_lost"
	// FailureCoreStopped is a wake cut short because the core was shutting down.
	FailureCoreStopped Failure = "core_stopped"
)

// BlamesEvents says whether a wake that ended so may have failed for what the agent was
// told: it was awake, and failed or hung by itself. Nobody stopped it, and what ran it
// didn't fail.
func BlamesEvents(state WakeState, failure Failure) bool {
	return state == WakeTimedOut || (state == WakeFailed && failure == FailureAgent)
}

// Reached says whether a wake that ended so did what a wake is for: it reached the agent, or
// something known was in its way. Else (Unheard) nobody knows why the agent slept, and the
// owner has to.
func Reached(state WakeState, failure Failure, block Block, awake bool) bool {
	return state.Ended() && !Unheard(state, failure, block, awake)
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

// Limits are the settings of the install about wakes: how long the parts of one may take,
// how many may fail, and how long they are kept. DefaultLimits has each one's default.
type Limits struct {
	// Start is how long a recorded wake waits to be started before it is asked for
	// again.
	Start time.Duration
	// Run is how long an agent may work in one wake.
	Run time.Duration
	// Stop is how long stopping it may take. A wake still running after both, and a minute
	// for its core to store how it ended, is one whose core crashed, and any other
	// replica ends it.
	Stop time.Duration
	// Prices is how long after the close a scheduled wake waits at most for the day's
	// prices. Then the agent wakes without them, and is told so.
	Prices time.Duration
	// Failures is after how many failed wakes in a row the owner is told.
	Failures int
	// KeepEvents is how long an event is kept once the last wake that took it ended. One
	// that is delivered again after that is a new one. KeepWakes is how long a wake is kept
	// once it ended, at least as long as its events.
	KeepEvents, KeepWakes time.Duration
}

// maxPrices is the longest a scheduled wake may wait for prices: one that waited until
// the next close would wait again for that one's, and never start.
const maxPrices = 12 * time.Hour

// DefaultLimits returns the limits of an install that sets none.
func DefaultLimits() Limits {
	const (
		start, run, stop = 10 * time.Minute, 30 * time.Minute, 15 * time.Second
		prices           = 4 * time.Hour
		failures         = 3
		day              = 24 * time.Hour
		events, wakes    = 90 * day, 365 * day
	)
	return Limits{Start: start, Run: run, Stop: stop, Prices: prices, Failures: failures, KeepEvents: events, KeepWakes: wakes}
}

// ErrInvalidLimits reports limits that no wake can keep to.
var ErrInvalidLimits = errors.New("a wake's limits are above zero, prices are waited for 12 hours at most, and a wake is kept as long as its events")

// Check fails with ErrInvalidLimits unless every limit is above zero, and the time for the
// prices is over well before the next close, and no wake is forgotten before its events.
func (l Limits) Check() error {
	if l.Start <= 0 || l.Run <= 0 || l.Stop <= 0 || l.Prices <= 0 || l.Prices > maxPrices || l.Failures <= 0 || l.KeepEvents <= 0 || l.KeepWakes < l.KeepEvents {
		return ErrInvalidLimits
	}
	return nil
}

// Late is how long after it was due a scheduled wake may still end by itself: it waits for the
// prices, then for its place, and runs its time, and its end is stored. One that hasn't by then
// is late.
func (l Limits) Late() time.Duration { return l.Prices + l.Start + l.Run + l.Stop + storing }

// storing is what a core gets beside Run and Stop to store that a wake started and ended, so
// that one that stops an agent slowly isn't taken for crashed.
const storing = time.Minute

// Overdue returns when a wake that got to the state at `at` is overdue: one that
// should have started, or that should have ended.
func (l Limits) Overdue(state WakeState, at time.Time) time.Time {
	if state == WakeRunning {
		return at.Add(l.Run + l.Stop + storing)
	}
	return at.Add(l.Start)
}
