package execution_test

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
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

// request is a buy of 10 units of TESTA at a limit of 100 PLN, of fief-1.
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

// fillID returns a random execution ID, so no two fills of the tests share
// one; what it is changes no outcome.
func fillID() fiefs.FillID { return fiefs.FillID("exec-" + rand.Text()) }

// fill returns a fill of n units at price PLN with a 1 PLN fee.
func fill(t *testing.T, n int64, price string) *execution.Fill {
	t.Helper()
	return &execution.Fill{ID: fillID(), Quantity: units(n), Price: pln(t, price), Fee: pln(t, "1"), At: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
}

// intentMethods maps each event of the intent's machine to the Intent method
// that applies it, with arguments that fit an intent in a state the machine
// leaves on it, its fief in mode now. EventDraftOnly has none: ChangeMode
// applies it.
func intentMethods(t *testing.T, mode fiefs.Mode) map[execution.Event]func(*execution.Intent) (execution.Intent, error) {
	t.Helper()
	deny := decision(t, execution.OutcomeDeny, "price-band")
	allow := reservedDecision(t)
	f := fiefWith(t, mode)
	in := func(step func(*execution.Intent, *fiefs.Fief) (execution.Intent, error)) func(*execution.Intent) (execution.Intent, error) {
		return func(i *execution.Intent) (execution.Intent, error) { return step(i, f) }
	}
	return map[execution.Event]func(*execution.Intent) (execution.Intent, error){
		execution.EventReject:        func(i *execution.Intent) (execution.Intent, error) { return i.Reject(&deny) },
		execution.EventReserve:       func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&allow, f) },
		execution.EventAwaitApproval: in((*execution.Intent).AwaitApproval),
		execution.EventPlaceByHand:   in((*execution.Intent).PlaceByHand),
		execution.EventAutoApprove:   in((*execution.Intent).AutoApprove),
		execution.EventApprove:       in(approveNow(t)),
		execution.EventDeny:          (*execution.Intent).Deny,
		execution.EventExpire:        (*execution.Intent).Expire,
		execution.EventKill:          (*execution.Intent).Kill,
		execution.EventCancel:        (*execution.Intent).Withdraw,
		execution.EventBrokerReject:  (*execution.Intent).BrokerReject,
		execution.EventNothingFilled: func(i *execution.Intent) (execution.Intent, error) {
			return i.ReleaseCancelled(&execution.Order{Intent: i.ID, State: execution.OrderCancelled})
		},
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
	// A cancel's confirmation carries what the order filled so far.
	confirm := func(cancel func(*execution.Order, *execution.Confirmation) (execution.Order, []fiefs.Breach, error)) func(*execution.Order) (execution.Order, error) {
		return func(o *execution.Order) (execution.Order, error) {
			next, _, err := cancel(o, &execution.Confirmation{Filled: o.Filled(), Reference: "ref-0", Received: 1})
			return next, err
		}
	}
	return map[execution.Event]func(*execution.Order) (execution.Order, error){
		execution.EventPartialFill: fillWith(func(*execution.Order) *execution.Fill { return fill(t, 1, "99") }),
		execution.EventFinalFill: fillWith(func(o *execution.Order) *execution.Fill {
			n := o.Remaining()
			if n.IsZero() {
				n = units(1)
			}
			return &execution.Fill{ID: fillID(), Quantity: n, Price: pln(t, "99"), Fee: pln(t, "1")}
		}),
		execution.EventLateFill:  fillWith(func(*execution.Order) *execution.Fill { return fill(t, 1, "99") }),
		execution.EventCancel:    confirm((*execution.Order).Cancel),
		execution.EventKill:      confirm((*execution.Order).Kill),
		execution.EventExpire:    confirm((*execution.Order).Expire),
		execution.EventCommit:    (*execution.Order).Commit,
		execution.EventReconcile: (*execution.Order).Reconcile,
	}
}

// fillEvent is the event Order.Fill takes event's fill as in state from: a
// fill reported once the order is cancelled, filled or past that is a late fill,
// whatever its size, and a late fill before that is a partial or final one.
func fillEvent(from execution.OrderState, event execution.Event) execution.Event {
	isFill := event == execution.EventPartialFill || event == execution.EventFinalFill || event == execution.EventLateFill
	switch {
	case !isFill:
		return event
	case from != execution.OrderWorking && from != execution.OrderPartiallyFilled:
		return execution.EventLateFill
	case event == execution.EventLateFill:
		return execution.EventPartialFill
	}
	return event
}

// intentIn returns the request's intent, of a fief in autotrade mode,
// brought to state along the intent's machine.
func intentIn(t *testing.T, state execution.State) *execution.Intent {
	t.Helper()
	i, ok := intentInMode(t, fiefs.ModeAutotrade, state)
	if !ok {
		t.Fatalf("no path to %s in autotrade", state)
	}
	return i
}

// intentPaths is how an intent reaches each state its fief's mode's path
// has: a state missing from a mode's map is one the mode never reaches, and
// draft_only mode submits no intent, so an intent of a fief in it now is one
// left from approve_each (submittedUnder).
func intentPaths() map[fiefs.Mode]map[execution.State][]execution.Event {
	reserve, await := execution.EventReserve, execution.EventAwaitApproval
	common := func(route ...execution.Event) map[execution.State][]execution.Event {
		return map[execution.State][]execution.Event{
			execution.StateSubmitted:        nil,
			execution.StateRejected:         {execution.EventReject},
			execution.StateReserved:         {reserve},
			execution.StateAwaitingApproval: {reserve, await},
			execution.StateReleased:         {reserve, await, execution.EventDeny},
			execution.StateRouted:           append([]execution.Event{reserve}, route...),
		}
	}
	return map[fiefs.Mode]map[execution.State][]execution.Event{
		fiefs.ModeDraftOnly:   common(await, execution.EventApprove),
		fiefs.ModeManual:      common(await, execution.EventPlaceByHand),
		fiefs.ModeApproveEach: common(await, execution.EventApprove),
		fiefs.ModeAutotrade:   common(execution.EventAutoApprove),
	}
}

// submittedUnder is the mode the tests' intent of a fief in mode now took its
// steps to state under: mode, or approve_each for draft_only, lowered since,
// and for an intent that awaited the owner in autotrade, raised since.
func submittedUnder(mode fiefs.Mode, state execution.State) fiefs.Mode {
	awaited := state == execution.StateAwaitingApproval || state == execution.StateReleased
	if mode == fiefs.ModeDraftOnly || (mode == fiefs.ModeAutotrade && awaited) {
		return fiefs.ModeApproveEach
	}
	return mode
}

// intentInMode returns the request's intent, of a fief in mode, brought to
// state along the path the mode gives the intent's machine, and false when
// the path never reaches state.
func intentInMode(t *testing.T, mode fiefs.Mode, state execution.State) (*execution.Intent, bool) {
	t.Helper()
	path, ok := intentPaths()[mode][state]
	if !ok {
		return nil, false
	}
	i, err := execution.Submit(request(t), fiefWith(t, submittedUnder(mode, state)))
	if err != nil {
		t.Fatal(err)
	}
	methods := intentMethods(t, submittedUnder(mode, state))
	for _, event := range path {
		if i, err = methods[event](&i); err != nil {
			t.Fatalf("bringing an intent to %s in %s: %s: %v", state, mode, event, err)
		}
	}
	if i.State != state {
		t.Fatalf("path to %s in %s ended in %s", state, mode, i.State)
	}
	return &i, true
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
		execution.OrderCancelled:       {execution.EventPartialFill, execution.EventCancel},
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

// TestIntentMethodsFollowD249 exercises every edge of the intent's machine,
// under each fief mode, through the Intent method that takes it, and checks
// that the same method is refused with a *TransitionError in every state the
// mode's path reaches and draws no such edge from.
func TestIntentMethodsFollowD249(t *testing.T) {
	t.Parallel()
	for _, mode := range fiefs.Modes() {
		for _, from := range reachable(mode) {
			for event, method := range intentMethods(t, mode) {
				t.Run(string(mode)+"/"+string(from)+"/"+string(event), func(t *testing.T) {
					t.Parallel()
					before, _ := intentInMode(t, mode, from)
					got, err := method(before)
					want, allowed := d249Intent(mode)[from][event]
					checkMethod(t, got.State, err, want, allowed, isTransitionError[*execution.TransitionError])
					if before.State != from {
						t.Errorf("the method changed the intent it was called on: %s", before.State)
					}
				})
			}
		}
	}
}

// TestIntentPathsReachEveryState guards intentPaths: under each mode, every
// state its machine has an edge into or out of is reached.
func TestIntentPathsReachEveryState(t *testing.T) {
	t.Parallel()
	for _, mode := range fiefs.Modes() {
		for from, edges := range d249Intent(mode) {
			for _, to := range edges {
				for _, s := range []execution.State{from, to} {
					if _, ok := intentPaths()[mode][s]; !ok {
						t.Errorf("%s: no path to %s", mode, s)
					}
				}
			}
		}
	}
}

// TestOrderMethodsFollowD249 does the same for the order's machine and the
// methods of Order, Order.Fill taking each fill as the event its state makes
// of it (fillEvent).
func TestOrderMethodsFollowD249(t *testing.T) {
	t.Parallel()
	for _, from := range execution.OrderStates() {
		for event, method := range orderMethods(t) {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				before := orderIn(t, from)
				got, err := method(before)
				want, allowed := d249Order()[from][fillEvent(from, event)]
				checkMethod(t, got.State, err, want, allowed, isTransitionError[*execution.OrderTransitionError])
				if before.State != from {
					t.Errorf("the method changed the order it was called on: %s", before.State)
				}
			})
		}
	}
}

// TestIntentStartsItsOrder checks the edges that link the two machines in
// every intent state under every mode: only a routed intent starts an order,
// working once the broker accepts it or, placed by hand, once the order the
// owner placed is handed in, and cancelled when a kill or an expiry
// is confirmed before that; an agent's cancel starts none.
func TestIntentStartsItsOrder(t *testing.T) {
	t.Parallel()
	starts := map[execution.Event]func(*execution.Intent) (execution.Order, error){
		execution.EventBrokerAccept: func(i *execution.Intent) (execution.Order, error) {
			return i.Accept(&execution.Order{BrokerID: "b-1", Quantity: i.Quantity, Limit: i.Limit})
		},
		execution.EventHandIn: func(i *execution.Intent) (execution.Order, error) {
			return i.HandIn(&execution.Order{BrokerID: "import-1", Quantity: i.Quantity, Limit: i.Limit})
		},
		execution.EventKill: func(i *execution.Intent) (execution.Order, error) {
			return i.CancelBeforeAccept(execution.EventKill, confirms(0, "ref-0", 0))
		},
		execution.EventExpire: func(i *execution.Intent) (execution.Order, error) {
			return i.CancelBeforeAccept(execution.EventExpire, confirms(0, "ref-0", 0))
		},
		execution.EventCancel: func(i *execution.Intent) (execution.Order, error) {
			return i.CancelBeforeAccept(execution.EventCancel, confirms(0, "ref-0", 0))
		},
	}
	for _, mode := range fiefs.Modes() {
		for _, from := range reachable(mode) {
			for event, start := range starts {
				t.Run(string(mode)+"/"+string(from)+"/"+string(event), func(t *testing.T) {
					t.Parallel()
					checkStart(t, mode, from, event, start)
				})
			}
		}
	}
}

// reachable returns the intent states the path of mode reaches.
func reachable(mode fiefs.Mode) []execution.State {
	var out []execution.State
	for _, s := range execution.States() {
		if _, ok := intentPaths()[mode][s]; ok {
			out = append(out, s)
		}
	}
	return out
}

// checkStart starts the order of an intent of a fief in mode, in state from,
// on event, and checks it against the link of the two machines.
func checkStart(t *testing.T, mode fiefs.Mode, from execution.State, event execution.Event, start func(*execution.Intent) (execution.Order, error)) {
	t.Helper()
	i, _ := intentInMode(t, mode, from)
	o, err := start(i)
	want, allowed := d249Start(i.Route)[event]
	checkMethod(t, o.State, err, want, allowed && from == execution.StateRouted, isTransitionError[*execution.TransitionError])
	if err == nil && (o.Intent != "intent-1" || o.Side != execution.SideBuy || !o.Remaining().Equal(units(10))) {
		t.Errorf("order %+v; want intent-1's buy of 10 units", o)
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
		next, booking, err := o.Fill(s.fill)
		if err != nil || len(booking.Breaches) != 0 || booking.Repeated {
			t.Fatalf("fill %d: %v, %v", n, booking, err)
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
			got, booking, err := o.Fill(tt.fill)
			if err != nil || got.State != tt.state || !slices.Equal(booking.Breaches, tt.breaches) || !got.Filled().Equal(tt.fill.Quantity) {
				t.Fatalf("state %s, breaches %v, filled %s, err %v; want %s, %v", got.State, booking.Breaches, got.Filled(), err, tt.state, tt.breaches)
			}
			if got.ForReconciler != slices.Contains(tt.breaches, fiefs.BreachPastOrder) {
				t.Errorf("marked for the reconciler: %t", got.ForReconciler)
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
		{"no execution ID", &execution.Fill{Quantity: units(1), Price: pln(t, "99"), Fee: pln(t, "0")}},
		{"no units", fill(t, 0, "99")},
		{"no price", &execution.Fill{ID: fillID(), Quantity: units(1), Price: pln(t, "0"), Fee: pln(t, "0")}},
		{"a negative fee", &execution.Fill{ID: fillID(), Quantity: units(1), Price: pln(t, "99"), Fee: pln(t, "-1")}},
		{"a price in another currency", &execution.Fill{ID: fillID(), Quantity: units(1), Price: kernel.NewMoney(kernel.NewDecimal(99, 0), usd), Fee: pln(t, "0")}},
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

// TestOrderLateFills follows a cancel's confirmation that overtakes an
// execution report (D-249): only what the broker confirms unfilled is to
// release, the commit waits for the confirmed fills, a fill reported twice
// changes nothing, and a late fill within what the cancel confirmed is booked
// with no breach.
func TestOrderLateFills(t *testing.T) {
	t.Parallel()
	first := fill(t, 3, "100")
	o := cancelledAhead(t, first)
	again, booking, err := o.Fill(first)
	if err != nil || !booking.Repeated || len(again.Fills) != 1 {
		t.Fatalf("a repeated fill: %v, %+v, %d fills; want nothing changed", err, booking, len(again.Fills))
	}
	o = mustOrder(t)(o.Fill(fill(t, 2, "100")))
	if o.State != execution.OrderCancelled || o.ForReconciler || !o.Pending().IsZero() || !o.Unfilled().Units.Equal(units(5)) {
		t.Fatalf("after the late fill: %s, for the reconciler %t, pending %s", o.State, o.ForReconciler, o.Pending())
	}
	reconcile(t, o)
}

// TestConfirmedFillsStayExpected checks that a late fill is measured against what
// the broker confirmed filled in every state an order can be in after its cancel
// (D-249): with 6 of its 10 units confirmed filled and 4 reported, the other 2
// are pending and raise nothing, and a third unit is past the order. The commit
// is refused until they are booked, so an order read back as committed or
// reconciled without them is one whose record disagrees with itself: they are
// expected all the same.
func TestConfirmedFillsStayExpected(t *testing.T) {
	t.Parallel()
	for _, state := range []execution.OrderState{execution.OrderCancelled, execution.OrderCommitted, execution.OrderReconciled} {
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			o := cancelled(t)(mustOrder(t)(working(t, request(t)).Fill(fill(t, 4, "100"))).Cancel(confirms(6, "ref-0", 0)))
			if _, err := o.Commit(); !errors.Is(err, execution.ErrFillsPending) {
				t.Fatalf("committing with 2 fills pending: err = %v; want ErrFillsPending", err)
			}
			o.State = state
			checkTwoPending(t, o)
		})
	}
}

// checkTwoPending checks that o, a cancelled order with 2 confirmed units still
// to be reported, takes a fill of them with no breach, and one of 3 past the
// order, and keeps its state.
func checkTwoPending(t *testing.T, o *execution.Order) {
	t.Helper()
	got, booking, err := o.Fill(fill(t, 2, "100"))
	if err != nil || len(booking.Breaches) != 0 || got.ForReconciler || got.State != o.State {
		t.Errorf("the confirmed fill: %v, %v, %s; want it booked with no breach", booking.Breaches, err, got.State)
	}
	if !o.Pending().Equal(units(2)) || !got.Pending().IsZero() {
		t.Errorf("pending = %s, then %s; want 2, then none", o.Pending(), got.Pending())
	}
	got, booking, err = o.Fill(fill(t, 3, "100"))
	if err != nil || !slices.Equal(booking.Breaches, []fiefs.Breach{fiefs.BreachPastOrder}) || !got.ForReconciler {
		t.Errorf("a unit past the confirmed: %v, %v; want past_order", booking.Breaches, err)
	}
}

// cancelledAhead returns an order of 10 units with first, of 3, booked, whose
// cancel's confirmation says 5 are filled: the broker filled 2 more units
// and confirmed the cancel before it reported them. It checks that only the
// 5 unfilled units are to release and that the commit waits for the 2.
func cancelledAhead(t *testing.T, first *execution.Fill) *execution.Order {
	t.Helper()
	o := mustOrder(t)(working(t, request(t)).Fill(first))
	o = cancelled(t)(o.Cancel(confirms(5, "ref-0", 0)))
	if u := o.Unfilled(); !u.Units.Equal(units(5)) || !u.Notional.Equal(pln(t, "500")) || !o.Pending().Equal(units(2)) {
		t.Fatalf("unfilled %s units (%s), pending %s; want 5 (500 PLN) and 2", u.Units, u.Notional, o.Pending())
	}
	if _, err := o.Commit(); !errors.Is(err, execution.ErrFillsPending) {
		t.Fatalf("committing before the confirmed fills: err = %v; want ErrFillsPending", err)
	}
	return o
}

// TestOrderLateFillsPastTheOrder checks that a fill beyond what a cancel
// confirmed, or beyond a filled, committed or reconciled order, is booked with BreachPastOrder, keeps
// the order's state and marks it for the reconciler.
func TestOrderLateFillsPastTheOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		order func(t *testing.T) *execution.Order
		state execution.OrderState
	}{
		{"past what a cancel confirmed", func(t *testing.T) *execution.Order {
			t.Helper()
			o := mustOrder(t)(working(t, request(t)).Fill(fill(t, 3, "100")))
			return cancelled(t)(o.Cancel(confirms(4, "ref-0", 0)))
		}, execution.OrderCancelled},
		{"past a filled order", func(t *testing.T) *execution.Order {
			t.Helper()
			return mustOrder(t)(working(t, request(t)).Fill(fill(t, 10, "100")))
		}, execution.OrderFilled},
		{"past a committed order", func(t *testing.T) *execution.Order {
			t.Helper()
			return orderIn(t, execution.OrderCommitted)
		}, execution.OrderCommitted},
		{"past an order committed after its cancel", func(t *testing.T) *execution.Order {
			t.Helper()
			o, err := cancelled(t)(mustOrder(t)(working(t, request(t)).Fill(fill(t, 4, "100"))).Cancel(confirms(4, "ref-0", 0))).Commit()
			if err != nil {
				t.Fatal(err)
			}
			return &o
		}, execution.OrderCommitted},
		{"past a reconciled order", func(t *testing.T) *execution.Order {
			t.Helper()
			return orderIn(t, execution.OrderReconciled)
		}, execution.OrderReconciled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, booking, err := tt.order(t).Fill(fill(t, 2, "100"))
			if err != nil || !slices.Equal(booking.Breaches, []fiefs.Breach{fiefs.BreachPastOrder}) || !got.ForReconciler || got.State != tt.state {
				t.Errorf("%v, %v, for the reconciler %t, %s; want past_order, marked, %s", err, booking.Breaches, got.ForReconciler, got.State, tt.state)
			}
		})
	}
}

// TestOrderCancelConfirmation checks what a cancel's confirmation may carry:
// a negative filled quantity is refused as invalid input, one below the units
// already reported marks the order for the reconciler, and one above the
// order's quantity is the broker's fact, accepted, marked for the reconciler
// and returned with past_order.
func TestOrderCancelConfirmation(t *testing.T) {
	t.Parallel()
	o := working(t, request(t))
	o = mustOrder(t)(o.Fill(fill(t, 3, "100")))
	if _, _, err := o.Kill(confirms(-1, "ref-0", 0)); !errors.Is(err, execution.ErrInvalidConfirmation) {
		t.Errorf("Kill(-1) = %v; want ErrInvalidConfirmation", err)
	}
	short := cancelled(t)(o.Expire(confirms(2, "ref-0", 0)))
	if !short.ForReconciler || !short.Unfilled().Units.Equal(units(7)) || !short.Pending().IsZero() {
		t.Errorf("a confirmation below the reported fills: for the reconciler %t, unfilled %s, pending %s", short.ForReconciler, short.Unfilled().Units, short.Pending())
	}
	if !o.Unfilled().Units.IsZero() {
		t.Errorf("a working order has %s units unfilled; want none until a cancel", o.Unfilled().Units)
	}
}

// TestOrderCancelConfirmsMoreThanTheOrder checks a cancel's confirmation of
// more units than the order had, for each way a cancel comes: the order is
// cancelled with the broker's figure recorded and marked for the reconciler,
// the cancel returns past_order, which suspends an active fief for a
// reconciliation mismatch through fiefs.Fief.Raise, nothing is left unfilled
// to release, and only the order's own units are pending.
func TestOrderCancelConfirmsMoreThanTheOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		cancel func(*execution.Order, *execution.Confirmation) (execution.Order, []fiefs.Breach, error)
	}{
		{"cancel", (*execution.Order).Cancel},
		{"kill", (*execution.Order).Kill},
		{"expire", (*execution.Order).Expire},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := mustOrder(t)(working(t, request(t)).Fill(fill(t, 3, "100")))
			got, breaches, err := tt.cancel(o, confirms(12, "ref-0", 0))
			if err != nil {
				t.Fatal(err)
			}
			checkOverConfirmed(t, &got, breaches)
		})
	}
}

// checkOverConfirmed checks an order of 10 units with 3 reported whose cancel
// confirmed 12 filled, and the breaches the cancel returned: past_order,
// which suspends an active fief for a reconciliation mismatch.
func checkOverConfirmed(t *testing.T, got *execution.Order, breaches []fiefs.Breach) {
	t.Helper()
	if got.State != execution.OrderCancelled || !got.ForReconciler || !got.ConfirmedFilled.Equal(units(12)) {
		t.Errorf("%s, for the reconciler %t, confirmed %s; want cancelled, marked, 12", got.State, got.ForReconciler, got.ConfirmedFilled)
	}
	if !slices.Equal(breaches, []fiefs.Breach{fiefs.BreachPastOrder}) {
		t.Errorf("breaches = %v; want past_order", breaches)
	}
	if !got.Unfilled().Units.IsZero() || !got.Pending().Equal(units(7)) {
		t.Errorf("unfilled %s, pending %s; want none and 7", got.Unfilled().Units, got.Pending())
	}
	suspended, err := activeFief(t).Raise(breaches)
	if err != nil || suspended.State != fiefs.StateSuspended || suspended.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("Raise = %s (%q), %v; want suspended for a reconciliation mismatch", suspended.State, suspended.Suspension, err)
	}
}

// activeFief returns an active fief of a 5,000 PLN lease, in autotrade
// mode.
func activeFief(t *testing.T) *fiefs.Fief {
	t.Helper()
	l, err := fiefs.NewLease(pln(t, "5000"))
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
	for _, step := range []func(*fiefs.Fief) (fiefs.Fief, error){approve, (*fiefs.Fief).Activate} {
		if f, err = step(&f); err != nil {
			t.Fatal(err)
		}
	}
	return &f
}

// TestOrderConfirmed checks which orders count as confirmed cancelled or
// filled for a revoked fief's hand-over: every state but working and
// partially filled.
func TestOrderConfirmed(t *testing.T) {
	t.Parallel()
	for _, state := range execution.OrderStates() {
		want := state != execution.OrderWorking && state != execution.OrderPartiallyFilled
		if got := orderIn(t, state).Confirmed(); got != want {
			t.Errorf("%s: Confirmed = %t; want %t", state, got, want)
		}
	}
}

// mustOrder returns a function that fails the test on a fill's error and
// returns the order it led to.
func mustOrder(t *testing.T) func(execution.Order, execution.FillBooking, error) *execution.Order {
	t.Helper()
	return func(o execution.Order, _ execution.FillBooking, err error) *execution.Order {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return &o
	}
}

// cancelled returns a function that fails the test on a cancel's error or on
// a breach it raises, and returns the order it led to.
func cancelled(t *testing.T) func(execution.Order, []fiefs.Breach, error) *execution.Order {
	t.Helper()
	return func(o execution.Order, breaches []fiefs.Breach, err error) *execution.Order {
		t.Helper()
		if err != nil || len(breaches) > 0 {
			t.Fatalf("cancel: %v, %v", breaches, err)
		}
		return &o
	}
}

// working returns the order of r's intent, working at the broker.
func working(t *testing.T, r *execution.Request) *execution.Order {
	t.Helper()
	i, err := execution.Submit(r, fiefWith(t, fiefs.ModeAutotrade))
	if err != nil {
		t.Fatal(err)
	}
	methods := intentMethods(t, fiefs.ModeAutotrade)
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
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d, fiefWith(t, fiefs.ModeAutotrade)))
		}, execution.ErrDecisionMismatch},
		{"reserving with no reservation named", func(t *testing.T) error {
			t.Helper()
			d := decision(t, execution.OutcomeAllow)
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d, fiefWith(t, fiefs.ModeAutotrade)))
		}, execution.ErrDecisionMismatch},
		{"reserving with a decision built by hand without a version", func(t *testing.T) error {
			t.Helper()
			d := execution.PolicyDecision{Outcome: execution.OutcomeAllow, Reservation: "res-1"}
			return errOf(intentIn(t, execution.StateSubmitted).Reserve(&d, fiefWith(t, fiefs.ModeAutotrade)))
		}, execution.ErrInvalidDecision},
		{"accepting an order for another quantity", func(t *testing.T) error {
			t.Helper()
			i := intentIn(t, execution.StateRouted)
			return errOf(i.Accept(&execution.Order{BrokerID: "b-1", Quantity: units(11), Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
		{"cancelling before acceptance on the broker's acceptance", func(t *testing.T) error {
			t.Helper()
			return errOf(intentIn(t, execution.StateRouted).CancelBeforeAccept(execution.EventBrokerAccept, confirms(0, "ref-0", 0)))
		}, execution.ErrTransition},
		{"auto-approving in approve_each", func(t *testing.T) error {
			t.Helper()
			i, _ := intentInMode(t, fiefs.ModeApproveEach, execution.StateReserved)
			return errOf(i.AutoApprove(fiefWith(t, fiefs.ModeApproveEach)))
		}, execution.ErrTransition},
		{"approving a manual intent with a passkey instead of placing it", func(t *testing.T) error {
			t.Helper()
			i, _ := intentInMode(t, fiefs.ModeManual, execution.StateAwaitingApproval)
			return errOf(approveNow(t)(i, fiefWith(t, fiefs.ModeManual)))
		}, execution.ErrTransition},
		{"accepting a manual intent's order at a broker", func(t *testing.T) error {
			t.Helper()
			i, _ := intentInMode(t, fiefs.ModeManual, execution.StateRouted)
			return errOf(i.Accept(&execution.Order{BrokerID: "b-1", Quantity: i.Quantity, Limit: i.Limit}))
		}, execution.ErrTransition},
		{"handing in an order for another quantity", func(t *testing.T) error {
			t.Helper()
			i, _ := intentInMode(t, fiefs.ModeManual, execution.StateRouted)
			return errOf(i.HandIn(&execution.Order{BrokerID: "import-1", Quantity: units(9), Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
		{"handing in an order with no ID", func(t *testing.T) error {
			t.Helper()
			i, _ := intentInMode(t, fiefs.ModeManual, execution.StateRouted)
			return errOf(i.HandIn(&execution.Order{Quantity: i.Quantity, Limit: i.Limit}))
		}, execution.ErrInvalidOrder},
		{"submitting in draft_only mode", func(t *testing.T) error {
			t.Helper()
			return errOf(execution.Submit(request(t), fiefWith(t, fiefs.ModeDraftOnly)))
		}, fiefs.ErrDraftOnly},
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
		{"no plain ID", func(r *execution.Request) { r.ID = "buy 1" }},
		{"no plain symbol", func(r *execution.Request) { r.Instrument.Symbol = "A\nB" }},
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
			if _, err := execution.Submit(r, fiefWith(t, fiefs.ModeAutotrade)); !errors.Is(err, execution.ErrInvalidIntent) {
				t.Fatalf("err = %v; want ErrInvalidIntent", err)
			}
		})
	}
}

// TestCheckInstrument checks that an intent names its instrument by a symbol OpenFief knows,
// or as the fief holds it.
func TestCheckInstrument(t *testing.T) {
	t.Parallel()
	holds := holding(t, fiefs.ModeAutotrade)
	for name, tt := range map[string]struct {
		known []string
		fief  *fiefs.Fief
		want  error
	}{
		"its symbol":              {known: []string{"TESTA"}, fief: fiefWith(t, fiefs.ModeAutotrade)},
		"one of its symbols":      {known: []string{"TESTB", "TESTA"}, fief: fiefWith(t, fiefs.ModeAutotrade)},
		"another symbol":          {known: []string{"TESTB", "testa", "TESTA.PL"}, fief: fiefWith(t, fiefs.ModeAutotrade), want: execution.ErrOtherSymbol},
		"nothing known":           {fief: fiefWith(t, fiefs.ModeAutotrade), want: execution.ErrNoSymbol},
		"held, and renamed since": {known: []string{"TESTB"}, fief: holds},
		"held, nothing known":     {fief: holds},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := request(t).CheckInstrument(tt.known, tt.fief)
			if !errors.Is(err, tt.want) || (tt.want != nil && !errors.Is(err, execution.ErrInvalidIntent)) {
				t.Errorf("err = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestToReserve checks what a buy asks the lease for (D-241): its units at its
// limit and the agent's fee estimate, which the lease raises to its fee
// schedule's fee and to which it adds the exit-fee reserve.
func TestToReserve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fee  string
	}{
		{"a buy", "5"},
		{"a buy with no fee", "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			i := intentIn(t, execution.StateSubmitted)
			got, err := i.ToReserve(pln(t, tt.fee))
			if err != nil || got.Instrument != instrument(t) || !got.Units.Equal(units(10)) || !got.Limit.Equal(pln(t, "100")) || !got.Fee.Equal(pln(t, tt.fee)) {
				t.Fatalf("ToReserve = %+v, %v; want 10 units at 100 with a fee of %s", got, err, tt.fee)
			}
		})
	}
}

// TestToReserveRefuses checks what a buy's reservation refuses: a negative
// fee allowance, one in another currency, and a buy's sale reservation.
func TestToReserveRefuses(t *testing.T) {
	t.Parallel()
	buy := intentIn(t, execution.StateSubmitted)
	if _, err := buy.ToReserve(pln(t, "-1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a negative fee allowance: err = %v; want ErrInvalidIntent", err)
	}
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buy.ToReserve(kernel.NewMoney(kernel.NewDecimal(1, 0), usd)); !isTransitionError[*kernel.CurrencyMismatchError](err) {
		t.Errorf("a fee allowance in another currency: err = %v; want a *kernel.CurrencyMismatchError", err)
	}
	if _, err := buy.ToReserveSale(pln(t, "1")); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("a buy's sale reservation: err = %v; want ErrInvalidIntent", err)
	}
}

// TestToReserveSale checks what the lease reserves for a sale (D-241): its fee
// allowance and the units it sells at its limit.
func TestToReserveSale(t *testing.T) {
	t.Parallel()
	r := request(t)
	r.Side = execution.SideSell
	sale, err := execution.Submit(r, fiefWith(t, fiefs.ModeAutotrade))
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

// brokerOrder is the broker's order for i, as its reports name it.
func brokerOrder(i *execution.Intent) *execution.Order {
	return &execution.Order{BrokerID: "b-1", Account: "acc-1", Quantity: i.Quantity, Limit: i.Limit}
}

// TestIntentFillWithNoOrder checks what a fill of an intent that has no order is
// (D-247): before the broker's acceptance it proves it, so the order starts and
// books it with no breach, one placed by hand too; after the broker's rejection
// it is booked past the order, for the reconciler; and for an intent never
// routed it is unexplained, with nothing booked.
func TestIntentFillWithNoOrder(t *testing.T) {
	t.Parallel()
	rejected, err := intentIn(t, execution.StateRouted).BrokerReject()
	if err != nil {
		t.Fatal(err)
	}
	past := []fiefs.Breach{fiefs.BreachPastOrder}
	tests := []struct {
		name        string
		intent      *execution.Intent
		state       execution.OrderState
		breaches    []fiefs.Breach
		unexplained bool
	}{
		{"before the acceptance", intentIn(t, execution.StateRouted), execution.OrderPartiallyFilled, nil, false},
		{"placed by hand, not handed in", handPlaced(t), execution.OrderPartiallyFilled, nil, false},
		{"after the rejection", &rejected, execution.OrderCancelled, past, false},
		{"submitted", intentIn(t, execution.StateSubmitted), "", nil, true},
		{"rejected by a rule", intentIn(t, execution.StateRejected), "", nil, true},
		{"reserved", intentIn(t, execution.StateReserved), "", nil, true},
		{"released before it was routed", intentIn(t, execution.StateReleased), "", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o, booking, err := tt.intent.Fill(brokerOrder(tt.intent), fill(t, 3, "100"))
			if err != nil {
				t.Fatal(err)
			}
			if booking.Unexplained != tt.unexplained || !slices.Equal(booking.Breaches, tt.breaches) || booking.Repeated {
				t.Errorf("booking = %+v; want breaches %v, unexplained %t", booking, tt.breaches, tt.unexplained)
			}
			if o.State != tt.state || o.Filled().IsZero() != tt.unexplained || o.ForReconciler != (tt.breaches != nil) {
				t.Errorf("order %s with %s filled, for the reconciler %t; want %s", o.State, o.Filled(), o.ForReconciler, tt.state)
			}
		})
	}
}

// handPlaced returns the request's intent, of a fief in manual mode, whose
// order the owner placed by hand and has not handed in.
func handPlaced(t *testing.T) *execution.Intent {
	t.Helper()
	i, ok := intentInMode(t, fiefs.ModeManual, execution.StateRouted)
	if !ok {
		t.Fatal("no routed intent in manual mode")
	}
	return i
}

// TestIntentFillRefuses checks that what is no fill of the intent stays an
// error, whatever its state: an invalid fill, or another order's.
func TestIntentFillRefuses(t *testing.T) {
	t.Parallel()
	for _, state := range []execution.State{execution.StateRouted, execution.StateReserved} {
		i, bad := intentIn(t, state), fill(t, 3, "100")
		bad.ID = ""
		if _, _, err := i.Fill(brokerOrder(i), bad); !errors.Is(err, execution.ErrInvalidFill) {
			t.Errorf("%s: a fill with no ID: err = %v; want ErrInvalidFill", state, err)
		}
	}
	i := intentIn(t, execution.StateRouted)
	other := brokerOrder(i)
	other.Quantity = units(1)
	if _, _, err := i.Fill(other, fill(t, 1, "100")); !errors.Is(err, execution.ErrInvalidOrder) {
		t.Errorf("another order's fill: err = %v; want ErrInvalidOrder", err)
	}
}

// TestAFillWithOtherFiguresIsNoRepeat checks that a booked fill's ID reported
// again with other units, cost or fee changes nothing and is told apart from a
// repeat, while the same figures written otherwise, or another time, are one.
func TestAFillWithOtherFiguresIsNoRepeat(t *testing.T) {
	t.Parallel()
	first := fill(t, 3, "100")
	o := cancelledAhead(t, first)
	for name, tt := range map[string]struct {
		change func(f *execution.Fill)
		other  bool
	}{
		"the same":              {change: func(*execution.Fill) {}},
		"the price rewritten":   {change: func(f *execution.Fill) { f.Price = pln(t, "100.00") }},
		"its total instead":     {change: func(f *execution.Fill) { f.Total = pln(t, "300") }},
		"another time":          {change: func(f *execution.Fill) { f.At = f.At.Add(time.Second) }},
		"other units":           {change: func(f *execution.Fill) { f.Quantity = units(2) }, other: true},
		"another price":         {change: func(f *execution.Fill) { f.Price = pln(t, "99") }, other: true},
		"another total":         {change: func(f *execution.Fill) { f.Total = pln(t, "299.99") }, other: true},
		"another fee":           {change: func(f *execution.Fill) { f.Fee = pln(t, "2") }, other: true},
		"a rebate":              {change: func(f *execution.Fill) { f.Fee = pln(t, "-1") }, other: true},
		"an unknown fill's fee": {change: func(f *execution.Fill) { f.ID, f.Fee = "exec-new", pln(t, "2") }},
	} {
		again := *first
		tt.change(&again)
		if got := o.Contradicts(&again); got != tt.other {
			t.Errorf("%s: contradicts the booked fill: %t, want %t", name, got, tt.other)
		}
		if again.ID != first.ID {
			continue
		}
		next, booking, err := o.Fill(&again)
		if err != nil || booking.Repeated == tt.other || booking.OtherFigures != tt.other || len(next.Fills) != 1 || !next.Fills[0].Price.Equal(first.Price) {
			t.Errorf("%s: %v, %+v, %d fills; want nothing changed, other figures: %t", name, err, booking, len(next.Fills), tt.other)
		}
	}
}
