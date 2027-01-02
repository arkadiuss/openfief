package agenttools

import (
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// Instrument is an instrument as an agent names it. Both count: another symbol is another
// instrument.
type Instrument struct{ ISIN, Symbol string }

// Wake is what an agent is told of its wake.
type Wake struct {
	Name  string
	Cause orchestration.Cause
	// Due is when a scheduled wake was due, zero for another.
	Due time.Time
	// NoPrices says that the prices of the day it was due on hadn't arrived.
	NoPrices bool
	// Ends is when its calls are refused from.
	Ends time.Time
	// Events are what happened since the agent was last told, oldest first.
	Events []Event
	// LastReview is the latest review this install wrote of the fief, nil before its first
	// (D-298).
	LastReview *app.WrittenReview
}

// Event is something that happened to the fief, and the agent's own ID of the intent it was
// about, empty for none.
type Event struct {
	Kind   orchestration.EventKind
	Intent string
}

// Fief is an agent's own fief as it is told of it, with every limit the owner set.
type Fief struct {
	Mode fiefs.Mode
	// Lease is the most it may use, and Available what a new intent may still reserve.
	Lease, Available kernel.Money
	Holdings         []Holding
	// Instruments are what it may buy.
	Instruments []Instrument
	Limits      Limits
}

// Holding is what a fief holds of an instrument: Free is what no open sale has reserved, and Cost
// what all of it cost.
type Holding struct {
	Instrument     Instrument
	Quantity, Free kernel.Quantity
	Cost           kernel.Money
}

// Limits are the limits of a fief beside its lease and its instruments (fiefs.RuleSpec).
type Limits struct {
	Sides       []fiefs.Side
	MaxBuy      kernel.Money
	Expires     time.Time
	BandPercent kernel.Decimal
	MaxIntents  int
	Window      time.Duration
	MinTurnover kernel.Money
	// DrawdownPercent is how far the fief's value may fall from its peak, zero for no limit.
	DrawdownPercent kernel.Decimal
	// Ceiling is the most gains may raise the lease to, nil when they don't raise it.
	Ceiling *kernel.Money
}

// shows says whether the fief may buy the instrument or holds it.
func (f *Fief) shows(in Instrument) bool {
	return slices.Contains(f.Instruments, in) || slices.ContainsFunc(f.Holdings, func(h Holding) bool { return h.Instrument == in })
}

// Thesis is the version of the owner's text that an agent works on.
type Thesis struct {
	Version int
	Draft   thesis.Draft
}

// Price is the close of a trading day.
type Price struct {
	Day   kernel.Date
	Close kernel.Money
}

// NewIntent is an intent an agent sends, always a limit order. ID is the agent's own.
type NewIntent struct {
	ID            string
	Instrument    Instrument
	Side          fiefs.Side
	Quantity      kernel.Quantity
	Limit         kernel.Money
	ThesisVersion int
	// Expires is zero for the end of the trading session it is meant for.
	Expires time.Time
}

// Refusal is why an intent wasn't taken, and that nothing is kept of it. Whoever can't tell whether
// it was taken fails instead, so that the agent sends the same intent again.
type Refusal string

// The refusals, a closed set.
const (
	RefusalInvalid     Refusal = "invalid"
	RefusalIDTaken     Refusal = "id_taken"
	RefusalKilled      Refusal = "killed"
	RefusalDraftOnly   Refusal = "draft_only"
	RefusalNotActive   Refusal = "not_active"
	RefusalUnavailable Refusal = "unavailable"
	RefusalRateLimited Refusal = "rate_limited"
)

// Status is where an intent and its order stand.
type Status string

// The statuses, a closed set.
const (
	StatusRejected      Status = "rejected"
	StatusReserved      Status = "reserved"
	StatusAwaitingOwner Status = "awaiting_owner"
	StatusEnded         Status = "ended"
	StatusRouted        Status = "routed"
	StatusWorking       Status = "working"
	StatusPartlyFilled  Status = "partially_filled"
	StatusFilled        Status = "filled"
	StatusCancelled     Status = "cancelled"
)

// Intent is an intent the gateway took, with what became of it.
type Intent struct {
	NewIntent

	Submitted time.Time
	Status    Status
	// DeniedBy are the rules that denied it: as it was sent (StatusRejected), or later
	// (StatusEnded). Of one that ended for anything else, why isn't kept.
	DeniedBy []string
	Filled   kernel.Quantity
	// Fills are oldest first.
	Fills []Fill
}

// Fill is a part of an order that was filled, at the price of a unit.
type Fill struct {
	Quantity   kernel.Quantity
	Price, Fee kernel.Money
	At         time.Time
}

// Answer is what came of an intent that was sent: the intent, or why it wasn't taken.
type Answer struct {
	Intent  *Intent
	Refusal Refusal
}
