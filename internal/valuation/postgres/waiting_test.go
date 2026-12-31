package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/riverqueue/river/rivertype"
)

// TestJobsWait has a job come up on a queue that waits, one that doesn't now, one that can't tell
// and one that never does: it is worked only on the second and the last.
func TestJobsWait(t *testing.T) {
	t.Parallel()
	says := func(waits bool, err error) func(context.Context) (bool, error) {
		return func(context.Context) (bool, error) { return waits, err }
	}
	gate := waiting([]Job{{Queue: "waits", Waits: says(true, nil)}, {Queue: "goes on", Waits: says(false, nil)}, {Queue: "unread", Waits: says(false, context.DeadlineExceeded)}, {Queue: "never"}})
	for queue, want := range map[string]struct {
		worked bool
		err    error
	}{"waits": {}, "goes on": {worked: true}, "unread": {err: context.DeadlineExceeded}, "never": {worked: true}, Queue: {worked: true}} {
		worked := false
		err := gate.Work(t.Context(), &rivertype.JobRow{Queue: queue}, func(context.Context) error { worked = true; return nil })
		if worked != want.worked || !errors.Is(err, want.err) {
			t.Errorf("a job on the queue %q: worked %v, %v; want %v, %v", queue, worked, err, want.worked, want.err)
		}
	}
}
