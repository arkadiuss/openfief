package main

import (
	"context"
	"errors"
	"fmt"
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

// closePrices tells the fiefs the stored closes and which are disputed, from valuation.
type closePrices struct {
	prices valuingPrices
	checks priceChecks
}

var _ fiefsapp.ClosePrices = (*closePrices)(nil)

// StoredPrices returns the instrument's stored prices.
func (c *closePrices) StoredPrices(ctx context.Context, in ledger.Instrument, from, to kernel.Date) ([]fiefs.DayPrice, error) {
	stored, err := c.prices.PricesValuing(ctx, in.String(), from, to)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller says what it asked for
	}
	out := make([]fiefs.DayPrice, len(stored))
	for i := range stored {
		out[i] = fiefs.DayPrice{Day: stored[i].Date, Price: stored[i].Close, Source: stored[i].Source}
	}
	return out, nil
}

// DisputedDays returns the disputed days of the instruments' prices (valuation.DisputedDays).
func (c *closePrices) DisputedDays(ctx context.Context, instruments []string, from kernel.Date) (map[string]map[kernel.Date]bool, error) {
	checks, err := c.checks.PriceChecksSince(ctx, instruments, from)
	if err != nil {
		return nil, fmt.Errorf("the price checks: %w", err)
	}
	return valuation.DisputedDays(checks), nil
}

// closeDays tells the fiefs when markets trade and how old that makes a price, from execution's
// calendar and its age of a quote.
type closeDays struct {
	calendars executionapp.Calendars
}

var _ fiefsapp.MarketDays = (*closeDays)(nil)

// MarketSessions returns the sessions of the instrument's market.
func (c *closeDays) MarketSessions(ctx context.Context, in ledger.Instrument, oldest fiefs.DayPrice, last time.Time) (fiefs.MarketCalendar, error) {
	calendar, err := c.calendars.Sessions(ctx, in, &execution.LatestPrice{Instrument: in, Price: oldest.Price, Session: oldest.Day, Source: oldest.Source}, last)
	switch {
	case errors.Is(err, errNoCalendar):
		return fiefs.MarketCalendar{Unknown: true}, nil
	case err != nil:
		return fiefs.MarketCalendar{}, err //nolint:wrapcheck // the caller says what it asked for
	}
	out := fiefs.MarketCalendar{Until: calendar.Until, Sessions: make([]fiefs.MarketSession, len(calendar.Sessions))}
	for i, s := range calendar.Sessions {
		out.Sessions[i] = fiefs.MarketSession{Day: s.Date, Opens: s.Opens, Closes: s.Closes}
	}
	return out, nil
}

// QuoteAt returns how old the price is at now (execution.QuoteAt).
func (c *closeDays) QuoteAt(p fiefs.DayPrice, of *fiefs.MarketCalendar, now time.Time) (fiefs.Quote, error) {
	calendar := execution.Calendar{Until: of.Until, Sessions: make([]execution.TradingSession, len(of.Sessions))}
	for i, s := range of.Sessions {
		calendar.Sessions[i] = execution.TradingSession{Date: s.Day, Opens: s.Opens, Closes: s.Closes}
	}
	return execution.QuoteAt(&execution.LatestPrice{Price: p.Price, Session: p.Day, Source: p.Source}, &calendar, now) //nolint:wrapcheck // the caller says what it asked for
}

// TradingDay says whether d is a day the simulated venue trades on, from Monday to Friday.
func (c *closeDays) TradingDay(d kernel.Date) bool { return execution.SimulatedTradingDay(d) }

// storedCloses are the fiefs' closes over what the core stores, with the parts that tell them.
type storedCloses struct {
	*fiefsapp.StoredCloses
	*closePrices
	*closeDays
}

// newStoredCloses returns the closes stored in pool's database, of the markets calendars
// knows. They are read on the connection of the transaction that asks: one that holds a
// fief and waits for a second connection could wait for those that wait for the fief.
func newStoredCloses(pool *pgxpool.Pool, calendars executionapp.Calendars) (*storedCloses, error) {
	store, err := joinedStore(pool)
	if err != nil {
		return nil, err
	}
	prices := &closePrices{prices: store, checks: valuationapp.NewCrossChecks(store, nil)}
	days := &closeDays{calendars: calendars}
	return &storedCloses{StoredCloses: fiefsapp.NewStoredCloses(prices, days), closePrices: prices, closeDays: days}, nil
}
