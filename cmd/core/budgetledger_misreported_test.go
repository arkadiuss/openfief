package main

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// settledOrder has the fief buy 10 units with an order that is cancelled with nothing
// filled and settled, and returns the broker's order.
func (f *ledgerFixture) settledOrder(t *testing.T, fief fiefs.ID, id string) *execution.Order {
	t.Helper()
	i := f.route(t, fief, id, execution.SideBuy, 10)
	order := orderOf(&i)
	_, err := f.ledger.Accept(t.Context(), i.ID, order)
	noErr(t, "accepting", err)
	f.confirm(t, i.ID, 0)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling", err)
	return order
}

// wantSuspended checks that the fief is suspended for the reconciler and gets no order
// of 40 units, 4,002 PLN of its lease of 5,000.
func (f *ledgerFixture) wantSuspended(t *testing.T, fief fiefs.ID) {
	t.Helper()
	if got := f.get(t, fief).Fief; got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionReconciliation {
		t.Errorf("%s is %s for %q, want it suspended for the reconciler", fief, got.State, got.Suspension)
	}
	i, err := f.ledger.Submit(t.Context(), f.submission(t, fief, "next-"+string(fief), execution.SideBuy, 40))
	if err == nil && i.State == execution.StateReserved {
		t.Errorf("%s reserved its next order, want it refused", fief)
	}
}

// misreport is the intent buy-2 that a fill of fief-1's order is reported for by
// mistake, and why it is kept when the report names an account.
type misreport struct {
	why  executionapp.Why
	make func(*testing.T, *ledgerFixture)
}

// misreports are an intent of fief-2 in each state, and none.
func misreports() map[string]misreport {
	return map[string]misreport{
		"an accepted one": {executionapp.WhyInvalidOrder, func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			f.place(t, "fief-2", "buy-2", execution.SideBuy, 10)
		}},
		"one routed with no order yet": {executionapp.WhyInvalidOrder, func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			f.route(t, "fief-2", "buy-2", execution.SideBuy, 10)
		}},
		"one never routed": {executionapp.WhyUnexplained, func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			f.submit(t, "fief-2", "buy-2", execution.SideBuy, 10)
		}},
		"an unknown one": {executionapp.WhyUnknownIntent, func(*testing.T, *ledgerFixture) {}},
	}
}

// wantBothStopped checks that the misreported fill, kept for why, suspended fief-1, with
// what it had waiting released and its open order to cancel, and fief-2 unless the
// intent is unknown.
func (f *ledgerFixture) wantBothStopped(t *testing.T, got *executionapp.Outcome, why executionapp.Why) {
	t.Helper()
	if got.Unbooked != why {
		t.Errorf("the fill is kept as %q, want %s", got.Unbooked, why)
	}
	if !slices.Contains(got.Released, "waiting") || !slices.ContainsFunc(got.Cancel, func(o executionapp.OpenOrder) bool { return o.Intent == "open" }) {
		t.Errorf("the fill left %+v, want fief-1's waiting intent released and its order to cancel", got)
	}
	f.wantSuspended(t, "fief-1")
	if why != executionapp.WhyUnknownIntent {
		f.wantSuspended(t, "fief-2")
	} else if state := f.get(t, "fief-2").Fief.State; state != fiefs.StateActive || got.Fief != "" {
		t.Errorf("fief-2 is %s and the fill is told of a fief %q, want it active and none", state, got.Fief)
	}
}

// TestMisreportedFillStopsTheFiefOfItsOrder reports a late fill of fief-1's settled
// order for an intent of fief-2, in any state, and for an unknown one, with its account
// and without: fief-1 is suspended too, since its books lack the fill (D-247).
func TestMisreportedFillStopsTheFiefOfItsOrder(t *testing.T) {
	t.Parallel()
	for name, tt := range misreports() {
		for account, why := range map[ledger.AccountID]executionapp.Why{"account-1": tt.why, "": executionapp.WhyInvalidOrder} {
			if tt.why == executionapp.WhyUnknownIntent {
				why = tt.why
			}
			t.Run(fmt.Sprintf("%s on %q", name, account), func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
				f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
				order := f.settledOrder(t, "fief-1", "buy-1")
				f.submit(t, "fief-1", "waiting", execution.SideBuy, 1)
				f.place(t, "fief-1", "open", execution.SideBuy, 1)
				tt.make(t, f)
				order.Account = account
				got, err := f.ledger.Fill(t.Context(), "buy-2", order, f.fillOf(t, "exec-1", 10))
				noErr(t, "filling", err)
				f.wantBothStopped(t, &got.Outcome, why)
			})
		}
	}
}

// TestMisreportedFillStopsNoOtherFief reports fills for an unknown intent that fief-1's
// books don't lack: of an order of the same broker's ID on another account, and one that
// is booked to its order already, without its account. It stays active.
func TestMisreportedFillStopsNoOtherFief(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	for account, id := range map[ledger.AccountID]string{"account-2": "exec-other", "": "exec-first"} {
		named := *order
		named.Account = account
		got, err := f.ledger.Fill(t.Context(), "buy-9", &named, f.fillOf(t, id, 1))
		noErr(t, "filling", err)
		if state := f.get(t, "fief-1").Fief.State; got.Unbooked != executionapp.WhyUnknownIntent || state != fiefs.StateActive {
			t.Errorf("%s on %q is kept as %q and leaves the fief %s, want it unknown and the fief active", id, account, got.Unbooked, state)
		}
	}
}

// TestCrossedFillsDontDeadlock reports fills of each fief's order for the other's intent
// at once, many times: each is kept and both fiefs are suspended.
func TestCrossedFillsDontDeadlock(t *testing.T) {
	t.Parallel()
	const fills = 40
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	orders := []*execution.Order{f.settledOrder(t, "fief-1", "buy-1"), f.settledOrder(t, "fief-2", "buy-2")}
	reports := make([]*execution.Fill, fills)
	for n := range reports {
		reports[n] = f.fillOf(t, fmt.Sprintf("exec-%d", n), 1)
	}
	errs := make([]error, fills)
	atOnce(fills, func(n int) {
		_, errs[n] = f.ledger.Fill(t.Context(), []execution.IntentID{"buy-2", "buy-1"}[n%2], orders[n%2], reports[n])
	})
	noErr(t, "filling", errors.Join(errs...))
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill WHERE why = 'invalid_order'"); n != fills {
		t.Errorf("%d fills are kept, want %d", n, fills)
	}
	f.wantSuspended(t, "fief-1")
	f.wantSuspended(t, "fief-2")
}

// TestFillKeptWithoutAnAccountIsOfOneOrder has orders of one broker's ID on two accounts,
// and a fill of it reported with neither: that one account's order has the execution ID
// doesn't say the report was of it, so the other's fief stays held back, unless the
// intent it named has it.
func TestFillKeptWithoutAnAccountIsOfOneOrder(t *testing.T) {
	t.Parallel()
	for reported, done := range map[execution.IntentID]bool{"buy-9": false, "buy-2": true} {
		t.Run(string(reported), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.on["fief-2"] = "account-2"
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
			f.place(t, "fief-1", "buy-1", execution.SideBuy, 10)
			i := f.route(t, "fief-2", "buy-2", execution.SideBuy, 10)
			there := orderOf(&i)
			there.BrokerID, there.Account = "order-buy-1", "account-2"
			_, err := f.ledger.Accept(t.Context(), i.ID, there)
			noErr(t, "accepting on the other account", err)
			nowhere := *there
			nowhere.Account = ""
			_, err = f.ledger.Fill(t.Context(), reported, &nowhere, f.fillOf(t, "exec-1", 10))
			noErr(t, "filling without an account", err)
			f.confirm(t, "buy-1", 0)
			_, err = f.ledger.Fill(t.Context(), i.ID, there, f.fillOf(t, "exec-1", 10))
			noErr(t, "filling on the other account", err)
			_, err = f.ledger.Settle(t.Context(), "buy-1")
			if done {
				noErr(t, "settling once the named intent has it", err)
			} else if !errors.Is(err, executionapp.ErrFillKept) {
				t.Errorf("settling fief-1's order: %v, want ErrFillKept", err)
			}
		})
	}
}

// TestFillOfAnotherOrderIsNotTheWithdrawnOnes reports a fill for an order that was cancelled
// before the broker accepted it, so that nobody knows which one it was: one of another
// quantity or limit price is kept, and one that fits is booked.
func TestFillOfAnotherOrderIsNotTheWithdrawnOnes(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		change func(*execution.Order)
		why    executionapp.Why
	}{
		"another quantity": {func(o *execution.Order) { o.Quantity = quantity(100) }, executionapp.WhyInvalidOrder},
		"another limit":    {func(o *execution.Order) { o.Limit = zloty(t, "99") }, executionapp.WhyInvalidOrder},
		"its own":          {func(*execution.Order) {}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.confirm(t, i.ID, 0)
			order := orderOf(&i)
			tt.change(order)
			got, err := f.ledger.Fill(t.Context(), i.ID, order, f.fillOf(t, "exec-1", 1))
			noErr(t, "filling", err)
			if got.Unbooked != tt.why {
				t.Errorf("the fill is kept as %q, want %q", got.Unbooked, tt.why)
			}
		})
	}
}
