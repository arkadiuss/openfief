package main

import (
	"context"
	"errors"
	"fmt"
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
		if in == r.in && !d.Before(first) && !d.After(last) {
			out = append(out, simbroker.Close{Day: d, Price: wholePLN(c.price)})
		}
	}
	return out, r.err
}

// broker returns a broker that knows nothing but what the store does.
func (r *rig) broker() *simbroker.Broker {
	return simbroker.New(r.store, r, func() time.Time { return r.clock })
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
			if e.Instrument != r.in || e.Side == "" || !e.Fill.Quantity.Equal(e.Quantity) || !e.Fill.Fee.Equal(wholePLN(1)) || e.Fill.ID == "" || !e.Fill.At.Equal(e.At) || e.BrokerID == "" {
				t.Errorf("order %s has the fill %+v; want it whole, with the fee, an ID and its time", e.Ref, e.Fill)
			}
		}
		out = append(out, s)
	}
	r.next = next
	return out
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
	for _, err := range []error{placing, listing, b.Cancel(t.Context(), practice, "dip")} {
		if !errors.Is(err, errNoPrices) || errors.Is(err, executionapp.ErrBrokerRejected) {
			t.Errorf("err = %v, want the price source's and no rejection", err)
		}
	}
	r.err = nil
	wantSaid(t, r.fills(t), said{Kind: executionapp.EventFill, Ref: "dip", Price: "48 PLN", At: december(3, 0)})
	r.wantStates(t, []execution.ClientRef{"late"})
}

func contractRefuses(t *testing.T, r *rig) {
	t.Helper()
	others, err := brokertest.Instruments(2)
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
	r.wantStates(t, []execution.ClientRef{"a", "b", "c", "d", "e", ""})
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
