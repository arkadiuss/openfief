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
	// stands over it (D-245, D-275).
	ErrKilled = errors.New("a kill stands")
	// ErrKillUnrecorded reports a kill that couldn't be recorded. It doesn't stand, so
	// what it didn't stop at once goes on, and it has to be repeated.
	ErrKillUnrecorded = errors.New("the kill isn't recorded and doesn't stand")
	// ErrKillUnfinished reports a kill that can't be cleared yet: it hasn't stopped
	// every fief in its scope, or can't tell yet whether it has, and is to be
	// resumed.
	ErrKillUnfinished = errors.New("the kill isn't finished")
	// ErrKillChanged reports a clear of a kill that isn't the newest one standing in
	// its scope: another began since the owner looked, or it is cleared already.
	ErrKillChanged = errors.New("not the kill that stands now")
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

// KillID identifies one kill: every press of the button is a kill of its own, also
// of a scope that is killed already. A later one has a higher ID.
type KillID int64

// StandingKill is a kill the owner hasn't cleared. The newest of its scope is the
// one the owner is shown and clears (KillClear.Seen).
type StandingKill struct {
	ID    KillID
	Scope Scope
	At    time.Time
	// Told says that its event is in the outbox, and Finished that it took all the
	// authority there was: until then any replica goes on with it.
	Told     bool
	Finished bool
}

// KillClear is the owner ending the kill of a scope on Approval, having seen the
// kill Seen: it ends that one and those that stood when it was recorded, never one
// they didn't see.
type KillClear struct {
	Scope    Scope
	Seen     KillID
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

// Unasked is what a step has that didn't ask for the kills, since it gives no
// authority. Should it give some all the same, it is refused as under a kill.
func Unasked() Standing { return Standing{{}} }

// Kills keeps which kills stand, and how far each has come. A kill is recorded
// first, by one insert that waits for nobody, and stops the fiefs after. No fief
// escapes in between:
//
//   - A change that gives authority shares the locks of the scopes its fief is in,
//     then reads the kills, and holds the locks until it ends (KillsOver). One that
//     reads after the kill was recorded is refused.
//   - One that read before that still shares the lock. PassBarrier waits until every
//     one of those has ended, so the fiefs listed after it are as they left them.
//   - A kill is finished only when its fiefs were stopped after the barrier was
//     passed (FinishKills), and until then it is stored as unfinished and can't be
//     cleared.
type Kills interface {
	// KillsOver returns the kills that stand over the fief, and holds off the
	// barrier of a kill of its scopes until the transaction ends. Many hold it at
	// once. The locks are taken in one order, everything's, the sleeve's, the
	// agent's, after LockSleeve and before any fief's. Only a change that gives
	// authority asks, so a fill or a confirmed cancel never waits for a barrier.
	KillsOver(ctx context.Context, fief fiefs.ID) (Standing, error)
	// KillsOnAgent returns the kills that stand over the agent now: everything's,
	// its own, and those of the sleeves its fiefs not yet over are leased from. It
	// holds nothing.
	KillsOnAgent(ctx context.Context, agent AgentID) (Standing, error)
	// CountKills returns how many kills of the fief's scopes there ever were, cleared or
	// not: it tells a kill that came and went, which leaves nothing on a fief that was
	// suspended already. The highest ID wouldn't, since a kill may commit after a later one.
	CountKills(ctx context.Context, fief fiefs.ID) (int, error)
	// StandingKills returns every kill not cleared, oldest first.
	StandingKills(ctx context.Context) ([]StandingKill, error)
	// RecordKill stores a new kill with its signature, and says whether it did: false for one
	// whose signature a kill is stored with already, whose ID it returns. So a signature kills
	// once (D-275). It fails with ErrKillUnsigned for one without, and takes no lock another
	// change may hold.
	RecordKill(ctx context.Context, k *SignedKill) (KillID, bool, error)
	// TellKill records that the kill's event is in the outbox, and says whether it
	// wasn't before.
	TellKill(ctx context.Context, id KillID) (bool, error)
	// PassBarrier waits until every change that may have read the kills of the scope
	// before now has ended.
	PassBarrier(ctx context.Context, scope Scope) error
	// FinishKills records that the kills, all of the scope, took all the authority
	// there was, or fails with ErrKillUnfinished while a fief in the scope is active
	// or approved.
	FinishKills(ctx context.Context, scope Scope, ids []KillID) error
	// ClearKill ends the kill c.Seen and those that stood when it was recorded, and
	// says whether it did: false for a c stored before, which fails with
	// ErrApprovalSpent while another kill of the scope stands. It fails with ErrKillChanged
	// when c.Seen isn't the newest kill standing, with ErrKillUnfinished when it
	// isn't finished, and with ErrApprovalUsed when the approval cleared another.
	ClearKill(ctx context.Context, c *KillClear) (bool, error)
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

// CheckWake fails with ErrKilled while a kill stands over the agent (D-275).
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

// Kills returns every kill not cleared, oldest first: the last one of a scope is
// the one its owner sees and clears.
func (s *Fiefs) Kills(ctx context.Context) ([]StandingKill, error) {
	out, err := s.store.StandingKills(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the kills: %w", err)
	}
	return out, nil
}
