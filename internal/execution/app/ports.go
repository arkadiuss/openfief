// Package app holds the execution context's use cases over the budget ledger
// (docs/DESIGN.md D-241, D-247 to D-249): an agent's intent, checked by the
// fief's rules and reserved, its way to an order, the order's fills and cancel,
// and the changes of a fief that touch its open intents: its mode, its
// settings, a kill, a suspension, a revoke, a hand-over and a reactivation.
//
// The budget ledger sends no order and asks no broker: the Gateway does what an
// Outcome says to cancel and reports back what the broker confirmed. Nor does
// it check who calls: an approval is the reference of one the core
// verified (fiefs.Approval, D-244).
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

// Errors of the use cases and the store. None quotes an amount or a quantity
// (GR-12).
var (
	// ErrUnknownIntent reports an intent ID with no intent.
	ErrUnknownIntent = errors.New("unknown intent")
	// ErrIntentExists reports an intent sent under an ID that is taken.
	ErrIntentExists = errors.New("the intent already exists")
	// ErrNoOrder reports a settlement of an intent with no order, or a cancel
	// that confirms units filled of one: what the broker did is recorded first
	// (BudgetLedger.Accept, BudgetLedger.Fill).
	ErrNoOrder = errors.New("the intent has no order")
	// ErrOwnersSale reports an agent's withdrawal of an intent that isn't an agent's: an
	// order of the owner's sell-all (OriginSellAll).
	ErrOwnersSale = errors.New("the intent is the owner's own sale")
	// ErrOrderNotListed reports a cancel that the ledger can't say the order of, while
	// the broker lists none of the intent's: it may have one later (Gateway.Cancel).
	ErrOrderNotListed = errors.New("the broker lists no order of the intent yet")
	// ErrNotOwnersSale reports a cancel of a sale of the owner's that names an agent's
	// order (Gateway.CancelSale).
	ErrNotOwnersSale = errors.New("the order is no sale of the owner's")
	// ErrCorrupt reports stored rows that make no intent or order, or take no
	// more of what they should. A fill they refuse is kept (BudgetLedger.Fill).
	ErrCorrupt = errors.New("corrupt intent rows")
	// ErrOtherAccount reports an order on another account than the one the fief
	// names (D-285). A fill on one is kept (WhyOtherAccount).
	ErrOtherAccount = errors.New("the fief trades on another account")
	// ErrFillKept is fiefsapp.ErrFillKept, which a settling, a hand-over and a
	// reactivation fail with as well as a close.
	ErrFillKept = fiefsapp.ErrFillKept
	// ErrUnavailable reports an intent refused because what it is checked
	// against, the rules, the market data or the fees, can't be read now, or
	// because the ledger wasn't compared with the broker lately (D-248). Nothing
	// is stored, and it may be sent again.
	ErrUnavailable = errors.New("the intent can't be checked now")
	// ErrOwnersFees reports that the fees of a fief come from the rule its owner set on the
	// account, and that it can't be read or gives none (D-291). Sources.Fees fails with it.
	ErrOwnersFees = errors.New("the owner's fee rule can't be used now")
	// ErrFiefUnread reports that the fief itself can't be read, so nobody can say whose fees are its
	// own. Sources.Fees fails with it.
	ErrFiefUnread = errors.New("the fief can't be read now")
	// ErrRateLimited reports an intent that wasn't taken because its agent sent as many as
	// its rules allow, and an earlier one was rejected for that already (Attempts).
	ErrRateLimited = errors.New("the agent sent as many intents as its rules allow")
	// ErrOverLimit reports an attempt over the limit that isn't recorded before it is known
	// whether the gateway takes an intent now (Attempt.Open). No caller of BudgetLedger
	// sees it.
	ErrOverLimit = errors.New("the attempt is over the rate limit")
	// ErrExpired reports an intent past its own expiry, which is neither approved nor
	// routed any more. It holds its reservation until BudgetLedger.Expire.
	ErrExpired = errors.New("the intent has expired")
)

// Placed is an intent with the order it became, nil until it has one.
type Placed struct {
	Intent execution.Intent
	Order  *execution.Order
	// ExpiresAt is the intent's end (NewIntent), zero for none.
	ExpiresAt time.Time
	// Approval is the owner's approval that the routing decision was made on, empty
	// without one.
	Approval fiefs.Approval
	// Install is the UID of the install of the agent that sent it (Submission.Install), empty
	// for the owner's own sale.
	Install string
	// Wake is the wake it was sent in (Submission.Wake), 0 for none.
	Wake int64
}

// NewIntent is an intent to store for the first time.
type NewIntent struct {
	Intent execution.Intent
	// ExpiresAt is its own expiry, or the end of the session it was meant for when its agent
	// gave none (judge.ends), and never its rule set's. It is zero for one that has no end.
	// MaxFee is the fee its agent expects, zero for the owner's own.
	ExpiresAt time.Time
	MaxFee    kernel.Money
	// Install is the UID of the install of the agent that sent it, empty for the owner's own.
	Install string
	// Wake is the wake it was sent in (Submission.Wake), 0 for none.
	Wake int64
}

// Waiting is an intent that holds a reservation and is no order yet: reserved, and
// to be routed, or awaiting the owner.
type Waiting struct {
	Intent      execution.IntentID
	Fief        fiefs.ID
	Origin      execution.Origin
	State       execution.State
	SubmittedAt time.Time
	// Install is the UID of the install of the agent that sent it, empty for the owner's own.
	Install string
	// ExpiresAt is the intent's own expiry, zero for one with none.
	ExpiresAt time.Time
	// ScopeEndsAt is when its fief's scope expires, as its rules say now. No rule lets the
	// intent through from then on, unless the owner sets a later expiry. It is zero for the
	// owner's own sale, which no scope limits, and for a fief whose rules can't be read. The
	// store leaves it out (BudgetLedger.Waiting).
	ScopeEndsAt time.Time
}

// Why says why no fief took a fill. A fill kept for any of these reasons that is
// booked to an order afterwards, on another report of it, is no longer open.
type Why string

// The reasons, a closed set.
const (
	// WhyOutsideFief: the fief is handed over or closed, so the fill belongs to
	// the account, outside any fief, and needs an attention item (D-247).
	WhyOutsideFief Why = "outside_fief"
	// WhyUnexplained: its intent was never routed, so no order of it can be at
	// the broker. The reconciler has to explain it.
	WhyUnexplained Why = "unexplained"
	// WhyUnreadable: rows of its fief, its intent or its order can't be read or
	// take no fill. It is kept until they are repaired (BudgetLedger.BookKept).
	WhyUnreadable Why = "unreadable"
	// WhyOtherAccount: it is on another account than the one the fief names.
	WhyOtherAccount Why = "other_account"
	// WhyUnknownIntent: there is no intent of the ID it names, or it names none.
	WhyUnknownIntent Why = "unknown_intent"
	// WhyInvalidOrder: the order it names, by its broker ID, account, quantity or
	// currency, can't be its intent's.
	WhyInvalidOrder Why = "invalid_order"
	// WhyFee: its fee is below zero, a rebate, or in another currency than its
	// price. How such a fee counts against the lease isn't decided.
	WhyFee Why = "fee_not_bookable"
	// WhyNoTime: it has no time, or one of no year from 1 to 9999, so its lot has no day.
	WhyNoTime Why = "no_time"
	// WhyTaken: another order of its account has a fill with its execution ID.
	WhyTaken Why = "execution_id_taken"
	// WhyOtherFigures: its order has a fill with its execution ID and other
	// units, cost or fee. It may be the broker's correction (D-290), which
	// nothing books yet.
	WhyOtherFigures Why = "other_figures"
)

// Whys returns every one.
func Whys() []Why {
	return []Why{
		WhyOutsideFief, WhyUnexplained, WhyUnreadable, WhyOtherAccount, WhyUnknownIntent, WhyInvalidOrder, WhyFee, WhyNoTime, WhyTaken, WhyOtherFigures,
	}
}

// UnbookedFill is a fill no fief took, kept with all that booking it to the
// account's ledger, or later to its fief, takes: the broker's order it names,
// with its account, and the intent with its fief, side and instrument. Of an
// intent that can't be read, only its ID and its fief are known; the rest is in
// its rows once they are repaired. Of an unknown one there is the ID alone, and
// the order may lack what made it invalid. The owner's answer books one to its account, if
// it can be (BudgetLedger.NotTheFiefs).
type UnbookedFill struct {
	Why    Why
	Intent execution.Intent
	// Order is the order as the report named it: its broker ID, account,
	// quantity and limit price, and the instrument and the side where it said them.
	Order execution.Order
	Fill  execution.Fill
}

// Attempt is one time an agent sends an intent to a fief whose rules let it send Most in
// Window.
type Attempt struct {
	Fief   fiefs.ID
	Intent execution.IntentID
	At     time.Time
	Most   int
	Window time.Duration
	// Open says that the gateway takes an intent of the fief now, as it was asked just
	// before. Only an attempt over the limit needs it.
	Open bool
}

// Attempted is an attempt that was recorded.
type Attempted struct {
	Number int64
	// Over says that the window had as many as the agent may send already.
	Over bool
	// Before are the times the agent sent an intent in the window before it, the latest ones
	// and at most one more than it may send.
	Before []time.Time
}

// OverTries is how many attempts over the limit one window holds at the most. One is
// enough for the owner to be told. The others are those sent before it was rejected.
const OverTries = 10

// Attempts keeps the times agents sent an intent, which the rate limit counts.
type Attempts interface {
	// Attempt records a, which stays whatever comes of it for fiefs.MaxRateWindow, and
	// returns it with those before it. A fief's attempts are recorded one after another, so
	// each sees every one before it.
	//
	// Once the window has Most of them it is the door that a flood ends at: it records
	// nothing and costs neither the fief's lock nor a row. It fails with
	//
	//   - ErrIntentExists when an intent has the ID,
	//   - ErrRateLimited when an intent was rejected for the limit in the window, or OverTries
	//     attempts over the limit are there,
	//   - ErrUnavailable in place of that when the ID was sent before and no intent has it:
	//     that attempt may still become one,
	//   - ErrOverLimit when none of these holds and a isn't Open: nothing would come of it, and
	//     its place is for one the owner is told of.
	//
	// So the window's first intent over the limit is one like any other, with its decision
	// and its event.
	Attempt(ctx context.Context, a *Attempt) (Attempted, error)
	// Hold keeps an attempt from being given back until the transaction that ctx carries ends,
	// which is how GiveBack knows whether an intent came of it.
	Hold(ctx context.Context, number int64) error
	// GiveBack takes back an attempt over the limit that no intent came of, so that it doesn't
	// keep out the one the owner is to be told of. It waits for a transaction that holds the
	// attempt (Hold), which may commit though whoever began it was told that it failed. It does
	// nothing for any other attempt.
	GiveBack(ctx context.Context, number int64) error
}

// Store keeps the intents, their policy decisions, orders and fills. Its
// methods join the transaction ctx carries (Fiefs.InTx). A fief's intents
// change only while the fief is locked, or with its version.
type Store interface {
	Attempts

	Listings
	OwnersWords

	// Insert stores a new intent with its policy decision, or fails with
	// ErrIntentExists.
	Insert(ctx context.Context, i *NewIntent, at time.Time) error
	// Fief returns the fief of an intent, which never changes, or fails with
	// ErrUnknownIntent.
	Fief(ctx context.Context, id execution.IntentID) (fiefs.ID, error)
	// Intent returns an intent with its order and fills.
	Intent(ctx context.Context, id execution.IntentID) (Placed, error)
	// Open returns every intent of the fief that holds a reservation: reserved,
	// awaiting the owner, or routed with an order not yet settled.
	Open(ctx context.Context, fief fiefs.ID) ([]Placed, error)
	// Save stores where an intent and its order are now, the intent's routing
	// decision with its approval, and the order's new fills and confirmations. It
	// fails with fiefsapp.ErrFillElsewhere for a fill whose execution ID is booked to
	// another order, and with fiefsapp.ErrApprovalUsed for an approval of another
	// intent.
	Save(ctx context.Context, p *Placed, at time.Time) error
	// KeepUnbooked stores a fill no fief took, and says whether it did: false
	// for one it has for the same intent already, booked or kept, or booked to the
	// broker's order it names, though one kept as WhyUnreadable is kept again for the
	// reason found since. It fails with fiefsapp.ErrFillElsewhere for one another order
	// has, unless it is kept as WhyTaken or WhyUnknownIntent.
	KeepUnbooked(ctx context.Context, u *UnbookedFill, at time.Time) (bool, error)
	// Unreadable returns the fief's fills kept as WhyUnreadable that aren't
	// booked or kept as another kind since, oldest first. Their intents have
	// their ID and fief alone.
	Unreadable(ctx context.Context, fief fiefs.ID) ([]UnbookedFill, error)
}

// Listings name intents and orders by their rows' names, states and times alone:
// what else of them, or of their fief, can't be read doesn't matter. Each is oldest
// first.
type Listings interface {
	// Waiting returns every fief's intents that hold a reservation and are no order
	// yet.
	Waiting(ctx context.Context) ([]Waiting, error)
	// Unrouted returns those of them that are the fief's agent's.
	Unrouted(ctx context.Context, fief fiefs.ID) ([]execution.IntentID, error)
	// OpenOrders returns the fief's orders that may still be filled.
	OpenOrders(ctx context.Context, fief fiefs.ID) (OpenOrders, error)
	// Unsent returns the owner's approvals of the intents that are routed and have no order
	// at the broker yet, as far as the ledger knows: also of one just sent.
	Unsent(ctx context.Context) ([]fiefs.Approval, error)
	// Owners returns the fiefs that have the order o, by its broker ID and account, in no
	// certain order: more than one when o names no account, and none when it has no
	// broker ID.
	Owners(ctx context.Context, o *execution.Order) ([]fiefs.ID, error)
	// Unresolved returns the kept fills that may be the fief's, that its books lack and
	// that the owner hasn't said aren't the fief's (OwnersWords.KeepAnswer):
	// those kept under it, but for those the account took (WhyOutsideFief), and those
	// kept elsewhere whose report named one of its orders, by the broker's ID and
	// account. One is done once it is booked, on another report, for the intent or to
	// the order it named, which one that named no account did only when a single account
	// has an order of that broker ID.
	Unresolved(ctx context.Context, fief fiefs.ID) ([]KeptName, error)
}

// KeptName names a kept fill, with the intent and the broker's order its report
// named, each of which may be the wrong one. Account is empty when it named none.
type KeptName struct {
	Fill    fiefs.FillID
	Intent  execution.IntentID
	Order   execution.BrokerOrderID
	Account ledger.AccountID
}

// Fiefs is what the use cases need of the fiefs' store
// (internal/fiefs/app.Store).
type Fiefs interface {
	fiefsapp.Kills
	fiefsapp.Clock
	fiefsapp.Decisions
	Stopping

	InTx(ctx context.Context, fn func(ctx context.Context) error) error
	// InTxWaiting is InTx with no wait for any one lock longer than wait.
	InTxWaiting(ctx context.Context, wait time.Duration, fn func(ctx context.Context) error) error
	Read(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error)
	Lock(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error)
	Save(ctx context.Context, c *fiefsapp.Change) error
	// Reserve stores the new reservation id of c in one conditional update of
	// the fief (D-241), and says whether it did: false when the fief changed
	// since it was read or has no room for it any more.
	Reserve(ctx context.Context, c *fiefsapp.Change, id fiefs.ReservationID) (bool, error)
}

// Stopping is what takes a fief's authority whatever else can't be done.
type Stopping interface {
	// InTxWithin is InTx with no statement waiting longer than wait for a lock, and
	// none taking longer than all.
	InTxWithin(ctx context.Context, wait, all time.Duration, fn func(ctx context.Context) error) error
	// InTxToRecord is InTxWithin for recording a kill, and never waits for what goes on
	// in one of those.
	InTxToRecord(ctx context.Context, wait, all time.Duration, fn func(ctx context.Context) error) error
	// InScope returns the fiefs a kill of scope has to stop, always in one order.
	InScope(ctx context.Context, scope fiefsapp.Scope) ([]fiefs.ID, error)
	// Proposed returns the fiefs in scope that are only proposed, always in one order.
	Proposed(ctx context.Context, scope fiefsapp.Scope) ([]fiefs.ID, error)
	// Active says whether the fief is active, by its state alone, and false for one
	// there is no row of.
	Active(ctx context.Context, id fiefs.ID) (bool, error)
	// Stop suspends the fief if it is active, by its state alone, whatever else of
	// its rows can't be read, and for a kill voids the approval of one approved. It
	// returns the state the fief is in then and whether that changed it.
	Stop(ctx context.Context, id fiefs.ID, why fiefs.Suspension, at time.Time) (fiefs.State, bool, error)
}

// Requests are the approvals that wait for the owner, kept by who serves them.
type Requests interface {
	// VoidRequests ends every one about the fief itself, of whatever kind, so that none can be
	// approved any more (D-275). It runs in the transaction ctx carries and takes the
	// requests' locks, which come after the fief's, so it is called last.
	VoidRequests(ctx context.Context, fief fiefs.ID) error
	// VoidOrders does the same to those to approve an order of the intents.
	VoidOrders(ctx context.Context, intents []execution.IntentID) error
}

// Money is what the use cases ask about a fief's money of the fiefs' own
// (fiefsapp.Fiefs).
type Money interface {
	FiefModes
	// Valuation returns the fief's peak and value now, or fails with
	// fiefsapp.ErrFlowUnvalued.
	Valuation(ctx context.Context, r *fiefsapp.Record) (fiefs.Valuation, error)
	// ValueFlows gives the fief's cash flows that have no value theirs.
	ValueFlows(ctx context.Context, fief fiefs.ID) error
	// Connection says whether the fief's account has a trading connection now (D-269).
	Connection(ctx context.Context, r *fiefsapp.Record) (fiefs.Connection, error)
	// LockCash holds the cash of the fief's sleeve and account until the transaction
	// ends. It comes before the kills over the fief and the fief itself.
	LockCash(ctx context.Context, fief fiefs.ID) error
	// AgentInstall returns the install of its agent's plugin that an approval leases the
	// fief to, and fails when there is none, when it isn't the one signed names, if any, and
	// while it can't tell.
	AgentInstall(ctx context.Context, r *fiefsapp.Record, signed string) (fiefsapp.AgentInstall, error)
	// SameAgent fails unless the agent installed now is the one the fief is leased to.
	SameAgent(ctx context.Context, r *fiefsapp.Record) error
	// SentBy fails unless the install of the fief's agent that sent an intent is the one the
	// fief is leased to and is there now: with fiefsapp.ErrAgentReplaced or
	// fiefsapp.ErrAgentNotInstalled, or with fiefsapp.ErrAgentUnknown while that can't be told.
	SentBy(ctx context.Context, r *fiefsapp.Record, install string) error
	// AgentsOn fails with fiefsapp.ErrAgentsOff while agents are off, or while that can't be told
	// (D-212). It makes no network call.
	AgentsOn(ctx context.Context) error
	// CheckReapproval fails with fiefs.ErrAccountCash when the fief's account can't
	// cover it as next, active again (D-285), and with fiefsapp.ErrSleeveCash when its
	// sleeve can't afford the top-up in it, if there is one (D-238). It fails as ServesMode
	// and MayTrade do for the mode of next.
	CheckReapproval(ctx context.Context, was *fiefsapp.Record, next *fiefs.Fief, toppedUp bool) error
}

// FiefModes says which modes a fief may have beside what its account allows (D-269).
type FiefModes interface {
	// MayTrade fails with fiefsapp.ErrNotEvaluated unless the version that the fief's agent runs
	// now may trade in mode, and with fiefsapp.ErrAgentUnknown while that can't be told.
	MayTrade(ctx context.Context, r *fiefsapp.Record, mode fiefs.Mode) error
	// ServesMode fails with fiefsapp.ErrManualNotServed for a mode this core doesn't serve.
	ServesMode(mode fiefs.Mode) error
}

// Policy is what the owner set for a fief's rules (D-242): the parameters of
// each, under the version of this set of them.
type Policy struct {
	Version string
	Params  map[execution.RuleID]execution.RuleParams
}

// Market is what the rules read of an instrument (D-243). Quote is its latest
// one, with its basis and its age by the instrument's trading calendar, and nil
// when the owner's connector has none. Turnover has the trading days there are,
// however few, and is nil only when they couldn't be read: a short history denies
// an intent, and a missing one leaves an owner's approval not taken.
type Market struct {
	Quote    *fiefs.Quote
	Turnover *execution.Turnover
	// Source is the connector instance the quote is from, empty with no quote.
	Source string
	// Closes is the end of the session that an order sent now would trade in, zero with no
	// quote.
	Closes time.Time
}

// Sources tells what an intent is checked against. Every method but PolicyVersion
// is asked before the transaction opens, so it may go over the network. An error
// refuses the intent (D-248), never a missing check.
type Sources interface {
	// PolicyVersion returns the version of the fief's policy now. It is asked again
	// inside the transaction, once the fief is held, so it makes no network call.
	PolicyVersion(ctx context.Context, fief fiefs.ID) (string, error)
	// Policy returns the policy of the fief.
	Policy(ctx context.Context, fief fiefs.ID) (Policy, error)
	// Market returns the market data of the instrument.
	Market(ctx context.Context, in ledger.Instrument) (Market, error)
	// SessionCloses returns the end of the session that an order for the instrument sent now
	// would trade in, and fails when that isn't known.
	SessionCloses(ctx context.Context, in ledger.Instrument) (time.Time, error)
	// SessionOpens returns when the first session of the instrument's market opens that
	// doesn't open before the time from, and fails when that isn't known.
	SessionOpens(ctx context.Context, in ledger.Instrument, from time.Time) (time.Time, error)
	// Symbols returns the symbols that OpenFief knows for the ISIN, none when it knows of no
	// listing. An intent under any other is refused, since the owner reads it as the
	// instrument's name. They come from market data: never from an agent, a thesis or an
	// earlier intent, and not from the owner's ledger, or an agent could find out by trying
	// what the owner holds.
	Symbols(ctx context.Context, isin ledger.ISIN) ([]string, error)
	// Fees returns the fee schedule of the fief's broker, or on an account without a trading
	// connection the owner's own rule, which says so (fiefs.OwnersRule). It fails with
	// ErrOwnersFees when it is that rule that can't be used, and with ErrFiefUnread when it can't
	// read which account the fief is on.
	Fees(ctx context.Context, fief fiefs.ID) (fiefs.FeeSchedule, error)
	// ThesisVersions returns the numbers of the versions of its thesis that the fief follows or
	// followed (D-301).
	ThesisVersions(ctx context.Context, fief fiefs.ID) ([]int, error)
	// Reconciled fails unless the fief's account was compared with the broker's
	// not long ago and nothing of the fief's differed (D-247, D-248).
	Reconciled(ctx context.Context, fief fiefs.ID) error
	// AuditLog fails while the audit log can take no entry (D-248).
	AuditLog(ctx context.Context) error
}

// OpenOrder is an order that may still be filled at the broker, with what a
// cancel of it needs, so that the gateway reads no row again. Of one the broker
// hasn't accepted yet only the intent is known.
type OpenOrder struct {
	Intent  execution.IntentID
	Broker  execution.BrokerOrderID
	Account ledger.AccountID
}

// OpenOrders are a fief's orders that may still be filled.
type OpenOrders struct {
	// Cancel are its agent's that the gateway cancels by their name.
	Cancel []OpenOrder
	// NotListed are those whose rows don't say which order it is, each with what
	// they do say. One with no intent stands for all the orders of a fief that
	// couldn't be read at all. While there is any, the gateway asks the broker for
	// its open orders and cancels the agent's of the fief among them.
	NotListed []OpenOrder
	// Sales are the owner's own (OriginSellAll), each with what its row says. No halt
	// cancels them: a kill's screen lists them, and they stay for the owner to cancel.
	Sales []OpenOrder
}

// Outcome is what a change left for the gateway: the state of the fief, the
// intents released before they became an order, and, once the fief isn't active,
// its agent's orders to cancel at the broker and the owner's sales that stay
// (D-245). Fief is empty for one a kill
// couldn't stop, and proposed for one whose approval it voided.
type Outcome struct {
	OpenOrders

	Fief     fiefs.State
	Released []execution.IntentID
	// Unreleased are the intents of a fief just stopped that couldn't be released,
	// since rows can't be read: they still hold their reservations, and are never
	// routed. Once the rows are repaired, suspending the fief again (Suspend, for its
	// cause) releases them. It can't list them for a fief that can't be read itself.
	Unreleased []execution.IntentID
	// Unvalued says that a gain a fill swept has no value yet, since the fief
	// couldn't be valued, so the drawdown limit's peak isn't moved for it (D-272).
	// The caller raises it: until fiefsapp.Fiefs.ValueFlow or ValueFlows gives it
	// one, nothing that needs the fief's peak goes through.
	Unvalued bool
	// Unbooked says why no fief took the fill that came, which is kept
	// (UnbookedFill), and is empty for one that was booked. The caller raises an
	// attention item (D-247), and for WhyUnreadable has the rows repaired and then
	// calls BudgetLedger.BookKept. Fief is empty but for WhyOutsideFief and
	// WhyUnexplained, and once the fill suspended the fief of the intent it named: every
	// fill kept for another reason than WhyOutsideFief and WhyUnknownIntent does, since
	// the fief's books then miss what the broker did. One that named another fief's
	// order suspends that fief too, also for WhyUnknownIntent: the lists have its
	// intents and orders as well then, and its own event says it is suspended.
	Unbooked Why
}
