package app

import (
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Listed is a fief as a list names it: only what says which it is and where it
// stands, so that one whose other values can't be read is listed all the same.
type Listed struct {
	ID    fiefs.ID
	State fiefs.State
	// Since is when the fief came to its state, zero when it isn't kept.
	Since time.Time
}

// HistoryKind is what an entry of a fief's history is about.
type HistoryKind string

// The kinds of entries, a closed set.
const (
	// HistoryTransition: the fief's state changed, or why it is suspended did
	// (D-239).
	HistoryTransition HistoryKind = "transition"
	// HistoryDecision: a decision set the fief's mode, settings or lease.
	HistoryDecision HistoryKind = "decision"
	// HistoryBreach: a fill or a check raised a breach (D-247).
	HistoryBreach HistoryKind = "breach"
	// HistoryUpgrade: the fief's agent was seen to run another image, under the same
	// install (Fiefs.FollowUpgrades).
	HistoryUpgrade HistoryKind = "upgrade"
)

// HistoryEntry is one thing that happened to a fief. Only the fields of its
// kind are set.
type HistoryEntry struct {
	Kind HistoryKind
	// Seq tells the entries of a kind apart, a later one higher.
	Seq int64
	At  time.Time

	// From, To, Suspension and Voided are a transition's: From is empty for the
	// proposal.
	From, To   fiefs.State
	Suspension fiefs.Suspension
	Voided     fiefs.Voiding

	// Event and Decision are a decision's: Decision is nil also when its numbers
	// can't be read.
	Event    fiefs.Event
	Decision *DecisionEntry

	// Breach and Fill are a breach's: Fill is empty for one raised outside a
	// fill.
	Breach fiefs.Breach
	Fill   fiefs.FillID

	// ImageBefore and Image are an upgrade's: what the agent ran before and runs since.
	ImageBefore, Image string
}

// DecisionEntry is a decision with the fief's mode, settings and lease as they
// were after it. The mode, the gains setting and the drawdown limit are empty
// where the fief had none.
type DecisionEntry struct {
	// Approved says that the decision was made on an approval of the owner.
	Approved      bool
	Mode          fiefs.Mode
	Gains         fiefs.Gains
	Lease         kernel.Money
	Ceiling       *kernel.Money
	DrawdownLimit kernel.Decimal
}

// HistoryCursor marks the last entry of a page of a fief's history; the next
// page has the ones before it.
type HistoryCursor struct {
	At   time.Time
	Kind HistoryKind
	Seq  int64
}

// Cursor returns the cursor of e.
func (e *HistoryEntry) Cursor() HistoryCursor {
	return HistoryCursor{At: e.At, Kind: e.Kind, Seq: e.Seq}
}
