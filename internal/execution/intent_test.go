package execution_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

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

// instrument is the synthetic instrument the intents trade.
func instrument(t *testing.T) ledger.Instrument {
	t.Helper()
	isin, err := ledger.ParseISIN("PLTEST000010")
	if err != nil {
		t.Fatal(err)
	}
	return ledger.Instrument{ISIN: isin, Symbol: "TESTA"}
}

// request is a buy of 10 units of TESTA at a limit of 100 PLN.
func request(t *testing.T) *execution.Request {
	t.Helper()
	return &execution.Request{
		ID: "intent-1", Fief: "fief-1", Instrument: instrument(t), Side: execution.SideBuy,
		Quantity: units(10), Limit: pln(t, "100"), ThesisVersion: 1,
	}
}

// decision returns a decision, failing the test if it is not well formed.
func decision(t *testing.T, outcome execution.Outcome, rules ...execution.RuleID) execution.PolicyDecision {
	t.Helper()
	d, err := execution.NewPolicyDecision(outcome, "policy-7", rules...)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// reservedDecision returns an allow naming reservation res-1.
func reservedDecision(t *testing.T) execution.PolicyDecision {
	t.Helper()
	d := decision(t, execution.OutcomeAllow)
	out, err := d.WithReservation("res-1")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fill returns a fill of n units at price PLN with a 1 PLN fee.
func fill(t *testing.T, n int64, price string) *execution.Fill {
	t.Helper()
	return &execution.Fill{Quantity: units(n), Price: pln(t, price), Fee: pln(t, "1"), At: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
}

// intentMethods maps each event of the intent's machine to the Intent method
// that applies it, with arguments that fit an intent in a state the machine
// leaves on it.
func intentMethods(t *testing.T) map[execution.Event]func(*execution.Intent) (execution.Intent, error) {
	t.Helper()
	deny := decision(t, execution.OutcomeDeny, "price-band")
	allow := reservedDecision(t)
	return map[execution.Event]func(*execution.Intent) (execution.Intent, error){
		execution.EventReject:        func(i *execution.Intent) (execution.Intent, error) { return i.Reject(&deny) },
		execution.EventReserve:       func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&allow) },
		execution.EventAwaitApproval: (*execution.Intent).AwaitApproval,
		execution.EventAutoApprove:   (*execution.Intent).AutoApprove,
		execution.EventApprove:       (*execution.Intent).Approve,
		execution.EventDeny:          (*execution.Intent).Deny,
		execution.EventExpire:        (*execution.Intent).Expire,
		execution.EventKill:          (*execution.Intent).Kill,
		execution.EventBrokerReject:  (*execution.Intent).BrokerReject,
	}
}

// orderMethods maps each event of the order's machine to the Order method
// that applies it, with arguments that fit an order in a state the machine
// leaves on it.
func orderMethods(t *testing.T) map[execution.Event]func(*execution.Order) (execution.Order, error) {
	t.Helper()
	fillWith := func(f func(o *execution.Order) *execution.Fill) func(*execution.Order) (execution.Order, error) {
		return func(o *execution.Order) (execution.Order, error) {
			next, _, err := o.Fill(f(o))
			if err != nil {
				return execution.Order{}, fmt.Errorf("filling: %w", err)
			}
			return next, nil
		}
	}
	return map[execution.Event]func(*execution.Order) (execution.Order, error){
		execution.EventPartialFill: fillWith(func(*execution.Order) *execution.Fill { return fill(t, 1, "99") }),
		execution.EventFinalFill: fillWith(func(o *execution.Order) *execution.Fill {
			return &execution.Fill{Quantity: o.Remaining(), Price: pln(t, "99"), Fee: pln(t, "1")}
		}),
		execution.EventCancel:    (*execution.Order).Cancel,
		execution.EventKill:      (*execution.Order).Kill,
		execution.EventExpire:    (*execution.Order).Expire,
		execution.EventCommit:    (*execution.Order).Commit,
		execution.EventReconcile: (*execution.Order).Reconcile,
	}
}

// intentIn returns the request's intent brought to state along the intent's
// machine.
func intentIn(t *testing.T, state execution.State) *execution.Intent {
	t.Helper()
	i, err := execution.Submit(request(t))
	if err != nil {
		t.Fatal(err)
	}
	paths := map[execution.State][]execution.Event{
		execution.StateSubmitted:        nil,
		execution.StateRejected:         {execution.EventReject},
		execution.StateReserved:         {execution.EventReserve},
		execution.StateAwaitingApproval: {execution.EventReserve, execution.EventAwaitApproval},
		execution.StateReleased:         {execution.EventReserve, execution.EventAwaitApproval, execution.EventDeny},
		execution.StateRouted:           {execution.EventReserve, execution.EventAutoApprove},
	}
	methods := intentMethods(t)
	for _, event := range paths[state] {
		if i, err = methods[event](&i); err != nil {
			t.Fatalf("bringing an intent to %s: %s: %v", state, event, err)
		}
	}
	if i.State != state {
		t.Fatalf("path to %s ended in %s", state, i.State)
	}
	return &i
}

// accept returns the working order the broker accepted for routed intent i.
func accept(t *testing.T, i *execution.Intent) *execution.Order {
	t.Helper()
	o, err := i.Accept(&execution.Order{BrokerID: "b-1", Account: "acc-1", Quantity: i.Quantity, Limit: i.Limit})
	if err != nil {
		t.Fatal(err)
	}
	return &o
}

// orderIn returns the request's order brought to state along the order's
// machine, from the broker's acceptance.
func orderIn(t *testing.T, state execution.OrderState) *execution.Order {
	t.Helper()
	o := accept(t, intentIn(t, execution.StateRouted))
	filled := []execution.Event{execution.EventFinalFill}
	committed := slices.Concat(filled, []execution.Event{execution.EventCommit})
	paths := map[execution.OrderState][]execution.Event{
		execution.OrderWorking:         nil,
		execution.OrderPartiallyFilled: {execution.EventPartialFill},
		execution.OrderFilled:          filled,
		execution.OrderCancelled:       {execution.EventCancel},
		execution.OrderCommitted:       committed,
		execution.OrderReconciled:      slices.Concat(committed, []execution.Event{execution.EventReconcile}),
	}
	methods := orderMethods(t)
	for _, event := range paths[state] {
		next, err := methods[event](o)
		if err != nil {
			t.Fatalf("bringing an order to %s: %s: %v", state, event, err)
		}
		o = &next
	}
	if o.State != state {
		t.Fatalf("path to %s ended in %s", state, o.State)
	}
	return o
}

// TestIntentMethodsFollowP25 exercises every edge of the intent's machine
// through the Intent method that takes it, and checks that the same method is
// refused with a *TransitionError in every state the machine draws no such
// edge from.
func TestIntentMethodsFollowP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.States() {
		for event, method := range intentMethods(t) {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				before := intentIn(t, from)
				got, err := method(before)
				want, allowed := p25Intent()[from][event]
				checkMethod(t, got.State, err, want, allowed, isTransitionError[*execution.TransitionError])
				if before.State != from {
					t.Errorf("the method changed the intent it was called on: %s", before.State)
				}
			})
		}
	}
}

// TestOrderMethodsFollowP25 does the same for the order's machine and the
// methods of Order.
func TestOrderMethodsFollowP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.OrderStates() {
		for event, method := range orderMethods(t) {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				before := orderIn(t, from)
				got, err := method(before)
				want, allowed := p25Order()[from][event]
				checkMethod(t, got.State, err, want, allowed, isTransitionError[*execution.OrderTransitionError])
				if before.State != from {
					t.Errorf("the method changed the order it was called on: %s", before.State)
				}
			})
		}
	}
}

// TestIntentStartsItsOrder checks the edges that link the two machines in
// every intent state: only a routed intent starts an order, working once the
// broker accepts it, or cancelled when a kill or an expiry is confirmed
// before that; an agent's cancel starts none.
func TestIntentStartsItsOrder(t *testing.T) {
	t.Parallel()
	starts := map[execution.Event]func(*execution.Intent) (execution.Order, error){
		execution.EventBrokerAccept: func(i *execution.Intent) (execution.Order, error) {
			return i.Accept(&execution.Order{BrokerID: "b-1", Quantity: i.Quantity, Limit: i.Limit})
		},
		execution.EventKill:   func(i *execution.Intent) (execution.Order, error) { return i.CancelBeforeAccept(execution.EventKill) },
		execution.EventExpire: func(i *execution.Intent) (execution.Order, error) { return i.CancelBeforeAccept(execution.EventExpire) },
		execution.EventCancel: func(i *execution.Intent) (execution.Order, error) { return i.CancelBeforeAccept(execution.EventCancel) },
	}
	for _, from := range execution.States() {
		for event, start := range starts {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				o, err := start(intentIn(t, from))
				want, allowed := p25Start()[event]
				checkMethod(t, o.State, err, want, allowed && from == execution.StateRouted, isTransitionError[*execution.TransitionError])
				if err == nil && (o.Intent != "intent-1" || o.Side != execution.SideBuy || !o.Remaining().Equal(units(10))) {
					t.Errorf("order %+v; want intent-1's buy of 10 units", o)
				}
			})
		}
	}
}

// checkMethod checks a method's outcome: the state it leads to when the
// machine draws its edge, and otherwise an error refused recognizes.
func checkMethod[S ~string](t *testing.T, got S, err error, want S, allowed bool, refused func(error) bool) {
	t.Helper()
	if !allowed {
		if !refused(err) {
			t.Fatalf("err = %v; want a transition error", err)
		}
		return
	}
	if err != nil || got != want {
		t.Fatalf("state = %q, err = %v; want %q", got, err, want)
	}
}

// isTransitionError says whether err is an E.
func isTransitionError[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

// TestOrderFillsAccumulate walks a buy through two partial fills and a final
// one, then commits and reconciles it.
func TestOrderFillsAccumulate(t *testing.T) {
	t.Parallel()
	o := orderIn(t, execution.OrderWorking)
	steps := []struct {
		fill           *execution.Fill
		state          execution.OrderState
		filled, rest   int64
		cumulativeCost string
	}{
		{fill(t, 3, "100"), execution.OrderPartiallyFilled, 3, 7, "300"},
		{fill(t, 3, "98.50"), execution.OrderPartiallyFilled, 6, 4, "595.50"},
		{fill(t, 4, "99"), execution.OrderFilled, 10, 0, "991.50"},
	}
	for n, s := range steps {
		next, breaches, err := o.Fill(s.fill)
		if err != nil || len(breaches) != 0 {
			t.Fatalf("fill %d: %v, %v", n, breaches, err)
		}
		o = &next
		if cost := fillsCost(t, o); o.State != s.state || !o.Filled().Equal(units(s.filled)) || !o.Remaining().Equal(units(s.rest)) || !cost.Equal(pln(t, s.cumulativeCost)) {
			t.Fatalf("after fill %d: state %s, filled %s, rest %s, cost %s", n, o.State, o.Filled(), o.Remaining(), cost)
		}
	}
	reconcile(t, o)
}

// reconcile commits and reconciles a filled order, or fails the test.
func reconcile(t *testing.T, o *execution.Order) {
	t.Helper()
	committed, err := o.Commit()
	if err != nil {
		t.Fatal(err)
	}
	if reconciled, err := committed.Reconcile(); err != nil || reconciled.State != execution.OrderReconciled {
		t.Fatalf("Reconcile = %s, %v; want reconciled", reconciled.State, err)
	}
}

// fillsCost returns the cost of o's fills before fees.
func fillsCost(t *testing.T, o *execution.Order) kernel.Money {
	t.Helper()
	cost := pln(t, "0")
	for k := range o.Fills {
		var err error
		if cost, err = cost.Add(o.Fills[k].Cost()); err != nil {
			t.Fatal(err)
		}
	}
	return cost
}

// TestOrderBooksEveryFill checks that a fill is the broker's fact: one past
// the limit or the order's remaining units is booked, as the final fill when
// it fills the rest, with the breaches it raises.
func TestOrderBooksEveryFill(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		side     execution.Side
		fill     *execution.Fill
		state    execution.OrderState
		breaches []fiefs.Breach
	}{
		{"a buy at its limit", execution.SideBuy, fill(t, 1, "100"), execution.OrderPartiallyFilled, nil},
		{"a sale at its limit", execution.SideSell, fill(t, 1, "100"), execution.OrderPartiallyFilled, nil},
		{"a buy above its limit", execution.SideBuy, fill(t, 1, "100.01"), execution.OrderPartiallyFilled, []fiefs.Breach{fiefs.BreachPastLimit}},
		{"a sale below its limit", execution.SideSell, fill(t, 1, "99.99"), execution.OrderPartiallyFilled, []fiefs.Breach{fiefs.BreachPastLimit}},
		{"more than the order has left", execution.SideBuy, fill(t, 11, "99"), execution.OrderFilled, []fiefs.Breach{fiefs.BreachPastOrder}},
		{"both", execution.SideBuy, fill(t, 12, "101"), execution.OrderFilled, []fiefs.Breach{fiefs.BreachPastLimit, fiefs.BreachPastOrder}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := request(t)
			r.Side = tt.side
			o := working(t, r)
			got, breaches, err := o.Fill(tt.fill)
			if err != nil || got.State != tt.state || !slices.Equal(breaches, tt.breaches) || !got.Filled().Equal(tt.fill.Quantity) {
				t.Fatalf("state %s, breaches %v, filled %s, err %v; want %s, %v", got.State, breaches, got.Filled(), err, tt.state, tt.breaches)
			}
			if !got.Remaining().IsZero() && tt.state == execution.OrderFilled {
				t.Errorf("an overfilled order has %s left", got.Remaining())
			}
		})
	}
}

// TestOrderRefusesUnbookableFills checks the fills a working order cannot
// book at all.
func TestOrderRefusesUnbookableFills(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		fill *execution.Fill
	}{
		{"no units", fill(t, 0, "99")},
		{"no price", &execution.Fill{Quantity: units(1), Price: pln(t, "0"), Fee: pln(t, "0")}},
		{"a negative fee", &execution.Fill{Quantity: units(1), Price: pln(t, "99"), Fee: pln(t, "-1")}},
		{"a price in another currency", &execution.Fill{Quantity: units(1), Price: kernel.NewMoney(kernel.NewDecimal(99, 0), usd), Fee: pln(t, "0")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := working(t, request(t))
			if _, _, err := o.Fill(tt.fill); !errors.Is(err, execution.ErrInvalidFill) {
				t.Fatalf("err = %v; want ErrInvalidFill", err)
			}
		})
	}
}

// working returns the order of r's intent, working at the broker.
func working(t *testing.T, r *execution.Request) *execution.Order {
	t.Helper()
	i, err := execution.Submit(r)
	if err != nil {
		t.Fatal(err)
	}
	methods := intentMethods(t)
	for _, event := range []execution.Event{execution.EventReserve, execution.EventAutoApprove} {
		if i, err = methods[event](&i); err != nil {
			t.Fatal(err)
		}
	}
	return accept(t, &i)
}

// TestIntentGuards checks what an edge needs of the intent beyond its state:
// the decision that fits it, and the broker's order being the intent's.
func TestIntentGuards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(t *testing.T) error
		want error
	}{
		{"rejecting with an allow", func(t *testing.T) error {
			t.Helper()
			d := decision(t, execution.OutcomeAllow)
			return errOf(intentIn(t, execution.StateSubmitted).Reject(&d))
		}, execution.ErrDecisionMismatch},
		{"reserving with a deny", func(t *testing.T) error {
			t.Helper()
			d := decision(t, execution.OutcomeDeny, "scope.instrument")
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d))
		}, execution.ErrDecisionMismatch},
		{"reserving with no reservation named", func(t *testing.T) error {
			t.Helper()
			d := decision(t, execution.OutcomeAllow)
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d))
		}, execution.ErrDecisionMismatch},
		{"reserving with a decision built by hand without a version", func(t *testing.T) error {
			t.Helper()
			d := execution.PolicyDecision{Outcome: execution.OutcomeAllow, Reservation: "res-1"}
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d))
		}, execution.ErrInvalidDecision},
		{"auto-approving what needs the owner", func(t *testing.T) error {
			t.Helper()
			d := decision(t, execution.OutcomeNeedsApproval, "tier.new-instrument")
			d, err := d.WithReservation("res-1")
			if err != nil {
				t.Fatal(err)
			}
			i, err := intentIn(t, execution.StateSubmitted).Reserve(&d)
			if err != nil {
				t.Fatal(err)
			}
			return errOf(i.AutoApprove())
		}, execution.ErrDecisionMismatch},
		{"accepting an order for another quantity", func(t *testing.T) error {
			t.Helper()
			i := intentIn(t, execution.StateRouted)
			return errOf(i.Accept(&execution.Order{BrokerID: "b-1", Quantity: units(11), Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
		{"accepting an order with no broker ID", func(t *testing.T) error {
			t.Helper()
			i := intentIn(t, execution.StateRouted)
			return errOf(i.Accept(&execution.Order{Quantity: i.Quantity, Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.run(t); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestSubmitRefusesInvalidRequests checks that an intent is a limit order
// for a positive quantity of a valid instrument, on one side, for a fief.
func TestSubmitRefusesInvalidRequests(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(*execution.Request)
	}{
		{"no ID", func(r *execution.Request) { r.ID = "" }},
		{"no fief", func(r *execution.Request) { r.Fief = "" }},
		{"no instrument", func(r *execution.Request) { r.Instrument = ledger.Instrument{} }},
		{"no side", func(r *execution.Request) { r.Side = "" }},
		{"short selling is no side", func(r *execution.Request) { r.Side = "short" }},
		{"no units", func(r *execution.Request) { r.Quantity = units(0) }},
		{"negative units", func(r *execution.Request) { r.Quantity = units(-1) }},
		{"no limit price, as a market order would have", func(r *execution.Request) { r.Limit = kernel.Money{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := request(t)
			tt.change(r)
			if _, err := execution.Submit(r); !errors.Is(err, execution.ErrInvalidIntent) {
				t.Fatalf("err = %v; want ErrInvalidIntent", err)
			}
		})
	}
}

// TestToReserve checks what the lease reserves for a buy (P-13): its
// notional plus its fee allowance.
func TestToReserve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fee  string
		want string
	}{
		{"a buy", "5", "1005"},
		{"a buy with no fee", "0", "1000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			i := intentIn(t, execution.StateSubmitted)
			got, err := i.ToReserve(pln(t, tt.fee))
			if err != nil || !got.Equal(pln(t, tt.want)) {
				t.Fatalf("ToReserve = %s, %v; want %s", got, err, tt.want)
			}
		})
	}
	buy := intentIn(t, execution.StateSubmitted)
	if _, err := buy.ToReserve(pln(t, "-1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a negative fee allowance: err = %v; want ErrInvalidIntent", err)
	}
	if _, err := buy.ToReserveSale(pln(t, "1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a buy's sale reservation: err = %v; want ErrInvalidIntent", err)
	}
}

// TestToReserveSale checks what the lease reserves for a sale (P-13): its fee
// allowance and the units it sells at its limit.
func TestToReserveSale(t *testing.T) {
	t.Parallel()
	r := request(t)
	r.Side = execution.SideSell
	sale, err := execution.Submit(r)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sale.ToReserveSale(pln(t, "5"))
	want := fiefs.SaleReservation{Instrument: instrument(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "5")}
	if err != nil || got.Instrument != want.Instrument || !got.Units.Equal(want.Units) || !got.Limit.Equal(want.Limit) || !got.Fee.Equal(want.Fee) {
		t.Errorf("ToReserveSale = %+v, %v; want %+v", got, err, want)
	}
	if _, err := sale.ToReserve(pln(t, "5")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a sale's buy reservation: err = %v; want ErrInvalidIntent", err)
	}
	if _, err := sale.ToReserveSale(pln(t, "-1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a sale's negative fee allowance: err = %v; want ErrInvalidIntent", err)
	}
}

// errOf returns the error of an operation's results, for a case that checks
// only how it is refused.
func errOf[T any](_ T, err error) error { return err }
