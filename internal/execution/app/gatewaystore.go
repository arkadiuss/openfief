package app

import (
	"context"
	"errors"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrNoPlacement reports an intent, or a reference, no order was placed for.
var ErrNoPlacement = errors.New("no order was placed for the intent")

// PlacementState is where the gateway's placing of an intent's order is.
type PlacementState string

// The states, a closed set.
const (
	// PlacementSending: the broker is being called, or its answer never came.
	PlacementSending PlacementState = "sending"
	// PlacementPlaced: the broker has the order.
	PlacementPlaced PlacementState = "placed"
	// PlacementRejected: the broker refused it.
	PlacementRejected PlacementState = "rejected"
	// PlacementWithdrawn: it was stopped before the broker had it, for good.
	PlacementWithdrawn PlacementState = "withdrawn"
)

// Placement is the gateway's record of placing the order of one intent. There is
// at most one for an intent. Attempt counts the calls, and Deadline is when the
// latest one is over at the latest.
type Placement struct {
	Intent   execution.IntentID
	Fief     fiefs.ID
	Account  ledger.AccountID
	Ref      execution.ClientRef
	State    PlacementState
	Attempt  int
	Deadline time.Time
}

// order names the placement's order at the broker.
func (p *Placement) order() OrderKey { return OrderKey{Account: p.Account, Ref: p.Ref} }

// OrderKey names an order at the broker by our reference.
type OrderKey struct {
	Account ledger.AccountID
	Ref     execution.ClientRef
}

// Placements keeps the orders' placements.
type Placements interface {
	// Begin stores the first placement of an intent, and says whether it did:
	// false when there is one, made by another replica or by a stop.
	Begin(ctx context.Context, p *Placement, at time.Time) (bool, error)
	// Placement returns the intent's placement, or fails with ErrNoPlacement.
	Placement(ctx context.Context, id execution.IntentID) (Placement, error)
	// PlacementOf returns the placement of the reference, or fails with
	// ErrNoPlacement.
	PlacementOf(ctx context.Context, ref execution.ClientRef) (Placement, error)
	// Retry takes over a sending placement whose attempt is p's, as the next
	// attempt, until deadline, and says whether it did.
	Retry(ctx context.Context, p *Placement, deadline, at time.Time) (bool, error)
	// End gives a sending placement whose attempt is p's its final state, and says
	// whether it did.
	End(ctx context.Context, p *Placement, state PlacementState, at time.Time) (bool, error)
	// Unplaced returns the intents routed to the broker that have no placement or
	// one still sending, oldest first.
	Unplaced(ctx context.Context) ([]execution.IntentID, error)
	// Unmatched returns the account's placements not matched yet.
	Unmatched(ctx context.Context, account ledger.AccountID) ([]Placement, error)
	// Match records that the ledger and the broker agree on the intent's order by a
	// comparison that began at since, unless an event of it came since.
	Match(ctx context.Context, id execution.IntentID, since, at time.Time) error
	// Working returns the fief's intents whose orders are at the broker or on their
	// way there, by the rows of the orders and intents alone: those of its agent, or
	// with all, the owner's sale too.
	Working(ctx context.Context, fief fiefs.ID, all bool) ([]execution.IntentID, error)
}

// Received is an event as the gateway stored it: its account, the intent it is
// of, empty when there is no record of the order, and its place among the events
// the gateway received of the order.
type Received struct {
	BrokerEvent

	Account  ledger.AccountID
	Intent   execution.IntentID
	Received int64
}

// EventOutcome is what became of an event.
type EventOutcome string

// The outcomes, a closed set.
const (
	// OutcomeBooked: it is in the ledger.
	OutcomeBooked EventOutcome = "booked"
	// OutcomeKept: it is a fill no fief takes, which is kept (UnbookedFill).
	OutcomeKept EventOutcome = "kept"
	// OutcomeRepeated: the ledger had it.
	OutcomeRepeated EventOutcome = "repeated"
	// OutcomeStale: it is a confirmation older than one the ledger has.
	OutcomeStale EventOutcome = "stale"
	// OutcomeRefused: the ledger can't take it, as it says what can't be of the
	// order as it is. The reconciler finds what comes of that.
	OutcomeRefused EventOutcome = "refused"
)

// Inbox keeps the broker's events from their coming until they are booked.
type Inbox interface {
	// Cursor returns how far the account's events were read.
	Cursor(ctx context.Context, account ledger.AccountID) (string, error)
	// Receive stores the events of the account it hasn't, each with the next
	// number of its order's. An event of an order ends its placement if that is
	// still sending, as placed or rejected, and has it compared again. With next it
	// moves the cursor there, unless it isn't at after any more.
	Receive(ctx context.Context, account ledger.AccountID, events []BrokerEvent, after, next string, at time.Time) error
	// Waiting returns the events not booked yet, oldest first.
	Waiting(ctx context.Context) ([]Received, error)
	// Booked records what became of an event, and says whether nothing had been.
	Booked(ctx context.Context, r *Received, outcome EventOutcome, at time.Time) (bool, error)
}

// Cancels keeps the cancels asked for until the broker is done with the orders.
type Cancels interface {
	// Request stores that the order is to be cancelled, on event, if it isn't yet.
	Request(ctx context.Context, o OrderKey, event execution.Event, at time.Time) error
	// Requested returns the event the order's cancel was asked on, empty when none
	// was.
	Requested(ctx context.Context, o OrderKey) (execution.Event, error)
	// Asked returns the orders still to be cancelled, oldest request first.
	Asked(ctx context.Context) ([]OrderKey, error)
	// Finish ends the order's request.
	Finish(ctx context.Context, o OrderKey, at time.Time) error
}

// FailedSide is the side a comparison couldn't read.
type FailedSide string

// The sides, a closed set.
const (
	FailedLedger FailedSide = "ledger"
	FailedBroker FailedSide = "broker"
)

// Comparison is one comparison of an account with the broker's figures: when it
// began, which side it couldn't read if it failed, and what it found.
type Comparison struct {
	ID       int64
	Account  ledger.AccountID
	Started  time.Time
	Failed   FailedSide
	Findings []execution.Finding
}

// Latest is an account's latest comparison, and its latest that didn't fail, each
// zero when there is none.
type Latest struct {
	Last     Comparison
	Complete Comparison
}

// LateFills are the units of an order booked lately, and what they brought or
// cost.
type LateFills struct {
	Units kernel.Quantity
	Value kernel.Decimal
}

// Comparisons keeps the comparisons of the accounts.
type Comparisons interface {
	// Compared stores c, unless the account's latest comparison isn't before any
	// more, and returns its ID, zero when it wasn't stored.
	Compared(ctx context.Context, c *Comparison, before int64, at time.Time) (int64, error)
	// Latest returns the account's latest comparisons.
	Latest(ctx context.Context, account ledger.AccountID) (Latest, error)
	// FilledSince says whether a fill of the account's was booked at since or
	// after.
	FilledSince(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error)
	// LateFills returns the fills of the account's orders booked at since or after.
	LateFills(ctx context.Context, account ledger.AccountID, since time.Time) (map[execution.IntentID]LateFills, error)
}

// GatewayStore is all the gateway keeps. Its methods join the transaction ctx
// carries (Fiefs.InTx).
type GatewayStore interface {
	Placements
	Inbox
	Cancels
	Comparisons
}

// GatewayFiefs is what the gateway needs of the fiefs' store.
type GatewayFiefs interface {
	Fiefs

	// Halted returns the fiefs whose orders are to be cancelled, or of those only
	// the one named: suspended or revoked and not handed over, or active under a
	// kill that stands.
	Halted(ctx context.Context, fief fiefs.ID) ([]fiefsapp.Owned, error)
}
