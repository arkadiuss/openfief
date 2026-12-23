package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// sweepCalls is an askTicketSweeper that reports each sweep's time on calls,
// until its context ends, and fails a sweep with the next of errs, if any.
type sweepCalls struct {
	calls chan time.Time
	mu    sync.Mutex
	errs  []error
}

func (s *sweepCalls) ForgetExpiredAskTickets(ctx context.Context, now time.Time) (int64, error) {
	s.mu.Lock()
	var err error
	if len(s.errs) > 0 {
		err, s.errs = s.errs[0], s.errs[1:]
	}
	s.mu.Unlock()
	select {
	case s.calls <- now:
	case <-ctx.Done(): // the test stopped listening
	}
	return 0, err
}

// errSweepFailed is a sweep's failure whose text must stay out of the log.
var errSweepFailed = errors.New("SECRET-DATABASE-ERROR-TEXT")

// nextSweep waits for the next sweep of sweeper until deadline and checks it
// ran at want.
func nextSweep(t *testing.T, sweeper *sweepCalls, deadline <-chan time.Time, want time.Time) {
	t.Helper()
	select {
	case got := <-sweeper.calls:
		if !got.Equal(want) {
			t.Errorf("a sweep ran at %v, want the core's time %v", got, want)
		}
	case <-deadline:
		t.Fatal("the sweep never ran")
	}
}

// TestSweepAskTicketsRunsAtOnceAndOnItsScheduleUntilStopped checks that the
// core forgets expired admission tickets without waiting for a new question:
// a sweep at once, at the core's time, then one every interval, a failed sweep
// logged by its kind alone and tried again, and nothing after the core stops.
func TestSweepAskTicketsRunsAtOnceAndOnItsScheduleUntilStopped(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	sweeper := &sweepCalls{calls: make(chan time.Time), errs: []error{errSweepFailed}}
	var logs lockedBuffer
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		sweepAskTickets(ctx, sweeper, func() time.Time { return at }, time.Millisecond, slog.New(slog.NewTextHandler(&logs, nil)))
	}()
	deadline := time.After(10 * time.Second)
	nextSweep(t, sweeper, deadline, at) // at once, and it fails
	nextSweep(t, sweeper, deadline, at) // on the schedule, after the failure
	cancel()
	select {
	case <-done:
	case <-deadline:
		t.Fatal("the sweep did not stop with its context")
	}
	select {
	case <-sweeper.calls:
		t.Error("a sweep ran after the core stopped")
	default:
	}
	out := logs.String()
	if strings.Count(out, "could not be forgotten") != 1 || strings.Contains(out, errSweepFailed.Error()) {
		t.Errorf("logs = %q, want the one failed sweep logged by its kind, without the error's text", out)
	}
}
