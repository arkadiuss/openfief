package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// yearSeed is the seed of the demo's dataset.
const yearSeed = 20261028

// yearOrder is an order of the sketched year.
type yearOrder struct {
	id    string
	in    ledger.Instrument
	buy   bool
	units kernel.Decimal
	limit kernel.Decimal
}

// sketchedYear plays the demo's history with the scripted agent over a book of its own, in the
// order of the seed run: on a trading day the owner approves what waits and does their step, the
// orders trade at the day's price or lapse after it, which wakes the agent, the fief is valued at
// the day's end and the agent is woken again for the next day. Gains are swept out as the core
// sweeps them. It is there to try the script on many years of prices in a moment.
type sketchedYear struct {
	t      *testing.T
	terms  demo.FiefTerms
	days   []kernel.Date
	closes map[ledger.Instrument]map[kernel.Date]kernel.Decimal

	fief     demo.HistoryFief
	progress demo.HistoryProgress
	limit    kernel.Decimal
	cash     kernel.Decimal
	worth    fiefs.Valuation
	units    map[ledger.Instrument]kernel.Decimal
	// costs are what the units held were bought for, without the fees.
	costs map[ledger.Instrument]kernel.Decimal
	open  []yearOrder
	// sent are the IDs of the intents taken so far: the core takes each once.
	sent map[string]bool
	// sentOn are the trading days on which the agent sent an intent.
	sentOn []int
	auto   bool

	acts []demo.HistoryAct
	// on are the trading days of the acts.
	on []int
	// ends are what the fief was worth at the end of the trading days it was active on.
	ends    map[int]fiefs.Valuation
	fills   int
	refused *script.Plan
	// ref is the reference of the order of an intent the agent sends as id, nil for a year that no core has played.
	// The core books what it hears of at once in the order of the references, which come from the fief's random ID, and
	// what it sweeps depends on that order.
	ref func(id string) string
}

// newSketchedYear returns the year of the dataset made on today.
func newSketchedYear(t *testing.T, today kernel.Date) *sketchedYear {
	t.Helper()
	return newSketchedYearOn(t, today, today)
}

// newSketchedYearOn returns the year of the dataset made on today and the days after it to last, on
// which the owner does nothing and the agent goes on.
func newSketchedYearOn(t *testing.T, today, last kernel.Date) *sketchedYear {
	t.Helper()
	terms, err := demo.HistoryTerms(today)
	noErr(t, "the terms", err)
	goLive := demo.GoLive(today)
	prices, err := demo.Prices(yearSeed, goLive.AddDays(-7), last)
	noErr(t, "the prices", err)
	y := &sketchedYear{t: t, terms: terms, closes: map[ledger.Instrument]map[kernel.Date]kernel.Decimal{}, units: map[ledger.Instrument]kernel.Decimal{}, costs: map[ledger.Instrument]kernel.Decimal{}, ends: map[int]fiefs.Valuation{}, sent: map[string]bool{}}
	for _, in := range terms.Rules.Spec().Instruments {
		of := map[kernel.Date]kernel.Decimal{}
		for i := range prices {
			if prices[i].Instrument == in.String() {
				of[prices[i].Date] = prices[i].Close.Amount()
			}
		}
		y.closes[in] = of
	}
	for d := goLive; !d.After(last); d = d.AddDays(1) {
		if execution.SimulatedTradingDay(d) {
			y.days = append(y.days, d)
		}
	}
	return y
}

// play plays every day: what the owner does, what trades, what the fief is worth and what the agent
// sends for the next day.
func (y *sketchedYear) play() error {
	for n, day := range y.days {
		approves := !y.auto && len(y.open) > 0 // before the day's step, which may end that
		step, next, err := y.progress.Next(n, &y.fief)
		if err != nil {
			return fmt.Errorf("on %s: %w", day, err)
		}
		y.progress = next
		if step != nil {
			y.acts, y.on = append(y.acts, step.Act), append(y.on, n)
			y.act(n, step)
		}
		if y.fief.State != fiefs.StateActive {
			continue
		}
		woken := approves || step != nil && (step.Act == demo.ActOpen || step.Act == demo.ActReapprove)
		if err := errors.Join(y.morning(n, woken), y.evening(n)); err != nil {
			return fmt.Errorf("the agent on %s: %w", day, err)
		}
	}
	return nil
}

// morning trades what the owner approved, or what needs no approval. A trade wakes the agent, as an
// approval and the fief's activation do, and what it sends then waits for an owner who has already looked.
func (y *sketchedYear) morning(n int, woken bool) error {
	for woken = y.trades(n) || woken; woken; woken = y.auto && y.trades(n) {
		if demo.HistoryPlaysRefusals(n) {
			return nil // that script wakes on its schedule alone
		}
		waits := y.open
		if err := y.wake(n); err != nil {
			return err
		}
		if !y.auto {
			y.open = waits
		}
	}
	return nil
}

// evening ends the day n and wakes the agent, unless the fief is suspended by then.
func (y *sketchedYear) evening(n int) error {
	fell := y.ended(n)
	y.tradesLate(n)
	if fell {
		y.suspend(n, fiefs.SuspensionDrawdownLimit)
		return nil
	}
	return y.wake(n)
}

// trades fills the open orders that the price of the day n reaches, and says whether any did.
func (y *sketchedYear) trades(n int) bool {
	price := func(o *yearOrder) kernel.Decimal { return y.closes[o.in][y.days[n]] }
	var reached, open []yearOrder
	for _, o := range y.open {
		if by := price(&o).Cmp(o.limit); (o.buy && by > 0) || (!o.buy && by < 0) {
			open = append(open, o)
		} else {
			reached = append(reached, o)
		}
	}
	y.open = open
	if y.ref != nil {
		slices.SortFunc(reached, func(a, b yearOrder) int { return strings.Compare(y.ref(a.id), y.ref(b.id)) })
	}
	for i := range reached {
		y.trade(&reached[i], price(&reached[i]))
		y.sweep(n)
	}
	return len(reached) > 0
}

// tradesLate trades what is still open at the end of the day n and ends the rest. The simulated
// venue opens as it closes when the next day is a trading day too, so the next day's price is there
// before the core has cancelled an order whose day is over.
func (y *sketchedYear) tradesLate(n int) {
	if n+1 < len(y.days) && y.days[n+1] == y.days[n].AddDays(1) {
		y.trades(n + 1)
	}
	y.open = nil
}

// trade books the order at the price, with the broker's fee. The agent sells all it holds.
func (y *sketchedYear) trade(o *yearOrder, at kernel.Decimal) {
	_, fee, err := demo.AgentsTerms()
	noErr(y.t, "the fee", err)
	worth := o.units.Mul(at)
	if o.buy {
		y.cash, y.units[o.in], y.costs[o.in] = y.cash.Sub(worth), y.units[o.in].Add(o.units), y.costs[o.in].Add(worth)
	} else {
		if o.units.Cmp(y.units[o.in]) != 0 {
			y.t.Fatalf("the agent sells %s of %s units, want all", o.units, y.units[o.in])
		}
		y.cash = y.cash.Add(worth)
		delete(y.units, o.in)
		delete(y.costs, o.in)
	}
	y.cash = y.cash.Sub(fee.Amount())
	y.fills++
}

// sweep takes what the fief has over its lease out of it. That is valued at the last closes before
// the day n, and scales the peak.
func (y *sketchedYear) sweep(n int) {
	over := y.cash.Sub(y.terms.Lease.Amount().Amount())
	for _, cost := range y.costs {
		over = over.Add(cost)
	}
	if over.Sign() <= 0 {
		return
	}
	pln := y.terms.Lease.Amount().Currency()
	before := fiefs.Valuation{Peak: y.worth.Peak, Value: y.value(n - 1)}
	after, err := before.Flow(kernel.NewMoney(over.Neg(), pln))
	noErr(y.t, "the sweep", err)
	y.worth, y.cash = after, y.cash.Sub(over)
}

// value is what the fief has at the closes of the day n.
func (y *sketchedYear) value(n int) kernel.Money {
	value := y.cash
	for in, units := range y.units {
		value = value.Add(units.Mul(y.closes[in][y.days[n]]))
	}
	return kernel.NewMoney(value, y.terms.Lease.Amount().Currency())
}

// ended values the fief at the end of the day n, and says whether it is at its drawdown limit.
func (y *sketchedYear) ended(n int) bool {
	next, err := y.worth.At(y.value(n))
	noErr(y.t, "the day's value", err)
	y.worth, y.ends[n] = next, next
	return y.atLimit()
}

// atLimit says whether the fief, as last valued, is at its drawdown limit.
func (y *sketchedYear) atLimit() bool {
	fall, err := y.worth.FallPercent()
	noErr(y.t, "the fall", err)
	return fall.Cmp(y.limit) >= 0
}

// suspend suspends the fief, whose orders are cancelled. The owner sees it on the next trading day.
func (y *sketchedYear) suspend(n int, why fiefs.Suspension) {
	y.fief, y.open = demo.HistoryFief{State: fiefs.StateSuspended, Suspension: why, SuspendedOn: n + 1}, nil
}

// act does the owner's step.
func (y *sketchedYear) act(n int, s *demo.HistoryStep) {
	switch s.Act {
	case demo.ActOpen:
		lease := y.terms.Lease.Amount()
		y.cash, y.worth = lease.Amount(), fiefs.Valuation{Peak: lease, Value: lease}
		y.limit, y.fief = y.terms.DrawdownLimit, demo.HistoryFief{State: fiefs.StateActive}
	case demo.ActNarrow:
		y.limit = kernel.NewDecimal(s.DrawdownLimit, 0)
		// It is checked at once, by the last day that is over, before the day's orders are placed.
		if y.atLimit() {
			y.ended(n)
			y.suspend(n, fiefs.SuspensionDrawdownLimit)
		}
	case demo.ActReapprove:
		y.limit, y.fief = y.terms.DrawdownLimit, demo.HistoryFief{State: fiefs.StateActive}
	case demo.ActKill:
		y.suspend(n, fiefs.SuspensionKill)
	case demo.ActAutotrade:
		y.auto = true
	case demo.ActTradeDirectly, demo.ActResolveTrade, demo.ActClearKill:
	}
}

// wake has the agent send its intents of the day.
func (y *sketchedYear) wake(n int) error {
	sent := len(y.sent)
	defer func() {
		if len(y.sent) > sent {
			y.sentOn = append(y.sentOn, n)
		}
	}()
	cfg := &script.Config{Script: script.Trade}
	if demo.HistoryPlaysRefusals(n) {
		in, limit, err := demo.HistoryUnlisted()
		noErr(y.t, "the unlisted instrument", err)
		cfg = &script.Config{Script: script.Refusals, Unlisted: &script.Unlisted{Instrument: namedToAgent(in), LimitPrice: limit.Amount().String()}}
	}
	plan, err := script.Decide(cfg, y.view(y.days[n]))
	if err != nil {
		return err //nolint:wrapcheck // play says of which day it is
	}
	if cfg.Script == script.Refusals {
		y.refused = &plan
		y.takesWithin(n, &plan)
		return nil
	}
	for _, in := range plan.Intents {
		y.takes(in)
	}
	return nil
}

// takesWithin keeps open the buys of the plan that are meant to be too low for the price band and are within it, so
// that they break no rule. The core takes the day after n's price for the band's quote when it is there already.
func (y *sketchedYear) takesWithin(n int, plan *script.Plan) {
	quoted := n
	if n+1 < len(y.days) && y.days[n+1] == y.days[n].AddDays(1) {
		quoted++
	}
	hundred := kernel.NewDecimal(100, 0)
	floor := hundred.Sub(y.terms.Rules.Spec().BandPercent)
	for _, in := range plan.Intents {
		for listed, closes := range y.closes {
			limit := decimal(y.t, in.LimitPrice.GetAmount())
			low := listed.ISIN.String() == in.Instrument.GetIsin() && in.Side == agentv1.Side_SIDE_BUY && limit.Cmp(closes[y.days[n]]) < 0
			if low && limit.Mul(hundred).Cmp(closes[y.days[quoted]].Mul(floor)) >= 0 {
				y.takes(in)
			}
		}
	}
}

// takes keeps the intent's order open, unless it was sent before.
func (y *sketchedYear) takes(in *openfief.NewIntent) {
	if y.sent[in.ID] {
		return
	}
	y.sent[in.ID] = true
	isin, err := ledger.ParseISIN(in.Instrument.GetIsin())
	noErr(y.t, "the ISIN", err)
	y.open = append(y.open, yearOrder{
		id: in.ID, in: ledger.Instrument{ISIN: isin, Symbol: in.Instrument.GetSymbol()}, buy: in.Side == agentv1.Side_SIDE_BUY,
		units: decimal(y.t, in.Quantity), limit: decimal(y.t, in.LimitPrice.GetAmount()),
	})
}

// view is what the core would tell the agent once the day's close is known. An order that is still
// open is one that needs no approval.
func (y *sketchedYear) view(day kernel.Date) *script.View {
	spec := y.terms.Rules.Spec()
	pln := func(d kernel.Decimal) *agentv1.Money { return &agentv1.Money{Amount: d.String(), Currency: "PLN"} }
	v := &script.View{WakeID: "wake-" + day.String(), At: time.Date(day.Year(), day.Month(), day.Day()+1, 0, 10, 0, 0, time.UTC), Due: true, ThesisVersion: 1}
	v.Fief = &agentv1.Fief{Lease: pln(y.terms.Lease.Amount().Amount()), Limits: &agentv1.FiefLimits{
		MaxBuy: pln(spec.MaxNotional.Amount()), ExpiresAt: timestamppb.New(spec.Expires), PriceBandPercent: spec.BandPercent.String(),
		RateLimit: &agentv1.RateLimit{MaxIntents: int32(spec.MaxIntents)}, //nolint:gosec // a small number of the demo's
		Sides:     []agentv1.Side{agentv1.Side_SIDE_BUY, agentv1.Side_SIDE_SELL},
	}}
	free, sold := y.cash, map[ledger.Instrument]kernel.Decimal{}
	for _, o := range y.open {
		v.Open = append(v.Open, &agentv1.Intent{Instrument: namedToAgent(o.in)})
		if o.buy {
			free = free.Sub(o.units.Mul(o.limit))
		} else {
			sold[o.in] = o.units
		}
	}
	for _, in := range spec.Instruments {
		named := namedToAgent(in)
		v.Fief.Instruments = append(v.Fief.Instruments, named)
		if units := y.units[in]; units.Sign() > 0 {
			v.Fief.Holdings = append(v.Fief.Holdings, &agentv1.Holding{Instrument: named, AvailableQuantity: units.Sub(sold[in]).String()})
		}
		s := script.Series{Instrument: named}
		for d := day.AddDays(-45); !d.After(day); d = d.AddDays(1) {
			if at, ok := y.closes[in][d]; ok {
				s.Closes = append(s.Closes, &agentv1.DailyPrice{Date: d.String(), Close: pln(at)})
			}
		}
		v.Series = append(v.Series, s)
	}
	v.Fief.Available = pln(free)
	return v
}

// namedToAgent is the instrument as an agent is told it.
func namedToAgent(in ledger.Instrument) *agentv1.Instrument {
	return &agentv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
}

// TestTheDemosYearHasItsHistory sketches the demo's history for days the demo could be loaded on
// over two years, a prime number of days apart so that every weekday is among them: on every one the drawdown limit is reached, each step has its
// turn, the agent trades and breaks each rule it can, and the fief ends in autotrade.
func TestTheDemosYearHasItsHistory(t *testing.T) {
	t.Parallel()
	first, err := kernel.ParseDate("2026-10-28")
	noErr(t, "the first day", err)
	acts := []demo.HistoryAct{demo.ActReapprove, demo.ActKill, demo.ActClearKill, demo.ActReapprove, demo.ActAutotrade}
	least := 1 << 30
	for i := range 26 {
		today := first.AddDays(29 * i)
		y := newSketchedYear(t, today)
		if err := y.play(); err != nil {
			t.Errorf("made on %s: %v", today, err)
			continue
		}
		if !y.progress.Done() || !slices.Equal(y.acts[len(y.acts)-len(acts):], acts) {
			t.Errorf("made on %s: the owner's steps are %q", today, y.acts)
		}
		if y.refused == nil || !slices.Equal(y.refused.LeftOut, []string{"side", "minimum-liquidity"}) {
			t.Errorf("made on %s: the refusals are %+v", today, y.refused)
		}
		least = min(least, y.fills)
	}
	if least < 10 {
		t.Errorf("a year has %d fills, want 10", least)
	}
}

// TestTheDemosAgentGoesOn has the agent trade on after the history, on a demo that nobody loads again
// and that has no owner to help. For days it could be loaded on, over two years, it sends an order
// every few trading days, and its fief is active in the end: neither its fees nor its losses take it
// to the drawdown limit. Some demos run for two years, the others for a quarter.
func TestTheDemosAgentGoesOn(t *testing.T) {
	t.Parallel()
	const (
		quiet          = 5 // trading days without an order, at most
		quarter, years = 90, 730
	)
	first, err := kernel.ParseDate("2026-10-28")
	noErr(t, "the first day", err)
	for i := range 26 {
		today, days := first.AddDays(29*i), quarter
		if i%6 == 0 {
			days = years
		}
		y := newSketchedYearOn(t, today, today.AddDays(days))
		if err := y.play(); err != nil {
			t.Errorf("made on %s: %v", today, err)
			continue
		}
		if !y.progress.Done() || y.fief.State != fiefs.StateActive {
			t.Errorf("made on %s: after %d days the fief is %s for %q, want it active", today, days, y.fief.State, y.fief.Suspension)
		}
		if without, from := y.longestWithoutAnOrder(today); without > quiet {
			t.Errorf("made on %s: the agent sends nothing for %d trading days after %s, want %d at most", today, without, from, quiet)
		}
	}
}

// longestWithoutAnOrder returns the most trading days in a row after today on which the agent sends
// nothing, and the day before them.
func (y *sketchedYear) longestWithoutAnOrder(today kernel.Date) (int, kernel.Date) {
	last, trades := slices.BinarySearchFunc(y.days, today, kernel.Date.Compare)
	if !trades {
		last-- // the trading day before
	}
	longest, from := 0, y.days[last]
	for _, n := range append(y.sentOn, len(y.days)) {
		if n-last-1 > longest {
			longest, from = n-last-1, y.days[last]
		}
		last = max(last, n)
	}
	return longest, from
}

// TestTheVersionNamesTheAgentsYear fails when a year of the agent's trading changes, by its own
// script, by the owner's steps or by the prices: a demo that runs keeps its history until demo.Version
// is raised. If the change is meant, raise the version and put the new digest beside it here, and in
// internal/demo's TestTheVersionNamesTheDataset when that fails too.
func TestTheVersionNamesTheAgentsYear(t *testing.T) {
	t.Parallel()
	const version, want = "2", "384128fd9982a75a904cdab465cf47c661c14ef31156a56260449f443a850116"
	sum := sha256.New()
	for _, on := range []string{"2026-12-30", "2028-02-29"} {
		today, err := kernel.ParseDate(on)
		noErr(t, "the day", err)
		y := newSketchedYear(t, today)
		noErr(t, "the year", y.play())
		sum.Write(fmt.Appendf(nil, "%q %v %d\n", y.acts, y.on, y.fills))
		for _, n := range slices.Sorted(maps.Keys(y.ends)) {
			sum.Write(fmt.Appendf(nil, "%d %+v\n", n, y.ends[n]))
		}
	}
	if got := hex.EncodeToString(sum.Sum(nil)); demo.Version != version || got != want {
		t.Errorf("version %s has the year %s, want version %s with %s: raise demo.Version and correct both here", demo.Version, got, version, want)
	}
}
