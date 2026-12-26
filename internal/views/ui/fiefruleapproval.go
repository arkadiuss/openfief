package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// ruleChangeWords puts a looser rule set in words.
func ruleChangeWords(subject string, c *approvals.RuleChange) (ApprovalWords, error) {
	if c.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	mode, modeErr := modeWords(c.Mode)
	rules, listed, rulesErr := ruleFacts(&c.Rules)
	if err := errors.Join(modeErr, rulesErr); err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Loosen the rules of a fief", About: c.Fief,
		Facts:       append(append(fiefFacts(c.Agent, c.Sleeve, thesisReadLabel, &c.Thesis, c.Account), ApprovalFact{modeLabel, mode}), rules...),
		Instruments: listed,
		Does: "The new rules hold at once for every order that is checked from then on, one that already waits included. " +
			"If the fief's rules or its mode are others by then, nothing changes.",
	}, nil
}

// The labels of a rule set's instruments. The list and the largest order are about what an agent
// buys, and never about the sale of what its fief holds.
const (
	mayBuyLabel   = "Instrument it may buy"
	noLongerLabel = "Instrument it may no longer buy"
)

// ruleFacts say every instrument a fief may buy and every parameter of its pre-trade
// rules, and what they were where they change. They return the instruments the fief may
// buy as well.
func ruleFacts(r *approvals.Rules) ([]ApprovalFact, []approvals.Listed, error) {
	if r.Change == "" {
		now, err := approvals.ReadRuleSet(r.Now)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: its rules: %w", errUnreadableApproval, err)
		}
		return append(listedFacts(nil, now.Instruments), parameterFacts(&now, func(_, to string) string { return to }, &now)...), now.Instruments, nil
	}
	seen, to, err := approvals.ReadRuleChange(r.Change)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: its new rules: %w", errUnreadableApproval, err)
	}
	decided := ApprovalFact{"Its rules so far", "Version " + strconv.Itoa(seen) + " of them, which you saw"}
	if r.Now == "" {
		decided.Value = "None that hold, so its agent can send no orders"
		if seen > 0 {
			decided.Value += ". Version " + strconv.Itoa(seen) + " of them holds no longer or can't be read"
		}
		return append(append([]ApprovalFact{decided}, listedFacts(nil, to.Instruments)...), parameterFacts(&to, func(_, to string) string { return to }, &to)...), to.Instruments, nil
	}
	was, err := approvals.ReadRuleSet(r.Now)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: its rules: %w", errUnreadableApproval, err)
	}
	return append(append([]ApprovalFact{decided}, listedFacts(was.Instruments, to.Instruments)...), parameterFacts(&was, changedWords, &to)...), to.Instruments, nil
}

// listedFacts name each instrument of to, whole, saying which were not among was, and
// each of was that is gone. For a fief without rules before, was is empty.
func listedFacts(was, to []approvals.Listed) []ApprovalFact {
	out := make([]ApprovalFact, 0, len(was)+len(to))
	name := func(l approvals.Listed) string { return instrumentWords(l.ISIN, approvals.Quote(l.Symbol)) }
	for _, l := range to {
		words := name(l)
		if len(was) > 0 {
			before := ". Before: not allowed"
			if slices.Contains(was, l) {
				before = " (as before)"
			}
			words += before
		}
		out = append(out, ApprovalFact{mayBuyLabel, words})
	}
	for _, l := range was {
		if !slices.Contains(to, l) {
			out = append(out, ApprovalFact{noLongerLabel, name(l)})
		}
	}
	return out
}

// parameterFacts say each parameter of to but its instruments, put with was's by change.
func parameterFacts(was *approvals.RuleSet, change func(was, to string) string, to *approvals.RuleSet) []ApprovalFact {
	parameters := []struct {
		label string
		says  func(*approvals.RuleSet) string
	}{
		{"Sides", func(r *approvals.RuleSet) string { return sidesWords(r.Sides) }},
		{"Largest purchase", func(r *approvals.RuleSet) string { return amountWords(r.MaxNotional) + " at its limit price" }},
		{"The rules end", func(r *approvals.RuleSet) string {
			return r.Expires.Format("2006-01-02 15:04:05") + " UTC: from then on its agent can send no orders"
		}},
		{"Limit price", func(r *approvals.RuleSet) string { return "At most " + r.BandPercent + "% from the latest quote" }},
		{"Order rate", func(r *approvals.RuleSet) string {
			return "At most " + countWords(r.MaxIntents, "order", "orders") + " in " + windowWords(r.Window)
		}},
		{"Turnover of an instrument", func(r *approvals.RuleSet) string { return turnoverWords(r.MinTurnover) }},
	}
	out := make([]ApprovalFact, 0, len(parameters))
	for _, p := range parameters {
		out = append(out, ApprovalFact{p.label, change(p.says(was), p.says(to))})
	}
	return out
}

func sidesWords(sides []string) string {
	if len(sides) == 1 {
		return "Its agent can only " + sides[0]
	}
	return "Its agent can " + strings.Join(sides, " and ")
}

// windowWords says the window of a rate in the largest unit that it is a whole number of.
func windowWords(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return countWords(int(d/time.Hour), "hour", "hours")
	case d%time.Minute == 0:
		return countWords(int(d/time.Minute), "minute", "minutes")
	}
	return countWords(int(d/time.Second), "second", "seconds")
}

func turnoverWords(least approvals.Amount) string {
	if least.Amount == "0" {
		return "Not looked at: you set the least at 0 " + least.Currency
	}
	return "At least " + amountWords(least) + " a day on average over the last 20 trading days"
}
