package orchestration_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// at is a time of November or December 2026, UTC. 2026-11-02 is a Monday.
func at(t *testing.T, s string) time.Time {
	t.Helper()
	out, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func date(t *testing.T, s string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// calendar has a session on each day, closing at 16:00, and is known through the time.
func calendar(t *testing.T, through string, days ...string) orchestration.Calendar {
	t.Helper()
	c := orchestration.Calendar{Through: at(t, through)}
	for _, d := range days {
		c.Sessions = append(c.Sessions, orchestration.TradingSession{Date: date(t, d), Close: at(t, d+" 16:00")})
	}
	return c
}

func weekly(d time.Weekday) orchestration.Schedule {
	return orchestration.Schedule{Cadence: orchestration.CadenceWeekly, Weekday: d}
}

func TestDefaultScheduleFollowsTheHorizon(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		horizon thesis.Horizon
		began   string
		want    orchestration.Schedule
		err     error
	}{
		{"long term on the weekday it began", thesis.HorizonLongTerm, "2026-11-04", weekly(time.Wednesday), nil},
		{"long term begun on a Sunday", thesis.HorizonLongTerm, "2026-11-08", weekly(time.Sunday), nil},
		{"short term every trading day", thesis.HorizonShortTerm, "2026-11-04", orchestration.Schedule{Cadence: orchestration.CadenceTradingDay}, nil},
		{"no horizon", "", "2026-11-04", orchestration.Schedule{}, orchestration.ErrInvalidSchedule},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := orchestration.DefaultSchedule(tt.horizon, date(t, tt.began))
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("got %+v, %v; want %+v, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestScheduleCheck(t *testing.T) {
	t.Parallel()
	for s, ok := range map[orchestration.Schedule]bool{
		{}: false, {Cadence: "hourly"}: false, weekly(7): false, weekly(-1): false,
		weekly(time.Saturday): true, {Cadence: orchestration.CadenceTradingDay}: true,
	} {
		if err := s.Check(); (err == nil) != ok || (!ok && !errors.Is(err, orchestration.ErrInvalidSchedule)) {
			t.Errorf("checking %+v: %v, want ok %t", s, err, ok)
		}
	}
}

func TestLastDue(t *testing.T) {
	t.Parallel()
	daily := orchestration.Schedule{Cadence: orchestration.CadenceTradingDay}
	// Two weeks with Wednesday the 11th closed.
	days := []string{"2026-11-06", "2026-11-09", "2026-11-10", "2026-11-12", "2026-11-13", "2026-11-16"}
	tests := []struct {
		name       string
		schedule   orchestration.Schedule
		after, now string
		want       string
	}{
		{"daily, before the close", daily, "2026-11-06 16:00", "2026-11-09 15:59", ""},
		{"daily, at the close", daily, "2026-11-06 16:00", "2026-11-09 16:00", "2026-11-09 16:00"},
		{"daily, dealt with already", daily, "2026-11-09 16:00", "2026-11-09 20:00", ""},
		{"daily, on a day the market is closed", daily, "2026-11-10 16:01", "2026-11-11 23:00", ""},
		{"daily, several missed are one", daily, "2026-11-06 16:00", "2026-11-13 17:00", "2026-11-13 16:00"},
		{"weekly, on its day", weekly(time.Tuesday), "2026-11-06 16:00", "2026-11-10 16:00", "2026-11-10 16:00"},
		{"weekly, on another day", weekly(time.Tuesday), "2026-11-10 16:00", "2026-11-16 17:00", ""},
		{"weekly, its day is closed", weekly(time.Wednesday), "2026-11-10 16:01", "2026-11-12 16:00", "2026-11-12 16:00"},
		{"weekly, not yet after the closed day", weekly(time.Wednesday), "2026-11-10 16:01", "2026-11-11 23:00", ""},
		{"weekly, on the weekend", weekly(time.Saturday), "2026-11-07 09:00", "2026-11-09 16:00", "2026-11-09 16:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, due, err := tt.schedule.LastDue(at(t, tt.after), at(t, tt.now), calendar(t, tt.now, days...))
			if err != nil {
				t.Fatal(err)
			}
			if due != (tt.want != "") || (due && !got.Equal(at(t, tt.want))) {
				t.Errorf("due %t at %s, want %q", due, got, tt.want)
			}
		})
	}
}

func TestScheduleNeedsACalendarThatCoversTheTime(t *testing.T) {
	t.Parallel()
	after, now := at(t, "2026-11-09 17:00"), at(t, "2026-11-10 17:00")
	disordered := calendar(t, "2026-11-10 17:00", "2026-11-09", "2026-11-10", "2026-11-10")
	for name, cal := range map[string]orchestration.Calendar{
		"empty":                   {},
		"begins after the time":   calendar(t, "2026-11-10 17:00", "2026-11-10"),
		"isn't known through now": calendar(t, "2026-11-10 12:00", "2026-11-09"),
		"has a session twice":     disordered,
	} {
		if _, due, err := weekly(time.Tuesday).LastDue(after, now, cal); due || !errors.Is(err, orchestration.ErrCalendar) {
			t.Errorf("with a calendar that %s: due %t, %v; want ErrCalendar", name, due, err)
		}
	}
}

func TestNext(t *testing.T) {
	t.Parallel()
	cal := calendar(t, "2026-11-13 23:00", "2026-11-09", "2026-11-10", "2026-11-12", "2026-11-13")
	got, err := weekly(time.Wednesday).Next(at(t, "2026-11-09 18:00"), cal)
	if err != nil || !got.Equal(at(t, "2026-11-12 16:00")) {
		t.Errorf("next is %s, %v; want the first close after the closed Wednesday", got, err)
	}
	if _, err := weekly(time.Monday).Next(at(t, "2026-11-09 18:00"), cal); !errors.Is(err, orchestration.ErrCalendar) {
		t.Errorf("a next wake past the calendar: %v, want ErrCalendar", err)
	}
	if _, err := (orchestration.Schedule{}).Next(at(t, "2026-11-09 18:00"), cal); !errors.Is(err, orchestration.ErrInvalidSchedule) {
		t.Errorf("no schedule: %v, want ErrInvalidSchedule", err)
	}
}

func TestDayOfIsTheOwnersDay(t *testing.T) {
	t.Parallel()
	const warsaw, santiago, havana = "Europe/Warsaw", "America/Santiago", "America/Havana"
	// Cuba's days are of 2024: it changed its rules for 2026 only weeks ahead, so what a
	// machine says of them depends on the age of its time zone data.
	tests := []struct{ name, zone, now, from, until string }{
		{"the day before midnight is skipped", santiago, "2026-09-05 12:00", "2026-09-05 04:00", "2026-09-06 04:00"},
		{"its last hour", santiago, "2026-09-06 03:30", "2026-09-05 04:00", "2026-09-06 04:00"},
		{"the day that begins at 01:00", santiago, "2026-09-06 12:00", "2026-09-06 04:00", "2026-09-07 03:00"},
		{"the day whose last hour comes twice", santiago, "2026-04-05 03:30", "2026-04-04 03:00", "2026-04-05 04:00"},
		{"another that begins at 01:00", havana, "2024-03-10 12:00", "2024-03-10 05:00", "2024-03-11 04:00"},
		{"the day with two midnights", havana, "2024-11-03 12:00", "2024-11-03 04:00", "2024-11-04 05:00"},
		{"after midnight in Warsaw", warsaw, "2026-11-09 23:30", "2026-11-09 23:00", "2026-11-10 23:00"},
		{"the day the clocks go back has 25 hours", warsaw, "2026-10-25 12:00", "2026-10-24 22:00", "2026-10-25 23:00"},
	}
	for _, tt := range tests {
		loc, err := time.LoadLocation(tt.zone)
		if err != nil {
			t.Fatal(err)
		}
		day := orchestration.DayOf(at(t, tt.now), loc)
		if !day.Begins.Equal(at(t, tt.from)) || !day.Ends.Equal(at(t, tt.until)) {
			t.Errorf("%s: from %s until %s", tt.name, day.Begins.UTC(), day.Ends.UTC())
		}
	}
}
