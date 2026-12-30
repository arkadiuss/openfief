package execution

import (
	"cmp"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// HandOrder is an intent whose order the owner places by hand, or what is left of it once trades
// are matched to a part of it.
type HandOrder struct {
	Intent     IntentID
	Fief       fiefs.ID
	Instrument ledger.Instrument
	Side       Side
	// Quantity is what no trade is matched to yet, the whole order at first.
	Quantity kernel.Quantity
	Limit    kernel.Money
	// Sent is the day the agent sent it, in UTC.
	Sent kernel.Date
	// Placed is the day the owner says they placed it, and Marked when they said so. Both are
	// zero for one that still waits for the owner.
	Placed kernel.Date
	Marked time.Time
	// Asked are the trades the owner was asked about for it and hasn't answered no to.
	Asked []fiefs.FillID
	// Ended says that the intent ended before the owner said anything of its order. What they
	// were asked by then stays open, one by one for an order filled in parts.
	Ended bool
}

// HandMatch is an intent and a trade that fits it.
type HandMatch struct {
	Intent IntentID
	Trade  fiefs.FillID
}

// HandBook is what an account's orders placed by hand are matched from.
type HandBook struct {
	// Orders and Trades are those no match was made of yet.
	Orders []HandOrder
	Trades []ImportedTrade
	// Lost are the trades matched before that the import doesn't have any more, one for each
	// intent.
	Lost []LostTrade
	// Denied are the pairs that the owner said don't belong together, and NotLost those whose
	// trade they said isn't the intent's lost fill, which says nothing of the rest of its order.
	Denied, NotLost []HandMatch
}

// HandMatches is what HandBook.Match found.
type HandMatches struct {
	// Fills are the trades that are the fills of intents marked as placed, several of one
	// intent for an order that was filled in parts.
	Fills []HandMatch
	// Held are the trades that may be the order of an intent, once for each such intent. The
	// owner has to say, and until then such a trade is neither a fill nor the owner's own.
	Held []HeldTrade
}

// HeldTrade is a trade held for an intent, why, and the symbols that the intent and the import
// have for its instrument, which may differ.
type HeldTrade struct {
	HandMatch

	Why                 HeldWhy
	Symbol, TradeSymbol string
}

// HeldWhy is why a trade is no fill by itself and the owner has to say.
type HeldWhy string

// The reasons a trade is held for.
const (
	// HeldWaiting: it fits an intent that the owner hasn't marked as placed.
	HeldWaiting HeldWhy = "waiting"
	// HeldSeveral: it fits a marked order, and may be another one's too: of another fief, for
	// which the owner may have been asked about it before, or as a part of a larger order.
	HeldSeveral HeldWhy = "several"
	// HeldPastLimit: it fits a marked order but for the price, which is past the limit.
	HeldPastLimit HeldWhy = "past_limit"
	// HeldOtherDay: it fits a marked order but for the day.
	HeldOtherDay HeldWhy = "other_day"
	// HeldPart: it has fewer units than a marked order and may be a part of it, but it isn't
	// certain which trades make up the order.
	HeldPart HeldWhy = "part"
	// HeldWaitingPart: it may be a part of the order of an intent that the owner hasn't marked as
	// placed.
	HeldWaitingPart HeldWhy = "waiting_part"
	// HeldPartPastLimit: it may be a part of a marked order but for the price, which is past the
	// limit.
	HeldPartPastLimit HeldWhy = "part_past_limit"
	// HeldPartOtherDay: it may be a part of a marked order but for the day.
	HeldPartOtherDay HeldWhy = "part_other_day"
	// HeldMoreUnits: it has more units than the order, marked or not.
	HeldMoreUnits HeldWhy = "more_units"
	// HeldOtherCurrency: it was paid in another currency than the order's, marked or not.
	HeldOtherCurrency HeldWhy = "other_currency"
	// HeldLost: the intent's fill is gone from the import, and it may be that one, or a part of
	// it, under another name.
	HeldLost HeldWhy = "lost"
	// HeldMerged: the import lost fills of the intent and has a trade of more units than theirs, but
	// no more than theirs and what is left of the order. It may be them and more of the order.
	HeldMerged HeldWhy = "merged"
)

// HeldWhys returns every reason.
func HeldWhys() []HeldWhy {
	return []HeldWhy{
		HeldWaiting, HeldSeveral, HeldPastLimit, HeldOtherDay, HeldPart, HeldWaitingPart, HeldPartPastLimit, HeldPartOtherDay, HeldMoreUnits, HeldOtherCurrency, HeldLost, HeldMerged,
	}
}

// Match matches the trades of an account's import to the orders placed by hand on it (D-291).
//
// A trade is the fill of an intent marked as placed when the instrument's ISIN, the side, the
// quantity and the currency are the same, it isn't priced past the limit, and it is dated within
// DaysToMatch of the day of the placing. Of several such intents of one fief the one marked first
// takes it, and of several such trades it takes the earliest. Trades of one day that make up
// exactly the quantity are its fill too, when nothing else could be meant (partsOf). Once the
// owner said that a trade is a part of an order, the same goes for what is left of it. Symbols
// aren't compared: they are the institution's, and the fill is booked under the intent's own
// instrument.
//
// Every trade that may have units of a fill the import lost is held for that intent as such
// (returned), and until the owner has answered none is matched to its order, or to another that may
// be of it.
//
// Any other trade of an order's instrument and side, dated on or after the first day the order can
// have been placed on, is held for the owner's answer (HeldWhy), however little it looks like the
// order. The rest are the owner's own.
func (b *HandBook) Match() HandMatches {
	m := matching{denied: b.Denied, notLost: b.NotLost, orders: slices.Clone(b.Orders)}
	slices.SortFunc(m.orders, func(a, b HandOrder) int { return cmp.Or(a.Marked.Compare(b.Marked), cmp.Compare(a.Intent, b.Intent)) })
	trades := slices.Clone(b.Trades)
	slices.SortFunc(trades, func(a, b ImportedTrade) int { return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.ID, b.ID)) })
	out := HandMatches{Held: m.returned(trades, b.Lost)}
	for i := range trades {
		if !slices.ContainsFunc(out.Held, func(h HeldTrade) bool { return h.Trade == trades[i].ID }) {
			m.trades = append(m.trades, trades[i])
		}
	}
	for f := m.next(); len(f) > 0; f = m.next() {
		out.Fills = append(out.Fills, f...)
	}
	for i := range m.trades {
		out.Held = append(out.Held, m.held(&m.trades[i])...)
	}
	return out
}

// matching is a HandBook while it is matched: what is left of it, sorted.
type matching struct {
	orders []HandOrder
	trades []ImportedTrade
	// denied and notLost are HandBook.Denied and HandBook.NotLost.
	denied, notLost []HandMatch
	// unsure are the intents that a trade is held for as a fill the import had lost.
	unsure []IntentID
}

// next takes the next order with trades that can only be its own fill, and those trades. It
// returns none when there is no such order.
func (m *matching) next() []HandMatch {
	for i := range m.orders {
		if slices.Contains(m.unsure, m.orders[i].Intent) {
			continue
		}
		if of := m.fillOf(&m.orders[i]); len(of) > 0 {
			return m.take(i, of)
		}
	}
	return nil
}

// doubtful says whether t, which fits an order of the fief, may as well be another's: it fits
// one of another fief or an unsure one, or the owner was asked about it for one, or it may be a
// part of any.
func (m *matching) doubtful(fief fiefs.ID, t *ImportedTrade) bool {
	return slices.ContainsFunc(m.orders, func(o HandOrder) bool {
		how := m.fits(&o, t)
		return how == HeldPart || (how == fitsAll && slices.Contains(m.unsure, o.Intent)) || (o.Fief != fief && (how == fitsAll || (how != fitsNot && o.asked(t))))
	})
}

// held returns t for each order the owner has to say it isn't of. While it fits a marked one, only
// those it fits or may be a part of are asked about, and those that were before: a question stays
// until it is answered.
func (m *matching) held(t *ImportedTrade) []HeldTrade {
	var all, rest []HeldTrade
	fitting := false
	for i := range m.orders {
		o := &m.orders[i]
		h := HeldTrade{HandMatch{o.Intent, t.ID}, m.fits(o, t), o.Instrument.Symbol, t.Instrument.Symbol}
		if h.Why == fitsNot {
			continue
		}
		if h.Why != fitsAll && h.Why != HeldPart && !o.asked(t) {
			rest = append(rest, h)
			continue
		}
		if h.Why == fitsAll {
			h.Why, fitting = HeldSeveral, true
			if slices.Contains(m.unsure, o.Intent) {
				h.Why = HeldPart
			}
		}
		all = append(all, h)
	}
	if fitting {
		return all
	}
	return append(all, rest...)
}

// What fits says besides why a trade is held for an order.
const (
	fitsNot HeldWhy = ""
	fitsAll HeldWhy = "all"
)

// CanBePlacedOn says whether the owner may have placed the order on day, today being the day it
// is in UTC: not before the agent sent it nor later than now, in any time zone.
func (o *HandOrder) CanBePlacedOn(day, today kernel.Date) bool {
	return !day.Before(o.earliest()) && !day.After(today.AddDays(1))
}

// Missing says whether the order's trade should be in the import by now: there is anything in it
// dated latest, on or after the last day such a trade can have. Time alone says nothing, since
// the owner may import a file weeks later.
func (o *HandOrder) Missing(latest kernel.Date) bool {
	return !o.Placed.IsZero() && !latest.IsZero() && !latest.Before(o.Placed.AddDays(DaysToMatch))
}

// asked says whether the owner was asked about t for o.
func (o *HandOrder) asked(t *ImportedTrade) bool { return slices.Contains(o.Asked, t.ID) }

// earliest returns the first day the order can have been placed on: the day before the agent
// sent it, since that day is UTC's and the institution's may be another.
func (o *HandOrder) earliest() kernel.Date { return o.Sent.AddDays(-1) }

// fitsWaiting is fits for an intent the owner said nothing of yet and a t of no more units,
// whatever t cost.
func (o *HandOrder) fitsWaiting(t *ImportedTrade) HeldWhy {
	if t.Quantity.Cmp(o.Quantity) < 0 {
		return HeldWaitingPart
	}
	return HeldWaiting
}

// fits says how t fits o, unless the owner said that it isn't of it.
func (m *matching) fits(o *HandOrder, t *ImportedTrade) HeldWhy {
	switch {
	case slices.Contains(m.denied, HandMatch{o.Intent, t.ID}), !o.mayBe(t):
		return fitsNot
	case !o.Limit.Currency().Equal(t.Total.Currency()):
		return HeldOtherCurrency
	case t.Quantity.Cmp(o.Quantity) > 0:
		return HeldMoreUnits
	case o.Placed.IsZero():
		return o.fitsWaiting(t)
	}
	return o.fitsMarked(t)
}

// mayBe says whether t can be of o at all: it is of the same instrument, by its ISIN, on the same
// side, and not dated before o can have been placed. Of an intent that ended, only what the owner
// was asked about can be.
func (o *HandOrder) mayBe(t *ImportedTrade) bool {
	return o.Instrument.ISIN == t.Instrument.ISIN && o.Side == t.Side && !t.Date.Before(o.earliest()) && (!o.Ended || o.asked(t))
}

// fitsMarked is fits for an order the owner marked as placed and a t of no more units.
func (o *HandOrder) fitsMarked(t *ImportedTrade) HeldWhy {
	f, past, otherDay, all := t.Fill(), HeldPastLimit, HeldOtherDay, fitsAll
	if t.Quantity.Cmp(o.Quantity) < 0 {
		past, otherDay, all = HeldPartPastLimit, HeldPartOtherDay, HeldPart
	}
	switch {
	case f.pastLimit(o.Side, o.Limit):
		return past
	case t.Date.Before(o.Placed), t.Date.After(o.Placed.AddDays(DaysToMatch)):
		return otherDay
	}
	return all
}

// unlikely says whether a trade that fits an order in the way w keeps no other order from taking
// it as one of its parts: that order fits it better.
func (w HeldWhy) unlikely() bool {
	switch w {
	case fitsNot, HeldWaitingPart, HeldPartPastLimit, HeldPartOtherDay, HeldMoreUnits, HeldOtherCurrency:
		return true
	case fitsAll, HeldWaiting, HeldSeveral, HeldPastLimit, HeldOtherDay, HeldPart, HeldLost, HeldMerged:
		return false
	}
	return false
}
