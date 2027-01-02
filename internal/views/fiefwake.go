package views

import (
	"maps"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// FiefWakeEnd is how a wake of a fief's agent stands or ended, and so why one without a review has none.
type FiefWakeEnd string

// The ends, a closed set.
const (
	// FiefWakeAtWork: it hasn't ended.
	FiefWakeAtWork FiefWakeEnd = "at_work"
	// FiefWakeEnded: the agent ended it.
	FiefWakeEnded FiefWakeEnd = "ended"
	// FiefWakeAgentStopped: the agent ended in an error.
	FiefWakeAgentStopped FiefWakeEnd = "agent_stopped"
	// FiefWakeTimedOut: the agent ran past the time a wake may take.
	FiefWakeTimedOut FiefWakeEnd = "timed_out"
	// FiefWakeKilled: a kill stopped it.
	FiefWakeKilled FiefWakeEnd = "killed"
	// FiefWakeNotKnown: what is stored doesn't say which of these, if any.
	FiefWakeNotKnown FiefWakeEnd = "not_known"
)

// EndOfFiefWake says how a wake stands from the words its record keeps: its state, why it failed and what
// was in its way. A wake that is forgotten keeps none, and one whose agent never started, whose core stopped
// or was lost, or that something else than a kill was in the way of, is none of the ends named: never a guess.
func EndOfFiefWake(state, failure, block string) FiefWakeEnd {
	switch state {
	case "recorded", "running":
		return FiefWakeAtWork
	case "done":
		return FiefWakeEnded
	case "timed_out":
		return FiefWakeTimedOut
	case "failed":
		switch {
		case failure == "agent":
			return FiefWakeAgentStopped
		case failure == "blocked" && block == "kill":
			return FiefWakeKilled
		}
	}
	return FiefWakeNotKnown
}

// FiefWake is a wake of a fief's agent, as the fief's page lists it (D-298).
type FiefWake struct {
	// ID is what the wake is named by. Number is the core's own for it, which is one sequence for the whole
	// install and is given to nobody.
	ID     string
	Number int64
	Began  time.Time
	// Cause and Events are why the agent was woken: the orchestration context's words, as State, Failure
	// and Block are.
	Cause                 string
	Events                []string
	State, Failure, Block string
	Reviewed              bool
	// Forgotten says that only its review is left of it: that the list has it tells that it has one.
	Forgotten bool
	End       FiefWakeEnd
	Intents   FiefIntentCounts
	// Withheld says that the caller has no thesis grant for the fief (D-297), and is told neither why the
	// agent was woken, nor how the wake ended, nor whether it has a review.
	Withheld bool
}

// ForReader returns what of w is given to a reader. With the thesis grant it is all of it. Without, it is
// what the account's grant shows of the agent's doings already: when, and what became of its intents. It
// names each field that is given, so a new field is withheld until it is added here.
func (w *FiefWake) ForReader(thesis bool) FiefWake {
	if thesis {
		return *w
	}
	return FiefWake{ID: w.ID, Number: w.Number, Began: w.Began, Intents: w.Intents, Withheld: true}
}

// FiefIntentCounts are what became of the intents sent in a wake.
type FiefIntentCounts struct {
	Allowed, Denied, Unreadable int
}

// FiefWakePlan is when a fief's agent is woken again, as far as the core says.
type FiefWakePlan struct {
	// Next is when the next scheduled wake is due, zero when that can't be told.
	Next time.Time
	// EventWakes is how many wakes a day events may cause, 0 for a fief that none are planned for.
	EventWakes int
	// AgentsOn says whether agents are switched on, nil when that can't be told.
	AgentsOn *bool
}

// FiefReview is what a fief's agent wrote of it in a wake (D-298). Every text is the agent's and untrusted.
type FiefReview struct {
	Written        time.Time
	ThesisVersion  int
	Holds, Nearest string
	Changes        []FiefReviewChange
	Holdings       []FiefReviewHolding
	Intentions     []FiefReviewIntention
	// LooksAgain is the day it expects to look again, as 2026-03-02, empty when it didn't know.
	LooksAgain string
	// Records are the core's own figures of the fief as it was written (D-320), nil when none were kept.
	Records *FiefReviewRecords
	// Proposal is the text the agent proposes for its thesis, nil when it proposes none (D-301). The
	// thesis version it was written under is ThesisVersion.
	Proposal *FiefThesisProposal
}

// FiefThesisProposal is a text an agent proposes for its thesis, and why. Every text is the agent's and
// untrusted.
type FiefThesisProposal struct {
	Statement    string
	Instruments  []string
	Horizon      string
	Invalidation []string
	Sources      []string
	Why          string
	// AcceptedAs is the version of the thesis the owner accepted it as, 0 while they haven't.
	AcceptedAs int
}

// FiefReviewRecords are the figures of a fief that are stored with its agent's review. Each that isn't
// known has why.
type FiefReviewRecords struct {
	Value         *FiefRecordedValue
	Fall          *kernel.Decimal
	DrawdownLimit *kernel.Decimal
	Holdings      []FiefHolding
	// Why each isn't known, nil for one that is; a DrawdownLimit that is nil with no reason is one the
	// fief had none of.
	ValueUnknown, FallUnknown, LimitUnknown, HoldingsUnknown *FiefValueUnknown
}

// FiefRecordedValue is a fief's value by the latest prices there were, with its peak then.
type FiefRecordedValue struct {
	Value, Peak kernel.Money
	// PricedOn is the day of the oldest price behind it, zero for a fief that held only cash; ByOldPrices
	// says that one was too old for the value to raise the peak.
	PricedOn    kernel.Date
	ByOldPrices bool
}

// FiefReviewChange is something that changed, and where the agent has it from.
type FiefReviewChange struct {
	Change  string
	Sources []string
}

// FiefReviewHolding is why the fief holds an instrument. The agent names it by its ISIN, and everything else
// of Instrument is from the core's records: never the agent's symbol.
type FiefReviewHolding struct {
	Instrument FiefNamedInstrument
	Reason     string
}

// FiefReviewIntention is something the agent intends, and what it waits for.
type FiefReviewIntention struct {
	Intention, WaitsFor string
}

// FiefNamedInstrument is an instrument by its ISIN with what the core calls it. Recorded is false when the
// core has no record of the ISIN to name it from.
type FiefNamedInstrument struct {
	ISIN, Symbol, Name string
	Recorded           bool
}

// FiefRecordedSymbols returns the symbol of each instrument that the fief's own records name: what it may
// trade, holds and has reserved, over what traded has for the ISIN of its intents.
func FiefRecordedSymbols(f *Fief, traded map[string]string) map[string]string {
	out := map[string]string{}
	add := func(in ledger.Instrument) {
		isin := in.ISIN.String()
		if in.Symbol != "" && in.Symbol != isin {
			out[isin] = in.Symbol
		} else if _, there := out[isin]; !there {
			out[isin] = ""
		}
	}
	maps.Copy(out, traded)
	for i := range f.Reservations {
		add(f.Reservations[i].Instrument)
	}
	for _, t := range f.Tradable {
		add(t.Instrument)
	}
	for i := range f.Holdings {
		add(f.Holdings[i].Instrument)
	}
	return out
}

// NameFiefInstrument names the instrument with the ISIN from the symbols of the fief's records and the display
// names (D-197). An ISIN that is only another account's has a display name too, and the agent picks the ISINs
// of its review: so a display name alone, without a record of the fief's, counts only for the owner.
func NameFiefInstrument(isin string, symbols map[string]string, names map[ledger.ISIN]string, owner bool) FiefNamedInstrument {
	out := FiefNamedInstrument{ISIN: isin}
	symbol, ofFief := symbols[isin]
	if !ofFief && !owner {
		return out
	}
	parsed, _ := ledger.ParseISIN(isin) //nolint:errcheck // what doesn't read has no display name
	name, named := names[parsed]
	out.Symbol, out.Name, out.Recorded = symbol, name, ofFief || named
	return out
}

// FiefSpan is what the core recorded of a fief in a span of time, each list the latest first.
type FiefSpan struct {
	// History are the entries of the fief's history: its changes of state, a suspension and a kill among
	// them, the decisions on its terms and its breaches.
	History []FiefHistoryEntry
	// Filled are the fills booked, Ended the orders that ended, and Denied the intents a rule denied.
	Filled        []FiefSpanFill
	Ended, Denied []FiefOrder
	// More says that one of the lists had more than it holds.
	More bool
}

// FiefSpanFill is a fill with its order.
type FiefSpanFill struct {
	Order FiefOrder
	Fill  FiefFill
}

// FiefHappened is what became of a fief's intents in a span: the orders it names, each once, and which of them
// were denied, ended or filled.
type FiefHappened struct {
	Orders        []FiefOrder
	Denied, Ended []string
	Filled        []FiefFillRef
}

// FiefFillRef names a fill of an order.
type FiefFillRef struct{ Order, Fill string }

// NewFiefSpan returns the span of history and what happened, each list cut to limit. A name of happened that
// none of its orders has is left out.
func NewFiefSpan(history []FiefHistoryEntry, happened *FiefHappened, limit int) FiefSpan {
	var out FiefSpan
	cut := func(n int) int {
		if n > limit {
			out.More = true
		}
		return min(n, limit)
	}
	out.History = history[:cut(len(history))]
	order := func(id string) (FiefOrder, bool) {
		at := slices.IndexFunc(happened.Orders, func(o FiefOrder) bool { return o.ID == id })
		if at < 0 {
			return FiefOrder{}, false
		}
		return happened.Orders[at], true
	}
	for _, id := range happened.Denied[:cut(len(happened.Denied))] {
		if o, ok := order(id); ok {
			out.Denied = append(out.Denied, o)
		}
	}
	for _, id := range happened.Ended[:cut(len(happened.Ended))] {
		if o, ok := order(id); ok {
			out.Ended = append(out.Ended, o)
		}
	}
	for _, ref := range happened.Filled[:cut(len(happened.Filled))] {
		o, ok := order(ref.Order)
		if !ok {
			continue
		}
		if at := slices.IndexFunc(o.Fills, func(f FiefFill) bool { return f.ID == ref.Fill }); at >= 0 {
			out.Filled = append(out.Filled, FiefSpanFill{Order: o, Fill: o.Fills[at]})
		}
	}
	return out
}

// ForReader returns what of s is given to somebody else than the owner who may view the fief's account, as
// its history and its orders are.
func (s *FiefSpan) ForReader() FiefSpan {
	out := FiefSpan{More: s.More}
	for i := range s.History {
		out.History = append(out.History, s.History[i].ForReader())
	}
	for i := range s.Filled {
		fill := s.Filled[i].Fill
		fill.ID = ""
		out.Filled = append(out.Filled, FiefSpanFill{Order: s.Filled[i].Order.ForReader(), Fill: fill})
	}
	for i := range s.Ended {
		out.Ended = append(out.Ended, s.Ended[i].ForReader())
	}
	for i := range s.Denied {
		out.Denied = append(out.Denied, s.Denied[i].ForReader())
	}
	return out
}

// FiefWakeReview is what an order's marker says of the review of the wake that sent it.
type FiefWakeReview string

// The markers, a closed set; empty for an order no wake sent.
const (
	FiefWakeReviewWritten  FiefWakeReview = "written"
	FiefWakeReviewNone     FiefWakeReview = "none"
	FiefWakeReviewWithheld FiefWakeReview = "withheld"
)

// MarkFiefOrders marks each order that a wake sent with the wake and whether it has a review, from the wakes
// the store has of those numbers. One it has none of is forgotten and left no review. Without the thesis grant
// nobody is told whether there is one, and a forgotten wake isn't named: it is kept by a review alone.
func MarkFiefOrders(orders []FiefOrder, wakes []FiefWake, thesis bool) {
	for i := range orders {
		o := &orders[i]
		if o.Wake == 0 {
			continue
		}
		var w FiefWake
		if at := slices.IndexFunc(wakes, func(w FiefWake) bool { return w.Number == o.Wake }); at >= 0 {
			w = wakes[at]
		}
		switch {
		case !thesis:
			o.Review = FiefWakeReviewWithheld
			if !w.Forgotten {
				o.WakeID = w.ID
			}
		case w.Reviewed:
			o.Review, o.WakeID = FiefWakeReviewWritten, w.ID
		default:
			o.Review, o.WakeID = FiefWakeReviewNone, w.ID
		}
	}
}
