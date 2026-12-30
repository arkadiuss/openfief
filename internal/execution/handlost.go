package execution

import (
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// LostTrade is what the import lost of the fills of Intent.
type LostTrade struct {
	Intent IntentID
	// Trade is one of them, with the units of all that the import has under no name any more, and
	// what those cost or brought and their fee. Either is of no currency where that can't be told.
	Trade ImportedTrade
	// Fills are the fills that were lost, all or in part.
	Fills []ImportedTrade
}

// RenamedTrade is a transaction that the owner said is fills the import had lost, under another
// name. More is what it had besides them, booked as a fill of its own, nil for nothing.
type RenamedTrade struct {
	Trade ImportedTrade
	More  *ImportedTrade
}

// LostOf returns what the import lost of the fills of the intent: gone are those it doesn't have
// under their own name any more, and renamed is what it has of the intent's under others. It
// returns false when nothing is missing.
func LostOf(id IntentID, gone []ImportedTrade, renamed []RenamedTrade) (LostTrade, bool) {
	if len(gone) == 0 {
		return LostTrade{}, false
	}
	out := LostTrade{Intent: id, Trade: gone[0], Fills: gone}
	for i := range gone[1:] {
		out.Trade.add(&gone[1+i])
	}
	for i := range renamed {
		out.Trade.less(&renamed[i].Trade)
		if more := renamed[i].More; more != nil {
			out.Trade.add(more)
		}
	}
	return out, out.Trade.Quantity.Sign() > 0
}

// add adds o's units, total and fee to t's.
func (t *ImportedTrade) add(o *ImportedTrade) {
	t.Quantity = t.Quantity.Add(o.Quantity)
	t.Total, t.Fee = sumOf(t.Total, o.Total), sumOf(t.Fee, o.Fee)
}

// less takes o's units, total and fee off t's.
func (t *ImportedTrade) less(o *ImportedTrade) {
	t.Quantity = t.Quantity.Sub(o.Quantity)
	t.Total, t.Fee = sumOf(t.Total, o.Total.Neg()), sumOf(t.Fee, o.Fee.Neg())
}

// sumOf returns a and b together, where one that is nothing may be in any currency, and money of
// no currency when they can't be added.
func sumOf(a, b kernel.Money) kernel.Money {
	switch {
	case !a.Currency().IsZero() && !b.Currency().IsZero() && b.Amount().Sign() == 0:
		return a
	case !a.Currency().IsZero() && !b.Currency().IsZero() && a.Amount().Sign() == 0:
		return b
	}
	sum, err := a.Add(b)
	if err != nil {
		return kernel.Money{}
	}
	return sum
}

// returned returns the trades held for each lost one they may be, by themselves or with more of
// the order, and notes the intents that any is held for. All of them are asked about, however
// well another fits: a yes to one as another part of the order would book the lost units in it
// a second time.
func (m *matching) returned(trades []ImportedTrade, lost []LostTrade) []HeldTrade {
	out := make([]HeldTrade, 0, len(lost))
	for i := range lost {
		was := &lost[i]
		for j := range trades {
			t := &trades[j]
			why := HeldLost
			switch {
			case m.denies(HandMatch{was.Intent, t.ID}) || !was.dated(t):
				continue
			case t.Quantity.Cmp(was.Trade.Quantity) <= 0:
			case m.mayMerge(t, was):
				why = HeldMerged
			default:
				continue
			}
			out = append(out, HeldTrade{HandMatch{was.Intent, t.ID}, why, was.Trade.Instrument.Symbol, t.Instrument.Symbol})
			m.unsure = append(m.unsure, was.Intent)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// denies says whether the owner said that the trade isn't the intent's lost one, or not the
// intent's at all.
func (m *matching) denies(pair HandMatch) bool {
	return slices.Contains(m.denied, pair) || slices.Contains(m.notLost, pair)
}

// mayMerge says whether t, which has more units than the lost fills of was, may be them and more
// of their order in one: it has no more than they and what is left of the order. Of an order
// that ended, only a trade the owner was asked about before can be.
func (m *matching) mayMerge(t *ImportedTrade, was *LostTrade) bool {
	return slices.ContainsFunc(m.orders, func(o HandOrder) bool {
		return o.Intent == was.Intent && (!o.Ended || o.asked(t)) && t.Quantity.Cmp(was.Trade.Quantity.Add(o.Quantity)) <= 0
	})
}

// Rest returns what t has besides the lost fills, if it is them and more: a trade of the units
// that are left, for what it cost or brought and its fee less theirs. A fee that is less than
// theirs leaves none. It returns false where that can't be told: t cost no more than they, or it
// or its fee is in another currency.
func (l *LostTrade) Rest(t *ImportedTrade) (ImportedTrade, bool) {
	out := *t
	out.less(&l.Trade)
	if out.Fee.Currency().IsZero() || !out.Total.Currency().Equal(t.Total.Currency()) || l.Trade.Total.Amount().Sign() <= 0 {
		return ImportedTrade{}, false
	}
	if out.Fee.Sign() < 0 && t.Fee.Sign() >= 0 {
		out.Fee = kernel.NewMoney(kernel.Decimal{}, t.Fee.Currency())
	}
	return out, l.dated(t) && out.Quantity.Sign() > 0 && out.price().Sign() > 0
}

// dated says whether t may be one of the lost fills by all but its units: it is of their
// instrument and side, and dated near one of them (ImportedTrade.MayBe).
func (l *LostTrade) dated(t *ImportedTrade) bool {
	return slices.ContainsFunc(l.Fills, func(f ImportedTrade) bool {
		f.Quantity = t.Quantity
		return t.MayBe(&f)
	})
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
