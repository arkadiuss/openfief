package execution_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestSimulatedTradingDay checks a week from Monday the 21st, with Christmas in it.
func TestSimulatedTradingDay(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]bool{21: true, 22: true, 23: true, 24: true, 25: true, 26: false, 27: false} {
		if got := execution.SimulatedTradingDay(day(t, n)); got != want {
			t.Errorf("SimulatedTradingDay(December %d) = %v, want %v", n, got, want)
		}
	}
}

// TestSimulatedSessionsAgeAPrice has a price of Friday the 4th looked at later and later
// by the venue's own sessions, whose days begin at midnight in the install's time zone.
func TestSimulatedSessionsAgeAPrice(t *testing.T) {
	t.Parallel()
	warsaw := time.FixedZone("UTC+1", 3600)
	for name, tt := range map[string]struct {
		now   time.Time
		basis fiefs.QuoteBasis
		age   int
	}{
		"as its day begins":      {at(3, 23), fiefs.QuoteSession, 0},
		"at the end of its day":  {at(4, 22), fiefs.QuoteSession, 0},
		"as its day ends":        {at(4, 23), fiefs.QuoteLastClose, 0},
		"on Sunday":              {at(6, 12), fiefs.QuoteLastClose, 0},
		"on Monday":              {at(7, 12), fiefs.QuoteLastCloseInSession, 1},
		"on the Friday after it": {at(11, 12), fiefs.QuoteLastCloseInSession, 5},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sessions, err := execution.SimulatedSessions(day(t, 4), tt.now, warsaw)
			if err != nil {
				t.Fatal(err)
			}
			q, err := execution.QuoteAt(&execution.LatestPrice{Price: pln(t, "100"), Session: day(t, 4), Source: "demo"}, &execution.Calendar{Sessions: sessions, Until: tt.now}, tt.now)
			if err != nil || q.Basis != tt.basis || q.AgeTradingDays != tt.age {
				t.Errorf("QuoteAt = %+v, %v; want %s aged %d", q, err, tt.basis, tt.age)
			}
		})
	}
	sessions, err := execution.SimulatedSessions(day(t, 7), at(4, 12), warsaw)
	if err != nil || len(sessions) != 0 {
		t.Errorf("sessions from a day to come = %v, %v; want none", sessions, err)
	}
}

// TestSimulatedClose checks which session an order would trade in: today's until midnight in
// the install's time zone, and the next trading day's after that and on a weekend.
func TestSimulatedClose(t *testing.T) {
	t.Parallel()
	warsaw := time.FixedZone("UTC+1", 3600)
	for name, tt := range map[string]struct{ now, want time.Time }{
		"as Friday begins":     {at(3, 23), at(4, 23)},
		"at the end of Friday": {at(4, 22), at(4, 23)},
		"as Friday ends":       {at(4, 23), at(7, 23)},
		"on Sunday":            {at(6, 12), at(7, 23)},
	} {
		if got, err := execution.SimulatedClose(tt.now, warsaw); err != nil || !got.Equal(tt.want) {
			t.Errorf("%s: SimulatedClose = %s, %v; want %s", name, got, err, tt.want)
		}
	}
}

// TestSimulatedOpen checks when the next session opens: at once where one just does, else as the
// next trading day begins.
func TestSimulatedOpen(t *testing.T) {
	t.Parallel()
	warsaw := time.FixedZone("UTC+1", 3600)
	for name, tt := range map[string]struct{ from, want time.Time }{
		"as Friday begins": {at(3, 23), at(3, 23)},
		"during Thursday":  {at(3, 12), at(3, 23)},
		"as Friday ends":   {at(4, 23), at(6, 23)},
		"on Sunday":        {at(6, 12), at(6, 23)},
	} {
		if got, err := execution.SimulatedOpen(tt.from, warsaw); err != nil || !got.Equal(tt.want) {
			t.Errorf("%s: SimulatedOpen = %s, %v; want %s", name, got, err, tt.want)
		}
	}
}

// TestSimulatedSessionsWhenTheClocksChange checks that the day the clocks go back lasts
// 25 hours, and that the sessions of a week leave no gap between its days.
func TestSimulatedSessionsWhenTheClocksChange(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	from, err := kernel.ParseDate("2026-10-23")
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := execution.SimulatedSessions(from, time.Date(2026, time.October, 27, 12, 0, 0, 0, time.UTC), loc)
	if err != nil || len(sessions) != 3 {
		t.Fatalf("sessions = %v, %v; want Friday, Monday and Tuesday", sessions, err)
	}
	if gap := sessions[1].Opens.Sub(sessions[0].Closes); gap != 49*time.Hour {
		t.Errorf("the weekend the clocks go back lasts %s, want 49h", gap)
	}
	if !sessions[2].Opens.Equal(sessions[1].Closes) {
		t.Errorf("Tuesday opens at %s, want as Monday closes, %s", sessions[2].Opens, sessions[1].Closes)
	}
}

// TestSimulatedTurnoverDays checks that they are the 20 trading days before today, which
// isn't completed itself.
func TestSimulatedTurnoverDays(t *testing.T) {
	t.Parallel()
	for today, want := range map[int][2]string{
		24: {"2026-11-26", "2026-12-23"}, // a Thursday
		27: {"2026-11-30", "2026-12-25"}, // a Sunday
		28: {"2026-11-30", "2026-12-25"}, // a Monday
	} {
		days := execution.SimulatedTurnoverDays(day(t, today))
		if len(days) != 20 {
			t.Fatalf("%d days, want 20", len(days))
		}
		if diff := cmp.Diff(want, [2]string{days[0].String(), days[19].String()}); diff != "" {
			t.Errorf("on December %d, the first and last day (-want +got):\n%s", today, diff)
		}
	}
}

// TestTurnoverOf checks that a completed trading day without a volume is left out and
// replaced by none, that one with no trade counts, and that other days count for nothing
// (D-273).
func TestTurnoverOf(t *testing.T) {
	t.Parallel()
	completed := []kernel.Date{day(t, 1), day(t, 2), day(t, 3), day(t, 4)}
	of := func(n int, volume *kernel.Quantity) execution.MarketDay {
		return execution.MarketDay{Date: day(t, n), Close: pln(t, "10"), Volume: volume}
	}
	want := func(n int, volume int64) execution.TradingDay {
		return execution.TradingDay{Date: day(t, n), Close: pln(t, "10"), Volume: units(volume)}
	}
	none, five := units(0), units(5)
	for name, tt := range map[string]struct {
		delivered []execution.MarketDay
		want      []execution.TradingDay
	}{
		"nothing delivered":               {},
		"every day":                       {[]execution.MarketDay{of(4, &five), of(3, &five), of(2, &five), of(1, &five)}, []execution.TradingDay{want(1, 5), want(2, 5), want(3, 5), want(4, 5)}},
		"a day without trade":             {[]execution.MarketDay{of(1, &none)}, []execution.TradingDay{want(1, 0)}},
		"a day without a volume":          {[]execution.MarketDay{of(1, &five), of(2, nil), of(3, &five)}, []execution.TradingDay{want(1, 5), want(3, 5)}},
		"a day the calendar doesn't name": {[]execution.MarketDay{of(1, &five), of(5, &five)}, []execution.TradingDay{want(1, 5)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, execution.TurnoverOf(completed, tt.delivered).Days); diff != "" {
				t.Errorf("TurnoverOf (-want +got):\n%s", diff)
			}
		})
	}
}
