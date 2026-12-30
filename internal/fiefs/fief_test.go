package fiefs_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// fiefIn returns a fief with a 5,000 PLN lease brought to state along D-239's
// edges.
func fiefIn(t *testing.T, state fiefs.State) *fiefs.Fief {
	t.Helper()
	f, err := fiefs.Propose("fief-1", lease(t, "5000"))
	if err != nil {
		t.Fatal(err)
	}
	steps := map[fiefs.State][]fiefs.Event{
		fiefs.StateProposed:  nil,
		fiefs.StateApproved:  {fiefs.EventApprove},
		fiefs.StateActive:    {fiefs.EventApprove, fiefs.EventActivate},
		fiefs.StateSuspended: {fiefs.EventApprove, fiefs.EventActivate, fiefs.EventSuspend},
		fiefs.StateRevoked:   {fiefs.EventApprove, fiefs.EventActivate, fiefs.EventRevoke},
		fiefs.StateClosed:    {fiefs.EventWithdraw},
	}
	for _, event := range steps[state] {
		if f, err = fiefMethods(t)[event](&f); err != nil {
			t.Fatalf("bringing a fief to %s: %v", state, err)
		}
	}
	return &f
}

// fiefMethods maps each event of D-239 to the Fief method that applies it.
func fiefMethods(t *testing.T) map[fiefs.Event]func(*fiefs.Fief) (fiefs.Fief, error) {
	t.Helper()
	return map[fiefs.Event]func(*fiefs.Fief) (fiefs.Fief, error){
		fiefs.EventApprove: func(f *fiefs.Fief) (fiefs.Fief, error) {
			return f.Approve(&fiefs.Terms{Approval: "passkey-0", Thesis: thesisText(), Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(50, 0)})
		},
		fiefs.EventReject:       (*fiefs.Fief).Reject,
		fiefs.EventWithdraw:     (*fiefs.Fief).Withdraw,
		fiefs.EventActivate:     (*fiefs.Fief).Activate,
		fiefs.EventExpire:       (*fiefs.Fief).Expire,
		fiefs.EventVoidApproval: func(f *fiefs.Fief) (fiefs.Fief, error) { return f.VoidApproval(fiefs.VoidingKill) },
		fiefs.EventChangeLease: func(f *fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.ChangeLease(lease(t, "6000"), "passkey-1", worth(t, "5000"))
			if err != nil {
				return fiefs.Fief{}, fmt.Errorf("changing the lease: %w", err)
			}
			return next, nil
		},
		fiefs.EventChangeMode: func(f *fiefs.Fief) (fiefs.Fief, error) {
			next, _, err := f.ChangeMode(fiefs.ModeDraftOnly, fiefs.ConnectionTrading, "")
			if err != nil {
				return fiefs.Fief{}, fmt.Errorf("changing the mode: %w", err)
			}
			return next, nil
		},
		fiefs.EventChangeSettings: func(f *fiefs.Fief) (fiefs.Fief, error) {
			to := sweeping(40)
			next, _, err := f.ChangeSettings(&to, "", worth(t, "5000"))
			if err != nil {
				return fiefs.Fief{}, fmt.Errorf("changing the settings: %w", err)
			}
			return next, nil
		},
		fiefs.EventSuspend: func(f *fiefs.Fief) (fiefs.Fief, error) { return f.Suspend(fiefs.SuspensionReconciliation) },
		fiefs.EventReapprove: func(f *fiefs.Fief) (fiefs.Fief, error) {
			return f.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), nil)
		},
		fiefs.EventRevoke: func(f *fiefs.Fief) (fiefs.Fief, error) { return f.Revoke(owner(t)) },
		fiefs.EventClose:  func(f *fiefs.Fief) (fiefs.Fief, error) { return f.Close(owner(t)) },
	}
}

// TestFiefMethodsFollowD239 exercises every edge of D-239's diagram through the
// Fief method that takes it, and checks that the same method is refused in
// every state the diagram draws no such edge from.
func TestFiefMethodsFollowD239(t *testing.T) {
	t.Parallel()
	for _, from := range fiefs.States() {
		for _, event := range fiefs.Events() {
			t.Run(string(from)+"/"+string(event), func(t *testing.T) {
				t.Parallel()
				checkFiefMethod(t, from, event)
			})
		}
	}
}

// checkFiefMethod applies event's method to a fief in state from and checks
// the outcome against D-239.
func checkFiefMethod(t *testing.T, from fiefs.State, event fiefs.Event) {
	t.Helper()
	got, err := fiefMethods(t)[event](fiefIn(t, from))
	want, allowed := d239()[from][event]
	if !allowed {
		if !errors.Is(err, fiefs.ErrTransition) {
			t.Fatalf("err = %v; want ErrTransition", err)
		}
		return
	}
	if err != nil || got.State != want {
		t.Fatalf("state = %q, err = %v; want %q", got.State, err, want)
	}
	if (got.Suspension != "") != (want == fiefs.StateSuspended) {
		t.Errorf("suspension = %q in state %s", got.Suspension, got.State)
	}
}

// TestVoidApproval checks that a kill and the removal of the approving passkey
// each return an approved fief to proposed as it was before that approval, apart
// from its account and the reason, which is recorded until it leaves proposed (D-239): its lease
// stays, and its mode, gains, ceiling and drawdown limit are gone. It can't be
// activated without a new approval, whose own terms then hold.
func TestVoidApproval(t *testing.T) {
	t.Parallel()
	for _, why := range fiefs.Voidings() {
		t.Run(string(why), func(t *testing.T) {
			t.Parallel()
			proposed := fiefIn(t, fiefs.StateProposed)
			first := then(t)(proposed.Approve(&fiefs.Terms{
				Approval: "passkey-0", Thesis: thesisText(), Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeAutotrade,
				Gains: fiefs.GainsCompound, Ceiling: pln(t, "9000"), DrawdownLimit: percent(50),
			}))
			voided := then(t)(first.VoidApproval(why))
			want := *proposed
			want.Voided, want.Account = why, "account-1"
			if !reflect.DeepEqual(*voided, want) {
				t.Errorf("voided = %+v; want %+v", *voided, want)
			}
			if _, err := voided.Activate(); !errors.Is(err, fiefs.ErrTransition) {
				t.Errorf("activating it: err = %v; want ErrTransition", err)
			}
			terms := fiefs.Terms{Approval: "passkey-1", Thesis: thesisText(), Account: "account-1", Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeDraftOnly, DrawdownLimit: percent(10)}
			again, fresh := then(t)(voided.Approve(&terms)), then(t)(proposed.Approve(&terms))
			if !reflect.DeepEqual(again, fresh) {
				t.Errorf("approved again = %+v; want %+v, as if approved once", again, fresh)
			}
		})
	}
}

// TestFiefGuards checks what an edge or an operation needs of the fief beyond
// its state.
func TestFiefGuards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(t *testing.T) error
		want error
	}{
		{"voiding an approval for an unknown cause", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateApproved).VoidApproval("boredom"))
		}, fiefs.ErrInvalidFief},
		{"closing an active fief with a reservation", func(t *testing.T) error {
			t.Helper()
			f := reserved(t, fiefIn(t, fiefs.StateActive), "10")
			return errOf(f.Close(owner(t)))
		}, fiefs.ErrNotSettled},
		{"closing a suspended fief with holdings", func(t *testing.T) error {
			t.Helper()
			f := fiefIn(t, fiefs.StateActive)
			f.Budget = buy(t, &f.Budget, 1, "100", "0")
			s, err := f.Suspend(fiefs.SuspensionDrawdownLimit)
			if err != nil {
				t.Fatal(err)
			}
			return errOf(s.Close(owner(t)))
		}, fiefs.ErrNotSettled},
		{"reserving in a suspended fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateSuspended).Reserve("i-1", notional(t, "10"), noFees()))
		}, fiefs.ErrNotActive},
		{"reserving in an approved fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateApproved).Reserve("i-1", notional(t, "10"), noFees()))
		}, fiefs.ErrNotActive},
		{"committing a fill to a proposed fief", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateProposed).Commit("i-1", purchase(t, 1, "1", "0"), minFee()))
		}, fiefs.ErrBudgetClosed},
		{"reserving a sale in a revoked fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateRevoked).ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
		}, fiefs.ErrNotActive},
		{"reserving a sale in a suspended fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateSuspended).ReserveSale("s-1", saleReservation(t, 1, "100", "1"), noFees()))
		}, fiefs.ErrNotActive},
		{"handing over an active fief's holdings", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateActive).HandOver(handOverAt(), nil))
		}, fiefs.ErrBudgetClosed},
		{"handing over while a reservation is open", func(t *testing.T) error {
			t.Helper()
			f, err := reserved(t, fiefIn(t, fiefs.StateActive), "10").Revoke(owner(t))
			if err != nil {
				t.Fatal(err)
			}
			return errOf2(f.HandOver(handOverAt(), []fiefs.BrokerOrder{order(true)}))
		}, fiefs.ErrNotSettled},
		{"handing over while an order is not confirmed cancelled or filled", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateRevoked).HandOver(handOverAt(), []fiefs.BrokerOrder{order(true), order(false)}))
		}, fiefs.ErrNotSettled},
		{"handing over at no time", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateRevoked).HandOver(time.Time{}, nil))
		}, fiefs.ErrInvalidFief},
		{"topping up a revoked fief", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateRevoked).TopUp(pln(t, "10"), worth(t, "5000")))
		}, fiefs.ErrBudgetClosed},
		{"releasing in a closed fief", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateClosed).Release("i-1"))
		}, fiefs.ErrBudgetClosed},
		{"suspending for no known cause", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateActive).Suspend("bored"))
		}, fiefs.ErrInvalidFief},
		{"changing a lease with no passkey approval", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateActive).ChangeLease(lease(t, "6000"), "", worth(t, "5000")))
		}, fiefs.ErrApprovalNeeded},
		{"lowering an active fief's lease below its usage (D-238)", func(t *testing.T) error {
			t.Helper()
			f := reserved(t, fiefIn(t, fiefs.StateActive), "3000")
			return errOf2(f.ChangeLease(lease(t, "2000"), "passkey-1", worth(t, "5000")))
		}, fiefs.ErrNotAvailable},
		{"proposing a fief with no ID", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefs.Propose("", lease(t, "1")))
		}, fiefs.ErrInvalidFief},
		{"proposing a fief with no lease", func(*testing.T) error {
			return errOf(fiefs.Propose("fief-1", fiefs.Lease{}))
		}, fiefs.ErrInvalidLease},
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

// reserved returns f with amount PLN reserved for intent i-1.
func reserved(t *testing.T, f *fiefs.Fief, amount string) *fiefs.Fief {
	t.Helper()
	out, err := f.Reserve("i-1", notional(t, amount), noFees())
	if err != nil {
		t.Fatal(err)
	}
	return &out
}

// TestSuspendedFiefStillBooksTheBroker checks that a suspended fief books the
// fills and cancellations of orders still at the broker, as D-239's suspended
// state cancels working orders and keeps holdings, and that a sale reserved
// before the suspension exits its holdings so that it can close.
func TestSuspendedFiefStillBooksTheBroker(t *testing.T) {
	t.Parallel()
	f := then(t)(fiefIn(t, fiefs.StateActive).Reserve("i-1", buyReservation(t, 10, "100", "0"), noFees()))
	f = booked(t)(f.Commit("i-1", purchase(t, 3, "300", "1"), minFee()))
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 3, "100", "1"), noFees()))
	f = then(t)(f.Suspend(fiefs.SuspensionKill))
	s, released, err := f.Release("i-1")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "released", released.Notional, pln(t, "699"))
	s, booking, err := s.Sell("s-1", sale(t, 3, "300", "350", "1"), noFees())
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "swept", booking.Swept, pln(t, "48"))
	s = *then(t)(s.Release("s-1"))
	if s, err = s.Close(owner(t)); err != nil || s.State != fiefs.StateClosed {
		t.Fatalf("Close = %q, %v; want closed", s.State, err)
	}
}

// TestFiefSuspendsOnABreach checks that a fill that raises a breach is booked
// and suspends an active fief, for a lease breach when its cost passes its
// reservation, not when only a fee the schedule explains does (D-247), and for a reconciliation mismatch when it is past its limit,
// the mismatch taking precedence when one fill raises both, while a suspended
// or revoked fief stays as it is.
func TestFiefSuspendsOnABreach(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		from      fiefs.State
		fill      func(t *testing.T) *fiefs.Purchase
		wantState fiefs.State
		wantWhy   fiefs.Suspension
	}{
		{"a fill within its reservation", fiefs.StateActive, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			return purchase(t, 1, "99", "1")
		}, fiefs.StateActive, ""},
		{"a fill whose cost passes its reservation", fiefs.StateActive, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			return purchase(t, 1, "101", "0")
		}, fiefs.StateSuspended, fiefs.SuspensionLeaseBreach},
		{"a fill past its reservation by its fee alone", fiefs.StateActive, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			return purchase(t, 1, "100", "1")
		}, fiefs.StateActive, ""},
		{"a fill the caller found past its limit", fiefs.StateActive, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			p := purchase(t, 1, "10", "0")
			p.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
			return p
		}, fiefs.StateSuspended, fiefs.SuspensionReconciliation},
		{"a fill past its limit and its reservation", fiefs.StateActive, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			p := purchase(t, 1, "101", "1")
			p.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
			return p
		}, fiefs.StateSuspended, fiefs.SuspensionReconciliation},
		{"a breach in a fief already suspended", fiefs.StateSuspended, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			return purchase(t, 1, "100", "1")
		}, fiefs.StateSuspended, fiefs.SuspensionKill},
		{"a breach in a revoked fief", fiefs.StateRevoked, func(t *testing.T) *fiefs.Purchase {
			t.Helper()
			return purchase(t, 1, "100", "1")
		}, fiefs.StateRevoked, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, booking, err := reservedIn(t, tt.from).Commit("i-1", tt.fill(t), minFee())
			if err != nil {
				t.Fatal(err)
			}
			if got.State != tt.wantState || got.Suspension != tt.wantWhy {
				t.Errorf("state %s (%q); want %s (%q)", got.State, got.Suspension, tt.wantState, tt.wantWhy)
			}
			if booking.Breached() != (tt.name != "a fill within its reservation") {
				t.Errorf("breaches = %v", booking.Breaches)
			}
			if got.Budget.Usage().Cost.IsZero() {
				t.Error("the fill was not booked")
			}
		})
	}
}

// reservedIn returns a fief with 100 PLN reserved for i-1 while it was
// active, then brought to state: active, suspended by a kill, or revoked.
func reservedIn(t *testing.T, state fiefs.State) *fiefs.Fief {
	t.Helper()
	f := reserved(t, fiefIn(t, fiefs.StateActive), "100")
	if state == fiefs.StateSuspended {
		return then(t)(f.Suspend(fiefs.SuspensionKill))
	}
	if state == fiefs.StateRevoked {
		return then(t)(f.Revoke(owner(t)))
	}
	return f
}

// TestRevokedFiefHandsOver checks D-239's revoked fief: fills of orders still
// at the broker, a sale's included, are booked, and a fill the cancel
// confirmed but the broker reports after it is booked against what stays
// reserved, with no breach. Once every order is confirmed cancelled or filled
// and no reservation is left, its holdings pass to the owner at the time
// given, nothing more is booked to it, and handing over again changes nothing.
func TestRevokedFiefHandsOver(t *testing.T) {
	t.Parallel()
	f, late := revokedAwaitingALateFill(t)
	confirmed := []fiefs.BrokerOrder{order(true), order(true)}
	if _, _, err := f.HandOver(handOverAt(), confirmed); !errors.Is(err, fiefs.ErrNotSettled) {
		t.Fatalf("handing over before the confirmed fill is booked: err = %v; want ErrNotSettled", err)
	}
	next, booking, err := f.Commit("i-1", late, minFee())
	if err != nil || booking.Breached() {
		t.Fatalf("the late fill: %v, %v", booking.Breaches, err)
	}
	f = then(t)(next.Release("i-1"))
	handed, held, err := f.HandOver(handOverAt(), confirmed)
	if err != nil {
		t.Fatal(err)
	}
	checkHandedOver(t, &handed, &held)
	checkNothingAfterHandOver(t, &handed, late)
}

// revokedAwaitingALateFill returns a revoked fief whose buy's cancel
// confirmed 3 of its 5 units filled when only 2 were reported, its unfilled
// part released, and the fill of the third unit, still to be reported.
func revokedAwaitingALateFill(t *testing.T) (*fiefs.Fief, *fiefs.Purchase) {
	t.Helper()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buy(t, &f.Budget, 10, "1000", "0")
	f = then(t)(f.Reserve("i-1", buyReservation(t, 5, "100", "1"), noFees()))
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 4, "100", "1"), noFees()))
	f = then(t)(f.Revoke(owner(t)))
	f = booked(t)(f.Commit("i-1", purchase(t, 2, "200", "1"), minFee()))
	f = booked(t)(f.Sell("s-1", sale(t, 4, "400", "420", "1"), noFees()))
	f = then(t)(f.ReleaseUnfilled("i-1", &fiefs.Unfilled{Units: units(2), Notional: pln(t, "200")}))
	f = then(t)(f.Release("s-1"))
	return f, purchase(t, 1, "100", "0")
}

// checkHandedOver checks a hand-over of 9 units that cost 900 PLN.
func checkHandedOver(t *testing.T, handed *fiefs.Fief, held *fiefs.Holdings) {
	t.Helper()
	if !held.Units[testa(t)].Equal(units(9)) || len(held.Units) != 1 {
		t.Errorf("handed over %v; want 9 units of TESTA", held.Units)
	}
	equalMoney(t, "cost handed over", held.Cost, pln(t, "900"))
	if handed.State != fiefs.StateRevoked || !handed.HandedOverAt.Equal(handOverAt()) || !handed.Budget.Usage().Cost.IsZero() || len(handed.Budget.Holdings()) != 0 {
		t.Errorf("after the hand-over: %s, handed over at %s, holdings %v", handed.State, handed.HandedOverAt, handed.Budget.Holdings())
	}
}

// checkNothingAfterHandOver checks that a handed-over fief takes no new fill,
// which comes back as outside it, and no release, that late, already booked, changes nothing, and that handing
// over again returns the first hand-over.
func checkNothingAfterHandOver(t *testing.T, handed *fiefs.Fief, late *fiefs.Purchase) {
	t.Helper()
	if err := errOf2(handed.Release("i-1")); !errors.Is(err, fiefs.ErrBudgetClosed) {
		t.Errorf("a release after the hand-over: err = %v; want ErrBudgetClosed", err)
	}
	checkOutside(t, handed)
	if _, booking, err := handed.Commit("i-1", late, minFee()); err != nil || !booking.Repeated {
		t.Errorf("a repeated fill after the hand-over: %v, repeated %t; want nothing changed", err, booking.Repeated)
	}
	again, held, err := handed.HandOver(handOverAt().Add(time.Hour), nil)
	if err != nil || !again.HandedOverAt.Equal(handOverAt()) || !held.Cost.Equal(handed.HandedOver.Cost) || !held.Units[testa(t)].Equal(units(9)) {
		t.Errorf("handing over again: %v, at %s, %v; want the first hand-over unchanged", err, again.HandedOverAt, held)
	}
}

// checkOutside checks that a fief that is over takes no fill, a buy's or a
// sale's: each comes back as outside it, with the breaches the caller found and
// no error, the same when reported again, and leaves the fief as it was. One
// that is no fill at all is still refused.
func checkOutside(t *testing.T, over *fiefs.Fief) {
	t.Helper()
	p, s := purchase(t, 1, "1", "0"), sale(t, 1, "0", "5", "1")
	p.Breaches = []fiefs.Breach{fiefs.BreachPastOrder}
	for name, book := range map[string]func() (fiefs.Fief, fiefs.Booking, error){
		"a buy's":       func() (fiefs.Fief, fiefs.Booking, error) { return over.Commit("i-1", p, minFee()) },
		"a buy's again": func() (fiefs.Fief, fiefs.Booking, error) { return over.Commit("i-1", p, minFee()) },
		"a sale's":      func() (fiefs.Fief, fiefs.Booking, error) { return over.Sell("s-1", s, minFee()) },
	} {
		next, booking, err := book()
		if err != nil || !booking.OutsideFief || booking.Repeated || booking.Breached() != (name != "a sale's") {
			t.Errorf("%s fill: %+v, %v; want it outside the fief", name, booking, err)
		}
		if !reflect.DeepEqual(&next, over) {
			t.Errorf("%s fill changed the fief", name)
		}
	}
	p.ID = ""
	if err := errOf2(over.Commit("i-1", p, minFee())); !errors.Is(err, fiefs.ErrInvalidFill) {
		t.Errorf("a fill with no ID: err = %v; want ErrInvalidFill", err)
	}
}

// TestClosedFiefTakesNoFill checks that a closed fief's late fill comes back as
// outside it (D-247).
func TestClosedFiefTakesNoFill(t *testing.T) {
	t.Parallel()
	checkOutside(t, fiefIn(t, fiefs.StateClosed))
}

// TestFillAfterItsReservationIsReleased checks that a fill the broker reports
// once its reservation is released, as after its order's commit, is booked to
// the fief with past_reservation (D-247), and suspends it if it is active, a
// buy's and a sale's alike; one the caller found past its order suspends it for
// a reconciliation mismatch. Reported again, it changes nothing.
func TestFillAfterItsReservationIsReleased(t *testing.T) {
	t.Parallel()
	bring := map[fiefs.State]func(f *fiefs.Fief) *fiefs.Fief{
		fiefs.StateActive:    func(f *fiefs.Fief) *fiefs.Fief { return f },
		fiefs.StateSuspended: func(f *fiefs.Fief) *fiefs.Fief { return then(t)(f.Suspend(fiefs.SuspensionKill)) },
		fiefs.StateRevoked:   func(f *fiefs.Fief) *fiefs.Fief { return then(t)(f.Revoke(owner(t))) },
	}
	for from, to := range bring {
		t.Run(string(from), func(t *testing.T) {
			t.Parallel()
			f := fiefIn(t, fiefs.StateActive)
			f.Budget = buy(t, &f.Budget, 10, "1000", "0")
			f = then(t)(reserved(t, f, "100").Release("i-1"))
			f = to(f)
			want := map[fiefs.State]fiefs.State{fiefs.StateActive: fiefs.StateSuspended}[from]
			if want == "" {
				want = from
			}
			checkUnreserved(t, f, want)
		})
	}
}

// checkUnreserved books a buy's fill of 2 units and a sale's of 4 to f, which
// holds 10 units that cost 1,000 PLN and no reservation, and checks that each is
// booked, and leaves the fief in state want.
func checkUnreserved(t *testing.T, f *fiefs.Fief, want fiefs.State) {
	t.Helper()
	bought := purchase(t, 2, "200", "1")
	b, asBought, err := f.Commit("i-1", bought, minFee())
	checkPastReservation(t, &b, &asBought, err, want)
	equalMoney(t, "cost after the buy", b.Budget.Usage().Cost, pln(t, "1200"))
	equalMoney(t, "shortfall after the buy", b.Budget.Usage().Shortfall, pln(t, "1"))
	again, booking, err := b.Commit("i-1", bought, minFee())
	if err != nil || !booking.Repeated || len(again.Breaches) != len(b.Breaches) {
		t.Errorf("the fill again: %+v, %v; want nothing changed", booking, err)
	}
	sold := sale(t, 4, "400", "420", "1")
	sold.Breaches = []fiefs.Breach{fiefs.BreachPastOrder}
	s, asSold, err := f.Sell("s-1", sold, minFee())
	checkPastReservation(t, &s, &asSold, err, want)
	equalMoney(t, "cost after the sale", s.Budget.Usage().Cost, pln(t, "600"))
	if !s.Budget.Units(testa(t)).Equal(units(6)) {
		t.Errorf("%s units left; want 6", s.Budget.Units(testa(t)))
	}
	if f.State == fiefs.StateActive && s.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("past its order: suspended for %s; want a reconciliation mismatch", s.Suspension)
	}
}

// checkPastReservation checks that a fill was booked to f, in state want, with
// past_reservation, on the fief's history too.
func checkPastReservation(t *testing.T, f *fiefs.Fief, booking *fiefs.Booking, err error, want fiefs.State) {
	t.Helper()
	if err != nil || booking.OutsideFief || !slices.Contains(booking.Breaches, fiefs.BreachPastReservation) {
		t.Fatalf("booking = %+v, %v; want past_reservation", booking, err)
	}
	if f.State != want || len(f.Breaches) != len(booking.Breaches) {
		t.Errorf("state %s with breaches %v; want %s", f.State, f.Breaches, want)
	}
}

// TestFiefSaleBeyondItsHoldings checks that a sale of more units than the fief
// holds is booked with BreachPastHoldings and suspends it for a
// reconciliation mismatch, which takes precedence over the lease breach its
// past_reservation calls for, and that the fief gives up only what it held:
// its holdings never go below none, and the rest of the fill is unattributed.
func TestFiefSaleBeyondItsHoldings(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buy(t, &f.Budget, 10, "1000", "0")
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 10, "100", "1"), noFees()))
	got, booking, err := f.Sell("s-1", sale(t, 15, "1000", "1500", "1"), noFees())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(booking.Breaches, fiefs.BreachPastHoldings) {
		t.Errorf("breaches = %v; want past_holdings", booking.Breaches)
	}
	if !slices.Contains(booking.Breaches, fiefs.BreachPastReservation) {
		t.Errorf("breaches = %v; want past_reservation too", booking.Breaches)
	}
	if got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("state %s (%q); want suspended for a reconciliation mismatch", got.State, got.Suspension)
	}
	if !booking.Unattributed.Units.Equal(units(5)) || !booking.Unattributed.Proceeds.Equal(pln(t, "500")) {
		t.Errorf("unattributed %s units, %s; want 5 and 500", booking.Unattributed.Units, booking.Unattributed.Proceeds)
	}
	if q := got.Budget.Units(testa(t)); !q.IsZero() || len(got.Budget.Holdings()) != 0 {
		t.Errorf("units left = %s; want none", q)
	}
	equalMoney(t, "cost", got.Budget.Usage().Cost, pln(t, "0"))
	equalMoney(t, "swept", booking.Swept, pln(t, "0"))
}

// TestFiefBreachesOnTheFillNotTheRelease checks the round trip at the fief.
// A fief whose buy used its whole lease, its 10 PLN exit-fee reserve
// included, sells all its units; the broker fills 1 unit, charges the whole
// fee on it and the order is cancelled: the reserve pays the fee, and the
// fief stays active through the fill and both releases, none of which raises
// its usage.
func TestFiefBreachesOnTheFillNotTheRelease(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buyWith(t, &f.Budget, 996, "4980", "10", minFee())
	equalMoney(t, "used", f.Budget.Used(), pln(t, "5000"))
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee()))
	sold, booking, err := f.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee())
	if err != nil || booking.Breached() || sold.State != fiefs.StateActive {
		t.Fatalf("Sell = %v, %v, %s; want no breach", booking.Breaches, err, sold.State)
	}
	used := sold.Budget.Used()
	next, _, err := sold.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(995)})
	if err != nil {
		t.Fatal(err)
	}
	next, _, err = next.Release("s-1")
	if err != nil || next.State != fiefs.StateActive || next.Budget.Used().Amount().Cmp(used.Amount()) > 0 || len(next.Breaches) != 0 {
		t.Errorf("after the releases: %v, %s, used %s, breaches %v; want active, used at most %s", err, next.State, next.Budget.Used(), next.Breaches, used)
	}
}

// TestFiefBreachesPastTheFeeSchedule checks a fief whose holding has no
// exit-fee reserve, bought under a schedule that charged nothing, paying a
// fee past its reservation, the schedule and the lease: the fill is booked,
// the fief is suspended for a reconciliation mismatch, and both breaches are
// on its history.
func TestFiefBreachesPastTheFeeSchedule(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buy(t, &f.Budget, 1000, "5000", "0")
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 1000, "5", "10"), noFees()))
	s := sale(t, 1, "5", "5", "10")
	got, booking, err := f.Sell("s-1", s, noFees())
	want := []fiefs.Breach{fiefs.BreachPastFeeSchedule, fiefs.BreachPastLease}
	if err != nil || !slices.Equal(booking.Breaches, want) {
		t.Fatalf("Sell = %v, %v; want %v", booking.Breaches, err, want)
	}
	if got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("state %s (%q); want suspended for a reconciliation mismatch", got.State, got.Suspension)
	}
	wantHistory := []fiefs.BreachRecord{
		{Kind: fiefs.BreachPastFeeSchedule, Cause: fiefs.SuspensionReconciliation, Fill: s.ID},
		{Kind: fiefs.BreachPastLease, Cause: fiefs.SuspensionLeaseBreach, Fill: s.ID},
	}
	if !slices.Equal(got.Breaches, wantHistory) {
		t.Errorf("history = %v; want %v", got.Breaches, wantHistory)
	}
}

// TestFiefKeepsEveryBreach checks the fief's history of breaches: every
// breach of every booking is recorded with its cause and fill, those raised
// after the fief was suspended too, and a later reconciliation mismatch
// becomes the headline of a fief suspended for a lease breach, while a kill
// stays the headline.
func TestFiefKeepsEveryBreach(t *testing.T) {
	t.Parallel()
	f := reservedIn(t, fiefs.StateActive)
	first := purchase(t, 1, "101", "0")
	f = booked(t)(f.Commit("i-1", first, minFee()))
	if f.State != fiefs.StateSuspended || f.Suspension != fiefs.SuspensionLeaseBreach {
		t.Fatalf("state %s (%q); want suspended for a lease breach", f.State, f.Suspension)
	}
	second := purchase(t, 1, "10", "0")
	second.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
	f = booked(t)(f.Commit("i-1", second, minFee()))
	f = then(t)(f.Raise([]fiefs.Breach{fiefs.BreachPastOrder}))
	want := []fiefs.BreachRecord{
		{Kind: fiefs.BreachPastReservation, Cause: fiefs.SuspensionLeaseBreach, Fill: first.ID},
		{Kind: fiefs.BreachPastLimit, Cause: fiefs.SuspensionReconciliation, Fill: second.ID},
		{Kind: fiefs.BreachPastReservation, Cause: fiefs.SuspensionLeaseBreach, Fill: second.ID},
		{Kind: fiefs.BreachPastOrder, Cause: fiefs.SuspensionReconciliation},
	}
	if !slices.Equal(f.Breaches, want) {
		t.Errorf("history = %v; want %v", f.Breaches, want)
	}
	if f.State != fiefs.StateSuspended || f.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("state %s (%q); want suspended for a reconciliation mismatch", f.State, f.Suspension)
	}
	killed := reservedIn(t, fiefs.StateSuspended)
	p := purchase(t, 1, "10", "0")
	p.Breaches = []fiefs.Breach{fiefs.BreachPastLimit}
	killed = booked(t)(killed.Commit("i-1", p, minFee()))
	if killed.Suspension != fiefs.SuspensionKill || len(killed.Breaches) != 1 {
		t.Errorf("a killed fief: %q, history %v; want kill and one breach", killed.Suspension, killed.Breaches)
	}
	if _, err := f.Raise([]fiefs.Breach{"past_patience"}); !errors.Is(err, fiefs.ErrInvalidFief) {
		t.Errorf("raising an unknown breach: err = %v; want ErrInvalidFief", err)
	}
}

// handOverAt is the synthetic time of a hand-over.
func handOverAt() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }

// order is a broker order of a fief, confirmed cancelled or filled or not.
type order bool

// Confirmed says whether the broker confirmed the order cancelled or filled.
func (o order) Confirmed() bool { return bool(o) }

// TestFiefTopUpKeepsTheLease checks that a top-up fills the shortfall and
// never raises the lease, which only ChangeLease does (D-239's active to
// active).
func TestFiefTopUpKeepsTheLease(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buy(t, &f.Budget, 10, "1000", "50")
	topped, did, err := f.TopUp(pln(t, "80"), &fiefs.Valuation{Peak: pln(t, "5000"), Value: pln(t, "4950")})
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "rest", did.Rest, pln(t, "30"))
	equalMoney(t, "value after what filled the shortfall", did.Now.Value, pln(t, "5000"))
	equalMoney(t, "lease", topped.Budget.Lease().Amount(), pln(t, "5000"))
	equalMoney(t, "shortfall", topped.Budget.Usage().Shortfall, pln(t, "0"))
}

// worth returns the valuation of a fief at its peak of value PLN.
func worth(t *testing.T, value string) *fiefs.Valuation {
	t.Helper()
	return &fiefs.Valuation{Peak: pln(t, value), Value: pln(t, value)}
}

// then returns a function that fails the test on a fief operation's error
// and returns its fief.
func then(t *testing.T) func(fiefs.Fief, ...any) *fiefs.Fief {
	t.Helper()
	return func(f fiefs.Fief, rest ...any) *fiefs.Fief {
		t.Helper()
		if err, ok := rest[len(rest)-1].(error); ok && err != nil {
			t.Fatal(err)
		}
		return &f
	}
}

// booked is then for a fill, whose booking it ignores.
func booked(t *testing.T) func(fiefs.Fief, fiefs.Booking, error) *fiefs.Fief {
	t.Helper()
	return func(f fiefs.Fief, _ fiefs.Booking, err error) *fiefs.Fief {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return &f
	}
}

// TestSuspensionFor checks which cause of a suspension the breaches one
// booking raises call for: a lease breach for past_lease and
// past_reservation, a reconciliation mismatch for past_limit, past_order and
// past_holdings, the mismatch whenever both kinds are raised together,
// in whatever order, and none for fee_past_reservation (D-247).
func TestSuspensionFor(t *testing.T) {
	t.Parallel()
	lease, mismatch := fiefs.SuspensionLeaseBreach, fiefs.SuspensionReconciliation
	tests := []struct {
		breaches []fiefs.Breach
		want     fiefs.Suspension
	}{
		{nil, ""},
		{[]fiefs.Breach{fiefs.BreachPastLease}, lease},
		{[]fiefs.Breach{fiefs.BreachPastReservation}, lease},
		{[]fiefs.Breach{fiefs.BreachPastReservation, fiefs.BreachPastLease}, lease},
		{[]fiefs.Breach{fiefs.BreachFeePastReservation}, ""},
		{[]fiefs.Breach{fiefs.BreachFeePastReservation, fiefs.BreachPastLease}, lease},
		{[]fiefs.Breach{fiefs.BreachPastFeeSchedule, fiefs.BreachFeePastReservation}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastLimit}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastOrder}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastHoldings}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastFeeSchedule}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastLease, fiefs.BreachPastFeeSchedule}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastLease, fiefs.BreachPastLimit}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastOrder, fiefs.BreachPastLease}, mismatch},
		{[]fiefs.Breach{fiefs.BreachPastHoldings, fiefs.BreachPastReservation, fiefs.BreachPastLease}, mismatch},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.breaches), func(t *testing.T) {
			t.Parallel()
			got, ok := fiefs.SuspensionFor(tt.breaches)
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("SuspensionFor = %q, %t; want %q", got, ok, tt.want)
			}
			checkRaised(t, tt.breaches, tt.want)
		})
	}
}

// TestEveryBreachHasACause checks that every breach of the closed set calls
// for a cause of a suspension, but for fee_past_reservation and past_fee_rule, which suspend nothing, and is valid, as Breach.Cause's exhaustive
// switch makes the linter check for a new one, and that only stored data
// falls back: StoredCause reads an unknown kind as a reconciliation mismatch,
// while Breach.Cause gives it none.
func TestEveryBreachHasACause(t *testing.T) {
	t.Parallel()
	want := map[fiefs.Breach]fiefs.Suspension{
		fiefs.BreachPastLimit:          fiefs.SuspensionReconciliation,
		fiefs.BreachPastOrder:          fiefs.SuspensionReconciliation,
		fiefs.BreachPastReservation:    fiefs.SuspensionLeaseBreach,
		fiefs.BreachFeePastReservation: "",
		fiefs.BreachPastLease:          fiefs.SuspensionLeaseBreach,
		fiefs.BreachPastHoldings:       fiefs.SuspensionReconciliation,
		fiefs.BreachPastFeeSchedule:    fiefs.SuspensionReconciliation,
		fiefs.BreachFeeNotChecked:      fiefs.SuspensionReconciliation,
		fiefs.BreachPastFeeRule:        "",
	}
	if len(fiefs.Breaches()) != len(want) {
		t.Errorf("Breaches() = %v; want the %d of this test", fiefs.Breaches(), len(want))
	}
	for _, b := range fiefs.Breaches() {
		if !b.Valid() || b.Cause() != want[b] || fiefs.StoredCause(string(b)) != want[b] {
			t.Errorf("%s: valid %t, cause %q, stored cause %q; want %q", b, b.Valid(), b.Cause(), fiefs.StoredCause(string(b)), want[b])
		}
	}
	unknown := fiefs.Breach("past_patience")
	if unknown.Valid() || unknown.Cause() != "" || fiefs.StoredCause(string(unknown)) != fiefs.SuspensionReconciliation {
		t.Errorf("an unknown breach: valid %t, cause %q, stored cause %q", unknown.Valid(), unknown.Cause(), fiefs.StoredCause(string(unknown)))
	}
}

// checkRaised checks that raising breaches suspends an active fief for want,
// or, when want is none, leaves it active.
func checkRaised(t *testing.T, breaches []fiefs.Breach, want fiefs.Suspension) {
	t.Helper()
	wantState := fiefs.StateSuspended
	if want == "" {
		wantState = fiefs.StateActive
	}
	raised, err := fiefIn(t, fiefs.StateActive).Raise(breaches)
	if err != nil || raised.State != wantState || raised.Suspension != want {
		t.Errorf("Raise = %s (%q), %v; want %s (%q)", raised.State, raised.Suspension, err, wantState, want)
	}
}

// TestReactivationNeedsTheExitFeeReserve checks that a suspended fief whose
// holding lacks its exit-fee reserve is reactivated only by a step that
// restores it: the reserve of 995 units, 9.98995984 PLN, was spent on a fee
// and 5 PLN is available. A bare reapproval is refused, and so is restoring
// from what is available alone; a top-up the owner approves with it fills
// the 20 PLN shortfall, the buy's fee and the sale's, and the reserve is
// restored from what that frees. Nothing changes on a refusal.
func TestReactivationNeedsTheExitFeeReserve(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buyWith(t, &f.Budget, 996, "4980", "10", minFee())
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 996, "5", "0"), minFee()))
	f = booked(t)(f.Sell("s-1", sale(t, 1, "5", "5", "10"), minFee()))
	f = then(t)(f.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(995)}))
	f = then(t)(f.Release("s-1"))
	f = then(t)(f.Suspend(fiefs.SuspensionKill))
	before := f.Budget.Used()
	done := []fiefs.BrokerOrder{order(true)}

	if _, err := f.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), done); !errors.Is(err, fiefs.ErrExitUncovered) {
		t.Errorf("a bare reapproval: err = %v; want ErrExitUncovered", err)
	}
	if _, _, err := f.ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000"), Restore: true}, done); !errors.Is(err, fiefs.ErrNotAvailable) {
		t.Errorf("restoring more than is available: err = %v; want ErrNotAvailable", err)
	}
	if f.State != fiefs.StateSuspended || !f.Budget.Used().Equal(before) {
		t.Fatalf("a refused reactivation changed the fief: %s, used %s", f.State, f.Budget.Used())
	}
	got, did, err := f.ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000"), TopUp: pln(t, "22")}, done)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fiefs.StateActive || len(got.Budget.ExitShortfalls()) != 0 {
		t.Errorf("after the top-up: %s, %+v; want active with no shortfall", got.State, got.Budget.ExitShortfalls())
	}
	equalMoney(t, "rest of the top-up", did.Rest, pln(t, "2"))
	equalMoney(t, "exit-fee reserve", got.Budget.ExitReserve(testa(t)), pln(t, "9.98995984"))
	equalMoney(t, "shortfall", got.Budget.Usage().Shortfall, pln(t, "0"))
}

// TestReactivationRestoresFromWhatIsAvailable checks a reactivation that
// restores the exit-fee reserve from what is available, which covers it, and
// one of a fief whose holdings lack nothing, which needs no step.
func TestReactivationRestoresFromWhatIsAvailable(t *testing.T) {
	t.Parallel()
	f := fiefIn(t, fiefs.StateActive)
	f.Budget = buyWith(t, &f.Budget, 20, "2000", "0", minFee())
	f = then(t)(f.ReserveSale("s-1", saleReservation(t, 20, "100", "0"), minFee()))
	f = booked(t)(f.Sell("s-1", sale(t, 10, "1000", "1000", "10"), minFee()))
	f = then(t)(f.ReleaseUnfilled("s-1", &fiefs.Unfilled{Units: units(10)}))
	f = then(t)(f.Release("s-1"))
	f = then(t)(f.Suspend(fiefs.SuspensionKill))
	if _, err := f.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), nil); !errors.Is(err, fiefs.ErrExitUncovered) {
		t.Fatalf("a bare reapproval: err = %v; want ErrExitUncovered", err)
	}
	got, _, err := f.ReapproveWith(&fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000"), Restore: true}, nil)
	if err != nil || got.State != fiefs.StateActive {
		t.Fatalf("ReapproveWith = %s, %v; want active", got.State, err)
	}
	equalMoney(t, "exit-fee reserve", got.Budget.ExitReserve(testa(t)), pln(t, "5"))

	whole := fiefIn(t, fiefs.StateActive)
	whole.Budget = buyWith(t, &whole.Budget, 20, "2000", "0", minFee())
	whole = then(t)(whole.Suspend(fiefs.SuspensionKill))
	if got, err := whole.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), nil); err != nil || got.State != fiefs.StateActive {
		t.Errorf("a whole reserve: %s, %v; want active", got.State, err)
	}
}

// TestReactivationNeedsSettledBooks checks that a suspended fief is
// reactivated, like a revoked fief's holdings are handed over, only once
// every one of its orders is confirmed done and no reservation is open,
// whatever the step brings: a reapproval, one that restores the exit-fee
// reserve and one with a top-up are all refused, and none changes the fief.
func TestReactivationNeedsSettledBooks(t *testing.T) {
	t.Parallel()
	steps := []struct {
		name string
		r    fiefs.Reactivation
	}{
		{"a reapproval", fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000")}},
		{"a reapproval that restores the exit-fee reserve", fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000"), Restore: true}},
		{"a reapproval with a top-up", fiefs.Reactivation{Approval: "passkey-2", Account: fiefs.ConnectionTrading, Now: worth(t, "5000"), TopUp: pln(t, "100")}},
	}
	open := fiefIn(t, fiefs.StateActive)
	open.Budget = buyWith(t, &open.Budget, 20, "2000", "10", minFee())
	open = then(t)(open.ReserveSale("s-1", saleReservation(t, 20, "100", "0"), minFee()))
	open = then(t)(open.Suspend(fiefs.SuspensionKill))
	books := []struct {
		name   string
		fief   *fiefs.Fief
		orders []fiefs.BrokerOrder
	}{
		{"with a reservation open", open, []fiefs.BrokerOrder{order(true)}},
		{"with an order not confirmed done", fiefIn(t, fiefs.StateSuspended), []fiefs.BrokerOrder{order(true), order(false)}},
	}
	for _, bk := range books {
		for _, st := range steps {
			t.Run(st.name+" "+bk.name, func(t *testing.T) {
				t.Parallel()
				before := bk.fief.Budget.Used()
				if _, _, err := bk.fief.ReapproveWith(&st.r, bk.orders); !errors.Is(err, fiefs.ErrNotSettled) {
					t.Errorf("err = %v; want ErrNotSettled", err)
				}
				if bk.fief.State != fiefs.StateSuspended || !bk.fief.Budget.Used().Equal(before) {
					t.Errorf("a refused reactivation changed the fief: %s, used %s", bk.fief.State, bk.fief.Budget.Used())
				}
			})
		}
	}
	if _, err := open.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), nil); !errors.Is(err, fiefs.ErrNotSettled) {
		t.Errorf("Reapprove with a reservation open: err = %v; want ErrNotSettled", err)
	}
	settled := fiefIn(t, fiefs.StateSuspended)
	if got, err := settled.Reapprove("passkey-2", fiefs.ConnectionTrading, worth(t, "5000"), []fiefs.BrokerOrder{order(true), order(true)}); err != nil || got.State != fiefs.StateActive {
		t.Errorf("Reapprove with every order confirmed done: %s, %v; want active", got.State, err)
	}
}
