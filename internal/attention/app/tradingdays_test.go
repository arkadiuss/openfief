package app_test

import (
	"fmt"
	"maps"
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

// restOfDay is the subject of the shared item of the day of the trades.
const restOfDay = "a/day/2026-03-02"

// noon is the middle of the day of the trades.
func noon() time.Time { return time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC) }

// newFullDay has as many open orders of one day as a day has items for.
func newFullDay(t *testing.T) *tradesSwept {
	t.Helper()
	s := &tradesSwept{f: &fakeTrading{}, items: map[string]*attention.Item{}, at: noon()}
	for n := range app.MaxItemsOfADay {
		s.open(fmt.Sprintf("own-%d", n), "ETF1", noon().Add(time.Duration(n)*time.Minute))
	}
	if got := s.sweep(t); len(got) != app.MaxItemsOfADay {
		t.Fatalf("%d items, want %d", len(got), app.MaxItemsOfADay)
	}
	return s
}

// open has an order stand open at the broker that wasn't sent from here.
func (s *tradesSwept) open(name, symbol string, at time.Time) {
	s.f.direct = append(s.f.direct, app.OutsideTrade{Account: "a", Order: name, Symbol: symbol, First: at})
}

// changed sweeps and fails the test unless that changed the items of want alone, for its reasons.
func (s *tradesSwept) changed(t *testing.T, when string, want map[string]attention.Reason) {
	t.Helper()
	if got := s.sweep(t); !maps.Equal(got, want) {
		t.Errorf("%s: %v changed, want %v", when, got, want)
	}
}

// says fails the test unless the shared item has the text.
func (s *tradesSwept) says(t *testing.T, when, want string) {
	t.Helper()
	if detail := s.items[restOfDay].Current().Detail; !strings.Contains(detail, want) {
		t.Errorf("%s: %q, want %q in it", when, detail, want)
	}
}

// TestADirectTradeKeepsItsItem has as many open orders as a day has items for and three more.
// Those with an item keep it whatever comes before them, and one of the rest that fills opens
// the shared item again. That one is told of in steps, and never because there are fewer.
func TestADirectTradeKeepsItsItem(t *testing.T) {
	t.Parallel()
	s := newFullDay(t)
	s.open("rest-1", "ETF2", noon().Add(-time.Hour)) // before all of the others
	s.changed(t, "one more", map[string]attention.Reason{restOfDay: attention.ReasonRaised})
	s.says(t, "one more", "(fewer than 10 orders, no fills, 1 symbol), the last for ETF2.")
	s.open("rest-2", "ETF3", noon().Add(time.Hour))
	s.open("rest-3", "ETF3", noon().Add(time.Hour))
	s.changed(t, "three more", map[string]attention.Reason{restOfDay: attention.ReasonChanged}) // of a new symbol
	s.open("rest-4", "ETF3", noon().Add(time.Hour))
	s.changed(t, "another of it", nil)
	s.items[restOfDay].Changes = append(s.items[restOfDay].Changes, attention.Change{Seq: 2, State: attention.StateResolved, Reason: attention.ReasonResolved, Detail: s.items[restOfDay].Current().Detail, At: s.at})
	s.changed(t, "the owner resolved it", nil)
	last := func() *app.OutsideTrade { return &s.f.direct[len(s.f.direct)-1] }
	i := slices.IndexFunc(s.f.direct, func(o app.OutsideTrade) bool { return o.Order == "rest-2" })
	s.f.direct[i].Fills = 1
	s.changed(t, "one of the rest filled", map[string]attention.Reason{restOfDay: attention.ReasonReopened})
	s.says(t, "one of the rest filled", "(fewer than 10 orders, fewer than 10 fills, 2 symbols), the last for ETF3, ETF2.")
	for n := range 9 {
		s.open(fmt.Sprintf("flood-%d", n), "ETF4", noon().Add(2*time.Hour))
		last().Fills = 1
	}
	s.changed(t, "twelve more", map[string]attention.Reason{restOfDay: attention.ReasonChanged})
	s.says(t, "twelve more", "(10 or more orders, 10 or more fills, 3 symbols), the last for ETF4, ETF3, ETF2.")
	s.f.direct = slices.DeleteFunc(s.f.direct, func(o app.OutsideTrade) bool { return !strings.HasPrefix(o.Order, "own") })
	s.changed(t, "none of the rest", nil)
}

// TestANewSymbolIsAlwaysNamed has twenty more orders of a full day, each of a symbol of its own:
// the shared item names each new one until there are ten, and then says so once.
func TestANewSymbolIsAlwaysNamed(t *testing.T) {
	t.Parallel()
	s := newFullDay(t)
	for n := range 20 {
		symbol := fmt.Sprintf("NEW%d", n)
		s.open(symbol, symbol, noon().Add(time.Hour+time.Duration(n)*time.Minute))
		reason := attention.ReasonChanged
		if n == 0 {
			reason = attention.ReasonRaised
		}
		if n >= 10 { // the tenth was the last told of on its own
			s.changed(t, symbol, nil)
			continue
		}
		s.changed(t, symbol, map[string]attention.Reason{restOfDay: reason})
		s.says(t, symbol, "the last for "+symbol)
	}
	s.says(t, "20 new symbols", ", 10 or more symbols), the last for NEW9, NEW8, NEW7.")
}

// TestTheSharedItemSaysHowManyMore has five symbols, of which the text names three.
func TestTheSharedItemSaysHowManyMore(t *testing.T) {
	t.Parallel()
	s := newFullDay(t)
	for n := range 5 {
		symbol := fmt.Sprintf("NEW%d", n)
		s.open(symbol, symbol, noon().Add(time.Hour+time.Duration(n)*time.Minute))
	}
	s.changed(t, "five more", map[string]attention.Reason{restOfDay: attention.ReasonRaised})
	s.says(t, "five more", ", 5 symbols), the last for NEW4, NEW3, NEW2 and 2 more.")
}
