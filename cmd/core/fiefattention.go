package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionjobs "github.com/arkadiuss/openfief/internal/execution/jobs"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// fiefRecords is what the attention checks read of the fiefs.
type fiefRecords interface {
	fiefsapp.NeedsOwner

	StandingKills(ctx context.Context) ([]fiefsapp.StandingKill, error)
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// wakeTroubles is what the attention checks read of the agents' wakes: *orchestrationapp.Wakes.
type wakeTroubles interface {
	Unstopped(ctx context.Context) ([]orchestrationapp.Unstopped, error)
	SetAside(ctx context.Context) ([]orchestrationapp.SetAside, error)
	Failing(ctx context.Context) ([]orchestrationapp.Failing, error)
	Unwoken(ctx context.Context) ([]orchestrationapp.Unwoken, error)
}

// errNotCompared reports an account this core hasn't tried to compare with its broker yet.
var errNotCompared = fmt.Errorf("%w: the accounts weren't compared with their brokers yet", attentionapp.ErrUndecided)

// drawdownWatch answers the checks of the drawdown limits from execution's watch of them.
type drawdownWatch struct{ *executionjobs.DrawdownWatch }

// errNotWatched reports a watch that hasn't been round yet, or isn't there, so that nothing is taken for well.
var errNotWatched = fmt.Errorf("%w: the fiefs' drawdown limits weren't looked at yet", attentionapp.ErrUndecided)

// UnwatchedFiefs returns the fiefs that the watch saw unwatched.
func (w *drawdownWatch) UnwatchedFiefs() ([]attentionapp.UnwatchedFief, error) {
	found, err := w.Unwatched()
	if err != nil {
		return nil, notWatched(err)
	}
	out := make([]attentionapp.UnwatchedFief, 0, len(found))
	for _, u := range found {
		out = append(out, attentionapp.UnwatchedFief{Account: u.Account, Fief: string(u.Fief), Why: string(u.Why), Symbol: u.Symbol})
	}
	return out, nil
}

// UnjudgedDays returns the days that the watch saw unjudged.
func (w *drawdownWatch) UnjudgedDays() ([]attentionapp.UnjudgedDays, error) {
	found, err := w.Unjudged()
	if err != nil {
		return nil, notWatched(err)
	}
	out := make([]attentionapp.UnjudgedDays, 0, len(found))
	for _, u := range found {
		out = append(out, attentionapp.UnjudgedDays{Account: u.Account, Fief: string(u.Fief), From: u.From, Why: string(u.Why), Symbol: u.Symbol})
	}
	return out, nil
}

// notWatched returns what a watch can't say as the attention checks have it.
func notWatched(err error) error {
	not, ok := errors.AsType[*executionapp.NotWatchedError](err)
	switch {
	case !ok:
		return err
	case not.Fief == "":
		return errNotWatched
	default:
		return fmt.Errorf("%w: %s", errNotWatched, not.Fief)
	}
}

// intentDriver answers the check of the stuck intents from execution's driver of the waiting ones.
type intentDriver struct{ *executionjobs.IntentDriver }

// errNotDriven reports intents that weren't looked at for long enough to say what is stuck.
var errNotDriven = fmt.Errorf("%w: the waiting intents weren't looked at for long enough yet", attentionapp.ErrUndecided)

// StuckIntents returns the fiefs that the driver saw stuck for long.
func (d *intentDriver) StuckIntents() ([]attentionapp.StuckIntents, error) {
	found, err := d.StuckLong()
	if err != nil {
		return nil, notDriven(err)
	}
	out := make([]attentionapp.StuckIntents, 0, len(found))
	for _, s := range found {
		out = append(out, attentionapp.StuckIntents{Account: s.Account, Fief: string(s.Fief), Intents: s.Intents})
	}
	return out, nil
}

// notDriven returns what a driver can't say as the attention checks have it.
func notDriven(err error) error {
	not, ok := errors.AsType[*executionapp.NotDrivenError](err)
	switch {
	case !ok:
		return err
	case not.Fief == "":
		return errNotDriven
	default:
		return fmt.Errorf("%w: %s", errNotDriven, not.Fief)
	}
}

// fiefAttention has the attention checks of agent trading read the fiefs' and the
// orders' records (attentionapp.Trading), so that none of the three contexts knows
// another for it.
type fiefAttention struct {
	fiefs  fiefRecords
	orders executionapp.NeedsOwner
	wakes  wakeTroubles
	// limits has what the checks of the drawdown limits found; nil while trading is off.
	limits *drawdownWatch
	// driver knows the intents that nothing can end; nil while trading is off.
	driver *intentDriver
	// gateway knows which accounts this core has tried to compare; nil while trading is off.
	gateway *executionapp.Gateway
	books   accountLister
	// activation knows the fiefs whose agent isn't theirs; nil while trading is off.
	activation *fiefActivation
	// trading are the trading connections the core is configured with, up or not: an item
	// about an account stays while its broker is away.
	trading tradingConnections
	// stale is how long a completed comparison is good for (GatewayParams.Stale).
	stale time.Duration
	now   func() time.Time
	// started is when this core started.
	started time.Time
}

var _ attentionapp.Trading = (*fiefAttention)(nil)

// DirectTrades returns what traded, or is open, on the accounts and wasn't sent from here.
func (f *fiefAttention) DirectTrades(ctx context.Context) ([]attentionapp.OutsideTrade, error) {
	found, err := f.orders.DirectTrades(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the direct trades: %w", err)
	}
	return outsideTrades(found), nil
}

// OutsideFiefFills returns the orders filled after their fief was over.
func (f *fiefAttention) OutsideFiefFills(ctx context.Context) ([]attentionapp.OutsideTrade, error) {
	found, err := f.orders.OutsideFills(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the fills of fiefs that are over: %w", err)
	}
	return outsideTrades(found), nil
}

// FeesPastReserved returns the fiefs' orders whose fees passed their reservations.
func (f *fiefAttention) FeesPastReserved(ctx context.Context) ([]attentionapp.FeesPastReserved, error) {
	return f.oddFees(ctx, f.fiefs.FeesPastReserved)
}

// FeesPastRule returns the fiefs' orders with a fee that the owner's rule doesn't explain.
func (f *fiefAttention) FeesPastRule(ctx context.Context) ([]attentionapp.FeesPastReserved, error) {
	return f.oddFees(ctx, f.fiefs.FeesPastRule)
}

// UnsoldSales returns the owner's sales that ended with units unsold.
func (f *fiefAttention) UnsoldSales(ctx context.Context) ([]attentionapp.UnsoldSale, error) {
	found, err := f.orders.UnsoldSales(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the sales with units unsold: %w", err)
	}
	out := make([]attentionapp.UnsoldSale, 0, len(found))
	for _, u := range found {
		account, _, err := f.fiefs.Account(ctx, u.Fief)
		if err != nil {
			return nil, fmt.Errorf("reading a fief's account: %w", err)
		}
		out = append(out, attentionapp.UnsoldSale{Account: account, Fief: string(u.Fief), Order: string(u.Intent), Symbol: u.Symbol})
	}
	return out, nil
}

// outsideTrades returns the trades as the attention context has them.
func outsideTrades(found []executionapp.Trade) []attentionapp.OutsideTrade {
	out := make([]attentionapp.OutsideTrade, 0, len(found))
	for i := range found {
		t := &found[i]
		out = append(out, attentionapp.OutsideTrade{
			Account: t.Account, Order: t.Order, Sold: t.Side == execution.SideSell, Symbol: t.Symbol, Fills: t.Fills, First: t.First,
		})
	}
	return out
}

// UnbookedReports returns what the broker reported that nobody can book.
func (f *fiefAttention) UnbookedReports(ctx context.Context) ([]attentionapp.UnbookedReport, error) {
	found, err := f.orders.LostReports(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the reports that can't be booked: %w", err)
	}
	out := make([]attentionapp.UnbookedReport, 0, len(found))
	for i := range found {
		r := &found[i]
		out = append(out, attentionapp.UnbookedReport{Account: r.Account, Name: r.Order, Reports: r.Reports, First: r.First})
	}
	return out, nil
}

// SuspendedFiefs returns the suspended fiefs. One that a kill suspended is left out while
// a kill over it stands: until the owner clears that, there is nothing to do for the fief.
func (f *fiefAttention) SuspendedFiefs(ctx context.Context) ([]attentionapp.SuspendedFief, error) {
	// The fiefs first, so that the kill that suspended one is among those read after it.
	found, err := f.fiefs.SuspendedFiefs(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the suspended fiefs: %w", err)
	}
	kills, err := f.fiefs.StandingKills(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	out := make([]attentionapp.SuspendedFief, 0, len(found))
	for i := range found {
		s := &found[i]
		killed := slices.ContainsFunc(kills, func(k fiefsapp.StandingKill) bool { return k.Scope.Reaches(&s.Owned) })
		if s.Why == fiefs.SuspensionKill && killed {
			continue
		}
		out = append(out, attentionapp.SuspendedFief{Account: s.Account, Fief: string(s.Fief), Why: string(s.Why), Reapproved: s.Reapproved})
	}
	return out, nil
}

// UnaccountedOrders returns the orders whose end nobody can say.
func (f *fiefAttention) UnaccountedOrders(ctx context.Context) ([]attentionapp.UnaccountedOrder, error) {
	accounts, err := f.accounts(ctx, false)
	if err != nil {
		return nil, err
	}
	found, err := f.orders.UnaccountedOrders(ctx, accounts)
	if err != nil {
		return nil, fmt.Errorf("reading the orders nobody can account for: %w", err)
	}
	out := make([]attentionapp.UnaccountedOrder, 0, len(found))
	for i := range found {
		o := &found[i]
		out = append(out, attentionapp.UnaccountedOrder{
			Account: o.Account, Order: string(o.Intent), Fief: string(o.Fief), MissingFills: o.Why == executionapp.UnaccountedFills,
		})
	}
	return out, nil
}

// KeptFills returns the kept fills that hold a fief back.
func (f *fiefAttention) KeptFills(ctx context.Context) ([]attentionapp.KeptFill, error) {
	found, err := f.orders.HeldFills(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the kept fills: %w", err)
	}
	out := make([]attentionapp.KeptFill, 0, len(found))
	for i := range found {
		h := &found[i]
		out = append(out, attentionapp.KeptFill{Account: h.Account, Fill: string(h.Fill), Damaged: h.Damaged})
	}
	return out, nil
}

// LateComparisons returns the accounts that need comparing and weren't for longer than a
// comparison is good for: those with a trading connection, up or not, which are kept for agents, and
// those of a fief that sends orders to the broker, though its connection is gone.
func (f *fiefAttention) LateComparisons(ctx context.Context) ([]attentionapp.LateComparison, error) {
	compared, err := f.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	// Asked before the comparisons are read: one made in between isn't in what was read.
	untried := slices.DeleteFunc(slices.Clone(compared), func(a ledger.AccountID) bool {
		return f.gateway == nil || !f.trading.has(a) || f.gateway.Tried(a)
	})
	found, err := f.orders.LastCompared(ctx, compared)
	if err != nil {
		return nil, fmt.Errorf("reading the comparisons: %w", err)
	}
	found = slices.DeleteFunc(found, func(c executionapp.Compared) bool { return !c.Complete.IsZero() && f.now().Sub(c.Complete) <= f.stale })
	if len(found) == 0 {
		return nil, nil
	}
	return f.late(ctx, found, untried)
}

// UnwatchedOrders returns the accounts with orders that may be open at a broker the core isn't
// configured with a connection to.
func (f *fiefAttention) UnwatchedOrders(ctx context.Context) ([]attentionapp.UnwatchedOrders, error) {
	open, err := f.orders.OpenOrdersByAccount(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the open orders: %w", err)
	}
	var out []attentionapp.UnwatchedOrders
	for _, o := range open {
		if !slices.Contains(f.trading.accounts(), o.Account) {
			out = append(out, attentionapp.UnwatchedOrders{Account: o.Account, Orders: o.Orders})
		}
	}
	return out, nil
}

// BrokerDifferences returns what differs from the broker's figures in the accounts that are
// compared with them.
func (f *fiefAttention) BrokerDifferences(ctx context.Context) ([]attentionapp.BrokerDifference, error) {
	compared, err := f.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	return f.differences(ctx, compared)
}

// LeftDifferences returns what differed when the accounts were last compared that aren't any more.
func (f *fiefAttention) LeftDifferences(ctx context.Context) ([]attentionapp.BrokerDifference, error) {
	compared, err := f.accounts(ctx, true)
	if err != nil {
		return nil, err
	}
	all, err := f.accounts(ctx, false)
	if err != nil {
		return nil, err
	}
	return f.differences(ctx, slices.DeleteFunc(all, func(a ledger.AccountID) bool { return slices.Contains(compared, a) }))
}

// StandingKills returns one kill for each scope that has any, however often the owner
// asked for it: since the first, and finished once all of them are.
func (f *fiefAttention) StandingKills(ctx context.Context) ([]attentionapp.StandingKill, error) {
	kills, err := f.fiefs.StandingKills(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	var (
		out []attentionapp.StandingKill
		at  = map[fiefsapp.Scope]int{}
	)
	for i := range kills {
		k := &kills[i]
		if n, again := at[k.Scope]; again {
			out[n].Finished = out[n].Finished && k.Finished
			continue
		}
		at[k.Scope] = len(out)
		out = append(out, attentionapp.StandingKill{Agent: string(k.Scope.Agent), Sleeve: string(k.Scope.Sleeve), Since: k.At, Finished: k.Finished})
	}
	return out, nil
}

// unvaluedAfter is how long a flow may be without a value before the owner is told: valuing it
// takes a moment.
const unvaluedAfter = 15 * time.Minute

// UnvaluedFiefs returns the fiefs whose value around a flow isn't known for longer than that
// takes.
func (f *fiefAttention) UnvaluedFiefs(ctx context.Context) ([]attentionapp.UnvaluedFief, error) {
	found, err := f.fiefs.UnvaluedFiefs(ctx, f.now().Add(-unvaluedAfter))
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs with no value: %w", err)
	}
	out := make([]attentionapp.UnvaluedFief, 0, len(found))
	for i := range found {
		u := &found[i]
		out = append(out, attentionapp.UnvaluedFief{Account: u.Account, Fief: string(u.Fief), Since: u.Since})
	}
	return out, nil
}

// UnwatchedFiefs returns the fiefs whose drawdown limit can't be checked. It fails with
// errNotWatched while trading is off and a fief is active: nothing checks its limit then either.
func (f *fiefAttention) UnwatchedFiefs(ctx context.Context) ([]attentionapp.UnwatchedFief, error) {
	if f.limits == nil {
		return nil, f.unless(ctx, errNotWatched, fiefs.StateActive)
	}
	return f.limits.UnwatchedFiefs()
}

// UnjudgedDays returns the days on which the fiefs had no value. It fails with errNotWatched
// while trading is off and a fief isn't over: nothing looks at them then, and the days stay
// without a value.
func (f *fiefAttention) UnjudgedDays(ctx context.Context) ([]attentionapp.UnjudgedDays, error) {
	if f.limits == nil {
		return nil, f.unless(ctx, errNotWatched, fiefs.StateActive, fiefs.StateSuspended)
	}
	return f.limits.UnjudgedDays()
}

// StuckIntents returns the fiefs whose agents' intents nothing can route or end. It fails with
// errNotDriven while trading is off, since they wait on.
func (f *fiefAttention) StuckIntents(context.Context) ([]attentionapp.StuckIntents, error) {
	if f.driver == nil {
		return nil, errNotDriven
	}
	return f.driver.StuckIntents()
}

// errAgentsUnread reports that nothing looks at which agents are installed.
var errAgentsUnread = fmt.Errorf("%w: trading is off, so no fief's agent is looked for", attentionapp.ErrUndecided)

// pluginsWithin is how long after its start a core may take to read the installed plugins
// before that is a failure.
const pluginsWithin = 5 * time.Minute

// errPluginsUnread reports a core that has just started and hasn't read the installed plugins.
var errPluginsUnread = fmt.Errorf("%w: the installed plugins weren't read yet", attentionapp.ErrUndecided)

// LostAgents returns the fiefs whose agent isn't the one they are leased to. It fails with
// errAgentsUnread while trading is off and a fief is approved or active, and with
// errPluginsUnread while a core that has just started doesn't know the installed plugins.
func (f *fiefAttention) LostAgents(ctx context.Context) ([]attentionapp.LostAgent, error) {
	if f.activation == nil {
		return nil, f.unless(ctx, errAgentsUnread, fiefs.StateApproved, fiefs.StateActive)
	}
	return f.strangers(ctx)
}

// idleAfter is how long an approved fief may not be active before the owner is told: making it
// active takes seconds.
const idleAfter = 15 * time.Minute

// IdleFiefs returns the approved fiefs that aren't active for longer than that takes, and those
// closed for it. One whose agent is lost has an item that says so, so it fails with errPluginsUnread
// while a core that has just started can't tell whose is. Later none is left out for that.
func (f *fiefAttention) IdleFiefs(ctx context.Context) ([]attentionapp.IdleFief, error) {
	found, err := f.fiefs.NotStarted(ctx, f.now().Add(-idleAfter))
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs that didn't start: %w", err)
	}
	var lost []attentionapp.LostAgent
	if len(found) > 0 && f.activation != nil {
		if lost, err = f.strangers(ctx); errors.Is(err, errPluginsUnread) {
			return nil, err
		}
	}
	overdue := f.now().Add(-idleAfter)
	out := make([]attentionapp.IdleFief, 0, len(found))
	for i := range found {
		n := &found[i]
		if slices.ContainsFunc(lost, func(l attentionapp.LostAgent) bool { return l.Fief == string(n.Fief) }) {
			continue
		}
		out = append(out, attentionapp.IdleFief{Account: n.Account, Fief: string(n.Fief), Until: n.Until(), Closed: n.Lapsed, Kept: !n.Lapsed && n.Until().Before(overdue)})
	}
	return out, nil
}

// UnwokenAgents returns the agents whose planned wake is long overdue.
func (f *fiefAttention) UnwokenAgents(ctx context.Context) ([]attentionapp.UnwokenAgent, error) {
	found, err := f.wakes.Unwoken(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agents that weren't woken: %w", f.unreadYet(err))
	}
	out := make([]attentionapp.UnwokenAgent, 0, len(found))
	for _, u := range found {
		out = append(out, attentionapp.UnwokenAgent{Fief: string(u.Fief), Planned: u.Planned, Since: u.Since, Unreached: u.Unreached, Unreadable: u.Unreadable})
	}
	return out, nil
}

// UnstoppedAgents returns the agents told to stop longer ago than a stop may take.
func (f *fiefAttention) UnstoppedAgents(ctx context.Context) ([]attentionapp.UnstoppedAgent, error) {
	found, err := f.wakes.Unstopped(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agents that weren't stopped: %w", err)
	}
	out := make([]attentionapp.UnstoppedAgent, 0, len(found))
	for i := range found {
		u := &found[i]
		why := string(u.For.Block)
		if why == "" {
			why = string(u.For.Failure)
		}
		out = append(out, attentionapp.UnstoppedAgent{Fief: string(u.Fief), Agent: string(u.Agent), Since: u.Since, Why: why})
	}
	return out, nil
}

// FailingAgents returns the agents that keep failing.
func (f *fiefAttention) FailingAgents(ctx context.Context) ([]attentionapp.FailingAgent, error) {
	found, err := f.wakes.Failing(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agents that keep failing: %w", err)
	}
	out := make([]attentionapp.FailingAgent, 0, len(found))
	for _, a := range found {
		out = append(out, attentionapp.FailingAgent{Fief: string(a.Fief), Since: a.Since})
	}
	return out, nil
}

// EventsSetAside returns the fiefs whose agent isn't told of everything any more, but for
// those whose agent still fails: that has an item already, and this one follows it.
func (f *fiefAttention) EventsSetAside(ctx context.Context) ([]attentionapp.EventsSetAside, error) {
	found, err := f.wakes.SetAside(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the events that were set aside: %w", err)
	}
	failing, err := f.wakes.Failing(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agents that keep failing: %w", err)
	}
	out := make([]attentionapp.EventsSetAside, 0, len(found))
	for _, a := range found {
		if slices.ContainsFunc(failing, func(f orchestrationapp.Failing) bool { return f.Fief == a.Fief }) {
			continue
		}
		out = append(out, attentionapp.EventsSetAside{Fief: string(a.Fief), Events: a.Events, Latest: a.Latest})
	}
	return out, nil
}

// oddFees returns the orders that read finds as the attention context has them. A reservation has
// its intent's ID.
func (f *fiefAttention) oddFees(ctx context.Context, read func(context.Context) ([]fiefsapp.FeesPastReserved, error)) ([]attentionapp.FeesPastReserved, error) {
	found, err := read(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the orders with fees nobody expected: %w", err)
	}
	out := make([]attentionapp.FeesPastReserved, 0, len(found))
	for i := range found {
		o := &found[i]
		out = append(out, attentionapp.FeesPastReserved{
			Account: o.Account, Fief: string(o.Fief), Order: string(o.Reservation), Sold: o.Sold, Symbol: o.Symbol,
		})
	}
	return out, nil
}

// strangers returns the fiefs whose agent isn't theirs. It fails with errPluginsUnread while the
// installed plugins aren't known and this core started less than pluginsWithin ago.
func (f *fiefAttention) strangers(ctx context.Context) ([]attentionapp.LostAgent, error) {
	lost, err := f.activation.strangers(ctx)
	return lost, f.unreadYet(err)
}

// unreadYet returns err, or errPluginsUnread when that is all it says: the installed plugins
// aren't known, and this core started less than pluginsWithin ago.
func (f *fiefAttention) unreadYet(err error) error {
	if errors.Is(err, fiefsapp.ErrAgentUnknown) && f.now().Sub(f.started) < pluginsWithin {
		return errPluginsUnread
	}
	return err
}

// unless returns off, which says that trading is off and what a check then can't say, or nil when
// no fief is in one of the states, so that there is nothing to say.
func (f *fiefAttention) unless(ctx context.Context, off error, states ...fiefs.State) error {
	some, err := f.fiefs.AnyIn(ctx, states...)
	if err != nil {
		return fmt.Errorf("whether there are such fiefs: %w", err)
	}
	if some {
		return off
	}
	return nil
}

// differences returns what differs in the accounts.
func (f *fiefAttention) differences(ctx context.Context, accounts []ledger.AccountID) ([]attentionapp.BrokerDifference, error) {
	found, err := f.orders.StandingDifferences(ctx, accounts)
	if err != nil {
		return nil, fmt.Errorf("reading the differences: %w", err)
	}
	out := make([]attentionapp.BrokerDifference, 0, len(found))
	for i := range found {
		d := &found[i]
		out = append(out, attentionapp.BrokerDifference{
			Account: d.Account, Kind: string(d.Kind), Order: string(d.Ref), ISIN: d.ISIN, Symbol: d.Symbol, Currency: d.Currency,
		})
	}
	return out, nil
}

// late returns those of the accounts, whose last comparison is too old, that the owner is told
// of. It fails with errNotCompared when one of them is among the untried, which this core hadn't
// tried to compare: after a time in which none ran, every comparison is old.
func (f *fiefAttention) late(ctx context.Context, old []executionapp.Compared, untried []ledger.AccountID) ([]attentionapp.LateComparison, error) {
	known, err := f.books.Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the ledger's accounts: %w", err)
	}
	used, err := f.fiefs.AccountsInUse(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs' accounts: %w", err)
	}
	var out []attentionapp.LateComparison
	for i := range old {
		c := &old[i]
		missing := !slices.ContainsFunc(known, func(a ledger.Account) bool { return a.ID == c.Account })
		if missing && !slices.ContainsFunc(used, func(u fiefsapp.AccountInUse) bool { return u.Account == c.Account && u.Trades }) {
			continue // the connection is to an account the owner doesn't have, and no fief trades there
		}
		if slices.Contains(untried, c.Account) {
			return nil, errNotCompared
		}
		out = append(out, attentionapp.LateComparison{Account: c.Account, Last: c.Complete, Missing: missing})
	}
	return out, nil
}

// accounts returns the accounts that agents trade or traded on, or only those that have to be
// compared with the broker now.
func (f *fiefAttention) accounts(ctx context.Context, compared bool) ([]ledger.AccountID, error) {
	used, err := f.fiefs.AccountsInUse(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the fiefs' accounts: %w", err)
	}
	out := f.trading.accounts()
	for _, u := range used {
		if u.Trades || !compared {
			out = append(out, u.Account)
		}
	}
	return distinct(out), nil
}

// distinct returns the accounts in order, each once.
func distinct(accounts []ledger.AccountID) []ledger.AccountID {
	slices.Sort(accounts)
	return slices.Compact(accounts)
}
