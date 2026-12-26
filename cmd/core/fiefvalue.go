package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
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

// closesWithin is how many days before the first moment asked for, and after the last, all
// closes are read of. It is well over the five trading days after which none values a day
// (D-278), whatever holidays are among them. The latest few from before those days are read
// too: a holding counts at the latest price there is, however old (D-246).
const closesWithin = 31

// valuingPrices reads an instrument's stored prices with the latest from before the days asked
// for: *valuationpg.Store.
type valuingPrices interface {
	PricesValuing(ctx context.Context, instrument string, from, to kernel.Date) ([]valuation.Price, error)
}

// priceChecks tells how the stored prices compare with other sources':
// *valuationapp.CrossChecks.
type priceChecks interface {
	PriceChecksSince(ctx context.Context, instruments []string, from kernel.Date) ([]valuation.PriceCheck, error)
}

var _ priceChecks = (*valuationapp.CrossChecks)(nil)

// storedCloses tell the closes that fiefs are valued by, from what the instruments' own
// sources delivered (D-94), with no network call.
type storedCloses struct {
	prices    valuingPrices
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
	read, err := s.read(ctx, ins, moments)
	if err != nil {
		return nil, err
	}
	for _, in := range ins {
		h, err := s.history(ctx, in, read[in], moments)
		if err != nil {
			return nil, err
		}
		for i, at := range moments {
			if out[i][in], err = h.closeAt(at); err != nil {
				return nil, fmt.Errorf("the close of %s: %w", in, err)
			}
		}
	}
	return out, nil
}

// closesRead are what was read of the instruments' closes for one request or one round, so that
// the fiefs that hold the same share it. It isn't for more than one goroutine.
type closesRead struct {
	of map[ledger.Instrument]*pricesRead
}

type closesReadKey struct{}

// readingClosesOnce returns ctx for one request or one round over several fiefs: under it the
// closes of an instrument are read once. It must not outlast that, or a price that comes later
// or is acknowledged is never seen.
func readingClosesOnce(ctx context.Context) context.Context {
	return context.WithValue(ctx, closesReadKey{}, &closesRead{of: map[ledger.Instrument]*pricesRead{}})
}

// pricesRead are the stored prices of an instrument from the day from to the day to, with the
// few latest from before them, in date order, and the days of those that are disputed: whose price
// another source's differs from, which the owner hasn't acknowledged.
type pricesRead struct {
	from, to kernel.Date
	prices   []valuation.Price
	disputed map[kernel.Date]bool
}

// read returns what is stored of each instrument's prices that the closes at the moments need.
func (s *storedCloses) read(ctx context.Context, ins []ledger.Instrument, moments []time.Time) (map[ledger.Instrument]*pricesRead, error) {
	need, err := readFor(moments)
	if err != nil {
		return nil, err
	}
	once, ok := ctx.Value(closesReadKey{}).(*closesRead)
	if !ok {
		once = &closesRead{of: map[ledger.Instrument]*pricesRead{}}
	}
	read := map[ledger.Instrument]*pricesRead{}
	for _, in := range ins {
		if had := once.of[in]; had != nil && had.covers(need) {
			continue
		}
		p := &pricesRead{from: need.from, to: need.to}
		if p.prices, err = s.prices.PricesValuing(ctx, in.String(), p.from, p.to); err != nil {
			return nil, fmt.Errorf("the stored closes of %s: %w", in, err)
		}
		read[in] = p
	}
	if err := s.check(ctx, read); err != nil {
		return nil, err
	}
	maps.Copy(once.of, read) // only now that it is known which are disputed
	out := make(map[ledger.Instrument]*pricesRead, len(ins))
	for _, in := range ins {
		out[in] = once.of[in].within(need)
	}
	return out, nil
}

// check adds which of the prices read are disputed. The checks of an instrument's prices are read
// from its oldest one on.
func (s *storedCloses) check(ctx context.Context, read map[ledger.Instrument]*pricesRead) error {
	from := map[kernel.Date][]string{}
	for in, p := range read {
		oldest := p.from
		if len(p.prices) > 0 && p.prices[0].Date.Before(oldest) {
			oldest = p.prices[0].Date
		}
		from[oldest] = append(from[oldest], in.String())
	}
	for oldest, instruments := range from {
		disputed, err := s.disputed(ctx, instruments, oldest)
		if err != nil {
			return err
		}
		for in, p := range read {
			if of, ok := disputed[in.String()]; ok {
				p.disputed = of
			}
		}
	}
	return nil
}

// readFor returns the days, without their prices, that closes at the moments need.
func readFor(moments []time.Time) (*pricesRead, error) {
	first, err := utcDay(slices.MinFunc(moments, time.Time.Compare))
	if err != nil {
		return nil, err
	}
	last, err := utcDay(slices.MaxFunc(moments, time.Time.Compare))
	if err != nil {
		return nil, err
	}
	// Past the last moment too: whether a close is still provisional shows by a later one.
	return &pricesRead{from: first.AddDays(-closesWithin), to: last.AddDays(closesWithin)}, nil
}

// covers says whether p has all the days of need.
func (p *pricesRead) covers(need *pricesRead) bool {
	return !need.from.Before(p.from) && !need.to.After(p.to)
}

// within returns those of the days of need, with all from before them.
func (p *pricesRead) within(need *pricesRead) *pricesRead {
	prices := p.prices
	if past := slices.IndexFunc(prices, func(v valuation.Price) bool { return v.Date.After(need.to) }); past >= 0 {
		prices = prices[:past]
	}
	return &pricesRead{from: need.from, to: need.to, prices: prices, disputed: p.disputed}
}

// disputed returns, by instrument as the prices write it, the days from the day from on whose
// price another source's differs from and the owner hasn't acknowledged. It is to be asked after
// the prices are read, so that none of them is newer than its check.
func (s *storedCloses) disputed(ctx context.Context, instruments []string, from kernel.Date) (map[string]map[kernel.Date]bool, error) {
	out := map[string]map[kernel.Date]bool{}
	checks, err := s.checks.PriceChecksSince(ctx, instruments, from)
	if err != nil {
		return nil, fmt.Errorf("the price checks: %w", err)
	}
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

// history returns the closes stored with the calendar that closes at the moments need.
func (s *storedCloses) history(ctx context.Context, in ledger.Instrument, stored *pricesRead, moments []time.Time) (*closeHistory, error) {
	last, prices := slices.MaxFunc(moments, time.Time.Compare), stored.prices
	out := &closeHistory{prices: prices, disputed: stored.disputed}
	if len(prices) == 0 {
		return out, nil
	}
	oldest := &prices[0]
	var err error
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
// sessions of. A stored close is of a session that is over. Its age counts every Monday to Friday,
// holidays too, so it is never told as younger than it is.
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
	if out.Day.IsZero() {
		return out, nil
	}
	for d := out.Day.AddDays(1); !d.After(today); d = d.AddDays(1) {
		if execution.SimulatedTradingDay(d) {
			out.AgeTradingDays++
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
