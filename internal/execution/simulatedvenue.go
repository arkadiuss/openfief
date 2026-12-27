package execution

import (
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// SimulatedTradingDay reports whether the simulated broker's venue trades on d: Monday to
// Friday, on every holiday too. It is the only calendar there is, and the demo's
// synthetic prices are of its days. No real exchange has one.
func SimulatedTradingDay(d kernel.Date) bool {
	switch time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Weekday() {
	case time.Saturday, time.Sunday:
		return false
	case time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday:
		return true
	}
	return false
}

// SimulatedSessions returns the simulated venue's sessions from the day from to the day
// it is in loc at the time now, in date order. A session lasts its whole day in loc,
// from midnight to midnight, as a day's one price holds from its start.
func SimulatedSessions(from kernel.Date, now time.Time, loc *time.Location) ([]TradingSession, error) {
	year, month, day := now.In(loc).Date()
	today, err := kernel.NewDate(year, month, day)
	if err != nil {
		return nil, fmt.Errorf("the day it is: %w", err)
	}
	var out []TradingSession
	for d := from; !d.After(today); d = d.AddDays(1) {
		if SimulatedTradingDay(d) {
			out = append(out, TradingSession{Date: d, Opens: midnight(d, loc), Closes: midnight(d.AddDays(1), loc)})
		}
	}
	return out, nil
}

// SimulatedClose returns when the session of the simulated venue closes that an order sent
// at now would trade in: at the end of the day it is in loc, or of the next trading day.
func SimulatedClose(now time.Time, loc *time.Location) (time.Time, error) {
	year, month, day := now.In(loc).Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return time.Time{}, fmt.Errorf("the day it is: %w", err)
	}
	for !SimulatedTradingDay(d) {
		d = d.AddDays(1)
	}
	return midnight(d.AddDays(1), loc), nil
}

// SimulatedOpen returns when the first session of the simulated venue opens that doesn't open
// before the time from: a session opens at the start of its trading day in loc.
func SimulatedOpen(from time.Time, loc *time.Location) (time.Time, error) {
	year, month, day := from.In(loc).Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return time.Time{}, fmt.Errorf("the day it is: %w", err)
	}
	for !SimulatedTradingDay(d) || midnight(d, loc).Before(from) {
		d = d.AddDays(1)
	}
	return midnight(d, loc), nil
}

// midnight returns when d begins in loc.
func midnight(d kernel.Date, loc *time.Location) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

// SimulatedTurnoverDays returns the last 20 trading days the simulated venue completed
// before today, in date order: those the minimum-liquidity rule averages over (D-273).
func SimulatedTurnoverDays(today kernel.Date) []kernel.Date {
	out := make([]kernel.Date, 0, turnoverDays)
	for d := today.AddDays(-1); len(out) < turnoverDays; d = d.AddDays(-1) {
		if SimulatedTradingDay(d) {
			out = append(out, d)
		}
	}
	slices.Reverse(out)
	return out
}
