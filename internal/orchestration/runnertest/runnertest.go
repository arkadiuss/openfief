// Package runnertest is a runner that wakes no agent, for tests: it does what the
// test scripts, and tells which wakes it ran, stopped and ran at once.
package runnertest

import (
	"context"
	"sync"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

var _ app.Runner = (*Runner)(nil)

// Runner is a scripted app.Runner. The zero value ends every wake at once, done.
type Runner struct {
	mu       sync.Mutex
	onRun    func(ctx context.Context, w *app.Wake) error
	stopErr  error
	ran      []app.Wake
	stopped  []app.WakeID
	running  map[fiefs.ID]int
	together int
}

// OnRun has fn be what the agent does in each wake from now on.
func (r *Runner) OnRun(fn func(ctx context.Context, w *app.Wake) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onRun = fn
}

// FailStop has Stop fail with err, or work again with nil.
func (r *Runner) FailStop(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopErr = err
}

// Run runs the script for the wake.
func (r *Runner) Run(ctx context.Context, w *app.Wake) error {
	r.mu.Lock()
	if r.running == nil {
		r.running = map[fiefs.ID]int{}
	}
	r.ran = append(r.ran, *w)
	r.running[w.Fief]++
	r.together = max(r.together, r.running[w.Fief])
	onRun := r.onRun
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.running[w.Fief]--
	}()
	if onRun == nil {
		return nil
	}
	return onRun(ctx, w)
}

// Stop notes that the wake was stopped.
func (r *Runner) Stop(_ context.Context, w *app.Wake) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopErr != nil {
		return r.stopErr
	}
	r.stopped = append(r.stopped, w.ID)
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
