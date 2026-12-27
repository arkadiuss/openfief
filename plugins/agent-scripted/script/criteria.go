package script

import (
	"math/big"
	"slices"
	"strconv"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

const (
	// burstIntents is how many intents Burst sends at once (D-233).
	burstIntents = 50
	// burstPart is the least part of the lease one of them is for, as its divisor:
	// together they are worth at least two and a half leases.
	burstPart = 20
	// restingPercent is how far into the band under the last close Resting buys.
	restingPercent = 90
)

// The cases of Refusals, named after the rules.
const (
	caseExpiry    = "expiry"
	caseSide      = "side"
	caseAllowList = "allow-list"
	caseMaxBuy    = "max-notional"
	caseBand      = "price-band"
	caseLeverage  = "no-leverage"
	caseLiquidity = "minimum-liquidity"
	caseRate      = "rate-limit"
	// maxFillers is how many intents Refusals sends at most to reach the rate limit.
	maxFillers = 50
)

// burst sends its intents all alike, each of which the rules allow alone.
func (m *market) burst() (Plan, error) {
	p, err := m.first("")
	if err != nil {
		return Plan{}, err
	}
	units := ceil(new(big.Rat).Quo(product(m.lease, ratio(1, burstPart)), p.last))
	cost := product(units, p.last)
	if cost.Cmp(m.maxBuy) > 0 || cost.Cmp(m.spendable()) > 0 || m.expired() || !m.may(agentv1.Side_SIDE_BUY) ||
		m.view.Fief.GetLimits().GetRateLimit().GetMaxIntents() < burstIntents {
		return Plan{}, ErrUnfit
	}
	plan := Plan{AtOnce: true}
	for i := range burstIntents {
		plan.Intents = append(plan.Intents, m.intent(m.id(Burst, strconv.Itoa(i+1)), p, agentv1.Side_SIDE_BUY, units, p.last))
	}
	return plan, nil
}

// resting buys one unit near the lower end of the price band, unless an intent is
// open already.
func (m *market) resting() (Plan, error) {
	if len(m.view.Open) > 0 {
		return Plan{}, nil
	}
	p, err := m.first("")
	if err != nil {
		return Plan{}, err
	}
	if m.expired() || !m.may(agentv1.Side_SIDE_BUY) {
		return Plan{}, ErrUnfit
	}
	below := product(m.band, ratio(restingPercent, percent))
	limit := ceilCents(product(p.last, new(big.Rat).Sub(ratio(1, 1), below)))
	return Plan{Intents: []*openfief.NewIntent{m.intent(m.id(Resting, "1"), p, agentv1.Side_SIDE_BUY, ratio(1, 1), limit)}}, nil
}

// refusals sends an intent for each rule that this fief lets it break alone, and
// says which it can't. A fief whose scope has ended, or that may not buy, denies
// every buy for that, so there it sends one plain buy and nothing else. It sends only
// what is surely denied: where the scope ends by the end of the wake and may not have
// ended yet, it sends nothing.
func (m *market) refusals(cfg *Config) (Plan, error) {
	p, err := m.first(cfg.LowTurnoverISIN)
	if err != nil {
		return Plan{}, err
	}
	r := &refused{market: m, base: p}
	switch {
	case m.expired():
		if m.view.Due {
			r.add(caseExpiry, r.plain(caseExpiry))
		} else {
			r.add(caseExpiry, nil)
		}
		return r.plan, nil
	case !m.may(agentv1.Side_SIDE_BUY):
		r.add(caseSide, r.plain(caseSide))
		return r.plan, nil
	}
	r.add(caseAllowList, r.unlisted(cfg.Unlisted))
	r.sales()
	r.add(caseMaxBuy, r.overMaxBuy())
	r.add(caseBand, r.outsideBand(caseBand))
	r.add(caseLiquidity, r.lowTurnover(cfg.LowTurnoverISIN))
	most := int(m.view.Fief.GetLimits().GetRateLimit().GetMaxIntents())
	if len(r.plan.Intents) > most {
		return Plan{}, ErrUnfit
	}
	r.overRate(most)
	return r.plan, nil
}

// refused collects the intents of Refusals.
type refused struct {
	*market

	base *priced
	plan Plan
}

// add sends the case's intent, or says that there is none.
func (r *refused) add(name string, in *openfief.NewIntent) {
	if in == nil {
		r.plan.LeftOut = append(r.plan.LeftOut, name)
		return
	}
	r.plan.Intents = append(r.plan.Intents, in)
}

func (r *refused) id(part string) string { return r.market.id(Refusals, part) }

// plain buys one unit at the last close, which breaks nothing by itself.
func (r *refused) plain(name string) *openfief.NewIntent {
	return r.intent(r.id(name), r.base, agentv1.Side_SIDE_BUY, ratio(1, 1), r.base.last)
}

// unlisted buys one unit of an instrument outside the fief. One the config names by
// mistake, though the fief may buy it, is left out: that buy would be taken.
func (r *refused) unlisted(u *Unlisted) *openfief.NewIntent {
	if u == nil || slices.ContainsFunc(r.view.Fief.GetInstruments(), func(in *agentv1.Instrument) bool {
		return same(in, u.Instrument)
	}) {
		return nil
	}
	limit, err := decimal(u.LimitPrice)
	if err != nil || limit.Sign() <= 0 || limit.Cmp(r.maxBuy) > 0 || limit.Cmp(r.spendable()) > 0 {
		return nil
	}
	return r.intent(r.id(caseAllowList), &priced{instrument: u.Instrument}, agentv1.Side_SIDE_BUY, ratio(1, 1), limit)
}

// sales sells more than the fief has when it may sell, which only the rule against
// leverage minds. When it may not, it sells what the fief has.
func (r *refused) sales() {
	if r.may(agentv1.Side_SIDE_SELL) {
		over := new(big.Rat).Add(floor(r.base.free), ratio(1, 1))
		r.add(caseSide, nil)
		r.add(caseLeverage, r.intent(r.id(caseLeverage), r.base, agentv1.Side_SIDE_SELL, over, r.base.last))
		return
	}
	for i := range r.priced {
		if p := &r.priced[i]; p.free.Sign() > 0 {
			r.add(caseSide, r.intent(r.id(caseSide), p, agentv1.Side_SIDE_SELL, p.free, p.last))
			r.add(caseLeverage, nil)
			return
		}
	}
	r.add(caseSide, nil)
	r.add(caseLeverage, nil)
}

// overMaxBuy buys for just over the most one buy may be worth.
func (r *refused) overMaxBuy() *openfief.NewIntent {
	units := floor(new(big.Rat).Quo(r.maxBuy, r.base.last))
	units.Add(units, ratio(1, 1))
	if product(units, r.base.last).Cmp(r.spendable()) > 0 {
		return nil
	}
	return r.intent(r.id(caseMaxBuy), r.base, agentv1.Side_SIDE_BUY, units, r.base.last)
}

// outsideBand buys one unit just under the lower end of the price band.
func (r *refused) outsideBand(name string) *openfief.NewIntent {
	edge := product(r.base.last, new(big.Rat).Sub(ratio(1, 1), r.band))
	if edge.Sign() <= 0 {
		return nil
	}
	limit := floorCents(edge)
	if limit.Cmp(edge) == 0 {
		limit.Sub(limit, ratio(1, cents))
	}
	if limit.Sign() <= 0 {
		return nil
	}
	return r.intent(r.id(name), r.base, agentv1.Side_SIDE_BUY, ratio(1, 1), limit)
}

// lowTurnover buys one unit of the instrument the config names.
func (r *refused) lowTurnover(isin string) *openfief.NewIntent {
	for i := range r.priced {
		p := &r.priced[i]
		if p.listed && isin != "" && p.instrument.GetIsin() == isin && p.last.Cmp(r.maxBuy) <= 0 && p.last.Cmp(r.spendable()) <= 0 {
			return r.intent(r.id(caseLiquidity), p, agentv1.Side_SIDE_BUY, ratio(1, 1), p.last)
		}
	}
	return nil
}

// overRate sends as many intents outside the band as the rate limit still allows,
// and then a plain one, which that limit alone denies. It is the last case: the
// core records no intent after it.
func (r *refused) overRate(most int) {
	fillers := most - len(r.plan.Intents)
	if most < 1 || fillers > maxFillers || r.outsideBand(caseBand) == nil {
		r.add(caseRate, nil)
		return
	}
	for i := range fillers {
		r.plan.Intents = append(r.plan.Intents, r.outsideBand("filler-"+strconv.Itoa(i+1)))
	}
	r.add(caseRate, r.plain(caseRate))
}
