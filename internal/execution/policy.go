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

// RuleID names one rule of the policy, such as an instrument allow-list, or
// a price band, which compares an intent's limit price with the latest quote
// from the owner's own market-data connector, delayed where that is what it
// serves (D-243).
type RuleID string

// PolicyDecision is the result of evaluating an intent (glossary: Policy
// decision; P-26): allow, deny or needs approval, the rules it
// matched and the version of the policy that decided. Once the lease reserved
// the intent's notional it also names the reservation. Policy.Evaluate makes
// one from the fief's rules (Rule); no rule is built in yet.
type PolicyDecision struct {
	Outcome       Outcome
	Rules         []RuleID
	PolicyVersion string
	Reservation   fiefs.ReservationID
}

// NewPolicyDecision returns a decision with no reservation. A deny or a
// needs-approval names at least one rule, so every rejection says which rule
// made it (D-242); the version is never empty; and a rule is named once.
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

// RuleParams are the parameters the owner sets for one rule of one fief,
// by name, as text the rule parses: a price band's width, say. Each fief
// has its own.
type RuleParams map[string]string

// RuleState is what a rule reads besides the intent and its parameters:
// the intent's fief, with its mode, its settings and its budget.
type RuleState struct {
	Fief *fiefs.Fief
}

// Rule is one rule of a fief's policy (D-242): a Go function with an ID, a version, and the parameters the owner
// set for the fief. Evaluate returns its outcome for the intent: allow, deny
// or needs approval. An error, such as parameters it cannot read, fails the
// whole evaluation closed. The interface is the seam owner-written custom
// rules plug into in a later milestone; until then every rule is built in.
type Rule interface {
	ID() RuleID
	Version() string
	Evaluate(params RuleParams, intent *Intent, state *RuleState) (Outcome, error)
}

// RuleFunc is a Rule made of a Go function.
type RuleFunc struct {
	RuleID      RuleID
	RuleVersion string
	Fn          func(params RuleParams, intent *Intent, state *RuleState) (Outcome, error)
}

// ID returns the rule's ID.
func (r RuleFunc) ID() RuleID { return r.RuleID }

// Version returns the rule's version.
func (r RuleFunc) Version() string { return r.RuleVersion }

// Evaluate calls the function.
func (r RuleFunc) Evaluate(params RuleParams, intent *Intent, state *RuleState) (Outcome, error) {
	return r.Fn(params, intent, state)
}

// Policy is one fief's policy: its rules, the parameters the owner set for
// each, and the version that names this set of rules and parameters.
type Policy struct {
	Version string
	Rules   []Rule
	Params  map[RuleID]RuleParams
}

// Evaluate runs every rule of p on the intent and returns the policy
// decision, which keeps the IDs of the rules that made it: a deny naming
// every rule that denied, else a needs-approval naming every rule that
// needs the owner, else an allow naming every rule it passed. A rule's
// error, an outcome outside the set, a rule without an ID or version, or a
// rule ID named twice fails with ErrInvalidDecision, never an allow.
func (p *Policy) Evaluate(intent *Intent, state *RuleState) (PolicyDecision, error) {
	by := map[Outcome][]RuleID{}
	for i, r := range p.Rules {
		if r.ID() == "" || r.Version() == "" {
			return PolicyDecision{}, fmt.Errorf("%w: a rule without its ID or version", ErrInvalidDecision)
		}
		if slices.ContainsFunc(p.Rules[:i], func(o Rule) bool { return o.ID() == r.ID() }) {
			return PolicyDecision{}, fmt.Errorf("%w: a rule ID named twice", ErrInvalidDecision)
		}
		out, err := r.Evaluate(p.Params[r.ID()], intent, state)
		if err != nil {
			return PolicyDecision{}, fmt.Errorf("%w: rule %s: %w", ErrInvalidDecision, r.ID(), err)
		}
		if !slices.Contains(Outcomes(), out) {
			return PolicyDecision{}, fmt.Errorf("%w: rule %s: unknown outcome", ErrInvalidDecision, r.ID())
		}
		by[out] = append(by[out], r.ID())
	}
	for _, out := range []Outcome{OutcomeDeny, OutcomeNeedsApproval} {
		if len(by[out]) > 0 {
			return NewPolicyDecision(out, p.Version, by[out]...)
		}
	}
	return NewPolicyDecision(OutcomeAllow, p.Version, by[OutcomeAllow]...)
}
