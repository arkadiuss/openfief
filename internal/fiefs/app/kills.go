package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

var (
	// ErrKilled reports a change that would give a fief authority, an approval,
	// an activation, a reservation or an order, or an agent woken, while a kill
	// stands over it (D-245, P-86).
	ErrKilled = errors.New("a kill stands")
	// ErrFiefActive reports a kill that can't be cleared yet, since a fief in its
	// scope is still active: the kill couldn't suspend it, and is to be repeated.
	ErrFiefActive = errors.New("a fief is still active under the kill")
	// ErrInvalidScope reports a kill of an agent and a sleeve at once: a kill is of
	// one agent, of one sleeve or of everything.
	ErrInvalidScope = errors.New("a kill is of one agent, one sleeve or everything")
)

// Scope is which fiefs a kill reaches (D-245): those of an agent, those of a
// sleeve, or with neither set, all of them. Never both.
type Scope struct {
	Agent  AgentID
	Sleeve SleeveID
}

// ScopeKind names a kind of scope.
type ScopeKind string

// The kinds of scope, a closed set.
const (
	ScopeGlobal ScopeKind = "global"
	ScopeSleeve ScopeKind = "sleeve"
	ScopeAgent  ScopeKind = "agent"
)

// Check fails with ErrInvalidScope for a scope that is neither of D-245's three.
func (s Scope) Check() error {
	if s.Agent != "" && s.Sleeve != "" {
		return ErrInvalidScope
	}
	return nil
}

// Kind returns the scope's kind.
func (s Scope) Kind() ScopeKind {
	switch {
	case s.Agent != "":
		return ScopeAgent
	case s.Sleeve != "":
		return ScopeSleeve
	}
	return ScopeGlobal
}

// ID returns the ID of the agent or the sleeve, empty for everything.
func (s Scope) ID() string {
	if s.Agent != "" {
		return string(s.Agent)
	}
	return string(s.Sleeve)
}

// KillChange is a change of the kill of one scope: it stands, or the owner
// cleared it on Approval.
type KillChange struct {
	Scope    Scope
	Stands   bool
	Approval fiefs.Approval
	At       time.Time
}

// Standing are the scopes whose kill stands, of those a fief or an agent is in.
// Each stands until it is cleared itself, whatever becomes of the others.
type Standing []Scope

// Check fails with ErrKilled, naming the kinds of scope, when any kill stands.
func (s Standing) Check() error {
	if len(s) == 0 {
		return nil
	}
	kinds := make([]string, 0, len(s))
	for _, scope := range s {
		kinds = append(kinds, string(scope.Kind()))
	}
	return fmt.Errorf("%w: %s", ErrKilled, strings.Join(kinds, ", "))
}

// Kills keeps which kills stand. It is what a fief activated while its scope is
// killed can't escape: the change reads the kills under locks a kill of the scope
// has to wait for, so either the kill finds the fief active or the fief finds the
// kill.
type Kills interface {
	// KillsOver returns the kills that stand over the fief, and holds the answer
	// until the transaction ends: no kill of a scope the fief is in begins or is
	// cleared meanwhile. Many hold it at once. The locks are taken in one order,
	// everything's, the sleeve's, the agent's, after LockSleeve and before any
	// fief's.
	KillsOver(ctx context.Context, fief fiefs.ID) (Standing, error)
	// SetKill stores a change of a kill once nobody holds an answer about its
	// scope any more, and says whether it changed: false when it is as k says
	// already. Clearing fails with ErrFiefActive while a fief in the scope is
	// active. It takes the lock of that scope and no other.
	SetKill(ctx context.Context, k *KillChange) (bool, error)
	// KillsOnAgent returns the kills that stand over the agent now: everything's,
	// its own, and those of the sleeves its fiefs not yet over are leased from. It
	// holds nothing.
	KillsOnAgent(ctx context.Context, agent AgentID) (Standing, error)
}

// Owned is a fief with the agent and the sleeve that a kill reaches it by.
type Owned struct {
	Fief   fiefs.ID
	Agent  AgentID
	Sleeve SleeveID
}

// CheckAuthority returns ErrKilled when a kill stands and next has authority was
// didn't: the owner's approval of the fief, or being active.
func CheckAuthority(kills Standing, was, next *fiefs.Fief) error {
	if next.State == was.State || (next.State != fiefs.StateApproved && next.State != fiefs.StateActive) {
		return nil
	}
	if err := kills.Check(); err != nil {
		return fmt.Errorf("making the fief %s: %w", next.State, err)
	}
	return nil
}

// CheckWake fails with ErrKilled while a kill stands over the agent (P-86).
// Whatever wakes an agent asks it first. It says how things are now: a kill that
// begins just after finds the agent awake, and then refuses its intents.
func (s *Fiefs) CheckWake(ctx context.Context, agent AgentID) error {
	kills, err := s.store.KillsOnAgent(ctx, agent)
	if err != nil {
		return fmt.Errorf("reading the kills over an agent: %w", err)
	}
	if err := kills.Check(); err != nil {
		return fmt.Errorf("waking an agent: %w", err)
	}
	return nil
}
