package simbroker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func pln(t *testing.T, amount string) kernel.Money {
	t.Helper()
	in, err := kernel.ParseCurrency("PLN")
	noErr(t, err)
	m, err := kernel.ParseMoney(amount, in)
	noErr(t, err)
	return m
}

// day returns a day of December 2026.
func day(t *testing.T, n int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.December, n)
	noErr(t, err)
	return d
}

func TestFirstReached(t *testing.T) {
	t.Parallel()
	closes := []simbroker.Close{
		{Day: day(t, 1), Price: pln(t, "50")},
		{Day: day(t, 2), Price: pln(t, "52")},
		{Day: day(t, 3), Price: pln(t, "48")},
		{Day: day(t, 4), Price: pln(t, "47")},
		{Day: day(t, 7), Price: pln(t, "55")},
	}
	tests := []struct {
		name  string
		side  execution.Side
		limit string
		want  int // the day, 0 for none
	}{
		{name: "a buy fills on the first day under its limit", side: execution.SideBuy, limit: "49", want: 3},
		{name: "a buy fills at its limit", side: execution.SideBuy, limit: "48", want: 3},
		{name: "a buy a grosz short waits a day", side: execution.SideBuy, limit: "47.99", want: 4},
		{name: "a buy above the price fills at once", side: execution.SideBuy, limit: "60", want: 1},
		{name: "a buy no day reaches", side: execution.SideBuy, limit: "46.99"},
		{name: "a sale fills on the first day above its limit", side: execution.SideSell, limit: "51", want: 2},
		{name: "a sale fills at its limit", side: execution.SideSell, limit: "52", want: 2},
		{name: "a sale a grosz over waits for Monday", side: execution.SideSell, limit: "52.01", want: 7},
		{name: "a sale no day reaches", side: execution.SideSell, limit: "55.01"},
		{name: "an order that is neither", side: "", limit: "50"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := simbroker.FirstReached(tt.side, pln(t, tt.limit), closes)
			if ok != (tt.want != 0) || (ok && !got.Day.Equal(day(t, tt.want))) {
				t.Errorf("FirstReached = %s, %v; want 2026-12-%02d", got.Day, ok, tt.want)
			}
		})
	}
}

// waiting returns an account with a buy of one unit at 50 PLN of each instrument, placed
// at the time.
func waiting(t *testing.T, at time.Time, ins ...ledger.Instrument) *simbroker.State {
	t.Helper()
	s := &simbroker.State{Book: simbroker.Book{Cash: pln(t, "1000"), Fee: pln(t, "1"), Units: map[ledger.Instrument]kernel.Quantity{}}, Through: day(t, 1)}
	for _, in := range ins {
		_, err := s.Take(&app.PlaceOrder{Instrument: in, Side: execution.SideBuy, Quantity: units(t, "1"), Limit: pln(t, "50")}, at, day(t, 1), nil)
		noErr(t, err)
	}
	return s
}

// TestADayIsTriedUntilItIsOver has the prices of two instruments come at different times
// of a day: the day is done with once both are there, or once it is over.
func TestADayIsTriedUntilItIsOver(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(2)
	noErr(t, err)
	high := func(n int) []simbroker.Close { return []simbroker.Close{{Day: day(t, n), Price: pln(t, "60")}} }
	at := func(n, hour int) time.Time { return time.Date(2026, time.December, n, hour, 0, 0, 0, time.UTC) }
	s := waiting(t, at(1, 8), ins...)
	if !s.Through.Equal(day(t, 1).AddDays(-1)) {
		t.Errorf("tried through %s with orders that came before the day's price", s.Through)
	}
	steps := []struct {
		name   string
		at     time.Time
		today  int
		closes map[ledger.Instrument][]simbroker.Close
		want   int
	}{
		{name: "one price of two", at: at(2, 9), today: 2, closes: map[ledger.Instrument][]simbroker.Close{ins[0]: high(2)}, want: 1},
		{name: "both prices", at: at(2, 12), today: 2, closes: map[ledger.Instrument][]simbroker.Close{ins[0]: high(2), ins[1]: high(2)}, want: 2},
		{name: "the same day again, whose prices weren't asked for", at: at(2, 15), today: 2, want: 2},
		{name: "a day without a price is over", at: at(5, 9), today: 5, closes: map[ledger.Instrument][]simbroker.Close{ins[0]: high(3)}, want: 4},
	}
	for _, step := range steps {
		s.Pass(step.at, day(t, step.today), step.closes)
		if !s.Through.Equal(day(t, step.want)) {
			t.Errorf("%s: tried through %s, want 2026-12-%02d", step.name, s.Through, step.want)
		}
	}
	s = &simbroker.State{Book: simbroker.Book{}, Through: day(t, 1)}
	s.Pass(at(3, 9), day(t, 3), nil)
	if !s.Through.Equal(day(t, 3)) {
		t.Errorf("tried through %s with nothing waiting, want today", s.Through)
	}
}

// TestNoOrderFillsBeforeItWasPlaced gives an order the prices of the days before it, and
// of the day it was placed on, which begins where the clock is.
func TestNoOrderFillsBeforeItWasPlaced(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	ahead := time.FixedZone("an hour ahead", int(time.Hour/time.Second))
	placed := time.Date(2026, time.December, 3, 0, 0, 0, 0, ahead) // the 2nd in UTC
	closes := map[ledger.Instrument][]simbroker.Close{ins[0]: {
		{Day: day(t, 1), Price: pln(t, "10")}, {Day: day(t, 2), Price: pln(t, "20")}, {Day: day(t, 3), Price: pln(t, "30")}, {Day: day(t, 4), Price: pln(t, "40")},
	}}
	for loc, want := range map[*time.Location]string{ahead: "30 PLN", time.UTC: "20 PLN"} {
		s := waiting(t, placed, ins[0])
		s.Pass(placed.AddDate(0, 0, 2).In(loc), day(t, 4), closes)
		if len(s.News) != 1 || s.News[0].Fill.Price.String() != want || s.News[0].Fill.At.Before(placed) {
			t.Errorf("%s: the broker reports %+v, want a fill at %s and not before the order", loc, s.News, want)
		}
	}
	s := waiting(t, placed, ins[0])
	s.Pass(placed, day(t, 3), map[ledger.Instrument][]simbroker.Close{ins[0]: closes[ins[0]][:2]})
	if len(s.News) != 0 {
		t.Errorf("filled on a day before the order: %+v", s.News)
	}
}

// closesFunc is a price source.
type closesFunc func(first, last kernel.Date) []simbroker.Close

func (f closesFunc) Closes(_ context.Context, _ ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	return f(first, last), nil
}

// TestADayBeginsWhereTheClockIs has a day begin at midnight an hour ahead of UTC,
// where UTC still has the day before, by the store's clock.
func TestADayBeginsWhereTheClockIs(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	ahead := time.FixedZone("an hour ahead", int(time.Hour/time.Second))
	clock := time.Date(2026, time.December, 1, 23, 59, 0, 0, ahead)
	store := brokertest.NewMemory()
	store.SetNow(clock.UTC())
	b := simbroker.New(store, closesFunc(func(first, last kernel.Date) []simbroker.Close {
		var out []simbroker.Close
		for i, price := range []string{"52", "48"} {
			if d := day(t, i+1); !d.Before(first) && !d.After(last) {
				out = append(out, simbroker.Close{Day: d, Price: pln(t, price)})
			}
		}
		return out
	}), ahead)
	noErr(t, b.Open(t.Context(), "practice", pln(t, "100"), pln(t, "1")))
	_, err = b.Place(t.Context(), &app.PlaceOrder{
		Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0)), Limit: pln(t, "50"),
	})
	noErr(t, err)
	clock = clock.Add(time.Minute)
	store.SetNow(clock.UTC())
	events, _, err := b.Events(t.Context(), "practice", "")
	noErr(t, err)
	if len(events) != 2 || !events[1].Fill.At.Equal(clock) {
		t.Errorf("events = %+v, want a fill at the new day's midnight", events)
	}
}

// TestBrokerRefusesClosesItCantUse checks that a bad price source fails a call and
// refuses no order for good.
func TestBrokerRefusesClosesItCantUse(t *testing.T) {
	t.Parallel()
	one := func(n int, price string) simbroker.Close {
		return simbroker.Close{Day: day(t, n), Price: pln(t, price)}
	}
	tests := []struct {
		name   string
		closes []simbroker.Close
	}{
		{name: "of zero", closes: []simbroker.Close{one(18, "0")}},
		{name: "out of order", closes: []simbroker.Close{one(18, "2"), one(17, "2")}},
		{name: "two on one day", closes: []simbroker.Close{one(18, "2"), one(18, "2")}},
		{name: "of a later day", closes: []simbroker.Close{one(19, "2")}},
		{name: "too long", closes: []simbroker.Close{one(18, "2.0000000000000000000000000000001")}},
		{name: "in two currencies", closes: []simbroker.Close{one(17, "2"), {Day: day(t, 18), Price: kernel.NewMoney(kernel.NewDecimal(2, 0), kernel.Currency{})}}},
	}
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := simbroker.NewPlayed(brokertest.NewMemory(), closesFunc(func(kernel.Date, kernel.Date) []simbroker.Close { return tt.closes }),
				func() time.Time { return time.Date(2026, time.December, 18, 9, 0, 0, 0, time.UTC) })
			noErr(t, b.Open(t.Context(), "practice", pln(t, "100"), pln(t, "1")))
			_, err := b.Place(t.Context(), &app.PlaceOrder{
				Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0)), Limit: pln(t, "50"),
			})
			if !errors.Is(err, simbroker.ErrBadClose) || errors.Is(err, app.ErrBrokerRejected) {
				t.Errorf("Place: err = %v, want ErrBadClose and no rejection", err)
			}
		})
	}
}
