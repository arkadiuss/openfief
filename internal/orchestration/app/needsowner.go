package app

import (
	"context"
	"errors"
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

// Unwoken is an active fief whose agent should have been reached long ago: by the wake planned
// for then, or, when Planned is zero, by any at all since Since, as no wake could be planned
// since then. Unreached says that wakes were tried and each since Since failed before anything was
// heard of the agent: that stays the same from one planned wake to the next, so the owner is told
// once. Unreadable says that what is stored of the fief makes no sense, so
// that nothing wakes its agent and nobody can say since when.
type Unwoken struct {
	Fief           fiefs.ID
	Planned, Since time.Time
	Unreached      bool
	Unreadable     bool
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
// read, or a runner that starts none. With them are those of Unreached, whose wakes in a row
// reached nobody, also when none of them was planned: to the owner both are one thing. It says
// none while agents are known to be off, or their permissions not to be enforced: then none
// is to be woken. Nor is one of a fief whose agent was lost (orchestration.BlockAgentLost),
// which the owner is told of apart. A fief whose records make no sense (ErrUnreadable) is one of
// them, and keeps no other from being told of. Any other error fails, since it says nothing of
// the fief.
func (s *Wakes) Unwoken(ctx context.Context) ([]Unwoken, error) {
	if s.asleep(ctx) {
		return nil, nil
	}
	followable, err := s.Fiefs.Followable(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for agents that weren't woken: %w", err)
	}
	unreached, err := s.Unreached(ctx)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	var out []Unwoken
	for _, id := range followable {
		u, late, err := s.waits(ctx, id, now)
		switch {
		case errors.Is(err, ErrUnreadable):
			out = append(out, Unwoken{Fief: id, Unreadable: true})
		case err != nil:
			return nil, fmt.Errorf("looking for agents that weren't woken: %w", err)
		case u.among(unreached) || late:
			out = append(out, u)
		}
	}
	return out, nil
}

// among says whether the fief is among those unreached, and notes since when.
func (u *Unwoken) among(unreached []Unreached) bool {
	at := slices.IndexFunc(unreached, func(r Unreached) bool { return r.Fief == u.Fief })
	if at < 0 {
		return false
	}
	u.Planned, u.Since, u.Unreached = time.Time{}, unreached[at].Since, true
	return true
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

// waits returns since when the fief waits for its agent, and whether that is longer than a wake
// may take. It is of no fief when the fief isn't active or has lost its agent.
func (s *Wakes) waits(ctx context.Context, id fiefs.ID, now time.Time) (Unwoken, bool, error) {
	view, err := s.Fiefs.View(ctx, id)
	if err != nil || view.State != fiefs.StateActive || view.Leased == orchestration.No {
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
	return u, !since.After(now.Add(-s.Limits.Late())), nil
}

// Why returns why the agent was told to stop, empty when its time was up.
func (u *Unstopped) Why() string {
	if u.For.Block != "" {
		return string(u.For.Block)
	}
	return string(u.For.Failure)
}
