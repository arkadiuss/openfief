package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// Failing is a fief whose agent failed in every wake since the time.
type Failing struct {
	Fief  fiefs.ID
	Since time.Time
}

// Unreached is a fief that no wake reached the agent of since the time, though nothing known
// was in the way.
type Unreached struct {
	Fief  fiefs.ID
	Since time.Time
}

// Unreached returns the active and suspended fiefs whose last wakes reached no agent
// (orchestration.Unheard), as many in a row as Limits.Failures: an agent that can't be
// started, as with a bad image or no room for it. The owner has to know.
func (s *Wakes) Unreached(ctx context.Context) ([]Unreached, error) {
	found, err := s.Store.UnreachedFiefs(ctx, s.Limits.Failures)
	if err != nil || len(found) == 0 {
		return nil, wrapped("looking for agents that couldn't be woken", err)
	}
	followable, err := s.Fiefs.Followable(ctx)
	if err != nil {
		return nil, wrapped("looking for agents that couldn't be woken", err)
	}
	return slices.DeleteFunc(found, func(f Unreached) bool { return !slices.Contains(followable, f.Fief) }), nil
}

// wrapped says what was being done when err isn't nil.
func wrapped(doing string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", doing, err)
}

// Failing returns the active and suspended fiefs whose last wakes failed, as many in a row as
// Limits.Failures: what the owner has to know. A wake that was stopped, or cut short by
// the core, is neither a failure nor an end to them.
func (s *Wakes) Failing(ctx context.Context) ([]Failing, error) {
	found, err := s.Store.FailingFiefs(ctx, s.Limits.Failures)
	if err != nil {
		return nil, fmt.Errorf("looking for agents that keep failing: %w", err)
	}
	if len(found) == 0 {
		return nil, nil
	}
	followable, err := s.Fiefs.Followable(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for agents that keep failing: %w", err)
	}
	return slices.DeleteFunc(found, func(f Failing) bool { return !slices.Contains(followable, f.Fief) }), nil
}
