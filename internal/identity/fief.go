package identity

import (
	"errors"
	"fmt"
)

// ErrInvalidFief reports a fief whose IDs the authorization model can't hold,
// or a record of one that is none. A message never quotes the rejected ID.
var ErrInvalidFief = errors.New("invalid fief")

// AgentID is an agent as a principal: its plugin instance's name, which the
// gateway takes from the token the agent authenticates with (D-27, D-240) and
// never from anything the agent says.
//
// An agent is no Caller. No read path and no owner service takes one, so there
// is nothing an agent can ask of an account, and what it may do is its own fief
// and thesis, which FiefLinks.AgentMayAct says (D-261).
type AgentID string

// Validate returns nil when a has the shape of an instance's name, and an error
// wrapping ErrInvalidFief otherwise.
func (a AgentID) Validate() error {
	if !isPluginInstanceName(string(a)) {
		return fmt.Errorf("%w: an agent is its instance's name", ErrInvalidFief)
	}
	return nil
}

// FiefRecordKind is what kind of a fief's records is asked about.
type FiefRecordKind string

// The kinds, a closed set: the definitions of authz/schema.zed.
const (
	// FiefRecordFief is the fief itself, by its ID.
	FiefRecordFief FiefRecordKind = "fief"
	// FiefRecordThesis is the thesis a fief is for, by its ID.
	FiefRecordThesis FiefRecordKind = "thesis"
)

// FiefRecord names a fief or a thesis.
type FiefRecord struct {
	Kind FiefRecordKind
	ID   string
}

// Validate returns nil when r names a record of a known kind.
func (r FiefRecord) Validate() error {
	if r.Kind != FiefRecordFief && r.Kind != FiefRecordThesis {
		return fmt.Errorf("%w: unknown kind of record", ErrInvalidFief)
	}
	if r.ID == "" {
		return fmt.Errorf("%w: a record without an ID", ErrInvalidFief)
	}
	return nil
}

// FiefLinks is what the authorization model holds of a fief: whose it is and
// what it is for. Who may do what with the fief and its thesis follows from it.
type FiefLinks struct {
	ID string
	// Agent is the one agent that may act on the fief, empty once the fief is
	// over: then no agent may.
	Agent AgentID
	// Thesis is the ID of the thesis the fief is for.
	Thesis string
	// Account is the ID of the account the fief is in, whose grants let others
	// than the owner see it; empty while it is in none.
	Account string
}

// Validate returns nil when l names a fief, its thesis and, if it has one, an
// agent by its instance's name.
func (l FiefLinks) Validate() error {
	if l.ID == "" || l.Thesis == "" {
		return fmt.Errorf("%w: a fief has an ID and a thesis", ErrInvalidFief)
	}
	if l.Agent == "" {
		return nil
	}
	return l.Agent.Validate()
}

// Holds reports whether r is the fief l is of, or its thesis.
func (l FiefLinks) Holds(r FiefRecord) bool {
	switch r.Kind {
	case FiefRecordFief:
		return r.ID != "" && r.ID == l.ID
	case FiefRecordThesis:
		return r.ID != "" && r.ID == l.Thesis
	}
	return false
}

// AgentMayAct reports whether agent may act on r as far as l goes (D-261): r is
// the agent's own fief or that fief's thesis. To act is to read it and to do
// what the gateway lets an agent do; it changes nothing the owner decides. It
// says nothing of a fief's state, scope or budget, which the gateway checks on
// its own (D-240).
func (l FiefLinks) AgentMayAct(agent AgentID, r FiefRecord) bool {
	return agent != "" && agent == l.Agent && l.Holds(r)
}

// FiefAction is what a caller asks to do with a fief's records.
type FiefAction int

// The actions on a fief's records. The zero FiefAction is none, and nobody may
// do it. What an agent does is none of them (AgentMayAct).
const (
	// FiefActionChange is what the owner decides of a fief or its thesis.
	FiefActionChange FiefAction = iota + 1
	// FiefActionView is reading a fief's numbers: its lease, usage, mode and
	// state, its intents with each policy decision, its orders and fills. They
	// follow its account's grant. Of a thesis, which has no numbers, it is
	// FiefActionViewThesis.
	FiefActionView
	// FiefActionViewThesis is reading the thesis, and of a fief its thesis, its
	// reviews and the owner's conversations with its agent. That follows a grant of
	// its own, which nobody holds until the owner gives it.
	FiefActionViewThesis
)

// NeedsThesisGrant reports whether doing a on r follows the grant of the theses
// rather than the account's.
func (a FiefAction) NeedsThesisGrant(r FiefRecord) bool {
	return a == FiefActionViewThesis || a == FiefActionView && r.Kind == FiefRecordThesis
}

// String returns the action's name, the permission of the fief definition in
// authz/schema.zed.
func (a FiefAction) String() string {
	switch a {
	case FiefActionChange:
		return "change"
	case FiefActionView:
		return "view"
	case FiefActionViewThesis:
		return "view_thesis"
	}
	return fmt.Sprintf("FiefAction(%d)", int(a))
}

// FiefSight is the accounts of which a caller other than the owner sees
// something, by what lets them.
type FiefSight struct {
	// Accounts are those its account grants cover (D-209).
	Accounts map[string]struct{}
	// Theses are those its thesis grants cover.
	Theses map[string]struct{}
}

// MayOnFief reports whether c, who sees sight, may do a on r as far as l goes:
// the owner sees and changes every fief and its thesis (D-163), nobody else
// changes any, and what others see follows from the fief's account. A fief in no
// account is the owner's alone.
func (l FiefLinks) MayOnFief(c Caller, sight FiefSight, a FiefAction, r FiefRecord) bool {
	if !l.Holds(r) || a < FiefActionChange || a > FiefActionViewThesis {
		return false
	}
	if c.Holder == HolderOwner {
		return true
	}
	if a == FiefActionChange || c.Holder == 0 || l.Account == "" {
		return false
	}
	covered := sight.Accounts
	if a.NeedsThesisGrant(r) {
		covered = sight.Theses
	}
	_, ok := covered[l.Account]
	return ok
}
