package execution

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrInvalidParams reports a rule's parameters that are missing, unreadable,
// out of range or not the rule's. The rule then decides nothing, and
// Policy.Evaluate fails closed.
var ErrInvalidParams = errors.New("invalid rule parameters")

// The rule types that ship with OpenFief, a closed set (D-242). A fief's
// policy has all of them (NewPolicy).
const (
	// RuleAllowList allows a buy only of the instruments of ParamInstruments.
	RuleAllowList RuleID = "instrument.allow-list"
	// RuleLimitOnly allows only an intent with a limit price.
	RuleLimitOnly RuleID = "order.limit-only"
	// RulePriceBand allows only a limit price within ParamWidthPercent of the
	// latest quote (D-243).
	RulePriceBand RuleID = "price-band"
	// RuleRateLimit allows at most ParamMaxIntents intents in ParamWindow.
	RuleRateLimit RuleID = "rate-limit"
	// RuleNoLeverage allows a buy only within the lease and a sale only of
	// units the fief holds.
	RuleNoLeverage RuleID = "no-leverage"
	// RuleMinimumLiquidity allows only an instrument whose average daily
	// turnover is at least ParamMinTurnover (D-273).
	RuleMinimumLiquidity RuleID = "minimum-liquidity"
)

// The parameters of the built-in rules. A rule needs every one of its own and
// takes no other.
const (
	// ParamInstruments is the allow-list: whole instruments separated by commas, at least
	// one, each its ISIN, a slash and its symbol.
	ParamInstruments = "instruments"
	// ParamWidthPercent is the price band's width on each side of the quote,
	// in percent of the quote: a decimal above 0 and under 100.
	ParamWidthPercent = "width_percent"
	// ParamMaxIntents is how many intents the window takes, a whole number of
	// at least 1.
	ParamMaxIntents = "max_intents"
	// ParamWindow is the rate limit's window, a positive Go duration such as
	// "1h" or "24h".
	ParamWindow = "window"
	// ParamMinTurnover is the lowest average daily turnover, a decimal amount
	// in ParamCurrency. Zero switches the rule off.
	ParamMinTurnover = "min_turnover"
	// ParamCurrency is ParamMinTurnover's currency, an ISO 4217 code.
	ParamCurrency = "currency"
)

// builtInVersion is the version of every built-in rule. A rule whose decisions
// change gets a new one.
const builtInVersion = "1"

// liquidityVersion is the minimum-liquidity rule's version: 2 since it reads an
// average of turnoverDays, where 1 read the last trading day alone.
const liquidityVersion = "2"

// bandVersion is the price-band rule's version: 2 since it measures from the last
// close where the open session has no quote (D-278).
const bandVersion = "2"

// allowListVersion is the allow-list rule's version: 2 compares the whole instrument, where
// 1 let any symbol of a listed ISIN through, and 3 is for buys alone.
const allowListVersion = "3"

// rateLimitVersion is the rate-limit rule's version: 2 since it counts the attempts that
// came to nothing, where 1 counted the intents alone.
const rateLimitVersion = "2"

// turnoverDays is how many completed trading days the minimum-liquidity rule
// averages the turnover over (D-273).
const turnoverDays = 20

// percentBase is the whole a percentage is a part of.
const percentBase = 100

// Activity is what the fief's agent submitted.
type Activity struct {
	// Submitted has every intent of the agent's submitted by now, whatever became
	// of it. The one under evaluation may be among them: the rate limit leaves it
	// out by its ID. Those older than the rate limit's
	// window may be left out, and the owner's sell-all isn't the agent's (D-271).
	Submitted []Submission
	// Repeats are other times the agent sent an intent before, told without its ID, such as
	// under the ID of the one under evaluation. Each counts, whatever became of it.
	Repeats []time.Time
}

// Submission is one intent the agent submitted, and when.
type Submission struct {
	Intent IntentID
	At     time.Time
}

// others returns how many intents other than the one with ID id were submitted
// at from or later, with how often that one was sent before.
func (a *Activity) others(id IntentID, from time.Time) int {
	count := 0
	for _, s := range a.Submitted {
		if s.Intent != id && !s.At.Before(from) {
			count++
		}
	}
	for _, at := range a.Repeats {
		if !at.Before(from) {
			count++
		}
	}
	return count
}

// unread says whether a submission lacks its intent's ID or its time.
func (a *Activity) unread() bool {
	return slices.ContainsFunc(a.Repeats, time.Time.IsZero) || slices.ContainsFunc(a.Submitted, func(s Submission) bool { return s.Intent == "" || s.At.IsZero() })
}

// TradingDay is what an instrument traded on its market in one completed
// trading day.
type TradingDay struct {
	Date kernel.Date
	// Volume is the units traded, zero on a day with no trade.
	Volume kernel.Quantity
	// Close is the day's closing price of one unit.
	Close kernel.Money
}

// Turnover is what an instrument traded on its market in its last 20 completed
// trading days, a day's turnover being its volume times its close (D-273).
type Turnover struct {
	// Days are those of the last 20 completed trading days whose volume is
	// known, in any order. One with no volume is left out, never replaced by an
	// earlier day. The caller knows the calendar; this package reads no clock.
	Days []TradingDay
}

// total returns the turnover of all the days together, in currency c, and
// false unless they are 20 different days, each with a volume that isn't
// negative and a positive close in c.
func (t *Turnover) total(c kernel.Currency) (kernel.Decimal, bool) {
	if len(t.Days) != turnoverDays {
		return kernel.Decimal{}, false
	}
	total := kernel.Decimal{}
	seen := make(map[kernel.Date]bool, turnoverDays)
	for _, d := range t.Days {
		if d.Date.IsZero() || seen[d.Date] || d.Volume.Sign() < 0 || d.Close.Sign() <= 0 || !d.Close.Currency().Equal(c) {
			return kernel.Decimal{}, false
		}
		seen[d.Date] = true
		total = total.Add(d.Close.Mul(d.Volume.Decimal()).Amount())
	}
	return total, true
}

// NewPolicy returns the policy of a fief: every built-in rule, with the
// parameters the owner set for each. version names this set of rules and
// parameters, so the caller gives a new one when either changes. It fails with
// ErrInvalidParams when a rule's parameters are missing or unreadable or belong
// to no built-in rule, and with ErrInvalidDecision without a version.
func NewPolicy(version string, params map[RuleID]RuleParams) (Policy, error) {
	if version == "" {
		return Policy{}, fmt.Errorf("%w: no policy version", ErrInvalidDecision)
	}
	p := Policy{Version: version, Params: map[RuleID]RuleParams{}}
	for _, b := range builtIn() {
		if err := b.check(params[b.id]); err != nil {
			return Policy{}, fmt.Errorf("rule %s: %w", b.id, err)
		}
		p.Rules = append(p.Rules, b.rule())
		p.Params[b.id] = params[b.id].clone()
	}
	for id := range params {
		if _, known := p.Params[id]; !known {
			return Policy{}, fmt.Errorf("%w: %q is no built-in rule", ErrInvalidParams, id)
		}
	}
	return p, nil
}

// BuiltInRules returns the six rule types of D-242, in the order a decision
// names them.
//
// Each allows or denies an intent, a buy or a sale alike, but for the allow-list, which is
// for buys alone (buysOnly). One that lacks what
// it must read from the state, or finds it unusable, denies the intent and so
// names itself, apart from a quote that isn't there or is too old, or a turnover that isn't there, which is
// missing data (MissingDataError) for the evaluation to judge; one that lacks its parameters, or can't read them, fails with
// ErrInvalidParams, and the evaluation with it (D-248). Comparisons are exact in
// decimal: no rule rounds or divides.
func BuiltInRules() []Rule {
	built := builtIn()
	rules := make([]Rule, 0, len(built))
	for _, b := range built {
		rules = append(rules, b.rule())
	}
	return rules
}

// builtInRule is a built-in rule: its ID, and a function that reads its
// parameters and returns what it decides with them.
type builtInRule struct {
	id      RuleID
	version string
	read    func(RuleParams) (verdict, error)
}

// verdict says whether a rule whose parameters are read allows the intent, or
// fails with a *MissingDataError when it can't.
type verdict func(i *Intent, s *RuleState) (bool, error)

// always returns the verdict of a rule whose data is never missing.
func always(allows func(i *Intent, s *RuleState) bool) verdict {
	return func(i *Intent, s *RuleState) (bool, error) { return allows(i, s), nil }
}

// buysOnly returns read for a rule that limits what an agent may acquire: it allows every
// sale, so the agent can always sell what its fief holds, whole and in one order, whatever
// the owner has tightened since. How much it may sell is for RuleNoLeverage.
func buysOnly(read func(RuleParams) (verdict, error)) func(RuleParams) (verdict, error) {
	return func(params RuleParams) (verdict, error) {
		judge, err := read(params)
		if err != nil {
			return nil, err
		}
		return func(i *Intent, s *RuleState) (bool, error) {
			if i.Side == SideSell {
				return true, nil
			}
			return judge(i, s)
		}, nil
	}
}

// builtIn returns the built-in rules.
func builtIn() []builtInRule {
	return []builtInRule{
		{RuleAllowList, allowListVersion, buysOnly(allowList)},
		{RuleLimitOnly, builtInVersion, limitOnly},
		{RulePriceBand, bandVersion, priceBand},
		{RuleRateLimit, rateLimitVersion, rateLimit},
		{RuleNoLeverage, builtInVersion, noLeverage},
		{RuleMinimumLiquidity, liquidityVersion, minimumLiquidity},
	}
}

// check fails unless the rule can read params.
func (b builtInRule) check(params RuleParams) error {
	_, err := b.read(params)
	return err
}

// rule returns b as a RuleFunc.
func (b builtInRule) rule() RuleFunc {
	return RuleFunc{RuleID: b.id, RuleVersion: b.version, Fn: func(params RuleParams, i *Intent, s *RuleState) (Outcome, error) {
		judge, err := b.read(params)
		if err != nil {
			return "", err
		}
		allows, err := judge(i, s)
		switch {
		case err != nil:
			return "", err
		case !allows:
			return OutcomeDeny, nil
		}
		return OutcomeAllow, nil
	}}
}

// allowList allows an intent for an instrument on the list, whose ISIN and symbol
// both match: another listing of the same ISIN has another price and another market.
func allowList(params RuleParams) (verdict, error) {
	if err := params.only(ParamInstruments); err != nil {
		return nil, err
	}
	var listed []ledger.Instrument
	for name := range strings.SplitSeq(params[ParamInstruments], ",") {
		code, symbol, _ := strings.Cut(strings.TrimSpace(name), "/")
		isin, err := ledger.ParseISIN(code)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidParams, ParamInstruments, err)
		}
		in := ledger.Instrument{ISIN: isin, Symbol: symbol}
		if err := in.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidParams, ParamInstruments, err)
		}
		listed = append(listed, in)
	}
	return always(func(i *Intent, _ *RuleState) bool { return slices.Contains(listed, i.Instrument) }), nil
}

// Lists says whether p's allow-list has the instrument, as RuleAllowList judges it.
func (p *Policy) Lists(in ledger.Instrument) bool {
	judge, err := allowList(p.Params[RuleAllowList])
	if err != nil {
		return false // no policy is made of such a list
	}
	listed, err := judge(&Intent{Request: Request{Instrument: in}}, nil)
	return err == nil && listed
}

// limitOnly allows an intent with a limit price above zero. An intent has no
// other order type and Submit refuses one without a limit, so this holds for
// an intent that came to the rules another way.
func limitOnly(params RuleParams) (verdict, error) {
	return always(func(i *Intent, _ *RuleState) bool { return hasLimit(i) }), params.only()
}

// priceBand allows a limit price no further from the latest quote than the
// width, above or below and for a buy or a sale; a limit exactly at an edge is
// within it. The width is a percentage of the quote, compared without dividing:
// |limit - quote| * 100 <= width * quote. The quote is the latest price the
// connector has, the last close included. With none, or one in another currency
// than the limit, the quote is missing, and so is it, with its age, when the price
// is more than five trading days old (D-278).
func priceBand(params RuleParams) (verdict, error) {
	if err := params.only(ParamWidthPercent); err != nil {
		return nil, err
	}
	width, err := params.positive(ParamWidthPercent)
	if err != nil {
		return nil, err
	}
	hundred := kernel.NewDecimal(percentBase, 0)
	if width.Cmp(hundred) >= 0 {
		return nil, fmt.Errorf("%w: %s is under 100", ErrInvalidParams, ParamWidthPercent)
	}
	return func(i *Intent, s *RuleState) (bool, error) {
		if !hasLimit(i) {
			return false, nil
		}
		q, ok := s.Quotes[i.Instrument]
		if !ok || !q.WellFormed() || !q.Price.Currency().Equal(i.Limit.Currency()) {
			return false, &MissingDataError{Data: DataQuote}
		}
		if q.TooOld() {
			return false, &MissingDataError{Data: DataQuoteTooOld, AgeTradingDays: q.AgeTradingDays}
		}
		gap := i.Limit.Amount().Sub(q.Price.Amount())
		if gap.Sign() < 0 {
			gap = gap.Neg()
		}
		return gap.Mul(hundred).Cmp(width.Mul(q.Price.Amount())) <= 0, nil
	}, nil
}

// rateLimit allows an intent when fewer than the maximum others were submitted in
// the window that ends now. It is judged when the intent is sent and not when the
// owner approves it (Policy.EvaluateAtRouting; D-277). One submitted exactly a window ago is still in it, and
// one dated after now counts too, as a wrong clock must not make room. It
// denies when it isn't told the time or the fief's activity, or a submission
// has no ID or time.
func rateLimit(params RuleParams) (verdict, error) {
	if err := params.only(ParamMaxIntents, ParamWindow); err != nil {
		return nil, err
	}
	most, err := strconv.Atoi(params[ParamMaxIntents])
	if err != nil || most < 1 {
		return nil, fmt.Errorf("%w: %s is a whole number of at least 1", ErrInvalidParams, ParamMaxIntents)
	}
	window, err := time.ParseDuration(params[ParamWindow])
	if err != nil || window <= 0 {
		return nil, fmt.Errorf("%w: %s is a duration above 0", ErrInvalidParams, ParamWindow)
	}
	return always(func(i *Intent, s *RuleState) bool {
		if s.Now.IsZero() || s.Activity == nil || s.Activity.unread() {
			return false
		}
		return s.Activity.others(i.ID, s.Now.Add(-window)) < most
	}), nil
}

// noLeverage allows a buy whose notional at its limit is at most what the lease
// has available, in the lease's currency, and a sale of at most the units the
// fief holds that no other sale reserved. So the agent spends no money the fief
// doesn't have and sells nothing short. The order's fee is not counted here: the
// lease's reservation adds it and refuses what it can't cover (D-241). An
// instrument that is leveraged itself is for the allow-list to keep out.
func noLeverage(params RuleParams) (verdict, error) {
	return always(func(i *Intent, s *RuleState) bool {
		if s.Fief == nil || s.Fief.ID != i.Fief || i.Quantity.Sign() <= 0 {
			return false
		}
		if i.Side == SideSell {
			return i.Quantity.Cmp(s.Fief.Budget.FreeUnits(i.Instrument)) <= 0
		}
		if i.Side != SideBuy || !hasLimit(i) {
			return false
		}
		over, err := i.Limit.Mul(i.Quantity.Decimal()).Cmp(s.Fief.Budget.Available())
		return err == nil && over <= 0
	}), params.only()
}

// minimumLiquidity allows an instrument whose average daily turnover over its
// last 20 completed trading days is at least the minimum, in the same currency,
// compared without dividing: the days' turnover together is at least 20 times
// the minimum. It denies with fewer days, or one it can't use (Turnover); a
// turnover that isn't there at all is missing data. A
// minimum of zero switches the rule off: it allows every instrument and reads
// no turnover (D-273).
func minimumLiquidity(params RuleParams) (verdict, error) {
	if err := params.only(ParamMinTurnover, ParamCurrency); err != nil {
		return nil, err
	}
	least, err := params.notNegative(ParamMinTurnover)
	if err != nil {
		return nil, err
	}
	currency, err := kernel.ParseCurrency(params[ParamCurrency])
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidParams, ParamCurrency, err)
	}
	if least.IsZero() {
		return always(func(*Intent, *RuleState) bool { return true }), nil
	}
	least = least.Mul(kernel.NewDecimal(turnoverDays, 0))
	return func(i *Intent, s *RuleState) (bool, error) {
		t, read := s.Turnovers[i.Instrument]
		if !read {
			return false, &MissingDataError{Data: DataTurnover}
		}
		total, ok := t.total(currency)
		return ok && total.Cmp(least) >= 0, nil
	}, nil
}

// hasLimit says whether i has a limit price above zero in a currency.
func hasLimit(i *Intent) bool { return i.Limit.Sign() > 0 && !i.Limit.Currency().IsZero() }

// only fails unless p has exactly the parameters names.
func (p RuleParams) only(names ...string) error {
	for _, n := range names {
		if p[n] == "" {
			return fmt.Errorf("%w: %s is missing", ErrInvalidParams, n)
		}
	}
	for n := range p {
		if !slices.Contains(names, n) {
			return fmt.Errorf("%w: %q is no parameter of the rule", ErrInvalidParams, n)
		}
	}
	return nil
}

// positive returns the parameter name as a decimal above 0.
func (p RuleParams) positive(name string) (kernel.Decimal, error) {
	d, err := p.notNegative(name)
	if err != nil {
		return kernel.Decimal{}, err
	}
	if d.IsZero() {
		return kernel.Decimal{}, fmt.Errorf("%w: %s is above 0", ErrInvalidParams, name)
	}
	return d, nil
}

// notNegative returns the parameter name as a decimal of at least 0.
func (p RuleParams) notNegative(name string) (kernel.Decimal, error) {
	d, err := kernel.ParseDecimal(p[name])
	if err != nil {
		return kernel.Decimal{}, fmt.Errorf("%w: %s: %w", ErrInvalidParams, name, err)
	}
	if d.Sign() < 0 {
		return kernel.Decimal{}, fmt.Errorf("%w: %s is not negative", ErrInvalidParams, name)
	}
	return d, nil
}

// clone returns a copy of p, which is never nil.
func (p RuleParams) clone() RuleParams {
	out := RuleParams{}
	maps.Copy(out, p)
	return out
}
