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
