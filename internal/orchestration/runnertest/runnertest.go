// Package runnertest is a runner that wakes no agent, for tests: it does what the
// test scripts, tells which wakes it ran, stopped and ran at once, and keeps the promises
// of app.Runner, or breaks the one a test wants to see the use of.
package runnertest

import (
	"context"
	"slices"
	"sync"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

var _ app.Runner = (*Runner)(nil)

// Promise is one of those app.Runner's documentation has.
type Promise string

// The promises a Runner can break, a closed set. The fourth, the core's grace period, is
// no runner's: OnStop has the core killed while it stops a wake.
const (
	// StoppedNeverStarts broken, Run starts a wake that was stopped.
	StoppedNeverStarts Promise = "stopped never starts"
	// StopsTheWakeOnly broken, Stop stops whatever wake of the fief runs.
	StopsTheWakeOnly Promise = "stops the wake only"
	// ReturnsWithItsContext broken, Run returns only when the script does.
	ReturnsWithItsContext Promise = "returns with its context"
)

// Runner is a scripted app.Runner. The zero value ends every wake at once, done, and
// keeps every promise.
type Runner struct {
	mu       sync.Mutex
	onRun    func(ctx context.Context, w *app.Wake) error
	onStop   func()
	stopErr  error
	startErr error
	broken   Promise
	ran      []app.Wake
	stopped  []app.WakeID
	awake    map[app.WakeID]awake
	together int
}

// awake is a wake that runs, and what ends it.
type awake struct {
	fief fiefs.ID
	end  context.CancelCauseFunc
}

// OnRun has fn be what the agent does in each wake from now on.
func (r *Runner) OnRun(fn func(ctx context.Context, w *app.Wake) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onRun = fn
}

// OnStop has fn run at the start of each Stop from now on.
func (r *Runner) OnStop(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onStop = fn
}

// FailStop has Stop fail with err, or work again with nil.
func (r *Runner) FailStop(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopErr = err
}

// FailStart has no agent start, and Run fail with err, or start them again with nil.
func (r *Runner) FailStart(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.startErr = err
}

// Break has the runner break the promise from now on.
func (r *Runner) Break(p Promise) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.broken = p
}

// Run runs the script for the wake, once it has said that the agent is awake.
func (r *Runner) Run(ctx context.Context, w *app.Wake, isAwake func()) error {
	running, end := context.WithCancelCause(ctx)
	defer end(nil)
	if err := r.begin(w, end); err != nil {
		return err
	}
	defer r.ended(w.ID)
	isAwake()
	r.mu.Lock()
	onRun, waits := r.onRun, r.broken == ReturnsWithItsContext
	r.mu.Unlock()
	if onRun == nil {
		return nil
	}
	if waits {
		return onRun(running, w)
	}
	done := make(chan error, 1)
	crash := make(chan any, 1)
	go func() {
		defer func() {
			if v := recover(); v != nil {
				crash <- v
			}
		}()
		done <- onRun(running, w)
	}()
	select {
	case v := <-crash:
		panic(v) // the core's, as a test has it
	case err := <-done:
		return err
	case <-running.Done():
		return context.Cause(running) //nolint:wrapcheck // the test reads it
	}
}

// Stop ends the wake if it runs, and notes that it was stopped.
func (r *Runner) Stop(_ context.Context, w *app.Wake) error {
	r.mu.Lock()
	onStop := r.onStop
	r.mu.Unlock()
	if onStop != nil {
		onStop()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopErr != nil {
		return r.stopErr
	}
	r.stopped = append(r.stopped, w.ID)
	for id, a := range r.awake {
		if id == w.ID || (r.broken == StopsTheWakeOnly && a.fief == w.Fief) {
			a.end(app.ErrWakeStopped)
		}
	}
	return nil
}

// Ran returns the wakes that were run, in the order they started.
func (r *Runner) Ran() []app.Wake {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]app.Wake(nil), r.ran...)
}

// Stopped returns the wakes that were stopped.
func (r *Runner) Stopped() []app.WakeID {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]app.WakeID(nil), r.stopped...)
}

// Together returns the most wakes of one fief that ran at the same time.
func (r *Runner) Together() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.together
}

// begin notes that the wake runs, unless it was stopped or none starts.
func (r *Runner) begin(w *app.Wake, end context.CancelCauseFunc) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.broken != StoppedNeverStarts && slices.Contains(r.stopped, w.ID) {
		return app.ErrWakeStopped
	}
	if r.startErr != nil {
		return r.startErr
	}
	if r.awake == nil {
		r.awake = map[app.WakeID]awake{}
	}
	r.ran = append(r.ran, *w)
	r.awake[w.ID] = awake{fief: w.Fief, end: end}
	n := 0
	for _, a := range r.awake {
		if a.fief == w.Fief {
			n++
		}
	}
	r.together = max(r.together, n)
	return nil
}

// ended notes that the wake runs no more.
func (r *Runner) ended(id app.WakeID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.awake, id)
}
