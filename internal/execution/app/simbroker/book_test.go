package simbroker_test

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

func units(t *testing.T, s string) kernel.Quantity {
	t.Helper()
	q, err := kernel.ParseQuantity(s)
	noErr(t, err)
	return q
}

// TestBookCheck asks an account with 100 PLN, 20 units and a fee of 5 PLN for one more
// order beside those that wait.
func TestBookCheck(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(2)
	noErr(t, err)
	euro, err := kernel.ParseCurrency("EUR")
	noErr(t, err)
	order := func(side execution.Side, qty, limit string) simbroker.Order {
		return simbroker.Order{Instrument: ins[0], Side: side, Quantity: units(t, qty), Limit: pln(t, limit)}
	}
	begun := func(o simbroker.Order, filled string) simbroker.Order {
		o.Filled = units(t, filled)
		return o
	}
	inEuro := order(execution.SideBuy, "1", "10")
	inEuro.Limit = kernel.NewMoney(inEuro.Limit.Amount(), euro)
	tests := []struct {
		name    string
		working []simbroker.Order
		order   simbroker.Order
		want    error
	}{
		{name: "a buy of all the cash with its fee", order: order(execution.SideBuy, "10", "9.5")},
		{name: "a buy a grosz over", order: order(execution.SideBuy, "1", "95.01"), want: simbroker.ErrInsufficientCash},
		{
			name: "a waiting buy holds its fee too", working: []simbroker.Order{order(execution.SideBuy, "8", "9")},
			order: order(execution.SideBuy, "1", "18.01"), want: simbroker.ErrInsufficientCash,
		},
		{name: "a buy beside a waiting one", working: []simbroker.Order{order(execution.SideBuy, "8", "9")}, order: order(execution.SideBuy, "1", "18")},
		{
			name: "a buy that began to fill holds no fee", working: []simbroker.Order{begun(order(execution.SideBuy, "10", "8"), "1")},
			order: order(execution.SideBuy, "1", "23"),
		},
		{name: "a buy in another currency", order: inEuro, want: simbroker.ErrInvalidOrder},
		{name: "neither a buy nor a sale", order: order("", "1", "1"), want: simbroker.ErrInvalidOrder},
		{name: "a sale of all the units", order: order(execution.SideSell, "20", "1")},
		{
			name: "a sale of units that another offers", working: []simbroker.Order{order(execution.SideSell, "15", "1")},
			order: order(execution.SideSell, "6", "1"), want: simbroker.ErrInsufficientUnits,
		},
		{
			name: "a sale that brings the fee needs no cash", working: []simbroker.Order{order(execution.SideBuy, "1", "95")},
			order: order(execution.SideSell, "5", "1"),
		},
		{
			name: "a sale that doesn't bring its fee", working: []simbroker.Order{order(execution.SideBuy, "1", "94")},
			order: order(execution.SideSell, "3", "1"), want: simbroker.ErrInsufficientCash,
		},
		{
			name: "a sale that the cash helps to its fee", working: []simbroker.Order{order(execution.SideBuy, "1", "94")},
			order: order(execution.SideSell, "4", "1"),
		},
		{
			name:    "a waiting sale holds what it doesn't bring",
			working: []simbroker.Order{order(execution.SideSell, "1", "1")}, order: order(execution.SideBuy, "1", "91.01"), want: simbroker.ErrInsufficientCash,
		},
		{
			name:    "a waiting sale holds no more",
			working: []simbroker.Order{order(execution.SideSell, "1", "1")}, order: order(execution.SideBuy, "1", "91"),
		},
		{
			name:    "what a waiting sale will bring can't be spent",
			working: []simbroker.Order{order(execution.SideSell, "10", "10")}, order: order(execution.SideBuy, "1", "95.01"), want: simbroker.ErrInsufficientCash,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := simbroker.Book{Cash: pln(t, "100"), Fee: pln(t, "5"), Units: map[ledger.Instrument]kernel.Quantity{ins[0]: units(t, "20")}, Working: tt.working}
			if err := b.Check(tt.order.Instrument, tt.order.Side, tt.order.Quantity, tt.order.Limit); !errors.Is(err, tt.want) {
				t.Errorf("Check = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestAnAccountNeverOwesAnything has orders with made-up small numbers come on days with
// made-up prices, a price missing now and then: whatever is taken and fills, the
// account's cash and units stay at zero or more, and so they do if every order that
// waits fills at its limit.
func TestAnAccountNeverOwesAnything(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(2)
	noErr(t, err)
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // a repeatable walk, no secret
		s := &simbroker.State{Book: simbroker.Book{Cash: pln(t, "100"), Fee: pln(t, "5"), Units: map[ledger.Instrument]kernel.Quantity{}}, Through: day(t, 1).AddDays(-1)}
		for n := 1; n <= 28; n++ {
			at, closes := time.Date(2026, time.December, n, 9, 0, 0, 0, time.UTC), map[ledger.Instrument][]simbroker.Close{}
			for _, in := range ins {
				if r.IntN(5) > 0 {
					closes[in] = []simbroker.Close{{Day: day(t, n), Price: smallPrice(t, r)}}
				}
			}
			s.Pass(at, day(t, n), closes)
			for range 3 {
				o := smallOrder(t, r, ins[r.IntN(2)])
				_, err = s.Take(o, at, day(t, n), closes[o.Instrument])
				tookOrRefused(t, err)
			}
			owesNothing(t, s)
		}
	}
}

// smallPrice returns a made-up price of 10 PLN at most.
func smallPrice(t *testing.T, r *rand.Rand) kernel.Money {
	t.Helper()
	return kernel.NewMoney(kernel.NewDecimal(1+r.Int64N(1000), -2), pln(t, "1").Currency())
}

// smallOrder returns a made-up order of 10 units at most.
func smallOrder(t *testing.T, r *rand.Rand, in ledger.Instrument) *app.PlaceOrder {
	t.Helper()
	side := execution.SideBuy
	if r.IntN(2) == 0 {
		side = execution.SideSell
	}
	return &app.PlaceOrder{Ref: "ref", Instrument: in, Side: side, Quantity: kernel.NewQuantity(kernel.NewDecimal(1+r.Int64N(100), -1)), Limit: smallPrice(t, r)}
}

// tookOrRefused checks that an order was taken, or refused for want of cash or units.
func tookOrRefused(t *testing.T, err error) {
	t.Helper()
	if err != nil && !errors.Is(err, simbroker.ErrInsufficientCash) && !errors.Is(err, simbroker.ErrInsufficientUnits) {
		t.Fatalf("Take: %v", err)
	}
}

// owesNothing checks the account as it is, and as it is once all its orders fill at
// their limits, buys first.
func owesNothing(t *testing.T, s *simbroker.State) {
	t.Helper()
	s = s.Clone()
	check := func(when string) {
		if s.Cash.Sign() < 0 {
			t.Fatalf("%s the cash is %s", when, s.Cash)
		}
		for in, held := range s.Units {
			if held.Sign() < 0 {
				t.Fatalf("%s the account holds %s of %s", when, held, in)
			}
		}
	}
	check("now")
	for _, side := range []execution.Side{execution.SideBuy, execution.SideSell} {
		for i := range s.Working {
			if o := &s.Working[i]; o.Side == side {
				s.Trade(o.Instrument, o.Side, o.Quantity, o.Limit, s.Fee)
			}
		}
	}
	check("with every order filled")
}
