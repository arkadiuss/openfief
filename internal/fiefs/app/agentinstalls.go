package app

import (
	"context"
	"errors"
	"fmt"
)

var (
	// ErrAgentNotInstalled reports an approval of a fief whose agent isn't installed: its
	// money would be leased to nobody. It ends the request that the owner signed, so once
	// the agent's plugin is installed they ask for a new approval.
	ErrAgentNotInstalled = errors.New("the fief's agent isn't installed: install its plugin, then ask for a new approval")
	// ErrAgentUnknown reports that nobody can tell now which install the agent is.
	ErrAgentUnknown = errors.New("it isn't known yet whether the fief's agent is installed")
)

// AgentInstalls says which install of its plugin an agent is, so that an approval leases
// the fief to that one and to no later one of its name. It is asked in the transaction of
// the approval, so it makes no network call.
type AgentInstalls interface {
	// AgentInstall returns the UID of the agent's plugin instance, and empty when none is
	// installed. It fails while it can't tell.
	AgentInstall(ctx context.Context, agent AgentID) (string, error)
}

// WithAgentInstalls returns s keeping with each approval the install agents names. Without
// it every approval of a fief fails with ErrAgentUnknown.
func (s *Fiefs) WithAgentInstalls(agents AgentInstalls) *Fiefs {
	out := *s
	out.installs = agents
	return &out
}

// AgentInstall returns the install an approval of the fief r leases it to now. It fails,
// and the approval with it, with ErrAgentNotInstalled when there is none and with
// ErrAgentUnknown while that can't be told.
func (s *Fiefs) AgentInstall(ctx context.Context, r *Record) (string, error) {
	if s.installs == nil {
		return "", ErrAgentUnknown
	}
	uid, err := s.installs.AgentInstall(ctx, r.Agent)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrAgentUnknown, err)
	}
	if uid == "" {
		return "", ErrAgentNotInstalled
	}
	return uid, nil
}
