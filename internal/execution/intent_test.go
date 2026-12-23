package execution_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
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

// intentMethods maps each event of P-25 to the Intent method that applies it,
// with arguments that fit an intent in a state the diagram leaves on it.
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
		execution.EventBrokerAccept: func(i *execution.Intent) (execution.Intent, error) {
			return i.BrokerAccept(&execution.Order{BrokerID: "b-1", Account: "acc-1", Quantity: i.Quantity, Limit: i.Limit})
		},
		execution.EventBrokerReject: (*execution.Intent).BrokerReject,
		execution.EventPartialFill:  func(i *execution.Intent) (execution.Intent, error) { return i.Fill(fill(t, 1, "99")) },
		execution.EventFinalFill: func(i *execution.Intent) (execution.Intent, error) {
			return i.Fill(&execution.Fill{Quantity: i.Remaining(), Price: pln(t, "99"), Fee: pln(t, "1")})
		},
		execution.EventCancel:    (*execution.Intent).Cancel,
		execution.EventRelease:   (*execution.Intent).Release,
		execution.EventCommit:    (*execution.Intent).Commit,
		execution.EventReconcile: (*execution.Intent).Reconcile,
	}
}

// intentIn returns the request's intent brought to state along P-25's edges.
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
	}
	routed := []execution.Event{execution.EventReserve, execution.EventAutoApprove}
	working := slices.Concat(routed, []execution.Event{execution.EventBrokerAccept})
	committed := slices.Concat(working, []execution.Event{execution.EventFinalFill, execution.EventCommit})
	paths[execution.StateRouted] = routed
	paths[execution.StateWorking] = working
	paths[execution.StatePartiallyFilled] = slices.Concat(working, []execution.Event{execution.EventPartialFill})
	paths[execution.StateFilled] = slices.Concat(working, []execution.Event{execution.EventFinalFill})
	paths[execution.StateCancelled] = slices.Concat(working, []execution.Event{execution.EventCancel})
	paths[execution.StateCommitted] = committed
	paths[execution.StateReconciled] = slices.Concat(committed, []execution.Event{execution.EventReconcile})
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

// TestIntentMethodsFollowP25 exercises every edge of P-25's diagram through
// the Intent method that takes it, and checks that the same method is refused
// with a *TransitionError in every state the diagram draws no such edge from.
func TestIntentMethodsFollowP25(t *testing.T) {
	t.Parallel()
	for _, from := range execution.States() {
		for _, event := range execution.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				checkIntentMethod(t, from, event)
			})
		}
	}
}

// checkIntentMethod applies event's method to an intent in state from and
// checks the outcome against P-25.
func checkIntentMethod(t *testing.T, from execution.State, event execution.Event) {
	t.Helper()
	before := intentIn(t, from)
	got, err := intentMethods(t)[event](before)
	want, allowed := p25()[from][event]
	if !allowed {
		if _, ok := errors.AsType[*execution.TransitionError](err); !ok {
			t.Fatalf("err = %v; want a *TransitionError", err)
		}
		return
	}
	if err != nil || got.State != want {
		t.Fatalf("state = %q, err = %v; want %q", got.State, err, want)
	}
	if before.State != from {
		t.Errorf("the method changed the intent it was called on: %s", before.State)
	}
}

// TestIntentFillsAccumulate walks a buy through two partial fills and a final
// one, then commits and reconciles it.
func TestIntentFillsAccumulate(t *testing.T) {
	t.Parallel()
	i := intentIn(t, execution.StateWorking)
	steps := []struct {
		fill           *execution.Fill
		state          execution.State
		filled, rest   int64
		cumulativeCost string
	}{
		{fill(t, 3, "100"), execution.StatePartiallyFilled, 3, 7, "300"},
		{fill(t, 3, "98.50"), execution.StatePartiallyFilled, 6, 4, "595.50"},
		{fill(t, 4, "99"), execution.StateFilled, 10, 0, "991.50"},
	}
	for n, s := range steps {
		next, err := i.Fill(s.fill)
		if err != nil {
			t.Fatalf("fill %d: %v", n, err)
		}
		i = &next
		cost := fillsCost(t, i)
		if i.State != s.state || !i.Filled().Equal(units(s.filled)) || !i.Remaining().Equal(units(s.rest)) || !cost.Equal(pln(t, s.cumulativeCost)) {
			t.Fatalf("after fill %d: state %s, filled %s, rest %s, cost %s", n, i.State, i.Filled(), i.Remaining(), cost)
		}
	}
	committed, err := i.Commit()
	if err != nil {
		t.Fatal(err)
	}
	if reconciled, err := committed.Reconcile(); err != nil || reconciled.State != execution.StateReconciled {
		t.Fatalf("Reconcile = %s, %v; want reconciled", reconciled.State, err)
	}
}

// fillsCost returns the cost of i's fills before fees.
func fillsCost(t *testing.T, i *execution.Intent) kernel.Money {
	t.Helper()
	cost := pln(t, "0")
	for k := range i.Fills {
		var err error
		if cost, err = cost.Add(i.Fills[k].Cost()); err != nil {
			t.Fatal(err)
		}
	}
	return cost
}

// TestIntentRefusesBadFills checks the fills a working buy and sell refuse.
func TestIntentRefusesBadFills(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		side execution.Side
		fill *execution.Fill
	}{
		{"a buy above its limit", execution.SideBuy, fill(t, 1, "100.01")},
		{"a sale below its limit", execution.SideSell, fill(t, 1, "99.99")},
		{"more than the order has left", execution.SideBuy, fill(t, 11, "99")},
		{"no units", execution.SideBuy, fill(t, 0, "99")},
		{"no price", execution.SideBuy, &execution.Fill{Quantity: units(1), Price: pln(t, "0"), Fee: pln(t, "0")}},
		{"a negative fee", execution.SideBuy, &execution.Fill{Quantity: units(1), Price: pln(t, "99"), Fee: pln(t, "-1")}},
		{"a price in another currency", execution.SideBuy, &execution.Fill{Quantity: units(1), Price: kernel.NewMoney(kernel.NewDecimal(99, 0), usd), Fee: pln(t, "0")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := request(t)
			r.Side = tt.side
			i := working(t, r)
			if _, err := i.Fill(tt.fill); !errors.Is(err, execution.ErrInvalidFill) {
				t.Fatalf("err = %v; want ErrInvalidFill", err)
			}
		})
	}
}

// working returns r's intent with its order working at the broker.
func working(t *testing.T, r *execution.Request) *execution.Intent {
	t.Helper()
	i, err := execution.Submit(r)
	if err != nil {
		t.Fatal(err)
	}
	methods := intentMethods(t)
	for _, event := range []execution.Event{execution.EventReserve, execution.EventAutoApprove, execution.EventBrokerAccept} {
		if i, err = methods[event](&i); err != nil {
			t.Fatal(err)
		}
	}
	return &i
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
			return errOf(i.BrokerAccept(&execution.Order{BrokerID: "b-1", Quantity: units(11), Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
		{"accepting an order with no broker ID", func(t *testing.T) error {
			t.Helper()
			i := intentIn(t, execution.StateRouted)
			return errOf(i.BrokerAccept(&execution.Order{Quantity: i.Quantity, Limit: i.Limit}))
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

// TestToReserve checks what the lease reserves for an intent (P-13): a buy's
// notional plus its fee allowance, a sale's fee allowance only.
func TestToReserve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		side execution.Side
		fee  string
		want string
	}{
		{"a buy", execution.SideBuy, "5", "1005"},
		{"a buy with no fee", execution.SideBuy, "0", "1000"},
		{"a sale", execution.SideSell, "5", "5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := request(t)
			r.Side = tt.side
			i, err := execution.Submit(r)
			if err != nil {
				t.Fatal(err)
			}
			got, err := i.ToReserve(pln(t, tt.fee))
			if err != nil || !got.Equal(pln(t, tt.want)) {
				t.Fatalf("ToReserve = %s, %v; want %s", got, err, tt.want)
			}
		})
	}
	i, err := execution.Submit(request(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.ToReserve(pln(t, "-1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a negative fee allowance: err = %v; want ErrInvalidIntent", err)
	}
}

// errOf returns the error of an operation's results, for a case that checks
// only how it is refused.
func errOf[T any](_ T, err error) error { return err }
