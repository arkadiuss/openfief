package execution_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// day is a day of December 2026.
func day(t *testing.T, n int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.December, n)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// at is an hour of a day of December 2026.
func at(d, hour int) time.Time { return time.Date(2026, time.December, d, hour, 0, 0, 0, time.UTC) }

// sessionsOn are sessions from 8:00 to 16:00 on the days.
func sessionsOn(t *testing.T, days ...int) []execution.TradingSession {
	t.Helper()
	out := make([]execution.TradingSession, 0, len(days))
	for _, d := range days {
		out = append(out, execution.TradingSession{Date: day(t, d), Opens: at(d, 8), Closes: at(d, 16)})
	}
	return out
}

// TestQuoteAt has a price of Friday the 4th looked at later and later: weekends and days
// without a session don't age it (D-278).
func TestQuoteAt(t *testing.T) {
	t.Parallel()
	week := []int{4, 7, 8, 9, 10, 11, 14}
	for name, tt := range map[string]struct {
		now    time.Time
		basis  fiefs.QuoteBasis
		age    int
		tooOld bool
	}{
		"as its session opens":    {at(4, 8), fiefs.QuoteSession, 0, false},
		"during its session":      {at(4, 12), fiefs.QuoteSession, 0, false},
		"as it closes":            {at(4, 16), fiefs.QuoteLastClose, 0, false},
		"at the weekend":          {at(6, 12), fiefs.QuoteLastClose, 0, false},
		"before the next session": {at(7, 7), fiefs.QuoteLastClose, 0, false},
		"during the next":         {at(7, 12), fiefs.QuoteLastCloseInSession, 1, false},
		"after the next":          {at(7, 20), fiefs.QuoteLastClose, 1, false},
		"five sessions later":     {at(11, 20), fiefs.QuoteLastClose, 5, false},
		"six sessions later":      {at(14, 9), fiefs.QuoteLastCloseInSession, 6, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := &execution.LatestPrice{Price: pln(t, "100"), Session: day(t, 4), Source: "market-1", Tick: kernel.NewDecimal(1, -2)}
			q, err := execution.QuoteAt(p, &execution.Calendar{Sessions: sessionsOn(t, week...), Until: tt.now}, tt.now)
			if err != nil {
				t.Fatal(err)
			}
			if q.Basis != tt.basis || q.AgeTradingDays != tt.age || q.TooOld() != tt.tooOld || !q.WellFormed() || !q.Price.Equal(p.Price) || q.Tick.Cmp(p.Tick) != 0 {
				t.Errorf("QuoteAt = %+v, want %s aged %d", q, tt.basis, tt.age)
			}
		})
	}
}

func TestQuoteAtOfNoQuote(t *testing.T) {
	t.Parallel()
	good := func() *execution.LatestPrice {
		return &execution.LatestPrice{Price: pln(t, "100"), Session: day(t, 4), Source: "market-1"}
	}
	backwards := sessionsOn(t, 4)
	backwards[0].Opens, backwards[0].Closes = backwards[0].Closes, backwards[0].Opens
	for name, tt := range map[string]struct {
		change   func(*execution.LatestPrice)
		sessions []execution.TradingSession
	}{
		"no price":                    {func(p *execution.LatestPrice) { p.Price = kernel.Money{} }, sessionsOn(t, 4)},
		"a price of zero":             {func(p *execution.LatestPrice) { p.Price = pln(t, "0") }, sessionsOn(t, 4)},
		"no source":                   {func(p *execution.LatestPrice) { p.Source = "" }, sessionsOn(t, 4)},
		"a negative tick":             {func(p *execution.LatestPrice) { p.Tick = kernel.NewDecimal(-1, 0) }, sessionsOn(t, 4)},
		"no session":                  {func(p *execution.LatestPrice) { p.Session = kernel.Date{} }, sessionsOn(t, 4)},
		"a session that hasn't been":  {func(p *execution.LatestPrice) { p.Session = day(t, 7) }, sessionsOn(t, 4, 7)},
		"a day that isn't a session":  {func(p *execution.LatestPrice) { p.Session = day(t, 5) }, sessionsOn(t, 4, 7)},
		"no calendar":                 {func(*execution.LatestPrice) {}, nil},
		"a session twice":             {func(*execution.LatestPrice) {}, sessionsOn(t, 4, 4)},
		"a session that never opened": {func(*execution.LatestPrice) {}, backwards},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := good()
			tt.change(p)
			if q, err := execution.QuoteAt(p, &execution.Calendar{Sessions: tt.sessions, Until: at(4, 20)}, at(4, 20)); !errors.Is(err, execution.ErrUnusablePrice) || q.WellFormed() {
				t.Errorf("QuoteAt = %+v, %v; want ErrUnusablePrice", q, err)
			}
		})
	}
}

// TestQuoteAtOfACalendarThatEnds has a price of the 4th and a calendar that knows only that
// week: once it has ended, the price's age isn't known, so it is no fresh one.
func TestQuoteAtOfACalendarThatEnds(t *testing.T) {
	t.Parallel()
	p := &execution.LatestPrice{Price: pln(t, "100"), Session: day(t, 4), Source: "market-1"}
	for name, tt := range map[string]struct {
		until time.Time
		want  error
	}{
		"it ends now":             {at(20, 12), nil},
		"it ends later":           {at(21, 0), nil},
		"it ended a moment ago":   {at(20, 12).Add(-time.Nanosecond), execution.ErrUnusablePrice},
		"it ended weeks ago":      {at(5, 0), execution.ErrUnusablePrice},
		"it says nothing of that": {time.Time{}, execution.ErrUnusablePrice},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := &execution.Calendar{Sessions: sessionsOn(t, 4), Until: tt.until}
			if q, err := execution.QuoteAt(p, c, at(20, 12)); !errors.Is(err, tt.want) || q.WellFormed() != (tt.want == nil) {
				t.Errorf("QuoteAt = %+v, %v; want %v", q, err, tt.want)
			}
		})
	}
}
