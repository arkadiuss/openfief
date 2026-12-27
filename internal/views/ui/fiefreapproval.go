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

// reapprovalWords puts making a suspended fief active again in words. What an agent or a
// broker chose stays in its quotation marks, so it never reads as the page's own.
func reapprovalWords(subject string, r *approvals.Reapproval) (ApprovalWords, error) {
	if r.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	cause, causeErr := causeWords(r.Suspension.Cause)
	to, toErr := autonomyFacts(&r.Was, &r.To)
	standing, standingErr := standingFacts(&r.Suspension)
	rules, listed, rulesErr := ruleFacts(&r.Rules)
	of, ofErr := leasedFacts(r.Agent, &r.Plugin, r.Sleeve, thesisReadLabel, &r.Thesis, r.Account)
	if err := errors.Join(causeErr, toErr, standingErr, rulesErr, ofErr); err != nil {
		return ApprovalWords{}, err
	}
	facts := slices.Concat(of, []ApprovalFact{
		{"Suspended because", cause},
		{"Which suspension", suspensionWords(&r.Suspension)},
	})
	facts = append(append(facts, standing...), ApprovalFact{"Lease", amountWords(r.Lease)})
	facts = append(append(append(facts, to...), rules...), worthFact(&r.Worth), ApprovalFact{"Top-up", topUpWords(r.TopUp)}, ApprovalFact{"Exit-fee reserve", restoreWords(r)})
	byHand, err := byHandFacts(r)
	if err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Make a suspended fief active again", About: r.Fief, WorthOf: r.Fief,
		Facts: append(facts, byHand...), Instruments: listed,
		Does: "The fief is active again at once, and its agent can act in the mode and by the rules above. If anything about the fief changed since you were asked, " +
			"its differences with the broker included, or you settled more by hand, nothing happens and you can ask again. The drawdown limit is compared with what the fief is worth when you sign.",
	}, nil
}

// causeWords says why a fief is suspended.
func causeWords(cause string) (string, error) {
	switch cause {
	case "kill":
		return "You killed it, or what it belongs to", nil
	case "lease_breach":
		return "It broke the limits of its lease", nil
	case "drawdown_limit":
		return "It fell to its drawdown limit", nil
	case "reconciliation_mismatch":
		return "Its books and the broker's report didn't match", nil
	}
	return "", fmt.Errorf("%w: an unknown cause of a suspension", errUnreadableApproval)
}

// suspensionWords says which suspension it is.
func suspensionWords(s *approvals.Suspension) string {
	return "As the fief stood after change " + strconv.FormatInt(s.Change, 10) + " of it. In all its time it had " +
		countWords(s.Breaches, "breach", "breaches") + " and " + countWords(s.Differences, "confirmed difference", "confirmed differences") + " with the broker. " +
		"Kills of its agent, its sleeve or everything so far: " + strconv.Itoa(s.Kills)
}

// standingLabel names a difference that is still there.
const standingLabel = "Still differs from the broker"

// standingFacts say when the books were last compared with the broker and name each confirmed
// difference that this comparison still found.
func standingFacts(s *approvals.Suspension) ([]ApprovalFact, error) {
	const comparedLabel = "Last compared with the broker"
	if s.Compared == "" {
		return []ApprovalFact{
			{comparedLabel, "Never in full"},
			{standingLabel, "Not known, since no comparison was ever complete"},
		}, nil
	}
	at, err := time.Parse(time.RFC3339, s.Compared)
	if err != nil {
		return nil, fmt.Errorf("%w: a comparison at no time", errUnreadableApproval)
	}
	out := []ApprovalFact{{comparedLabel, "In full on " + exactly(at) + ", the last time before you were asked"}}
	if len(s.Standing) == 0 {
		return append(out, ApprovalFact{standingLabel, "Nothing, as of that comparison"}), nil
	}
	for i := range s.Standing {
		d := &s.Standing[i]
		what := differenceWords(d.Kind)
		if what == "" {
			return nil, fmt.Errorf("%w: an unknown kind of difference", errUnreadableApproval)
		}
		// A quoted text of nothing is no name.
		if d.ISIN != "" || d.Symbol != `""` {
			what += ". Instrument: " + instrumentWords(d.ISIN, d.Symbol)
		}
		if d.Intent != `""` {
			what += ". The order's ID, which begins with the agent's name for it: " + d.Intent
		}
		if d.Order != `""` {
			what += ". The broker's name for the order: " + d.Order
		}
		out = append(out, ApprovalFact{standingLabel, what + sentWords(d) + shortWords(d)})
	}
	return out, nil
}

// differenceWords says what a kind of difference is, empty for one it doesn't know.
func differenceWords(kind string) string {
	return map[string]string{
		"unreported_fill": "The broker filled more of an order than is booked",
		"missing_fill":    "The broker confirmed more of an order filled than it reported",
		"unreported_end":  "The broker is done with an order that is open here",
		"overbooked":      "More of an order is booked than the broker says it filled",
		"unknown_order":   "The broker doesn't know an order that is open here",
		"still_open":      "An order is open at the broker that isn't open here",
		"other_terms":     "An order isn't at the broker what was sent",
		"duplicate_order": "The broker has two orders where one was sent",
		"missing_units":   "The account holds less of an instrument than its fiefs do",
		"missing_cash":    "The account has less cash than its fiefs still have to spend",
	}[kind]
}

// sentWords says what the order was sent as, empty for a difference that isn't in the order.
func sentWords(d *approvals.Difference) string {
	out := ""
	if d.Units != "" {
		out = ". Sent for " + d.Units + " units"
	}
	if d.Limit != nil {
		out += ". Sent with a limit of " + amountWords(*d.Limit)
	}
	return out
}

// shortWords says by how much the broker's figure differs from the books', empty when no
// amount says what differs.
func shortWords(d *approvals.Difference) string {
	if d.Short == "" {
		return ""
	}
	unit := " units"
	if d.Currency != "" {
		unit = " " + d.Currency
	}
	if more, isMore := strings.CutPrefix(d.Short, "-"); isMore {
		return ". The broker has " + more + unit + " more than the books"
	}
	return ". The broker has " + d.Short + unit + " less than the books"
}

func countWords(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// autonomyFacts say what the fief is active again with, and what it had where that is
// something else.
func autonomyFacts(was, to *approvals.Autonomy) ([]ApprovalFact, error) {
	modeWas, err1 := modeWords(was.Mode)
	modeTo, err2 := modeWords(to.Mode)
	gainsWas, err3 := gainsWords(was.Gains, was.Ceiling)
	gainsTo, err4 := gainsWords(to.Gains, to.Ceiling)
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return nil, err
	}
	return []ApprovalFact{
		{modeLabel, changedWords(modeWas, modeTo)},
		{gainsLabel, changedWords(gainsWas, gainsTo)},
		{limitLabel, changedWords(was.DrawdownLimit+"% below its highest value", to.DrawdownLimit+"% below its highest value")},
	}, nil
}

// changedWords says to, and was where that is something else.
func changedWords(was, to string) string {
	if was == to {
		return to + " (as before)"
	}
	return to + ". Before: " + was
}

// worthFact says what the fief was worth when the owner was asked, and how old the prices
// behind it were then.
func worthFact(w *approvals.Worth) ApprovalFact {
	by := "It held nothing, so no price is behind it"
	if w.Oldest != "" {
		by = "The oldest price behind it is the close of " + w.Oldest
	}
	return ApprovalFact{
		"Worth when you were asked",
		amountWords(w.Value) + ", which is " + w.Fall + "% below its highest value, " + amountWords(w.Peak) + ". " + by + ". It may be another when you sign",
	}
}

func topUpWords(a *approvals.Amount) string {
	if a == nil {
		return "None"
	}
	return "Up to " + amountWords(*a) + " from the sleeve: as much of it as the lease lacks, and the rest stays in the sleeve"
}

func restoreWords(r *approvals.Reapproval) string {
	if r.RestoreExitReserve {
		return "Restored for each holding that lacks it, from what the fief has available"
	}
	if r.TopUp != nil {
		return "Not asked for by itself, but a top-up restores it"
	}
	return "Stays as it is"
}

// byHandFacts name everything the owner settled by hand since the approval before.
func byHandFacts(r *approvals.Reapproval) ([]ApprovalFact, error) {
	if len(r.SettledOrders)+len(r.AnsweredFills) == 0 {
		return []ApprovalFact{{"Settled by hand", "Nothing"}}, nil
	}
	out := make([]ApprovalFact, 0, len(r.SettledOrders)+len(r.AnsweredFills))
	for i := range r.SettledOrders {
		o := &r.SettledOrders[i]
		side, err := sideWords(o.Side)
		if err != nil {
			return nil, err
		}
		out = append(out, ApprovalFact{"Order you settled by hand", side + " " + o.Units + " units of " + instrumentWords(o.ISIN, o.Symbol) + " at a limit of " + amountWords(o.Limit) +
			", settled with " + o.Filled + " units filled. Its ID, which begins with the agent's name for it: " + o.Intent})
	}
	for i := range r.AnsweredFills {
		f := &r.AnsweredFills[i]
		side, err := sideWords(f.Side)
		if err != nil {
			return nil, err
		}
		out = append(out, ApprovalFact{"Fill you said isn't the fief's", side + " " + f.Units + " units of " + instrumentWords(f.ISIN, f.Symbol) + " at " + amountWords(f.Price) +
			". The broker's names, for the fill: " + f.Fill + ", its order: " + f.Order + ", the account: " + f.Account})
	}
	return out, nil
}

func sideWords(side string) (string, error) {
	switch side {
	case "buy":
		return "Buy", nil
	case "sell":
		return "Sell", nil
	case "":
		return "Buy or sell, which the broker didn't say,", nil
	}
	return "", fmt.Errorf("%w: an unknown side", errUnreadableApproval)
}

// instrumentWords says an instrument by its ISIN and its quoted symbol.
func instrumentWords(isin, symbol string) string {
	if isin == "" {
		return "an instrument the broker didn't name (symbol: " + symbol + ")"
	}
	return isin + " (" + symbol + ")"
}
