package app

import (
	"context"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Access is what of a fief says who may reach its records. It is read on its own,
// so a fief whose books don't add up still says it.
type Access struct {
	ID     fiefs.ID
	Agent  AgentID
	Thesis string
	// Account is the account the fief names, which a proposal may do already.
	Account ledger.AccountID
	State   fiefs.State
	// Version is the number of the version of its thesis that the last approval signed, zero
	// while it is proposed. Follow makes it the one the fief follows now.
	Version int
	// Followed are the versions the owner's approvals of it signed, in order. Follow adds
	// those the thesis had while the fief was leased.
	Followed []int
	// ApprovedAt is when the owner last approved the fief, or approved it again after a
	// stop, and zero when they never did. The decision kept on each approval answers it.
	// The state can't: a kill, or the removal of the passkey that signed it, makes an
	// approved fief proposed again (D-239).
	ApprovedAt time.Time
	// AgentUID is the install of the agent's plugin that the last of those approvals
	// leased the fief to (Decision.AgentUID), empty when the owner never approved it.
	AgentUID string
	// Runs is the image that install was seen to run last, zero when none was.
	Runs AgentImage
	// Leases are the times in which the fief was leased (Leased), in order.
	Leases []Span
}

// Span is a time from From, to before Until, which is zero for one that lasts.
type Span struct{ From, Until time.Time }

// Follow has a say which versions of its thesis the fief follows and followed, by when each
// of them was saved, the first first. A leased fief follows the latest, whichever its owner
// read as they approved it (D-301), so it followed each that was the latest while it was
// leased, but for those before the first that an approval signed. One that isn't leased
// follows none. A thesis of which nothing is saved leaves the approvals' versions.
func (a *Access) Follow(saved []time.Time) {
	switch {
	case !a.Leased():
		a.Version = 0
	case len(saved) > 0:
		a.Version = len(saved)
	}
	if len(a.Followed) == 0 {
		return
	}
	first := slices.Min(a.Followed)
	for i := range saved {
		during := Span{From: saved[i]}
		if i+1 < len(saved) {
			during.Until = saved[i+1]
		}
		if v := i + 1; v > first && !slices.Contains(a.Followed, v) && slices.ContainsFunc(a.Leases, during.meets) {
			a.Followed = append(a.Followed, v)
		}
	}
	slices.Sort(a.Followed)
}

// meets reports whether s and other have a moment in common.
func (s Span) meets(other Span) bool {
	return (s.Until.IsZero() || other.From.Before(s.Until)) && (other.Until.IsZero() || s.From.Before(other.Until))
}

// SharedAccount returns the account whose grants let others than the owner see the
// fief's records, its thesis's own grant included, and none while the fief is the
// owner's alone: until its first approval, so for good when it is rejected or
// withdrawn before one. It is the one place that says so.
func (a *Access) SharedAccount() ledger.AccountID {
	if a.ApprovedAt.IsZero() {
		return ""
	}
	return a.Account
}

// ActingAgent returns the agent that may act on the fief and on the version of its
// thesis that it follows, and none when no agent may: only a fief that is approved,
// active or suspended is leased to one. A proposed fief gives its agent nothing yet, and
// one that is over nothing any more.
//
// installed is the UID of the plugin instance installed under the agent's name, and empty
// when none is. The owner leased the fief to the one that was there, so another under the
// same name, installed since or by a restore of the cluster, gets nothing until they
// approve the fief again.
func (a *Access) ActingAgent(installed string) AgentID {
	if !a.Leased() || installed == "" || installed != a.AgentUID {
		return ""
	}
	return a.Agent
}

// Leased reports whether the fief is leased to its agent, the one installed when the
// owner approved it: it is approved, active or suspended.
func (a *Access) Leased() bool {
	switch a.State {
	case fiefs.StateApproved, fiefs.StateActive, fiefs.StateSuspended:
		return true
	case fiefs.StateProposed, fiefs.StateRevoked, fiefs.StateClosed:
	}
	return false
}

// FiefAccess reads who may reach one fief's records.
type FiefAccess interface {
	// AccessOf returns that of the fief, or fails with ErrUnknownFief.
	AccessOf(ctx context.Context, id fiefs.ID) (Access, error)
}

// AccessStore reads who may reach the fiefs' records.
type AccessStore interface {
	FiefAccess

	// AccessOfAll returns that of every fief there is, those that are over too.
	AccessOfAll(ctx context.Context) ([]Access, error)
	// AccessByThesis returns that of the thesis's fiefs, none when it has none.
	AccessByThesis(ctx context.Context, thesis string) ([]Access, error)
	// EverApprovedOn reports whether the owner ever approved a fief that names the account.
	EverApprovedOn(ctx context.Context, account ledger.AccountID) (bool, error)
}
