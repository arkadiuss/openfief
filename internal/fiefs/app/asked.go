package app

import (
	"context"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Leased says whose a fief is, for what and where it trades: what the content of every
// approval of a change of it names beside the change (D-244).
type Leased struct {
	Fief   fiefs.ID
	Agent  AgentID
	Sleeve SleeveID
	// Thesis is the thesis's ID, and Version the version of it that the fief is, or is to
	// be, approved with.
	Thesis  string
	Version fiefs.ThesisVersion
	Account ledger.AccountID
}

// NewFief is a new fief as the owner is asked to approve it (D-235, D-237, D-246): all
// that Fiefs.ApproveWithRules sets, the instruments it may trade and the parameters of its
// pre-trade rules among it (D-239, D-242), and whose the fief is.
type NewFief struct {
	Leased

	// Install is the install of the agent's plugin that the fief is leased to.
	Install AgentInstall

	Lease kernel.Money
	Mode  fiefs.Mode
	Gains fiefs.Gains
	// Ceiling is zero for a fief whose gains don't compound.
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
	Rules         fiefs.RuleSet
}

// LeaseChange is a change of a fief's lease as the owner is asked to approve it, with
// the lease it has now, and with what the agent may do with the new one on its own.
type LeaseChange struct {
	Leased

	From, To kernel.Money
	Mode     fiefs.Mode
	Gains    fiefs.Gains
	// Ceiling is zero for a fief whose gains don't compound.
	Ceiling kernel.Money
}

// ModeChange is a move of a fief to a more autonomous mode as the owner is asked to
// approve it, with the mode it has now and the most money it is about: the lease, or
// for a fief whose gains compound the ceiling they may raise it to. Such a lease moves
// with every gain, so it isn't named: a request would end with each.
type ModeChange struct {
	Leased

	From, To fiefs.Mode
	Gains    fiefs.Gains
	// Lease is zero for a fief whose gains compound, and Ceiling for any other.
	Lease, Ceiling kernel.Money
}

// RuleChange is a looser rule set of an active fief as the owner is asked to approve it,
// with the one it has now and what the agent does with it on its own (D-244, D-265).
type RuleChange struct {
	Leased

	Mode fiefs.Mode
	// Was is the rule set in force, zero for none.
	Was fiefs.RuleSet
	// Change is the new one, with the version of the one the owner saw.
	Change fiefs.RuleChange
}

// Same reports whether c and d say the same.
func (c *RuleChange) Same(d *RuleChange) bool {
	return c.Leased == d.Leased && c.Mode == d.Mode && c.Was.Equal(&d.Was) && sameRuleChange(&c.Change, &d.Change)
}

// sameRuleChange reports whether a and b say the same, or are both none.
func sameRuleChange(a, b *fiefs.RuleChange) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Canonical() == b.Canonical()
}

// Same reports whether f and g say the same, whatever way their numbers are held.
func (f *NewFief) Same(g *NewFief) bool {
	return f.Leased == g.Leased && f.Install.same(&g.Install) && f.Mode == g.Mode && f.Gains == g.Gains && f.DrawdownLimit.Equal(g.DrawdownLimit) &&
		sameMoney(f.Lease, g.Lease) && sameMoney(f.Ceiling, g.Ceiling) && f.Rules.Equal(&g.Rules)
}

// Same reports whether c and d say the same.
func (c *LeaseChange) Same(d *LeaseChange) bool {
	return c.Leased == d.Leased && c.Mode == d.Mode && c.Gains == d.Gains &&
		sameMoney(c.From, d.From) && sameMoney(c.To, d.To) && sameMoney(c.Ceiling, d.Ceiling)
}

// Same reports whether c and d say the same.
func (c *ModeChange) Same(d *ModeChange) bool {
	return c.Leased == d.Leased && c.From == d.From && c.To == d.To && c.Gains == d.Gains &&
		sameMoney(c.Lease, d.Lease) && sameMoney(c.Ceiling, d.Ceiling)
}

// sameMoney reports whether a and b are the same amount of the same currency, or both
// none.
func sameMoney(a, b kernel.Money) bool {
	return a.Currency() == b.Currency() && a.Amount().Equal(b.Amount())
}

// RequestID is the ID of a request for the owner's approval. The approval it becomes
// has the same (fiefs.Approval).
type RequestID string

// Requests puts a change that the owner asked for in the session owner before them for
// their approval, in the transaction ctx carries, and has the audit log name the session: exactly what is asked, for as long as D-276 has it wait. The same change
// asked for again while it waits is the same request, and another change of the kind for
// the fief replaces it.
type Requests interface {
	RequestNewFief(ctx context.Context, owner OwnerSessionID, f *NewFief) (RequestID, error)
	RequestLeaseChange(ctx context.Context, owner OwnerSessionID, c *LeaseChange) (RequestID, error)
	RequestModeChange(ctx context.Context, owner OwnerSessionID, c *ModeChange) (RequestID, error)
	RequestReapproval(ctx context.Context, owner OwnerSessionID, r *Reapproval) (RequestID, error)
	RequestRuleChange(ctx context.Context, owner OwnerSessionID, c *RuleChange) (RequestID, error)
	RequestSettingsChange(ctx context.Context, owner OwnerSessionID, c *SettingsChange) (RequestID, error)
	// RequestKillClear is for no fief, but for one kill, so it replaces none of another.
	RequestKillClear(ctx context.Context, owner OwnerSessionID, c *ClearedKill) (RequestID, error)
	// VoidRequests ends every request about the fief itself that waits, for a fief that is over.
	VoidRequests(ctx context.Context, fief fiefs.ID) error
}

// ThesisVersions reads the versions of theses, which the thesis context keeps.
type ThesisVersions interface {
	// ThesisVersion returns the version number of the thesis id, its hash worked out
	// from the text as it is stored, or fails with ErrNoThesisVersion when there is none.
	// It is asked inside a transaction, so it makes no network call.
	ThesisVersion(ctx context.Context, id string, number int) (fiefs.ThesisVersion, error)
}

// Ledger makes the changes that touch a fief's intents as well, or that end a kill, which
// the execution context does.
type Ledger interface {
	ModeChanger
	SettingsChanger
	Reactivator
	KillClearer
}

// ModeChanger changes a fief's mode with what that does to its intents, which the
// execution context does, in the transaction ctx carries. It fails with ErrIntentsWait
// while an intent keeps the fief in its mode.
type ModeChanger interface {
	ChangeMode(ctx context.Context, id fiefs.ID, to fiefs.Mode, by fiefs.Approval) error
}
