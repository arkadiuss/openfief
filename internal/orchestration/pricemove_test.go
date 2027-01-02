package orchestration

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

func TestPriceMove(t *testing.T) {
	t.Parallel()
	day := func(s string) kernel.Date {
		t.Helper()
		d, err := kernel.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	decimal := func(s string) kernel.Decimal {
		t.Helper()
		d, err := kernel.ParseDecimal(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	closed := func(on, price, currency string) DayClose {
		t.Helper()
		c, err := kernel.ParseCurrency(currency)
		if err != nil {
			t.Fatal(err)
		}
		m, err := kernel.ParseMoney(price, c)
		if err != nil {
			t.Fatal(err)
		}
		return DayClose{Day: day(on), Price: m}
	}
	disputed := func(c DayClose) DayClose { c.Disputed = true; return c }
	before := closed("2026-03-02", "100", "PLN")
	newest := func(price string) DayClose { return closed("2026-03-03", price, "PLN") }
	for name, tt := range map[string]struct {
		closes  []DayClose
		passed  kernel.Date
		percent string
		want    Answer
	}{
		"further up":                    {closes: []DayClose{before, newest("105.01")}, want: Yes},
		"further down":                  {closes: []DayClose{before, newest("94.99")}, want: Yes},
		"exactly the percentage up":     {closes: []DayClose{before, newest("105")}, want: No},
		"exactly the percentage down":   {closes: []DayClose{before, newest("95")}, want: No},
		"a decimal percentage":          {closes: []DayClose{before, newest("102.6")}, percent: "2.5", want: Yes},
		"only the one before it counts": {closes: []DayClose{closed("2026-02-27", "50", "PLN"), before, newest("101")}, want: No},
		"no close":                      {want: Unknown},
		"one close":                     {closes: []DayClose{newest("200")}, want: Unknown},
		"none of the last day":          {closes: []DayClose{closed("2026-02-27", "100", "PLN"), closed("2026-03-02", "200", "PLN")}, want: No},
		"one of a day that isn't over":  {closes: []DayClose{before, newest("100"), closed("2026-03-04", "200", "PLN")}, want: No},
		"there when it was set":         {closes: []DayClose{before, newest("200")}, passed: day("2026-03-03"), want: No},
		"after what was there":          {closes: []DayClose{before, newest("200")}, passed: day("2026-03-02"), want: Yes},
		"two currencies":                {closes: []DayClose{before, closed("2026-03-03", "200", "EUR")}, want: Unknown},
		"a close of zero":               {closes: []DayClose{closed("2026-03-02", "0", "PLN"), newest("200")}, want: Unknown},
		"a newest close of zero":        {closes: []DayClose{before, newest("0")}, want: Unknown},
		"a missing price":               {closes: []DayClose{{Day: day("2026-03-02")}, newest("200")}, want: Unknown},
		"a disputed newest":             {closes: []DayClose{before, disputed(newest("200"))}, want: Unknown},
		"a disputed one before":         {closes: []DayClose{disputed(before), newest("200")}, want: Unknown},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			percent := tt.percent
			if percent == "" {
				percent = "5"
			}
			if got := PriceMove(tt.closes, day("2026-03-03"), tt.passed, decimal(percent)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckPriceMove(t *testing.T) {
	t.Parallel()
	for percent, ok := range map[string]bool{"0.01": true, "5": true, "99.99": true, "0": false, "-5": false, "100": false, "250": false} {
		d, err := kernel.ParseDecimal(percent)
		if err != nil {
			t.Fatal(err)
		}
		if got := CheckPriceMove(d); (got == nil) != ok || (!ok && !errors.Is(got, ErrInvalidPriceMove)) {
			t.Errorf("%s: %v", percent, got)
		}
	}
}
