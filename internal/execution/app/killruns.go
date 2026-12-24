package app

import (
	"errors"
	"sync"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// killRuns has one process stop the fiefs of a scope once at a time: whoever asks
// while that goes on shares the run after it with everyone else who did. That one
// begins after each of their kills was recorded, so it finishes them all.
type killRuns struct {
	mu sync.Mutex
	// last is each scope's newest run that isn't over.
	last map[fiefsapp.Scope]*killRun
}

// errAbandoned reports that whoever did the work for others didn't come to its end.
var errAbandoned = errors.New("the work was abandoned")

// killRun is one time through all that a scope's kills leave to do.
type killRun struct {
	// told are those who asked for it, and recorded says that each did for a kill that
	// was recorded. Both are settled once it has begun.
	told     []*telling
	recorded bool
	begun    bool
	// before is the run it waits for, if any, and done is closed when it is over with
	// err.
	before *killRun
	done   chan struct{}
	err    error
}

// join does the work for the scope in a run that begins from now on, or waits for the
// one that does it for others too, and returns what came of it.
func (k *killRuns) join(scope fiefsapp.Scope, recorded bool, told *telling, work func(*killRun) error) error {
	run, first := k.next(scope, recorded, told)
	if first {
		k.do(scope, run, work)
	}
	<-run.done
	return run.err
}

// next returns the scope's run that hasn't begun, and whether the caller is its first
// and has to do it.
func (k *killRuns) next(scope fiefsapp.Scope, recorded bool, told *telling) (*killRun, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	last := k.last[scope]
	if last != nil && !last.begun {
		last.told, last.recorded = append(last.told, told), last.recorded && recorded
		return last, false
	}
	if k.last == nil {
		k.last = map[fiefsapp.Scope]*killRun{}
	}
	run := &killRun{told: []*telling{told}, recorded: recorded, before: last, done: make(chan struct{})}
	k.last[scope] = run
	return run, true
}

// do does the work of the run once the one before it is over. When the work panics, the
// others who wait for it get errAbandoned.
func (k *killRuns) do(scope fiefsapp.Scope, run *killRun, work func(*killRun) error) {
	if run.before != nil {
		<-run.before.done
	}
	k.mu.Lock()
	run.begun, run.before = true, nil
	k.mu.Unlock()
	defer func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.last[scope] == run {
			delete(k.last, scope)
		}
		close(run.done)
	}()
	run.err = errAbandoned
	run.err = work(run)
}
