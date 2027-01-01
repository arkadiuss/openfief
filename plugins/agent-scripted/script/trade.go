package script

import (
	"math/big"
	"slices"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// How Trade trades.
const (
	// averageDays is over how many closes it averages: few, so that it trades every few days.
	averageDays = 3
	// knownDays is how many closes it waits for: as many trading days as a fief's
	// minimum-liquidity rule looks at, which would deny whatever it sent before.
	knownDays = 20
	// parts is how many buys the lease is meant for.
	parts = 4
	// smallest is the least part of the lease it buys for, as its divisor.
	smallest = 20
	// discount is how far under the last close it buys, in thousandths, so that
	// some orders are filled the next day and some never.
	discount = 5
	thousand = 1000
	// bandPart is the part of the price band it stays within, as its divisor, so that a
	// narrow band denies nothing.
	bandPart = 2
	// symbolLetters is how much of a symbol an intent's ID shows.
	symbolLetters = 20
)

// trade buys an instrument the fief doesn't hold while its last close is under its
// average, and sells all of one it holds once the close is at it or above. What it
// does follows from the last day with a close, the holdings, the open intents and
// the closes alone. The IDs are of that day too, so another wake on the same day
// can't trade twice, and a pod goes on from where a seed run ended.
func (m *market) trade() Plan {
	var plan Plan
	if m.expired() {
		return plan
	}
	var day string
	for i := range m.priced {
		day = max(day, m.priced[i].day)
	}
	left := m.spendable()
	for i := range m.priced {
		p := &m.priced[i]
		if p.day != day || len(p.closes) < knownDays || m.open(p.instrument) {
			continue
		}
		if in, cost := m.tradeOne(p, left); in != nil {
			plan.Intents = append(plan.Intents, in)
			left = new(big.Rat).Sub(left, cost)
		}
	}
	return plan
}

// tradeOne returns the day's intent for an instrument, or nil, and what it costs at
// most.
func (m *market) tradeOne(p *priced, left *big.Rat) (*openfief.NewIntent, *big.Rat) {
	mean := new(big.Rat)
	for _, c := range p.closes[len(p.closes)-averageDays:] {
		mean.Add(mean, c)
	}
	mean.Quo(mean, ratio(averageDays, 1))
	id := "trade-" + p.day + "-" + slug(p.instrument.GetIsin(), len(p.instrument.GetIsin())) + "-" +
		slug(p.instrument.GetSymbol(), symbolLetters)
	if p.held {
		if p.free.Sign() <= 0 || !m.may(agentv1.Side_SIDE_SELL) || p.last.Cmp(mean) < 0 {
			return nil, nil
		}
		return m.intent(id, p, agentv1.Side_SIDE_SELL, p.free, p.last), new(big.Rat)
	}
	if !p.listed || !m.may(agentv1.Side_SIDE_BUY) || p.last.Cmp(mean) >= 0 {
		return nil, nil
	}
	return m.dip(id, p, left)
}

// dip returns a buy of an instrument a little under its last close.
func (m *market) dip(id string, p *priced, left *big.Rat) (*openfief.NewIntent, *big.Rat) {
	below := least(ratio(discount, thousand), product(m.band, ratio(1, bandPart)))
	limit := ceilCents(product(p.last, new(big.Rat).Sub(ratio(1, 1), below)))
	budget := least(product(m.lease, ratio(1, parts)), m.maxBuy, left)
	units := floor(new(big.Rat).Quo(budget, limit))
	cost := product(units, limit)
	if units.Sign() <= 0 || cost.Cmp(product(m.lease, ratio(1, smallest))) < 0 {
		return nil, nil
	}
	return m.intent(id, p, agentv1.Side_SIDE_BUY, units, limit), cost
}

// open reports whether an intent for the instrument may still be filled.
func (m *market) open(in *agentv1.Instrument) bool {
	return slices.ContainsFunc(m.view.Open, func(i *agentv1.Intent) bool { return same(i.GetInstrument(), in) })
}

// least returns the smallest of the numbers.
func least(first *big.Rat, rest ...*big.Rat) *big.Rat {
	for _, r := range rest {
		if r.Cmp(first) < 0 {
			first = r
		}
	}
	return first
}
