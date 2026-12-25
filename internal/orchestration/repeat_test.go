package orchestration_test

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/orchestration"
)

func TestUnheard(t *testing.T) {
	t.Parallel()
	const failed = orchestration.WakeFailed
	for _, tt := range []struct {
		state   orchestration.WakeState
		failure orchestration.Failure
		block   orchestration.Block
		awake   bool
		want    bool
	}{
		{failed, orchestration.FailureNotStarted, "", false, true},
		{failed, orchestration.FailureCoreLost, "", false, true},
		{failed, orchestration.FailureCoreLost, "", true, false},
		{failed, orchestration.FailureCoreStopped, "", false, true},
		{failed, orchestration.FailureCoreStopped, "", true, false},
		{failed, orchestration.FailureBlocked, orchestration.BlockUnknown, false, true},
		{failed, orchestration.FailureBlocked, orchestration.BlockKill, false, false},
		{failed, orchestration.FailureBlocked, orchestration.BlockAgentsOff, false, false},
		{failed, orchestration.FailureAgent, "", false, false},
		{orchestration.WakeTimedOut, "", "", true, false},
		{orchestration.WakeDone, "", "", true, false},
		{orchestration.WakeRunning, "", "", false, false},
	} {
		if got := orchestration.Unheard(tt.state, tt.failure, tt.block, tt.awake); got != tt.want {
			t.Errorf("%s %s %s, awake %t: %t", tt.state, tt.failure, tt.block, tt.awake, got)
		}
	}
}

// TestAgain checks when a wake that reached nobody is tried again, if it is.
func TestAgain(t *testing.T) {
	t.Parallel()
	due := time.Date(2026, 11, 9, 16, 0, 0, 0, time.UTC)
	first := orchestration.Attempt{Cause: orchestration.CauseSchedule, Try: 1, For: due, Ended: due.Add(time.Hour), Unheard: true}
	with := func(set func(a *orchestration.Attempt)) orchestration.Attempt {
		a := first
		set(&a)
		return a
	}
	for name, tt := range map[string]struct {
		a orchestration.Attempt
		// after is how long after the wake's end it is tried again, zero for never.
		after time.Duration
	}{
		"the first":         {first, 5 * time.Minute},
		"the second":        {with(func(a *orchestration.Attempt) { a.Try = 2 }), 15 * time.Minute},
		"the third":         {with(func(a *orchestration.Attempt) { a.Try = 3 }), 0},
		"one it heard":      {with(func(a *orchestration.Attempt) { a.Unheard = false }), 0},
		"one given up":      {with(func(a *orchestration.Attempt) { a.GivenUp = true }), 0},
		"none":              {orchestration.Attempt{}, 0},
		"late in its day":   {with(func(a *orchestration.Attempt) { a.Ended = due.Add(24*time.Hour - 6*time.Minute) }), 5 * time.Minute},
		"after its day":     {with(func(a *orchestration.Attempt) { a.Ended = due.Add(24*time.Hour - 5*time.Minute) }), 0},
		"on another day":    {with(func(a *orchestration.Attempt) { a.Ended = due.Add(30 * time.Hour) }), 0},
		"one of the events": {with(func(a *orchestration.Attempt) { a.Cause = orchestration.CauseEvent }), 5 * time.Minute},
	} {
		at, again := tt.a.Again()
		if again != (tt.after > 0) || (again && !at.Equal(tt.a.Ended.Add(tt.after))) {
			t.Errorf("%s: %t, at %s; want it %s after its end", name, again, at, tt.after)
		}
		if tt.a.Pending(tt.a.Ended) != again || tt.a.Pending(due.Add(24*time.Hour)) {
			t.Errorf("%s: whether it is to be tried again changes before its day is over, or not then", name)
		}
	}
}

// TestFeedbackRoom checks how a full wake's places are shared between the owner's feedback and other
// events.
func TestFeedbackRoom(t *testing.T) {
	t.Parallel()
	for _, tt := range [][3]int{{0, 0, 0}, {3, 4, 3}, {60, 0, 50}, {60, 4, 46}, {60, 200, 40}, {1, 200, 1}, {45, 30, 40}, {0, 80, 0}} {
		if fed := orchestration.FeedbackRoom(tt[0], tt[1]); fed != tt[2] {
			t.Errorf("of %d feedbacks beside %d other events %d are told, want %d", tt[0], tt[1], fed, tt[2])
		}
	}
}
