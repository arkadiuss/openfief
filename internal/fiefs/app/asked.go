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
// that Fiefs.Approve sets, and whose the fief is.
//
// It holds no instruments and no parameters of the pre-trade rules (D-242), since a
// fief has none yet. Until it does, an approval of it isn't one of all the owner is to
// decide, so the core serves no approvals of this kind.
type NewFief struct {
	Leased

	Lease kernel.Money
	Mode  fiefs.Mode
	Gains fiefs.Gains
	// Ceiling is zero for a fief whose gains don't compound.
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
}

// LeaseChange is a change of a fief's lease as the owner is asked to approve it, with
// the lease it has now.
type LeaseChange struct {
	Leased

	From, To kernel.Money
}

// ModeChange is a move of a fief to a more autonomous mode as the owner is asked to
// approve it, with the mode it has now.
type ModeChange struct {
	Leased

	From, To fiefs.Mode
}

// Same reports whether f and g say the same, whatever way their numbers are held.
func (f *NewFief) Same(g *NewFief) bool {
	return f.Leased == g.Leased && f.Mode == g.Mode && f.Gains == g.Gains && f.DrawdownLimit.Equal(g.DrawdownLimit) &&
		sameMoney(f.Lease, g.Lease) && sameMoney(f.Ceiling, g.Ceiling)
}

// Same reports whether c and d say the same.
func (c *LeaseChange) Same(d *LeaseChange) bool {
	return c.Leased == d.Leased && sameMoney(c.From, d.From) && sameMoney(c.To, d.To)
}

// Same reports whether c and d say the same.
func (c *ModeChange) Same(d *ModeChange) bool { return *c == *d }

// sameMoney reports whether a and b are the same amount of the same currency, or both
// none.
func sameMoney(a, b kernel.Money) bool {
	return a.Currency() == b.Currency() && a.Amount().Equal(b.Amount())
}

// RequestID is the ID of a request for the owner's approval. The approval it becomes
// has the same (fiefs.Approval).
type RequestID string

// Requests puts a change before the owner for their approval, in the transaction ctx
// carries: exactly what is asked, for as long as D-276 has it wait. The same change
// asked for again while it waits is the same request, and another change of the kind for
// the fief replaces it.
type Requests interface {
	RequestNewFief(ctx context.Context, f *NewFief) (RequestID, error)
	RequestLeaseChange(ctx context.Context, c *LeaseChange) (RequestID, error)
	RequestModeChange(ctx context.Context, c *ModeChange) (RequestID, error)
}

// ThesisVersions reads the versions of theses, which the thesis context keeps.
type ThesisVersions interface {
	// ThesisVersion returns the version number of the thesis id, its hash worked out
	// from the text as it is stored, or fails with ErrNoThesisVersion when there is none.
	// It is asked inside a transaction, so it makes no network call.
	ThesisVersion(ctx context.Context, id string, number int) (fiefs.ThesisVersion, error)
}

// ModeChanger changes a fief's mode with what that does to its intents, which the
// execution context does, in the transaction ctx carries. It fails with ErrIntentsWait
// while an intent keeps the fief in its mode.
type ModeChanger interface {
	ChangeMode(ctx context.Context, id fiefs.ID, to fiefs.Mode, by fiefs.Approval) error
}
