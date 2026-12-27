package ui

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// settingsChangeWords puts looser settings in words.
func settingsChangeWords(subject string, c *approvals.SettingsChange) (ApprovalWords, error) {
	if c.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	mode, modeErr := modeWords(c.Mode)
	was, wasErr := gainsWords(c.Was.Gains, c.Was.Ceiling)
	to, toErr := gainsWords(c.To.Gains, c.To.Ceiling)
	money, moneyErr := atStakeWords(c.Lease, c.Was.Ceiling)
	narrower, limitErr := narrowerLimit(&c.Was, &c.To)
	if err := errors.Join(modeErr, wasErr, toErr, moneyErr, limitErr); err != nil {
		return ApprovalWords{}, err
	}
	does := "The new settings hold at once. If the fief's settings, its mode or the money it has are others by then, nothing changes."
	if narrower {
		does += " If the fief is as far below its highest value as the new drawdown limit by then, it is suspended at once, and nothing is sold by itself."
	}
	return ApprovalWords{
		Asks: "Change what becomes of a fief's gains and losses", About: c.Fief,
		Facts: append(fiefFacts(c.Agent, c.Sleeve, thesisReadLabel, &c.Thesis, c.Account),
			ApprovalFact{"Money it has now", money},
			ApprovalFact{modeLabel, mode},
			ApprovalFact{gainsLabel, changedWords(was, to)},
			ApprovalFact{limitLabel, changedWords(limitWords(c.Was.DrawdownLimit), limitWords(c.To.DrawdownLimit))},
		),
		Does: does,
	}, nil
}

// limitWords says a drawdown limit.
func limitWords(percent string) string { return percent + "% below its highest value" }

// narrowerLimit says whether the drawdown limit of to is narrower than that of was.
func narrowerLimit(was, to *approvals.Settings) (bool, error) {
	from, fromErr := kernel.ParseDecimal(was.DrawdownLimit)
	next, nextErr := kernel.ParseDecimal(to.DrawdownLimit)
	if fromErr != nil || nextErr != nil {
		return false, fmt.Errorf("%w: a drawdown limit is no number", errUnreadableApproval)
	}
	return next.Cmp(from) < 0, nil
}
