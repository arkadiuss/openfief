package execution_test

import (
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestBeforeMarketJudgesWithoutMarketData has the rules that need no market data judge an
// intent in a state that has none.
func TestBeforeMarketJudgesWithoutMarketData(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		rules  func(*fiefs.RuleSpec)
		except []execution.RuleID
		deny   []execution.RuleID
	}{
		"allowed": {rules: func(*fiefs.RuleSpec) {}},
		"another instrument, too large and too often": {rules: func(s *fiefs.RuleSpec) {
			s.Instruments, s.MaxNotional = []ledger.Instrument{{ISIN: isinOf(t, "PLTEST000028"), Symbol: "TESTB"}}, pln(t, "1")
			s.MaxIntents = 1
		}, deny: []execution.RuleID{execution.RuleScopeNotional, execution.RuleAllowList, execution.RuleRateLimit}},
		"too often, which isn't asked": {rules: func(s *fiefs.RuleSpec) { s.MaxIntents = 1 }, except: []execution.RuleID{execution.RuleRateLimit}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			whole, err := execution.NewFiefPolicy("v1", execution.ParamsOf(scopedRules(t, tt.rules)))
			if err != nil {
				t.Fatal(err)
			}
			s := ruleState(t)
			s.Quotes, s.Turnovers, s.Activity = nil, nil, ago(0)
			first := whole.BeforeMarket(tt.except...)
			got, err := first.Evaluate(buying(t), s)
			if err != nil {
				t.Fatal(err)
			}
			if want := outcomeOf(tt.deny); got.Outcome != want || want == execution.OutcomeDeny && !slices.Equal(got.Rules, tt.deny) {
				t.Errorf("%s by %v, want %v to deny", got.Outcome, got.Rules, tt.deny)
			}
			if len(whole.Rules) != 9 {
				t.Errorf("the whole policy is left with %d rules", len(whole.Rules))
			}
		})
	}
}

// outcomeOf returns the outcome of an intent that the rules deny, each of them.
func outcomeOf(deny []execution.RuleID) execution.Outcome {
	if len(deny) == 0 {
		return execution.OutcomeAllow
	}
	return execution.OutcomeDeny
}
