package app_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// fakeTrading is what agent trading needs the owner for, as a test sets it.
type fakeTrading struct {
	direct, outside []app.OutsideTrade
	reports         []app.UnbookedReport
	fees            []app.FeesPastReserved
	pastRule        []app.FeesPastReserved
	unsold          []app.UnsoldSale
	suspended       []app.SuspendedFief
	orders          []app.UnaccountedOrder
	kept            []app.KeptFill
	late            []app.LateComparison
	unwatched       []app.UnwatchedOrders
	stuck           []app.StuckIntents
	unchecked       []app.UnwatchedFief
	unjudged        []app.UnjudgedDays
	differences     []app.BrokerDifference
	left            []app.BrokerDifference
	kills           []app.StandingKill
	unstopped       []app.UnstoppedAgent
	aside           []app.EventsSetAside
	failing         []app.FailingAgent
	unwoken         []app.UnwokenAgent
	unvalued        []app.UnvaluedFief
	lost            []app.LostAgent
	idle            []app.IdleFief
	err             error
}

func (f *fakeTrading) UnwokenAgents(context.Context) ([]app.UnwokenAgent, error) {
	return f.unwoken, f.err
}

func (f *fakeTrading) LostAgents(context.Context) ([]app.LostAgent, error) { return f.lost, f.err }

func (f *fakeTrading) IdleFiefs(context.Context) ([]app.IdleFief, error) { return f.idle, f.err }

func (f *fakeTrading) UnvaluedFiefs(context.Context) ([]app.UnvaluedFief, error) {
	return f.unvalued, f.err
}

func (f *fakeTrading) DirectTrades(context.Context) ([]app.OutsideTrade, error) {
	return f.direct, f.err
}

func (f *fakeTrading) OutsideFiefFills(context.Context) ([]app.OutsideTrade, error) {
	return f.outside, f.err
}

func (f *fakeTrading) FeesPastReserved(context.Context) ([]app.FeesPastReserved, error) {
	return f.fees, f.err
}

func (f *fakeTrading) FeesPastRule(context.Context) ([]app.FeesPastReserved, error) {
	return f.pastRule, f.err
}

func (f *fakeTrading) UnsoldSales(context.Context) ([]app.UnsoldSale, error) {
	return f.unsold, f.err
}

func (f *fakeTrading) UnbookedReports(context.Context) ([]app.UnbookedReport, error) {
	return f.reports, f.err
}

func (f *fakeTrading) SuspendedFiefs(context.Context) ([]app.SuspendedFief, error) {
	return f.suspended, f.err
}

func (f *fakeTrading) UnaccountedOrders(context.Context) ([]app.UnaccountedOrder, error) {
	return f.orders, f.err
}

func (f *fakeTrading) KeptFills(context.Context) ([]app.KeptFill, error) { return f.kept, f.err }

func (f *fakeTrading) LateComparisons(context.Context) ([]app.LateComparison, error) {
	return f.late, f.err
}

func (f *fakeTrading) UnwatchedOrders(context.Context) ([]app.UnwatchedOrders, error) {
	return f.unwatched, f.err
}

func (f *fakeTrading) StuckIntents(context.Context) ([]app.StuckIntents, error) {
	return f.stuck, f.err
}

func (f *fakeTrading) UnwatchedFiefs(context.Context) ([]app.UnwatchedFief, error) {
	return f.unchecked, f.err
}

func (f *fakeTrading) UnjudgedDays(context.Context) ([]app.UnjudgedDays, error) {
	return f.unjudged, f.err
}

func (f *fakeTrading) BrokerDifferences(context.Context) ([]app.BrokerDifference, error) {
	return f.differences, f.err
}

func (f *fakeTrading) LeftDifferences(context.Context) ([]app.BrokerDifference, error) {
	return f.left, f.err
}

func (f *fakeTrading) StandingKills(context.Context) ([]app.StandingKill, error) {
	return f.kills, f.err
}

func (f *fakeTrading) UnstoppedAgents(context.Context) ([]app.UnstoppedAgent, error) {
	return f.unstopped, f.err
}

func (f *fakeTrading) EventsSetAside(context.Context) ([]app.EventsSetAside, error) {
	return f.aside, f.err
}

func (f *fakeTrading) FailingAgents(context.Context) ([]app.FailingAgent, error) {
	return f.failing, f.err
}

// told returns what the checks find, by kind and subject.
func told(t *testing.T, f *fakeTrading) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, c := range app.TradingChecks(f) {
		found, err := c.Find(t.Context())
		if err != nil {
			t.Fatalf("%s: %v", c.Kind, err)
		}
		for _, cond := range found {
			if err := cond.Validate(); err != nil || cond.Kind != c.Kind {
				t.Errorf("%s about %s: %v", cond.Kind, cond.Subject, err)
			}
			out[string(cond.Kind)+" "+cond.Subject] = cond.Detail
		}
	}
	return out
}

// longest is as long as a name of the broker's, or of a fief, may be.
func longest() string { return strings.Repeat("ż", 128) }

// everything is one of each thing, with each cause and kind there is, all named name.
func everything(name string) *fakeTrading {
	at := time.Date(2026, 3, 2, 10, 4, 5, 0, time.UTC)
	f := &fakeTrading{
		direct: []app.OutsideTrade{
			{Account: "a", Order: name, Symbol: name, Fills: 2, First: at},
			{Account: "a", Order: name + "1", Symbol: name, Sold: true, Fills: 1, First: at},
			{Account: "a", Order: name + "2", Symbol: name, First: at},
		},
		outside:  []app.OutsideTrade{{Account: "a", Order: name, Symbol: name, Fills: 2, First: at}},
		fees:     []app.FeesPastReserved{{Account: "a", Fief: name, Order: name, Symbol: name}, {Account: "a", Fief: name, Order: name + "1", Symbol: name, Sold: true}},
		pastRule: []app.FeesPastReserved{{Account: "a", Fief: name, Order: name, Symbol: name}},
		unsold:   []app.UnsoldSale{{Account: "a", Fief: name, Order: name, Symbol: name}},
		reports:  []app.UnbookedReport{{Account: "a", Name: name, Reports: 1, First: at}, {Account: "a", Name: name + "1", Reports: 12, First: at}},
		orders:   []app.UnaccountedOrder{{Account: "a", Order: name, Fief: name}, {Account: "a", Order: name + "1", Fief: name, MissingFills: true}},
		kept:     []app.KeptFill{{Account: "a", Fill: name}, {Account: "a", Fill: name + "1", Damaged: true}},
		late:     []app.LateComparison{{Account: "a"}, {Account: "b", Last: at}},
		kills:    []app.StandingKill{{Since: at, Finished: true}, {Agent: name, Since: at}, {Sleeve: name, Since: at, Finished: true}},
	}
	for _, why := range []string{"", "agents_off", "no_permissions", "kill", "fief_over", "agent_lost", "not_granted", "core_lost", "agent", "unheard_of"} {
		f.unstopped = append(f.unstopped, app.UnstoppedAgent{Fief: name + why, Agent: name, Since: at, Why: why})
	}
	f.failing = []app.FailingAgent{{Fief: name, Since: at}}
	f.unwoken = []app.UnwokenAgent{{Fief: name, Planned: at}, {Fief: name + "1", Since: at}, {Fief: name + "2", Unreadable: true}, {Fief: name + "3", Since: at, Unreached: true}}
	f.lost = []app.LostAgent{{Account: "a", Fief: name, Agent: name, Active: true}, {Account: "a", Fief: name + "1", Agent: name, Gone: true}}
	f.unvalued = []app.UnvaluedFief{{Account: "a", Fief: name, Since: at}}
	for _, why := range []string{
		"", "no_price", "price_too_old", "price_before_buy", "other_currency", "no_calendar", "price_disputed", "close_unconfirmed", "close_missing", "no_history", "flow_unvalued", "unheard_of",
	} {
		f.unchecked = append(f.unchecked, app.UnwatchedFief{Account: "a", Fief: name + why, Why: why, Symbol: name})
		f.unjudged = append(f.unjudged, app.UnjudgedDays{Account: "a", Fief: name + why, Why: why, Symbol: name})
	}
	f.stuck = []app.StuckIntents{{Account: "a", Fief: name, Intents: 1}}
	f.unwatched = []app.UnwatchedOrders{{Account: "a", Orders: 1}, {Account: "b", Orders: 12}}
	f.aside = []app.EventsSetAside{{Fief: name, Events: 1, Latest: at}, {Fief: name + "1", Events: 1200, Latest: at}}
	for _, why := range []string{"kill", "lease_breach", "drawdown_limit", "reconciliation_mismatch", "unheard_of"} {
		f.suspended = append(f.suspended, app.SuspendedFief{Account: "a", Fief: name + why, Why: why, Reapproved: at})
	}
	for _, kind := range []string{
		"missing_units", "missing_cash", "other_units", "other_cash", "unreported_fill", "unreported_end", "overbooked", "still_open",
		"other_terms", "duplicate_order", "unheard_of",
	} {
		d := app.BrokerDifference{Account: "a", Kind: kind, ISIN: "IE00TEST", Symbol: name + kind}
		if strings.HasSuffix(kind, "cash") {
			d.Symbol, d.Currency = "", kind[:3]
		}
		f.differences, f.left = append(f.differences, d), append(f.left, d)
	}
	return f
}

// TestTradingItemsFit checks that every item fits what the store takes whatever the names
// are, whole when they are of an ordinary length, each about something else, and names no
// amount of money.
func TestTradingItemsFit(t *testing.T) {
	t.Parallel()
	money := regexp.MustCompile(`\d+[.,]\d|\b(PLN|EUR|USD)\b`)
	for _, name := range []string{"fief-of-tech", longest()} {
		f := everything(name)
		items := told(t, f)
		want := len(f.direct) + len(f.outside) + len(f.fees) + len(f.pastRule) + len(f.unsold) + len(f.reports) + len(f.suspended) + len(f.orders) + len(f.kept) + len(f.late) + len(f.differences) + len(f.left) + len(f.kills) + len(f.unstopped) + len(f.aside) + len(f.failing) + len(f.unwoken) + len(f.unvalued) + len(f.unwatched) + len(f.unchecked) + len(f.unjudged) + len(f.stuck) + len(f.lost) + len(f.idle)
		if len(items) != want {
			t.Errorf("%d items, want %d", len(items), want)
		}
		for subject, detail := range items {
			if name != longest() && !strings.HasSuffix(detail, ".") {
				t.Errorf("%s is cut: %s", subject, detail)
			}
			if money.MatchString(detail) {
				t.Errorf("%s names an amount: %s", subject, detail)
			}
		}
	}
}

// TestTradingItemsSayWhatToDo checks the words of the ones that matter most.
func TestTradingItemsSayWhatToDo(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 4, 5, 0, time.FixedZone("CET", 3600))
	items := told(t, &fakeTrading{
		direct:    []app.OutsideTrade{{Account: "account-1", Order: "order-7", Sold: true, Symbol: "ETF1", Fills: 2, First: at}},
		suspended: []app.SuspendedFief{{Account: "account-1", Fief: "fief-1", Why: "drawdown_limit"}},
		kills:     []app.StandingKill{{Since: at, Finished: true}},
		unstopped: []app.UnstoppedAgent{{Fief: "fief-1", Agent: "agent-1", Since: at, Why: "agents_off"}},
		unwatched: []app.UnwatchedOrders{{Account: "account-1", Orders: 2}},
		stuck:     []app.StuckIntents{{Account: "account-1", Fief: "fief-1", Intents: 2}},
		unchecked: []app.UnwatchedFief{
			{Account: "account-1", Fief: "fief-1", Why: "price_before_buy", Symbol: "ETF1"},
			{Account: "account-1", Fief: "fief-2", Why: "price_disputed", Symbol: "ETF1"},
			{Account: "account-1", Fief: "fief-3", Why: "no_price", Symbol: "ETF1"},
		},
		unjudged: []app.UnjudgedDays{{Account: "account-1", Fief: "fief-1", From: march(t, 2), Why: "close_missing", Symbol: "ETF1"}},
		aside:    []app.EventsSetAside{{Fief: "fief-1", Events: 2, Latest: at}},
		lost: []app.LostAgent{
			{Account: "account-1", Fief: "fief-1", Agent: "agent-1", Active: true}, {Account: "account-1", Fief: "fief-2", Agent: "agent-1", Gone: true},
		},
		idle: []app.IdleFief{{Account: "account-1", Fief: "fief-1", Until: at}, {Account: "account-1", Fief: "fief-2", Until: at, Closed: true}, {Account: "account-1", Fief: "fief-3", Until: at, Kept: true}},
	})
	for subject, want := range map[string]string{
		"direct-trade account-1/order-7": "Somebody traded in this broker account directly, not through OpenFief: sold ETF1, 2 fills, the first 2026-03-02 09:04 UTC. " +
			"If it wasn't you, act now: sign in at the broker, cancel what you don't know, change the password and call them. " +
			"It is booked on the account, outside any fief; a fief it leaves short is suspended. If it was you, resolve this.",
		"fief-suspended account-1/fief-1": `Fief "fief-1" is suspended: its value fell as far below its highest as the limit you set allows. ` +
			"It sends no new orders and keeps what it holds; nothing is sold by itself. " +
			"Decide whether to sell what it holds, approve it again with a wider limit, or revoke it.",
		"kill-stands everything": "A kill of everything stands since 2026-03-02 09:04 UTC. Its fiefs are suspended and keep what they hold; nothing was sold. " +
			"No agent in it is woken or can trade. To go on, clear the kill, then approve each fief again: clearing starts nothing by itself.",
		"fief-limit-unchecked account-1/fief-1": `Fief "fief-1" trades while its drawdown limit can't be checked: the latest price of ETF1 is from before the fief last bought it, so it may show a loss there isn't. ` +
			"Nothing suspends it for falling too far meanwhile. Check that prices arrive for everything it holds. " +
			"Kill its agent if you don't want to wait. This closes once the limit is checked again.",
		"fief-limit-unchecked account-1/fief-2": `Fief "fief-2" trades while its drawdown limit can't be checked: two sources disagree on the price of ETF1. ` +
			"Nothing suspends it for falling too far meanwhile. Compare the two prices and acknowledge the right one. " +
			"Kill its agent if you don't want to wait. This closes once the limit is checked again.",
		"fief-limit-unchecked account-1/fief-3": `Fief "fief-3" trades while its drawdown limit can't be checked: no price of ETF1 is stored. ` +
			"Nothing suspends it for falling too far meanwhile. Check that prices arrive for everything it holds. " +
			"Kill its agent if you don't want to wait. This closes once the limit is checked again.",
		"fief-days-unjudged account-1/fief-1/2026-03-02": `OpenFief doesn't know what fief "fief-1" was worth at the end of 2026-03-02, nor of the days that follow it here without a value: ` +
			"a day's price of ETF1 never came. OpenFief checked its drawdown limit by the latest prices it had, if at all, so a fall past it then may have gone unseen. Check that prices arrive for everything it holds. " +
			"Look at what it holds and decide whether it goes on. This closes once the days have their values.",
		"intents-stuck account-1/fief-1": `OpenFief can't read the rules of fief "fief-1", so orders that its agent asked for are neither sent nor ended, and the budget they reserve stays taken. ` +
			"No order gets past the rules meanwhile. Check the database's health, or kill the agent, which ends them. This closes once the rules are read again.",
		"fief-agent-lost account-1/fief-1": `The plugin of fief "fief-1"'s agent, "agent-1", was installed again since you approved the fief, so the fief has no agent now. ` +
			"It keeps what it holds, and its orders stay as they are, but nobody looks after it. Stop it with a kill of its agent, which suspends its other active fiefs too. " +
			"Then approve it again for the agent that is installed, or revoke it.",
		"fief-agent-lost account-1/fief-2": `The plugin of fief "fief-2"'s agent, "agent-1", isn't installed any more, so the fief has no agent now. ` +
			"The fief doesn't start, and closes by itself seven days after you approved it. To let an agent you have installed again have it, end that approval: " +
			"kill the agent, which suspends its other active fiefs too, and clear the kill, or take your approvals back as you sign out everywhere. The fief is then only proposed, and you can approve it again.",
		"fief-not-started account-1/fief-1": `You approved fief "fief-1", but it hasn't started yet. It starts by itself once agents and trading are switched on and no kill stands over it. ` +
			"After 2026-03-02 09:04 UTC it can't start any more: OpenFief then closes it, and its lease goes back to the sleeve.",
		"fief-not-started account-1/fief-2": `You approved fief "fief-2", but it couldn't start before its approval ended at 2026-03-02 09:04 UTC, so OpenFief closed it. ` +
			"It never traded, and its lease is back in the sleeve. Propose a new fief if you still want it.",
		"fief-not-started account-1/fief-3": `You approved fief "fief-3", but it didn't start before its approval ended at 2026-03-02 09:04 UTC, and OpenFief couldn't close it. ` +
			"It can't start any more, and its lease is still taken from the sleeve. OpenFief goes on trying to close it. " +
			"If this stays, what is stored of the fief may be damaged: OpenFief's log says why it can't be closed.",
		"orders-unwatched account-1": "2 orders of this account may still be open at the broker, and OpenFief has no trading connection to it, " +
			"so it neither cancels them, not even for a kill, nor books what fills. Cancel them at the broker, or start OpenFief with trading switched on again. " +
			"This closes once it is, and has seen how each order ended.",
		"agent-not-stopped fief-1": `The agent of fief "fief-1" was told to stop at 2026-03-02 09:04 UTC because agents are switched off, and still runs. ` +
			"OpenFief refuses every call it makes, so it can't trade, and tries to stop it again every minute. " +
			"Check the cluster it runs in and end it there. Until then no agent is woken for this fief.",
		"agent-events-set-aside fief-1": `The agent of fief "fief-1" isn't told any more of 2 things that happened, the latest 2026-03-02 09:04 UTC: ` +
			"several of its wakes failed with it. The books have all of it, but the agent may decide without knowing. " +
			"Find out why its wakes failed, and revoke the fief if you don't trust it to go on. Then resolve this.",
	} {
		if items[subject] != want {
			t.Errorf("%s says\n%s\nwant\n%s", subject, items[subject], want)
		}
	}
}

// TestTradingChecksFailAlone checks that a check whose records can't be read fails, and
// finds nothing, which would clear its items.
func TestTradingChecksFailAlone(t *testing.T) {
	t.Parallel()
	checks := app.TradingChecks(&fakeTrading{err: errFake})
	// Orders nobody was asked about have a check of their own (OrdersNotAsked).
	if want := len(attention.TradingKinds()) - 1; len(checks) != want {
		t.Errorf("%d checks, want one for each of %d kinds", len(checks), want)
	}
	for _, c := range checks {
		if _, err := c.Find(t.Context()); !errors.Is(err, errFake) {
			t.Errorf("%s: %v, want the records' error", c.Kind, err)
		}
	}
}

// march is a day of March 2026.
func march(t *testing.T, day int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.March, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
