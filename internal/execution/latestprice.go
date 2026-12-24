package execution

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrUnusablePrice reports a latest price that no quote can be made of: it isn't
// positive, names no source, or is of no session the calendar knows as opened by now.
var ErrUnusablePrice = errors.New("unusable latest price")

// LatestPrice is the latest price of an instrument that the owner's market-data
// connector has (D-243), before it is known how old that makes it.
type LatestPrice struct {
	// Instrument is the listing the connector answered for, whole: the price of another
	// listing of the same ISIN is no price of this one.
	Instrument ledger.Instrument
	// Price is what one unit costs, in the currency the instrument is quoted in.
	Price kernel.Money
	// Session is the day of the trading session the price is from.
	Session kernel.Date
	// Source is the connector instance that has it.
	Source string
	// Tick is the smallest price step, zero when it isn't known (fiefs.Quote).
	Tick kernel.Decimal
}

// TradingSession is one session of an instrument's market: its day, and when it opens and
// closes.
type TradingSession struct {
	Date          kernel.Date
	Opens, Closes time.Time
}

// Calendar is what a calendar knows of an instrument's market.
type Calendar struct {
	// Sessions are the market's sessions, in any order: every one from the first asked
	// for to the latest that opened by Until.
	Sessions []TradingSession
	// Until is the time up to which it knows every session. One that ends there can't
	// tell how old a price is any later, and the zero time is never.
	Until time.Time
}

// QuoteAt returns the quote that the latest price p is at now, with what it is and how
// old (D-278). The calendar of the instrument's market has every session from the
// price's own to the latest that opened by now. Later ones may be among them and
// count for nothing. A price of the session now open is that session's, and any other is
// a last close, as old as the number of sessions that opened after its own. It says
// nothing of whether the quote is too old, which is the price band's to judge
// (fiefs.Quote.TooOld).
//
// It fails with ErrUnusablePrice for a price it can make no quote of, such as one whose
// session hasn't opened, or when the calendar ends before now: sessions it doesn't have
// would make an old price a fresh one.
func QuoteAt(p *LatestPrice, c *Calendar, now time.Time) (fiefs.Quote, error) {
	if !p.usable() {
		return fiefs.Quote{}, fmt.Errorf("%w: no positive price of a source", ErrUnusablePrice)
	}
	if c.Until.Before(now) {
		return fiefs.Quote{}, fmt.Errorf("%w: the calendar ends before now", ErrUnusablePrice)
	}
	if !wellFormed(c.Sessions) {
		return fiefs.Quote{}, fmt.Errorf("%w: the calendar has a session twice or one that never opens", ErrUnusablePrice)
	}
	opened := slices.DeleteFunc(slices.Clone(c.Sessions), func(s TradingSession) bool { return s.Opens.After(now) })
	if !slices.ContainsFunc(opened, func(s TradingSession) bool { return s.Date.Equal(p.Session) }) {
		return fiefs.Quote{}, fmt.Errorf("%w: its session isn't one that opened", ErrUnusablePrice)
	}
	q := fiefs.Quote{Price: p.Price, Basis: fiefs.QuoteLastClose, Tick: p.Tick}
	for _, s := range opened {
		if s.Date.After(p.Session) {
			q.AgeTradingDays++
		}
		if !now.Before(s.Closes) {
			continue
		}
		q.Basis = fiefs.QuoteLastCloseInSession
		if s.Date.Equal(p.Session) {
			q.Basis = fiefs.QuoteSession
		}
	}
	return q, nil
}

// usable says whether p is a price of a source at all.
func (p *LatestPrice) usable() bool {
	return p.Price.Sign() > 0 && !p.Price.Currency().IsZero() && p.Source != "" && p.Tick.Sign() >= 0
}

// wellFormed reports whether each session is of a day of its own and opens before it
// closes.
func wellFormed(sessions []TradingSession) bool {
	seen := map[kernel.Date]bool{}
	for _, s := range sessions {
		if s.Date.IsZero() || seen[s.Date] || !s.Closes.After(s.Opens) {
			return false
		}
		seen[s.Date] = true
	}
	return true
}
