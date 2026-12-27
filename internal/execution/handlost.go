package execution

import (
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// LostTrade is what the import lost of the fills of Intent.
type LostTrade struct {
	Intent IntentID
	// Trade is one of them, with the units of all that the import has under no name any more.
	Trade ImportedTrade
	// Fills are those of which it has nothing under another name yet.
	Fills []ImportedTrade
}

// returned returns the trades held for each lost one they may be, and notes the intents that any
// is held for.
func (m *matching) returned(trades []ImportedTrade, lost []LostTrade) []HeldTrade {
	var out []HeldTrade
	for i := range lost {
		was := &lost[i]
		may := m.lostOnes(trades, was)
		for j := range may {
			t := &may[j]
			out = append(out, HeldTrade{HandMatch{was.Intent, t.ID}, HeldLost, was.Trade.Instrument.Symbol, t.Instrument.Symbol})
		}
		whole := slices.ContainsFunc(may, func(t ImportedTrade) bool { return t.Quantity.Equal(was.Trade.Quantity) }) || len(was.fillByFill(may)) > 0
		for j := range trades {
			t := &trades[j]
			if !m.mayMerge(t, was, whole) {
				continue
			}
			if _, ok := was.Rest(t); !ok {
				// What of it would be the rest can't be told, so only the owner can say what it is.
				m.unsure = append(m.unsure, was.Intent)
				continue
			}
			out = append(out, HeldTrade{HandMatch{was.Intent, t.ID}, HeldMerged, was.Trade.Instrument.Symbol, t.Instrument.Symbol})
		}
	}
	for i := range out {
		m.unsure = append(m.unsure, out[i].Intent)
	}
	return out
}

// denies says whether the owner said that the trade isn't the intent's lost one, or not the
// intent's at all.
func (m *matching) denies(pair HandMatch) bool {
	return slices.Contains(m.denied, pair) || slices.Contains(m.notLost, pair)
}

// lostOnes returns the trades that may be was under other names: those of the units of its fills
// where there is one for each fill, else those of all its units, else every one that isn't more.
// What the others are is then no question of the lost fill.
func (m *matching) lostOnes(trades []ImportedTrade, was *LostTrade) []ImportedTrade {
	var may, whole []ImportedTrade
	for i := range trades {
		t := &trades[i]
		if m.denies(HandMatch{was.Intent, t.ID}) || !t.MayBe(&was.Trade) {
			continue
		}
		may = append(may, *t)
		if t.Quantity.Equal(was.Trade.Quantity) {
			whole = append(whole, *t)
		}
	}
	if same := was.fillByFill(may); len(same) > 0 {
		return same
	}
	if len(whole) > 0 {
		return whole
	}
	return may
}

// mayMerge says whether t may be the lost fills of was and more of their order in one: it has more
// units than they, and no more than they and what is left of the order. While another trade is
// like the lost ones (whole), one that has no more than what is left is a part of its own.
func (m *matching) mayMerge(t *ImportedTrade, was *LostTrade, whole bool) bool {
	i := slices.IndexFunc(m.orders, func(o HandOrder) bool { return o.Intent == was.Intent && !o.Ended })
	if i < 0 || m.denies(HandMatch{was.Intent, t.ID}) || t.Quantity.Cmp(was.Trade.Quantity) <= 0 {
		return false
	}
	units, left := was.Trade, m.orders[i].Quantity
	units.Quantity = t.Quantity
	return t.MayBe(&units) && t.Quantity.Cmp(was.Trade.Quantity.Add(left)) <= 0 && (!whole || t.Quantity.Cmp(left) > 0)
}

// Rest returns what t has besides the lost fills, if it may be them and more: a trade of the units
// that are left, for what it cost or brought and its fee less theirs. A fee that is less than
// theirs, or in another currency, leaves none, or t's own. It returns false for a t that can't
// be, and while some of the lost fills' units have another name.
func (l *LostTrade) Rest(t *ImportedTrade) (ImportedTrade, bool) {
	units := l.Trade
	units.Quantity = t.Quantity
	if !t.MayBe(&units) {
		return ImportedTrade{}, false
	}
	out, gone := *t, kernel.Quantity{}
	for i := range l.Fills {
		f := &l.Fills[i]
		total, err := out.Total.Add(f.Total.Neg())
		if err != nil {
			return ImportedTrade{}, false
		}
		gone = gone.Add(f.Quantity)
		out.Quantity, out.Total = out.Quantity.Sub(f.Quantity), total
		if fee, err := out.Fee.Add(f.Fee.Neg()); err == nil {
			out.Fee = fee
		}
	}
	if out.Fee.Sign() < 0 && t.Fee.Sign() >= 0 {
		out.Fee = kernel.NewMoney(kernel.Decimal{}, t.Fee.Currency())
	}
	return out, gone.Equal(l.Trade.Quantity) && out.Quantity.Sign() > 0 && out.price().Sign() > 0
}

// fillByFill returns those of the trades that have the units of one of l's fills, and none unless
// there is one for each of them.
func (l *LostTrade) fillByFill(trades []ImportedTrade) []ImportedTrade {
	of := func(units kernel.Quantity, in []ImportedTrade) []ImportedTrade {
		var out []ImportedTrade
		for i := range in {
			if in[i].Quantity.Equal(units) {
				out = append(out, in[i])
			}
		}
		return out
	}
	for i := range l.Fills {
		units := l.Fills[i].Quantity
		if len(of(units, trades)) < len(of(units, l.Fills)) {
			return nil
		}
	}
	var out []ImportedTrade
	for i := range trades {
		if len(of(trades[i].Quantity, l.Fills)) > 0 {
			out = append(out, trades[i])
		}
	}
	return out
}

// Together says whether t is all of the fills, by their units and what they cost or brought.
func (t *ImportedTrade) Together(fills []ImportedTrade) bool {
	units, total := kernel.Quantity{}, kernel.NewMoney(kernel.Decimal{}, t.Total.Currency())
	for i := range fills {
		sum, err := total.Add(fills[i].Total)
		if err != nil {
			return false
		}
		units, total = units.Add(fills[i].Quantity), sum
	}
	return units.Equal(t.Quantity) && total.Equal(t.Total)
}
