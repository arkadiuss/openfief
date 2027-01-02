package main

import (
	"context"
	"errors"
	"fmt"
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

// fiefAttention is what the attention checks of agent trading are made over. Which items there
// are, and when, is attention's (attentionapp.TradingFacts); its translators are below.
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
	// trading are the trading connections the core is configured with.
	trading tradingConnections
	// stale is how long a completed comparison is good for (GatewayParams.Stale).
	stale time.Duration
	now   func() time.Time
	// started is when this core started.
	started time.Time
}

// records returns attention's reading of the fiefs', the orders' and the wakes' records, so
// that none of the three contexts knows another for it.
func (f fiefAttention) records() *attentionapp.TradingFacts { //nolint:gocritic // made once a process
	out := &attentionapp.TradingFacts{
		Orders: attentionOrders{f.orders}, Fiefs: attentionFiefs{f.fiefs}, Agents: attentionWakes{f.wakes},
		Books: f.books, Connections: f.trading.accounts(), Stale: f.stale, Now: f.now, Started: f.started,
		AgentsUnknown: func(err error) bool { return errors.Is(err, fiefsapp.ErrAgentUnknown) },
	}
	// A nil part of a core with trading off stays nil.
	if f.limits != nil {
		out.Limits = f.limits
	}
	if f.driver != nil {
		out.Intents = f.driver
	}
	if f.gateway != nil {
		out.Comparisons = f.gateway
	}
	if f.activation != nil {
		out.Lost = attentionStrangers{f.activation}
	}
	return out
}

// attentionOrders answers attention's facts of the orders from execution's records.
type attentionOrders struct{ orders executionapp.NeedsOwner }

// DirectTrades returns what traded on the accounts and wasn't sent from here.
func (a attentionOrders) DirectTrades(ctx context.Context) ([]attentionapp.OutsideTrade, error) {
	found, err := a.orders.DirectTrades(ctx)
	return outsideTrades(found), err
}

// OutsideFiefFills returns the orders filled after their fief was over.
func (a attentionOrders) OutsideFiefFills(ctx context.Context) ([]attentionapp.OutsideTrade, error) {
	found, err := a.orders.OutsideFills(ctx)
	return outsideTrades(found), err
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

// SalesWithUnitsUnsold returns the owner's sales that ended with units unsold.
func (a attentionOrders) SalesWithUnitsUnsold(ctx context.Context) ([]attentionapp.UnsoldSale, error) {
	found, err := a.orders.UnsoldSales(ctx)
	out := make([]attentionapp.UnsoldSale, 0, len(found))
	for _, u := range found {
		out = append(out, attentionapp.UnsoldSale{Fief: string(u.Fief), Order: string(u.Intent), Symbol: u.Symbol})
	}
	return out, err //nolint:wrapcheck // as above
}

// UnbookedReports returns what the broker reported that nobody can book.
func (a attentionOrders) UnbookedReports(ctx context.Context) ([]attentionapp.UnbookedReport, error) {
	found, err := a.orders.LostReports(ctx)
	out := make([]attentionapp.UnbookedReport, 0, len(found))
	for i := range found {
		r := &found[i]
		out = append(out, attentionapp.UnbookedReport{Account: r.Account, Name: r.Order, Reports: r.Reports, First: r.First})
	}
	return out, err //nolint:wrapcheck // as above
}

// UnaccountedIn returns the orders whose end nobody can say.
func (a attentionOrders) UnaccountedIn(ctx context.Context, accounts []ledger.AccountID) ([]attentionapp.UnaccountedOrder, error) {
	found, err := a.orders.UnaccountedOrders(ctx, accounts)
	out := make([]attentionapp.UnaccountedOrder, 0, len(found))
	for i := range found {
		o := &found[i]
		out = append(out, attentionapp.UnaccountedOrder{
			Account: o.Account, Order: string(o.Intent), Fief: string(o.Fief), MissingFills: o.Why == executionapp.UnaccountedFills,
		})
	}
	return out, err //nolint:wrapcheck // as above
}

// KeptFills returns the kept fills that hold a fief back.
func (a attentionOrders) KeptFills(ctx context.Context) ([]attentionapp.KeptFill, error) {
	found, err := a.orders.HeldFills(ctx)
	out := make([]attentionapp.KeptFill, 0, len(found))
	for i := range found {
		h := &found[i]
		out = append(out, attentionapp.KeptFill{Account: h.Account, Fill: string(h.Fill), Damaged: h.Damaged})
	}
	return out, err //nolint:wrapcheck // as above
}

// OpenOrders returns how many orders of each account may be open at its broker.
func (a attentionOrders) OpenOrders(ctx context.Context) ([]attentionapp.UnwatchedOrders, error) {
	open, err := a.orders.OpenOrdersByAccount(ctx)
	out := make([]attentionapp.UnwatchedOrders, 0, len(open))
	for _, o := range open {
		out = append(out, attentionapp.UnwatchedOrders{Account: o.Account, Orders: o.Orders})
	}
	return out, err //nolint:wrapcheck // as above
}

// Compared returns how the comparisons of the accounts go.
func (a attentionOrders) Compared(ctx context.Context, accounts []ledger.AccountID) ([]attentionapp.ComparedAccount, error) {
	found, err := a.orders.LastCompared(ctx, accounts)
	out := make([]attentionapp.ComparedAccount, 0, len(found))
	for i := range found {
		out = append(out, attentionapp.ComparedAccount{Account: found[i].Account, Complete: found[i].Complete})
	}
	return out, err //nolint:wrapcheck // as above
}

// DifferencesIn returns what differs in the accounts.
func (a attentionOrders) DifferencesIn(ctx context.Context, accounts []ledger.AccountID) ([]attentionapp.BrokerDifference, error) {
	found, err := a.orders.StandingDifferences(ctx, accounts)
	out := make([]attentionapp.BrokerDifference, 0, len(found))
	for i := range found {
		d := &found[i]
		out = append(out, attentionapp.BrokerDifference{
			Account: d.Account, Kind: string(d.Kind), Order: string(d.Ref), ISIN: d.ISIN, Symbol: d.Symbol, Currency: d.Currency,
		})
	}
	return out, err //nolint:wrapcheck // as above
}

// attentionFiefs answers attention's facts of the fiefs from their records.
type attentionFiefs struct{ fiefs fiefRecords }

// FeesPastReserved returns the fiefs' orders whose fees passed their reservations.
func (a attentionFiefs) FeesPastReserved(ctx context.Context) ([]attentionapp.FeesPastReserved, error) {
	found, err := a.fiefs.FeesPastReserved(ctx)
	return oddFees(found), err
}

// FeesPastRule returns the fiefs' orders with a fee that the owner's rule doesn't explain.
func (a attentionFiefs) FeesPastRule(ctx context.Context) ([]attentionapp.FeesPastReserved, error) {
	found, err := a.fiefs.FeesPastRule(ctx)
	return oddFees(found), err
}

// oddFees returns the orders as the attention context has them. A reservation has its intent's ID.
func oddFees(found []fiefsapp.FeesPastReserved) []attentionapp.FeesPastReserved {
	out := make([]attentionapp.FeesPastReserved, 0, len(found))
	for i := range found {
		o := &found[i]
		out = append(out, attentionapp.FeesPastReserved{
			Account: o.Account, Fief: string(o.Fief), Order: string(o.Reservation), Sold: o.Sold, Symbol: o.Symbol,
		})
	}
	return out
}

// SuspendedFiefs returns the suspended fiefs the owner has something to do for
// (fiefsapp.SuspendedForOwner).
func (a attentionFiefs) SuspendedFiefs(ctx context.Context) ([]attentionapp.SuspendedFief, error) {
	found, err := fiefsapp.SuspendedForOwner(ctx, a.fiefs)
	out := make([]attentionapp.SuspendedFief, 0, len(found))
	for i := range found {
		s := &found[i]
		out = append(out, attentionapp.SuspendedFief{Account: s.Account, Fief: string(s.Fief), Why: string(s.Why), Reapproved: s.Reapproved})
	}
	return out, err //nolint:wrapcheck // it says what it read
}

// StandingKills returns one kill for each scope that has any (fiefsapp.KillPerScope).
func (a attentionFiefs) StandingKills(ctx context.Context) ([]attentionapp.StandingKill, error) {
	kills, err := a.fiefs.StandingKills(ctx)
	out := make([]attentionapp.StandingKill, 0, len(kills))
	for _, k := range fiefsapp.KillPerScope(kills) {
		out = append(out, attentionapp.StandingKill{Agent: string(k.Scope.Agent), Sleeve: string(k.Scope.Sleeve), Since: k.At, Finished: k.Finished})
	}
	return out, err //nolint:wrapcheck // attention says what it read
}

// UnvaluedBefore returns the fiefs with a flow from before the time that has no value.
func (a attentionFiefs) UnvaluedBefore(ctx context.Context, before time.Time) ([]attentionapp.UnvaluedFief, error) {
	found, err := a.fiefs.UnvaluedFiefs(ctx, before)
	out := make([]attentionapp.UnvaluedFief, 0, len(found))
	for i := range found {
		u := &found[i]
		out = append(out, attentionapp.UnvaluedFief{Account: u.Account, Fief: string(u.Fief), Since: u.Since})
	}
	return out, err //nolint:wrapcheck // as above
}

// NotStarted returns the fiefs approved before the time that never became active.
func (a attentionFiefs) NotStarted(ctx context.Context, before time.Time) ([]attentionapp.UnstartedFief, error) {
	found, err := a.fiefs.NotStarted(ctx, before)
	out := make([]attentionapp.UnstartedFief, 0, len(found))
	for i := range found {
		n := &found[i]
		out = append(out, attentionapp.UnstartedFief{Account: n.Account, Fief: string(n.Fief), Until: n.Until(), Closed: n.Lapsed})
	}
	return out, err //nolint:wrapcheck // as above
}

// AccountsInUse returns the accounts that fiefs name.
func (a attentionFiefs) AccountsInUse(ctx context.Context) ([]attentionapp.AccountInUse, error) {
	used, err := a.fiefs.AccountsInUse(ctx)
	out := make([]attentionapp.AccountInUse, 0, len(used))
	for _, u := range used {
		out = append(out, attentionapp.AccountInUse{Account: u.Account, Trades: u.Trades})
	}
	return out, err //nolint:wrapcheck // as above
}

// AnyFiefIn reports whether a fief is in one of the states.
func (a attentionFiefs) AnyFiefIn(ctx context.Context, states ...attentionapp.FiefState) (bool, error) {
	of := make([]fiefs.State, 0, len(states))
	for _, s := range states {
		of = append(of, fiefs.State(s))
	}
	return a.fiefs.AnyIn(ctx, of...) //nolint:wrapcheck // as above
}

// FiefAccount returns the fief's account.
func (a attentionFiefs) FiefAccount(ctx context.Context, fief string) (ledger.AccountID, error) {
	account, _, err := a.fiefs.Account(ctx, fiefs.ID(fief))
	return account, err //nolint:wrapcheck // as above
}

// attentionWakes answers attention's facts of the agents' wakes from orchestration.
type attentionWakes struct{ wakes wakeTroubles }

// UnwokenAgents returns the agents whose planned wake is long overdue.
func (a attentionWakes) UnwokenAgents(ctx context.Context) ([]attentionapp.UnwokenAgent, error) {
	found, err := a.wakes.Unwoken(ctx)
	out := make([]attentionapp.UnwokenAgent, 0, len(found))
	for _, u := range found {
		out = append(out, attentionapp.UnwokenAgent{Fief: string(u.Fief), Planned: u.Planned, Since: u.Since, Unreached: u.Unreached, Unreadable: u.Unreadable})
	}
	return out, err //nolint:wrapcheck // attention says what it read
}

// UnstoppedAgents returns the agents told to stop longer ago than a stop may take.
func (a attentionWakes) UnstoppedAgents(ctx context.Context) ([]attentionapp.UnstoppedAgent, error) {
	found, err := a.wakes.Unstopped(ctx)
	out := make([]attentionapp.UnstoppedAgent, 0, len(found))
	for i := range found {
		u := &found[i]
		out = append(out, attentionapp.UnstoppedAgent{Fief: string(u.Fief), Agent: string(u.Agent), Since: u.Since, Why: u.Why()})
	}
	return out, err //nolint:wrapcheck // as above
}

// FailingAgents returns the agents that keep failing.
func (a attentionWakes) FailingAgents(ctx context.Context) ([]attentionapp.FailingAgent, error) {
	found, err := a.wakes.Failing(ctx)
	out := make([]attentionapp.FailingAgent, 0, len(found))
	for _, f := range found {
		out = append(out, attentionapp.FailingAgent{Fief: string(f.Fief), Since: f.Since})
	}
	return out, err //nolint:wrapcheck // as above
}

// AllEventsSetAside returns the events set aside of every fief.
func (a attentionWakes) AllEventsSetAside(ctx context.Context) ([]attentionapp.EventsSetAside, error) {
	found, err := a.wakes.SetAside(ctx)
	out := make([]attentionapp.EventsSetAside, 0, len(found))
	for _, s := range found {
		out = append(out, attentionapp.EventsSetAside{Fief: string(s.Fief), Events: s.Events, Latest: s.Latest})
	}
	return out, err //nolint:wrapcheck // as above
}

// attentionStrangers answers which fiefs have lost their agent from the fiefs' activation.
type attentionStrangers struct{ activation *fiefActivation }

// Strangers returns the fiefs whose agent isn't theirs.
func (a attentionStrangers) Strangers(ctx context.Context) ([]attentionapp.LostAgent, error) {
	return a.activation.strangers(ctx)
}

// drawdownWatch answers the checks of the drawdown limits from execution's watch of them.
type drawdownWatch struct{ *executionjobs.DrawdownWatch }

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
		return attentionapp.ErrLimitsNotSeen
	default:
		return fmt.Errorf("%w: %s", attentionapp.ErrLimitsNotSeen, not.Fief)
	}
}

// intentDriver answers the check of the stuck intents from execution's driver of the waiting ones.
type intentDriver struct{ *executionjobs.IntentDriver }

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
		return attentionapp.ErrIntentsNotSeen
	default:
		return fmt.Errorf("%w: %s", attentionapp.ErrIntentsNotSeen, not.Fief)
	}
}
