package brokertest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errPrices is a price source that is down.
var errPrices = errors.New("no prices today")

// week is a price source with the same made-up closes for every instrument, from
// a Tuesday to the Monday after.
type week struct {
	closes []brokertest.Close
	err    error
}

func (w *week) Closes(_ context.Context, _ ledger.Instrument, first, last kernel.Date) ([]brokertest.Close, error) {
	var out []brokertest.Close
	for _, c := range w.closes {
		if !c.Day.Before(first) && !c.Day.After(last) {
			out = append(out, c)
		}
	}
	return out, w.err
}

// day returns a day of December 2026.
func day(t *testing.T, n int) kernel.Date {
	t.Helper()
	d, err := kernel.NewDate(2026, time.December, n)
	noErr(t, err)
	return d
}

func newWeek(t *testing.T) *week {
	t.Helper()
	return &week{closes: []brokertest.Close{
		{Day: day(t, 1), Price: pln(t, "50")},
		{Day: day(t, 2), Price: pln(t, "52")},
		{Day: day(t, 3), Price: pln(t, "48")},
		{Day: day(t, 4), Price: pln(t, "47")},
		{Day: day(t, 7), Price: pln(t, "55")},
	}}
}

// at returns a time of a day of December 2026.
func at(n, hour int) time.Time { return time.Date(2026, time.December, n, hour, 0, 0, 0, time.UTC) }

// marketAt is a market on the week whose clock the test moves.
type marketAt struct {
	*brokertest.Market

	prices *week
	clock  time.Time
	in     ledger.Instrument
}

// newMarket returns a market with 10,000 PLN and a fee of 1 PLN, on the Tuesday
// at nine.
func newMarket(t *testing.T) *marketAt {
	t.Helper()
	ins, err := brokertest.Instruments(1)
	noErr(t, err)
	m := &marketAt{prices: newWeek(t), clock: at(1, 9), in: ins[0]}
	m.Market, err = brokertest.NewMarket(t.Context(), &brokertest.Config{
		Account: paper, Cash: pln(t, "10000"), Fee: pln(t, "1"), Instruments: ins,
	}, m.prices, func() time.Time { return m.clock })
	noErr(t, err)
	return m
}

// order returns an order of 10 units.
func (m *marketAt) order(ref execution.ClientRef, side execution.Side, limit kernel.Money) *app.PlaceOrder {
	return &app.PlaceOrder{Ref: ref, Account: paper, Instrument: m.in, Side: side, Quantity: units(10), Limit: limit}
}

// fill is what a market says of a fill.
type fill struct {
	Ref   execution.ClientRef
	Price string
	Fee   string
	At    time.Time
}

// fills returns the fills the market reported, each of which must be whole.
func (m *marketAt) fills(t *testing.T) []fill {
	t.Helper()
	all, _, err := m.Events(t.Context(), paper, "")
	noErr(t, err)
	var out []fill
	for i := range all {
		e := &all[i]
		if e.Kind != app.EventFill {
			continue
		}
		if !e.Fill.Quantity.Equal(e.Quantity) {
			t.Errorf("order %s filled %s of %s units; want it whole", e.Ref, e.Fill.Quantity, e.Quantity)
		}
		out = append(out, fill{Ref: e.Ref, Price: e.Fill.Price.String(), Fee: e.Fill.Fee.String(), At: e.Fill.At})
	}
	return out
}

func TestFirstReached(t *testing.T) {
	t.Parallel()
	closes := newWeek(t).closes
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
			got, ok := brokertest.FirstReached(tt.side, pln(t, tt.limit), closes)
			if ok != (tt.want != 0) || (ok && !got.Day.Equal(day(t, tt.want))) {
				t.Errorf("FirstReached = %s, %v; want 2026-12-%02d", got.Day, ok, tt.want)
			}
		})
	}
}

// TestMarketFillsByTheDaysPrices places a buy that fills at once, a buy and a sale
// that wait, and one that never fills. A market asked every hour and one asked
// only at the week's end say the same.
func TestMarketFillsByTheDaysPrices(t *testing.T) {
	t.Parallel()
	want := []fill{
		{Ref: "now", Price: "50 PLN", Fee: "1 PLN", At: at(1, 9)},
		{Ref: "dip", Price: "48 PLN", Fee: "1 PLN", At: at(3, 0)},
		{Ref: "peak", Price: "55 PLN", Fee: "1 PLN", At: at(7, 0)},
	}
	tests := []struct {
		name string
		step time.Duration
	}{
		{name: "asked every hour", step: time.Hour},
		{name: "asked once a day", step: 24 * time.Hour},
		{name: "asked at the week's end", step: 6 * 24 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newMarket(t)
			for _, o := range []*app.PlaceOrder{
				m.order("now", execution.SideBuy, pln(t, "51")), m.order("peak", execution.SideSell, pln(t, "53")),
				m.order("dip", execution.SideBuy, pln(t, "49")), m.order("never", execution.SideBuy, pln(t, "40")),
			} {
				_, err := m.Place(t.Context(), o)
				noErr(t, err)
			}
			for end := at(7, 9); m.clock.Before(end); {
				m.clock = m.clock.Add(tt.step)
				m.fills(t)
			}
			if diff := cmp.Diff(want, m.fills(t)); diff != "" {
				t.Errorf("fills (-want +got):\n%s", diff)
			}
			m.checkLeft(t, "9567 PLN", 10, "never")
		})
	}
}

// checkLeft checks the account's cash, units and its one open order.
func (m *marketAt) checkLeft(t *testing.T, cash string, held int64, open execution.ClientRef) {
	t.Helper()
	got, err := m.Cash(t.Context(), paper)
	noErr(t, err)
	if c := got[pln(t, "1").Currency()]; c.String() != cash {
		t.Errorf("cash = %s, want %s", c, cash)
	}
	units10, err := m.Holdings(t.Context(), paper)
	noErr(t, err)
	if q := units10[m.in]; !q.Equal(units(held)) {
		t.Errorf("%s units held, want %d", q, held)
	}
	orders, err := m.OpenOrders(t.Context(), paper)
	noErr(t, err)
	if len(orders) != 1 || orders[0].Ref != open {
		t.Errorf("open orders = %+v, want %s alone", orders, open)
	}
}

func TestMarketDatesAFillOfItsPlacementDay(t *testing.T) {
	t.Parallel()
	m := newMarket(t)
	m.clock = at(5, 12) // a Saturday: Friday's price is past
	_, err := m.Place(t.Context(), m.order("weekend", execution.SideBuy, pln(t, "56")))
	noErr(t, err)
	if got := m.fills(t); len(got) != 0 {
		t.Errorf("fills on a weekend = %v, want none", got)
	}
	m.clock = at(7, 15)
	want := []fill{{Ref: "weekend", Price: "55 PLN", Fee: "1 PLN", At: at(7, 0)}}
	if diff := cmp.Diff(want, m.fills(t)); diff != "" {
		t.Errorf("fills on Monday (-want +got):\n%s", diff)
	}
}

func TestMarketCancelComesAfterTheDaysFills(t *testing.T) {
	t.Parallel()
	m := newMarket(t)
	for _, o := range []*app.PlaceOrder{m.order("dip", execution.SideBuy, pln(t, "49")), m.order("low", execution.SideBuy, pln(t, "40"))} {
		_, err := m.Place(t.Context(), o)
		noErr(t, err)
	}
	m.clock = at(3, 9)
	noErr(t, m.Cancel(t.Context(), paper, "dip"))
	noErr(t, m.Cancel(t.Context(), paper, "low"))
	m.clock = at(7, 9)
	orders, err := m.Orders(t.Context(), paper, []execution.ClientRef{"dip", "low"})
	noErr(t, err)
	if len(orders) != 2 || orders[0].State != execution.ReportedFilled || orders[1].State != execution.ReportedCancelled {
		t.Errorf("orders = %+v; want the one Thursday reached filled and the other cancelled", orders)
	}
	if ok, err := m.Remembers(t.Context(), paper, at(1, 0)); err != nil || !ok {
		t.Errorf("Remembers = %v, %v; want yes", ok, err)
	}
}

// TestMarketWithoutPrices checks that a call fails while the prices can't be read,
// that nothing fills meanwhile, and that the days are made up for after.
func TestMarketWithoutPrices(t *testing.T) {
	t.Parallel()
	m := newMarket(t)
	_, err := m.Place(t.Context(), m.order("dip", execution.SideBuy, pln(t, "49")))
	noErr(t, err)
	m.clock, m.prices.err = at(4, 9), errPrices
	if _, err := m.OpenOrders(t.Context(), paper); !errors.Is(err, errPrices) {
		t.Errorf("OpenOrders: err = %v, want the source's", err)
	}
	if _, err := m.Place(t.Context(), m.order("late", execution.SideBuy, pln(t, "60"))); !errors.Is(err, errPrices) {
		t.Errorf("Place: err = %v, want the source's", err)
	}
	if err := m.Cancel(t.Context(), paper, "dip"); !errors.Is(err, errPrices) {
		t.Errorf("Cancel: err = %v, want the source's", err)
	}
	m.prices.err = nil
	want := []fill{{Ref: "dip", Price: "48 PLN", Fee: "1 PLN", At: at(3, 0)}}
	if diff := cmp.Diff(want, m.fills(t)); diff != "" {
		t.Errorf("fills once the prices are back (-want +got):\n%s", diff)
	}
}

func TestMarketRejects(t *testing.T) {
	t.Parallel()
	m := newMarket(t)
	tests := []struct {
		name string
		o    *app.PlaceOrder
	}{
		{name: "a buy over the cash", o: m.order("a", execution.SideBuy, pln(t, "1000"))},
		{name: "a sale of units not held", o: m.order("b", execution.SideSell, pln(t, "1"))},
	}
	for _, tt := range tests {
		if _, err := m.Place(t.Context(), tt.o); !errors.Is(err, app.ErrBrokerRejected) {
			t.Errorf("%s: err = %v, want ErrBrokerRejected", tt.name, err)
		}
	}
	if got := m.fills(t); len(got) != 0 {
		t.Errorf("fills = %v, want none", got)
	}
}

func TestNewMarketRefusesPricesItCantUse(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseCurrency("USD")
	noErr(t, err)
	tests := []struct {
		name   string
		closes []brokertest.Close
		err    error
		want   error
	}{
		{name: "none in the last week", closes: []brokertest.Close{{Day: day(t, 1), Price: pln(t, "50")}}, want: brokertest.ErrNoPrice},
		{name: "in another currency", closes: []brokertest.Close{{Day: day(t, 18), Price: kernel.NewMoney(kernel.NewDecimal(1, 0), usd)}}, want: brokertest.ErrBadClose},
		{name: "of zero", closes: []brokertest.Close{{Day: day(t, 18), Price: pln(t, "0")}}, want: brokertest.ErrBadClose},
		{name: "out of order", closes: []brokertest.Close{{Day: day(t, 18), Price: pln(t, "2")}, {Day: day(t, 17), Price: pln(t, "2")}}, want: brokertest.ErrBadClose},
		{name: "a source that is down", err: errPrices, want: errPrices},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ins, err := brokertest.Instruments(1)
			noErr(t, err)
			_, err = brokertest.NewMarket(t.Context(), &brokertest.Config{Account: paper, Cash: pln(t, "1"), Fee: pln(t, "0"), Instruments: ins},
				&week{closes: tt.closes, err: tt.err}, func() time.Time { return at(18, 9) })
			if !errors.Is(err, tt.want) {
				t.Errorf("NewMarket: err = %v, want %v", err, tt.want)
			}
		})
	}
}
