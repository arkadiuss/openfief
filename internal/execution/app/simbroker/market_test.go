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

// closesFunc is a price source.
type closesFunc func(first, last kernel.Date) []simbroker.Close

func (f closesFunc) Closes(_ context.Context, _ ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	return f(first, last), nil
}

// TestADayBeginsWhereTheClockIs has a day begin at midnight an hour ahead of UTC,
// where UTC still has the day before.
func TestADayBeginsWhereTheClockIs(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	ahead := time.FixedZone("an hour ahead", int(time.Hour/time.Second))
	clock := time.Date(2026, time.December, 1, 23, 59, 0, 0, ahead)
	b := simbroker.New(brokertest.NewMemory(), closesFunc(func(first, last kernel.Date) []simbroker.Close {
		var out []simbroker.Close
		for i, price := range []string{"52", "48"} {
			if d := day(t, i+1); !d.Before(first) && !d.After(last) {
				out = append(out, simbroker.Close{Day: d, Price: pln(t, price)})
			}
		}
		return out
	}), func() time.Time { return clock })
	noErr(t, b.Open(t.Context(), "practice", pln(t, "100"), pln(t, "1")))
	_, err = b.Place(t.Context(), &app.PlaceOrder{
		Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0)), Limit: pln(t, "50"),
	})
	noErr(t, err)
	clock = clock.Add(time.Minute)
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
		{name: "in two currencies", closes: []simbroker.Close{one(17, "2"), {Day: day(t, 18), Price: kernel.NewMoney(kernel.NewDecimal(2, 0), kernel.Currency{})}}},
	}
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := simbroker.New(brokertest.NewMemory(), closesFunc(func(kernel.Date, kernel.Date) []simbroker.Close { return tt.closes }),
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
