package execution_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
)

// TestNewPolicyDecision checks which decisions are well formed: every
// outcome carries a policy version, a deny or a needs-approval names the rule
// that made it (P-27 2), and no rule is empty or named twice.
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
