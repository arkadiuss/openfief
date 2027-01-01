package app

import (
	"errors"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// Refusal is the rule that kept an approval from being taken (D-277).
type Refusal struct {
	// Rule names it.
	Rule string
	// Reason says why it can't be checked now, so that the request waits, and is empty
	// for a rule that denies, which ends the request.
	Reason string
}

// The rules that more than one failure names, and the reason of several.
const (
	ruleFiefState         = "fief_state"
	ruleKill              = "kill"
	ruleFiefValue         = "fief_value"
	ruleChangedSince      = "changed_since"
	ruleSleeveCash        = "sleeve_cash"
	ruleAccount           = "account"
	ruleAccountCash       = "account_cash"
	ruleAccountConnection = "account_connection"
	ruleFeeRule           = "fee_rule"
	ruleAgentInstalled    = "agent_installed"

	reasonBusy    = "busy"
	reasonUnknown = "unknown"
)

// refused is a failure of a change with the rule it comes from.
type refused struct {
	err error
	by  Refusal
}

// refusals say which rule each failure of a change comes from. The first that matches
// counts.
func refusals() []refused {
	return []refused{
		// Not known now: the owner can approve again.
		{ErrBusy, Refusal{Rule: ruleFiefState, Reason: reasonBusy}},
		{ErrStale, Refusal{Rule: ruleFiefState, Reason: reasonBusy}},
		{ErrSleeveBusy, Refusal{Rule: ruleSleeveCash, Reason: reasonBusy}},
		{ErrAccountBusy, Refusal{Rule: ruleAccountCash, Reason: reasonBusy}},
		{ErrFlowUnvalued, Refusal{Rule: ruleFiefValue, Reason: "unvalued"}},
		{fiefs.ErrUnknownConnection, Refusal{Rule: ruleAccountConnection, Reason: reasonUnknown}},
		{ErrFeeRuleUnknown, Refusal{Rule: ruleFeeRule, Reason: reasonUnknown}},
		{ErrAgentUnknown, Refusal{Rule: ruleAgentInstalled, Reason: reasonUnknown}},
		// The owner can clear it: they grant what the plugin asks for.
		{ErrAgentNotRunning, Refusal{Rule: ruleAgentInstalled, Reason: "not_running"}},
		// The owner can clear it: they decide on each intent that waits.
		{ErrIntentsWait, Refusal{Rule: "waiting_intents", Reason: "undecided"}},
		// The gateway goes on with the kill by itself.
		{ErrKillUnfinished, Refusal{Rule: ruleKill, Reason: "unfinished"}},
		// Whoever runs the core can clear it: they have it ask SpiceDB. It comes with ErrAgentsOff, so before it.
		{ErrAgentsNotEnforced, Refusal{Rule: "agents", Reason: "not_enforced"}},
		// The owner can clear it: they turn agents on in Settings.
		{ErrAgentsOff, Refusal{Rule: "agents", Reason: "off"}},
		// Denied: the owner has to ask anew.
		{ErrKilled, Refusal{Rule: ruleKill}},
		{ErrKillChanged, Refusal{Rule: ruleChangedSince}},
		// Once the agent's plugin is installed.
		{ErrAgentNotInstalled, Refusal{Rule: ruleAgentInstalled}},
		{ErrAgentReplaced, Refusal{Rule: "agent_replaced"}},
		{ErrNotEvaluated, Refusal{Rule: "agent_eval"}},
		{ErrAskedOtherwise, Refusal{Rule: ruleChangedSince}},
		{ErrNoApprovalNeeded, Refusal{Rule: ruleChangedSince}},
		{ErrRulesChanged, Refusal{Rule: ruleChangedSince}},
		{ErrSettingsChanged, Refusal{Rule: ruleChangedSince}},
		{ErrNoRuleSet, Refusal{Rule: "rule_set"}},
		{ErrRuleSetExpired, Refusal{Rule: "rule_set_expired"}},
		{ErrTooManyRules, Refusal{Rule: "too_many_rules"}},
		{ErrTooMuchByHand, Refusal{Rule: "too_much_by_hand"}},
		{ErrNoThesisVersion, Refusal{Rule: "thesis_version"}},
		{ErrSleeveCash, Refusal{Rule: ruleSleeveCash}},
		{fiefs.ErrAccountCash, Refusal{Rule: ruleAccountCash}},
		{fiefs.ErrNoAccount, Refusal{Rule: ruleAccount}},
		{fiefs.ErrAccountSleeve, Refusal{Rule: ruleAccount}},
		{fiefs.ErrAccountFixed, Refusal{Rule: ruleAccount}},
		{fiefs.ErrModeConnection, Refusal{Rule: ruleAccountConnection}},
		{ErrManualNotServed, Refusal{Rule: "manual_mode"}},
		{ErrNoFeeRule, Refusal{Rule: ruleFeeRule}},
		{ErrFeeRuleCurrency, Refusal{Rule: "fee_rule_currency"}},
		{fiefs.ErrAboveCeiling, Refusal{Rule: "lease_ceiling"}},
		{fiefs.ErrNotAvailable, Refusal{Rule: "lease_usage"}},
		{ErrFillKept, Refusal{Rule: "kept_fill"}},
		{fiefs.ErrNotSettled, Refusal{Rule: "open_orders"}},
		{fiefs.ErrLimitNotWider, Refusal{Rule: "drawdown_limit"}},
		{fiefs.ErrExitUncovered, Refusal{Rule: "exit_reserve"}},
		{fiefs.ErrNoValue, Refusal{Rule: ruleFiefValue}},
		{fiefs.ErrAboveValue, Refusal{Rule: ruleFiefValue}},
		{fiefs.ErrTransition, Refusal{Rule: ruleFiefState}},
		{fiefs.ErrNotActive, Refusal{Rule: ruleFiefState}},
	}
}

// DenialRules returns the rules that end a request, which the owner's page has words for. One
// may be there more than once.
func DenialRules() []string {
	var out []string
	for _, r := range refusals() {
		if r.by.Reason == "" {
			out = append(out, r.by.Rule)
		}
	}
	return out
}

// RefusalOf returns the rule that err, a failure to take an approval, comes from. It
// returns false for any other failure, such as a database that doesn't answer, after
// which nothing is known of the change.
func RefusalOf(err error) (Refusal, bool) {
	for _, r := range refusals() {
		if errors.Is(err, r.err) {
			return r.by, true
		}
	}
	return Refusal{}, false
}
