package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

var (
	// ErrAgentNotInstalled reports an approval of a fief whose agent isn't installed: its
	// money would be leased to nobody. It ends the request that the owner signed, so once
	// the agent's plugin is installed they ask for a new approval.
	ErrAgentNotInstalled = errors.New("the fief's agent isn't installed: install its plugin, then ask for a new approval")
	// ErrAgentReplaced reports a change of a fief whose agent's plugin was installed again
	// since the owner signed for the one before, or leased the fief to it.
	ErrAgentReplaced = errors.New("the fief's agent isn't the one it was: its plugin was installed again")
	// ErrAgentUnknown reports that nobody can tell now which install the agent is.
	ErrAgentUnknown = errors.New("it isn't known yet whether the fief's agent is installed")
)

// AgentInstalls says which install of its plugin an agent is, so that an approval leases
// the fief to that one and to no later one of its name. It is asked in the transaction of
// the approval, so it makes no network call.
type AgentInstalls interface {
	// AgentInstall returns the install of the agent's plugin instance, zero when there is
	// none. It fails while it can't tell.
	AgentInstall(ctx context.Context, agent AgentID) (RunningAgent, error)
}

// AgentInstall is one install of an agent's plugin.
type AgentInstall struct {
	// UID tells it from a later one of the same name.
	UID string
	// Image is what it runs, and At when it was installed, to the second.
	Image string
	At    time.Time
}

// RunningAgent is the install of an agent there is now. The owner signs for the install; the
// rest only tells a later sight of it from an earlier one.
type RunningAgent struct {
	AgentInstall

	// Generation is the one of the plugin's resource, which rises with each change of it.
	Generation int64
}

// same reports whether a and b are the same install and run the same image.
func (a *AgentInstall) same(b *AgentInstall) bool {
	return a.UID == b.UID && a.Image == b.Image && a.At.Equal(b.At)
}

// WithAgentInstalls returns s keeping with each approval the install agents names. Without
// it every approval of a fief fails with ErrAgentUnknown.
func (s *Fiefs) WithAgentInstalls(agents AgentInstalls) *Fiefs {
	out := *s
	out.installs = agents
	return &out
}

// AgentInstall returns the install of the agent of the fief r there is now, which an
// approval of the fief leases it to. signed is the UID of the one the owner signed for, and
// empty when they weren't asked yet or the approval names none.
//
// It fails, and the approval with it, with ErrAgentReplaced when it is another, with
// ErrAgentNotInstalled when there is none and with ErrAgentUnknown while that can't be told.
func (s *Fiefs) AgentInstall(ctx context.Context, r *Record, signed string) (RunningAgent, error) {
	if s.installs == nil {
		return RunningAgent{}, ErrAgentUnknown
	}
	now, err := s.installs.AgentInstall(ctx, r.Agent)
	switch {
	case err != nil:
		return RunningAgent{}, fmt.Errorf("%w: %w", ErrAgentUnknown, err)
	case now.UID == "":
		return RunningAgent{}, ErrAgentNotInstalled
	case signed != "" && signed != now.UID:
		return RunningAgent{}, ErrAgentReplaced
	}
	return now, nil
}

// SameAgent fails as AgentInstall does unless the agent of the fief r that is installed now
// is the one the owner leased the fief to: whatever gives an agent more asks it.
func (s *Fiefs) SameAgent(ctx context.Context, r *Record) error {
	of, err := s.store.AccessOf(ctx, r.Fief.ID)
	if err != nil {
		return fmt.Errorf("reading which agent the fief is leased to: %w", err)
	}
	if of.AgentUID == "" {
		return ErrAgentReplaced
	}
	_, err = s.AgentInstall(ctx, r, of.AgentUID)
	return err
}

// raiseFor fails as SameAgent does when the lease to is larger than the one of r.
func (s *Fiefs) raiseFor(ctx context.Context, r *Record, to fiefs.Lease) error {
	if to.Amount().Amount().Cmp(r.Fief.Budget.Lease().Amount().Amount()) <= 0 {
		return nil
	}
	return s.SameAgent(ctx, r)
}
