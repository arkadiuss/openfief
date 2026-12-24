package execution

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrInvalidDecision reports a policy decision that is not well formed.
var ErrInvalidDecision = errors.New("invalid policy decision")

// Outcome is what the policy engine decided about an intent.
type Outcome string

// The outcomes, a closed set. None asks for the owner's approval: only
// the fief's mode does (D-235, D-242).
const (
	OutcomeAllow Outcome = "allow"
	OutcomeDeny  Outcome = "deny"
)

// Outcomes returns every outcome.
func Outcomes() []Outcome { return []Outcome{OutcomeAllow, OutcomeDeny} }

// RuleID names one rule of the policy, such as an instrument allow-list, or
// a price band, which compares an intent's limit price with the latest quote
// from the owner's own market-data connector, delayed where that is what it
// serves (D-243).
type RuleID string

// PolicyDecision is the result of evaluating an intent (glossary: Policy
// decision): allow or deny, the rules it matched and the version of the policy that decided. Once the lease reserved
// the intent's notional it also names the reservation. Policy.Evaluate makes
// one from the fief's rules (NewPolicy).
type PolicyDecision struct {
	Outcome       Outcome
	Rules         []RuleID
	PolicyVersion string
	Reservation   fiefs.ReservationID
	// BandQuote is the quote the price band judged the intent against: the price,
	// what it is and how old (D-278), the last close used during a session with no
	// quote included. It is there when the price was too old to judge by too, and
	// is the zero Quote when the policy has no price band or there was no quote.
	BandQuote fiefs.Quote
}

// NewPolicyDecision returns a decision with no reservation. A deny names at
// least one rule, so every rejection says which rule made it (D-242); the version is never empty; and a rule is named once.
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
		return PolicyDecision{}, fmt.Errorf("%w: only an allow names a reservation", ErrInvalidDecision)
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
// the intent's fief, with its mode, its settings and its budget, and what the
// caller looked up for the evaluation. A field left out is state a rule doesn't
// have, and a built-in rule that needs it denies.
type RuleState struct {
	Fief *fiefs.Fief
	// Now is the time of the evaluation. The package reads no clock.
	Now time.Time
	// Quotes has each instrument's latest quote (D-243). One the connector has no
	// price for is left out.
	Quotes map[ledger.Instrument]fiefs.Quote
	// Turnovers has what each instrument traded on its last trading days. One
	// with a short history is in it with the days it has, even none, and one whose
	// days couldn't be read is left out: the first is denied, and the second is
	// missing data (MissingDataError).
	Turnovers map[ledger.Instrument]Turnover
	// Activity is what the fief's agent submitted by now. Nil means it wasn't
	// read, unlike an empty one, which means nothing.
	Activity *Activity
}

// Data is one kind of data a rule reads that may be missing for a while.
type Data string

// The kinds of data, a closed set.
const (
	// DataQuote: the instrument's latest quote, of which there is none.
	DataQuote Data = "quote"
	// DataQuoteTooOld: a current quote, as the latest price is more than five
	// trading days old (D-278).
	DataQuoteTooOld Data = "quote_too_old"
	// DataTurnover: what the instrument traded on its last trading days.
	DataTurnover Data = "turnover"
)

// MissingDataError reports a rule that can't judge an intent now, because the data
// it reads is missing.
type MissingDataError struct {
	Data Data
	// AgeTradingDays is how old the latest price is, for DataQuoteTooOld, as
	// fiefs.Quote counts it. Zero for any other data.
	AgeTradingDays int
}

// Error names the data.
func (e *MissingDataError) Error() string { return "missing data: " + string(e.Data) }

// Missing is one rule that couldn't be checked, and the data it lacked, with the
// latest price's age when that is a quote too old.
type Missing struct {
	Rule           RuleID
	Data           Data
	AgeTradingDays int
}

// Rule is one rule of a fief's policy (D-242): a Go function with an ID, a
// version, and the parameters the owner set for the fief. Evaluate returns its
// outcome for the intent: allow or deny. An error, such as parameters it cannot
// read, fails the whole evaluation closed, except a *MissingDataError, which says
// that the rule can't judge the intent for want of data: a submitted intent is
// then denied (Policy.Evaluate), and one the owner approves keeps waiting
// (Policy.EvaluateAtRouting). The interface is the seam owner-written custom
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
// every rule that denied, else an allow naming every rule it passed. A rule whose
// data is missing (MissingDataError) denies. Any other rule's
// error, an outcome outside the set, a rule without an ID or version, a rule ID
// named twice, no rules at all, as in a policy that was not read, or no intent
// or state fails with ErrInvalidDecision, never an allow (D-248).
func (p *Policy) Evaluate(intent *Intent, state *RuleState) (PolicyDecision, error) {
	rulings, err := p.judge(p.Rules, intent, state)
	if err != nil {
		return PolicyDecision{}, err
	}
	d, err := p.decide(rulings, func(r *ruling) bool { return r.outcome == OutcomeDeny || r.lacks.Data != "" })
	if err != nil {
		return PolicyDecision{}, err
	}
	d.BandQuote = bandQuote(rulings, intent, state)
	return d, nil
}

// EvaluateAtRouting evaluates p once more on an intent that waited for the owner,
// at the moment they approve it, which is when it would route (D-277), with s as
// it is now. It differs from Evaluate in three ways.
//
// The rate limit isn't checked: it was judged when the intent was sent. The rules
// see the fief without the intent's own reservation, which holds the very money or
// units the intent asks for, so that it doesn't count twice. And a rule whose data
// is missing doesn't deny: when no rule denies, every such rule is returned with
// what it lacked, and no decision, as none was made. A deny stands whatever else is
// missing, since the missing data couldn't change it.
//
// The decision names no reservation: the intent's first one does. An intent with no
// reservation open in the fief fails with ErrInvalidDecision.
func (p *Policy) EvaluateAtRouting(intent *Intent, s *RuleState) (PolicyDecision, []Missing, error) {
	if p == nil || intent == nil || s == nil || s.Fief == nil {
		return PolicyDecision{}, nil, fmt.Errorf("%w: no policy, intent or fief to evaluate", ErrInvalidDecision)
	}
	without, _, err := s.Fief.Release(intent.Decision.Reservation)
	if err != nil {
		return PolicyDecision{}, nil, fmt.Errorf("%w: the intent's own reservation: %w", ErrInvalidDecision, err)
	}
	now := *s
	now.Fief = &without
	again := slices.DeleteFunc(slices.Clone(p.Rules), func(r Rule) bool { return r.ID() == RuleRateLimit })
	rulings, err := p.judge(again, intent, &now)
	if err != nil {
		return PolicyDecision{}, nil, err
	}
	d, err := p.decide(rulings, func(r *ruling) bool { return r.outcome == OutcomeDeny })
	if err != nil {
		return PolicyDecision{}, nil, err
	}
	if missing := missingOf(rulings); len(missing) > 0 && d.Outcome != OutcomeDeny {
		return PolicyDecision{}, missing, nil
	}
	d.BandQuote = bandQuote(rulings, intent, s)
	return d, nil, nil
}

// bandQuote returns the quote the price band among rulings judged the intent
// against, or found too old to, and the zero Quote when it had none.
func bandQuote(rulings []ruling, i *Intent, s *RuleState) fiefs.Quote {
	hadQuote := func(r ruling) bool {
		return r.id == RulePriceBand && (r.lacks.Data == "" || r.lacks.Data == DataQuoteTooOld)
	}
	if !slices.ContainsFunc(rulings, hadQuote) {
		return fiefs.Quote{}
	}
	return s.Quotes[i.Instrument]
}

// ruling is what one rule made of an intent: its outcome, or the data it lacked.
type ruling struct {
	id      RuleID
	outcome Outcome
	lacks   MissingDataError
}

// missingOf returns the rulings that lacked data, and what each lacked.
func missingOf(rulings []ruling) []Missing {
	var missing []Missing
	for _, r := range rulings {
		if r.lacks.Data != "" {
			missing = append(missing, Missing{Rule: r.id, Data: r.lacks.Data, AgeTradingDays: r.lacks.AgeTradingDays})
		}
	}
	return missing
}

// judge runs rules, some or all of p's, on the intent, and returns the ruling of
// each, or fails with ErrInvalidDecision as Evaluate says.
func (p *Policy) judge(rules []Rule, intent *Intent, state *RuleState) ([]ruling, error) {
	if intent == nil || state == nil {
		return nil, fmt.Errorf("%w: no intent or no state to evaluate", ErrInvalidDecision)
	}
	if err := checkRules(rules); err != nil {
		return nil, err
	}
	rulings := make([]ruling, 0, len(rules))
	for _, r := range rules {
		out, err := r.Evaluate(p.Params[r.ID()], intent, state)
		var lacks *MissingDataError
		switch {
		case errors.As(err, &lacks) && lacks.Data != "":
			rulings = append(rulings, ruling{id: r.ID(), lacks: *lacks})
			continue
		case err != nil:
			return nil, fmt.Errorf("%w: rule %s: %w", ErrInvalidDecision, r.ID(), err)
		case !slices.Contains(Outcomes(), out):
			return nil, fmt.Errorf("%w: rule %s: unknown outcome", ErrInvalidDecision, r.ID())
		}
		rulings = append(rulings, ruling{id: r.ID(), outcome: out})
	}
	return rulings, nil
}

// decide returns the decision of rulings: a deny naming every rule denies is true
// of, else an allow naming all of them.
func (p *Policy) decide(rulings []ruling, denies func(*ruling) bool) (PolicyDecision, error) {
	var denied []RuleID
	all := make([]RuleID, 0, len(rulings))
	for j := range rulings {
		all = append(all, rulings[j].id)
		if denies(&rulings[j]) {
			denied = append(denied, rulings[j].id)
		}
	}
	if len(denied) > 0 {
		return NewPolicyDecision(OutcomeDeny, p.Version, denied...)
	}
	return NewPolicyDecision(OutcomeAllow, p.Version, all...)
}

// checkRules fails with ErrInvalidDecision unless there are rules, each with a
// version and an ID of its own.
func checkRules(rules []Rule) error {
	if len(rules) == 0 {
		return fmt.Errorf("%w: a policy with no rules", ErrInvalidDecision)
	}
	for i, r := range rules {
		if r.ID() == "" || r.Version() == "" {
			return fmt.Errorf("%w: a rule without its ID or version", ErrInvalidDecision)
		}
		if slices.ContainsFunc(rules[:i], func(o Rule) bool { return o.ID() == r.ID() }) {
			return fmt.Errorf("%w: a rule ID named twice", ErrInvalidDecision)
		}
	}
	return nil
}
