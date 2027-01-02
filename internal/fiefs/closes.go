package fiefs

import (
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// DayPrice is a stored close of an instrument: the day it is of, what one unit cost, and the
// source that has it.
type DayPrice struct {
	Day    kernel.Date
	Price  kernel.Money
	Source string
}

// MarketSession is one session of an instrument's market.
type MarketSession struct {
	Day           kernel.Date
	Opens, Closes time.Time
}

// MarketCalendar is what is known of the sessions of an instrument's market.
type MarketCalendar struct {
	Sessions []MarketSession
	// Until is the time up to which every session is known.
	Until time.Time
	// Unknown says that nothing knows the market's sessions.
	Unknown bool
}

// CloseHistory is what is stored of an instrument's closes, with its market's calendar. It
// tells which close values a fief at a moment (D-246).
type CloseHistory struct {
	// prices are in date order, and disputed the days of those that are.
	prices   []DayPrice
	disputed map[kernel.Date]bool
	calendar MarketCalendar
	// overdue says that no close follows the last of prices, and that none has for longer
	// than a price may be old (Close.Overdue).
	overdue bool
}

// NewCloseHistory returns the history of prices, in date order, of which those of the days
// disputed are, and of a market of calendar. last is the latest moment asked about.
func NewCloseHistory(prices []DayPrice, disputed map[kernel.Date]bool, calendar MarketCalendar, last time.Time) *CloseHistory {
	out := &CloseHistory{prices: prices, disputed: disputed, calendar: calendar}
	if len(prices) > 0 {
		out.overdue = overdue(prices[len(prices)-1].Day, calendar.Sessions, last)
	}
	return out
}

// overdue says whether a close of the day newest, the last one stored, is by at too old to
// be followed by another.
func overdue(newest kernel.Date, sessions []MarketSession, at time.Time) bool {
	var q Quote
	for _, s := range sessions {
		if s.Day.After(newest) && !s.Opens.After(at) {
			q.AgeTradingDays++
		}
	}
	return q.TooOld()
}

// CloseAt returns the close of the latest session that had closed by at and has one. quote
// tells how old a close is at a moment, by the calendar of its market. Where nothing knows
// the sessions up to at, the age is of unknown count and tradingDay says which days may
// have been trading days.
func (h *CloseHistory) CloseAt(at time.Time, quote func(DayPrice, *MarketCalendar, time.Time) (Quote, error), tradingDay func(kernel.Date) bool) (Close, error) {
	if len(h.prices) == 0 {
		return Close{Unknown: UnknownNoPrice}, nil
	}
	if h.calendar.Unknown || h.calendar.Until.Before(at) {
		return h.ofUnknownAge(at, tradingDay)
	}
	closed, newest := h.closedBy(at)
	var p *DayPrice
	for i := range h.prices {
		if closed[h.prices[i].Day] {
			p = &h.prices[i]
		}
	}
	if p == nil {
		return Close{Unknown: UnknownNoPrice}, nil
	}
	// The moment before, since a day that ends as the next session opens is still its own.
	q, err := quote(*p, &h.calendar, at.Add(-1))
	if err != nil {
		return Close{}, fmt.Errorf("how old it is: %w", err)
	}
	// A session that a later close is stored after traded nothing, or its close was lost.
	latest := h.prices[len(h.prices)-1].Day
	out := Close{
		Price: q.Price, Day: p.Day, AgeTradingDays: q.AgeTradingDays,
		Awaited: latest.Before(newest), Provisional: !p.Day.Before(latest), Overdue: h.overdue,
	}
	if h.disputed[p.Day] {
		out.Unknown = UnknownPriceDisputed
	}
	return out, nil
}

// ofUnknownAge returns the latest close of a day until at, for a market nothing knows the
// sessions of. A stored close is of a session that is over. Its age counts every Monday to Friday,
// holidays too, so it is never told as younger than it is.
func (h *CloseHistory) ofUnknownAge(at time.Time, tradingDay func(kernel.Date) bool) (Close, error) {
	today, err := UTCDay(at)
	if err != nil {
		return Close{}, err
	}
	out := Close{Unknown: UnknownNoCalendar}
	for i := range h.prices {
		if p := &h.prices[i]; !p.Day.After(today) {
			out.Price, out.Day = p.Price, p.Day
		}
	}
	if out.Day.IsZero() {
		return out, nil
	}
	for d := out.Day.AddDays(1); !d.After(today); d = d.AddDays(1) {
		if tradingDay(d) {
			out.AgeTradingDays++
		}
	}
	if h.disputed[out.Day] {
		out.Unknown = UnknownPriceDisputed
	}
	return out, nil
}

// closedBy returns the days of the sessions that had closed by at, and the newest of them.
func (h *CloseHistory) closedBy(at time.Time) (map[kernel.Date]bool, kernel.Date) {
	closed := map[kernel.Date]bool{}
	var newest kernel.Date
	for _, s := range h.calendar.Sessions {
		if s.Closes.After(at) {
			continue
		}
		closed[s.Day] = true
		if newest.IsZero() || s.Day.After(newest) {
			newest = s.Day
		}
	}
	return closed, newest
}

// UTCDay returns the day it is in UTC at the time at.
func UTCDay(at time.Time) (kernel.Date, error) {
	year, month, day := at.UTC().Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the day it is: %w", err)
	}
	return d, nil
}
