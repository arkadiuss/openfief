package app_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var errSecret = errors.New("the broker at 192.0.2.1 is down")

// TestAgentIsToldCodesAlone wraps each error in a text only the owner may read, and checks
// that the agent gets its code and nothing of the text.
func TestAgentIsToldCodesAlone(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		err  error
		want app.AgentCode
	}{
		"malformed":     {execution.ErrInvalidIntent, app.AgentInvalid},
		"a taken ID":    {app.ErrIntentExists, app.AgentIDTaken},
		"a kill":        {fiefsapp.ErrKilled, app.AgentKilled},
		"drafts only":   {fiefs.ErrDraftOnly, app.AgentDraftOnly},
		"not active":    {fiefs.ErrNotActive, app.AgentNotActive},
		"too many":      {app.ErrRateLimited, app.AgentRateLimited},
		"no data":       {app.ErrUnavailable, app.AgentUnavailable},
		"anything else": {errDown, app.AgentFailed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := app.ForAgent("intent-1", &execution.Intent{State: execution.StateReserved}, fmt.Errorf("%w: %w", tt.err, errSecret))
			if got.Code != tt.want || got.State != "" || got.DeniedBy != nil || got.Intent != "intent-1" {
				t.Errorf("ForAgent = %+v, want the code %s alone", got, tt.want)
			}
			if strings.Contains(fmt.Sprintf("%+v", got), "192.0.2.1") {
				t.Errorf("the agent is told %+v", got)
			}
		})
	}
	if got := app.ForAgent("intent-1", nil, nil); got.Code != app.AgentFailed {
		t.Errorf("of neither an intent nor an error: %+v", got)
	}
}

// TestAgentIsToldRuleNamesAlone checks what an agent reads of a rejection and of an
// allowed intent: neither the rule set's version nor the quote.
func TestAgentIsToldRuleNamesAlone(t *testing.T) {
	t.Parallel()
	pln := parsed(t, kernel.ParseCurrency, "PLN")
	quote := fiefs.Quote{Price: kernel.NewMoney(kernel.NewDecimal(987654, 0), pln), Basis: fiefs.QuoteLastClose, AgeTradingDays: 4}
	of := func(state execution.State, outcome execution.Outcome) *execution.Intent {
		return &execution.Intent{State: state, Decision: execution.PolicyDecision{
			Outcome: outcome, Rules: []execution.RuleID{execution.RulePriceBand}, PolicyVersion: execution.PolicyVersion(42), BandQuote: quote,
		}}
	}
	denied := app.ForAgent("intent-1", of(execution.StateRejected, execution.OutcomeDeny), nil)
	if denied.State != execution.StateRejected || !slices.Equal(denied.DeniedBy, []execution.RuleID{execution.RulePriceBand}) || denied.Code != "" {
		t.Errorf("of a rejected intent: %+v", denied)
	}
	allowed := app.ForAgent("intent-1", of(execution.StateReserved, execution.OutcomeAllow), nil)
	if allowed.State != execution.StateReserved || allowed.DeniedBy != nil || allowed.Code != "" {
		t.Errorf("of an allowed intent: %+v", allowed)
	}
	for _, got := range []app.AgentAnswer{denied, allowed} {
		if text := fmt.Sprintf("%+v", got); strings.Contains(text, "987654") || strings.Contains(text, "rule-set-42") {
			t.Errorf("the agent is told %s", text)
		}
	}
}
