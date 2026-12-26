package execution

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// maybeTraded is an order that may have traded units nobody booked: a buy or a sale that
// may be filled further than is booked, or a sale the broker denies, whose units came back
// and count as bought.
//
// Being unaccounted for explains nothing by itself, or it would hide for as long as it
// lasts that something else is missing. A buy that filled brought units and took cash, and
// a sale the other way round. So a buy explains missing cash only for units the account has
// beyond its ledger, and a sale missing units only for cash that came in (D-281).
type maybeTraded struct {
	currency kernel.Currency
	// stated says that somebody told how much it traded: the broker's list or a cancel's
	// confirmation. Of any other nobody knows whether it traded at all.
	stated bool
	// sure says that the units show it traded what is stated (takeStated).
	sure bool
	// units are how many it traded at the most, and limit is what each cost at the most, or
	// brought at the least for a sale.
	units, limit kernel.Decimal
	// fee is what trading them cost besides, at the most. extra is what else the units cost
	// that came back of a sale the broker denies: what it was booked to bring past its limit.
	fee, extra kernel.Decimal
	// most is what a sale brought at the most, if the broker's list tells (priced).
	most   kernel.Decimal
	priced bool
	// used are the units taken as traded, and gone those of them, for a sale, that the
	// account is short of.
	used, gone kernel.Decimal
}

// left is how many units it may have traded that aren't taken as traded.
func (m *maybeTraded) left() kernel.Decimal { return m.units.Sub(m.used) }

// take takes up to n more of the units as traded, and returns how many it took.
func (m *maybeTraded) take(n kernel.Decimal) kernel.Decimal {
	if n = lesser(n, m.left()); n.Sign() <= 0 {
		return kernel.Decimal{}
	}
	m.used = m.used.Add(n)
	return n
}

// lesser returns the lesser of the two.
func lesser(a, b kernel.Decimal) kernel.Decimal {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

// maybes are those orders of one instrument.
type maybes struct{ buys, sales []*maybeTraded }

// add adds one.
func (m *maybes) add(o *maybeTraded, side Side) {
	switch {
	case o.units.Sign() <= 0:
	case side == SideSell:
		m.sales = append(m.sales, o)
	default:
		m.buys = append(m.buys, o)
	}
}

// byLimit sorts the orders by their limit, which compares only within a currency, so that
// the first ones explain as much as they can. dir is 1 for the lowest first, as of sales, and
// -1 for the highest.
func byLimit(dir int) func(a, b *maybeTraded) int {
	return func(a, b *maybeTraded) int {
		return cmp.Or(strings.Compare(a.currency.String(), b.currency.String()), dir*a.limit.Cmp(b.limit))
	}
}

// explain allows for what the orders that may have traded explain of the figures, once all
// that is booked and may not be in the figures yet is allowed for. certain leaves out that
// units booked lately may be missing from the figure, so that what the account has beyond
// its ledger is no more than the figure shows.
func (a *allowance) explain(b *Books, f *Figures, certain bool) {
	fees := map[kernel.Currency]kernel.Decimal{}
	for in, m := range a.maybe {
		l := leewayOf(a.units, in)
		beyond := f.Units[in].Decimal().Sub(b.Holds.Units[in].Decimal()).Add(l.less)
		if certain {
			beyond = beyond.Sub(l.came)
		}
		a.explainUnits(m, beyond)
		both := a.explainBoth(m)
		a.explainFees(m, both, fees)
		for _, buy := range m.buys {
			l.more = l.more.Add(buy.units)
		}
		for _, sale := range m.sales {
			a.brought(sale)
		}
	}
	a.explainSold(b, f, fees)
}

// brought allows for what the sale brought, if it traded: what the broker's list says at the
// most, and else its limit at the least, and nobody knows how much more.
func (a *allowance) brought(sale *maybeTraded) {
	if sale.used.Sign() <= 0 {
		return
	}
	c := leewayOf(a.cash, sale.currency)
	if sale.priced {
		c.more = c.more.Add(sale.most)
		return
	}
	c.anyMore = true
}

// unitsOf returns the units of the orders somebody told of, or of the others.
func unitsOf(orders []*maybeTraded, stated bool) kernel.Decimal {
	var sum kernel.Decimal
	for _, o := range orders {
		if o.stated == stated {
			sum = sum.Add(o.units)
		}
	}
	return sum
}

// takeStated takes the orders somebody told of as traded in full, if the units fit that, and
// returns what they leave to explain of beyond. Otherwise the figure is of before one of their
// fills, or one never was, and they are like the others.
func (a *allowance) takeStated(m *maybes, beyond kernel.Decimal) kernel.Decimal {
	rest := beyond.Sub(unitsOf(m.buys, true)).Add(unitsOf(m.sales, true))
	if rest.Cmp(unitsOf(m.buys, false)) > 0 || rest.Neg().Cmp(unitsOf(m.sales, false)) > 0 {
		return beyond
	}
	for _, buy := range m.buys {
		if buy.stated {
			buy.sure = true
			a.bought(buy, buy.take(buy.units))
		}
	}
	for _, sale := range m.sales {
		if sale.stated {
			sale.sure = true
			sale.take(sale.units)
		}
	}
	return rest
}

// explainUnits takes as traded what the account has beyond its ledger, or is short of,
// and allows for what the buys cost. Units that came may have been bought in any currency, so
// they are explained in each.
func (a *allowance) explainUnits(m *maybes, beyond kernel.Decimal) {
	slices.SortStableFunc(m.buys, byLimit(-1))
	slices.SortStableFunc(m.sales, byLimit(1))
	short := beyond.Neg()
	beyond = a.takeStated(m, beyond)
	came := beyond
	for i, buy := range m.buys {
		if i > 0 && !buy.currency.Equal(m.buys[i-1].currency) {
			came = beyond
		}
		if buy.sure {
			continue
		}
		took := buy.take(came)
		came = came.Sub(took)
		a.bought(buy, took)
	}
	went := beyond.Neg()
	for _, sale := range m.sales {
		if !sale.sure {
			went = went.Sub(sale.take(went))
		}
		// Of what it sold the account is short only of what no buy brought back. The cash for the
		// rest came like that of any other trade.
		if sale.gone = lesser(sale.used, short); sale.gone.Sign() < 0 {
			sale.gone = kernel.Decimal{}
		}
		short = short.Sub(sale.gone)
		a.spent(sale.currency, sale.used.Sub(sale.gone).Mul(sale.limit).Neg())
	}
}

// bought allows for the units taken of the buy to have cost their limit.
func (a *allowance) bought(buy *maybeTraded, units kernel.Decimal) {
	if units.Sign() <= 0 {
		return
	}
	cost := units.Mul(buy.limit)
	if buy.used.Equal(units) {
		cost = cost.Add(buy.extra)
	}
	a.spent(buy.currency, cost)
}

// explainBoth allows for what the rest of the buys and the sales cost if both traded: the
// units don't show it, since the ones that came are the others that went. It returns the
// currencies in which they may have, also at no loss but for their fees.
func (a *allowance) explainBoth(m *maybes) map[kernel.Currency]bool {
	both := map[kernel.Currency]bool{}
	for _, buy := range m.buys {
		for _, sale := range m.sales {
			n := lesser(buy.left(), sale.left())
			if !buy.currency.Equal(sale.currency) || n.Sign() <= 0 {
				continue
			}
			if both[buy.currency] = true; buy.limit.Cmp(sale.limit) >= 0 {
				a.bought(buy, buy.take(n))
				a.spent(sale.currency, sale.take(n).Mul(sale.limit).Neg())
			}
		}
	}
	return both
}

// explainFees allows for the fees. The units that one order explains several may have traded
// a part of each, so where any of them did, each may have cost its fee. What sales cost whose
// units are gone is taken off what they brought (explainSold), and isn't missing besides, so it
// goes to fees.
func (a *allowance) explainFees(m *maybes, both map[kernel.Currency]bool, fees map[kernel.Currency]kernel.Decimal) {
	for c, sum := range feesOf(m.buys, both) {
		a.spent(c, sum)
	}
	short := map[kernel.Currency]bool{}
	for _, sale := range m.sales {
		short[sale.currency] = short[sale.currency] || sale.gone.Sign() > 0
	}
	for c, sum := range feesOf(m.sales, both) {
		if both[c] || !short[c] {
			a.spent(c, sum)
			continue
		}
		fees[c] = fees[c].Add(sum)
	}
}

// feesOf returns the fees in each currency of the orders that surely traded, and of all the
// others where one of them did or both sides may have.
func feesOf(orders []*maybeTraded, both map[kernel.Currency]bool) map[kernel.Currency]kernel.Decimal {
	may := maps.Clone(both)
	for _, o := range orders {
		if !o.sure && o.used.Sign() > 0 {
			may[o.currency] = true
		}
	}
	out := map[kernel.Currency]kernel.Decimal{}
	for _, o := range orders {
		if o.sure || may[o.currency] {
			out[o.currency] = out[o.currency].Add(o.fee)
		}
	}
	return out
}

// spent allows for that much to have been spent.
func (a *allowance) spent(c kernel.Currency, cost kernel.Decimal) {
	l := leewayOf(a.cash, c)
	l.less = l.less.Add(cost)
}

// explainSold allows for the units that the sales sold, as far as the cash they brought at
// the least, less the fees, is there. When it isn't all there, nobody can tell which sale
// brought what is, so what lacks counts against each of them.
func (a *allowance) explainSold(b *Books, f *Figures, fees map[kernel.Currency]kernel.Decimal) {
	lacks := map[kernel.Currency]kernel.Decimal{}
	for _, m := range a.maybe {
		for _, s := range m.sales {
			if s.gone.Sign() > 0 {
				lacks[s.currency] = lacks[s.currency].Add(s.gone.Mul(s.limit))
			}
		}
	}
	for c := range lacks {
		came := f.Cash[c].Amount().Sub(b.Holds.Cash[c]).Add(leewayOf(a.cash, c).less)
		lacks[c] = lacks[c].Sub(fees[c]).Sub(came)
	}
	for in, m := range a.maybe {
		l := leewayOf(a.units, in)
		for _, s := range m.sales {
			l.less = l.less.Add(s.paidFor(lacks[s.currency]))
		}
	}
}

// unitPlaces is how finely units are counted that were paid for only in part.
const unitPlaces = 8

// paidFor returns how many of the units gone by the sale were paid for, when its currency
// lacks that much cash.
func (m *maybeTraded) paidFor(lacks kernel.Decimal) kernel.Decimal {
	if lacks.Sign() <= 0 {
		return m.gone
	}
	paid := m.gone.Mul(m.limit).Sub(lacks)
	if paid.Sign() <= 0 {
		return kernel.Decimal{}
	}
	units, err := paid.Quo(m.limit, unitPlaces, kernel.RoundDown)
	if err != nil {
		return kernel.Decimal{}
	}
	return units
}
