package execution

import (
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Beside returns the intents of the other orders of the instrument of refs that nobody can
// account for either: the broker knows nothing of them, and they are open by the ledger or
// lack fills. A buy and a sale could each hide the other's fill, so the owner settles them
// with those of refs, in one step (D-292).
func (b *Books) Beside(refs []ClientRef, f *Figures) []IntentID {
	reported := f.ours()
	var out []IntentID
	for i := range b.Sent {
		s := &b.Sent[i]
		if b.others(refs, s) && len(reported[s.Ref]) == 0 && s.unaccounted() {
			out = append(out, s.Intent)
		}
	}
	return out
}

// unaccounted says whether an order the broker knows nothing of may have done something
// that nobody will tell of.
func (s *Sent) unaccounted() bool {
	return !s.Settled && (s.Pending.Sign() > 0 || (s.Open && !s.Sending && !s.Recent))
}

// others says whether s is another order of the instrument of refs, whose own is that of
// the first of them.
func (b *Books) others(refs []ClientRef, s *Sent) bool {
	at := b.sent(refs)
	return at != nil && s.Instrument == at.Instrument && !slices.Contains(refs, s.Ref)
}

// sent returns the first order of refs, nil when the ledger lacks any of them.
func (b *Books) sent(refs []ClientRef) *Sent {
	var first *Sent
	for _, ref := range refs {
		at := slices.IndexFunc(b.Sent, func(s Sent) bool { return s.Ref == ref })
		if at < 0 {
			return nil
		}
		if first == nil {
			first = &b.Sent[at]
		}
	}
	return first
}

// AddsUp says whether the account has exactly what the ledger says, if the orders of refs,
// all of one instrument, filled no more than is booked: its units of the instrument and
// its cash in the currency (D-292). Only then can they be settled at what is booked.
//
// unbooked are units that the broker does say one of them filled though they aren't
// booked. They are in the account, or out of it for a sale. What they cost isn't known, so
// the cash says nothing then.
//
// Whatever could hide a fill makes it false: an order of the instrument beside them that
// may have filled more than is booked, and a fill booked so lately that the broker's
// figures may not have it.
func (b *Books) AddsUp(refs []ClientRef, f *Figures, unbooked kernel.Quantity) bool {
	order := b.sent(refs)
	if order == nil || b.hidden(refs, order, f) {
		return false
	}
	want, currency := b.Holds.Units[order.Instrument], order.Limit.Currency()
	if order.Side == SideSell {
		want = want.Sub(unbooked)
	} else {
		want = want.Add(unbooked)
	}
	return f.Units[order.Instrument].Equal(want) && (!unbooked.IsZero() || f.Cash[currency].Amount().Equal(b.Holds.Cash[currency]))
}

// hidden says whether something could hide a fill of the orders of refs, order being the
// first of them.
func (b *Books) hidden(refs []ClientRef, order *Sent, f *Figures) bool {
	currency, reported := order.Limit.Currency(), f.ours()
	for i := range b.Sent {
		s := &b.Sent[i]
		if !s.Late.IsZero() && (s.Instrument == order.Instrument || s.Limit.Currency().Equal(currency)) {
			return true
		}
		if b.others(refs, s) && s.maybeFilled(reported[s.Ref]).Sign() > 0 {
			return true
		}
	}
	return slices.ContainsFunc(b.Late, func(late Amounts) bool {
		return !late.Units[order.Instrument].IsZero() || !late.Cash[currency].IsZero()
	})
}
