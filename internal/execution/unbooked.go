package execution

import (
	"slices"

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
	// units are how many it traded at the most, and limit is what each cost at the most, or
	// brought at the least for a sale.
	units, limit kernel.Decimal
	// fee is what trading them cost besides, at the most.
	fee kernel.Decimal
	// used are the units taken as traded, and gone those of them, for a sale, that the
	// account is short of.
	used, gone kernel.Decimal
}

// taken is how many units were taken as traded and what they were worth.
type taken struct{ units, worth kernel.Decimal }

// take takes up to n more of the units as traded, with the fee added for a buy and taken
// off for a sale, once.
func (m *maybeTraded) take(n kernel.Decimal, side Side) taken {
	if n = lesser(n, m.units.Sub(m.used)); n.Sign() <= 0 {
		return taken{}
	}
	worth := n.Mul(m.limit)
	if m.used.IsZero() && side == SideSell {
		worth = worth.Sub(m.fee)
	} else if m.used.IsZero() {
		worth = worth.Add(m.fee)
	}
	m.used = m.used.Add(n)
	return taken{units: n, worth: worth}
}

// lesser returns the lesser of the two.
func lesser(a, b kernel.Decimal) kernel.Decimal {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

// maybes are those orders of one instrument: the buys, those of the highest limit first,
// and the sales, those of the lowest first. So they explain as much as they can.
type maybes struct{ buys, sales []maybeTraded }

// add adds one.
func (m *maybes) add(o *maybeTraded, side Side) {
	if o.units.Sign() <= 0 {
		return
	}
	if side == SideSell {
		m.sales = append(m.sales, *o)
		slices.SortStableFunc(m.sales, func(a, b maybeTraded) int { return a.limit.Cmp(b.limit) })
		return
	}
	m.buys = append(m.buys, *o)
	slices.SortStableFunc(m.buys, func(a, b maybeTraded) int { return b.limit.Cmp(a.limit) })
}

// explain allows for what the orders that may have traded explain of the figures, once all
// that is booked and may not be in the figures yet is allowed for.
func (a *allowance) explain(b *Books, f *Figures) {
	for in, m := range a.maybe {
		l := leewayOf(a.units, in)
		beyond := f.Units[in].Decimal().Sub(b.Holds.Units[in].Decimal()).Add(l.less)
		a.explainUnits(m, beyond)
		a.explainBoth(m)
		for i := range m.buys {
			l.more = l.more.Add(m.buys[i].units)
		}
		for i := range m.sales {
			// It brought its limit at least, and nobody knows how much more.
			c := leewayOf(a.cash, m.sales[i].currency)
			c.anyMore = c.anyMore || m.sales[i].used.Sign() > 0
		}
	}
	a.explainSold(b, f)
}

// explainUnits takes as traded what the account has beyond its ledger, or is short of,
// and allows for what the buys cost.
func (a *allowance) explainUnits(m *maybes, beyond kernel.Decimal) {
	for i := range m.buys {
		took := m.buys[i].take(beyond, SideBuy)
		beyond = beyond.Sub(took.units)
		a.spent(&m.buys[i], took.worth)
	}
	short := beyond.Neg()
	for i := range m.sales {
		m.sales[i].gone = m.sales[i].take(short, SideSell).units
		short = short.Sub(m.sales[i].gone)
	}
}

// explainBoth allows for what the rest of the buys and the sales cost if both traded: the
// units don't show it, since the ones that came are the others that went.
func (a *allowance) explainBoth(m *maybes) {
	for b, s := 0, 0; b < len(m.buys) && s < len(m.sales) && m.buys[b].limit.Cmp(m.sales[s].limit) >= 0; {
		buy, sale := &m.buys[b], &m.sales[s]
		n := lesser(buy.units.Sub(buy.used), sale.units.Sub(sale.used))
		a.spent(buy, buy.take(n, SideBuy).worth)
		a.spent(sale, sale.take(n, SideSell).worth.Neg())
		if buy.used.Equal(buy.units) {
			b++
		}
		if sale.used.Equal(sale.units) {
			s++
		}
	}
}

// spent allows for the order to have cost that.
func (a *allowance) spent(m *maybeTraded, cost kernel.Decimal) {
	l := leewayOf(a.cash, m.currency)
	l.less = l.less.Add(cost)
}

// explainSold allows for the units that the sales sold, as far as the cash they brought at
// the least is there. When it isn't all there, nobody can tell which sale brought what is,
// so what lacks counts against each of them.
func (a *allowance) explainSold(b *Books, f *Figures) {
	lacks := map[kernel.Currency]kernel.Decimal{}
	for _, m := range a.maybe {
		for i := range m.sales {
			if s := &m.sales[i]; s.gone.Sign() > 0 {
				lacks[s.currency] = lacks[s.currency].Add(s.gone.Mul(s.limit)).Sub(s.fee)
			}
		}
	}
	for c := range lacks {
		came := f.Cash[c].Amount().Sub(b.Holds.Cash[c]).Add(leewayOf(a.cash, c).less)
		lacks[c] = lacks[c].Sub(came)
	}
	for in, m := range a.maybe {
		l := leewayOf(a.units, in)
		for i := range m.sales {
			l.less = l.less.Add(m.sales[i].paidFor(lacks[m.sales[i].currency]))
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
