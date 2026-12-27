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
	// ErrAgentNotRunning reports an approval of a fief whose agent is installed and runs no
	// version yet: its first waits for its grant or was refused. The owner signs only for an
	// image that runs. The request waits, since a version may run soon.
	ErrAgentNotRunning = errors.New("the fief's agent runs no version yet: approve what its plugin asks for first")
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
	AgentInstall(ctx context.Context, agent AgentID) (AgentInstall, error)
}

// AgentInstall is one install of an agent's plugin.
type AgentInstall struct {
	// UID tells it from a later one of the same name.
	UID string
	// Image is the version that runs, which the operator verified, and not one that waits for
	// its grant or was refused. It is empty when none runs. At is when the plugin was installed,
	// to the second.
	Image string
	At    time.Time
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
// ErrAgentNotInstalled when there is none, with ErrAgentNotRunning when no version of it runs and
// with ErrAgentUnknown while that can't be told.
func (s *Fiefs) AgentInstall(ctx context.Context, r *Record, signed string) (AgentInstall, error) {
	now, err := s.installed(ctx, r, signed)
	if err == nil && now.Image == "" {
		return AgentInstall{}, ErrAgentNotRunning
	}
	return now, err
}

// installed is AgentInstall for an agent of which no version may run.
func (s *Fiefs) installed(ctx context.Context, r *Record, signed string) (AgentInstall, error) {
	if s.installs == nil {
		return AgentInstall{}, ErrAgentUnknown
	}
	now, err := s.installs.AgentInstall(ctx, r.Agent)
	switch {
	case err != nil:
		return AgentInstall{}, fmt.Errorf("%w: %w", ErrAgentUnknown, err)
	case now.UID == "":
		return AgentInstall{}, ErrAgentNotInstalled
	case signed != "" && signed != now.UID:
		return AgentInstall{}, ErrAgentReplaced
	}
	return now, nil
}

// SameAgent fails as AgentInstall does unless the agent of the fief r that is installed now
// is the one the owner leased the fief to: whatever gives an agent more asks it. Whether a version
// of it runs doesn't matter, since the owner signs for none here.
func (s *Fiefs) SameAgent(ctx context.Context, r *Record) error {
	of, err := s.store.AccessOf(ctx, r.Fief.ID)
	if err != nil {
		return fmt.Errorf("reading which agent the fief is leased to: %w", err)
	}
	if of.AgentUID == "" {
		return ErrAgentReplaced
	}
	_, err = s.installed(ctx, r, of.AgentUID)
	return err
}

// SentBy fails with ErrAgentReplaced unless install, the UID of the install of the agent of the
// fief r that sent an intent, is the one the owner leased the fief to and the one there is now,
// with ErrAgentNotInstalled when there is none, and with ErrAgentUnknown while that can't be
// told. No install at all is none the owner leased anything to.
func (s *Fiefs) SentBy(ctx context.Context, r *Record, install string) error {
	of, err := s.store.AccessOf(ctx, r.Fief.ID)
	if err != nil {
		return fmt.Errorf("reading which agent the fief is leased to: %w", err)
	}
	if install == "" || install != of.AgentUID {
		return ErrAgentReplaced
	}
	_, err = s.installed(ctx, r, install)
	return err
}

// raiseFor fails as SameAgent does when the lease to is larger than the one of r.
func (s *Fiefs) raiseFor(ctx context.Context, r *Record, to fiefs.Lease) error {
	if to.Amount().Amount().Cmp(r.Fief.Budget.Lease().Amount().Amount()) <= 0 {
		return nil
	}
	return s.SameAgent(ctx, r)
}
