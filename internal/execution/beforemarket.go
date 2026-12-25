package execution

import "slices"

// needsNoMarket has the rules that are judged before the market data is asked for: the
// fief's scope (D-240), its allow-list and the rate limit.
func needsNoMarket() []RuleID {
	return []RuleID{RuleScopeSide, RuleScopeNotional, RuleScopeExpiry, RuleAllowList, RuleRateLimit}
}

// ofSales is a rule that judges sales alone and allows every other intent.
type ofSales struct{ Rule }

// Evaluate asks the rule about a sale.
func (r ofSales) Evaluate(params RuleParams, i *Intent, s *RuleState) (Outcome, error) {
	if i.Side != SideSell {
		return OutcomeAllow, nil
	}
	return r.Rule.Evaluate(params, i, s) //nolint:wrapcheck // the rule's own answer
}

// BeforeMarket returns the policy of p's rules that are judged before the owner's
// market-data provider is asked anything, less those of except. An intent that they deny
// needs no price, so the provider is never told of an instrument the fief may not trade,
// and an agent over its rate limit uses up none of the provider's quota. An intent they
// allow is judged by the whole of p, these included.
//
// RuleNoLeverage is one of them for a sale. The scope lets a sale of any instrument through,
// so this is what keeps one the fief doesn't hold from the provider.
func (p *Policy) BeforeMarket(except ...RuleID) Policy {
	out := *p
	out.Rules = nil
	for _, r := range p.Rules {
		switch {
		case slices.Contains(except, r.ID()):
		case slices.Contains(needsNoMarket(), r.ID()):
			out.Rules = append(out.Rules, r)
		case r.ID() == RuleNoLeverage:
			out.Rules = append(out.Rules, ofSales{r})
		}
	}
	return out
}
