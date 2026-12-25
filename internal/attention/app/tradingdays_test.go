package app_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestAFloodIsFewItems has 3,000 direct trades and as many reports that can't be booked on
// one day of an account, and a few on another day and account: the flood is as many items as
// a day has at most and one more, which counts the rest, and the others have theirs.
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
		f.direct[n].Symbol = fmt.Sprintf("%04d-%s", n, longest())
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
		if rest := items[kind+" a/day/2026-03-02"]; !strings.Contains(rest, "there are others (1000 or more ") || !strings.HasSuffix(rest, "resolve this.") {
			t.Errorf("%s: the rest of the day says %q", kind, rest)
		}
		for _, name := range []string{"a/flood-0000", fmt.Sprintf("a/flood-%04d", app.MaxItemsOfADay-1), "a/next day", "b/other-0"} {
			if _, there := items[kind+" "+name]; !there {
				t.Errorf("%s: %s has no item of its own", kind, name)
			}
		}
	}
}

// tradesSwept are the direct trades' items over a few sweeps, by subject.
type tradesSwept struct {
	f     *fakeTrading
	items map[string]*attention.Item
	at    time.Time
}

// sweep reconciles the items with what the check finds beside them, and returns the reasons of
// what changed, by subject.
func (s *tradesSwept) sweep(t *testing.T) map[string]attention.Reason {
	t.Helper()
	stored := make([]attention.Item, 0, len(s.items))
	for _, it := range s.items {
		stored = append(stored, *it)
	}
	check := app.TradingChecks(s.f)[0]
	found, err := check.Among(t.Context(), stored)
	if err != nil {
		t.Fatalf("the check: %v", err)
	}
	s.at = s.at.Add(time.Minute)
	steps, err := attention.Reconcile(check.Kind, stored, found, s.at)
	if err != nil {
		t.Fatalf("reconciling: %v", err)
	}
	out := map[string]attention.Reason{}
	for _, step := range steps {
		it := s.items[step.Subject]
		if it == nil {
			it = &attention.Item{ID: int64(len(s.items) + 1), Kind: step.Kind, Subject: step.Subject}
			s.items[step.Subject] = it
		}
		it.Changes = append(it.Changes, step.Change)
		out[step.Subject] = step.Change.Reason
	}
	return out
}

// TestADirectTradeKeepsItsItem has as many open orders as a day has items for and three more.
// Those with an item keep it whatever comes before them, and one of the rest that fills opens
// the shared item again. That one is told of in steps, and never because there are fewer.
func TestADirectTradeKeepsItsItem(t *testing.T) {
	t.Parallel()
	const rest = "a/day/2026-03-02"
	noon := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	s := &tradesSwept{f: &fakeTrading{}, items: map[string]*attention.Item{}, at: noon}
	open := func(name, symbol string, at time.Time) {
		s.f.direct = append(s.f.direct, app.OutsideTrade{Account: "a", Order: name, Symbol: symbol, First: at})
	}
	changed := func(when string, want map[string]attention.Reason) {
		t.Helper()
		got := s.sweep(t)
		if len(got) != len(want) {
			t.Errorf("%s: %v changed, want %v", when, got, want)
		}
		for subject, reason := range want {
			if got[subject] != reason {
				t.Errorf("%s: %s was %q, want %q", when, subject, got[subject], reason)
			}
		}
	}
	says := func(when, want string) {
		t.Helper()
		if detail := s.items[rest].Current().Detail; !strings.Contains(detail, want) {
			t.Errorf("%s: %q, want %q in it", when, detail, want)
		}
	}
	for n := range app.MaxItemsOfADay {
		open(fmt.Sprintf("own-%d", n), "ETF1", noon.Add(time.Duration(n)*time.Minute))
	}
	if got := s.sweep(t); len(got) != app.MaxItemsOfADay {
		t.Fatalf("%d items, want %d", len(got), app.MaxItemsOfADay)
	}
	open("rest-1", "ETF2", noon.Add(-time.Hour)) // before all of the others
	changed("one more", map[string]attention.Reason{rest: attention.ReasonRaised})
	says("one more", "(fewer than 10 orders, no fills), among them for ETF2.")
	open("rest-2", "ETF3", noon.Add(time.Hour))
	open("rest-3", "ETF3", noon.Add(time.Hour))
	changed("three more", nil)
	s.items[rest].Changes = append(s.items[rest].Changes, attention.Change{Seq: 2, State: attention.StateResolved, Reason: attention.ReasonResolved, Detail: s.items[rest].Current().Detail, At: s.at})
	changed("the owner resolved it", nil)
	last := func() *app.OutsideTrade { return &s.f.direct[len(s.f.direct)-1] }
	i := slices.IndexFunc(s.f.direct, func(o app.OutsideTrade) bool { return o.Order == "rest-2" })
	s.f.direct[i].Fills = 1
	changed("one of the rest filled", map[string]attention.Reason{rest: attention.ReasonReopened})
	says("one of the rest filled", "(fewer than 10 orders, fewer than 10 fills), among them for ETF2, ETF3.")
	for n := range 9 {
		open(fmt.Sprintf("flood-%d", n), "ETF4", noon.Add(2*time.Hour))
		last().Fills = 1
	}
	changed("twelve more", map[string]attention.Reason{rest: attention.ReasonChanged})
	says("twelve more", "(10 or more orders, 10 or more fills), among them for ETF2, ETF3, ETF4.")
	s.f.direct = slices.DeleteFunc(s.f.direct, func(o app.OutsideTrade) bool { return !strings.HasPrefix(o.Order, "own") })
	changed("none of the rest", nil)
}
