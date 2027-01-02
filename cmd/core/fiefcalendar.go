package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errNoCalendar reports an instrument whose market's trading days nothing knows.
var errNoCalendar = errors.New("no trading calendar of the instrument's market")

// simulatedVenue is the one trading calendar there is, of the simulated broker's venue
// (execution.SimulatedTradingDay). An instrument it doesn't trade is of a real exchange,
// which has no calendar, so how old its price is can't be told and no intent in it is
// decided.
type simulatedVenue struct {
	// trades are the instruments the simulated broker trades.
	trades []ledger.Instrument
	// loc is the time zone whose midnight ends a trading day.
	loc *time.Location
}

var _ venueCalendar = (*simulatedVenue)(nil)

// Sessions returns the venue's sessions from the price's own to the one of the day it is
// at the time at. The calendar has no end, since every Monday to Friday is a trading day,
// so it is complete then, whenever that is. It fails with errNoCalendar for an instrument the venue doesn't trade.
func (v *simulatedVenue) Sessions(_ context.Context, in ledger.Instrument, p *execution.LatestPrice, at time.Time) (execution.Calendar, error) {
	if !slices.Contains(v.trades, in) {
		return execution.Calendar{}, fmt.Errorf("%w: %s", errNoCalendar, in)
	}
	if p.Session.IsZero() {
		return execution.Calendar{}, fmt.Errorf("%w: the price has no session", execution.ErrUnusablePrice)
	}
	sessions, err := execution.SimulatedSessions(p.Session, at, v.loc)
	if err != nil {
		return execution.Calendar{}, fmt.Errorf("the simulated venue's sessions: %w", err)
	}
	return execution.Calendar{Sessions: sessions, Until: at}, nil
}

// NextClose returns the end of the session that an order for the instrument sent at the time
// at would trade in, and errNoCalendar for one the venue doesn't trade.
func (v *simulatedVenue) NextClose(_ context.Context, in ledger.Instrument, at time.Time) (time.Time, error) {
	if !slices.Contains(v.trades, in) {
		return time.Time{}, fmt.Errorf("%w: %s", errNoCalendar, in)
	}
	return execution.SimulatedClose(at, v.loc) //nolint:wrapcheck // it says what failed
}

// NextOpen returns when the first session opens that doesn't open before the time from, and
// errNoCalendar for an instrument the venue doesn't trade.
func (v *simulatedVenue) NextOpen(_ context.Context, in ledger.Instrument, from time.Time) (time.Time, error) {
	if !slices.Contains(v.trades, in) {
		return time.Time{}, fmt.Errorf("%w: %s", errNoCalendar, in)
	}
	return execution.SimulatedOpen(from, v.loc) //nolint:wrapcheck // it says what failed
}

// TurnoverDays returns the completed trading days a turnover asked for today is of, and
// errNoCalendar for an instrument the venue doesn't trade.
func (v *simulatedVenue) TurnoverDays(in ledger.Instrument, today kernel.Date) ([]kernel.Date, error) {
	if !slices.Contains(v.trades, in) {
		return nil, fmt.Errorf("%w: %s", errNoCalendar, in)
	}
	return execution.SimulatedTurnoverDays(today), nil
}

// Trades says whether the venue trades the instrument.
func (v *simulatedVenue) Trades(in ledger.Instrument) bool { return slices.Contains(v.trades, in) }

// Between returns the venue's sessions from the day first to the day it is at the time until.
func (v *simulatedVenue) Between(first kernel.Date, until time.Time) ([]execution.TradingSession, error) {
	sessions, err := execution.SimulatedSessions(first, until, v.loc)
	if err != nil {
		return nil, fmt.Errorf("the simulated venue's sessions: %w", err)
	}
	return sessions, nil
}

// Location is the time zone whose midnight ends the venue's trading day.
func (v *simulatedVenue) Location() *time.Location { return v.loc }
