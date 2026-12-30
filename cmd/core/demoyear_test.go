package main

import (
	"fmt"
	"slices"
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
	in    ledger.Instrument
	buy   bool
	units kernel.Decimal
	limit kernel.Decimal
}

// sketchedYear plays the demo's history with the scripted agent over a book of its own: orders
// fill as the simulated broker fills them and the fief is valued at each close, with no gateway,
// no fees reserved and no gain swept out. It is there to try the script on many years of prices
// in a moment; what really happens the seed run finds out.
type sketchedYear struct {
	t      *testing.T
	terms  demo.FiefTerms
	days   []kernel.Date
	closes map[ledger.Instrument]map[kernel.Date]kernel.Decimal

	fief     demo.HistoryFief
	progress demo.HistoryProgress
	limit    kernel.Decimal
	cash     kernel.Decimal
	peak     kernel.Decimal
	units    map[ledger.Instrument]kernel.Decimal
	open     []yearOrder

	acts    []demo.HistoryAct
	fills   int
	refused *script.Plan
}

// newSketchedYear returns the year of the dataset made on today.
func newSketchedYear(t *testing.T, today kernel.Date) *sketchedYear {
	t.Helper()
	terms, err := demo.HistoryTerms(today)
	noErr(t, "the terms", err)
	goLive := demo.GoLive(today)
	prices, err := demo.Prices(yearSeed, goLive.AddDays(-7), today)
	noErr(t, "the prices", err)
	y := &sketchedYear{t: t, terms: terms, closes: map[ledger.Instrument]map[kernel.Date]kernel.Decimal{}, units: map[ledger.Instrument]kernel.Decimal{}}
	for _, in := range terms.Rules.Spec().Instruments {
		of := map[kernel.Date]kernel.Decimal{}
		for i := range prices {
			if prices[i].Instrument == in.String() {
				of[prices[i].Date] = prices[i].Close.Amount()
			}
		}
		y.closes[in] = of
	}
	for d := goLive; !d.After(today); d = d.AddDays(1) {
		if execution.SimulatedTradingDay(d) {
			y.days = append(y.days, d)
		}
	}
	return y
}

// play plays every day: what fills, what the fief is worth, what the owner does and what the agent
// sends.
func (y *sketchedYear) play() error {
	for n, day := range y.days {
		y.fill(day)
		y.check(n, day)
		step, next, err := y.progress.Next(n, &y.fief)
		if err != nil {
			return fmt.Errorf("on %s: %w", day, err)
		}
		y.progress = next
		if step != nil {
			y.acts = append(y.acts, step.Act)
			y.act(n, day, step)
		}
		if y.fief.State == fiefs.StateActive {
			if err := y.wake(n, day); err != nil {
				return fmt.Errorf("the agent on %s: %w", day, err)
			}
		}
	}
	return nil
}

// fill fills the open orders the day's close reaches.
func (y *sketchedYear) fill(day kernel.Date) {
	y.open = slices.DeleteFunc(y.open, func(o yearOrder) bool {
		at := y.closes[o.in][day]
		if (o.buy && at.Cmp(o.limit) > 0) || (!o.buy && at.Cmp(o.limit) < 0) {
			return false
		}
		y.trade(&o, at)
		return true
	})
}

// trade books the order at the price, with the broker's fee.
func (y *sketchedYear) trade(o *yearOrder, at kernel.Decimal) {
	_, fee, err := demo.AgentsTerms()
	noErr(y.t, "the fee", err)
	worth := o.units.Mul(at)
	if o.buy {
		y.cash, y.units[o.in] = y.cash.Sub(worth), y.units[o.in].Add(o.units)
	} else {
		y.cash, y.units[o.in] = y.cash.Add(worth), y.units[o.in].Sub(o.units)
	}
	y.cash = y.cash.Sub(fee.Amount())
	y.fills++
}

// check values the fief at the day's closes and suspends it at its drawdown limit.
func (y *sketchedYear) check(n int, day kernel.Date) {
	if y.fief.State != fiefs.StateActive {
		return
	}
	value := y.cash
	for in, units := range y.units {
		value = value.Add(units.Mul(y.closes[in][day]))
	}
	if value.Cmp(y.peak) > 0 {
		y.peak = value
	}
	hundred := kernel.NewDecimal(100, 0)
	if value.Mul(hundred).Cmp(y.peak.Mul(hundred.Sub(y.limit))) <= 0 {
		y.suspend(n, fiefs.SuspensionDrawdownLimit)
	}
}

// suspend suspends the fief, whose orders are cancelled.
func (y *sketchedYear) suspend(n int, why fiefs.Suspension) {
	y.fief, y.open = demo.HistoryFief{State: fiefs.StateSuspended, Suspension: why, SuspendedOn: n}, nil
}

// act does the owner's step.
func (y *sketchedYear) act(n int, day kernel.Date, s *demo.HistoryStep) {
	switch s.Act {
	case demo.ActOpen:
		y.cash = y.terms.Lease.Amount().Amount()
		y.peak, y.limit, y.fief = y.cash, y.terms.DrawdownLimit, demo.HistoryFief{State: fiefs.StateActive}
	case demo.ActNarrow:
		y.limit = kernel.NewDecimal(s.DrawdownLimit, 0)
		y.check(n, day)
	case demo.ActReapprove:
		y.limit, y.fief = y.terms.DrawdownLimit, demo.HistoryFief{State: fiefs.StateActive}
	case demo.ActKill:
		y.suspend(n, fiefs.SuspensionKill)
	case demo.ActTradeDirectly, demo.ActClearKill, demo.ActAutotrade:
	}
}

// wake has the agent send its intents of the day.
func (y *sketchedYear) wake(n int, day kernel.Date) error {
	cfg := &script.Config{Script: script.Trade}
	if demo.HistoryPlaysRefusals(n) {
		in, limit, err := demo.HistoryUnlisted()
		noErr(y.t, "the unlisted instrument", err)
		cfg = &script.Config{Script: script.Refusals, Unlisted: &script.Unlisted{Instrument: namedToAgent(in), LimitPrice: limit.Amount().String()}}
	}
	plan, err := script.Decide(cfg, y.view(day))
	if err != nil {
		return err //nolint:wrapcheck // play says of which day it is
	}
	if cfg.Script == script.Refusals {
		y.refused = &plan
		return nil
	}
	for _, in := range plan.Intents {
		y.takes(day, in)
	}
	return nil
}

// takes keeps the intent's order open, or fills it at once at the day's close.
func (y *sketchedYear) takes(day kernel.Date, in *openfief.NewIntent) {
	isin, err := ledger.ParseISIN(in.Instrument.GetIsin())
	noErr(y.t, "the ISIN", err)
	o := yearOrder{
		in: ledger.Instrument{ISIN: isin, Symbol: in.Instrument.GetSymbol()}, buy: in.Side == agentv1.Side_SIDE_BUY,
		units: decimal(y.t, in.Quantity), limit: decimal(y.t, in.LimitPrice.GetAmount()),
	}
	y.open = append(y.open, o)
	y.fill(day)
}

// view is what the core would tell the agent.
func (y *sketchedYear) view(day kernel.Date) *script.View {
	spec := y.terms.Rules.Spec()
	pln := func(d kernel.Decimal) *agentv1.Money { return &agentv1.Money{Amount: d.String(), Currency: "PLN"} }
	free := y.cash
	v := &script.View{WakeID: "wake-" + day.String(), At: time.Date(day.Year(), day.Month(), day.Day(), 18, 0, 0, 0, time.UTC), Due: true, ThesisVersion: 1}
	v.Fief = &agentv1.Fief{Lease: pln(y.terms.Lease.Amount().Amount()), Limits: &agentv1.FiefLimits{
		MaxBuy: pln(spec.MaxNotional.Amount()), ExpiresAt: timestamppb.New(spec.Expires), PriceBandPercent: spec.BandPercent.String(),
		RateLimit: &agentv1.RateLimit{MaxIntents: int32(spec.MaxIntents)}, //nolint:gosec // a small number of the demo's
		Sides:     []agentv1.Side{agentv1.Side_SIDE_BUY, agentv1.Side_SIDE_SELL},
	}}
	sold := map[ledger.Instrument]kernel.Decimal{}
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
