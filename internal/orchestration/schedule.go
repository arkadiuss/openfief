package orchestration

import (
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/thesis"
)

var (
	// ErrInvalidSchedule reports a schedule that is none of the cadences, or names
	// no day of the week.
	ErrInvalidSchedule = errors.New("invalid schedule")
	// ErrCalendar reports a trading calendar that doesn't cover the time asked
	// about, so whether a wake is due isn't known.
	ErrCalendar = errors.New("the trading calendar doesn't cover the time")
)

// Cadence is how often a schedule wakes an agent.
type Cadence string

// The cadences, a closed set.
const (
	// CadenceWeekly is once a week, after a close.
	CadenceWeekly Cadence = "weekly"
	// CadenceTradingDay is once per trading day, after its close.
	CadenceTradingDay Cadence = "trading_day"
)

// Schedule is when an agent wakes by itself (D-260). Every wake is due at a
// trading day's close.
type Schedule struct {
	Cadence Cadence
	// Weekday is the day a weekly schedule wakes on, or the first trading day after
	// it when the market is closed. It means nothing for the other cadence.
	Weekday time.Weekday
}

// DefaultSchedule returns the schedule of a fief whose owner set none (D-260):
// weekly for a long-term thesis, on the weekday of began, the day its
// agent could first be woken, and every trading day for a short-term one.
func DefaultSchedule(h thesis.Horizon, began kernel.Date) (Schedule, error) {
	switch h {
	case thesis.HorizonLongTerm:
		return Schedule{Cadence: CadenceWeekly, Weekday: weekday(began)}, nil
	case thesis.HorizonShortTerm:
		return Schedule{Cadence: CadenceTradingDay}, nil
	}
	return Schedule{}, fmt.Errorf("%w: a thesis with no horizon has no default", ErrInvalidSchedule)
}

// Check fails with ErrInvalidSchedule for a schedule that can't be kept.
func (s Schedule) Check() error {
	switch s.Cadence {
	case CadenceTradingDay:
		return nil
	case CadenceWeekly:
		if s.Weekday < time.Sunday || s.Weekday > time.Saturday {
			return fmt.Errorf("%w: no such day of the week", ErrInvalidSchedule)
		}
		return nil
	}
	return fmt.Errorf("%w: no such cadence", ErrInvalidSchedule)
}

// TradingSession is one trading day of the fief's market.
type TradingSession struct {
	Date  kernel.Date
	Close time.Time
}

// Calendar is the sessions of a stretch of time, oldest first. The first one
// closed at or before the time asked about, so that a day the market was closed
// since is told from one the calendar lacks. Through is how far the calendar is
// known: every session that closes until then is in it.
type Calendar struct {
	Sessions []TradingSession
	Through  time.Time
}

// check fails with ErrCalendar unless the calendar covers from until through.
func (c Calendar) check(from, through time.Time) error {
	if len(c.Sessions) == 0 || c.Sessions[0].Close.After(from) || c.Through.Before(through) {
		return ErrCalendar
	}
	for i := 1; i < len(c.Sessions); i++ {
		if !c.Sessions[i].Close.After(c.Sessions[i-1].Close) || !c.Sessions[i].Date.After(c.Sessions[i-1].Date) {
			return fmt.Errorf("%w: its sessions are out of order", ErrCalendar)
		}
	}
	return nil
}

// LastDue returns the latest time after `after` and until now that the schedule
// had a wake due, and false when it had none. Several missed ones, as after an
// outage, are one: only the latest counts.
func (s Schedule) LastDue(after, now time.Time, cal Calendar) (time.Time, bool, error) {
	due, err := s.dues(after, now, cal)
	if err != nil || len(due) == 0 {
		return time.Time{}, false, err
	}
	return due[len(due)-1], true, nil
}

// Next returns the first time after `after` that the schedule has a wake due, or
// ErrCalendar when the calendar ends before it.
func (s Schedule) Next(after time.Time, cal Calendar) (time.Time, error) {
	due, err := s.dues(after, cal.Through, cal)
	if err != nil {
		return time.Time{}, err
	}
	if len(due) == 0 {
		return time.Time{}, ErrCalendar
	}
	return due[0], nil
}

// dues returns the times after from and until through that a wake is due.
func (s Schedule) dues(from, through time.Time, cal Calendar) ([]time.Time, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	if err := cal.check(from, through); err != nil {
		return nil, err
	}
	var out []time.Time
	for i := 1; i < len(cal.Sessions); i++ {
		at := cal.Sessions[i]
		if at.Close.After(from) && !at.Close.After(through) && s.on(cal.Sessions[i-1].Date, at.Date) {
			out = append(out, at.Close)
		}
	}
	return out, nil
}

// on says whether the session on date, the first since the one on previous, is
// one the schedule wakes at: for a weekly one, when its weekday is date or a day
// the market was closed since previous.
func (s Schedule) on(previous, date kernel.Date) bool {
	if s.Cadence == CadenceTradingDay {
		return true
	}
	for d := previous.AddDays(1); !d.After(date); d = d.AddDays(1) {
		if weekday(d) == s.Weekday {
			return true
		}
	}
	return false
}

// weekday returns the day of the week d is.
func weekday(d kernel.Date) time.Weekday {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Weekday()
}

// Day is one of the owner's days, the stretch the cap on event wakes counts over
// (D-260): from Begins until just before Ends.
type Day struct {
	Begins, Ends time.Time
}

// DayOf returns the day that now is in, in loc, the owner's time zone.
func DayOf(now time.Time, loc *time.Location) Day {
	t := now.In(loc)
	return Day{Begins: beginOf(t.Year(), t.Month(), t.Day(), loc), Ends: beginOf(t.Year(), t.Month(), t.Day()+1, loc)}
}

// beginOf returns the first moment of a day in loc. That isn't always midnight, nor the
// one midnight time.Date picks: some zones change their clocks then, so a day may begin at
// 01:00, or have midnight twice.
func beginOf(year int, month time.Month, day int, loc *time.Location) time.Time {
	const before = 12 * time.Hour
	wall := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	picked := time.Date(year, month, day, 0, 0, 0, 0, loc)
	// Midnight as the clocks of the day before have it, which is the first there is.
	_, offset := picked.Add(-before).Zone()
	first := wall.Add(-time.Duration(offset) * time.Second).In(loc)
	if first.Hour() == 0 && first.Minute() == 0 && first.Day() == wall.Day() {
		return first
	}
	// The clocks changed since: the day begins with the change if that skipped midnight.
	if changed, _ := first.ZoneBounds(); !changed.IsZero() && changed.Day() == wall.Day() {
		return changed
	}
	return picked
}
