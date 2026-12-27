package app

import (
	"errors"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// AgentCode says to an agent why its intent wasn't taken.
type AgentCode string

// The codes, a closed set.
const (
	// AgentInvalid: the intent is malformed or has expired. Sent again as it is, it fails
	// again.
	AgentInvalid AgentCode = "invalid"
	// AgentIDTaken: another intent has its ID.
	AgentIDTaken AgentCode = "id_taken"
	// AgentKilled: a kill stands over the fief.
	AgentKilled AgentCode = "killed"
	// AgentDraftOnly: the fief takes drafts only.
	AgentDraftOnly AgentCode = "draft_only"
	// AgentNotActive: the fief isn't active, or is leased to another install of the agent than
	// the one that sent the intent, for which it never is.
	AgentNotActive AgentCode = "not_active"
	// AgentUnavailable: the intent can't be checked now. It counts for the rate limit all
	// the same, unless the rules themselves can't be read.
	AgentUnavailable AgentCode = "unavailable"
	// AgentRateLimited: the agent sent as many intents as its rules allow. It speaks of this
	// submission alone, which wasn't taken and isn't counted, so the intent may be sent again
	// under the same ID once the window has room. It says nothing of another submission.
	AgentRateLimited AgentCode = "rate_limited"
	// AgentFailed: anything else. It says nothing of the intent, which may have been stored: the
	// answer to a commit can get lost, or its time run out. So no agent may be told that nothing is
	// kept of it, only that the call failed, and to send the same intent again.
	AgentFailed AgentCode = "failed"
)

// AgentAnswer is all an agent is told of an intent it sent. The rest is the owner's: the
// decision's policy version says when the owner changed the rules, its quote is what the
// owner's market-data provider sells them, and the text of an error says what failed
// inside OpenFief. Those go to the owner's log and pages, never here.
type AgentAnswer struct {
	Intent execution.IntentID
	// State is the intent's, empty for one that wasn't taken.
	State execution.State
	// DeniedBy names the rules that rejected the intent, by their fixed names alone, and is
	// empty for any other.
	DeniedBy []execution.RuleID
	// Code says why the intent wasn't taken, and is empty for one that was, rejected or not. With
	// AgentFailed nobody knows whether it was.
	Code AgentCode
}

// ForAgent returns what the agent that sent the intent id is told of what came of it: the
// intent i, or the error err. Whatever answers an agent makes its answer here.
func ForAgent(id execution.IntentID, i *execution.Intent, err error) AgentAnswer {
	if err != nil || i == nil {
		return AgentAnswer{Intent: id, Code: agentCode(err)}
	}
	out := AgentAnswer{Intent: id, State: i.State}
	if i.State == execution.StateRejected {
		out.DeniedBy = slices.Clone(i.Decision.Rules)
	}
	return out
}

// agentCode returns the code of err, AgentFailed for one no code is for.
func agentCode(err error) AgentCode {
	for _, c := range []struct {
		is   error
		code AgentCode
	}{
		{fiefsapp.ErrKilled, AgentKilled},
		{fiefs.ErrDraftOnly, AgentDraftOnly},
		{fiefs.ErrNotActive, AgentNotActive},
		{fiefsapp.ErrAgentReplaced, AgentNotActive},
		{fiefsapp.ErrAgentNotInstalled, AgentNotActive},
		{ErrIntentExists, AgentIDTaken},
		{ErrRateLimited, AgentRateLimited},
		{ErrUnavailable, AgentUnavailable},
		// Its calls are refused for it, but for one that was on its way.
		{fiefsapp.ErrAgentsOff, AgentUnavailable},
		{execution.ErrInvalidIntent, AgentInvalid},
	} {
		if errors.Is(err, c.is) {
			return c.code
		}
	}
	return AgentFailed
}
