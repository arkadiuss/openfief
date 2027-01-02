package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// OrderFacts are the facts of the orders, the fills and the comparisons with the brokers.
type OrderFacts interface {
	// DirectTrades returns the trades and the open orders on the accounts that OpenFief
	// didn't send.
	DirectTrades(ctx context.Context) ([]OutsideTrade, error)
	// OutsideFiefFills returns the orders filled after their fief was over.
	OutsideFiefFills(ctx context.Context) ([]OutsideTrade, error)
	// UnbookedReports returns what can't be booked and no fief can answer for.
	UnbookedReports(ctx context.Context) ([]UnbookedReport, error)
	// KeptFills returns the kept fills that hold a fief back.
	KeptFills(ctx context.Context) ([]KeptFill, error)
	// SalesWithUnitsUnsold returns the owner's sales that ended with units unsold, without
	// their accounts.
	SalesWithUnitsUnsold(ctx context.Context) ([]UnsoldSale, error)
	// UnaccountedIn returns the orders of the accounts whose end nobody can say, and those
	// whose placing wasn't answered, of whatever account.
	UnaccountedIn(ctx context.Context, accounts []ledger.AccountID) ([]UnaccountedOrder, error)
	// OpenOrders returns how many orders of each account may be open at its broker.
	OpenOrders(ctx context.Context) ([]UnwatchedOrders, error)
	// Compared returns how the comparisons of the accounts with their brokers go.
	Compared(ctx context.Context, accounts []ledger.AccountID) ([]ComparedAccount, error)
	// DifferencesIn returns what the last completed comparisons of the accounts confirmed.
	DifferencesIn(ctx context.Context, accounts []ledger.AccountID) ([]BrokerDifference, error)
}

// ComparedAccount is when the last completed comparison of an account began, zero for never.
type ComparedAccount struct {
	Account  ledger.AccountID
	Complete time.Time
}

// FiefFacts are the facts of the fiefs.
type FiefFacts interface {
	// FeesPastReserved returns the orders whose fees passed their reservations.
	FeesPastReserved(ctx context.Context) ([]FeesPastReserved, error)
	// FeesPastRule returns the orders with a fee that the owner's rule doesn't explain.
	FeesPastRule(ctx context.Context) ([]FeesPastReserved, error)
	// SuspendedFiefs returns the suspended fiefs the owner has something to do for.
	SuspendedFiefs(ctx context.Context) ([]SuspendedFief, error)
	// StandingKills returns the kills the owner hasn't cleared, one for each scope.
	StandingKills(ctx context.Context) ([]StandingKill, error)
	// UnvaluedBefore returns the fiefs with a flow at or before the time that still has no
	// value.
	UnvaluedBefore(ctx context.Context, before time.Time) ([]UnvaluedFief, error)
	// NotStarted returns the fiefs approved at or before the time that aren't active, and
	// those closed because they never were.
	NotStarted(ctx context.Context, before time.Time) ([]UnstartedFief, error)
	// AccountsInUse returns the accounts that fiefs name.
	AccountsInUse(ctx context.Context) ([]AccountInUse, error)
	// AnyFiefIn reports whether a fief is in one of the states.
	AnyFiefIn(ctx context.Context, states ...FiefState) (bool, error)
	// FiefAccount returns the account of the fief.
	FiefAccount(ctx context.Context, fief string) (ledger.AccountID, error)
}

// UnstartedFief is a fief that was approved and never became active. It can until Until,
// unless it is Closed, as it is after that.
type UnstartedFief struct {
	Account ledger.AccountID
	Fief    string
	Until   time.Time
	Closed  bool
}

// AccountInUse is an account that fiefs name; Trades says that one of them sends orders to its
// broker.
type AccountInUse struct {
	Account ledger.AccountID
	Trades  bool
}

// FiefState is a state of a fief that a check asks about.
type FiefState string

// The states asked about.
const (
	FiefApproved  FiefState = "approved"
	FiefActive    FiefState = "active"
	FiefSuspended FiefState = "suspended"
)

// WakeFacts are the facts of the agents' wakes.
type WakeFacts interface {
	UnwokenAgents(ctx context.Context) ([]UnwokenAgent, error)
	UnstoppedAgents(ctx context.Context) ([]UnstoppedAgent, error)
	FailingAgents(ctx context.Context) ([]FailingAgent, error)
	// AllEventsSetAside returns the events set aside of every fief.
	AllEventsSetAside(ctx context.Context) ([]EventsSetAside, error)
}

// InstalledAgents knows the fiefs whose agent isn't the install they are leased to.
type InstalledAgents interface {
	Strangers(ctx context.Context) ([]LostAgent, error)
}

// WatchedLimits is what the checks of the drawdown limits found. Both fail with
// ErrLimitsNotSeen while that says nothing yet.
type WatchedLimits interface {
	UnwatchedFiefs() ([]UnwatchedFief, error)
	UnjudgedDays() ([]UnjudgedDays, error)
}

// DrivenIntents knows the fiefs whose waiting intents nothing can route or end. It fails with
// ErrIntentsNotSeen while it can't say.
type DrivenIntents interface {
	StuckIntents() ([]StuckIntents, error)
}

// Comparisons says which accounts this core has tried to compare with their brokers.
type Comparisons interface {
	Tried(account ledger.AccountID) bool
}

// What a check of agent trading can't say: its items stay as they are.
var (
	// ErrNotCompared reports an account this core hasn't tried to compare with its broker yet.
	ErrNotCompared = fmt.Errorf("%w: the accounts weren't compared with their brokers yet", ErrUndecided)
	// ErrLimitsNotSeen reports a watch that hasn't been round yet, or isn't there, so that
	// nothing is taken for well.
	ErrLimitsNotSeen = fmt.Errorf("%w: the fiefs' drawdown limits weren't looked at yet", ErrUndecided)
	// ErrIntentsNotSeen reports intents that weren't looked at for long enough to say what is
	// stuck.
	ErrIntentsNotSeen = fmt.Errorf("%w: the waiting intents weren't looked at for long enough yet", ErrUndecided)
	// ErrAgentsUnread reports that nothing looks at which agents are installed.
	ErrAgentsUnread = fmt.Errorf("%w: trading is off, so no fief's agent is looked for", ErrUndecided)
	// ErrPluginsUnread reports a core that has just started and hasn't read the installed plugins.
	ErrPluginsUnread = fmt.Errorf("%w: the installed plugins weren't read yet", ErrUndecided)
)

const (
	// UnvaluedAfter is how long a flow may be without a value before the owner is told: valuing
	// it takes a moment.
	UnvaluedAfter = 15 * time.Minute
	// PluginsWithin is how long after its start a core may take to read the installed plugins
	// before that is a failure.
	PluginsWithin = 5 * time.Minute
	// IdleAfter is how long an approved fief may not be active before the owner is told: making
	// it active takes seconds.
	IdleAfter = 15 * time.Minute
)

// TradingFacts is what agent trading needs the owner for (Trading), from the facts of the
// contexts that trade. A core with trading off has no Lost, Limits, Intents or Comparisons.
type TradingFacts struct {
	Orders      OrderFacts
	Fiefs       FiefFacts
	Agents      WakeFacts
	Lost        InstalledAgents
	Limits      WatchedLimits
	Intents     DrivenIntents
	Comparisons Comparisons
	Books       AccountLister
	// Connections are the accounts with a trading connection that the core is configured
	// with, up or not: an item about an account stays while its broker is away.
	Connections []ledger.AccountID
	// Stale is how long a completed comparison is good for.
	Stale time.Duration
	Now   func() time.Time
	// Started is when this core started.
	Started time.Time
	// AgentsUnknown says whether an error of Lost or of Agents is that the installed plugins
	// aren't known.
	AgentsUnknown func(error) bool
}

var _ Trading = (*TradingFacts)(nil)

// DirectTrades returns what traded, or is open, on the accounts and wasn't sent from here.
func (t *TradingFacts) DirectTrades(ctx context.Context) ([]OutsideTrade, error) {
	return read(ctx, "reading the direct trades", t.Orders.DirectTrades)
}

// OutsideFiefFills returns the orders filled after their fief was over.
func (t *TradingFacts) OutsideFiefFills(ctx context.Context) ([]OutsideTrade, error) {
	return read(ctx, "reading the fills of fiefs that are over", t.Orders.OutsideFiefFills)
}

// FeesPastReserved returns the fiefs' orders whose fees passed their reservations.
func (t *TradingFacts) FeesPastReserved(ctx context.Context) ([]FeesPastReserved, error) {
	return read(ctx, "reading the orders with fees nobody expected", t.Fiefs.FeesPastReserved)
}

// FeesPastRule returns the fiefs' orders with a fee that the owner's rule doesn't explain.
func (t *TradingFacts) FeesPastRule(ctx context.Context) ([]FeesPastReserved, error) {
	return read(ctx, "reading the orders with fees nobody expected", t.Fiefs.FeesPastRule)
}

// UnsoldSales returns the owner's sales that ended with units unsold, each with its fief's
// account.
func (t *TradingFacts) UnsoldSales(ctx context.Context) ([]UnsoldSale, error) {
	found, err := read(ctx, "reading the sales with units unsold", t.Orders.SalesWithUnitsUnsold)
	if err != nil {
		return nil, err
	}
	out := make([]UnsoldSale, 0, len(found))
	for _, u := range found {
		if u.Account, err = t.Fiefs.FiefAccount(ctx, u.Fief); err != nil {
			return nil, fmt.Errorf("reading a fief's account: %w", err)
		}
		out = append(out, u)
	}
	return out, nil
}

// UnbookedReports returns what the broker reported that nobody can book.
func (t *TradingFacts) UnbookedReports(ctx context.Context) ([]UnbookedReport, error) {
	return read(ctx, "reading the reports that can't be booked", t.Orders.UnbookedReports)
}

// SuspendedFiefs returns the suspended fiefs the owner has something to do for.
func (t *TradingFacts) SuspendedFiefs(ctx context.Context) ([]SuspendedFief, error) {
	return t.Fiefs.SuspendedFiefs(ctx) //nolint:wrapcheck // it says what it read
}

// UnaccountedOrders returns the orders whose end nobody can say.
func (t *TradingFacts) UnaccountedOrders(ctx context.Context) ([]UnaccountedOrder, error) {
	accounts, err := t.accounts(ctx, false)
	if err != nil {
		return nil, err
	}
	found, err := t.Orders.UnaccountedIn(ctx, accounts)
	if err != nil {
		return nil, fmt.Errorf("reading the orders nobody can account for: %w", err)
	}
	return found, nil
}

// KeptFills returns the kept fills that hold a fief back.
func (t *TradingFacts) KeptFills(ctx context.Context) ([]KeptFill, error) {
	return read(ctx, "reading the kept fills", t.Orders.KeptFills)
}

// LateComparisons returns the accounts that need comparing and weren't for longer than a
// comparison is good for: those with a trading connection, up or not, which are kept for agents, and
// those of a fief that sends orders to the broker, though its connection is gone.
func (t *TradingFacts) LateComparisons(ctx context.Context) ([]LateComparison, error) {
	compared, err := t.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	// Asked before the comparisons are read: one made in between isn't in what was read.
	untried := slices.DeleteFunc(slices.Clone(compared), func(a ledger.AccountID) bool {
		return t.Comparisons == nil || !slices.Contains(t.Connections, a) || t.Comparisons.Tried(a)
	})
	found, err := t.Orders.Compared(ctx, compared)
	if err != nil {
		return nil, fmt.Errorf("reading the comparisons: %w", err)
	}
	found = slices.DeleteFunc(found, func(c ComparedAccount) bool { return !c.Complete.IsZero() && t.Now().Sub(c.Complete) <= t.Stale })
	if len(found) == 0 {
		return nil, nil
	}
	return t.late(ctx, found, untried)
}

// UnwatchedOrders returns the accounts with orders that may be open at a broker the core isn't
// configured with a connection to.
func (t *TradingFacts) UnwatchedOrders(ctx context.Context) ([]UnwatchedOrders, error) {
	open, err := t.Orders.OpenOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the open orders: %w", err)
	}
	var out []UnwatchedOrders
	for _, o := range open {
		if !slices.Contains(t.Connections, o.Account) {
			out = append(out, o)
		}
	}
	return out, nil
}

// BrokerDifferences returns what differs from the broker's figures in the accounts that are
// compared with them.
func (t *TradingFacts) BrokerDifferences(ctx context.Context) ([]BrokerDifference, error) {
	compared, err := t.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	return t.differences(ctx, compared)
}

// LeftDifferences returns what differed when the accounts were last compared that aren't any more.
func (t *TradingFacts) LeftDifferences(ctx context.Context) ([]BrokerDifference, error) {
	compared, err := t.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	all, err := t.accounts(ctx, false)
	if err != nil {
		return nil, err
	}
	return t.differences(ctx, slices.DeleteFunc(all, func(a ledger.AccountID) bool { return slices.Contains(compared, a) }))
}

// StandingKills returns the kills that stand, one for each scope.
func (t *TradingFacts) StandingKills(ctx context.Context) ([]StandingKill, error) {
	return read(ctx, "reading the kills", t.Fiefs.StandingKills)
}

// UnvaluedFiefs returns the fiefs whose value around a flow isn't known for longer than that
// takes.
func (t *TradingFacts) UnvaluedFiefs(ctx context.Context) ([]UnvaluedFief, error) {
	found, err := t.Fiefs.UnvaluedBefore(ctx, t.Now().Add(-UnvaluedAfter))
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs with no value: %w", err)
	}
	return found, nil
}

// UnwatchedFiefs returns the fiefs whose drawdown limit can't be checked. It fails with
// ErrLimitsNotSeen while trading is off and a fief is active: nothing checks its limit then either.
func (t *TradingFacts) UnwatchedFiefs(ctx context.Context) ([]UnwatchedFief, error) {
	if t.Limits == nil {
		return nil, t.unless(ctx, ErrLimitsNotSeen, FiefActive)
	}
	return t.Limits.UnwatchedFiefs() //nolint:wrapcheck // it says what it can't say
}

// UnjudgedDays returns the days on which the fiefs had no value. It fails with ErrLimitsNotSeen
// while trading is off and a fief isn't over: nothing looks at them then, and the days stay
// without a value.
func (t *TradingFacts) UnjudgedDays(ctx context.Context) ([]UnjudgedDays, error) {
	if t.Limits == nil {
		return nil, t.unless(ctx, ErrLimitsNotSeen, FiefActive, FiefSuspended)
	}
	return t.Limits.UnjudgedDays() //nolint:wrapcheck // as above
}

// StuckIntents returns the fiefs whose agents' intents nothing can route or end. It fails with
// ErrIntentsNotSeen while trading is off, since they wait on.
func (t *TradingFacts) StuckIntents(context.Context) ([]StuckIntents, error) {
	if t.Intents == nil {
		return nil, ErrIntentsNotSeen
	}
	return t.Intents.StuckIntents() //nolint:wrapcheck // as above
}

// LostAgents returns the fiefs whose agent isn't the one they are leased to. It fails with
// ErrAgentsUnread while trading is off and a fief is approved or active, and with
// ErrPluginsUnread while a core that has just started doesn't know the installed plugins.
func (t *TradingFacts) LostAgents(ctx context.Context) ([]LostAgent, error) {
	if t.Lost == nil {
		return nil, t.unless(ctx, ErrAgentsUnread, FiefApproved, FiefActive)
	}
	return t.strangers(ctx)
}

// IdleFiefs returns the approved fiefs that aren't active for longer than IdleAfter, and those
// closed for it. One whose agent is lost has an item that says so, so it fails with ErrPluginsUnread
// while a core that has just started can't tell whose is. Later none is left out for that.
func (t *TradingFacts) IdleFiefs(ctx context.Context) ([]IdleFief, error) {
	found, err := t.Fiefs.NotStarted(ctx, t.Now().Add(-IdleAfter))
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs that didn't start: %w", err)
	}
	var lost []LostAgent
	if len(found) > 0 && t.Lost != nil {
		if lost, err = t.strangers(ctx); errors.Is(err, ErrPluginsUnread) {
			return nil, err
		}
	}
	overdue := t.Now().Add(-IdleAfter)
	out := make([]IdleFief, 0, len(found))
	for _, n := range found {
		if slices.ContainsFunc(lost, func(l LostAgent) bool { return l.Fief == n.Fief }) {
			continue
		}
		out = append(out, IdleFief{Account: n.Account, Fief: n.Fief, Until: n.Until, Closed: n.Closed, Kept: !n.Closed && n.Until.Before(overdue)})
	}
	return out, nil
}

// UnwokenAgents returns the agents whose planned wake is long overdue.
func (t *TradingFacts) UnwokenAgents(ctx context.Context) ([]UnwokenAgent, error) {
	found, err := t.Agents.UnwokenAgents(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agents that weren't woken: %w", t.unreadYet(err))
	}
	return found, nil
}

// UnstoppedAgents returns the agents told to stop longer ago than a stop may take.
func (t *TradingFacts) UnstoppedAgents(ctx context.Context) ([]UnstoppedAgent, error) {
	return read(ctx, "reading the agents that weren't stopped", t.Agents.UnstoppedAgents)
}

// FailingAgents returns the agents that keep failing.
func (t *TradingFacts) FailingAgents(ctx context.Context) ([]FailingAgent, error) {
	return read(ctx, "reading the agents that keep failing", t.Agents.FailingAgents)
}

// EventsSetAside returns the fiefs whose agent isn't told of everything any more, but for
// those whose agent still fails: that has an item already, and this one follows it.
func (t *TradingFacts) EventsSetAside(ctx context.Context) ([]EventsSetAside, error) {
	found, err := read(ctx, "reading the events that were set aside", t.Agents.AllEventsSetAside)
	if err != nil {
		return nil, err
	}
	failing, err := t.FailingAgents(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]EventsSetAside, 0, len(found))
	for _, a := range found {
		if !slices.ContainsFunc(failing, func(f FailingAgent) bool { return f.Fief == a.Fief }) {
			out = append(out, a)
		}
	}
	return out, nil
}

// read returns what list returns, and says what was being read when it fails.
func read[T any](ctx context.Context, doing string, list func(context.Context) ([]T, error)) ([]T, error) {
	found, err := list(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", doing, err)
	}
	return found, nil
}

// strangers returns the fiefs whose agent isn't theirs. It fails with ErrPluginsUnread while the
// installed plugins aren't known and this core started less than PluginsWithin ago.
func (t *TradingFacts) strangers(ctx context.Context) ([]LostAgent, error) {
	lost, err := t.Lost.Strangers(ctx)
	return lost, t.unreadYet(err)
}

// unreadYet returns err, or ErrPluginsUnread when that is all it says: the installed plugins
// aren't known, and this core started less than PluginsWithin ago.
func (t *TradingFacts) unreadYet(err error) error {
	if err != nil && t.AgentsUnknown(err) && t.Now().Sub(t.Started) < PluginsWithin {
		return ErrPluginsUnread
	}
	return err
}

// unless returns off, which says that trading is off and what a check then can't say, or nil when
// no fief is in one of the states, so that there is nothing to say.
func (t *TradingFacts) unless(ctx context.Context, off error, states ...FiefState) error {
	some, err := t.Fiefs.AnyFiefIn(ctx, states...)
	if err != nil {
		return fmt.Errorf("whether there are such fiefs: %w", err)
	}
	if some {
		return off
	}
	return nil
}

// differences returns what differs in the accounts.
func (t *TradingFacts) differences(ctx context.Context, accounts []ledger.AccountID) ([]BrokerDifference, error) {
	found, err := t.Orders.DifferencesIn(ctx, accounts)
	if err != nil {
		return nil, fmt.Errorf("reading the differences: %w", err)
	}
	return found, nil
}

// late returns those of the accounts, whose last comparison is too old, that the owner is told
// of. It fails with ErrNotCompared when one of them is among the untried, which this core hadn't
// tried to compare: after a time in which none ran, every comparison is old.
func (t *TradingFacts) late(ctx context.Context, old []ComparedAccount, untried []ledger.AccountID) ([]LateComparison, error) {
	known, err := t.Books.Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the ledger's accounts: %w", err)
	}
	used, err := t.Fiefs.AccountsInUse(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs' accounts: %w", err)
	}
	var out []LateComparison
	for _, c := range old {
		missing := !slices.ContainsFunc(known, func(a ledger.Account) bool { return a.ID == c.Account })
		if missing && !slices.ContainsFunc(used, func(u AccountInUse) bool { return u.Account == c.Account && u.Trades }) {
			continue // the connection is to an account the owner doesn't have, and no fief trades there
		}
		if slices.Contains(untried, c.Account) {
			return nil, ErrNotCompared
		}
		out = append(out, LateComparison{Account: c.Account, Last: c.Complete, Missing: missing})
	}
	return out, nil
}

// accounts returns the accounts that agents trade or traded on, or only those that have to be
// compared with the broker now, in order and each once.
func (t *TradingFacts) accounts(ctx context.Context, compared bool) ([]ledger.AccountID, error) {
	used, err := t.Fiefs.AccountsInUse(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs' accounts: %w", err)
	}
	// Never nil: a store tells no accounts from a list it wasn't given.
	out := append(make([]ledger.AccountID, 0, len(t.Connections)+len(used)), t.Connections...)
	for _, u := range used {
		if u.Trades || !compared {
			out = append(out, u.Account)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
