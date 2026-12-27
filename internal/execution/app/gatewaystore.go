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

var (
	// ErrNoPlacement reports an intent, or a reference, no order was placed for.
	ErrNoPlacement = errors.New("no order was placed for the intent")
	// ErrReferenceTaken reports an intent whose client reference another one has.
	ErrReferenceTaken = errors.New("another intent has the client reference")
)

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
	// PlacementUnknown: the broker's answer never came, and it may have forgotten
	// the order since. It is never placed again: an event of the order settles it,
	// or the owner (SettleOrders).
	PlacementUnknown PlacementState = "unknown"
)

// Placement is the gateway's record of placing the order of one intent. There is
// at most one for an intent. Attempt counts the calls, Began is when the latest
// one did, and Deadline when it is over at the latest. Changed is when anything
// was last heard or done of the order.
type Placement struct {
	Intent   execution.IntentID
	Fief     fiefs.ID
	Account  ledger.AccountID
	Ref      execution.ClientRef
	State    PlacementState
	Attempt  int
	Began    time.Time
	Deadline time.Time
	Changed  time.Time
}

// idle says whether nobody is asking the broker for the order: it has shown that the
// attempts before made none, and the next has to wait. Such a placement is over as it
// begins. An attempt that calls the broker never is.
func (p *Placement) idle() bool {
	return p.State == PlacementSending && p.Deadline.Equal(p.Began)
}

// Routed is an intent routed to the broker, with its fief. Unplaced also says when it
// expires, nil for never, and whether an attempt at its order was made.
type Routed struct {
	Intent    execution.IntentID
	Fief      fiefs.ID
	ExpiresAt *time.Time
	Tried     bool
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
	// false when there is one, made by another replica or by a stop. It fails with
	// ErrReferenceTaken when another intent's has the reference.
	Begin(ctx context.Context, p *Placement, at time.Time) (bool, error)
	// Placement returns the intent's placement, or fails with ErrNoPlacement.
	Placement(ctx context.Context, id execution.IntentID) (Placement, error)
	// PlacementOf returns the placement of the reference, or fails with
	// ErrNoPlacement.
	PlacementOf(ctx context.Context, ref execution.ClientRef) (Placement, error)
	// Retry takes over a sending placement whose attempt is p's, as the next
	// attempt, from at until deadline, and says whether it did.
	Retry(ctx context.Context, p *Placement, deadline, at time.Time) (bool, error)
	// End gives a placement whose attempt is p's another state, unless the broker's
	// answer ended it, and says whether it did.
	End(ctx context.Context, p *Placement, state PlacementState, at time.Time) (bool, error)
	// Unplaced returns the intents routed to the broker that have no placement or
	// one still sending, oldest first.
	Unplaced(ctx context.Context) ([]Routed, error)
	// Unmatched returns the account's placements not matched yet.
	Unmatched(ctx context.Context, account ledger.AccountID) ([]Placement, error)
	// Match records that the ledger and the broker agree on the intent's order by a
	// comparison that began at since, unless an event of it came since.
	Match(ctx context.Context, id execution.IntentID, since, at time.Time) error
	// Working returns the intents of the fief's agent whose orders are at the broker
	// or on their way there, by the rows of the orders and intents alone. The owner's
	// sales aren't among them.
	Working(ctx context.Context, fief fiefs.ID) ([]execution.IntentID, error)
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
	// OutcomeStale: it is a confirmation older than one the ledger has, or a
	// rejection of an attempt that others may have followed.
	OutcomeStale EventOutcome = "stale"
	// OutcomeRefused: the ledger can't take it, as it says what can't be of the
	// order as it is. The reconciler finds what comes of that.
	OutcomeRefused EventOutcome = "refused"
)

// Unreadable is an event of an order of ours, or a fill of anybody's, that says nothing
// that can be booked, or even stored as it is, such as a fill of no units: its kind and a text
// of what it says, both cut to what the database takes, and the hash of all of it.
type Unreadable struct {
	Hash string
	Ref  string
	Kind string
	Says string
}

// Reached is how far an account's events were read: the cursor, and when the
// latest reading that went well began, zero before the first.
type Reached struct {
	Cursor string
	Read   time.Time
}

// Reading is what one reading of an account's events brought: where it began, and
// from which cursor to which. The gateway's own events come in one with neither.
type Reading struct {
	Events      []BrokerEvent
	After, Next string
	Began       time.Time
}

// Inbox keeps the broker's events from their coming until they are booked.
type Inbox interface {
	// Reached returns how far the account's events were read.
	Reached(ctx context.Context, account ledger.AccountID) (Reached, error)
	// Receive stores the events of the account it hasn't, each with the next
	// number of its order's. A new event of an order ends its placement if the
	// broker's answer is missing, and has it compared again; a rejection only ends
	// the first attempt, since it doesn't say which it is of. It moves the cursor to
	// the reading's next, unless it isn't where the reading began any more, and
	// notes when the reading began.
	Receive(ctx context.Context, account ledger.AccountID, r *Reading, at time.Time) error
	// KeepUnreadable stores an event that can't be booked, and says whether it is
	// new.
	KeepUnreadable(ctx context.Context, account ledger.AccountID, u *Unreadable, at time.Time) (bool, error)
	// ToBook returns the events not booked yet, oldest first.
	ToBook(ctx context.Context) ([]Received, error)
	// Booked records what became of an event, and says whether nothing had been.
	Booked(ctx context.Context, r *Received, outcome EventOutcome, at time.Time) (bool, error)
}

// Cancels keeps the cancels asked for until the broker is done with the orders.
type Cancels interface {
	// Request stores that the order is to be cancelled, on event, if it isn't yet, and says
	// whether it did.
	Request(ctx context.Context, o OrderKey, event execution.Event, at time.Time) (bool, error)
	// Requested returns the event the order's cancel was asked on, empty when none
	// was.
	Requested(ctx context.Context, o OrderKey) (execution.Event, error)
	// Late returns the intents, the owner's sales too, that expired by the time at, whose orders
	// the broker may have and for which no cancel was asked yet, oldest first.
	Late(ctx context.Context, at time.Time) ([]Routed, error)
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

// Traded is what every fill that the broker reported and that is booked on an account changed
// in it, and how many there are.
type Traded struct {
	execution.Amounts

	Fills int64
}

// OutsideFill is a fill on an account that no fief's order has, as the broker reported
// it: its ID of the order, and what was traded.
type OutsideFill struct {
	Account    ledger.AccountID
	BrokerID   execution.BrokerOrderID
	Instrument ledger.Instrument
	Side       execution.Side
	Fill       execution.Fill
	// Answered says that the owner answered that it is no fill of our orders', though it
	// may name one (BudgetLedger.NotTheFiefs).
	Answered bool
}

// whole says whether f can be booked without an order of ours: it says what was traded, on
// which account, when, and at what price and fee. A fee of no currency is none.
func (f *OutsideFill) whole() bool {
	e := &f.Fill
	return f.Account != "" && f.Instrument.Validate() == nil && sided(f.Side) &&
		checkIsFill(e) == nil && dated(e.At) && (e.Fee.IsZero() || !e.Fee.Currency().IsZero())
}

// sided says whether side is one.
func sided(side execution.Side) bool { return side == execution.SideBuy || side == execution.SideSell }

// OutsideBooking books a fill on its account outside any fief.
type OutsideBooking interface {
	// BookOutside books f, and says whether it did: false when the broker's order has
	// the fill already. It fails with fiefsapp.ErrFillElsewhere when another order has a
	// fill of that execution ID, or when the broker's order is one of ours and the owner
	// hasn't answered that the fill isn't of it.
	BookOutside(ctx context.Context, f *OutsideFill, at time.Time) (bool, error)
}

// Outside keeps the fills booked on an account outside any fief (D-281).
type Outside interface {
	OutsideBooking

	// Traded returns what the account's fills changed in it, those of the fiefs' orders
	// and those outside them. Those of orders placed by hand are left out: they are from the
	// account's ledger, which has them already.
	Traded(ctx context.Context, account ledger.AccountID) (Traded, error)
	// LateOutside returns what each fill booked outside any fief at since or after
	// changed.
	LateOutside(ctx context.Context, account ledger.AccountID, since time.Time) ([]execution.Amounts, error)
}

// Comparisons keeps the comparisons of the accounts.
type Comparisons interface {
	// Compared stores c, unless the account's latest comparison isn't before any
	// more, and returns its ID, zero when it wasn't stored.
	Compared(ctx context.Context, c *Comparison, before int64, at time.Time) (int64, error)
	// Latest returns the account's latest comparisons.
	Latest(ctx context.Context, account ledger.AccountID) (Latest, error)
	// FilledSince says whether a fill of the account's was booked at since or
	// after, also outside any fief.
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
	Outside
}

// GatewayFiefs is what the gateway needs of the fiefs' store.
type GatewayFiefs interface {
	Fiefs

	// Halted returns the fiefs whose orders are to be cancelled, or of those only
	// the one named: suspended or revoked and not handed over, or active under a
	// kill that stands.
	Halted(ctx context.Context, fief fiefs.ID) ([]fiefsapp.Owned, error)
}
