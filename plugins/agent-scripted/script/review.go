package script

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// Done is what a script knows of one wake once it has sent its intents, for its review.
type Done struct {
	// Events are what the wake said had happened.
	Events []*agentv1.WakeEvent
	// Last is the review the wake handed over, nil before the first.
	Last *agentv1.WrittenReview
	// Answers are the intents the core answered with in this wake.
	Answers []*agentv1.Intent
	// Open are the agent's intents that may still be filled now.
	Open []*agentv1.Intent
}

const (
	// The most a review names of each, so that it is within the contract's limits.
	saidChanges    = 10
	saidHoldings   = 30
	saidIntentions = 10
	sourceWake     = "what the wake said had happened (GetWake)"
)

// Review returns the review the script ends a wake with (D-298). No model writes it: it
// says what the script read and did in the wake and the rules it follows, and that it
// takes no view of the thesis.
func Review(name Name, v *View, d *Done) *agentv1.Review {
	out := &agentv1.Review{
		ThesisHolds: agentv1.ThesisHolds_THESIS_HOLDS_UNSURE,
		NearestInvalidation: "None is named. This agent is a script with no model: it reads no invalidation condition " +
			"and takes no view of the thesis.",
		Changes:    changes(v, d),
		Holdings:   holdings(name, v),
		Intentions: intentions(name, v, d),
	}
	return out
}

// changes are the facts of the wake, and the closes that are newer than the last review.
func changes(v *View, d *Done) []*agentv1.ReviewChange {
	var out []*agentv1.ReviewChange
	add := func(source, format string, args ...any) {
		out = append(out, &agentv1.ReviewChange{Change: fmt.Sprintf(format, args...), Sources: []string{source}})
	}
	if told := told(d.Events); told != "" {
		add(sourceWake, "This wake was told of %s.", told)
	}
	if len(d.Answers) == 0 {
		add("this script's own record of the wake", "The script has no answer to an intent from this wake.")
	} else {
		denied := 0
		for _, i := range d.Answers {
			if i.GetStatus() == agentv1.IntentStatus_INTENT_STATUS_REJECTED {
				denied++
			}
		}
		add("the core's answers to the intents (SubmitIntent)", "In this wake the core answered %d intents of the script's: %d taken, %d denied by a rule.",
			len(d.Answers), len(d.Answers)-denied, denied)
	}
	if n := len(v.Fief.GetHoldings()); n > saidHoldings {
		add("the fief (GetFief)", "The fief holds %d instruments, of which this review names %d.", n, saidHoldings)
	}
	return append(out, closes(v, d.Last, saidChanges-len(out))...)
}

// told says in words what the events were, each kind with how many.
func told(events []*agentv1.WakeEvent) string {
	words := map[agentv1.WakeEventKind]string{
		agentv1.WakeEventKind_WAKE_EVENT_KIND_FILLED:         "fills",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_OWNER_ANSWERED: "answers of the owner's",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_RULE_DENIED:    "denials by a rule",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_ACTIVATED:      "times the fief became active",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_SUSPENDED:      "suspensions of the fief",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_KILLED:         "kills",
		agentv1.WakeEventKind_WAKE_EVENT_KIND_PRICE_MOVED:    "price moves",
	}
	count := map[agentv1.WakeEventKind]int{}
	for _, e := range events {
		count[e.GetKind()]++
	}
	var said []string
	for kind := agentv1.WakeEventKind_WAKE_EVENT_KIND_FILLED; kind <= agentv1.WakeEventKind_WAKE_EVENT_KIND_PRICE_MOVED; kind++ {
		if n := count[kind]; n > 0 {
			said = append(said, fmt.Sprintf("%s: %d", words[kind], n))
		}
	}
	return strings.Join(said, ", ")
}

// closes names the latest close of each instrument that has one of the day of the last
// review or a later one, and of each before the first review, n of them at most.
func closes(v *View, last *agentv1.WrittenReview, n int) []*agentv1.ReviewChange {
	since := ""
	if last != nil {
		since = last.GetWrittenAt().AsTime().Format(time.DateOnly)
	}
	series := slices.Clone(v.Series)
	slices.SortFunc(series, func(a, b Series) int { return cmp.Compare(a.Instrument.GetSymbol(), b.Instrument.GetSymbol()) })
	var out []*agentv1.ReviewChange
	newer := 0
	for _, s := range series {
		if len(s.Closes) == 0 || s.Closes[len(s.Closes)-1].GetDate() < since {
			continue
		}
		newer++
		c := s.Closes[len(s.Closes)-1]
		out = append(out, &agentv1.ReviewChange{
			Change:  fmt.Sprintf("The latest close of %s is %s %s, of %s.", s.Instrument.GetSymbol(), c.GetClose().GetAmount(), c.GetClose().GetCurrency(), c.GetDate()),
			Sources: []string{fmt.Sprintf("the daily closes of %s %s (ListPrices)", s.Instrument.GetIsin(), s.Instrument.GetSymbol())},
		})
	}
	if newer > n && n > 0 {
		out = append(out[:n-1], &agentv1.ReviewChange{
			Change: fmt.Sprintf("%d more instruments have a close as new.", newer-n+1), Sources: []string{"the daily closes (ListPrices)"},
		})
	}
	return out[:max(0, min(len(out), n))]
}

// holdings says what the fief held when the wake began, and what the script does with it.
func holdings(name Name, v *View) []*agentv1.ReviewHolding {
	after := "This script doesn't mean to sell."
	switch name {
	case Trade:
		after = "The script sells it all once a close is at the average of the last 3 or above it."
		if !slices.Contains(v.Fief.GetLimits().GetSides(), agentv1.Side_SIDE_SELL) {
			after = "This fief doesn't let the script sell."
		}
	case Refusals:
		after = "The sales this script sends are meant to be denied."
	case Burst, Resting:
	}
	held := v.Fief.GetHoldings()[:min(len(v.Fief.GetHoldings()), saidHoldings)]
	out := make([]*agentv1.ReviewHolding, 0, len(held))
	for _, h := range held {
		out = append(out, &agentv1.ReviewHolding{
			Instrument: h.GetInstrument(),
			Reason: fmt.Sprintf("The fief held %s when the wake began, which cost %s %s without fees. The script keeps no record of why. %s",
				h.GetQuantity(), h.GetCost().GetAmount(), h.GetCost().GetCurrency(), after),
		})
	}
	return out
}

// intentions are the open intents with the price each waits for, then what the script's
// rules have it do next.
func intentions(name Name, v *View, d *Done) []*agentv1.ReviewIntention {
	var out []*agentv1.ReviewIntention
	add := func(what, waits string) {
		out = append(out, &agentv1.ReviewIntention{Intention: what, WaitsFor: waits})
	}
	var rules []*agentv1.ReviewIntention
	if m, err := read(v); err == nil && !m.expired() {
		rules = next(name, v)
	}
	room := saidIntentions - len(rules)
	for n, i := range d.Open {
		if n == room-1 && len(d.Open) > room {
			add(fmt.Sprintf("Wait for %d more open intents.", len(d.Open)-n), "Their limit prices.")
			break
		}
		side, bound := "buy", "or less"
		if i.GetSide() == agentv1.Side_SIDE_SELL {
			side, bound = "sell", "or more"
		}
		waits := fmt.Sprintf("A price of %s %s %s.", i.GetLimitPrice().GetAmount(), i.GetLimitPrice().GetCurrency(), bound)
		if i.GetStatus() == agentv1.IntentStatus_INTENT_STATUS_AWAITING_OWNER {
			waits = fmt.Sprintf("The owner's yes, then a price of %s %s %s.", i.GetLimitPrice().GetAmount(), i.GetLimitPrice().GetCurrency(), bound)
		}
		add(fmt.Sprintf("The open intent %s: %s %s %s.", i.GetId(), side, i.GetQuantity(), i.GetInstrument().GetSymbol()), waits)
	}
	return append(out, rules...)
}

// next is what the script does in later wakes, as its code has it. A fief whose scope has ended
// gets nothing from it.
func next(name Name, v *View) []*agentv1.ReviewIntention {
	var out []*agentv1.ReviewIntention
	add := func(what, waits string) {
		out = append(out, &agentv1.ReviewIntention{Intention: what, WaitsFor: waits})
	}
	switch name {
	case Trade:
		sides := v.Fief.GetLimits().GetSides()
		if slices.Contains(sides, agentv1.Side_SIDE_BUY) {
			add("Buy an instrument of the fief that it doesn't hold.",
				fmt.Sprintf("A close under the average of its last %d closes, once %d closes are known.", averageDays, knownDays))
		}
		if slices.Contains(sides, agentv1.Side_SIDE_SELL) && len(v.Fief.GetHoldings()) > 0 {
			add("Sell what the fief holds of an instrument.", fmt.Sprintf("A close at the average of its last %d closes or above it.", averageDays))
		}
	case Burst:
		add("Send 50 buys at once again.", "A wake for the schedule or for the fief becoming active.")
	case Refusals:
		add("Send again an intent for each rule that it can show being denied.", "A wake for the schedule or for the fief becoming active.")
	case Resting:
		add("Keep one buy open near the lower end of the price band.", "A wake for the schedule or for the fief becoming active, with no intent open.")
	}
	return out
}
