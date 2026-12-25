package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errNoPrices is a price source that is down.
var errNoPrices = errors.New("no prices today")

// practice is the contract's account.
const practice ledger.AccountID = "practice"

func TestSimulatedBrokerInMemory(t *testing.T) {
	t.Parallel()
	contract(t, func(*testing.T) simbroker.Store { return brokertest.NewMemory() })
}

// contract tests that simbroker.Broker keeps the contract of app.Broker and its own
// over the stores that open returns, each empty. Every call is a new broker's on the
// same store, as after a restart or by another replica. The market is a made-up
// week, from a Tuesday to the Monday after.
func contract(t *testing.T, open func(t *testing.T) simbroker.Store) {
	t.Helper()
	tests := []struct {
		name string
		run  func(*testing.T, *rig)
	}{
		{name: "a weekend fills nothing", run: contractWeekend},
		{name: "a cancel comes after the days' fills", run: contractCancel},
		{name: "a cancel of nothing is no error", run: contractCancelNothing},
		{name: "no prices, no change", run: contractNoPrices},
		{name: "a cancel needs no prices", run: contractCancelWithoutPrices},
		{name: "a price that comes late in the day", run: contractLatePrice},
		{name: "fills of one day", run: contractOneDay},
		{name: "a price of the last week", run: contractLastWeek},
		{name: "a sale that doesn't bring its fee", run: contractSmallSales},
		{name: "the longest numbers", run: contractLongNumbers},
		{name: "a refused order never was", run: contractRefuses},
		{name: "a reference taken twice", run: contractRepeatedReference},
		{name: "events after a cursor", run: contractCursor},
		{name: "an order placed at the broker directly", run: contractDirect},
		{name: "replicas pass a day once", run: contractReplicas},
		{name: "a clock that is behind", run: contractLateClock},
		{name: "opening an account", run: contractOpening},
		{name: "what it remembers", run: contractRemembers},
	}
	for _, step := range []time.Duration{time.Hour, 24 * time.Hour, 6 * 24 * time.Hour} {
		t.Run("the days' prices, asked every "+step.String(), func(t *testing.T) {
			t.Parallel()
			contractDays(t, newRig(t, open(t)), step)
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.run(t, newRig(t, open(t)))
		})
	}
}

// rig is an account with 10,000 PLN and a fee of 1 PLN, opened on the Tuesday at
// nine, and the clock and the prices the contract moves.
type rig struct {
	store simbroker.Store
	in    ledger.Instrument
	clock time.Time
	err   error  // the price source's
	late  int    // the day whose price isn't there yet
	next  string // the latest cursor
}

func newRig(t *testing.T, store simbroker.Store) *rig {
	t.Helper()
	ins, err := brokertest.Instruments(1)
	noErr(t, "the contract", err)
	r := &rig{store: store, in: ins[0], clock: december(1, 9)}
	noErr(t, "the contract", r.broker().Open(t.Context(), practice, wholePLN(10000), wholePLN(1)))
	return r
}

// Closes are the week's prices of the one instrument (simbroker.Closes).
func (r *rig) Closes(_ context.Context, in ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	var out []simbroker.Close
	for _, c := range []struct {
		day   int
		price int64
	}{{1, 50}, {2, 52}, {3, 48}, {4, 47}, {7, 55}} {
		d, err := kernel.NewDate(2026, time.December, c.day)
		if err != nil {
			return nil, fmt.Errorf("the week's days: %w", err)
		}
		if in == r.in && !d.Before(first) && !d.After(last) && c.day != r.late {
			out = append(out, simbroker.Close{Day: d, Price: wholePLN(c.price)})
		}
	}
	return out, r.err
}

// broker returns a broker that knows nothing but what the store does.
func (r *rig) broker() *simbroker.Broker {
	return simbroker.NewPlayed(r.store, r, func() time.Time { return r.clock })
}

// place places an order of 10 units, which the broker takes.
func (r *rig) place(t *testing.T, ref execution.ClientRef, side execution.Side, limit int64) execution.BrokerOrderID {
	t.Helper()
	id, err := r.broker().Place(t.Context(), r.order(ref, side, limit))
	noErr(t, "the contract", err)
	return id
}

// order returns an order of 10 units.
func (r *rig) order(ref execution.ClientRef, side execution.Side, limit int64) *executionapp.PlaceOrder {
	return &executionapp.PlaceOrder{Ref: ref, Account: practice, Instrument: r.in, Side: side, Quantity: tens(1), Limit: wholePLN(limit)}
}

// said is an event as the contract compares it.
type said struct {
	Kind  executionapp.BrokerEventKind
	Ref   execution.ClientRef
	Price string
	At    time.Time
}

// events returns the events after the cursor, and keeps the next cursor.
func (r *rig) events(t *testing.T, after string) []said {
	t.Helper()
	all, next, err := r.broker().Events(t.Context(), practice, after)
	noErr(t, "the contract", err)
	out := make([]said, 0, len(all))
	for i := range all {
		e := &all[i]
		s := said{Kind: e.Kind, Ref: e.Ref, At: e.At}
		if e.Kind == executionapp.EventFill {
			s.Price = e.Fill.Price.String()
			r.wantWholeFill(t, e)
		}
		if e.Kind == executionapp.EventCancelled {
			wantWholeCancel(t, e)
		}
		out = append(out, s)
	}
	r.next = next
	return out
}

// wantWholeFill checks what a fill says beside its price.
func (r *rig) wantWholeFill(t *testing.T, e *executionapp.BrokerEvent) {
	t.Helper()
	if e.Instrument != r.in || e.Side == "" || !e.Fill.Quantity.Equal(e.Quantity) || !e.Fill.Fee.Equal(wholePLN(1)) || e.Fill.ID == "" || !e.Fill.At.Equal(e.At) || e.BrokerID == "" {
		t.Errorf("order %s has the fill %+v; want it whole, with the fee, an ID and its time", e.Ref, e.Fill)
	}
}

// wantWholeCancel checks a cancel of an order with a limit of 40 PLN: without the name of
// its confirmation and what had filled, the gateway can't read it.
func wantWholeCancel(t *testing.T, e *executionapp.BrokerEvent) {
	t.Helper()
	if e.Reference == "" || !e.Filled.IsZero() || e.BrokerID == "" || !e.Limit.Equal(wholePLN(40)) {
		t.Errorf("order %s has the cancel %+v; want its confirmation's name, nothing filled and the order's own terms", e.Ref, e)
	}
}

// fills returns the events that are fills.
func (r *rig) fills(t *testing.T) []said {
	t.Helper()
	all := r.events(t, "")
	out := []said{}
	for _, s := range all {
		if s.Kind == executionapp.EventFill {
			out = append(out, s)
		}
	}
	return out
}

// wantLeft checks the account's cash, its units and its open orders.
func (r *rig) wantLeft(t *testing.T, cash, held int64, open ...execution.ClientRef) {
	t.Helper()
	b := r.broker()
	money, err := b.Cash(t.Context(), practice)
	noErr(t, "the contract", err)
	if got := money[wholePLN(1).Currency()]; !got.Equal(wholePLN(cash)) || len(money) != 1 {
		t.Errorf("cash = %v, want %d PLN", money, cash)
	}
	units, err := b.Holdings(t.Context(), practice)
	noErr(t, "the contract", err)
	if got := units[r.in]; !got.Equal(tens(held)) || (held == 0 && len(units) != 0) {
		t.Errorf("holdings = %v, want %d0 units", units, held)
	}
	orders, err := b.OpenOrders(t.Context(), practice)
	noErr(t, "the contract", err)
	refs := make([]execution.ClientRef, 0, len(orders))
	for i := range orders {
		refs = append(refs, orders[i].Ref)
	}
	if diff := cmp.Diff(open, refs, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("open orders (-want +got):\n%s", diff)
	}
}

// wantStates checks what became of the orders under the references.
func (r *rig) wantStates(t *testing.T, refs []execution.ClientRef, want ...execution.ReportedState) {
	t.Helper()
	orders, err := r.broker().Orders(t.Context(), practice, refs)
	noErr(t, "the contract", err)
	got := make([]execution.ReportedState, 0, len(orders))
	for i := range orders {
		o := &orders[i]
		got = append(got, o.State)
		if o.Account != practice || o.Instrument != r.in || !o.Quantity.Equal(tens(1)) || o.Filled.Equal(o.Quantity) != (o.State == execution.ReportedFilled) {
			t.Errorf("order %s is reported as %+v", o.Ref, o)
		}
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("the orders' states (-want +got):\n%s", diff)
	}
}

// wantSaid compares what the broker said.
func wantSaid(t *testing.T, got []said, want ...said) {
	t.Helper()
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("what the broker said (-want +got):\n%s", diff)
	}
}

// contractDays places a buy that fills at once, a buy and a sale that wait, and one
// that never fills, and looks at the market every step.
func contractDays(t *testing.T, r *rig, step time.Duration) {
	t.Helper()
	r.place(t, "now", execution.SideBuy, 51)
	r.place(t, "peak", execution.SideSell, 53)
	r.place(t, "dip", execution.SideBuy, 49)
	r.place(t, "never", execution.SideBuy, 40)
	for r.clock.Before(december(7, 9)) {
		r.clock = r.clock.Add(step)
		r.fills(t)
	}
	wantSaid(t, r.fills(t),
		said{Kind: executionapp.EventFill, Ref: "now", Price: "50 PLN", At: december(1, 9)},
		said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)},
		said{Kind: executionapp.EventFill, Ref: "peak", Price: "55 PLN", At: december(7, 0)})
	r.wantLeft(t, 9567, 1, "never")
	r.wantStates(t, []execution.ClientRef{"never", "now"}, execution.ReportedFilled, execution.ReportedOpen)
}

func contractWeekend(t *testing.T, r *rig) {
	t.Helper()
	r.clock = december(5, 12) // a Saturday: Friday's price is past
	r.place(t, "weekend", execution.SideBuy, 56)
	wantSaid(t, r.fills(t))
	r.clock = december(7, 15)
	wantSaid(t, r.fills(t), said{Kind: executionapp.EventFill, Ref: "weekend", Price: "55 PLN", At: december(7, 0)})
}

func contractCancel(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "dip", execution.SideBuy, 49)
	r.place(t, "low", execution.SideBuy, 40)
	r.clock = december(3, 9)
	for range 2 { // The second finds them done.
		noErr(t, "the contract", r.broker().Cancel(t.Context(), practice, "dip"))
		noErr(t, "the contract", r.broker().Cancel(t.Context(), practice, "low"))
	}
	r.clock = december(7, 9)
	r.wantStates(t, []execution.ClientRef{"dip", "low"}, execution.ReportedFilled, execution.ReportedCancelled)
	got := r.events(t, "")
	wantSaid(t, got,
		said{Kind: executionapp.EventAccepted, Ref: "dip", At: december(1, 9)}, said{Kind: executionapp.EventAccepted, Ref: "low", At: december(1, 9)},
		said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)}, said{Kind: executionapp.EventCancelled, Ref: "low", At: december(3, 9)})
	r.wantLeft(t, 9519, 1)
}

func contractCancelNothing(t *testing.T, r *rig) {
	t.Helper()
	noErr(t, "the contract", r.broker().Cancel(t.Context(), practice, "unknown"))
	got := r.events(t, "")
	wantSaid(t, got)
}

// contractNoPrices checks that a call fails while the prices can't be read, that
// nothing changes meanwhile, and that the days are made up for after.
func contractNoPrices(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "dip", execution.SideBuy, 49)
	r.clock, r.err = december(4, 9), errNoPrices
	b := r.broker()
	_, placing := b.Place(t.Context(), r.order("late", execution.SideBuy, 60))
	_, listing := b.OpenOrders(t.Context(), practice)
	for _, err := range []error{placing, listing} {
		if !errors.Is(err, errNoPrices) || errors.Is(err, executionapp.ErrBrokerRejected) {
			t.Errorf("err = %v, want the price source's and no rejection", err)
		}
	}
	r.err = nil
	wantSaid(t, r.fills(t), said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)})
	r.wantStates(t, []execution.ClientRef{"late"})
}

// contractCancelWithoutPrices cancels an order while the prices can't be read, as a
// kill does: the days that were missed are made up for after, for the other order.
func contractCancelWithoutPrices(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "dip", execution.SideBuy, 49)
	r.place(t, "low", execution.SideBuy, 40)
	r.clock, r.err = december(4, 9), errNoPrices
	noErr(t, "the contract", r.broker().Cancel(t.Context(), practice, "low"))
	r.err = nil
	r.clock = december(4, 8) // behind the time of the cancel
	got := r.events(t, "")
	wantSaid(t, got,
		said{Kind: executionapp.EventAccepted, Ref: "dip", At: december(1, 9)}, said{Kind: executionapp.EventAccepted, Ref: "low", At: december(1, 9)},
		said{Kind: executionapp.EventCancelled, Ref: "low", At: december(4, 9)}, said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)})
	r.place(t, "last", execution.SideBuy, 48)
	if last := r.events(t, r.next); len(last) != 2 || !last[0].At.Equal(december(4, 9)) {
		t.Errorf("after the cancel the broker said %+v, want the order taken at no earlier time than the cancel's", last)
	}
}

// contractLatePrice asks the broker before and after a day's price comes, about an
// order that waited for that day and one placed on it. A price of a day that is over
// comes too late.
func contractLatePrice(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "before", execution.SideBuy, 49)
	r.clock, r.late = december(3, 9), 3
	wantSaid(t, r.fills(t))
	r.place(t, "that day", execution.SideBuy, 48)
	r.clock = december(3, 12)
	wantSaid(t, r.fills(t))
	r.clock, r.late = december(3, 15), 0
	want := []said{
		{Kind: executionapp.EventFill, Ref: "before", Price: "48 PLN", At: december(3, 0)},
		{Kind: executionapp.EventFill, Ref: "that day", Price: "48 PLN", At: december(3, 9)},
	}
	wantSaid(t, r.fills(t), want...)
	r.clock = december(4, 9)
	wantSaid(t, r.fills(t), want...)
}

// contractOneDay has one day reach three orders, the last placed with the best limit.
func contractOneDay(t *testing.T, r *rig) {
	t.Helper()
	r.clock = december(2, 9) // at 52
	refs := []execution.ClientRef{"z", "m", "a"}
	want := make([]said, 0, len(refs))
	for i, ref := range refs {
		r.place(t, ref, execution.SideBuy, 48+int64(i))
		want = append(want, said{Kind: executionapp.EventFill, Ref: ref, Price: "48 PLN", At: december(3, 0)})
	}
	r.clock = december(3, 9)
	wantSaid(t, r.fills(t), want...)
}

// contractLastWeek trades the instrument a week after its last price, and not a day
// later.
func contractLastWeek(t *testing.T, r *rig) {
	t.Helper()
	r.clock = december(14, 9)
	r.place(t, "a week", execution.SideBuy, 60)
	r.clock = december(15, 9)
	if _, err := r.broker().Place(t.Context(), r.order("a day more", execution.SideBuy, 60)); !errors.Is(err, brokertest.ErrUnknownInstrument) {
		t.Errorf("8 days after the last price: %v, want ErrUnknownInstrument", err)
	}
}

// contractSmallSales sells single units at 1 PLN with a fee of 5 until the fees took
// all but what a waiting buy holds: the account never owes anything.
func contractSmallSales(t *testing.T, r *rig) {
	t.Helper()
	const small ledger.AccountID = "small"
	b := r.broker()
	noErr(t, "the contract", b.Open(t.Context(), small, wholePLN(600), wholePLN(5)))
	place := func(ref string, side execution.Side, qty kernel.Quantity, limit int64) error {
		_, err := b.Place(t.Context(), &executionapp.PlaceOrder{
			Ref: execution.ClientRef(ref), Account: small, Instrument: r.in, Side: side, Quantity: qty, Limit: wholePLN(limit),
		})
		return err //nolint:wrapcheck // the test looks at the error itself
	}
	noErr(t, "the contract", place("held", execution.SideBuy, tens(1), 50)) // 95 PLN are left.
	unit := kernel.NewQuantity(kernel.NewDecimal(1, -2))                    // It brings 0.50 PLN, and is sure of 0.01.
	noErr(t, "the contract", place("waits", execution.SideBuy, quantity(1), 48))
	took := 0
	for i := range 20 {
		if err := place(fmt.Sprintf("sale-%d", i), execution.SideSell, unit, 1); err == nil {
			took++
		} else if !errors.Is(err, brokertest.ErrInsufficientCash) {
			t.Fatalf("sale %d: %v", i, err)
		}
	}
	if took != 9 { // 42 PLN are free, a sale takes 4.50 of them and has to be sure of 4.99.
		t.Errorf("%d sales were taken, want 9", took)
	}
	r.clock = december(3, 9)
	cash, err := r.broker().Cash(t.Context(), small)
	noErr(t, "the contract", err)
	if got := cash[wholePLN(1).Currency()].String(); got != "1.5 PLN" {
		t.Errorf("cash = %s, want 1.5 PLN", got)
	}
}

// contractLongNumbers trades with the longest numbers the broker takes: what the
// account comes to is one the gateway reads.
func contractLongNumbers(t *testing.T, r *rig) {
	t.Helper()
	const long ledger.AccountID = "long"
	number := func(s string) kernel.Decimal {
		d, err := kernel.ParseDecimal(s)
		noErr(t, "the contract", err)
		return d
	}
	pln := func(s string) kernel.Money { return kernel.NewMoney(number(s), wholePLN(1).Currency()) }
	b := r.broker()
	most, least := strings.Repeat("9", 32), "0."+strings.Repeat("0", 29)+"1"
	for _, terms := range [][2]string{{most + "9", "0"}, {"1", least + "1"}} {
		if err := b.Open(t.Context(), "longer", pln(terms[0]), pln(terms[1])); !errors.Is(err, simbroker.ErrBadTerms) {
			t.Errorf("opened with %s and a fee of %s: %v, want ErrBadTerms", terms[0], terms[1], err)
		}
	}
	noErr(t, "the contract", b.Open(t.Context(), long, pln(most), pln(least)))
	place := func(qty, limit string) error {
		_, err := b.Place(t.Context(), &executionapp.PlaceOrder{
			Ref: "long", Account: long, Instrument: r.in, Side: execution.SideBuy, Quantity: kernel.NewQuantity(number(qty)), Limit: pln(limit),
		})
		return err //nolint:wrapcheck // the test looks at the error itself
	}
	noErr(t, "the contract", place("1"+least[1:], "50"+least[1:31]))
	tooLong := strings.Repeat("0", 126) + "1"
	for _, o := range [][2]string{{"1" + least[1:] + "1", "50"}, {"1", "50" + least[1:]}, {"1", "50." + tooLong}} {
		if err := place(o[0], o[1]); !errors.Is(err, brokertest.ErrInvalidOrder) {
			t.Errorf("placed %s at %s: %v, want ErrInvalidOrder", o[0], o[1], err)
		}
	}
	cash, err := r.broker().Cash(t.Context(), long)
	noErr(t, "the contract", err)
	if got := cash[wholePLN(1).Currency()].Amount().String(); len(got) > kernel.MaxDecimalBytes/2 {
		t.Errorf("the cash %s is longer than the gateway reads", got)
	}
	events, _, err := r.broker().Events(t.Context(), long, "")
	noErr(t, "the contract", err)
	if len(events) != 4 { // The last order's numbers are longer than the gateway reads.
		t.Errorf("%d events, want the order, its fill and two refusals", len(events))
	}
}

func contractRefuses(t *testing.T, r *rig) {
	t.Helper()
	others, err := brokertest.Instruments(2)
	noErr(t, "the contract", err)
	euro, err := kernel.ParseCurrency("EUR")
	noErr(t, "the contract", err)
	tests := []struct {
		name string
		ref  execution.ClientRef
		mind func(*executionapp.PlaceOrder)
		want error
	}{
		{name: "a buy over the cash", ref: "a", mind: func(o *executionapp.PlaceOrder) { o.Limit = wholePLN(1000) }, want: brokertest.ErrInsufficientCash},
		{name: "a sale of units not held", ref: "b", mind: func(o *executionapp.PlaceOrder) { o.Side = execution.SideSell }, want: brokertest.ErrInsufficientUnits},
		{name: "an instrument without a price", ref: "c", mind: func(o *executionapp.PlaceOrder) { o.Instrument = others[1] }, want: brokertest.ErrUnknownInstrument},
		{name: "a market order", ref: "d", mind: func(o *executionapp.PlaceOrder) { o.Limit = kernel.Money{} }, want: brokertest.ErrNotLimit},
		{name: "in another currency", ref: "f", mind: func(o *executionapp.PlaceOrder) {
			o.Limit = kernel.NewMoney(o.Limit.Amount(), euro)
		}, want: brokertest.ErrInvalidOrder},
		{name: "neither a buy nor a sale", ref: "g", mind: func(o *executionapp.PlaceOrder) { o.Side = "" }, want: brokertest.ErrInvalidOrder},
		{name: "no units", ref: "e", mind: func(o *executionapp.PlaceOrder) { o.Quantity = tens(0) }, want: brokertest.ErrInvalidOrder},
		{name: "no reference", mind: func(*executionapp.PlaceOrder) {}, want: simbroker.ErrNoReference},
	}
	var rejected []said
	for _, tt := range tests {
		o := r.order(tt.ref, execution.SideBuy, 50)
		tt.mind(o)
		if _, err := r.broker().Place(t.Context(), o); !errors.Is(err, executionapp.ErrBrokerRejected) || !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want a rejection for %v", tt.name, err, tt.want)
		}
		if tt.ref != "" {
			rejected = append(rejected, said{Kind: executionapp.EventRejected, Ref: tt.ref, At: december(1, 9)})
		}
	}
	got := r.events(t, "")
	wantSaid(t, got, rejected...)
	r.wantStates(t, []execution.ClientRef{"a", "b", "c", "d", "e", "f", "g", ""})
	r.wantLeft(t, 10000, 0)
}

func contractRepeatedReference(t *testing.T, r *rig) {
	t.Helper()
	if a, b := r.place(t, "ref", execution.SideBuy, 40), r.place(t, "ref", execution.SideBuy, 51); a == b {
		t.Errorf("two orders have the ID %s", a)
	}
	r.wantStates(t, []execution.ClientRef{"ref"}, execution.ReportedOpen, execution.ReportedFilled)
}

func contractCursor(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "now", execution.SideBuy, 51)
	all := r.events(t, "")
	first := r.next
	wantSaid(t, all, said{Kind: executionapp.EventAccepted, Ref: "now", At: december(1, 9)}, said{Kind: executionapp.EventFill, Ref: "now", Price: "50 PLN", At: december(1, 9)})
	none := r.events(t, first)
	wantSaid(t, none)
	if r.next != first {
		t.Errorf("the cursor went from %q to %q with no event", first, r.next)
	}
	r.place(t, "low", execution.SideBuy, 40)
	later := r.events(t, first)
	wantSaid(t, later, said{Kind: executionapp.EventAccepted, Ref: "low", At: december(1, 9)})
	for _, cursor := range []string{"7", "other:1", first + "9", "nonsense"} {
		if got := r.events(t, cursor); len(got) != 3 || r.next == cursor {
			t.Errorf("%d events after the foreign cursor %q, want all 3", len(got), cursor)
		}
	}
}

func contractDirect(t *testing.T, r *rig) {
	t.Helper()
	for _, limit := range []int64{51, 40} {
		_, err := r.broker().Direct(t.Context(), practice, r.in, execution.SideBuy, tens(1), wholePLN(limit))
		noErr(t, "the contract", err)
	}
	if _, err := r.broker().Direct(t.Context(), practice, r.in, execution.SideSell, tens(2), wholePLN(1)); !errors.Is(err, brokertest.ErrInsufficientUnits) {
		t.Errorf("a sale of units not held: %v", err)
	}
	noErr(t, "the contract", r.broker().Cancel(t.Context(), practice, ""))
	got := r.events(t, "")
	wantSaid(t, got, said{Kind: executionapp.EventFill, Price: "50 PLN", At: december(1, 9)})
	r.wantLeft(t, 9499, 1, "")
	r.wantStates(t, []execution.ClientRef{""})
}

// contractReplicas has several replicas ask at once on the day an order fills, and
// place orders that the cash covers one of.
func contractReplicas(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "dip", execution.SideBuy, 49)
	r.clock = december(3, 9)
	const replicas = 8
	var all sync.WaitGroup
	errs := make([]error, replicas)
	for i := range replicas {
		all.Go(func() {
			o := r.order(execution.ClientRef(fmt.Sprintf("all-%d", i)), execution.SideBuy, 40)
			o.Quantity = tens(20)
			_, errs[i] = r.broker().Place(t.Context(), o)
		})
	}
	all.Wait()
	took := 0
	for _, err := range errs {
		if err == nil {
			took++
		} else if !errors.Is(err, brokertest.ErrInsufficientCash) {
			t.Errorf("placing at once: %v", err)
		}
	}
	if took != 1 {
		t.Errorf("%d orders were taken with cash for one", took)
	}
	wantSaid(t, r.fills(t), said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)})
	if got := r.events(t, ""); len(got) != 2+replicas {
		t.Errorf("%d events, want %d", len(got), 2+replicas)
	}
}

func contractLateClock(t *testing.T, r *rig) {
	t.Helper()
	r.clock = december(4, 9)
	r.wantLeft(t, 10000, 0)
	r.clock = december(3, 9) // another replica's, a day behind
	r.place(t, "low", execution.SideBuy, 47)
	wantSaid(t, r.fills(t), said{Kind: executionapp.EventFill, Ref: "low", Price: "47 PLN", At: december(4, 9)})
}

func contractOpening(t *testing.T, r *rig) {
	t.Helper()
	r.place(t, "now", execution.SideBuy, 51)
	b := r.broker()
	noErr(t, "the contract", b.Open(t.Context(), practice, wholePLN(10000), wholePLN(1)))
	r.wantLeft(t, 9499, 1)
	if err := b.Open(t.Context(), practice, wholePLN(10000), wholePLN(2)); !errors.Is(err, simbroker.ErrOtherTerms) {
		t.Errorf("opened again with another fee: %v", err)
	}
	if err := b.Open(t.Context(), "other", wholePLN(-1), wholePLN(1)); !errors.Is(err, simbroker.ErrBadTerms) {
		t.Errorf("opened with a debt: %v", err)
	}
	if _, err := b.Cash(t.Context(), "other"); !errors.Is(err, simbroker.ErrNoAccount) {
		t.Errorf("the cash of an account that isn't open: %v", err)
	}
	noErr(t, "the contract", b.Open(t.Context(), "other", wholePLN(5), wholePLN(0)))
	r.wantLeft(t, 9499, 1)
}

func contractRemembers(t *testing.T, r *rig) {
	t.Helper()
	r.clock = december(7, 9)
	for since, want := range map[time.Time]bool{december(1, 9): true, december(4, 0): true, december(1, 8): false} {
		if got, err := r.broker().Remembers(t.Context(), practice, since); err != nil || got != want {
			t.Errorf("Remembers since %s = %v, %v; want %v", since, got, err, want)
		}
	}
}

// december returns an hour of a day of December 2026.
func december(day, hour int) time.Time {
	return time.Date(2026, time.December, day, hour, 0, 0, 0, time.UTC)
}

// zloty returns whole PLN.
func wholePLN(n int64) kernel.Money {
	in, err := kernel.ParseCurrency("PLN")
	if err != nil {
		panic(err)
	}
	return kernel.NewMoney(kernel.NewDecimal(n, 0), in)
}

// tens returns n times 10 units.
func tens(n int64) kernel.Quantity { return kernel.NewQuantity(kernel.NewDecimal(n, 1)) }
