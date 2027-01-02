package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/ledger"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// The attention items of agent trading, from what the ledger and the gateway really store.

// unvaluedAfter is attention's time for a flow without a value.
const unvaluedAfter = attentionapp.UnvaluedAfter

// anOwner takes every session for the owner's.
type anOwner struct{}

func (anOwner) CheckOwner(context.Context, string, string) error { return nil }

// noTroubles are wakes that all go well.
type noTroubles struct{}

func (noTroubles) Unstopped(context.Context) ([]orchestrationapp.Unstopped, error) { return nil, nil }

func (noTroubles) SetAside(context.Context) ([]orchestrationapp.SetAside, error) { return nil, nil }

func (noTroubles) Failing(context.Context) ([]orchestrationapp.Failing, error) { return nil, nil }

func (noTroubles) Unwoken(context.Context) ([]orchestrationapp.Unwoken, error) { return nil, nil }

// heldAccounts are the accounts the ledger has.
type heldAccounts []ledger.AccountID

func (h heldAccounts) Accounts(context.Context) ([]ledger.Account, error) {
	out := make([]ledger.Account, 0, len(h))
	for _, id := range h {
		out = append(out, ledger.Account{ID: id})
	}
	return out, nil
}

// notices is attention over what is stored of agent trading.
type notices struct{ items *attentionapp.Items }

// noticesOf returns attention over the database of f, for a core that is configured
// with the trading connections of accounts: with every check of agent trading, or only those of some kinds.
func noticesOf(t *testing.T, f *ledgerFixture, accounts []ledger.AccountID, wakes wakeTroubles, now func() time.Time, only ...attentiondomain.Kind) notices {
	t.Helper()
	noErr(t, "migrating", attentionpg.Migrate(t.Context(), f.pool))
	db := joined(f.pool)
	connections := make(tradingConnections, 0, len(accounts))
	for _, a := range accounts {
		connections = append(connections, tradingConnection{account: a})
	}
	checks := attentionapp.TradingChecks(fiefAttention{fiefs: fiefspg.New(db), orders: executionpg.New(db), wakes: wakes, trading: connections, books: heldAccounts{gatewayAccount, manualAccount}, stale: freshFor, now: now}.records())
	if len(only) > 0 {
		checks = slices.DeleteFunc(checks, func(c attentionapp.Check) bool { return !slices.Contains(only, c.Kind) })
	}
	return notices{items: attentionapp.New(attentionpg.New(db), anOwner{}, now, checks...)}
}

// told is the gateway's fixture with attention over it.
type told struct {
	*gatewayFixture
	notices
}

func newTold(t *testing.T) *told {
	t.Helper()
	f := newGatewayFixture(t)
	return &told{gatewayFixture: f, notices: noticesOf(t, f.ledgerFixture, f.tradingAccounts(), noTroubles{}, f.clock.now)}
}

// newToldLedger is the ledger's fixture with attention over it, on a core without a
// trading connection.
func newToldLedger(t *testing.T) (*ledgerFixture, notices) {
	t.Helper()
	f := newLedgerFixture(t)
	return f, noticesOf(t, f, nil, noTroubles{}, func() time.Time { return f.at })
}

// sweep sweeps the checks and returns the items, by kind and subject.
func (n notices) sweep(t *testing.T) map[string]*attentiondomain.Item {
	t.Helper()
	noErr(t, "sweeping", n.items.Sweep(t.Context()))
	all, err := n.items.List(t.Context())
	noErr(t, "listing the items", err)
	out := map[string]*attentiondomain.Item{}
	for i := range all {
		out[string(all[i].Kind)+" "+all[i].Subject] = &all[i]
	}
	return out
}

// want sweeps twice and checks which items are open: a second sweep changes none.
func (n notices) wantOpen(t *testing.T, want ...string) map[string]*attentiondomain.Item {
	t.Helper()
	first := n.sweep(t)
	items := n.sweep(t)
	open := []string{}
	for name, it := range items {
		if len(it.Changes) != len(first[name].Changes) {
			t.Errorf("%s was told of again by a sweep that found nothing new", name)
		}
		if it.State() == attentiondomain.StateOpen {
			open = append(open, name)
		}
	}
	slices.Sort(open)
	if diff := cmp.Diff(append([]string{}, want...), open); diff != "" {
		t.Errorf("the open items (-want +got):\n%s", diff)
	}
	return items
}

// says checks that the item's detail has the text.
func says(t *testing.T, items map[string]*attentiondomain.Item, name, text string) {
	t.Helper()
	it, there := items[name]
	if !there {
		t.Fatalf("there is no item %s", name)
	}
	if got := it.Current().Detail; !strings.Contains(got, text) {
		t.Errorf("%s says %q, want %q in it", name, got, text)
	}
}

// TestNothingToTell checks a fief that trades as it should.
func TestNothingToTell(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.wantOpen(t)
}

// TestOwnerIsToldOfADirectTrade has somebody trade directly: the item is there with the
// next sweep, once per order, and stays though the account matches again.
func TestOwnerIsToldOfADirectTrade(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.tradedDirectly(t, execution.SideBuy, 1)
	f.run(t)
	order := one[string](t, f.ledgerFixture, "SELECT broker_order_id FROM execution.outside_fill")
	name := "direct-trade account-1/" + order
	says(t, f.wantOpen(t, name), name, "bought "+f.in.Symbol+", 1 fill, the first")
	f.runFor(t, 5*time.Minute)
	f.wantOpen(t, name)
}

// TestOwnerIsToldOfADirectOrder has somebody place an order directly that is still open: the
// owner is told before it trades.
func TestOwnerIsToldOfADirectOrder(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	id, err := f.conn.Direct(f.in, execution.SideBuy, quantity(3), zloty(t, "50"))
	noErr(t, "the direct order", err)
	f.clock.pass(time.Minute)
	f.run(t)
	name := "direct-trade account-1/" + string(id)
	says(t, f.wantOpen(t, name), name, "an open order for "+f.in.Symbol)
}

// TestOwnerIsToldOfAShortage has units leave the account unreported: the difference and
// the fief it suspends are told of, and go once the owner has settled both.
func TestOwnerIsToldOfAShortage(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.runFor(t, 3*time.Minute)
	units := "broker-difference account-1/units/" + f.in.ISIN.String() + "/" + f.in.Symbol
	items := f.wantOpen(t, "broker-difference account-1/cash/PLN", units, "fief-suspended account-1/fief-1")
	says(t, items, units, "holds fewer units of "+f.in.Symbol)
	says(t, items, "fief-suspended account-1/fief-1", "don't agree")
	f.ownerTrades(t, execution.SideBuy, 4)
	f.runFor(t, 3*time.Minute)
	noErr(t, "approving again", f.approveAgain(t, "fief-1"))
	if items := f.sweep(t); items[units].State() == attentiondomain.StateOpen || items["fief-suspended account-1/fief-1"].State() == attentiondomain.StateOpen {
		t.Error("the units or the fief are still told of")
	}
}

// TestOwnerIsToldOfAnOrderNobodyCanAccountFor has the broker forget two orders: one item
// for each, until the owner settles them.
func TestOwnerIsToldOfAnOrderNobodyCanAccountFor(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.buyAndSaleForgotten(t, 0)
	f.wantOpen(t, "fief-suspended account-1/fief-1", "order-unaccounted account-1/buy-1", "order-unaccounted account-1/sell-1")
	noErr(t, "settling both", f.settle(t, "sell-1", "buy-1", "sell-1"))
	f.wantOpen(t, "fief-suspended account-1/fief-1")
	noErr(t, "approving again", f.approveAgain(t, "fief-1"))
	f.wantOpen(t)
}

// TestOwnerIsToldThatNothingIsCompared cuts the broker off: nothing is said until the last
// comparison is too old, and then once, until one is completed.
func TestOwnerIsToldThatNothingIsCompared(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.conn.Disconnect()
	f.tryOnce(t, time.Minute)
	f.wantOpen(t)
	f.tryOnce(t, f.params.Stale)
	items := f.wantOpen(t, "broker-comparison-late account-1")
	says(t, items, "broker-comparison-late account-1", "Check that the trading connection is up")
	f.tryOnce(t, f.params.Stale)
	f.wantOpen(t, "broker-comparison-late account-1")
	if n := len(f.sweep(t)["broker-comparison-late account-1"].Changes); n != 1 {
		t.Errorf("one outage was told of %d times", n)
	}
	f.conn.Reconnect()
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantOpen(t)
}

// comparedBy returns attention over the comparisons alone, for a core with the gateway g and
// the connection to the account, whose ledger has the accounts of books.
func (f *told) comparedBy(t *testing.T, g *executionapp.Gateway, account ledger.AccountID, books heldAccounts) notices {
	t.Helper()
	db := joined(f.pool)
	checks := slices.DeleteFunc(attentionapp.TradingChecks(fiefAttention{
		fiefs: fiefspg.New(db), orders: executionpg.New(db), wakes: noTroubles{}, gateway: g, books: books, trading: tradingConnections{{account: account}}, stale: freshFor, now: f.clock.now,
	}.records()), func(c attentionapp.Check) bool { return c.Kind != attentiondomain.KindComparisonLate })
	return notices{items: attentionapp.New(attentionpg.New(db), anOwner{}, f.clock.now, checks...)}
}

// TestACoreThatStartsTellsOfNoLateComparison starts a core after a time in which none ran: it
// says nothing of the old comparison until it has tried to make one, and leaves an item that
// stands as it is.
func TestACoreThatStartsTellsOfNoLateComparison(t *testing.T) {
	t.Parallel()
	const late = "broker-comparison-late account-1"
	f := newTold(t)
	f.holds(t)
	f.clock.pass(2 * f.params.Stale)
	next := f.newReplica(t)
	n := f.comparedBy(t, next.gateway, gatewayAccount, heldAccounts{gatewayAccount})
	n.wantOpen(t)
	f.conn.Disconnect()
	if err := next.gateway.Run(t.Context()); err == nil {
		t.Fatal("a round without the broker went well")
	}
	n.wantOpen(t, late)
	f.comparedBy(t, f.newReplica(t).gateway, gatewayAccount, heldAccounts{gatewayAccount}).wantOpen(t, late)
	f.conn.Reconnect()
	noErr(t, "a round", next.gateway.Run(t.Context()))
	n.wantOpen(t)
}

// comparedMeanwhile are the records of the trading, with what happens once the comparisons are read.
type comparedMeanwhile struct {
	executionapp.NeedsOwner

	then func()
}

func (c comparedMeanwhile) LastCompared(ctx context.Context, accounts []ledger.AccountID) ([]executionapp.Compared, error) {
	found, err := c.NeedsOwner.LastCompared(ctx, accounts)
	c.then()
	return found, err //nolint:wrapcheck // as the records themselves
}

// TestAComparisonUnderWayIsNotLate starts a core after a time in which none ran, and has the check
// come while the first comparison is stored, and the comparison be made while the check runs: the
// owner is told of neither, since the account is compared.
func TestAComparisonUnderWayIsNotLate(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.clock.pass(2 * f.params.Stale)
	core := func(g *executionapp.Gateway, then func()) *attentionapp.TradingFacts {
		return fiefAttention{
			fiefs: f.store, orders: comparedMeanwhile{NeedsOwner: executionpg.New(joined(f.pool)), then: then}, gateway: g, books: heldAccounts{gatewayAccount},
			trading: tradingConnections{{account: gatewayAccount}}, stale: freshFor, now: f.clock.now,
		}.records()
	}
	notLate := func(when string, late []attentionapp.LateComparison, err error) {
		if len(late) > 0 || err != nil && !errors.Is(err, attentionapp.ErrUndecided) {
			t.Errorf("%s: %v, %v; want none that is late", when, late, err)
		}
	}
	first, checked := f.newReplica(t), false
	first.gatewayStore.before = map[string]func(){"Compared": func() {
		late, err := core(first.gateway, func() {}).LateComparisons(t.Context())
		notLate("while the comparison is stored", late, err)
		checked = true
	}}
	second := f.newReplica(t)
	late, err := core(second.gateway, func() { noErr(t, "a round", second.gateway.Run(t.Context())) }).LateComparisons(t.Context())
	notLate("compared while the check runs", late, err)
	f.clock.pass(2 * f.params.Stale)
	noErr(t, "a round", first.gateway.Run(t.Context()))
	if !checked {
		t.Error("no check came while the comparison was stored")
	}
}

// TestAnAccountTheLedgerLacksIsNoBrokerThatIsAway has a trading connection to an account that
// isn't in the ledger, as on a demo without one for agents: nothing is said unless a fief
// trades there, and then what is missing.
func TestAnAccountTheLedgerLacksIsNoBrokerThatIsAway(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	f.comparedBy(t, f.gateway, "account-9", heldAccounts{gatewayAccount}).wantOpen(t)
	f.clock.pass(2 * f.params.Stale)
	const late = "broker-comparison-late account-1"
	says(t, f.comparedBy(t, f.gateway, gatewayAccount, nil).wantOpen(t, late), late, "OpenFief's ledger has no such account")
}

// TestTradingSwitchedOffClearsNothingThatStands has a core without trading find an item for
// intents that nothing can end: they wait on, so it stays.
func TestTradingSwitchedOffClearsNothingThatStands(t *testing.T) {
	t.Parallel()
	const stuck = "intents-stuck account-1/fief-1"
	f := newLedgerFixture(t)
	off := noticesOf(t, f, nil, noTroubles{}, func() time.Time { return f.at })
	now := func() time.Time { return f.at }
	s := &scriptedWaiting{waiting: []executionapp.Waiting{{Intent: "a", Fief: "fief-1", Origin: execution.OriginAgent}}}
	d := driverOf(s, s, s, &scriptedLimits{}, now, newQuietFailures(quiet(), now))
	checks := slices.DeleteFunc(attentionapp.TradingChecks(fiefAttention{driver: d}.records()), func(c attentionapp.Check) bool { return c.Kind != attentiondomain.KindIntentsStuck })
	on := notices{items: attentionapp.New(attentionpg.New(joined(f.pool)), anOwner{}, now, checks...)}
	d.round(t.Context())
	f.at = f.at.Add(uncheckedAfter)
	d.round(t.Context())
	on.wantOpen(t, stuck)
	off.wantOpen(t, stuck)
	s.waiting = nil
	d.round(t.Context())
	on.wantOpen(t)
}

// TestAnUncheckedLimitStaysWithTradingOff has a fief whose drawdown limit can't be checked, and
// trading then switched off: the owner is told until the fief is over.
func TestAnUncheckedLimitStaysWithTradingOff(t *testing.T) {
	t.Parallel()
	const unchecked = "fief-limit-unchecked account-1/fief-1"
	f := newLedgerFixture(t)
	now := func() time.Time { return f.at }
	off := noticesOf(t, f, nil, noTroubles{}, now, attentiondomain.KindFiefUnwatched)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	limits := &scriptedLimits{found: map[fiefs.ID]executionapp.Drawdown{"fief-1": {}}, down: map[fiefs.ID]bool{"fief-1": true}}
	w := watchOf(limits, limits, now, quiet())
	checks := slices.DeleteFunc(attentionapp.TradingChecks(fiefAttention{limits: w}.records()), func(c attentionapp.Check) bool { return c.Kind != attentiondomain.KindFiefUnwatched })
	on := notices{items: attentionapp.New(attentionpg.New(joined(f.pool)), anOwner{}, now, checks...)}
	w.round(t.Context())
	f.at = f.at.Add(uncheckedAfter)
	on.wantOpen(t, unchecked)
	off.wantOpen(t, unchecked)
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	off.wantOpen(t)
}

// TestOwnerIsToldOfAKill kills twice: one item for the kill and none for the fief until the
// kill is cleared, which starts nothing.
func TestOwnerIsToldOfAKill(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.trading(t, "fief-1")
	scope := fiefsapp.Scope{Agent: "agent-1"}
	for range 2 {
		_, err := ownerKills(t.Context(), f.replica.ledger, scope)
		noErr(t, "killing", err)
	}
	says(t, f.wantOpen(t, "kill-stands agent/agent-1"), "kill-stands agent/agent-1", "the kill sold nothing")
	noErr(t, "clearing", f.replica.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	says(t, f.wantOpen(t, "fief-suspended account-1/fief-1"), "fief-suspended account-1/fief-1", "your kill stopped it")
}

// manyKills are fiefs with several kills that stand.
type manyKills struct {
	fiefRecords

	kills []fiefsapp.StandingKill
}

func (m manyKills) StandingKills(context.Context) ([]fiefsapp.StandingKill, error) {
	return m.kills, nil
}

// TestKillsOfOneScopeAreOne checks that the kills of one scope are told of as one, since
// the first of them, and as finished only when all are.
func TestKillsOfOneScopeAreOne(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	agent := fiefsapp.Scope{Agent: "agent-1"}
	f := fiefAttention{fiefs: manyKills{kills: []fiefsapp.StandingKill{
		{ID: 1, Scope: agent, At: at, Finished: true}, {ID: 2, At: at, Finished: true}, {ID: 3, Scope: agent, At: at.Add(time.Hour)},
	}}}.records()
	got, err := f.StandingKills(t.Context())
	noErr(t, "reading the kills", err)
	if diff := cmp.Diff([]attentionapp.StandingKill{{Agent: "agent-1", Since: at}, {Since: at, Finished: true}}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

// TestFiefSuspendedAgainIsToldOfAgain approves a killed fief again and kills it between two
// sweeps: its item is open again.
func TestFiefSuspendedAgainIsToldOfAgain(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.trading(t, "fief-1")
	scope := fiefsapp.Scope{Agent: "agent-1"}
	killed := func() {
		t.Helper()
		_, err := ownerKills(t.Context(), f.replica.ledger, scope)
		noErr(t, "killing", err)
		noErr(t, "clearing", f.replica.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	}
	killed()
	before := f.sweep(t)["fief-suspended account-1/fief-1"]
	noErr(t, "approving again", f.approveAgain(t, "fief-1"))
	killed()
	after := f.sweep(t)["fief-suspended account-1/fief-1"]
	if len(after.Changes) != len(before.Changes)+1 || !strings.Contains(after.Current().Detail, "You last approved it again") {
		t.Errorf("its item has %d changes after %d and says %q", len(after.Changes), len(before.Changes), after.Current().Detail)
	}
}

// TestOwnerIsToldOfEachFillThatIsKept checks every fill the ledger keeps: it is told of as
// kept until the owner answers for it, and never as a direct trade.
func TestOwnerIsToldOfEachFillThatIsKept(t *testing.T) {
	t.Parallel()
	for name, tt := range answeredFills(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, told := newToldLedger(t)
			_, fill := tt.wrong(t, f)
			kept := f.keptFor(t, "fief-1")
			item := fmt.Sprintf("fill-kept %s/%s", kept.Account, fill.ID)
			items := told.sweep(t)
			if it, there := items[item]; !there || it.State() != attentiondomain.StateOpen {
				t.Errorf("the kept fill isn't told of, but %v", items)
			}
			says(t, items, item, "say whether it is the fief's")
			f.answers(t, "fief-1", kept)
			items = told.sweep(t)
			if it := items[item]; it.State() != attentiondomain.StateResolved {
				t.Errorf("the fill the owner answered for is still %s", it.State())
			}
			for name, it := range items {
				if it.Kind == attentiondomain.KindDirectTrade {
					t.Errorf("the owner's own answer is told of as %s", name)
				}
			}
		})
	}
}

// TestOwnerIsToldOfAFillAfterItsFief has an order fill after its fief was handed over or
// closed: the owner is told once, with nothing kept.
func TestOwnerIsToldOfAFillAfterItsFief(t *testing.T) {
	t.Parallel()
	for name, late := range lateFills() {
		if late.why != executionapp.WhyOutsideFief {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, told := newToldLedger(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := late.until(t, f)
			_, err := f.fill(t, i, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling", err)
			items := told.sweep(t)
			says(t, items, "fill-outside-fief account-1/"+string(i), "no agent looks after it")
			for name, it := range items {
				if it.Kind == attentiondomain.KindFillKept {
					t.Errorf("it is also told of as %s", name)
				}
			}
		})
	}
}

// TestOwnerIsToldOfAReportThatCannotBeRead has a direct trade reported without a side: no
// fief can answer for it.
func TestOwnerIsToldOfAReportThatCannotBeRead(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	e := f.directFill(t, "direct-exec")
	e.Side = ""
	f.conn.Report(e)
	f.run(t)
	found := 0
	for name, it := range f.sweep(t) {
		if it.Kind == attentiondomain.KindBrokerReportUnbooked && it.State() == attentiondomain.StateOpen {
			found++
			says(t, map[string]*attentiondomain.Item{name: it}, name, "The broker sent a report that OpenFief can't book")
		}
	}
	if found != 1 {
		t.Errorf("%d items tell of the report, want 1", found)
	}
}

// oneCause is agent trading with one fief suspended for a cause and one difference.
type oneCause struct {
	attentionapp.Trading

	why, kind string
}

func (c oneCause) SuspendedFiefs(context.Context) ([]attentionapp.SuspendedFief, error) {
	return []attentionapp.SuspendedFief{{Account: "account-1", Fief: "fief-1", Why: c.why}}, nil
}

func (c oneCause) BrokerDifferences(context.Context) ([]attentionapp.BrokerDifference, error) {
	return []attentionapp.BrokerDifference{{Account: "account-1", Kind: c.kind, Symbol: "ETF1"}}, nil
}

// words returns what the check of the kind says of the cause.
func (c oneCause) words(t *testing.T, kind attentiondomain.Kind) string {
	t.Helper()
	for _, check := range attentionapp.TradingChecks(c) {
		if check.Kind != kind {
			continue
		}
		found, err := check.Find(t.Context())
		noErr(t, "checking "+string(kind), err)
		return found[0].Detail
	}
	t.Fatalf("no check of %s", kind)
	return ""
}

// TestEachCauseHasItsOwnWords checks that every cause of a suspension and every kind of
// difference there is has words of its own, and none those of one nobody knows.
func TestEachCauseHasItsOwnWords(t *testing.T) {
	t.Parallel()
	seen := map[string]string{}
	differ := func(what, words string) {
		t.Helper()
		if other, again := seen[words]; again {
			t.Errorf("%s and %s have the same words: %s", what, other, words)
		}
		seen[words] = what
	}
	for _, why := range append(fiefs.Suspensions(), "unheard-of") {
		differ(string(why), oneCause{why: string(why)}.words(t, attentiondomain.KindFiefSuspended))
	}
	ownItems := []execution.DifferenceKind{execution.DiffDirectOrder, execution.DiffUnknownOrder, execution.DiffMissingFill}
	for _, kind := range append(execution.DifferenceKinds(), "unheard-of") {
		if !slices.Contains(ownItems, kind) {
			differ(string(kind), oneCause{kind: string(kind)}.words(t, attentiondomain.KindBrokerDifference))
		}
	}
}
