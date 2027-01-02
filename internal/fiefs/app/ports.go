// Package app holds the fiefs context's use cases over its store (docs/DESIGN.md
// D-55, D-241): proposing a fief, the owner approving it and its lease changes
// within the sleeve's cash, activating it and closing it. What touches a fief's
// intents as well, a reservation, a fill, a kill or a mode change, is
// execution/app's, over the same store.
//
// Nothing here checks who calls: an approval is the reference of one the core
// verified (fiefs.Approval, D-244), and the caller's session is checked before.
package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors of the use cases and the store. None quotes an amount or a quantity
// (GR-12).
var (
	// ErrUnknownFief reports a fief ID with no fief.
	ErrUnknownFief = errors.New("unknown fief")
	// ErrFiefExists reports a proposal under an ID that is taken.
	ErrFiefExists = errors.New("the fief already exists")
	// ErrInvalidProposal reports a proposal that names no fief, agent, sleeve or thesis, or
	// one or an account by something that is no plain ID (kernel.IsRecordID).
	ErrInvalidProposal = errors.New("invalid proposal")
	// ErrSleeveCash reports a new fief or a raised lease that would take the
	// sleeve's leases above its cash, or a top-up while they are (D-238).
	ErrSleeveCash = errors.New("the sleeve's leases would be more than its cash")
	// ErrStale reports a change computed from a fief that has changed since.
	// Nothing of it is stored.
	ErrStale = errors.New("the fief has changed since it was read")
	// ErrApprovalUsed reports an approval of the owner's that was used for something
	// else already: each is used once (D-276).
	ErrApprovalUsed = errors.New("the approval was used already")
	// ErrApprovalSpent reports an approval used again for what it was used for, when
	// that no longer holds: the fief was stopped or its approval voided since, a later
	// decision set something else, or another kill stands. Nothing changed, and the
	// owner has to approve anew. While it holds, a repeat is no error.
	ErrApprovalSpent = errors.New("the approval was used already and what it decided no longer holds: nothing changed")
	// ErrSleeveBusy reports a lease that couldn't be compared with the sleeve's cash,
	// since the sleeve's fiefs kept changing. It may be tried again.
	ErrSleeveBusy = errors.New("the sleeve's fiefs keep changing")
	// ErrAccountBusy is ErrSleeveBusy for the account's cash.
	ErrAccountBusy = errors.New("the account's fiefs keep changing")
	// ErrBusy reports a change that waited too long for one that holds what it needs,
	// such as the same fief. Nothing of it is stored, and it may be tried again.
	ErrBusy = errors.New("another change holds what this one needs")
	// ErrCorrupt reports stored rows that make no fief, a value out of range or
	// parts that don't add up to the fief's totals, or that take no more of what
	// they should. Such a fief reserves nothing.
	ErrCorrupt = errors.New("corrupt fief rows")
	// ErrFillElsewhere reports a fill whose execution ID is already booked to
	// another order of its account, or of its fief. It is no repeat, so it fails instead of being ignored.
	ErrFillElsewhere = errors.New("the execution ID is booked to another order")
	// ErrFillKept reports a step that needs the fief's books whole, such as its close,
	// while a fill of its orders is kept that they lack (KeptFills): what the fief holds
	// and has spent isn't known until it is booked.
	ErrFillKept = errors.New("a fill is kept that isn't in the fief's books")
)

// AgentID identifies the agent a fief is leased to: one instance, never the
// plugin it runs (Proposal).
type AgentID string

// OwnerSessionID is the ID of the session the owner acts in, which a step only
// the owner may take is given instead of an approval: revoking and closing a
// fief. Nothing here or in the domain can tell whose session an ID is, and a
// script token's ID looks the same, so the caller converts to this type only
// the ID of a session it authenticated as the owner's, never a script token's
// and never anything an agent sent.
type OwnerSessionID string

// Actor returns the owner acting in the session, or fails with
// fiefs.ErrOwnerNeeded for what isn't a session's ID.
func (id OwnerSessionID) Actor() (fiefs.OwnerActor, error) {
	return fiefs.NewOwnerActor(string(id)) //nolint:wrapcheck // it says what is missing
}

// SleeveID identifies the offensive sleeve a fief is leased from. The
// portfolio context owns sleeves.
type SleeveID string

// Record is a fief as the store keeps it: the fief, whose it is, and the lots
// of its holdings, whose cost is the budget's.
type Record struct {
	Fief   fiefs.Fief
	Agent  AgentID
	Sleeve SleeveID
	// Thesis is the ID of the fief's thesis, and ThesisVersion the version it was
	// approved with (fiefs.Terms.Thesis), zero until then and again once a kill or a
	// removed passkey voids the approval. It is what the owner read, and no more: the fief
	// follows the thesis as it is now.
	Thesis        string
	ThesisVersion fiefs.ThesisVersion
	// Lots are the fief's own, each opened by one of its buys' fills. How a
	// fief appears in the account's ledger is open (OQ-33).
	Lots []ledger.Lot
	// LotTimes is when the broker filled the buy of each lot, by the fill that
	// opened it: what orders the lots of one day (ConsumeLots). It lacks one
	// whose time isn't stored.
	LotTimes map[fiefs.FillID]time.Time
	// Version counts the changes to the fief. A change is stored only over the
	// version it was computed from.
	Version int64
	// Peak is the peak the fief's last flow with a value left it, zero when none
	// has: what a later peak is never below (D-267).
	Peak kernel.Money
	// Unvalued says that a flow of the fief moved money and has no value yet, so
	// its peak isn't known (Fiefs.ValueFlow).
	Unvalued bool
}

// Change is a fief's next state, computed from Was, which must be the record
// as it is stored.
type Change struct {
	Was  *Record
	Next fiefs.Fief
	Lots []ledger.Lot
	// Fill is the fill the change books, if it books one.
	Fill *Fill
	// Decision is the decision that set the fief's mode, settings or lease, if
	// the change is one. The store keeps each with what it set.
	Decision *Decision
	// Value is the fief's value around the change's cash flow, if one moves
	// value. Only a fill is stored without it: its sweep waits for its value
	// (Fiefs.ValueFlow), since a fill never waits for a valuation.
	Value *FlowValue
	// Revocation is the owner's signature of a change that revokes the fief. The store keeps it
	// with the fief, and refuses such a change without one with ErrRevocationUnsigned.
	Revocation *SignedRevocation
	At         time.Time
}

// CheckRevocation fails with ErrRevocationUnsigned for a change that revokes the fief without the
// owner's signature of just that.
func (c *Change) CheckRevocation() error {
	if !c.revokes() {
		return nil
	}
	if err := c.Revocation.Check(); err != nil {
		return err
	}
	if c.Revocation.Fief != c.Next.ID {
		return ErrRevocationUnsigned
	}
	return nil
}

// revokes says whether the change withdraws the fief's authority for good.
func (c *Change) revokes() bool {
	return c.Next.State == fiefs.StateRevoked && c.Was.Fief.State != fiefs.StateRevoked
}

// Decision is a decision on a fief's mode, settings or lease: which, on what
// approval of the owner, if it needed one, and for one that sets the mode, the
// account's connection then.
type Decision struct {
	Event      fiefs.Event
	Approval   fiefs.Approval
	Connection fiefs.Connection
	// Thesis is the version of its thesis a new fief is approved with, zero for any
	// other decision.
	Thesis fiefs.ThesisVersion
	// Agent is the install of the agent's plugin that an approval of the fief, or its
	// approval again after a stop, leases it to (AgentInstalls), and zero for any
	// other decision.
	Agent AgentInstall
	// Asked is what was asked for, as Asked writes it, so that the same change asked
	// for again on its approval is known from another one.
	Asked string
	// Rest is what of a reactivation's top-up stayed in the sleeve.
	Rest kernel.Money
}

// Asked returns the settings of a change asked for, as a Decision keeps them.
func Asked(settings ...string) string { return strings.Join(settings, " ") }

// AskedMoney is an amount for Asked, empty for none.
func AskedMoney(m kernel.Money) string {
	if m.IsZero() {
		return "-"
	}
	return m.Amount().String() + m.Currency().String()
}

// StoredDecision is a decision as the store keeps it.
type StoredDecision struct {
	Decision

	Fief fiefs.ID
	// Replaced says that a later decision of the fief set what this one did.
	Replaced bool
}

// Repeats says whether d, of the fief as it is now, is the decision stored on its
// approval, nil when there is none. It fails with ErrApprovalUsed when that is
// another one, and with ErrApprovalSpent when it is d and no longer holds.
func (d *Decision) Repeats(f *fiefs.Fief, stored *StoredDecision) (bool, error) {
	if stored == nil {
		return false, nil
	}
	if stored.Fief != f.ID || stored.Event != d.Event || stored.Asked != d.Asked {
		return false, ErrApprovalUsed
	}
	if stored.Replaced || !d.holds(f.State) {
		return false, ErrApprovalSpent
	}
	return true, nil
}

// holds says whether what d decided still can in the state the fief is in now: an
// approval of the fief gives it authority, and the others set what a fief has until
// it is over.
func (d *Decision) holds(now fiefs.State) bool {
	if d.Event == fiefs.EventApprove || d.Event == fiefs.EventReapprove {
		return now == fiefs.StateApproved || now == fiefs.StateActive
	}
	return now == fiefs.StateActive || now == fiefs.StateSuspended
}

// Fill is what booking one fill did, kept under its account and execution ID:
// two brokers may use the same one.
type Fill struct {
	Account     ledger.AccountID
	ID          fiefs.FillID
	Reservation fiefs.ReservationID
	Booking     fiefs.Booking
	// At is when the broker filled it, which its lot keeps.
	At time.Time
}

// Transactions runs what belongs together in one database transaction.
type Transactions interface {
	// InTx runs fn in one database transaction, committed when fn returns nil
	// and rolled back otherwise.
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
	// InTxWaiting is InTx with no wait for any one lock longer than wait: a statement that
	// would wait longer fails with ErrBusy. Waiting for several locks may take longer. After
	// fn succeeds the limit holds until the transaction ends, which is the caller's when ctx
	// carries one.
	InTxWaiting(ctx context.Context, wait time.Duration, fn func(ctx context.Context) error) error
}

// Store keeps the fiefs. Every method called with the context InTx hands on
// runs in that one transaction.
type Store interface {
	Transactions
	Kills
	FlowStore
	Clock
	Decisions
	Commitments

	// Insert stores a new fief, or fails with ErrFiefExists.
	Insert(ctx context.Context, r *Record, at time.Time) error
	// Read returns the fief as it is, at one moment, without locking it.
	Read(ctx context.Context, id fiefs.ID) (Record, error)
	// Lock returns the fief as it is and holds it, so nothing else changes it
	// or reserves from it until the transaction ends.
	Lock(ctx context.Context, id fiefs.ID) (Record, error)
	// Save stores a change, or fails with ErrStale, and with ErrApprovalUsed when
	// its decision's approval has another decision.
	Save(ctx context.Context, c *Change) error
}

// SleeveLeases adds up what a sleeve has leased.
type SleeveLeases interface {
	// LockSleeve holds the sleeve's leases, so no other approval counts them
	// until the transaction ends. It is taken before any fief's lock.
	LockSleeve(ctx context.Context, sleeve SleeveID) error
	// Leased returns the total of the sleeve's leases in currency c, less that
	// of the fief except: those of every fief approved and not yet closed or
	// handed over, a suspended one's among them, since its capital is still out.
	Leased(ctx context.Context, sleeve SleeveID, c kernel.Currency, except fiefs.ID) (Leases, error)
}

// Commitments adds up what a sleeve's and an account's fiefs are committed to.
type Commitments interface {
	SleeveLeases
	AccountFiefs
}

// AccountFiefs adds up what an account's fiefs may still spend.
type AccountFiefs interface {
	// LockAccount holds what the account's fiefs may spend, so no other approval counts
	// its cash until the transaction ends. It is taken after the sleeve's lock and
	// before any fief's.
	LockAccount(ctx context.Context, account ledger.AccountID) error
	// LeftToSpend returns the total of what the account's fiefs with a lease in currency
	// c have left to spend (fiefs.Budget.LeftToSpend), less that of the fief except, for
	// the fiefs whose leases Leased counts.
	LeftToSpend(ctx context.Context, account ledger.AccountID, c kernel.Currency, except fiefs.ID) (Leases, error)
	// Account returns the account the fief names and its mode, both empty until an
	// approval names them, by those alone: what else of its rows can't be read doesn't
	// matter.
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// Clock tells the time.
type Clock interface {
	// Now returns the database's time, the one every replica shares.
	Now(ctx context.Context) (time.Time, error)
}

// Decisions finds the owner's decisions, keeps the rule sets they set, and says who they let
// reach a fief.
type Decisions interface {
	RuleSets
	ApprovedFiefs
	FiefAccess
	AgentImages

	// Decided returns the decision stored on the approval, nil when there is none, and
	// says whether another has replaced it.
	Decided(ctx context.Context, by fiefs.Approval) (*StoredDecision, error)
}

// Leases are the leases of a sleeve, or what an account's fiefs have left to spend of
// theirs, at one moment.
type Leases struct {
	Total kernel.Money
	// Changes counts the changes to those fiefs so far, any of them.
	Changes string
}

// Commitment is what a sleeve has leased, or an account's fiefs have left to spend, and
// what cash it has, at one moment.
type Commitment struct {
	Leases, Cash kernel.Money
}

// FlowStore keeps the values of the cash flows, apart from the flows.
type FlowStore interface {
	// UnvaluedFlows returns the fief's flows that moved money and have no value,
	// oldest first, or with no fief those of every fief.
	UnvaluedFlows(ctx context.Context, fief fiefs.ID) ([]StoredFlow, error)
	// SaveFlowValue stores the value of a flow that has none.
	SaveFlowValue(ctx context.Context, id FlowID, v *FlowValue, at time.Time) error
}

// SleeveCash tells what the leases of a sleeve may add up to (D-238).
type SleeveCash interface {
	// SleeveCash returns the sleeve's cash in c. It counts what the sleeve's
	// fiefs have already spent on holdings as cash, since a lease stays whole
	// while it is spent, and what they lost as gone. It is asked inside the
	// approval's transaction, so it makes no network call; an error refuses the
	// approval.
	SleeveCash(ctx context.Context, sleeve SleeveID, c kernel.Currency) (kernel.Money, error)
}

// Accounts tells which accounts a sleeve has and what is in them (D-285). Both are asked
// inside the transaction of a proposal or an approval, so they make no network call, and
// an error refuses it.
type Accounts interface {
	// SleeveAccounts returns the accounts of the offensive sleeve that may hold fiefs,
	// each with whether it has a trading connection now, and none for any other sleeve.
	SleeveAccounts(ctx context.Context, sleeve SleeveID) ([]fiefs.SleeveAccount, error)
	// AccountCash returns the account's cash in c, by the same fills as the fiefs' books:
	// what they paid is gone from it and what they brought is in it.
	AccountCash(ctx context.Context, account ledger.AccountID, c kernel.Currency) (kernel.Money, error)
}

// KeptFills tells which fills a fief's books lack. The execution context keeps them.
type KeptFills interface {
	// KeptFills returns the execution IDs of the fills kept of the fief's orders that
	// aren't booked. It is asked inside the closing's transaction, with the fief held.
	KeptFills(ctx context.Context, fief fiefs.ID) ([]fiefs.FillID, error)
}

// ErrSignerGone reports a change on an approval whose passkey was removed, or doesn't work
// for another reason, or that the owner took back.
var ErrSignerGone = errors.New("the passkey that signed the approval is gone, or the owner took the approval back")

// ErrTakenBack is the ErrSignerGone of an approval that the owner took back.
var ErrTakenBack = fmt.Errorf("%w: they took it back", ErrSignerGone)

// Signers tells whether an approval that was used still stands. The identity context keeps
// it and its passkey.
type Signers interface {
	// HoldSigner has a removal of the passkey that signed the approval by, and the owner
	// taking every approval back, wait until the transaction ctx carries ends. It fails with
	// ErrSignerGone when either came already, with ErrTakenBack for the latter, when the passkey
	// is disabled, or when the owner signed no such approval. The caller locked the fief first, and writes to the audit log
	// only after.
	HoldSigner(ctx context.Context, by fiefs.Approval) error
}

// Event says that something of a fief changed, naming records by ID and never
// an amount or a quantity (GR-12).
type Event struct {
	// Kind is what changed and how: "fief." with the lifecycle's event or EventAgentUpgraded,
	// "intent." or "order." with the state it is in now, "order.corrected" and
	// "order.settled_at_booked", "fill.booked", or "fill." with why no fief took
	// it, "breach." with the breach, "flow.valued", "reconciliation." with the
	// kind of difference, "broker_event.refused", "placement.unknown",
	// "order.settled_by_owner", "order.ended_by_list", "order.sending" and
	// "order.cancel_requested", "kept_fill.not_the_fiefs", and "direct_trade.booked" and
	// "kept_fill.booked_outside", both of no fief. "by_hand." and "held", "missing",
	// "import_changed" or "not_the_order" are of an order the owner places by hand (D-291).
	// "kill.recorded", "kill.stands" and "kill.cleared" are of a Scope and of no one fief, as is a fill of an unknown
	// intent.
	Kind string
	Fief fiefs.ID
	// Thesis is the ID of the fief's thesis and ThesisVersion the number of the version of it
	// that the fief followed as the change was made, its latest, 0 for none (D-250). Whoever
	// publishes the event leaves the version out: the core's outbox reads it, for every event
	// of a fief alike.
	Thesis        string
	ThesisVersion int
	// Voiding is why the fief's approval was voided, for "fief.void_approval". The
	// fief itself forgets it once it is approved again.
	Voiding fiefs.Voiding
	// Intent is the intent the change is of, if any.
	Intent string
	// Scope is the scope of a kill that began to stand or was cleared, and Kill that
	// kill, the newest of those cleared.
	Scope Scope
	Kill  KillID
	// Fill is the execution ID of the fill behind the change, if any.
	Fill fiefs.FillID
	// Approval is the owner's approval of the change, if it had one.
	Approval fiefs.Approval
	// Session is the owner's session behind a change that needs no approval, for the
	// audit entry (D-250): a revoke, a close, a rejection, a denied intent, a kill, the
	// cancel of their sale, an order settled at what is booked or the answer to a kept
	// fill.
	Session OwnerSessionID
	// By is who made the change when no session of the owner's did: with an approval, too,
	// it is the core that acts on it.
	By Party
	// Policy is the version of the rules an intent was judged by, and Rules those that
	// denied it, if the change is such a decision (D-242).
	Policy string
	Rules  []string
	// Cause is why, in a word of the domain's, where Kind doesn't say it: what suspended
	// the fief, what an order's cancel is asked for or that an intent expired.
	Cause string
	// Account is the account of what the broker reported of no order of ours, and of an
	// order.
	Account ledger.AccountID
	// Order is our reference of the order at the broker, for the cancel of one whose intent
	// isn't known.
	Order string
	// Reconciliation is the ID of the record that says what differed from the
	// broker, if the change is one. The numbers are in the record alone.
	Reconciliation string
	At             time.Time
}

// EventKinds returns every kind of event the use cases of the fiefs publish, for whoever
// has to handle each.
func EventKinds() []string {
	others := []string{"fief.propose", "flow.valued", EventAgentUpgraded}
	events := fiefs.Events()
	out := make([]string, 0, len(events)+len(others))
	out = append(out, others...)
	for _, e := range events {
		out = append(out, "fief."+string(e))
	}
	return out
}

// Names are whose a fief is, as a record of its changes names it.
type Names struct {
	Agent  AgentID
	Thesis string
	// Version is zero while no approval holds, as Record's.
	Version fiefs.ThesisVersion
}

// Party is who made a change that no session of the owner's did.
type Party string

// The parties. The zero one is the core itself, acting by its rules or on an approval.
const (
	PartyCore   Party = ""
	PartyAgent  Party = "agent"
	PartyBroker Party = "broker"
)

// Outbox takes a change's events into the core's outbox (D-241), in the
// transaction ctx carries: they are published if and only if the change is
// made. An error undoes the change.
type Outbox interface {
	Enqueue(ctx context.Context, events []Event) error
}
