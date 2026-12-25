package app

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// forgetAtOnce is how many events or wakes one transaction deletes at most, so that a long
// backlog holds up nothing else.
const forgetAtOnce = 500

// Forget deletes the events and the wakes that were kept long enough (Limits.KeepEvents,
// Limits.KeepWakes). The audit log keeps the states of each. An event no wake has told the
// agent of stays, and so does one that was set aside: the owner is to see it. It is run
// once a day.
func (s *Wakes) Forget(ctx context.Context) error {
	now := s.Now()
	return errors.Join(
		forget(ctx, "events", now.Add(-s.Limits.KeepEvents), s.Store.ForgetEvents),
		forget(ctx, "wakes", now.Add(-s.Limits.KeepWakes), s.Store.ForgetWakes),
	)
}

// forget deletes what is older than the time, some at a time.
func forget(ctx context.Context, what string, before time.Time, some func(ctx context.Context, before time.Time, most int) (int, error)) error {
	for {
		n, err := some(ctx, before, forgetAtOnce)
		if err != nil {
			return fmt.Errorf("forgetting old %s: %w", what, err)
		}
		if n < forgetAtOnce {
			return nil
		}
	}
}
