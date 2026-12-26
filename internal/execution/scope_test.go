package execution_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// scopedRules is a rule set that allows ruleState's intent, a buy of 10 units at
// 100 PLN, with nothing to spare in its notional, and with what change changes.
func scopedRules(t *testing.T, change func(*fiefs.RuleSpec)) *fiefs.RuleSet {
	t.Helper()
	s := &fiefs.RuleSpec{
		Instruments: []ledger.Instrument{instrument(t)}, Sides: []fiefs.Side{fiefs.SideBuy, fiefs.SideSell}, MaxNotional: pln(t, "1000"),
		Expires: ruleNow().Add(time.Second), BandPercent: kernel.NewDecimal(5, 0), MaxIntents: 2, Window: time.Hour, MinTurnover: pln(t, "50000"),
	}
	change(s)
	r, err := fiefs.NewRuleSet(s, pln(t, "1").Currency())
	if err != nil {
		t.Fatal(err)
	}
	return &r
}

// TestFiefPolicyReadsTheRuleSet changes the rule set, the intent or the state from ones
// every rule allows, and checks which rule denies: so each of the owner's parameters
// reaches the rule it is for.
func TestFiefPolicyReadsTheRuleSet(t *testing.T) {
	t.Parallel()
	type change struct {
		rules func(*fiefs.RuleSpec)
		state func(*execution.Intent, *execution.RuleState)
		// deny is the rule that denies, empty for none.
		deny execution.RuleID
	}
	for name, tt := range map[string]change{
		"all in scope": {},
		"a sale in scope": {state: func(i *execution.Intent, s *execution.RuleState) {
			sell(i, s)
			s.Fief = holding(t, fiefs.ModeAutotrade)
		}},
		"another instrument": {rules: func(s *fiefs.RuleSpec) {
			s.Instruments = []ledger.Instrument{{ISIN: isinOf(t, "PLTEST000028"), Symbol: "TESTB"}}
		}, deny: execution.RuleAllowList},
		"another listing listed":     {rules: func(s *fiefs.RuleSpec) { s.Instruments[0].Symbol += ".X" }, deny: execution.RuleAllowList},
		"another listing of it":      {state: func(i *execution.Intent, _ *execution.RuleState) { i.Instrument.Symbol += ".X" }, deny: execution.RuleAllowList},
		"a buy where only sales are": {rules: func(s *fiefs.RuleSpec) { s.Sides = []fiefs.Side{fiefs.SideSell} }, deny: execution.RuleScopeSide},
		"a sale where only buys are": {rules: func(s *fiefs.RuleSpec) { s.Sides = []fiefs.Side{fiefs.SideBuy} }, state: sell, deny: execution.RuleScopeSide},
		"no side":                    {state: func(i *execution.Intent, _ *execution.RuleState) { i.Side = "" }, deny: execution.RuleScopeSide},
		"a grosz over the notional":  {rules: func(s *fiefs.RuleSpec) { s.MaxNotional = pln(t, "999.99") }, deny: execution.RuleScopeNotional},
		"at the expiry":              {rules: func(s *fiefs.RuleSpec) { s.Expires = ruleNow() }, deny: execution.RuleScopeExpiry},
		"at no time":                 {state: func(_ *execution.Intent, s *execution.RuleState) { s.Now = time.Time{} }, deny: execution.RuleScopeExpiry},
		"outside the band": {rules: func(s *fiefs.RuleSpec) { s.BandPercent = kernel.NewDecimal(1, 0) }, state: func(_ *execution.Intent, s *execution.RuleState) {
			s.Quotes[instrument(t)] = fiefs.Quote{Price: pln(t, "102"), Basis: fiefs.QuoteSession}
		}, deny: execution.RulePriceBand},
		"over the rate": {state: func(_ *execution.Intent, s *execution.RuleState) { s.Activity = ago(time.Minute, 2*time.Minute) }, deny: execution.RuleRateLimit},
		"under the rate in the window": {rules: func(s *fiefs.RuleSpec) { s.Window = time.Minute }, state: func(_ *execution.Intent, s *execution.RuleState) {
			s.Activity = ago(2*time.Minute, 3*time.Minute)
		}},
		"too little traded": {rules: func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "50000.01") }, deny: execution.RuleMinimumLiquidity},
		"no turnover, switched off": {rules: func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "0") }, state: func(_ *execution.Intent, s *execution.RuleState) {
			s.Turnovers = nil
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			i, s := buying(t), ruleState(t)
			if tt.state != nil {
				tt.state(i, s)
			}
			got := ruled(t, tt.rules, i, s)
			if tt.deny == "" && got.Outcome != execution.OutcomeAllow {
				t.Errorf("denied by %v, want it allowed", got.Rules)
			}
			if tt.deny != "" && (got.Outcome != execution.OutcomeDeny || !slices.Contains(got.Rules, tt.deny)) {
				t.Errorf("%s by %v, want %s to deny", got.Outcome, got.Rules, tt.deny)
			}
		})
	}
}

// ruled is what the policy of scopedRules with change decides, which has to name the
// policy's version.
func ruled(t *testing.T, change func(*fiefs.RuleSpec), i *execution.Intent, s *execution.RuleState) execution.PolicyDecision {
	t.Helper()
	if change == nil {
		change = func(*fiefs.RuleSpec) {}
	}
	p, err := execution.NewFiefPolicy(execution.PolicyVersion(7), execution.ParamsOf(scopedRules(t, change)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Evaluate(i, s)
	if err != nil {
		t.Fatal(err)
	}
	if got.PolicyVersion != execution.PolicyVersion(7) {
		t.Errorf("the decision names version %q", got.PolicyVersion)
	}
	return got
}

// isinOf parses an ISIN or fails the test.
func isinOf(t *testing.T, code string) ledger.ISIN {
	t.Helper()
	i, err := ledger.ParseISIN(code)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

// TestTheScopeLimitsWhatIsBought has a fief sell all it holds in one order under a rule set
// that would let it buy none of it: the instrument is off the list and the order is over the
// notional. Every other rule is judged for the sale as for a buy.
func TestTheScopeLimitsWhatIsBought(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		rules func(*fiefs.RuleSpec)
		state func(*execution.Intent, *execution.RuleState)
		deny  []execution.RuleID
	}{
		"all it holds":        {},
		"more than it holds":  {state: func(i *execution.Intent, _ *execution.RuleState) { i.Quantity = units(11) }, deny: []execution.RuleID{execution.RuleNoLeverage}},
		"another listing":     {state: func(i *execution.Intent, s *execution.RuleState) { hasMarket(i, s, "TESTX") }, deny: []execution.RuleID{execution.RuleNoLeverage}},
		"where only buys are": {rules: func(s *fiefs.RuleSpec) { s.Sides = []fiefs.Side{fiefs.SideBuy} }, deny: []execution.RuleID{execution.RuleScopeSide}},
		"at the expiry":       {rules: func(s *fiefs.RuleSpec) { s.Expires = ruleNow() }, deny: []execution.RuleID{execution.RuleScopeExpiry}},
		"at no limit":         {state: func(i *execution.Intent, _ *execution.RuleState) { i.Limit = kernel.Money{} }, deny: []execution.RuleID{execution.RuleLimitOnly, execution.RulePriceBand}},
		"off the band":        {state: func(i *execution.Intent, _ *execution.RuleState) { i.Limit = pln(t, "94.99") }, deny: []execution.RuleID{execution.RulePriceBand}},
		"too often":           {rules: func(s *fiefs.RuleSpec) { s.MaxIntents = 1 }, state: func(_ *execution.Intent, s *execution.RuleState) { s.Activity = ago(0) }, deny: []execution.RuleID{execution.RuleRateLimit}},
		"too little traded":   {rules: func(s *fiefs.RuleSpec) { s.MinTurnover = pln(t, "50000.01") }, deny: []execution.RuleID{execution.RuleMinimumLiquidity}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			i, s := buying(t), ruleState(t)
			sell(i, s)
			s.Fief = holding(t, fiefs.ModeAutotrade)
			if tt.state != nil {
				tt.state(i, s)
			}
			got := ruled(t, func(r *fiefs.RuleSpec) {
				r.Instruments, r.MaxNotional = []ledger.Instrument{{ISIN: isinOf(t, "PLTEST000028"), Symbol: "TESTB"}}, pln(t, "1")
				if tt.rules != nil {
					tt.rules(r)
				}
			}, i, s)
			if want := outcomeOf(tt.deny); got.Outcome != want || want == execution.OutcomeDeny && !slices.Equal(got.Rules, tt.deny) {
				t.Errorf("%s by %v, want %v to deny", got.Outcome, got.Rules, tt.deny)
			}
		})
	}
}

// hasMarket makes i one for another listing of its ISIN, with the same market data.
func hasMarket(i *execution.Intent, s *execution.RuleState, symbol string) {
	was := i.Instrument
	i.Instrument.Symbol = symbol
	s.Quotes[i.Instrument], s.Turnovers[i.Instrument] = s.Quotes[was], s.Turnovers[was]
}

// TestFiefPolicyNeedsEveryRule checks that a policy lacking the parameters of any rule,
// or with ones it can't read, is none.
func TestFiefPolicyNeedsEveryRule(t *testing.T) {
	t.Parallel()
	all := func() map[execution.RuleID]execution.RuleParams {
		return execution.ParamsOf(scopedRules(t, func(*fiefs.RuleSpec) {}))
	}
	if len(all()) != 9 {
		t.Fatalf("a rule set gives parameters to %d rules, want 9", len(all()))
	}
	for id := range all() {
		if id == execution.RuleLimitOnly || id == execution.RuleNoLeverage {
			// They have no parameters, so there are none to lack: they hold regardless.
			continue
		}
		params := all()
		delete(params, id)
		if _, err := execution.NewFiefPolicy("v", params); !errors.Is(err, execution.ErrInvalidParams) {
			t.Errorf("without %s: %v, want ErrInvalidParams", id, err)
		}
	}
	for id, bad := range map[execution.RuleID][]execution.RuleParams{
		execution.RuleScopeSide: {{execution.ParamSides: ""}, {execution.ParamSides: "buy,short"}, {execution.ParamSides: "buy", "more": "x"}},
		execution.RuleScopeNotional: {
			{execution.ParamMaxNotional: "0", execution.ParamCurrency: "PLN"},
			{execution.ParamMaxNotional: "many", execution.ParamCurrency: "PLN"},
			{execution.ParamMaxNotional: "1", execution.ParamCurrency: "zl"},
			{execution.ParamMaxNotional: "1"},
		},
		execution.RuleScopeExpiry: {{execution.ParamExpires: "soon"}, {execution.ParamExpires: "2027-01-01"}},
	} {
		for _, b := range bad {
			params := maps.Clone(all())
			params[id] = b
			if _, err := execution.NewFiefPolicy("v", params); !errors.Is(err, execution.ErrInvalidParams) {
				t.Errorf("%s with %v: %v, want ErrInvalidParams", id, b, err)
			}
		}
	}
	if _, err := execution.NewFiefPolicy("v", execution.ParamsOf(&fiefs.RuleSet{})); !errors.Is(err, execution.ErrInvalidParams) {
		t.Errorf("no rule set makes a policy: %v", err)
	}
}

// TestScopeNotionalInAnotherCurrency: amounts that can't be compared deny.
func TestScopeNotionalInAnotherCurrency(t *testing.T) {
	t.Parallel()
	params := execution.ParamsOf(scopedRules(t, func(*fiefs.RuleSpec) {}))
	p, err := execution.NewFiefPolicy("v", params)
	if err != nil {
		t.Fatal(err)
	}
	i := buying(t)
	i.Limit = inUSD(t, "1")
	if got, err := p.Evaluate(i, ruleState(t)); err != nil || !slices.Contains(got.Rules, execution.RuleScopeNotional) || got.Outcome != execution.OutcomeDeny {
		t.Errorf("Evaluate = %+v, %v; want the notional to deny", got, err)
	}
}

func TestPolicyVersionNamesTheRuleSetAndTheRules(t *testing.T) {
	t.Parallel()
	got := execution.PolicyVersion(3)
	versions, ok := strings.CutPrefix(got, "rule-set-3/rules-")
	if !ok || len(strings.Split(versions, ".")) != 9 || got == execution.PolicyVersion(4) {
		t.Errorf("PolicyVersion(3) = %q, want the rule set's version and one of each of 9 rules", got)
	}
}

// TestScopeEnds checks that the end read of the parameters is the first moment that the rule
// denies, and that parameters without one give an error.
func TestScopeEnds(t *testing.T) {
	t.Parallel()
	params := map[execution.RuleID]execution.RuleParams{execution.RuleScopeExpiry: {execution.ParamExpires: "2027-01-01T01:00:00+01:00"}}
	if got, err := execution.ScopeEnds(params); err != nil || !got.Equal(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("the scope ends at %s, %v; want the start of 2027 in UTC", got, err)
	}
	if got, err := execution.ScopeEnds(nil); !errors.Is(err, execution.ErrInvalidParams) {
		t.Errorf("without parameters the scope ends at %s, %v; want ErrInvalidParams", got, err)
	}
}
