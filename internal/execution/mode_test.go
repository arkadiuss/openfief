package execution_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// flatFee is a synthetic fee schedule, no broker's: 1 PLN an execution.
type flatFee struct{}

// Fee returns 1 PLN.
func (flatFee) Fee(_ kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	return kernel.NewMoney(kernel.NewDecimal(1, 0), price.Currency()), nil
}

// accountFor returns the connection of an account a fief in mode can have: none
// for manual, a trading connection for any other.
func accountFor(mode fiefs.Mode) fiefs.Connection {
	if mode == fiefs.ModeManual {
		return fiefs.ConnectionNone
	}
	return fiefs.ConnectionTrading
}

// fiefWith returns an active fief of a 5,000 PLN lease, fief-1, approved
// in mode.
func fiefWith(t *testing.T, mode fiefs.Mode) *fiefs.Fief {
	t.Helper()
	l, err := fiefs.NewLease(pln(t, "5000"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := fiefs.Propose("fief-1", l)
	if err != nil {
		t.Fatal(err)
	}
	if f, err = f.Approve(&fiefs.Terms{Approval: "passkey-0", Thesis: fiefs.ThesisVersion{Number: 1, SHA256: strings.Repeat("0a", 32)}, Account: "account-1", Connection: accountFor(mode), Mode: mode, DrawdownLimit: kernel.NewDecimal(50, 0)}); err != nil {
		t.Fatal(err)
	}
	if f, err = f.Activate(); err != nil {
		t.Fatal(err)
	}
	return &f
}

// TestManualIntentIsBookedFromAFillHandedIn drives a buy of a fief in manual
// mode, with no trading connection (D-235, D-249): it reserves, awaits the
// owner, who places its order by hand, and the order, handed in, starts
// working, its fill booked against the reservation as a routed order's is.
// Nothing here matches an import to the intent: that (D-291) isn't built yet.
func TestManualIntentIsBookedFromAFillHandedIn(t *testing.T) {
	t.Parallel()
	reserved, i := placedByHand(t)
	o, err := i.HandIn(&execution.Order{BrokerID: "import-7", Quantity: i.Quantity, Limit: i.Limit})
	if err != nil || o.State != execution.OrderWorking {
		t.Fatalf("HandIn = %s, %v", o.State, err)
	}
	booked := bookHandedIn(t, reserved, &o)
	if got := booked.Budget.Units(instrument(t)); !got.Equal(units(10)) || !booked.Budget.Usage().Cost.Equal(pln(t, "990")) {
		t.Errorf("after the fill: %s units at a cost of %s", got, booked.Budget.Usage().Cost)
	}
}

// bookHandedIn books a fill of all 10 units of the order o, handed in, at
// 99 PLN with a 1 PLN fee, to the order and to the fief f against
// reservation res-1, commits the order and releases the reservation.
func bookHandedIn(t *testing.T, f *fiefs.Fief, o *execution.Order) *fiefs.Fief {
	t.Helper()
	fill := &execution.Fill{ID: fillID(), Quantity: units(10), Price: pln(t, "99"), Fee: pln(t, "1")}
	filled, fb, err := o.Fill(fill)
	if err != nil || len(fb.Breaches) != 0 || filled.State != execution.OrderFilled {
		t.Fatalf("Fill = %s, %+v, %v", filled.State, fb, err)
	}
	p := &fiefs.Purchase{ID: fill.ID, Instrument: instrument(t), Units: fill.Quantity, Price: fill.Price, Cost: fill.Cost(), Fee: fill.Fee}
	booked, booking, err := f.Commit("res-1", p, flatFee{})
	if err != nil || booking.Breached() {
		t.Fatalf("Commit = %+v, %v", booking, err)
	}
	if _, err = filled.Commit(); err != nil {
		t.Fatal(err)
	}
	if booked, _, err = booked.Release("res-1"); err != nil {
		t.Fatal(err)
	}
	return &booked
}

// placedByHand returns a manual fief with a buy of the request's reserved,
// and its intent, which the owner placed by hand: routed.
func placedByHand(t *testing.T) (*fiefs.Fief, *execution.Intent) {
	t.Helper()
	f := fiefWith(t, fiefs.ModeManual)
	i, err := execution.Submit(request(t), f)
	if err != nil {
		t.Fatal(err)
	}
	buy, err := i.ToReserve(pln(t, "1"))
	if err != nil {
		t.Fatal(err)
	}
	reserved, err := f.Reserve("res-1", &buy, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	d := reservedDecision(t)
	for _, step := range []func(*execution.Intent) (execution.Intent, error){
		func(i *execution.Intent) (execution.Intent, error) { return i.Reserve(&d, f) },
		func(i *execution.Intent) (execution.Intent, error) { return i.AwaitApproval(f) },
		func(i *execution.Intent) (execution.Intent, error) { return i.PlaceByHand(f) },
	} {
		if i, err = step(&i); err != nil {
			t.Fatal(err)
		}
	}
	if i.State != execution.StateRouted {
		t.Fatalf("placed by hand: %s; want routed", i.State)
	}
	return &reserved, &i
}

// TestDraftOnlySubmitsNothing checks that a fief in draft_only mode submits
// no intent and reserves nothing (D-235, D-249).
func TestDraftOnlySubmitsNothing(t *testing.T) {
	t.Parallel()
	r := request(t)
	if _, err := execution.Submit(r, fiefWith(t, fiefs.ModeDraftOnly)); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("Submit: err = %v; want fiefs.ErrDraftOnly", err)
	}
	buy := fiefs.BuyReservation{Instrument: r.Instrument, Units: r.Quantity, Limit: r.Limit, Fee: pln(t, "1")}
	if _, err := fiefWith(t, fiefs.ModeDraftOnly).Reserve("res-1", &buy, flatFee{}); !errors.Is(err, fiefs.ErrDraftOnly) {
		t.Errorf("Reserve: err = %v; want ErrDraftOnly", err)
	}
}

// unrouted is a fief whose mode is now from, holding the reservation of the
// request's intent, which is in state, taken there under approve_each.
func unrouted(t *testing.T, from fiefs.Mode, state execution.State) (*fiefs.Fief, *execution.Intent) {
	t.Helper()
	i, ok := intentInMode(t, fiefs.ModeApproveEach, state)
	if !ok {
		t.Fatalf("no path to %s", state)
	}
	f := fiefWith(t, fiefs.ModeApproveEach)
	if state != execution.StateSubmitted {
		buy, err := i.ToReserve(pln(t, "1"))
		if err != nil {
			t.Fatal(err)
		}
		reserved, err := f.Reserve("res-1", &buy, flatFee{})
		if err != nil {
			t.Fatal(err)
		}
		f = &reserved
	}
	next, _, err := f.ChangeMode(from, accountFor(from), "passkey-1")
	if err != nil {
		t.Fatal(err)
	}
	return &next, i
}

// afterLowering is where lowering the mode to one leaves an intent, for every
// state but the ones it leaves alone. A raise leaves every state alone.
func afterLowering() map[fiefs.Mode]map[execution.State]execution.State {
	awaits := map[execution.State]execution.State{execution.StateReserved: execution.StateAwaitingApproval}
	return map[fiefs.Mode]map[execution.State]execution.State{
		fiefs.ModeApproveEach: awaits,
		fiefs.ModeManual:      awaits,
		fiefs.ModeDraftOnly: {
			execution.StateReserved:         execution.StateReleased,
			execution.StateAwaitingApproval: execution.StateReleased,
		},
	}
}

// TestChangeModeMovesUnroutedIntents checks every pair of modes against every
// state of an intent, in an active and in a suspended fief: a lowered mode
// takes effect at once on an intent not yet routed, releasing its reservation
// in draft_only, a raise moves nothing, and a routed intent and its
// reservation are never touched. A move out of manual is refused while the
// intent awaits the owner, who may have placed it by hand (D-269). What the change leaves is then routed only as
// the fief's new mode allows.
func TestChangeModeMovesUnroutedIntents(t *testing.T) {
	t.Parallel()
	for _, from := range fiefs.Modes() {
		for _, to := range fiefs.Modes() {
			t.Run(fmt.Sprintf("%s to %s", from, to), func(t *testing.T) {
				t.Parallel()
				for _, state := range []execution.State{execution.StateSubmitted, execution.StateReserved, execution.StateAwaitingApproval, execution.StateRouted} {
					t.Run(string(state), func(t *testing.T) {
						t.Parallel()
						checkModePair(t, from, to, state)
					})
				}
			})
		}
	}
}

// checkModePair changes a fief's mode, from first, to the mode to while its
// intent is in state, active and, unless that raises the mode, suspended.
func checkModePair(t *testing.T, from, to fiefs.Mode, state execution.State) {
	t.Helper()
	rank := map[fiefs.Mode]int{fiefs.ModeDraftOnly: 0, fiefs.ModeManual: 1, fiefs.ModeApproveEach: 2, fiefs.ModeAutotrade: 3}
	want := state
	if after, moves := afterLowering()[to][state]; moves && rank[to] < rank[from] {
		want = after
	}
	f, i := unrouted(t, from, state)
	if from == fiefs.ModeManual && to != from && state == execution.StateAwaitingApproval {
		if _, moved, err := execution.ChangeMode(f, to, accountFor(to), "passkey-2", []execution.Intent{*i}); !errors.Is(err, execution.ErrIntentWaits) || moved != nil {
			t.Fatalf("out of manual while the intent waits: %v, %v; want ErrIntentWaits", moved, err)
		}
		return
	}
	checkChangeMode(t, f, i, to, want)
	if rank[to] > rank[from] {
		return
	}
	suspended, err := f.Suspend(fiefs.SuspensionKill)
	if err != nil {
		t.Fatal(err)
	}
	checkChangeMode(t, &suspended, i, to, want)
}

// checkChangeMode changes the mode of f, whose one intent is i, to the mode
// to, and checks that the intent ends in want, with its reservation released
// only when the change released it, and then that it is routed only as f
// allows now.
func checkChangeMode(t *testing.T, f *fiefs.Fief, i *execution.Intent, to fiefs.Mode, want execution.State) {
	t.Helper()
	next, moved, err := execution.ChangeMode(f, to, accountFor(to), "passkey-2", []execution.Intent{*i})
	if err != nil || next.Mode != to || next.State != f.State {
		t.Fatalf("ChangeMode = %s in %s, %v; want %s in %s", next.Mode, next.State, err, to, f.State)
	}
	after := i
	if want != i.State {
		if len(moved) != 1 {
			t.Fatalf("%d intents moved; want 1", len(moved))
		}
		after = &moved[0]
	} else if len(moved) != 0 {
		t.Fatalf("moved %v; want none", moved)
	}
	if after.State != want {
		t.Errorf("the intent is %s; want %s", after.State, want)
	}
	held := i.State != execution.StateSubmitted && want != execution.StateReleased
	if _, ok := next.Budget.Reservation("res-1"); ok != held {
		t.Errorf("in %s the reservation is open: %t; want %t", want, ok, held)
	}
	checkRoutes(t, &next, after)
}

// checkRoutes checks which steps route the intent i with its fief f as it is
// now: those f's mode allows from i's state, and none while f isn't active.
func checkRoutes(t *testing.T, f *fiefs.Fief, i *execution.Intent) {
	t.Helper()
	steps := []struct {
		name  string
		step  func(*execution.Intent, *fiefs.Fief) (execution.Intent, error)
		from  execution.State
		modes []fiefs.Mode
		route execution.Route
	}{
		{"AutoApprove", (*execution.Intent).AutoApprove, execution.StateReserved, []fiefs.Mode{fiefs.ModeAutotrade}, execution.RouteBroker},
		{"Approve", approveNow(t), execution.StateAwaitingApproval, []fiefs.Mode{fiefs.ModeApproveEach, fiefs.ModeAutotrade}, execution.RouteBroker},
		{"PlaceByHand", (*execution.Intent).PlaceByHand, execution.StateAwaitingApproval, []fiefs.Mode{fiefs.ModeManual}, execution.RouteByHand},
	}
	for _, s := range steps {
		var want execution.Route
		if i.State == s.from && slices.Contains(s.modes, f.Mode) && f.State == fiefs.StateActive {
			want = s.route
		}
		got, err := s.step(i, f)
		if got.Route != want || (err == nil) != (want != "") {
			t.Errorf("%s of an intent %s under %s in %s: route %q, %v; want %q", s.name, i.State, f.Mode, f.State, got.Route, err, want)
		}
	}
}

// TestRoutingReadsTheModeNow checks that an intent reserved in autotrade isn't
// routed once the mode is lowered, even by a caller that kept the intent it
// had and skipped ChangeMode's transitions, and that no step takes a fief that
// isn't the intent's, is missing, or isn't active.
func TestRoutingReadsTheModeNow(t *testing.T) {
	t.Parallel()
	i := intentIn(t, execution.StateReserved)
	f := fiefWith(t, fiefs.ModeAutotrade)
	other := *f
	other.ID = "fief-2"
	suspended, err := f.Suspend(fiefs.SuspensionKill)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		fief *fiefs.Fief
		want error
	}{
		{"autotrade", f, nil},
		{"lowered to approve_each", fiefWith(t, fiefs.ModeApproveEach), execution.ErrTransition},
		{"lowered to manual", fiefWith(t, fiefs.ModeManual), execution.ErrTransition},
		{"lowered to draft_only", fiefWith(t, fiefs.ModeDraftOnly), execution.ErrTransition},
		{"suspended", &suspended, fiefs.ErrNotActive},
		{"another fief", &other, execution.ErrWrongFief},
		{"no fief", nil, execution.ErrWrongFief},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := i.AutoApprove(tt.fief); !errors.Is(err, tt.want) {
				t.Fatalf("AutoApprove: err = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestSubmitNeedsAnActiveFief checks that only an active fief's intents are
// accepted (D-239), and that a submitted one isn't reserved once the mode is
// lowered to draft_only, only rejected.
func TestSubmitNeedsAnActiveFief(t *testing.T) {
	t.Parallel()
	suspended, err := fiefWith(t, fiefs.ModeAutotrade).Suspend(fiefs.SuspensionKill)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := execution.Submit(request(t), &suspended); !errors.Is(err, fiefs.ErrNotActive) {
		t.Errorf("Submit to a suspended fief: err = %v; want ErrNotActive", err)
	}
	noMode := *fiefWith(t, fiefs.ModeAutotrade)
	noMode.Mode = "yolo"
	if _, err := execution.Submit(request(t), &noMode); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("Submit under an unknown mode: err = %v; want ErrInvalidIntent", err)
	}
	i := intentIn(t, execution.StateSubmitted)
	allow, deny := reservedDecision(t), decision(t, execution.OutcomeDeny, "fief.draft-only")
	if _, err := i.Reserve(&allow, fiefWith(t, fiefs.ModeDraftOnly)); !errors.Is(err, execution.ErrTransition) {
		t.Errorf("Reserve in draft_only: err = %v; want ErrTransition", err)
	}
	if got, err := i.Reject(&deny); err != nil || got.State != execution.StateRejected {
		t.Errorf("Reject = %s, %v; want rejected", got.State, err)
	}
}

// TestChangeModeRefuses checks what a change of mode refuses, changing
// nothing: a raise without the owner's approval, a lowering whose caller left
// out the intent of an open reservation, and an intent of another fief.
func TestChangeModeRefuses(t *testing.T) {
	t.Parallel()
	f, i := unrouted(t, fiefs.ModeApproveEach, execution.StateReserved)
	stranger := *i
	stranger.Fief = "fief-2"
	tests := []struct {
		name    string
		to      fiefs.Mode
		intents []execution.Intent
		want    error
	}{
		{"a raise with no approval", fiefs.ModeAutotrade, []execution.Intent{*i}, fiefs.ErrApprovalNeeded},
		{"a lowering that forgets the intent", fiefs.ModeManual, nil, execution.ErrIntentMissing},
		{"another fief's intent", fiefs.ModeManual, []execution.Intent{*i, stranger}, execution.ErrWrongFief},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, moved, err := execution.ChangeMode(f, tt.to, accountFor(tt.to), "", tt.intents); !errors.Is(err, tt.want) || moved != nil {
				t.Fatalf("ChangeMode = %v, %v; want %v", moved, err, tt.want)
			}
			if _, ok := f.Budget.Reservation("res-1"); !ok || f.Mode != fiefs.ModeApproveEach {
				t.Errorf("a refused change changed the fief: %s", f.Mode)
			}
		})
	}
}

// TestChangeModeLeavesTheSellAll checks that lowering a suspended fief's mode
// moves none of its sell-all's intents and keeps their reservations, since the
// mode doesn't apply to the owner's own action.
func TestChangeModeLeavesTheSellAll(t *testing.T) {
	t.Parallel()
	quotes := map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}}
	f, intents, _, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, fiefs.ConnectionNone, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	next, moved, err := execution.ChangeMode(&f, fiefs.ModeDraftOnly, fiefs.ConnectionNone, "", intents)
	if err != nil || moved != nil || next.Mode != fiefs.ModeDraftOnly {
		t.Fatalf("ChangeMode = %s, %v, %v; want draft_only and nothing moved", next.Mode, moved, err)
	}
	if _, ok := next.Budget.Reservation("sa-1/PLTEST000010"); !ok {
		t.Error("the sell-all's reservation was released")
	}
	if placed, err := intents[0].PlaceByHand(&next); err != nil || placed.State != execution.StateRouted {
		t.Errorf("PlaceByHand = %s, %v; want routed", placed.State, err)
	}
}

// TestLeavingManual checks that a fief leaves manual, up or down, only once no
// intent awaits the owner, who alone knows which were placed by hand (D-269):
// not while one waits, the agent's or a sell-all's, nor when the caller leaves
// out an open reservation's intent; placed by hand it no longer waits.
func TestLeavingManual(t *testing.T) {
	t.Parallel()
	quotes := map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}}
	selling, sales, _, err := execution.SellAll(holding(t, fiefs.ModeManual), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, fiefs.ConnectionNone, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	waiting, i := unrouted(t, fiefs.ModeManual, execution.StateAwaitingApproval)
	placed, order := placedByHand(t)
	tests := []struct {
		name    string
		fief    *fiefs.Fief
		to      fiefs.Mode
		intents []execution.Intent
		want    error
	}{
		{"up while one waits", waiting, fiefs.ModeApproveEach, []execution.Intent{*i}, execution.ErrIntentWaits},
		{"down while one waits", waiting, fiefs.ModeDraftOnly, []execution.Intent{*i}, execution.ErrIntentWaits},
		{"an intent left out", waiting, fiefs.ModeApproveEach, nil, execution.ErrIntentMissing},
		{"while a sell-all's waits", &selling, fiefs.ModeDraftOnly, sales, execution.ErrIntentWaits},
		{"staying in manual", waiting, fiefs.ModeManual, []execution.Intent{*i}, nil},
		{"once placed by hand", placed, fiefs.ModeApproveEach, []execution.Intent{*order}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, _, err := execution.ChangeMode(tt.fief, tt.to, accountFor(tt.to), "passkey-1", tt.intents); !errors.Is(err, tt.want) {
				t.Errorf("err = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestSellAllReturnsTheUnpriced checks that a holding with no price comes back
// for the owner to price, with no intent and nothing reserved (D-271).
func TestSellAllReturnsTheUnpriced(t *testing.T) {
	t.Parallel()
	next, intents, unpriced, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(3, 0)}, fiefs.ConnectionTrading, flatFee{})
	if err != nil || len(intents) != 0 || len(next.Budget.Reservations()) != 0 {
		t.Fatalf("SellAll = %v, %v; want no intent", intents, err)
	}
	if len(unpriced) != 1 || unpriced[0].Instrument != instrument(t) || unpriced[0].Units.Sign() <= 0 {
		t.Errorf("unpriced = %v; want the holding", unpriced)
	}
}

// TestHandInAfterTheModeChanged checks that an order placed by hand is handed
// in on its own route, though its fief's mode was raised since.
func TestHandInAfterTheModeChanged(t *testing.T) {
	t.Parallel()
	f, i := placedByHand(t)
	if _, _, err := execution.ChangeMode(f, fiefs.ModeAutotrade, fiefs.ConnectionTrading, "passkey-1", []execution.Intent{*i}); err != nil {
		t.Fatal(err)
	}
	order := &execution.Order{BrokerID: "import-7", Quantity: i.Quantity, Limit: i.Limit}
	if _, err := i.Accept(order); !errors.Is(err, execution.ErrTransition) {
		t.Errorf("Accept: err = %v; want ErrTransition", err)
	}
	if o, err := i.HandIn(order); err != nil || o.State != execution.OrderWorking {
		t.Errorf("HandIn = %s, %v; want working", o.State, err)
	}
}

// holding returns a fief, in mode, suspended by a kill, holding 10 units of
// TESTA bought at 100 PLN each before its mode was set.
func holding(t *testing.T, mode fiefs.Mode) *fiefs.Fief {
	t.Helper()
	f := fiefWith(t, fiefs.ModeApproveEach)
	steps := []func(fiefs.Fief) (fiefs.Fief, error){
		func(f fiefs.Fief) (fiefs.Fief, error) {
			return f.Reserve("b-1", &fiefs.BuyReservation{Instrument: instrument(t), Units: units(10), Limit: pln(t, "100"), Fee: pln(t, "1")}, flatFee{})
		},
		func(f fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.Commit("b-1", &fiefs.Purchase{ID: fillID(), Instrument: instrument(t), Units: units(10), Price: pln(t, "100"), Cost: pln(t, "1000"), Fee: pln(t, "1")}, flatFee{})
			return next, wrap("committing", err)
		},
		func(f fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.Release("b-1")
			return next, wrap("releasing", err)
		},
		func(f fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.ChangeMode(mode, accountFor(mode), "passkey-1")
			return next, wrap("changing the mode", err)
		},
		func(f fiefs.Fief) (fiefs.Fief, error) { return f.Suspend(fiefs.SuspensionKill) },
	}
	for _, step := range steps {
		next, err := step(*f)
		if err != nil {
			t.Fatal(err)
		}
		f = &next
	}
	return f
}

// TestSellAll checks the sale intents of the owner's sell-all (D-245): one
// complete exit of each holding, allowed by the owner's own confirmation. The
// fief's mode doesn't apply, since it is the owner's action: whatever the
// mode, the account's trading connection decides, routing each order with one
// and awaiting the owner, who places it by hand, with none. The fief is
// suspended, and the owner still places it.
func TestSellAll(t *testing.T) {
	t.Parallel()
	want := map[fiefs.Connection]execution.State{
		fiefs.ConnectionTrading: execution.StateRouted,
		fiefs.ConnectionNone:    execution.StateAwaitingApproval,
	}
	for _, mode := range fiefs.Modes() {
		for account, state := range want {
			t.Run(string(mode)+"/"+string(account), func(t *testing.T) {
				t.Parallel()
				checkSellAll(t, mode, account, state)
			})
		}
	}
}

// checkSellAll sells all of a suspended fief in mode, of an account with the
// connection account, and checks that its one intent is left in state want.
func checkSellAll(t *testing.T, mode fiefs.Mode, account fiefs.Connection, want execution.State) {
	t.Helper()
	quotes := map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}}
	next, intents, _, err := execution.SellAll(holding(t, mode), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, account, flatFee{})
	if err != nil || len(intents) != 1 {
		t.Fatalf("SellAll = %v, %v", intents, err)
	}
	checkSellAllIntent(t, &intents[0], want)
	checkSellAllStarts(t, &intents[0], &next)
	if _, ok := next.Budget.Reservation("sa-1/PLTEST000010"); !ok || next.State != fiefs.StateSuspended {
		t.Errorf("the fief: %s, reservations %v", next.State, next.Budget.Reservations())
	}
}

// TestSellAllRefuses checks that a sell-all without the owner's approval, or
// that doesn't say whether the account has a trading connection, makes no
// intent.
func TestSellAllRefuses(t *testing.T) {
	t.Parallel()
	quotes := map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}}
	if _, intents, _, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, fiefs.ConnectionTrading, flatFee{}); !errors.Is(err, fiefs.ErrApprovalNeeded) || intents != nil {
		t.Errorf("a sell-all with no approval: %v, %v; want ErrApprovalNeeded and no intent", intents, err)
	}
	if _, intents, _, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, "", flatFee{}); !errors.Is(err, fiefs.ErrUnknownConnection) || intents != nil {
		t.Errorf("a sell-all with no known connection: %v, %v; want ErrUnknownConnection and no intent", intents, err)
	}
}

// TestUnsoldOf checks what a sell-all's orders left unsold at the close
// (D-266): what a working or cancelled order hasn't sold, units its cancel
// confirmed filled counting as sold before they are reported, the whole of an
// intent with no order, and nothing of a filled order or an agent's intent.
func TestUnsoldOf(t *testing.T) {
	t.Parallel()
	intents := sellAllIntents(t)
	at := func(state execution.OrderState, confirmed int64, fills ...int64) execution.Order {
		o := execution.Order{Intent: intents[0].ID, Side: execution.SideSell, Quantity: units(10), Limit: pln(t, "90"), State: state, ConfirmedFilled: units(confirmed)}
		for _, n := range fills {
			o.Fills = append(o.Fills, *fill(t, n, "91"))
		}
		return o
	}
	tests := []struct {
		name   string
		orders []execution.Order
		want   int64
	}{
		{"no order", nil, 10},
		{"another intent's order", []execution.Order{{Intent: "intent-9", Quantity: units(10)}}, 10},
		{"working", []execution.Order{at(execution.OrderWorking, 0)}, 10},
		{"partially filled", []execution.Order{at(execution.OrderPartiallyFilled, 0, 3, 1)}, 6},
		{"cancelled with a fill still to be reported", []execution.Order{at(execution.OrderCancelled, 7, 4)}, 3},
		{"committed after a cancel", []execution.Order{at(execution.OrderCommitted, 4, 4)}, 6},
		{"filled", []execution.Order{at(execution.OrderFilled, 0, 10)}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := execution.UnsoldOf(append([]execution.Intent{*intentIn(t, execution.StateRouted)}, intents...), tt.orders)
			if tt.want == 0 {
				if len(got) != 0 {
					t.Fatalf("UnsoldOf = %v; want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Instrument != instrument(t) || !got[0].Units.Equal(units(tt.want)) {
				t.Fatalf("UnsoldOf = %v; want %d units", got, tt.want)
			}
		})
	}
}

// sellAllIntents returns the intents of a sell-all of 10 units of TESTA, routed.
func sellAllIntents(t *testing.T) []execution.Intent {
	t.Helper()
	quotes := map[ledger.Instrument]fiefs.Quote{instrument(t): {Price: pln(t, "100"), Basis: fiefs.QuoteSession}}
	_, intents, _, err := execution.SellAll(holding(t, fiefs.ModeAutotrade), &fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: kernel.NewDecimal(10, 0), Quotes: quotes}, fiefs.ConnectionTrading, flatFee{})
	if err != nil {
		t.Fatal(err)
	}
	return intents
}

// checkSellAllStarts checks that a sell-all's intent starts its order on its
// own path: the broker accepts a routed one, and one that awaits the owner is
// placed by hand and handed in, never approved onto a broker's route.
func checkSellAllStarts(t *testing.T, i *execution.Intent, f *fiefs.Fief) {
	t.Helper()
	order := &execution.Order{BrokerID: "b-1", Quantity: i.Quantity, Limit: i.Limit}
	start := (*execution.Intent).Accept
	if i.State == execution.StateAwaitingApproval {
		if _, err := approveNow(t)(i, f); !errors.Is(err, execution.ErrTransition) {
			t.Errorf("Approve: err = %v; want ErrTransition", err)
		}
		placed, err := i.PlaceByHand(f)
		if err != nil {
			t.Fatal(err)
		}
		i, start = &placed, (*execution.Intent).HandIn
	}
	if o, err := start(i, order); err != nil || o.State != execution.OrderWorking {
		t.Errorf("the order: %s, %v; want working", o.State, err)
	}
}

// checkSellAllIntent checks a sell-all's intent: a sale of the 10 units of
// TESTA at 90 PLN, in state want, allowed by the owner's sell-all and naming
// its reservation.
func checkSellAllIntent(t *testing.T, i *execution.Intent, want execution.State) {
	t.Helper()
	if i.Fief != "fief-1" || i.Origin != execution.OriginSellAll {
		t.Errorf("an intent of %s from %s; want fief-1's sell-all", i.Fief, i.Origin)
	}
	if i.State != want || i.Side != execution.SideSell {
		t.Errorf("a %s in %s; want a sale in %s", i.Side, i.State, want)
	}
	if !i.Quantity.Equal(units(10)) || !i.Limit.Equal(pln(t, "90")) {
		t.Errorf("%s units at %s; want 10 at 90 PLN", i.Quantity, i.Limit)
	}
	d := i.Decision
	if d.Outcome != execution.OutcomeAllow || !slices.Equal(d.Rules, []execution.RuleID{execution.SellAllRule}) || d.Reservation != "sa-1/PLTEST000010" {
		t.Errorf("decision %+v; want the owner's sell-all naming its reservation", d)
	}
}

// wrap names what failed, for an error of what, or returns nil.
func wrap(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// TestCancelWithNothingFilled checks that an order cancelled with nothing filled
// ends in its reservation released, not in a commit (D-249): the commit is
// refused, its intent is released, and its whole reservation with it. An order
// killed before the broker accepted it ends the same way.
func TestCancelWithNothingFilled(t *testing.T) {
	t.Parallel()
	for name, cancelled := range map[string]func(t *testing.T, i *execution.Intent) execution.Order{
		"cancelled working": func(t *testing.T, i *execution.Intent) execution.Order {
			t.Helper()
			o, err := i.HandIn(brokerOrder(i))
			if err != nil {
				t.Fatal(err)
			}
			return confirmedCancel(t)(o.Kill(confirms(0, "ref-0", 0)))
		},
		"killed before its order was accepted": func(t *testing.T, i *execution.Intent) execution.Order {
			t.Helper()
			o, err := i.CancelBeforeAccept(execution.EventKill, confirms(0, "ref-0", 0))
			if err != nil {
				t.Fatal(err)
			}
			return o
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, i := placedByHand(t)
			o := cancelled(t, i)
			checkNothingFilled(t, f, i, &o)
			checkFilledAfterAll(t, &o)
		})
	}
}

// checkNothingFilled checks that o, i's order cancelled with nothing filled, is
// not committed but releases i, and the whole of its reservation in f.
func checkNothingFilled(t *testing.T, f *fiefs.Fief, i *execution.Intent, o *execution.Order) {
	t.Helper()
	if _, err := o.Commit(); !errors.Is(err, execution.ErrNothingFilled) {
		t.Errorf("Commit: err = %v; want ErrNothingFilled", err)
	}
	ended, err := i.ReleaseCancelled(o)
	if err != nil || ended.State != execution.StateReleased || !o.Confirmed() {
		t.Fatalf("ReleaseCancelled = %s, %v; want released", ended.State, err)
	}
	unfilled := o.Unfilled()
	freed, _, err := f.ReleaseUnfilled("res-1", &unfilled)
	if err != nil {
		t.Fatal(err)
	}
	if freed, _, err = freed.Release("res-1"); err != nil || !freed.Budget.Used().IsZero() {
		t.Errorf("used = %s, %v; want nothing", freed.Budget.Used(), err)
	}
}

// confirmedCancel returns the order of a cancel's confirmation that raised no breach.
func confirmedCancel(t *testing.T) func(execution.Order, []fiefs.Breach, error) execution.Order {
	t.Helper()
	return func(o execution.Order, breaches []fiefs.Breach, err error) execution.Order {
		t.Helper()
		if err != nil || len(breaches) != 0 {
			t.Fatalf("the cancel: %v, %v", breaches, err)
		}
		return o
	}
}

// checkFilledAfterAll checks that o, which the broker said filled nothing, still
// takes a fill, past the order, and is then committed as any filled part is.
func checkFilledAfterAll(t *testing.T, o *execution.Order) {
	t.Helper()
	late, booking, err := o.Fill(fill(t, 1, "100"))
	if err != nil || !slices.Equal(booking.Breaches, []fiefs.Breach{fiefs.BreachPastOrder}) || !late.ForReconciler {
		t.Fatalf("a fill after all: %v, %v; want past_order", booking.Breaches, err)
	}
	if committed, err := late.Commit(); err != nil || committed.State != execution.OrderCommitted {
		t.Errorf("Commit = %s, %v; want committed", committed.State, err)
	}
}

// TestReleaseCancelledRefuses checks that only a cancelled order of the intent
// that filled nothing, and has nothing the broker confirmed left to report,
// releases it.
func TestReleaseCancelledRefuses(t *testing.T) {
	t.Parallel()
	_, i := placedByHand(t)
	nothing := execution.Order{Intent: i.ID, State: execution.OrderCancelled, Quantity: i.Quantity, Limit: i.Limit}
	with := func(change func(o *execution.Order)) *execution.Order {
		o := nothing
		change(&o)
		return &o
	}
	for name, tt := range map[string]struct {
		order *execution.Order
		want  error
	}{
		"another intent's order": {with(func(o *execution.Order) { o.Intent = "i-other" }), execution.ErrInvalidOrder},
		"a working order":        {with(func(o *execution.Order) { o.State = execution.OrderWorking }), execution.ErrInvalidOrder},
		"some of it filled":      {with(func(o *execution.Order) { o.Fills = []execution.Fill{*fill(t, 1, "100")} }), execution.ErrInvalidOrder},
		"a fill pending":         {with(func(o *execution.Order) { o.ConfirmedFilled = units(1) }), execution.ErrFillsPending},
	} {
		if _, err := i.ReleaseCancelled(tt.order); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v; want %v", name, err, tt.want)
		}
	}
}
