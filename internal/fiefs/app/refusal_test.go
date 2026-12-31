package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestRefusalOf checks that a rule that denies ends a request, one that can't be checked
// leaves it waiting, and a failure that says nothing of the change is no rule's (D-277).
func TestRefusalOf(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		want app.Refusal
		ok   bool
	}{
		{app.ErrKilled, app.Refusal{Rule: "kill"}, true},
		{app.ErrKillUnfinished, app.Refusal{Rule: "kill", Reason: "unfinished"}, true},
		{app.ErrKillChanged, app.Refusal{Rule: "changed_since"}, true},
		{fmt.Errorf("taking it: %w", app.ErrSleeveCash), app.Refusal{Rule: "sleeve_cash"}, true},
		{app.ErrSleeveBusy, app.Refusal{Rule: "sleeve_cash", Reason: "busy"}, true},
		{fiefs.ErrAboveCeiling, app.Refusal{Rule: "lease_ceiling"}, true},
		{fiefs.ErrNotAvailable, app.Refusal{Rule: "lease_usage"}, true},
		{fiefs.ErrNoValue, app.Refusal{Rule: "fief_value"}, true},
		{fmt.Errorf("lowering: %w", fiefs.ErrAboveValue), app.Refusal{Rule: "fief_value"}, true},
		{app.ErrIntentsWait, app.Refusal{Rule: "waiting_intents", Reason: "undecided"}, true},
		{fmt.Errorf("again: %w", app.ErrFillKept), app.Refusal{Rule: "kept_fill"}, true},
		{fiefs.ErrNotSettled, app.Refusal{Rule: "open_orders"}, true},
		{fiefs.ErrLimitNotWider, app.Refusal{Rule: "drawdown_limit"}, true},
		{fiefs.ErrExitUncovered, app.Refusal{Rule: "exit_reserve"}, true},
		{fmt.Errorf("activating: %w", app.ErrAgentsOff), app.Refusal{Rule: "agents", Reason: "off"}, true},
		{fmt.Errorf("%w: %w", app.ErrAgentsOff, app.ErrAgentsNotEnforced), app.Refusal{Rule: "agents", Reason: "not_enforced"}, true},
		{app.ErrAgentNotInstalled, app.Refusal{Rule: "agent_installed"}, true},
		{app.ErrAgentNotRunning, app.Refusal{Rule: "agent_installed", Reason: "not_running"}, true},
		{fmt.Errorf("naming the agent: %w", app.ErrAgentUnknown), app.Refusal{Rule: "agent_installed", Reason: "unknown"}, true},
		{app.ErrAgentReplaced, app.Refusal{Rule: "agent_replaced"}, true},
		{app.ErrNotEvaluated, app.Refusal{Rule: "agent_eval"}, true},
		{fmt.Errorf("tightening: %w", app.ErrSettingsChanged), app.Refusal{Rule: "changed_since"}, true},
		{app.ErrManualNotServed, app.Refusal{Rule: "manual_mode"}, true},
		{app.ErrNoFeeRule, app.Refusal{Rule: "fee_rule"}, true},
		{fmt.Errorf("%w: %w", app.ErrFeeRuleUnknown, context.DeadlineExceeded), app.Refusal{Rule: "fee_rule", Reason: "unknown"}, true},
		{app.ErrFeeRuleCurrency, app.Refusal{Rule: "fee_rule_currency"}, true},
		{app.ErrFlowUnvalued, app.Refusal{Rule: "fief_value", Reason: "unvalued"}, true},
		{&fiefs.TransitionError{}, app.Refusal{Rule: "fief_state"}, true},
		// Waiting for a lock too long is no denial, whatever the change would have said.
		{errors.Join(fiefs.ErrTransition, app.ErrBusy), app.Refusal{Rule: "fief_state", Reason: "busy"}, true},
		{app.ErrCorrupt, app.Refusal{}, false},
		{context.DeadlineExceeded, app.Refusal{}, false},
		{nil, app.Refusal{}, false},
	} {
		if got, ok := app.RefusalOf(tt.err); got != tt.want || ok != tt.ok {
			t.Errorf("RefusalOf(%v) = %+v, %v; want %+v, %v", tt.err, got, ok, tt.want, tt.ok)
		}
	}
}
