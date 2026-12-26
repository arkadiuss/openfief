package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors about a fief's settings and the owner's approvals of them.
var (
	// ErrApprovalNeeded reports a change that needs the owner's passkey
	// approval and came without one: a lease change, a raise of the fief's
	// mode, a reactivation, or a sell-all.
	ErrApprovalNeeded = errors.New("the change needs the owner's passkey approval")
	// ErrDraftOnly reports a reservation asked of a fief in draft_only mode,
	// where the agent's intents are drafts and nothing is reserved.
	ErrDraftOnly = errors.New("the fief records drafts only")
	// ErrAboveCeiling reports a lease change above the ceiling of a fief
	// whose gains compound: the ceiling is the hard number.
	ErrAboveCeiling = errors.New("above the fief's lease ceiling")
)

// Errors about the account a fief trades in.
var (
	// ErrUnknownConnection reports a step that doesn't say whether the account
	// has a trading connection.
	ErrUnknownConnection = errors.New("the account's trading connection is not known")
	// ErrModeConnection reports a mode the account's trading connection, or its
	// lack of one, doesn't allow (Mode.AllowedOn).
	ErrModeConnection = errors.New("the account's trading connection does not allow the mode")
)

// Connection says whether the account a fief trades in has a trading
// connection, through which the gateway can send an order. The caller knows
// the account; this package takes the connection as an input.
type Connection string

// The connections, a closed set.
const (
	// ConnectionTrading: the gateway sends orders to the broker.
	ConnectionTrading Connection = "trading"
	// ConnectionNone: the owner places orders by hand.
	ConnectionNone Connection = "none"
)

// Check fails with ErrUnknownConnection for a connection outside the set.
func (c Connection) Check() error {
	if c != ConnectionTrading && c != ConnectionNone {
		return ErrUnknownConnection
	}
	return nil
}

// Approval is the owner's passkey approval of one change, as the gateway
// verified it: the ID of its record. Domain code cannot verify a passkey;
// it refuses, with ErrApprovalNeeded, a change that needs one and comes
// with none. A lease change, a raise of the fief's mode, a suspended fief's
// reactivation and a sell-all each need one (D-239, D-244, D-245).
type Approval string

// Mode is how far a fief's agent acts on its own, one of four the owner sets
// (glossary: Fief mode). From the least autonomy to the most: draft_only,
// manual, approve_each, autotrade. Raising it needs the owner's passkey
// approval, like a lease change; lowering it is free, with no waiting
// period. An intent doesn't carry it: the intent's machine reads the fief's
// mode at the moment of each step (execution.Transition).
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
	// approval form's suggestion for a new fief (SuggestedMode).
	ModeApproveEach Mode = "approve_each"
	// ModeAutotrade: orders within the lease and the rules go straight to
	// routing.
	ModeAutotrade Mode = "autotrade"
)

// SuggestedMode is the mode the approval form of a new fief suggests (D-235).
// Nothing applies it: the owner names the fief's mode, and Fief.Approve refuses
// terms without one.
const SuggestedMode = ModeApproveEach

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

// AllowedOn fails unless a fief of an account with the connection account can
// have the mode (D-269): manual only without a trading connection, approve_each
// and autotrade only with one, and draft_only with either. It fails with
// ErrInvalidFief for a mode outside the set, ErrUnknownConnection for a
// connection outside its own and ErrModeConnection for a pair the account
// rules out.
func (m Mode) AllowedOn(account Connection) error {
	if !m.Valid() {
		return fmt.Errorf("%w: unknown mode", ErrInvalidFief)
	}
	if err := account.Check(); err != nil {
		return err
	}
	if m != ModeDraftOnly && (m == ModeManual) != (account == ConnectionNone) {
		return fmt.Errorf("%w: %s", ErrModeConnection, m)
	}
	return nil
}

// PendingEffect is what a mode change does to the fief's agent's intents not
// yet routed (Fief.ChangeMode). An order already routed or working is never
// touched: that is what a kill is for.
type PendingEffect string

// The effects, a closed set.
const (
	// PendingUnchanged: a raise, or no change. An intent already awaiting the
	// owner stays there until they decide or it expires.
	PendingUnchanged PendingEffect = "unchanged"
	// PendingAwaits: lowered to approve_each or manual. A reserved intent
	// now awaits the owner.
	PendingAwaits PendingEffect = "awaits_owner"
	// PendingReleased: lowered to draft_only. Reserved and awaiting intents
	// are released, with their reservations.
	PendingReleased PendingEffect = "released"
)

// EffectOf returns what changing from m to next does to the fief's agent's
// intents not yet routed.
func (m Mode) EffectOf(next Mode) PendingEffect {
	switch {
	case m == next || m.Raises(next):
		return PendingUnchanged
	case next == ModeDraftOnly:
		return PendingReleased
	default:
		return PendingAwaits
	}
}

// suggestedDrawdownPercent is SuggestedDrawdownLimit's percentage.
const suggestedDrawdownPercent = 20

// SuggestedDrawdownLimit is the drawdown limit, 20%, the approval form of a
// new fief starts with. It is a default of the form and not a decision:
// nothing in this package applies it, and Fief.Approve refuses Terms without
// a limit the owner confirmed (D-246).
func SuggestedDrawdownLimit() kernel.Decimal {
	return kernel.NewDecimal(suggestedDrawdownPercent, 0)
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
// (D-235, D-237, D-244, D-246, D-285).
type Terms struct {
	// Approval is the owner's passkey approval of the new fief.
	Approval Approval
	// Account is the account the fief names for good (D-285), which the owner signed
	// with the rest. Empty is refused: ChooseAccount finds the only one there is
	// before they sign.
	Account ledger.AccountID
	// Connection says whether that account has a trading connection, which
	// decides the modes the fief can have (Mode.AllowedOn).
	Connection Connection
	// Mode is the fief's mode. The owner always names it: empty is refused and
	// never defaulted; a form may suggest SuggestedMode.
	Mode Mode
	// Thesis is the version of the fief's thesis the owner approves it with. It is
	// always named: the fief is stored with it (fiefs/app.Record).
	Thesis ThesisVersion
	// AgentUID is the install of the agent's plugin that the owner signed for, to which alone
	// the fief is leased (fiefs/app.AgentInstalls). Empty names none, and leases it to the one
	// there is: what the owner signs always names it (fiefs/app.Asking).
	AgentUID string
	// Gains is the fief's gains setting; empty takes GainsSweep.
	Gains Gains
	// Ceiling is the most the lease of a fief whose gains compound may grow
	// to, in the lease's currency and at least the lease. Zero for sweep.
	Ceiling kernel.Money
	// DrawdownLimit is the fief's drawdown limit: the percentage below its
	// peak value at which it is suspended (Fief.CheckDrawdown), above zero
	// and at most 100, which only a fief that has lost everything reaches. Every fief has one
	// (D-246), so zero is refused and never defaulted; a form may suggest SuggestedDrawdownLimit.
	DrawdownLimit kernel.Decimal
}

// withDefaults returns t with its empty gains setting defaulted, checked
// against the lease l.
func (t *Terms) withDefaults(l Lease) (Terms, error) {
	out := *t
	if out.Gains == "" {
		out.Gains = GainsSweep
	}
	if err := out.Mode.AllowedOn(out.Connection); err != nil {
		return Terms{}, err
	}
	settings := Settings{Gains: out.Gains, Ceiling: out.Ceiling, DrawdownLimit: out.DrawdownLimit}
	if err := settings.check(l); err != nil {
		return Terms{}, err
	}
	if err := out.Thesis.Check(); err != nil {
		return Terms{}, err
	}
	return out, nil
}
