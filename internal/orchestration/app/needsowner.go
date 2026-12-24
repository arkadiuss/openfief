package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// StopOverdue is how long an agent may still run after it was first told to stop before
// the owner has to know. It is told again every minute until then, and after.
const StopOverdue = 5 * time.Minute

// Unstopped is an agent that still runs though it was told to stop: since when, and for
// what, empty when its time was up.
type Unstopped struct {
	Fief  fiefs.ID
	Agent fiefsapp.AgentID
	Since time.Time
	For   orchestration.Block
}

// SetAside are the events of a fief that its agent isn't told of any more, since too many
// wakes that told it of them failed. Latest is when the last of them arrived.
type SetAside struct {
	Fief   fiefs.ID
	Events int
	Latest time.Time
}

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

// Unstopped returns the agents that were first told to stop StopOverdue ago or longer.
func (s *Wakes) Unstopped(ctx context.Context) ([]Unstopped, error) {
	found, err := s.Store.UnstoppedWakes(ctx, s.Now().Add(-StopOverdue))
	if err != nil {
		return nil, fmt.Errorf("looking for agents that weren't stopped: %w", err)
	}
	return found, nil
}

// SetAside returns the fiefs with events that were set aside.
func (s *Wakes) SetAside(ctx context.Context) ([]SetAside, error) {
	found, err := s.Store.SetAsideEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for events that were set aside: %w", err)
	}
	return found, nil
}
