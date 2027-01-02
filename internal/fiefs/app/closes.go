package app

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// closesWithin is how many days before the first moment asked for, and after the last, all
// closes are read of. It is well over the five trading days after which none values a day
// (D-278), whatever holidays are among them. The latest few from before those days are read
// too: a holding counts at the latest price there is, however old (D-246).
const closesWithin = 31

// ClosePrices tells what is stored of the instruments' closes. Valuation keeps it, and both
// join the transaction that asks, with no network call.
type ClosePrices interface {
	// StoredPrices returns the instrument's stored prices of those days, with
	// the few latest from before them, in date order.
	StoredPrices(ctx context.Context, in ledger.Instrument, from, to kernel.Date) ([]fiefs.DayPrice, error)
	// DisputedDays returns, by instrument as the prices write it, the days since from whose
	// price another source's differs from and the owner hasn't acknowledged (D-112).
	DisputedDays(ctx context.Context, instruments []string, from kernel.Date) (map[string]map[kernel.Date]bool, error)
}

// MarketDays tells when the markets of instruments trade, and how old that makes a price.
type MarketDays interface {
	// MarketSessions returns the sessions of the instrument's market that QuoteAt needs for
	// prices from oldest on, up to last. It says so when nothing knows them.
	MarketSessions(ctx context.Context, in ledger.Instrument, oldest fiefs.DayPrice, last time.Time) (fiefs.MarketCalendar, error)
	// QuoteAt returns how old the price p is at now, by the calendar of its market (D-278).
	QuoteAt(p fiefs.DayPrice, c *fiefs.MarketCalendar, now time.Time) (fiefs.Quote, error)
	// TradingDay says whether d may have been a trading day of a market nothing knows the
	// sessions of.
	TradingDay(d kernel.Date) bool
}

// StoredCloses are the Closes that fiefs are valued by, from what the instruments' own
// sources delivered (D-94), with no network call.
type StoredCloses struct {
	stored ClosePrices
	days   MarketDays
}

var _ Closes = (*StoredCloses)(nil)

// NewStoredCloses returns the closes of the prices stored tells of, on the markets days
// tells of.
func NewStoredCloses(stored ClosePrices, days MarketDays) *StoredCloses {
	return &StoredCloses{stored: stored, days: days}
}

// ClosesAt returns the latest close of each instrument, under exactly its ISIN and symbol,
// at each of the moments (fiefs.CloseHistory). That of an instrument whose market has no
// calendar is of unknown age (fiefs.UnknownNoCalendar). There is none to value by for one
// whose close differs from another source's by more than its threshold, until the owner
// acknowledges that (D-112).
func (s *StoredCloses) ClosesAt(ctx context.Context, ins []ledger.Instrument, moments []time.Time) ([]map[ledger.Instrument]fiefs.Close, error) {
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
			if out[i][in], err = h.CloseAt(at, s.days.QuoteAt, s.days.TradingDay); err != nil {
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

// ReadingClosesOnce returns ctx for one request or one round over several fiefs: under it the
// closes of an instrument are read once. It must not outlast that, or a price that comes later
// or is acknowledged is never seen.
func ReadingClosesOnce(ctx context.Context) context.Context {
	return context.WithValue(ctx, closesReadKey{}, &closesRead{of: map[ledger.Instrument]*pricesRead{}})
}

// pricesRead are the stored prices of an instrument from the day from to the day to, with the
// few latest from before them, in date order, and the days of those that are disputed: whose price
// another source's differs from, which the owner hasn't acknowledged.
type pricesRead struct {
	from, to kernel.Date
	prices   []fiefs.DayPrice
	disputed map[kernel.Date]bool
}

// read returns what is stored of each instrument's prices that the closes at the moments need.
func (s *StoredCloses) read(ctx context.Context, ins []ledger.Instrument, moments []time.Time) (map[ledger.Instrument]*pricesRead, error) {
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
		if p.prices, err = s.stored.StoredPrices(ctx, in, p.from, p.to); err != nil {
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

// check adds which of the prices read are disputed. It is to be asked after the prices are
// read, so that none of them is newer than its check. The checks of an instrument's prices are
// read from its oldest one on.
func (s *StoredCloses) check(ctx context.Context, read map[ledger.Instrument]*pricesRead) error {
	from := map[kernel.Date][]string{}
	for in, p := range read {
		oldest := p.from
		if len(p.prices) > 0 && p.prices[0].Day.Before(oldest) {
			oldest = p.prices[0].Day
		}
		from[oldest] = append(from[oldest], in.String())
	}
	for oldest, instruments := range from {
		disputed, err := s.stored.DisputedDays(ctx, instruments, oldest)
		if err != nil {
			return err //nolint:wrapcheck // the port says what it read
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
	first, err := fiefs.UTCDay(slices.MinFunc(moments, time.Time.Compare))
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what it was after
	}
	last, err := fiefs.UTCDay(slices.MaxFunc(moments, time.Time.Compare))
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what it was after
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
	if past := slices.IndexFunc(prices, func(v fiefs.DayPrice) bool { return v.Day.After(need.to) }); past >= 0 {
		prices = prices[:past]
	}
	return &pricesRead{from: need.from, to: need.to, prices: prices, disputed: p.disputed}
}

// history returns the closes stored with the calendar that closes at the moments need.
func (s *StoredCloses) history(ctx context.Context, in ledger.Instrument, stored *pricesRead, moments []time.Time) (*fiefs.CloseHistory, error) {
	last, prices := slices.MaxFunc(moments, time.Time.Compare), stored.prices
	var calendar fiefs.MarketCalendar
	if len(prices) > 0 {
		var err error
		if calendar, err = s.days.MarketSessions(ctx, in, prices[0], last); err != nil {
			return nil, fmt.Errorf("the sessions of %s: %w", in, err)
		}
	}
	return fiefs.NewCloseHistory(prices, stored.disputed, calendar, last), nil
}
