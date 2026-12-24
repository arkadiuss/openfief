package brokertest_test

import (
	"errors"
	"strings"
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
		if g.ID == "" || !g.Quantity.Equal(w.Quantity) || !g.Price.Equal(w.Price) || !g.Fee.Equal(w.Fee) || !g.At.Equal(w.At) {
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
	ack, err := b.Cancel(o.BrokerID)
	if err != nil || !ack.Cancelled.Equal(units(60)) || !ack.Filled.Equal(units(30)) || ack.Order != o.BrokerID {
		t.Fatalf("Cancel = %+v, %v; want 30 units filled and 60 cancelled", ack, err)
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
// its cash and units with no order, as reconciliation tests need (D-233 6).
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

// TestMoveCash has cash come and leave without a trade.
func TestMoveCash(t *testing.T) {
	t.Parallel()
	b, _ := newBroker(t)
	before := b.Cash()
	for _, amount := range []string{"500", "-200.5"} {
		if err := b.MoveCash(pln(t, amount)); err != nil {
			t.Fatal(err)
		}
	}
	if moved, err := b.Cash().Sub(before); err != nil || !moved.Equal(pln(t, "299.5")) {
		t.Errorf("cash moved by %s, %v; want 299.5", moved, err)
	}
	if err := b.MoveCash(kernel.Money{}); !errors.Is(err, brokertest.ErrInvalidOrder) {
		t.Errorf("moving another currency: %v, want ErrInvalidOrder", err)
	}
}

// TestDrivesAnIntent runs a buy through the simulated broker and a fief's
// budget, from its reservation to its reconciled order, as the gateway would
// (D-241, D-249, D-233): every fill is booked to the fief, and the order's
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
	settled, released, err := f.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	o = step(t)(o.Reconcile())
	if o.State != execution.OrderReconciled || !o.Filled().Equal(units(5)) || !settled.Budget.Units(ins[0]).Equal(units(5)) {
		t.Fatalf("order %s with %s filled, fief holding %s; want reconciled with 5", o.State, o.Filled(), settled.Budget.Units(ins[0]))
	}
	if u := settled.Budget.Usage(); !u.Cost.Equal(pln(t, "95")) || !u.Shortfall.Equal(pln(t, "2")) || !released.Notional.Equal(pln(t, "5")) {
		t.Errorf("cost %s, shortfall %s, released %s; want 95, 2 and 5", u.Cost, u.Shortfall, released.Notional)
	}
}

// TestCancelAckOvertakesAReport runs a revoked fief's buy through a cancel
// whose confirmation overtakes an execution report (D-239, D-249): the
// confirmation carries the cumulative filled quantity, only what it confirms
// unfilled is released, the hand-over waits, the late report is booked
// against what stays reserved with no breach, the same report delivered again
// changes nothing, and then the fief hands its holdings over.
func TestCancelAckOvertakesAReport(t *testing.T) {
	t.Parallel()
	b, ins := newBroker(t)
	f := activeFief(t)
	i := routedIntent(t, ins[0])
	o := cancelledBeforeAReport(t, b, f, &i)
	if _, _, err := f.HandOver(start(), []fiefs.BrokerOrder{&o}); !errors.Is(err, fiefs.ErrNotSettled) {
		t.Fatalf("handing over before the late report: err = %v; want ErrNotSettled", err)
	}
	reports := b.Deliver()
	if len(reports) != 1 || reports[0].Order != o.BrokerID || len(b.Deliver()) != 0 {
		t.Fatalf("reports = %+v; want the one held back, once", reports)
	}
	late := reports[0].Fill
	o = bookFill(t, f, &o, i.Instrument, &late)
	checkRepeated(t, f, &o, i.Instrument, &late)
	o = step(t)(o.Commit())
	settled, _, err := f.Release("res-1")
	if err != nil {
		t.Fatal(err)
	}
	handed, held, err := settled.HandOver(start(), []fiefs.BrokerOrder{&o})
	if err != nil || !held.Units[ins[0]].Equal(units(3)) || !handed.HandedOverAt.Equal(start()) {
		t.Fatalf("HandOver = %v, %v; want 3 units handed over", held.Units, err)
	}
}

// cancelledBeforeAReport places i's buy of 5 units for fief f with broker b,
// books a fill of 2, has the broker fill 1 more and hold its report back,
// revokes f, and has the cancel's confirmation of 3 filled overtake that
// report: it returns the cancelled order, whose unfilled 2 units f released.
func cancelledBeforeAReport(t *testing.T, b *brokertest.Broker, f *fiefs.Fief, i *execution.Intent) execution.Order {
	t.Helper()
	o := reserveAndPlace(t, b, f, i)
	mustSetPrice(t, b, i.Instrument, "20")
	first := mustFill(t, b, o.BrokerID, 2)
	o = bookFill(t, f, &o, i.Instrument, &first)
	if err := b.FillLate(o.BrokerID, units(1)); err != nil {
		t.Fatal(err)
	}
	*f = keep(t)(f.Revoke(owner(t)))
	ack, err := b.Cancel(o.BrokerID)
	if err != nil || !ack.Filled.Equal(units(3)) || !ack.Cancelled.Equal(units(2)) {
		t.Fatalf("Cancel = %+v, %v; want 3 filled and 2 cancelled", ack, err)
	}
	o, breaches, err := o.Kill(&execution.Confirmation{Filled: ack.Filled, Reference: "cancel-1", Received: 1})
	if err != nil || len(breaches) > 0 {
		t.Fatalf("Kill = %v, %v", breaches, err)
	}
	unfilled := o.Unfilled()
	next, released, err := f.ReleaseUnfilled("res-1", &unfilled)
	if err != nil || !released.Notional.Equal(pln(t, "40")) || !released.Exit.Equal(pln(t, "0.8")) {
		t.Fatalf("ReleaseUnfilled = %s and %s of exit-fee reserve, %v; want 40 and 0.8", released.Notional, released.Exit, err)
	}
	*f = next
	return o
}

// owner returns the owner acting in a synthetic session.
func owner(t *testing.T) fiefs.OwnerActor {
	t.Helper()
	o, err := fiefs.NewOwnerActor("0011223344aabbcc")
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// checkRepeated checks that fill, already booked to order o and fief f,
// changes neither when it is reported again.
func checkRepeated(t *testing.T, f *fiefs.Fief, o *execution.Order, in ledger.Instrument, fill *execution.Fill) {
	t.Helper()
	again, booking, err := o.Fill(fill)
	if err != nil || !booking.Repeated || len(again.Fills) != len(o.Fills) {
		t.Errorf("the report again to the order: %+v, %v", booking, err)
	}
	if _, fb, err := f.Commit("res-1", purchaseOf(in, fill, nil), fees(t)); err != nil || !fb.Repeated {
		t.Errorf("the report again to the fief: %+v, %v", fb, err)
	}
}

// purchaseOf is the fief's purchase of fill, of instrument in, with the
// breaches the order raised.
func purchaseOf(in ledger.Instrument, fill *execution.Fill, breaches []fiefs.Breach) *fiefs.Purchase {
	return &fiefs.Purchase{ID: fill.ID, Instrument: in, Units: fill.Quantity, Price: fill.Price, Cost: fill.Cost(), Fee: fill.Fee, Breaches: breaches}
}

// fees is the broker's fee schedule: its flat 2 PLN for any execution.
func fees(t *testing.T) brokertest.FlatFee {
	t.Helper()
	return brokertest.FlatFee{Amount: pln(t, "2")}
}

// reserveAndPlace reserves routed intent i's notional, its broker's 2 PLN fee
// and the 2 PLN exit-fee reserve of its units in fief f, places its order with
// broker b and returns the order the broker accepted.
func reserveAndPlace(t *testing.T, b *brokertest.Broker, f *fiefs.Fief, i *execution.Intent) execution.Order {
	t.Helper()
	r, err := i.ToReserve(pln(t, "2"))
	if err != nil {
		t.Fatal(err)
	}
	*f = keep(t)(f.Reserve("res-1", &r, fees(t)))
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
	next, fb, err := o.Fill(fill)
	if err != nil || fb.Repeated {
		t.Fatalf("booking a fill to its order: %+v, %v", fb, err)
	}
	booked, booking, err := f.Commit("res-1", purchaseOf(in, fill, fb.Breaches), fees(t))
	if err != nil || booking.Breached() {
		t.Fatalf("booking a fill: %v, %v", booking.Breaches, err)
	}
	*f = booked
	return next
}

// activeFief returns an active fief with a 1,000 PLN lease, in autotrade
// mode.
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
	approve := func(f *fiefs.Fief) (fiefs.Fief, error) {
		return f.Approve(&fiefs.Terms{Approval: "passkey-0", Thesis: fiefs.ThesisVersion{Number: 1, SHA256: strings.Repeat("0a", 32)}, Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeAutotrade, DrawdownLimit: kernel.NewDecimal(50, 0)})
	}
	for _, move := range []func(*fiefs.Fief) (fiefs.Fief, error){approve, (*fiefs.Fief).Activate} {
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
	f := activeFief(t)
	i, err := execution.Submit(&execution.Request{ID: "intent-1", Fief: "fief-1", Instrument: in, Side: execution.SideBuy, Quantity: units(5), Limit: pln(t, "20")}, f)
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
		func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&d, f) },
		func(i *execution.Intent) (execution.Intent, error) { return i.AutoApprove(f) },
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

// TestFlatFee checks the synthetic fee schedule: its amount for any units at
// any price in its currency, and a price in another currency refused.
func TestFlatFee(t *testing.T) {
	t.Parallel()
	got, err := fees(t).Fee(units(1000), pln(t, "123.45"))
	if err != nil || !got.Equal(pln(t, "2")) {
		t.Errorf("Fee = %s, %v; want 2 PLN", got, err)
	}
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fees(t).Fee(units(1), kernel.NewMoney(kernel.NewDecimal(1, 0), usd)); err == nil {
		t.Error("a price in another currency: no error")
	}
}
