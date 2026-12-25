package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// StopOverdue is how long an agent may still run after it was first told to stop before
// the owner has to know. It is told again every minute until then, and after.
const StopOverdue = 5 * time.Minute

// Unwoken is an active fief whose agent should have been reached long ago: by the wake planned
// for then, or, when Planned is zero, by any at all, since no wake could be planned since Since.
type Unwoken struct {
	Fief           fiefs.ID
	Planned, Since time.Time
}

// Unstopped is an agent that still runs though it was told to stop: since when, and how its
// wake ends once it is stopped.
type Unstopped struct {
	Fief  fiefs.ID
	Agent fiefsapp.AgentID
	Since time.Time
	For   End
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

// Unwoken returns the active fiefs that no agent was reached for, longer ago than a wake may take
// (Limits.Late), whatever the reason is: no worker, a switch or a calendar that can't be
// read, or a runner that starts none. It says none while agents are known to be off, or
// their permissions not to be enforced: then none is to be woken.
func (s *Wakes) Unwoken(ctx context.Context) ([]Unwoken, error) {
	if s.asleep(ctx) {
		return nil, nil
	}
	followable, err := s.Fiefs.Followable(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for agents that weren't woken: %w", err)
	}
	before := s.Now().Add(-s.Limits.Late())
	var out []Unwoken
	for _, id := range followable {
		u, late, err := s.waits(ctx, id, before)
		if err != nil {
			return nil, fmt.Errorf("looking for agents that weren't woken: %w", err)
		}
		if late {
			out = append(out, u)
		}
	}
	return out, nil
}

// asleep says whether agents are known to be off or not to have their permissions enforced.
func (s *Wakes) asleep(ctx context.Context) bool {
	for _, ask := range []func(context.Context) (bool, error){s.Switches.AgentsOn, s.Switches.PermissionsEnforced} {
		if on, err := ask(ctx); err == nil && !on {
			return true
		}
	}
	return false
}

// waits says whether the fief is active and has waited for its agent since before.
func (s *Wakes) waits(ctx context.Context, id fiefs.ID, before time.Time) (Unwoken, bool, error) {
	view, err := s.Fiefs.View(ctx, id)
	if err != nil || view.State != fiefs.StateActive {
		return Unwoken{}, false, err //nolint:wrapcheck // the caller says what was read
	}
	f, err := s.Store.Follow(ctx, id)
	if err != nil {
		return Unwoken{}, false, err //nolint:wrapcheck // as above
	}
	u := Unwoken{Fief: id, Planned: f.Planned}
	since := f.Planned
	if since.IsZero() {
		// Its last look that dealt with a wake, or its approval, whichever is later.
		if u.Since = f.Through; view.ActiveSince.After(u.Since) {
			u.Since = view.ActiveSince
		}
		since = u.Since
	}
	return u, !since.After(before), nil
}
