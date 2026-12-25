package ui

import (
	"errors"
	"fmt"
	"strconv"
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
	worth, worthErr := worthWords(&r.Worth)
	if err := errors.Join(causeErr, toErr, worthErr); err != nil {
		return ApprovalWords{}, err
	}
	facts := append(fiefFacts(r.Agent, r.Sleeve, &r.Thesis, r.Account),
		ApprovalFact{"Suspended because", cause},
		ApprovalFact{"Which suspension", suspensionWords(&r.Suspension)},
		ApprovalFact{"Lease", amountWords(r.Lease)},
	)
	facts = append(append(facts, to...), worth, ApprovalFact{"Top-up", topUpWords(r.TopUp)}, ApprovalFact{"Exit-fee reserve", restoreWords(r)})
	byHand, err := byHandFacts(r)
	if err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Make a suspended fief active again", About: r.Fief,
		Facts: append(facts, byHand...),
		Does: "The fief is active again at once, and its agent can act in the mode above. If anything about the fief changed since you were asked, " +
			"or you settled more by hand, nothing happens and you can ask again. The drawdown limit is compared with what the fief is worth when you sign.",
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
		countWords(s.Breaches, "breach", "breaches") + " and " + countWords(s.Differences, "confirmed difference", "confirmed differences") + " with the broker"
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
		{"Drawdown limit", changedWords(was.DrawdownLimit+"% below its highest value", to.DrawdownLimit+"% below its highest value")},
	}, nil
}

// changedWords says to, and was where that is something else.
func changedWords(was, to string) string {
	if was == to {
		return to + " (as before)"
	}
	return to + ". Before: " + was
}

// worthWords says what the fief was worth when the owner was asked.
func worthWords(w *approvals.Worth) (ApprovalFact, error) {
	at, err := time.Parse(time.RFC3339, w.At)
	if err != nil {
		return ApprovalFact{}, fmt.Errorf("%w: a time", errUnreadableApproval)
	}
	return ApprovalFact{
		"Worth as of " + at.UTC().Format("2006-01-02 15:04:05") + " UTC",
		amountWords(w.Value) + ", which is " + w.Fall + "% below its highest value, " + amountWords(w.Peak) + ". It may be another when you sign",
	}, nil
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
			", settled with " + o.Filled + " units filled. The agent's name for it: " + o.Intent})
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
