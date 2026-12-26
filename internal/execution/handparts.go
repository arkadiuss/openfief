package execution

import (
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// maxPartSums is over how many different sums of a day's trades partsOf looks for an order's
// quantity. With more it can't tell in good time whether only one set of them has it.
const maxPartSums = 10_000

// partsOf returns the places in m.trades of the trades of one day that together are the order
// o, whole, and whether any such set is there at all. None are returned unless it is certain:
// they are the only set of any day with exactly the order's quantity, none of them may belong to
// another order, and together they aren't priced past the limit either, which trades that were
// each rounded at it can be.
func (m *matching) partsOf(o *HandOrder) ([]int, bool) {
	var parts []int
	sets := 0
	for from := 0; from < len(m.trades); {
		day := m.trades[from].Date
		var of []int
		for ; from < len(m.trades) && m.trades[from].Date == day; from++ {
			if m.fits(o, &m.trades[from]) == HeldPart {
				of = append(of, from)
			}
		}
		found := m.adding(of, o.Quantity)
		if sets += found.ways; found.ways == 1 {
			parts = found.set
		}
	}
	if sets != 1 || m.pastTogether(o, parts) || slices.ContainsFunc(parts, func(i int) bool { return m.others(o.Intent, &m.trades[i]) }) {
		return nil, sets > 0
	}
	return parts, true
}

// severalSets is how many sets of trades adding says there are when there is more than one.
const severalSets = 2

// partSum is the places of trades that have units together, and in how many ways trades do.
type partSum struct {
	units kernel.Quantity
	set   []int
	ways  int
}

// adding returns a set of the trades at the places of whose units are exactly want, and how many
// such sets there are, severalSets also when it can't tell.
func (m *matching) adding(of []int, want kernel.Quantity) partSum {
	sums, at := []partSum{{ways: 1}}, map[string]int{kernel.Quantity{}.String(): 0}
	for _, i := range of {
		// Each trade is in a set once, so it is added to the sums there were before it.
		for _, s := range slices.Clone(sums) {
			units := s.units.Add(m.trades[i].Quantity)
			if units.Cmp(want) > 0 {
				continue
			}
			j, known := at[units.String()]
			if !known {
				j = len(sums)
				at[units.String()] = j
				sums = append(sums, partSum{units: units, set: append(slices.Clone(s.set), i)})
			}
			sums[j].ways = min(sums[j].ways+s.ways, severalSets)
		}
		if len(sums) > maxPartSums {
			return partSum{ways: severalSets}
		}
	}
	if j, found := at[want.String()]; found {
		return sums[j]
	}
	return partSum{}
}

// pastTogether says whether the trades at the places of are together priced past o's limit.
func (m *matching) pastTogether(o *HandOrder, of []int) bool {
	if len(of) == 0 {
		return false
	}
	all := m.trades[of[0]]
	for _, i := range of[1:] {
		total, err := all.Total.Add(m.trades[i].Total)
		if err != nil {
			return true
		}
		all.Quantity, all.Total = all.Quantity.Add(m.trades[i].Quantity), total
	}
	f := all.Fill()
	return f.pastLimit(o.Side, o.Limit)
}

// others says whether t may as well belong to an order other than that of the intent id: it is
// likely that order's, or the owner was asked about it for one of another fief.
func (m *matching) others(id IntentID, t *ImportedTrade) bool {
	return slices.ContainsFunc(m.orders, func(o HandOrder) bool {
		how := m.fits(&o, t)
		return o.Intent != id && (!how.unlikely() || (how != fitsNot && o.asked(t)))
	})
}

// fillOf returns the places in m.trades of the trades that can only be the fill of o: the
// earliest one that is the whole order, or the parts of one day (partsOf). While there is a whole
// one and a set of parts too, it is neither.
func (m *matching) fillOf(o *HandOrder) []int {
	parts, some := m.partsOf(o)
	whole := func(t ImportedTrade) bool { return m.fits(o, &t) == fitsAll }
	if !slices.ContainsFunc(m.trades, whole) {
		return parts
	}
	if some {
		return nil
	}
	if i := slices.IndexFunc(m.trades, func(t ImportedTrade) bool { return whole(t) && !m.doubtful(o.Fief, &t) }); i >= 0 {
		return []int{i}
	}
	return nil
}

// take takes the order at i and its trades at the places of out of what is left, and returns
// their matches.
func (m *matching) take(i int, of []int) []HandMatch {
	id := m.orders[i].Intent
	out := make([]HandMatch, 0, len(of))
	taken := make([]fiefs.FillID, 0, len(of))
	for _, j := range of {
		taken = append(taken, m.trades[j].ID)
		out = append(out, HandMatch{id, m.trades[j].ID})
	}
	m.orders = slices.Delete(m.orders, i, i+1)
	m.trades = slices.DeleteFunc(m.trades, func(t ImportedTrade) bool { return slices.Contains(taken, t.ID) })
	return out
}
