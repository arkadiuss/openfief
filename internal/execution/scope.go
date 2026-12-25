package execution

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// The rules of a fief's scope besides its instruments, which RuleAllowList holds
// (D-240). They are checked and named in a decision as the six rule types are.
const (
	// RuleScopeSide allows only the sides of ParamSides.
	RuleScopeSide RuleID = "scope.side"
	// RuleScopeNotional allows a buy worth at most ParamMaxNotional at its limit.
	RuleScopeNotional RuleID = "scope.max-notional"
	// RuleScopeExpiry allows an intent only before ParamExpires, as it is sent and as it is
	// routed. An order that is routed by then still goes out.
	RuleScopeExpiry RuleID = "scope.expiry"
)

// The parameters of the scope's rules. The maximum notional's currency is
// ParamCurrency.
const (
	// ParamSides are the sides allowed, SideBuy and SideSell, separated by commas.
	ParamSides = "sides"
	// ParamMaxNotional is the most one buy is worth, a decimal amount above 0: a bound on
	// each order, never on their total, which the lease bounds.
	ParamMaxNotional = "max_notional"
	// ParamExpires is the first moment nothing is allowed any more, in RFC 3339.
	ParamExpires = "expires"
)

// notionalVersion is the version of the rule on the notional: 2 since it is for buys alone.
const notionalVersion = "2"

// scopeRules returns the rules of a fief's scope.
func scopeRules() []builtInRule {
	return []builtInRule{
		{RuleScopeSide, builtInVersion, scopeSide},
		{RuleScopeNotional, notionalVersion, buysOnly(scopeNotional)},
		{RuleScopeExpiry, builtInVersion, scopeExpiry},
	}
}

// NewFiefPolicy returns all that an intent of a fief is checked against: the rules of
// its scope (D-240) and then the pre-trade rules (NewPolicy; D-242). params has the
// parameters of each. It fails as NewPolicy does, also when a rule of the scope lacks its
// parameters, so a fief whose scope isn't known has no policy.
func NewFiefPolicy(version string, params map[RuleID]RuleParams) (Policy, error) {
	preTrade := maps.Clone(params)
	for _, b := range scopeRules() {
		delete(preTrade, b.id)
	}
	p, err := NewPolicy(version, preTrade)
	if err != nil {
		return Policy{}, err
	}
	var scope []Rule
	for _, b := range scopeRules() {
		if err := b.check(params[b.id]); err != nil {
			return Policy{}, fmt.Errorf("rule %s: %w", b.id, err)
		}
		scope = append(scope, b.rule())
		p.Params[b.id] = params[b.id].clone()
	}
	p.Rules = append(scope, p.Rules...)
	return p, nil
}

// ParamsOf returns the parameters of a fief's rules, for NewFiefPolicy, from the rule set
// the owner set. The zero rule set gives none, which makes no policy.
func ParamsOf(r *fiefs.RuleSet) map[RuleID]RuleParams {
	if r.IsZero() {
		return nil
	}
	s := r.Spec()
	instruments, sides := make([]string, 0, len(s.Instruments)), make([]string, 0, len(s.Sides))
	for _, i := range s.Instruments {
		instruments = append(instruments, i.String())
	}
	for _, side := range s.Sides {
		sides = append(sides, string(side))
	}
	return map[RuleID]RuleParams{
		RuleScopeSide:        {ParamSides: strings.Join(sides, ",")},
		RuleScopeNotional:    {ParamMaxNotional: s.MaxNotional.Amount().String(), ParamCurrency: s.MaxNotional.Currency().String()},
		RuleScopeExpiry:      {ParamExpires: s.Expires.Format(time.RFC3339)},
		RuleAllowList:        {ParamInstruments: strings.Join(instruments, ",")},
		RuleLimitOnly:        {},
		RulePriceBand:        {ParamWidthPercent: s.BandPercent.String()},
		RuleRateLimit:        {ParamMaxIntents: strconv.Itoa(s.MaxIntents), ParamWindow: s.Window.String()},
		RuleNoLeverage:       {},
		RuleMinimumLiquidity: {ParamMinTurnover: s.MinTurnover.Amount().String(), ParamCurrency: s.MinTurnover.Currency().String()},
	}
}

// PolicyVersion names a fief's policy: the version of its rule set and those of the
// rules that read it, in the order they are checked, such as
// "rule-set-3/rules-1.2.1.3.1.2.2.1.2". So it changes with the owner's parameters and with
// what a release of OpenFief makes of them, and a decision that names it says both.
func PolicyVersion(ruleSet int) string {
	rules := append(scopeRules(), builtIn()...)
	versions := make([]string, 0, len(rules))
	for _, b := range rules {
		versions = append(versions, b.version)
	}
	return "rule-set-" + strconv.Itoa(ruleSet) + "/rules-" + strings.Join(versions, ".")
}

// scopeSide allows an intent on one of the sides.
func scopeSide(params RuleParams) (verdict, error) {
	if err := params.only(ParamSides); err != nil {
		return nil, err
	}
	allowed := map[Side]bool{}
	for name := range strings.SplitSeq(params[ParamSides], ",") {
		side := Side(name)
		if side != SideBuy && side != SideSell {
			return nil, fmt.Errorf("%w: %s has an unknown side", ErrInvalidParams, ParamSides)
		}
		allowed[side] = true
	}
	return always(func(i *Intent, _ *RuleState) bool { return allowed[i.Side] }), nil
}

// scopeNotional allows an intent whose quantity at its limit price is worth at most the
// maximum. One in another currency is denied.
func scopeNotional(params RuleParams) (verdict, error) {
	if err := params.only(ParamMaxNotional, ParamCurrency); err != nil {
		return nil, err
	}
	amount, err := params.positive(ParamMaxNotional)
	if err != nil {
		return nil, err
	}
	currency, err := kernel.ParseCurrency(params[ParamCurrency])
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidParams, ParamCurrency, err)
	}
	most := kernel.NewMoney(amount, currency)
	return always(func(i *Intent, _ *RuleState) bool {
		if !hasLimit(i) || i.Quantity.Sign() <= 0 {
			return false
		}
		over, err := i.Limit.Mul(i.Quantity.Decimal()).Cmp(most)
		return err == nil && over <= 0
	}), nil
}

// ScopeEnds returns when the scope that params are of expires (ParamsOf), or fails with
// ErrInvalidParams when they don't say.
func ScopeEnds(params map[RuleID]RuleParams) (time.Time, error) {
	return params[RuleScopeExpiry].expires()
}

// expires reads ParamExpires.
func (p RuleParams) expires() (time.Time, error) {
	at, err := time.Parse(time.RFC3339, p[ParamExpires])
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s is a time", ErrInvalidParams, ParamExpires)
	}
	return at, nil
}

// scopeExpiry allows an intent before the expiry, and none when it isn't told the time.
func scopeExpiry(params RuleParams) (verdict, error) {
	if err := params.only(ParamExpires); err != nil {
		return nil, err
	}
	expires, err := params.expires()
	if err != nil {
		return nil, err
	}
	return always(func(_ *Intent, s *RuleState) bool { return !s.Now.IsZero() && s.Now.Before(expires) }), nil
}
