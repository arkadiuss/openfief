package fiefs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

var errNoQuote = errors.New("no quote")

// dayOfMarch is the day of March 2026, which begins on a Sunday, and morning its start.
func dayOfMarch(t *testing.T, day int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, 3, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func morning(day int) time.Time { return time.Date(2026, 3, day, 0, 0, 0, 0, time.UTC) }

// TestCloseAt checks which close values a fief at a moment (D-246): that of the latest session
// that had closed, or on a market of unknown sessions the latest day's, with its age.
func TestCloseAt(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	money := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), pln) }
	price := func(day int) fiefs.DayPrice {
		return fiefs.DayPrice{Day: dayOfMarch(t, day), Price: money(int64(100 + day)), Source: "source-1"}
	}
	// Sessions on each day from the 2nd to the 13th, each from its start to the next one's.
	var sessions []fiefs.MarketSession
	for day := 2; day <= 13; day++ {
		sessions = append(sessions, fiefs.MarketSession{Day: dayOfMarch(t, day), Opens: morning(day), Closes: morning(day + 1)})
	}
	known := fiefs.MarketCalendar{Sessions: sessions, Until: morning(31)}
	unknown := fiefs.MarketCalendar{Unknown: true}
	// The quote of the test is two sessions old, whatever is asked of it.
	quote := func(p fiefs.DayPrice, _ *fiefs.MarketCalendar, _ time.Time) (fiefs.Quote, error) {
		return fiefs.Quote{Price: p.Price, AgeTradingDays: 2}, nil
	}
	everyOtherDay := func(d kernel.Date) bool { return d.Day()%2 == 0 }
	of := func(day, age int) fiefs.Close {
		return fiefs.Close{Price: money(int64(100 + day)), Day: dayOfMarch(t, day), AgeTradingDays: age}
	}
	with := func(c fiefs.Close, change func(*fiefs.Close)) fiefs.Close {
		change(&c)
		return c
	}
	awaited := func(c *fiefs.Close) { c.Awaited = true }
	provisional := func(c *fiefs.Close) { c.Provisional = true }
	noCalendar := func(c *fiefs.Close) { c.Unknown = fiefs.UnknownNoCalendar }
	disputed := func(c *fiefs.Close) { c.Unknown = fiefs.UnknownPriceDisputed }
	tests := []struct {
		name     string
		prices   []fiefs.DayPrice
		disputed []int
		calendar fiefs.MarketCalendar
		at       int
		want     fiefs.Close
	}{
		{"no price", nil, nil, known, 5, fiefs.Close{Unknown: fiefs.UnknownNoPrice}},
		{"none of a closed session", []fiefs.DayPrice{price(5)}, nil, known, 5, fiefs.Close{Unknown: fiefs.UnknownNoPrice}},
		{"the latest closed session's", []fiefs.DayPrice{price(3), price(4), price(5)}, nil, known, 5, of(4, 2)},
		{"no later one stored", []fiefs.DayPrice{price(3), price(4)}, nil, known, 5, with(of(4, 2), provisional)},
		{"a later session's not in", []fiefs.DayPrice{price(3)}, nil, known, 5, with(with(of(3, 2), provisional), awaited)},
		{"overdue", []fiefs.DayPrice{price(3)}, nil, known, 9, with(with(with(of(3, 2), provisional), awaited), func(c *fiefs.Close) { c.Overdue = true })},
		{"disputed", []fiefs.DayPrice{price(3), price(4), price(5)}, []int{4}, known, 5, with(of(4, 2), disputed)},
		{"unknown sessions, its age by the days that may have traded", []fiefs.DayPrice{price(3), price(9)}, nil, unknown, 8, with(of(3, 3), noCalendar)},
		{"unknown sessions, no price yet", []fiefs.DayPrice{price(9)}, nil, unknown, 8, fiefs.Close{Unknown: fiefs.UnknownNoCalendar}},
		{"unknown sessions, disputed", []fiefs.DayPrice{price(3)}, []int{3}, unknown, 3, with(of(3, 0), disputed)},
		{"past the calendar's end", []fiefs.DayPrice{price(3)}, nil, fiefs.MarketCalendar{Sessions: sessions, Until: morning(4)}, 5, with(of(3, 1), noCalendar)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			days := map[kernel.Date]bool{}
			for _, d := range tt.disputed {
				days[dayOfMarch(t, d)] = true
			}
			h := fiefs.NewCloseHistory(tt.prices, days, tt.calendar, morning(tt.at))
			got, err := h.CloseAt(morning(tt.at), quote, everyOtherDay)
			if diff := cmp.Diff(tt.want, got); err != nil || diff != "" {
				t.Errorf("CloseAt = %v (-want +got):\n%s", err, diff)
			}
		})
	}
}

// TestCloseAtAsksTheAgeAtTheMomentBefore asks how old a close is the moment before the one
// asked about, since a day that ends as the next session opens is still its own.
func TestCloseAtAsksTheAgeAtTheMomentBefore(t *testing.T) {
	t.Parallel()
	d := dayOfMarch(t, 2)
	calendar := fiefs.MarketCalendar{Sessions: []fiefs.MarketSession{{Day: d, Opens: morning(2), Closes: morning(3)}}, Until: morning(31)}
	var asked time.Time
	_, err := fiefs.NewCloseHistory([]fiefs.DayPrice{{Day: d}}, nil, calendar, morning(3)).CloseAt(morning(3),
		func(_ fiefs.DayPrice, _ *fiefs.MarketCalendar, at time.Time) (fiefs.Quote, error) {
			asked = at
			return fiefs.Quote{}, errNoQuote
		}, nil)
	if !errors.Is(err, errNoQuote) || !asked.Equal(morning(3).Add(-1)) {
		t.Errorf("CloseAt = %v, asked the age at %v; want errNoQuote and the moment before", err, asked)
	}
}
