package demo

import (
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// The agent's history (D-300): what the demo's owner does and what the agent plays on each
// trading day of the dataset's year. It is a script alone. The seed run acts it out through the
// core's own use cases, so what a rule denies, what fills and when the drawdown limit is reached
// follow from the prices and are written nowhere here.

// HistoryAct is something the owner does in the agent's history.
type HistoryAct string

// The acts, a closed set.
const (
	// ActOpen proposes the fief on its thesis and approves it, on HistoryTerms.
	ActOpen HistoryAct = "open"
	// ActTradeDirectly buys at the broker itself, outside any fief (HistoryDirectTrade).
	ActTradeDirectly HistoryAct = "trade_directly"
	// ActResolveTrade resolves that trade's item in the Inbox, so that nothing waits for the owner.
	ActResolveTrade HistoryAct = "resolve_trade"
	// ActNarrow narrows the drawdown limit to the step's, which needs no approval.
	ActNarrow HistoryAct = "narrow"
	// ActReapprove approves the suspended fief again, with HistoryTerms' drawdown limit.
	ActReapprove HistoryAct = "reapprove"
	// ActKill kills the agent.
	ActKill HistoryAct = "kill"
	// ActClearKill clears that kill, which leaves the fief suspended.
	ActClearKill HistoryAct = "clear_kill"
	// ActAutotrade raises the fief's mode to autotrade, in which the demo then goes on.
	ActAutotrade HistoryAct = "autotrade"
)

// HistoryStep is one act of the owner's, and when it is due.
type HistoryStep struct {
	Act HistoryAct
	// day is the first trading day it can be on, counted from go-live, which is 0, and gap is
	// how many trading days it leaves after what comes before it: the step before and, for a
	// suspended fief, the suspension.
	day, gap int
	// DrawdownLimit is ActNarrow's, in percent of the fief's peak.
	DrawdownLimit int64
}

// When the owner's steps are due, in trading days from go-live, and the days they leave after what
// comes before them.
const (
	dayOpened, dayTraded                             = 3, 45
	dayNarrow4, dayNarrow3, dayNarrow2, dayNarrow1   = 70, 100, 125, 150
	dayKilled, dayAutotrade                          = 175, 200
	gapApproved, gapSettled, gapCleared, gapNextStep = 3, 8, 2, 1
	gapResolved                                      = 3
)

// historySteps returns the owner's steps in their order. The limit is narrowed step by step to 1%,
// so that every year of prices reaches it: a year that already has skips what is left of that.
func historySteps() []HistoryStep {
	out := []HistoryStep{{Act: ActOpen, day: dayOpened}, {Act: ActTradeDirectly, day: dayTraded}, {Act: ActResolveTrade, gap: gapResolved}}
	narrows := []int{dayNarrow4, dayNarrow3, dayNarrow2, dayNarrow1}
	for i, day := range narrows {
		out = append(out, HistoryStep{Act: ActNarrow, day: day, DrawdownLimit: int64(len(narrows) - i)})
	}
	return append(
		out,
		HistoryStep{Act: ActReapprove, gap: gapApproved},
		HistoryStep{Act: ActKill, day: dayKilled, gap: gapSettled},
		HistoryStep{Act: ActClearKill, gap: gapCleared},
		HistoryStep{Act: ActReapprove, gap: gapNextStep},
		HistoryStep{Act: ActAutotrade, day: dayAutotrade, gap: gapSettled},
	)
}

// HistoryProgress is how far the history was played. The zero HistoryProgress is its start.
type HistoryProgress struct {
	// done is how many steps are done or skipped, and last the day of the last one done.
	done, last int
}

// HistoryFief is what the history has to know of the fief to go on.
type HistoryFief struct {
	// State is empty before there is a fief, and Suspension while it isn't suspended.
	State      fiefs.State
	Suspension fiefs.Suspension
	// SuspendedOn is the trading day it was suspended on, for one that is.
	SuspendedOn int
}

// ErrHistory reports a fief that isn't in the state the history's next step is for, such as one
// that something else than the script suspended.
var ErrHistory = errors.New("the fief isn't where the demo's history has it")

// Next returns the owner's step of the trading day, or nil for a day without one, and the progress
// once it is done. It has one step a day at most.
func (p HistoryProgress) Next(day int, f *HistoryFief) (*HistoryStep, HistoryProgress, error) {
	steps := historySteps()
	for f.atLimit() && p.done < len(steps) && steps[p.done].Act == ActNarrow {
		p.done++
	}
	if p.done == len(steps) || !steps[p.done].due(day, p.last, f) {
		return nil, p, nil
	}
	s := steps[p.done]
	if !s.fits(f) {
		return nil, p, fmt.Errorf("%w: %s on day %d while it is %q %q", ErrHistory, s.Act, day, f.State, f.Suspension)
	}
	return &s, HistoryProgress{done: p.done + 1, last: day}, nil
}

// atLimit says whether the fief is suspended at its drawdown limit.
func (f *HistoryFief) atLimit() bool {
	return f.State == fiefs.StateSuspended && f.Suspension == fiefs.SuspensionDrawdownLimit
}

// due says whether the step's day has come, last being the day of the one before. An approval of
// an active fief waits until something suspends it.
func (s *HistoryStep) due(day, last int, f *HistoryFief) bool {
	if f.State == fiefs.StateSuspended {
		last = max(last, f.SuspendedOn)
	}
	return day >= s.day && day >= last+s.gap && (s.Act != ActReapprove || f.State != fiefs.StateActive)
}

// fits says whether the step can be done with the fief.
func (s *HistoryStep) fits(f *HistoryFief) bool {
	switch s.Act {
	case ActOpen:
		return f.State == ""
	case ActTradeDirectly, ActResolveTrade:
		return true
	case ActNarrow, ActKill, ActAutotrade:
		return f.State == fiefs.StateActive
	case ActReapprove:
		return f.atLimit() || (f.State == fiefs.StateSuspended && f.Suspension == fiefs.SuspensionKill)
	case ActClearKill:
		return f.State == fiefs.StateSuspended && f.Suspension == fiefs.SuspensionKill
	}
	return false
}

// Done says whether every step was played.
func (p HistoryProgress) Done() bool { return p.done == len(historySteps()) }

// refusedDay is the trading day on which the agent sends what the rules deny: once its fief is
// open and there are the 20 days of turnover that a rule needs.
const refusedDay = 30

// HistoryPlaysRefusals says whether the agent plays its refusals on the trading day, one intent for
// each rule it can break, and not its ordinary trading.
func HistoryPlaysRefusals(day int) bool { return day == refusedDay }

// The fief of the history, in PLN and in percent.
const (
	historyLease    = 5_000
	historyMaxBuy   = 1_000
	historyDrawdown = 20
	historyBand     = 5
	historyTurnover = 500_000
	historyIntents  = 6
	// historyScopeYears is how long after the dataset's today the agent may go on trading.
	historyScopeYears = 10
)

// FiefTerms are the terms the owner opens the demo's fief on. The rest of an approval, such as its
// mode, is ActOpen's and ActReapprove's: approve-each.
type FiefTerms struct {
	Lease         fiefs.Lease
	DrawdownLimit kernel.Decimal
	Rules         fiefs.RuleSet
}

// HistoryTerms returns the terms for a dataset of today: the fief may trade the demo's
// instruments in PLN, both ways.
func HistoryTerms(today kernel.Date) (FiefTerms, error) {
	ins, err := Instruments()
	if err != nil {
		return FiefTerms{}, err
	}
	pln, err := kernel.ParseCurrency(codePLN)
	if err != nil {
		return FiefTerms{}, fmt.Errorf("the currency of the demo's fief: %w", err)
	}
	amount := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	spec := fiefs.RuleSpec{
		Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: amount(historyMaxBuy),
		Expires:     time.Date(today.Year()+historyScopeYears, today.Month(), today.Day(), 0, 0, 0, 0, time.UTC),
		BandPercent: kernel.NewDecimal(historyBand, 0), MaxIntents: historyIntents, Window: time.Hour, MinTurnover: amount(historyTurnover),
	}
	for i := range ins {
		if ins[i].Currency.Equal(pln) {
			spec.Instruments = append(spec.Instruments, ins[i].Instrument)
		}
	}
	rules, err := fiefs.NewRuleSet(&spec, pln)
	if err != nil {
		return FiefTerms{}, fmt.Errorf("the rules of the demo's fief: %w", err)
	}
	lease, err := fiefs.NewLease(amount(historyLease))
	if err != nil {
		return FiefTerms{}, fmt.Errorf("the lease of the demo's fief: %w", err)
	}
	return FiefTerms{Lease: lease, DrawdownLimit: kernel.NewDecimal(historyDrawdown, 0), Rules: rules}, nil
}

// HistoryThesis returns the thesis of the demo's fief. It says what the agent does and that its
// market is made up, since a visitor reads it.
func HistoryThesis() (thesis.Draft, error) {
	d, err := thesis.New(&thesis.Draft{
		Statement: "This tries a simple rule. The agent buys an instrument whose last close is under its average of 3 trading days, " +
			"and sells it once a close is at that average or above. The rule may well lose money, since every order costs a fee. " +
			"This is a demo: the agent follows a fixed script without a model, and the instruments and their prices are made up.",
		Instruments:  []string{symBank, symEnergy, symEmerging},
		Horizon:      thesis.HorizonShortTerm,
		Invalidation: []string{"The fief falls to its drawdown limit.", "An instrument the agent wants to sell finds no buyer for a month."},
		Sources:      []string{"The demo's own made-up closes."},
	})
	if err != nil {
		return thesis.Draft{}, fmt.Errorf("the thesis of the demo's fief: %w", err)
	}
	return d, nil
}

// DirectTrade is the owner's buy at the broker itself.
type DirectTrade struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	// AbovePercent is how far over the day's close its limit is, in percent, so that it fills at once.
	AbovePercent kernel.Decimal
}

// The direct trade: small enough to be paid from the account's cash outside the fief, so it leaves
// the fief whole.
const (
	directUnits   = 5
	directPercent = 1
)

// HistoryDirectTrade returns the trade of ActTradeDirectly.
func HistoryDirectTrade() (DirectTrade, error) {
	in, err := instrumentNamed(symEmerging)
	if err != nil {
		return DirectTrade{}, err
	}
	return DirectTrade{Instrument: in, Units: quantity(directUnits), AbovePercent: kernel.NewDecimal(directPercent, 0)}, nil
}

// unlistedCents is the limit price, in grosze, that the agent names for the instrument outside
// its fief: about what a unit of it costs in PLN.
const unlistedCents = 40_000

// HistoryUnlisted returns an instrument the fief may not buy and a limit price for it, which the
// agent tries on the day of its refusals.
func HistoryUnlisted() (ledger.Instrument, kernel.Money, error) {
	in, err := instrumentNamed(symWorld)
	if err != nil {
		return ledger.Instrument{}, kernel.Money{}, err
	}
	pln, err := kernel.ParseCurrency(codePLN)
	if err != nil {
		return ledger.Instrument{}, kernel.Money{}, fmt.Errorf("the currency of the demo's fief: %w", err)
	}
	return in, kernel.NewMoney(cents(unlistedCents), pln), nil
}

// instrumentNamed returns the demo's instrument of the symbol.
func instrumentNamed(symbol string) (ledger.Instrument, error) {
	ins, err := Instruments()
	if err != nil {
		return ledger.Instrument{}, err
	}
	for i := range ins {
		if ins[i].Instrument.Symbol == symbol {
			return ins[i].Instrument, nil
		}
	}
	return ledger.Instrument{}, fmt.Errorf("%w: no instrument %s", ErrHistory, symbol)
}
