package brokertest_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// start is when the synthetic broker makes its first fill.
func start() time.Time { return time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC) }

// pln returns amount in PLN.
func pln(t *testing.T, amount string) kernel.Money {
	t.Helper()
	c, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	m, err := kernel.ParseMoney(amount, c)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// units returns n units.
func units(n int64) kernel.Quantity { return kernel.NewQuantity(kernel.NewDecimal(n, 0)) }

// newBroker returns a broker with 10,000 PLN, a 2 PLN fee and two made-up
// instruments, the second priced at 50 PLN and 20 of its units held.
func newBroker(t *testing.T) (*brokertest.Broker, []ledger.Instrument) {
	t.Helper()
	ins, err := brokertest.Instruments(3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brokertest.New(&brokertest.Config{Account: "paper-1", Cash: pln(t, "10000"), Fee: pln(t, "2"), Instruments: ins[:2], Start: start()})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.SetPrice(ins[1], pln(t, "45")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ManualTrade(ins[1], execution.SideBuy, units(20), pln(t, "45")); err != nil {
		t.Fatal(err)
	}
	return b, ins
}

// TestInstrumentsAreSynthetic checks that the made-up instruments have valid
// ISINs with the synthetic marker and distinct symbols.
func TestInstrumentsAreSynthetic(t *testing.T) {
	t.Parallel()
	ins, err := brokertest.Instruments(12)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, in := range ins {
		if err := in.Validate(); err != nil || in.ISIN.String()[:6] != "XSSIMU" || seen[in.Symbol] {
			t.Errorf("instrument %s: %v", in, err)
		}
		seen[in.Symbol] = true
	}
}

// TestPlaceRejects checks every order the broker rejects, each wrapping
// ErrRejected and its reason.
func TestPlaceRejects(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		place func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error
		want  error
	}{
		{"an instrument it does not trade", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			return errOf(b.Place(ins[2], execution.SideBuy, units(1), pln(t, "10")))
		}, brokertest.ErrUnknownInstrument},
		{"a market order, with no limit price", func(_ *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			return errOf(b.Place(ins[0], execution.SideBuy, units(1), kernel.Money{}))
		}, brokertest.ErrNotLimit},
		{"no units", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			return errOf(b.Place(ins[0], execution.SideBuy, units(0), pln(t, "10")))
		}, brokertest.ErrInvalidOrder},
		{"a buy above the free cash, with its fee", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			return errOf(b.Place(ins[0], execution.SideBuy, units(100), pln(t, "91")))
		}, brokertest.ErrInsufficientCash},
		{"a buy above what working buys left free", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			if _, err := b.Place(ins[0], execution.SideBuy, units(90), pln(t, "100")); err != nil {
				t.Fatal(err)
			}
			return errOf(b.Place(ins[0], execution.SideBuy, units(1), pln(t, "100")))
		}, brokertest.ErrInsufficientCash},
		{"a sale of units not held", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			return errOf(b.Place(ins[0], execution.SideSell, units(1), pln(t, "10")))
		}, brokertest.ErrInsufficientUnits},
		{"a sale of units a working sale offers", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			if _, err := b.Place(ins[1], execution.SideSell, units(15), pln(t, "60")); err != nil {
				t.Fatal(err)
			}
			return errOf(b.Place(ins[1], execution.SideSell, units(6), pln(t, "60")))
		}, brokertest.ErrInsufficientUnits},
		{"an order the test scripted to reject", func(t *testing.T, b *brokertest.Broker, ins []ledger.Instrument) error {
			t.Helper()
			b.RejectNext()
			return errOf(b.Place(ins[0], execution.SideBuy, units(1), pln(t, "10")))
		}, brokertest.ErrScripted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, ins := newBroker(t)
			err := tt.place(t, b, ins)
			if !errors.Is(err, brokertest.ErrRejected) || !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want ErrRejected and %v", err, tt.want)
			}
		})
	}
}

// TestRejectNextRejectsOnlyOnce checks that a scripted rejection is used up
// by one order.
func TestRejectNextRejectsOnlyOnce(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	b.RejectNext()
	if _, err := b.Place(ins[0], execution.SideBuy, units(1), pln(t, "10")); !errors.Is(err, brokertest.ErrScripted) {
		t.Fatalf("first order: err = %v; want ErrScripted", err)
	}
	if _, err := b.Place(ins[0], execution.SideBuy, units(1), pln(t, "10")); err != nil {
		t.Fatalf("second order: %v", err)
	}
}

// TestBuyFillsInParts fills a buy in two parts at scripted prices and checks
// the fills, the cash, the units and the order's status.
func TestBuyFillsInParts(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	cashBefore := b.Cash()
	o, err := b.Place(ins[0], execution.SideBuy, units(10), pln(t, "100"))
	if err != nil {
		t.Fatal(err)
	}
	if got := errOf(b.Fill(o.BrokerID, units(4))); !errors.Is(got, brokertest.ErrNoPrice) {
		t.Fatalf("fill with no price: err = %v; want ErrNoPrice", got)
	}
	mustSetPrice(t, b, ins[0], "100.50")
	if got := errOf(b.Fill(o.BrokerID, units(4))); !errors.Is(got, brokertest.ErrNotMarketable) {
		t.Fatalf("fill above the limit: err = %v; want ErrNotMarketable", got)
	}
	mustSetPrice(t, b, ins[0], "99")
	first := mustFill(t, b, o.BrokerID, 4)
	mustSetPrice(t, b, ins[0], "98")
	second, err := b.FillRest(o.BrokerID)
	if err != nil {
		t.Fatal(err)
	}
	wantFills := []execution.Fill{
		{Quantity: units(4), Price: pln(t, "99"), Fee: pln(t, "2"), At: start().Add(time.Minute)},
		{Quantity: units(6), Price: pln(t, "98"), Fee: pln(t, "0"), At: start().Add(2 * time.Minute)},
	}
	checkFills(t, []execution.Fill{first, second}, wantFills)
	// 4 * 99 + 6 * 98 and one fee of 2.
	spent, err := cashBefore.Sub(b.Cash())
	if err != nil || !spent.Equal(pln(t, "986")) {
		t.Errorf("cash spent = %s, %v; want 986", spent, err)
	}
	if got := b.Units(ins[0]); !got.Equal(units(10)) {
		t.Errorf("units = %s; want 10", got)
	}
	checkFilled(t, b, o.BrokerID)
}

// checkFilled checks that order id is filled and nothing is open.
func checkFilled(t *testing.T, b *brokertest.Broker, id execution.BrokerOrderID) {
	t.Helper()
	s, err := b.Status(id)
	if err != nil || s.State != brokertest.OrderFilled || len(b.OpenOrders()) != 0 {
		t.Errorf("status = %+v, %v; open orders %d", s, err, len(b.OpenOrders()))
	}
}

// checkFills compares fills with want, field by field.
func checkFills(t *testing.T, got, want []execution.Fill) {
	t.Helper()
	for k := range got {
		g, w := &got[k], &want[k]
		if !g.Quantity.Equal(w.Quantity) || !g.Price.Equal(w.Price) || !g.Fee.Equal(w.Fee) || !g.At.Equal(w.At) {
			t.Errorf("fill %d = %+v; want %+v", k, *g, *w)
		}
	}
}

// TestSaleFills checks that a sale fills at or above its limit and books the
// proceeds less the fee.
func TestSaleFills(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	cashBefore := b.Cash()
	o, err := b.Place(ins[1], execution.SideSell, units(5), pln(t, "50"))
	if err != nil {
		t.Fatal(err)
	}
	if got := errOf(b.Fill(o.BrokerID, units(5))); !errors.Is(got, brokertest.ErrNotMarketable) {
		t.Fatalf("fill below the limit: err = %v; want ErrNotMarketable", got)
	}
	mustSetPrice(t, b, ins[1], "52")
	mustFill(t, b, o.BrokerID, 5)
	gained, err := b.Cash().Sub(cashBefore)
	if err != nil || !gained.Equal(pln(t, "258")) {
		t.Errorf("cash gained = %s, %v; want 258", gained, err)
	}
	if got := b.Units(ins[1]); !got.Equal(units(15)) {
		t.Errorf("units = %s; want 15", got)
	}
}

// TestCancel checks that cancelling a partly filled order cancels its rest,
// releases the cash it held, and refuses anything more on it.
func TestCancel(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	o, err := b.Place(ins[0], execution.SideBuy, units(90), pln(t, "100"))
	if err != nil {
		t.Fatal(err)
	}
	mustSetPrice(t, b, ins[0], "100")
	mustFill(t, b, o.BrokerID, 30)
	cancelled, err := b.Cancel(o.BrokerID)
	if err != nil || !cancelled.Equal(units(60)) {
		t.Fatalf("Cancel = %s, %v; want 60 units", cancelled, err)
	}
	if _, err := b.Place(ins[0], execution.SideBuy, units(60), pln(t, "100")); err != nil {
		t.Fatalf("the cancelled order still holds cash: %v", err)
	}
	if _, err := b.Cancel(o.BrokerID); !errors.Is(err, brokertest.ErrNotOpen) {
		t.Errorf("cancel twice: err = %v; want ErrNotOpen", err)
	}
	if _, err := b.Fill(o.BrokerID, units(1)); !errors.Is(err, brokertest.ErrNotOpen) {
		t.Errorf("fill after cancel: err = %v; want ErrNotOpen", err)
	}
	if _, err := b.Cancel("sim-404"); !errors.Is(err, brokertest.ErrNoOrder) {
		t.Errorf("cancel an unknown order: err = %v; want ErrNoOrder", err)
	}
}

// TestFillRefusesOverfill checks that a fill never takes more than the order
// has left.
func TestFillRefusesOverfill(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	o, err := b.Place(ins[0], execution.SideBuy, units(3), pln(t, "100"))
	if err != nil {
		t.Fatal(err)
	}
	mustSetPrice(t, b, ins[0], "100")
	if _, err := b.Fill(o.BrokerID, units(4)); !errors.Is(err, brokertest.ErrOverfill) {
		t.Fatalf("err = %v; want ErrOverfill", err)
	}
}

// TestManualTrade checks that a trade booked directly at the broker changes
// its cash and units with no order, as reconciliation tests need (P-27 6).
func TestManualTrade(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	cashBefore := b.Cash()
	tr, err := b.ManualTrade(ins[1], execution.SideSell, units(20), pln(t, "40"))
	if err != nil {
		t.Fatal(err)
	}
	gained, err := b.Cash().Sub(cashBefore)
	if err != nil || !gained.Equal(pln(t, "798")) {
		t.Errorf("cash gained = %s, %v; want 798", gained, err)
	}
	if len(b.Holdings()) != 0 || len(b.OpenOrders()) != 0 {
		t.Errorf("holdings %v, open orders %v; want none", b.Holdings(), b.OpenOrders())
	}
	if trades := b.ManualTrades(); len(trades) != 2 || !trades[1].At.Equal(tr.At) {
		t.Errorf("manual trades = %+v; want the setup's and this one", trades)
	}
	if _, err := b.ManualTrade(ins[2], execution.SideBuy, units(1), pln(t, "1")); !errors.Is(err, brokertest.ErrUnknownInstrument) {
		t.Errorf("unknown instrument: err = %v", err)
	}
}

// TestDrivesAnIntent runs a buy through the simulated broker and a fief's
// budget, from its reservation to its reconciled order, as the gateway would
// (P-13, P-25, P-27): every fill is booked to the fief, and the order's
// commit releases what the reservation still held.
func TestDrivesAnIntent(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	f := activeFief(t)
	i := routedIntent(t, ins[0])
	o := reserveAndPlace(t, b, f, &i)
	mustSetPrice(t, b, ins[0], "19")
	for _, n := range []int64{2, 3} {
		fill := mustFill(t, b, o.BrokerID, n)
		o = bookFill(t, f, &o, i.Instrument, &fill)
	}
	o = step(t)(o.Commit())
	settled, rest, err := f.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	o = step(t)(o.Reconcile())
	if o.State != execution.OrderReconciled || !o.Filled().Equal(units(5)) || !settled.Budget.Units(ins[0]).Equal(units(5)) {
		t.Fatalf("order %s with %s filled, fief holding %s; want reconciled with 5", o.State, o.Filled(), settled.Budget.Units(ins[0]))
	}
	if u := settled.Budget.Usage(); !u.Cost.Equal(pln(t, "95")) || !u.Shortfall.Equal(pln(t, "2")) || !rest.Equal(pln(t, "5")) {
		t.Errorf("cost %s, shortfall %s, released %s; want 95, 2 and 5", u.Cost, u.Shortfall, rest)
	}
}

// reserveAndPlace reserves routed intent i's notional and its broker's 2 PLN
// fee in fief f, places its order with broker b and returns the order the
// broker accepted.
func reserveAndPlace(t *testing.T, b *brokertest.Broker, f *fiefs.Fief, i *execution.Intent) execution.Order {
	t.Helper()
	notional, err := i.ToReserve(pln(t, "2"))
	if err != nil {
		t.Fatal(err)
	}
	*f = keep(t)(f.Reserve("res-1", notional))
	placed, err := b.Place(i.Instrument, i.Side, i.Quantity, i.Limit)
	if err != nil {
		t.Fatal(err)
	}
	o, err := i.Accept(&placed)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// bookFill books fill, of instrument in, to order o and to fief f, as the
// gateway would, and returns the order.
func bookFill(t *testing.T, f *fiefs.Fief, o *execution.Order, in ledger.Instrument, fill *execution.Fill) execution.Order {
	t.Helper()
	next, breaches, err := o.Fill(fill)
	if err != nil {
		t.Fatal(err)
	}
	booked, booking, err := f.Commit("res-1", &fiefs.Purchase{Instrument: in, Units: fill.Quantity, Cost: fill.Cost(), Fee: fill.Fee, Breaches: breaches})
	if err != nil || booking.Breached() {
		t.Fatalf("booking a fill: %v, %v", booking.Breaches, err)
	}
	*f = booked
	return next
}

// activeFief returns an active fief with a 1,000 PLN lease.
func activeFief(t *testing.T) *fiefs.Fief {
	t.Helper()
	l, err := fiefs.NewLease(pln(t, "1000"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := fiefs.Propose("fief-1", l)
	if err != nil {
		t.Fatal(err)
	}
	for _, move := range []func(*fiefs.Fief) (fiefs.Fief, error){(*fiefs.Fief).Approve, (*fiefs.Fief).Activate} {
		if f, err = move(&f); err != nil {
			t.Fatal(err)
		}
	}
	return &f
}

// keep returns a function that fails the test on a fief operation's error
// and returns its fief.
func keep(t *testing.T) func(fiefs.Fief, error) fiefs.Fief {
	t.Helper()
	return func(f fiefs.Fief, err error) fiefs.Fief {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
}

// routedIntent returns a buy of 5 units of in at 20 PLN, routed.
func routedIntent(t *testing.T, in ledger.Instrument) execution.Intent {
	t.Helper()
	i, err := execution.Submit(&execution.Request{ID: "intent-1", Fief: "fief-1", Instrument: in, Side: execution.SideBuy, Quantity: units(5), Limit: pln(t, "20")})
	if err != nil {
		t.Fatal(err)
	}
	d, err := execution.NewPolicyDecision(execution.OutcomeAllow, "policy-1")
	if err != nil {
		t.Fatal(err)
	}
	if d, err = d.WithReservation("res-1"); err != nil {
		t.Fatal(err)
	}
	for _, move := range []func(*execution.Intent) (execution.Intent, error){
		func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&d) },
		(*execution.Intent).AutoApprove,
	} {
		if i, err = move(&i); err != nil {
			t.Fatal(err)
		}
	}
	return i
}

// step returns a function that fails the test on an order method's error and
// returns its order.
func step(t *testing.T) func(execution.Order, error) execution.Order {
	t.Helper()
	return func(next execution.Order, err error) execution.Order {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
}

// mustSetPrice scripts in's price or fails the test.
func mustSetPrice(t *testing.T, b *brokertest.Broker, in ledger.Instrument, price string) {
	t.Helper()
	if err := b.SetPrice(in, pln(t, price)); err != nil {
		t.Fatal(err)
	}
}

// mustFill fills n units of order id or fails the test.
func mustFill(t *testing.T, b *brokertest.Broker, id execution.BrokerOrderID, n int64) execution.Fill {
	t.Helper()
	f, err := b.Fill(id, units(n))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// errOf returns the error of an operation's results.
func errOf[T any](_ T, err error) error { return err }
