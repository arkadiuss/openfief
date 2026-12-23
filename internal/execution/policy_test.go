package execution_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestNewPolicyDecision checks which decisions are well formed: every
// outcome carries a policy version, a deny or a needs-approval names the rule
// that made it (D-242), and no rule is empty or named twice.
func TestNewPolicyDecision(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		outcome execution.Outcome
		version string
		rules   []execution.RuleID
		wantErr bool
	}{
		{"an allow with no rule", execution.OutcomeAllow, "policy-7", nil, false},
		{"an allow naming the rules it passed", execution.OutcomeAllow, "policy-7", []execution.RuleID{"scope.instrument", "price-band"}, false},
		{"a deny naming its rule", execution.OutcomeDeny, "policy-7", []execution.RuleID{"order.limit-only"}, false},
		{"a needs-approval naming its tier", execution.OutcomeNeedsApproval, "policy-7", []execution.RuleID{"tier.above-500"}, false},
		{"a deny naming no rule", execution.OutcomeDeny, "policy-7", nil, true},
		{"a needs-approval naming no rule", execution.OutcomeNeedsApproval, "policy-7", nil, true},
		{"no policy version", execution.OutcomeAllow, "", nil, true},
		{"an unknown outcome", "maybe", "policy-7", []execution.RuleID{"r"}, true},
		{"an empty rule ID", execution.OutcomeDeny, "policy-7", []execution.RuleID{""}, true},
		{"a rule named twice", execution.OutcomeDeny, "policy-7", []execution.RuleID{"price-band", "price-band"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := execution.NewPolicyDecision(tt.outcome, tt.version, tt.rules...)
			if tt.wantErr {
				if !errors.Is(err, execution.ErrInvalidDecision) {
					t.Fatalf("err = %v; want ErrInvalidDecision", err)
				}
				return
			}
			if err != nil || got.Outcome != tt.outcome || got.PolicyVersion != tt.version || !slices.Equal(got.Rules, tt.rules) || got.Reservation != "" {
				t.Fatalf("NewPolicyDecision = %+v, %v", got, err)
			}
		})
	}
}

// TestWithReservation checks that an allow or a needs-approval names the
// lease's reservation (P-26) and a deny never does.
func TestWithReservation(t *testing.T) {
	t.Parallel()
	for _, outcome := range execution.Outcomes() {
		t.Run(string(outcome), func(t *testing.T) {
			t.Parallel()
			d := decision(t, outcome, "rule-1")
			got, err := d.WithReservation("res-1")
			if outcome == execution.OutcomeDeny {
				if !errors.Is(err, execution.ErrInvalidDecision) {
					t.Fatalf("err = %v; want ErrInvalidDecision", err)
				}
				return
			}
			if err != nil || got.Reservation != "res-1" || d.Reservation != "" {
				t.Fatalf("WithReservation = %+v, %v; the original %+v", got, err, d)
			}
			if _, err := d.WithReservation(""); !errors.Is(err, execution.ErrInvalidDecision) {
				t.Errorf("an empty reservation: err = %v; want ErrInvalidDecision", err)
			}
		})
	}
}

// rule returns a rule of id that decides outcome, or fails with err.
func rule(id execution.RuleID, outcome execution.Outcome, err error) execution.RuleFunc {
	return execution.RuleFunc{RuleID: id, RuleVersion: "1", Fn: func(execution.RuleParams, *execution.Intent, *execution.RuleState) (execution.Outcome, error) {
		return outcome, err
	}}
}

// errRule is a rule's failure.
var errRule = errors.New("unreadable parameters")

// TestPolicyEvaluate checks how a fief's rules make one policy decision
// (D-242), which keeps the IDs of the rules that made it: a deny names every
// rule that denied, a needs-approval every rule that needs the owner, and an
// allow every rule it passed. A rule that fails, decides something outside
// the set, has no ID or version, or shares its ID fails the evaluation
// closed (D-248).
func TestPolicyEvaluate(t *testing.T) {
	t.Parallel()
	allowA, allowB := rule("scope.instrument", execution.OutcomeAllow, nil), rule("price-band", execution.OutcomeAllow, nil)
	denyC, denyD := rule("order.limit-only", execution.OutcomeDeny, nil), rule("max-notional", execution.OutcomeDeny, nil)
	needsE := rule("tier.new-instrument", execution.OutcomeNeedsApproval, nil)
	tests := []struct {
		name    string
		rules   []execution.Rule
		want    execution.Outcome
		ids     []execution.RuleID
		wantErr bool
	}{
		{"no rules", nil, execution.OutcomeAllow, nil, false},
		{"every rule allows", []execution.Rule{allowA, allowB}, execution.OutcomeAllow, []execution.RuleID{"scope.instrument", "price-band"}, false},
		{"one needs the owner", []execution.Rule{allowA, needsE, allowB}, execution.OutcomeNeedsApproval, []execution.RuleID{"tier.new-instrument"}, false},
		{"denies outrank the owner", []execution.Rule{denyC, needsE, allowA, denyD}, execution.OutcomeDeny, []execution.RuleID{"order.limit-only", "max-notional"}, false},
		{"a rule fails", []execution.Rule{allowA, rule("broken", "", errRule)}, "", nil, true},
		{"a rule decides outside the set", []execution.Rule{rule("maybe", "maybe", nil)}, "", nil, true},
		{"a rule with no ID", []execution.Rule{rule("", execution.OutcomeAllow, nil)}, "", nil, true},
		{"a rule with no version", []execution.Rule{execution.RuleFunc{RuleID: "v"}}, "", nil, true},
		{"a rule ID named twice", []execution.Rule{allowA, allowA}, "", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := execution.Policy{Version: "policy-8", Rules: tt.rules}
			got, err := p.Evaluate(intentIn(t, execution.StateSubmitted), &execution.RuleState{})
			if tt.wantErr {
				if !errors.Is(err, execution.ErrInvalidDecision) {
					t.Fatalf("err = %v; want ErrInvalidDecision", err)
				}
				return
			}
			if err != nil || got.Outcome != tt.want || !slices.Equal(got.Rules, tt.ids) || got.PolicyVersion != "policy-8" {
				t.Fatalf("Evaluate = %+v, %v; want %s naming %v", got, err, tt.want, tt.ids)
			}
		})
	}
}

// TestRuleReadsItsParameters checks that each rule gets the parameters the
// owner set for it on the fief, and the fief itself.
func TestRuleReadsItsParameters(t *testing.T) {
	t.Parallel()
	f := activeFief(t)
	band := execution.RuleFunc{RuleID: "price-band", RuleVersion: "2", Fn: func(params execution.RuleParams, _ *execution.Intent, s *execution.RuleState) (execution.Outcome, error) {
		if params["width"] == "5%" && s.Fief.Mode == fiefs.ModeAutotrade {
			return execution.OutcomeNeedsApproval, nil
		}
		return execution.OutcomeAllow, nil
	}}
	p := execution.Policy{Version: "policy-9", Rules: []execution.Rule{band}, Params: map[execution.RuleID]execution.RuleParams{"price-band": {"width": "5%"}}}
	got, err := p.Evaluate(intentIn(t, execution.StateSubmitted), &execution.RuleState{Fief: f})
	if err != nil || got.Outcome != execution.OutcomeNeedsApproval || band.Version() != "2" {
		t.Fatalf("Evaluate = %+v, %v; want a needs-approval", got, err)
	}
}
