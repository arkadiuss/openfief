package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors about a fief's settings and the owner's approvals of them.
var (
	// ErrApprovalNeeded reports a change that needs the owner's passkey
	// approval and came without one: a lease change, a raise of the fief's
	// mode, or a sell-all.
	ErrApprovalNeeded = errors.New("the change needs the owner's passkey approval")
	// ErrDraftOnly reports a reservation asked of a fief in draft_only mode,
	// where the agent's intents are drafts and nothing is reserved.
	ErrDraftOnly = errors.New("the fief records drafts only")
	// ErrAboveCeiling reports a lease change above the ceiling of a fief
	// whose gains compound: the ceiling is the hard number.
	ErrAboveCeiling = errors.New("above the fief's lease ceiling")
)

// Approval is the owner's passkey approval of one change, as the gateway
// verified it: the ID of its record. Domain code cannot verify a passkey;
// it refuses, with ErrApprovalNeeded, a change that needs one and comes
// with none. A lease change, a raise of the fief's mode and a sell-all each
// need one (D-244, D-245).
type Approval string

// Mode is how far a fief's agent acts on its own, one of four the owner sets
// (glossary: Fief mode). From the least autonomy to the most: draft_only,
// manual, approve_each, autotrade. Raising it needs the owner's passkey
// approval, like a lease change; lowering it is free, with no waiting
// period. The intent's machine takes its path from it (execution.Transition).
type Mode string

// The modes, a closed set, in order of autonomy.
const (
	// ModeDraftOnly: the agent's intents are recorded as drafts. Nothing is
	// reserved or placed, and nothing is shown as an order to act on.
	ModeDraftOnly Mode = "draft_only"
	// ModeManual: for an account with no trading connection. An intent
	// reserves, and its order is shown to the owner, who places it by hand;
	// it is never routed, and an imported trade that matches it is booked as
	// its fill.
	ModeManual Mode = "manual"
	// ModeApproveEach: every order waits for the owner's approval. The
	// suggested default for a new fief (DefaultMode).
	ModeApproveEach Mode = "approve_each"
	// ModeAutotrade: orders within the lease and the rules go straight to
	// routing.
	ModeAutotrade Mode = "autotrade"
)

// DefaultMode is the mode suggested when the owner approves a new fief.
const DefaultMode = ModeApproveEach

// Modes returns every mode, from the least autonomy to the most.
func Modes() []Mode { return []Mode{ModeDraftOnly, ModeManual, ModeApproveEach, ModeAutotrade} }

// Valid says whether m is one of the modes.
func (m Mode) Valid() bool { return slices.Contains(Modes(), m) }

// Raises says whether changing from m to the mode next gives the agent more
// autonomy,
// which needs the owner's passkey approval.
func (m Mode) Raises(next Mode) bool {
	return slices.Index(Modes(), next) > slices.Index(Modes(), m)
}

// Gains is what a fief does with realized gains above its shortfall
// (glossary: Gains setting). Usage stays at cost either way.
type Gains string

// The gains settings, a closed set.
const (
	// GainsSweep: proceeds above the lease are swept to the offensive
	// sleeve. The default.
	GainsSweep Gains = "sweep"
	// GainsCompound: realized gains raise the lease up to the ceiling the
	// owner set at approval; above the ceiling they are swept.
	GainsCompound Gains = "compound"
)

// Terms is what the owner sets when approving a new fief, besides its lease
// (D-235, D-237, D-244, D-246).
type Terms struct {
	// Approval is the owner's passkey approval of the new fief.
	Approval Approval
	// Mode is the fief's mode; empty takes DefaultMode.
	Mode Mode
	// Gains is the fief's gains setting; empty takes GainsSweep.
	Gains Gains
	// Ceiling is the most the lease of a fief whose gains compound may grow
	// to, in the lease's currency and at least the lease. Zero for sweep.
	Ceiling kernel.Money
	// DrawdownLimit is the fief's drawdown limit: the percentage below its
	// peak value at which it is suspended (Fief.CheckDrawdown), above zero
	// and at most 100. Every fief has one (D-246).
	DrawdownLimit kernel.Decimal
}

// withDefaults returns t with its empty mode and gains setting defaulted,
// checked against the lease l.
func (t *Terms) withDefaults(l Lease) (Terms, error) {
	out := *t
	if out.Mode == "" {
		out.Mode = DefaultMode
	}
	if out.Gains == "" {
		out.Gains = GainsSweep
	}
	if !out.Mode.Valid() {
		return Terms{}, fmt.Errorf("%w: unknown mode", ErrInvalidFief)
	}
	if err := out.checkGains(l); err != nil {
		return Terms{}, err
	}
	if out.DrawdownLimit.Sign() <= 0 || out.DrawdownLimit.Cmp(kernel.NewDecimal(percentBase, 0)) > 0 {
		return Terms{}, fmt.Errorf("%w: a drawdown limit is a percentage above 0 and up to 100", ErrInvalidFief)
	}
	return out, nil
}

// percentBase is what a percentage is a part of.
const percentBase = 100

// checkGains checks t's gains setting and its ceiling against the lease l: a
// ceiling only for compounding gains, in the lease's currency and at least
// the lease.
func (t *Terms) checkGains(l Lease) error {
	switch t.Gains {
	case GainsSweep:
		if !t.Ceiling.IsZero() {
			return fmt.Errorf("%w: a ceiling is for compounding gains", ErrInvalidFief)
		}
	case GainsCompound:
		if !t.Ceiling.Currency().Equal(l.Currency()) {
			return &kernel.CurrencyMismatchError{Left: l.Currency(), Right: t.Ceiling.Currency()}
		}
		if t.Ceiling.Amount().Cmp(l.Amount().Amount()) < 0 {
			return fmt.Errorf("%w: the ceiling is below the lease", ErrInvalidFief)
		}
	default:
		return fmt.Errorf("%w: unknown gains setting", ErrInvalidFief)
	}
	return nil
}
