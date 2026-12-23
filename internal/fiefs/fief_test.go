package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// fiefIn returns a fief with a 5,000 PLN lease brought to state along P-24's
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

// fiefMethods maps each event of P-24 to the Fief method that applies it.
func fiefMethods(t *testing.T) map[fiefs.Event]func(*fiefs.Fief) (fiefs.Fief, error) {
	t.Helper()
	return map[fiefs.Event]func(*fiefs.Fief) (fiefs.Fief, error){
		fiefs.EventApprove:     (*fiefs.Fief).Approve,
		fiefs.EventReject:      (*fiefs.Fief).Reject,
		fiefs.EventWithdraw:    (*fiefs.Fief).Withdraw,
		fiefs.EventActivate:    (*fiefs.Fief).Activate,
		fiefs.EventExpire:      (*fiefs.Fief).Expire,
		fiefs.EventChangeLease: func(f *fiefs.Fief) (fiefs.Fief, error) { return f.ChangeLease(lease(t, "6000")) },
		fiefs.EventSuspend:     func(f *fiefs.Fief) (fiefs.Fief, error) { return f.Suspend(fiefs.SuspensionReconciliation) },
		fiefs.EventReapprove:   (*fiefs.Fief).Reapprove,
		fiefs.EventRevoke:      (*fiefs.Fief).Revoke,
		fiefs.EventClose:       (*fiefs.Fief).Close,
	}
}

// TestFiefMethodsFollowP24 exercises every edge of P-24's diagram through the
// Fief method that takes it, and checks that the same method is refused in
// every state the diagram draws no such edge from.
func TestFiefMethodsFollowP24(t *testing.T) {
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
// the outcome against P-24.
func checkFiefMethod(t *testing.T, from fiefs.State, event fiefs.Event) {
	t.Helper()
	got, err := fiefMethods(t)[event](fiefIn(t, from))
	want, allowed := p24()[from][event]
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

// TestFiefGuards checks what an edge or an operation needs of the fief beyond
// its state.
func TestFiefGuards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(t *testing.T) error
		want error
	}{
		{"closing an active fief with a reservation", func(t *testing.T) error {
			t.Helper()
			f := reserved(t, fiefIn(t, fiefs.StateActive), "10")
			return errOf(f.Close())
		}, fiefs.ErrNotSettled},
		{"closing a suspended fief with holdings", func(t *testing.T) error {
			t.Helper()
			f := fiefIn(t, fiefs.StateActive)
			f.Budget = buy(t, &f.Budget, "100", "0")
			s, err := f.Suspend(fiefs.SuspensionDrawdownBreaker)
			if err != nil {
				t.Fatal(err)
			}
			return errOf(s.Close())
		}, fiefs.ErrNotSettled},
		{"reserving in a suspended fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateSuspended).Reserve("i-1", pln(t, "10")))
		}, fiefs.ErrNotActive},
		{"reserving in an approved fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateApproved).Reserve("i-1", pln(t, "10")))
		}, fiefs.ErrNotActive},
		{"committing a fill to a proposed fief", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateProposed).Commit("i-1", fiefs.Purchase{Cost: pln(t, "1"), Fee: pln(t, "0")}))
		}, fiefs.ErrBudgetClosed},
		{"releasing in a closed fief", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateClosed).Release("i-1"))
		}, fiefs.ErrBudgetClosed},
		{"selling from a revoked fief", func(t *testing.T) error {
			t.Helper()
			return errOf2(fiefIn(t, fiefs.StateRevoked).Sell(&fiefs.Sale{LotsCost: pln(t, "0"), Proceeds: pln(t, "0"), Fee: pln(t, "0")}))
		}, fiefs.ErrBudgetClosed},
		{"suspending for no known cause", func(t *testing.T) error {
			t.Helper()
			return errOf(fiefIn(t, fiefs.StateActive).Suspend("bored"))
		}, fiefs.ErrInvalidFief},
		{"lowering an active fief's lease below its usage", func(t *testing.T) error {
			t.Helper()
			f := reserved(t, fiefIn(t, fiefs.StateActive), "3000")
			return errOf(f.ChangeLease(lease(t, "2000")))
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

// reserved returns f with notional PLN reserved for intent i-1.
func reserved(t *testing.T, f *fiefs.Fief, notional string) *fiefs.Fief {
	t.Helper()
	out, err := f.Reserve("i-1", pln(t, notional))
	if err != nil {
		t.Fatal(err)
	}
	return &out
}

// TestSuspendedFiefStillBooksTheBroker checks that a suspended fief books the
// fills and cancellations of orders still at the broker, as P-24's suspended
// state cancels working orders and keeps holdings, and that the owner can
// exit its holdings and close it.
func TestSuspendedFiefStillBooksTheBroker(t *testing.T) {
	t.Parallel()
	f := reserved(t, fiefIn(t, fiefs.StateActive), "1000")
	s, err := f.Suspend(fiefs.SuspensionKill)
	if err != nil {
		t.Fatal(err)
	}
	if s, err = s.Commit("i-1", fiefs.Purchase{Cost: pln(t, "300"), Fee: pln(t, "1")}); err != nil {
		t.Fatal(err)
	}
	s, released, err := s.Release("i-1")
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "released", released, pln(t, "699"))
	s, swept, err := s.Sell(&fiefs.Sale{LotsCost: pln(t, "300"), Proceeds: pln(t, "350"), Fee: pln(t, "1")})
	if err != nil {
		t.Fatal(err)
	}
	equalMoney(t, "swept", swept, pln(t, "48"))
	if s, err = s.Close(); err != nil || s.State != fiefs.StateClosed {
		t.Fatalf("Close = %q, %v; want closed", s.State, err)
	}
}
