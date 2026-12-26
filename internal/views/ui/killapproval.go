package ui

import (
	"fmt"
	"strconv"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// killClearWords puts the clearing of a kill in words.
func killClearWords(subject string, k *approvals.KillClear) (ApprovalWords, error) {
	number := strconv.FormatInt(k.Kill, 10)
	if subject != "kill-"+number {
		return ApprovalWords{}, errOtherKill
	}
	since, err := approvals.ReadMoment(k.Since)
	if err != nil {
		return ApprovalWords{}, fmt.Errorf("%w: since when the kill stands: %w", errUnreadableApproval, err)
	}
	about := map[string]string{
		approvals.KillOfEverything: "every fief",
		approvals.KillOfSleeve:     "every fief of the sleeve " + k.ID,
		approvals.KillOfAgent:      "every fief of the agent " + k.ID,
	}[k.Scope]
	if about == "" {
		return ApprovalWords{}, fmt.Errorf("%w: a kill of another scope", errUnreadableApproval)
	}
	return ApprovalWords{
		Asks: "Clear a kill", About: "The kill of " + about,
		Facts: []ApprovalFact{
			{"It reaches", about},
			{"It stands since", since.Format("2006-01-02 15:04:05.000000") + " UTC"},
			{"Which one it is", "Number " + number + ". Earlier ones of the same scope that still stand end with it"},
		},
		Does: "The kill ends, and nothing trades by that alone: each fief it suspended stays suspended until you make it active again, which you approve for each. " +
			"A fief that another kill reaches as well stays killed. If a later kill of the same scope has begun by then, nothing changes.",
	}, nil
}
