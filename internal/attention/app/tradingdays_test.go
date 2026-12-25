package app_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestAFloodIsFewItems has 3,000 direct trades and as many reports that can't be booked on
// one day of an account, and a few on another day and account: the flood is as many items as
// a day has at most and one more, which counts the rest, and the others keep theirs.
func TestAFloodIsFewItems(t *testing.T) {
	t.Parallel()
	const flood = 3000
	day := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	f := &fakeTrading{}
	add := func(account, name string, at time.Time) {
		f.direct = append(f.direct, app.OutsideTrade{Account: ledger.AccountID(account), Order: name, Symbol: "ETF1", Fills: 1, First: at})
		f.reports = append(f.reports, app.UnbookedReport{Account: ledger.AccountID(account), Name: name, Reports: 1, First: at})
	}
	for n := range flood {
		add("a", fmt.Sprintf("flood-%04d", n), day.Add(time.Duration(n)*time.Second))
	}
	slices.Reverse(f.direct)
	add("a", "next day", day.AddDate(0, 0, 1))
	for n := range app.MaxItemsOfADay {
		add("b", fmt.Sprintf("other-%d", n), day)
	}
	items := told(t, f)
	if want := 2 * (app.MaxItemsOfADay + 1 + 1 + app.MaxItemsOfADay); len(items) != want {
		t.Errorf("%d items, want %d", len(items), want)
	}
	for _, kind := range []string{"direct-trade", "broker-report-unbooked"} {
		if rest := items[kind+" a/day/2026-03-02"]; !strings.Contains(rest, fmt.Sprintf("there are %d more", flood-app.MaxItemsOfADay)) {
			t.Errorf("%s: the rest of the day says %q", kind, rest)
		}
		for _, name := range []string{"a/flood-0000", fmt.Sprintf("a/flood-%04d", app.MaxItemsOfADay-1), "a/next day", "b/other-0"} {
			if _, there := items[kind+" "+name]; !there {
				t.Errorf("%s: %s has no item of its own", kind, name)
			}
		}
	}
}
