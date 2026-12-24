package execution

import "slices"

// needsNoMarket has the rules that are judged before the market data is asked for: the
// fief's scope (D-240), its allow-list and the rate limit.
func needsNoMarket() []RuleID {
	return []RuleID{RuleScopeSide, RuleScopeNotional, RuleScopeExpiry, RuleAllowList, RuleRateLimit}
}

// BeforeMarket returns the policy of p's rules that are judged before the owner's
// market-data provider is asked anything, less those of except. An intent that they deny
// needs no price, so the provider is never told of an instrument the fief may not trade,
// and an agent over its rate limit uses up none of the provider's quota. An intent they
// allow is judged by the whole of p, these included.
func (p *Policy) BeforeMarket(except ...RuleID) Policy {
	out := *p
	out.Rules = slices.DeleteFunc(slices.Clone(p.Rules), func(r Rule) bool {
		return !slices.Contains(needsNoMarket(), r.ID()) || slices.Contains(except, r.ID())
	})
	return out
}
