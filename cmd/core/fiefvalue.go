package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
)

// closesWithin is how many days before the first moment asked for a close may be from.
// It is well over the five trading days after which none values a day (D-278), whatever
// holidays are among them. The check of the drawdown limit takes older ones too, and misses
// none by it: the day of a holding's last close is itself among the moments until a later
// close is in, unless the fief bought the holding since.
const closesWithin = 31

// priceChecks tells how the stored prices compare with other sources':
// *valuationapp.CrossChecks.
type priceChecks interface {
	PriceChecks(ctx context.Context) ([]valuation.PriceCheck, error)
}

var _ priceChecks = (*valuationapp.CrossChecks)(nil)

// storedCloses tell the closes that fiefs are valued by, from what the instruments' own
// sources delivered (D-94), with no network call.
type storedCloses struct {
	prices    pricesBetween
	checks    priceChecks
	calendars executionapp.Calendars
}

var _ fiefsapp.Closes = (*storedCloses)(nil)

// newStoredCloses returns the closes stored in pool's database, of the markets calendars
// knows. They are read on the connection of the transaction that asks: one that holds a
// fief and waits for a second connection could wait for those that wait for the fief.
func newStoredCloses(pool *pgxpool.Pool, calendars executionapp.Calendars) (*storedCloses, error) {
	store, err := joinedStore(pool)
	if err != nil {
		return nil, err
	}
	return &storedCloses{prices: store, checks: valuationapp.NewCrossChecks(store, nil), calendars: calendars}, nil
}

// ClosesAt returns the latest close of each instrument, under exactly its ISIN and symbol,
// at each of the moments. That of an instrument whose market has no calendar is of unknown
// age (fiefs.UnknownNoCalendar). There is none to value by for one whose close differs from
// another source's by more than its threshold, until the owner acknowledges that (D-112).
func (s *storedCloses) ClosesAt(ctx context.Context, ins []ledger.Instrument, moments []time.Time) ([]map[ledger.Instrument]fiefs.Close, error) {
	out := make([]map[ledger.Instrument]fiefs.Close, len(moments))
	for i := range out {
		out[i] = make(map[ledger.Instrument]fiefs.Close, len(ins))
	}
	if len(ins) == 0 || len(moments) == 0 {
		return out, nil
	}
	disputed, err := s.disputed(ctx)
	if err != nil {
		return nil, err
	}
	for _, in := range ins {
		h, err := s.history(ctx, in, moments)
		if err != nil {
			return nil, err
		}
		h.disputed = disputed[in.String()]
		for i, at := range moments {
			if out[i][in], err = h.closeAt(at); err != nil {
				return nil, fmt.Errorf("the close of %s: %w", in, err)
			}
		}
	}
	return out, nil
}

// disputed returns, by instrument as the prices write it, the days whose price another
// source's differs from and the owner hasn't acknowledged.
func (s *storedCloses) disputed(ctx context.Context) (map[string]map[kernel.Date]bool, error) {
	checks, err := s.checks.PriceChecks(ctx)
	if err != nil {
		return nil, fmt.Errorf("the price checks: %w", err)
	}
	out := map[string]map[kernel.Date]bool{}
	for i := range checks {
		c := &checks[i]
		if c.Status != valuation.PriceFlagged || c.Acknowledged {
			continue
		}
		if out[c.Price.Instrument] == nil {
			out[c.Price.Instrument] = map[kernel.Date]bool{}
		}
		out[c.Price.Instrument][c.Price.Date] = true
	}
	return out, nil
}

// closeHistory is what is stored of an instrument's closes, and its market's calendar.
type closeHistory struct {
	// prices are in date order, and disputed the days of those that are.
	prices   []valuation.Price
	disputed map[kernel.Date]bool
	calendar execution.Calendar
	// noCalendar says that the market has none.
	noCalendar bool
	// overdue says that no close follows the last of prices, and that none has for longer
	// than a price may be old (fiefs.Close.Overdue).
	overdue bool
}

// history reads the closes and the calendar that closes at the moments need.
func (s *storedCloses) history(ctx context.Context, in ledger.Instrument, moments []time.Time) (*closeHistory, error) {
	first, last := slices.MinFunc(moments, time.Time.Compare), slices.MaxFunc(moments, time.Time.Compare)
	from, err := utcDay(first)
	if err != nil {
		return nil, err
	}
	to, err := utcDay(last)
	if err != nil {
		return nil, err
	}
	// Past the last moment too: whether a close is still provisional shows by a later one.
	prices, err := s.prices.PricesBetween(ctx, in.String(), from.AddDays(-closesWithin), to.AddDays(closesWithin))
	if err != nil {
		return nil, fmt.Errorf("the stored closes of %s: %w", in, err)
	}
	out := &closeHistory{prices: prices}
	if len(prices) == 0 {
		return out, nil
	}
	oldest := &prices[0]
	out.calendar, err = s.calendars.Sessions(ctx, in, &execution.LatestPrice{Instrument: in, Price: oldest.Close, Session: oldest.Date, Source: oldest.Source}, last)
	switch {
	case errors.Is(err, errNoCalendar):
		out.noCalendar = true
	case err != nil:
		return nil, fmt.Errorf("the sessions of %s: %w", in, err)
	}
	out.overdue = overdue(prices[len(prices)-1].Date, out.calendar.Sessions, last)
	return out, nil
}

// overdue says whether a close of the day newest, the last one stored, is by at too old to
// be followed by another.
func overdue(newest kernel.Date, sessions []execution.TradingSession, at time.Time) bool {
	var q fiefs.Quote
	for _, s := range sessions {
		if s.Date.After(newest) && !s.Opens.After(at) {
			q.AgeTradingDays++
		}
	}
	return q.TooOld()
}

// closeAt returns the close of the latest session that had closed by at and has one.
func (h *closeHistory) closeAt(at time.Time) (fiefs.Close, error) {
	if len(h.prices) == 0 {
		return fiefs.Close{Unknown: fiefs.UnknownNoPrice}, nil
	}
	if h.noCalendar || h.calendar.Until.Before(at) {
		return h.ofUnknownAge(at)
	}
	closed, newest := h.closedBy(at)
	var p *valuation.Price
	for i := range h.prices {
		if closed[h.prices[i].Date] {
			p = &h.prices[i]
		}
	}
	if p == nil {
		return fiefs.Close{Unknown: fiefs.UnknownNoPrice}, nil
	}
	// The moment before, since a day that ends as the next session opens is still its own.
	q, err := execution.QuoteAt(&execution.LatestPrice{Price: p.Close, Session: p.Date, Source: p.Source}, &h.calendar, at.Add(-1))
	if err != nil {
		return fiefs.Close{}, fmt.Errorf("how old it is: %w", err)
	}
	// A session that a later close is stored after traded nothing, or its close was lost.
	latest := h.prices[len(h.prices)-1].Date
	out := fiefs.Close{
		Price: q.Price, Day: p.Date, AgeTradingDays: q.AgeTradingDays,
		Awaited: latest.Before(newest), Provisional: !p.Date.Before(latest), Overdue: h.overdue,
	}
	if h.disputed[p.Date] {
		out.Unknown = fiefs.UnknownPriceDisputed
	}
	return out, nil
}

// ofUnknownAge returns the latest close of a day until at, for a market nothing knows the
// sessions of. A stored close is of a session that is over.
func (h *closeHistory) ofUnknownAge(at time.Time) (fiefs.Close, error) {
	today, err := utcDay(at)
	if err != nil {
		return fiefs.Close{}, err
	}
	out := fiefs.Close{Unknown: fiefs.UnknownNoCalendar}
	for i := range h.prices {
		if p := &h.prices[i]; !p.Date.After(today) {
			out.Price, out.Day = p.Close, p.Date
		}
	}
	if h.disputed[out.Day] {
		out.Unknown = fiefs.UnknownPriceDisputed
	}
	return out, nil
}

// closedBy returns the days of the sessions that had closed by at, and the newest of them.
func (h *closeHistory) closedBy(at time.Time) (map[kernel.Date]bool, kernel.Date) {
	closed := map[kernel.Date]bool{}
	var newest kernel.Date
	for _, s := range h.calendar.Sessions {
		if s.Closes.After(at) {
			continue
		}
		closed[s.Date] = true
		if newest.IsZero() || s.Date.After(newest) {
			newest = s.Date
		}
	}
	return closed, newest
}

// utcDay returns the day it is in UTC at the time at.
func utcDay(at time.Time) (kernel.Date, error) {
	year, month, day := at.UTC().Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the day it is: %w", err)
	}
	return d, nil
}
