package orchestration

import "time"

// MaxTries is how many wakes are started at most for one thing that calls for a wake, while
// no agent hears of it.
const MaxTries = 3

// repeatWithin is how long after what a wake was for it may be tried again: a day. Later the
// agent learns of it in its next wake.
const repeatWithin = 24 * time.Hour

// Unheard says whether a wake that ended so reached no agent, though nothing known was in its
// way: none was started, or its core stopped or was gone before the agent was awake, or
// whether the agent may be woken couldn't be read any more. Nobody decided that, so the
// wake is tried again (Attempt). One the agent heard of never is.
func Unheard(state WakeState, failure Failure, block Block, awake bool) bool {
	if state != WakeFailed || awake {
		return false
	}
	switch failure {
	case FailureNotStarted, FailureCoreLost, FailureCoreStopped:
		return true
	case FailureBlocked:
		return block == BlockUnknown
	case FailureAgent:
	}
	return false
}

// Attempt is a fief's latest wake as it ended, for whether it is tried again. The zero value,
// none, isn't.
type Attempt struct {
	Cause Cause
	// Try counts the wakes for the same thing, from 1.
	Try int
	// For is when what the first of them was for happened: the close it was due at, or
	// when it was recorded for events.
	For   time.Time
	Ended time.Time
	// Unheard says that it reached no agent, and GivenUp that it isn't tried again since
	// something known got in the way after it.
	Unheard, GivenUp bool
}

// Again returns when the wake is tried again, and false if it isn't: after 5 minutes, then
// after 15, and only within a day of what it is for.
func (a *Attempt) Again() (time.Time, bool) {
	const pause = 5 * time.Minute
	if !a.Unheard || a.GivenUp || a.Try >= MaxTries {
		return time.Time{}, false
	}
	at := a.Ended.Add(time.Duration(2*a.Try-1) * pause) // once and three times
	return at, at.Before(a.For.Add(repeatWithin))
}

// Pending says whether the wake is to be tried again, now or later.
func (a *Attempt) Pending(now time.Time) bool {
	_, again := a.Again()
	return again && now.Before(a.For.Add(repeatWithin))
}
