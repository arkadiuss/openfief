package execution

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ErrInvalidDecision reports a policy decision that is not well formed.
var ErrInvalidDecision = errors.New("invalid policy decision")

// Outcome is what the policy engine decided about an intent.
type Outcome string

// The outcomes, a closed set (P-26).
const (
	OutcomeAllow         Outcome = "allow"
	OutcomeDeny          Outcome = "deny"
	OutcomeNeedsApproval Outcome = "needs_approval"
)

// Outcomes returns every outcome.
func Outcomes() []Outcome { return []Outcome{OutcomeAllow, OutcomeDeny, OutcomeNeedsApproval} }

// RuleID names one rule of the policy, such as a price band or the token's
// instrument scope.
type RuleID string

// PolicyDecision is the result of evaluating an intent (glossary: Policy
// decision; P-26, not decided): allow, deny or needs approval, the rules it
// matched and the version of the policy that decided. Once the lease reserved
// the intent's notional it also names the reservation. Only the value is
// here: no rules engine exists yet (P-11 (d) is open).
type PolicyDecision struct {
	Outcome       Outcome
	Rules         []RuleID
	PolicyVersion string
	Reservation   fiefs.ReservationID
}

// NewPolicyDecision returns a decision with no reservation. A deny or a
// needs-approval names at least one rule, so every rejection says which rule
// made it (P-27 2); the version is never empty; and a rule is named once.
func NewPolicyDecision(outcome Outcome, version string, rules ...RuleID) (PolicyDecision, error) {
	if !slices.Contains(Outcomes(), outcome) {
		return PolicyDecision{}, fmt.Errorf("%w: unknown outcome", ErrInvalidDecision)
	}
	if version == "" {
		return PolicyDecision{}, fmt.Errorf("%w: no policy version", ErrInvalidDecision)
	}
	if outcome != OutcomeAllow && len(rules) == 0 {
		return PolicyDecision{}, fmt.Errorf("%w: a %s names the rule that made it", ErrInvalidDecision, outcome)
	}
	for i, r := range rules {
		if r == "" || slices.Contains(rules[:i], r) {
			return PolicyDecision{}, fmt.Errorf("%w: a rule ID is empty or named twice", ErrInvalidDecision)
		}
	}
	return PolicyDecision{Outcome: outcome, Rules: slices.Clone(rules), PolicyVersion: version}, nil
}

// WithReservation returns d naming the reservation the lease made for it. A
// deny reserves nothing.
func (d *PolicyDecision) WithReservation(id fiefs.ReservationID) (PolicyDecision, error) {
	if d.Outcome == OutcomeDeny || id == "" {
		return PolicyDecision{}, fmt.Errorf("%w: only an allow or a needs-approval names a reservation", ErrInvalidDecision)
	}
	out := *d
	out.Rules = slices.Clone(d.Rules)
	out.Reservation = id
	return out, nil
}

// validate checks a decision someone built by hand as NewPolicyDecision
// would.
func (d *PolicyDecision) validate() error {
	_, err := NewPolicyDecision(d.Outcome, d.PolicyVersion, d.Rules...)
	return err
}
