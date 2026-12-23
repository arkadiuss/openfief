package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// lateFill is a fill of one unit that comes when it isn't expected.
type lateFill struct {
	// until takes fief-1, open in autotrade mode, to where the fill comes, and
	// returns the fill's intent.
	until func(t *testing.T, f *ledgerFixture) execution.IntentID
	// booked says the fief books it, and state and breaches what that leaves.
	booked   bool
	state    fiefs.State
	breaches []fiefs.Breach
	// why is why no fief takes it, if none does.
	why executionapp.Why
}

// cancelled places a buy of 2 units and confirms its cancel with none filled.
func cancelled(t *testing.T, f *ledgerFixture) execution.IntentID {
	t.Helper()
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
	_, err := f.ledger.ConfirmCancel(t.Context(), i, executionapp.Cancellation{Event: execution.EventCancel})
	noErr(t, "cancelling", err)
	return i
}

// settled is cancelled, with the order settled.
func settled(t *testing.T, f *ledgerFixture) execution.IntentID {
	t.Helper()
	i := cancelled(t, f)
	_, err := f.ledger.Settle(t.Context(), i)
	noErr(t, "settling", err)
	return i
}

// revoked is settled, with the fief revoked.
func revoked(t *testing.T, f *ledgerFixture) execution.IntentID {
	t.Helper()
	i := settled(t, f)
	_, err := f.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
	noErr(t, "revoking", err)
	return i
}

// lateFills are the fills that come out of turn, by when.
func lateFills() map[string]lateFill {
	past := []fiefs.Breach{fiefs.BreachPastOrder, fiefs.BreachPastReservation}
	suspends := func(until func(*testing.T, *ledgerFixture) execution.IntentID) lateFill {
		return lateFill{until: until, booked: true, state: fiefs.StateSuspended, breaches: past}
	}
	return map[string]lateFill{
		"after the final fill": suspends(func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 1)
			_, err := f.fill(t, i, f.fillOf(t, "exec-first", 1))
			noErr(t, "filling", err)
			return i
		}),
		"after the settlement of a filled order": suspends(func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			f.buy(t, "fief-1", "buy-1", 1)
			return "buy-1"
		}),
		"after a cancel": suspends(cancelled),
		"after the settlement of a cancelled order": suspends(settled),
		"after a kill before the acceptance": suspends(func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 1)
			_, err := f.ledger.ConfirmCancel(t.Context(), i.ID, executionapp.Cancellation{Event: execution.EventKill})
			noErr(t, "killing", err)
			return i.ID
		}),
		"after the broker's rejection": suspends(func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 1)
			_, err := f.ledger.BrokerReject(t.Context(), i.ID)
			noErr(t, "rejecting", err)
			return i.ID
		}),
		"before the acceptance": {booked: true, state: fiefs.StateActive, until: func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			return f.route(t, "fief-1", "buy-1", execution.SideBuy, 1).ID
		}},
		"to a revoked fief": {booked: true, state: fiefs.StateRevoked, breaches: past, until: revoked},
		"to a fief handed over": {state: fiefs.StateRevoked, why: executionapp.WhyOutsideFief, until: func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := revoked(t, f)
			_, err := f.ledger.HandOver(t.Context(), "fief-1")
			noErr(t, "handing over", err)
			return i
		}},
		"to a closed fief": {state: fiefs.StateClosed, why: executionapp.WhyOutsideFief, until: func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := settled(t, f)
			noErr(t, "closing", f.fiefs.Close(t.Context(), "fief-1", ownerSessionID))
			return i
		}},
		"of an intent never routed": {state: fiefs.StateActive, why: executionapp.WhyUnexplained, until: func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			return f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1).ID
		}},
	}
}

// TestEveryFillIsKeptWheneverItComes checks that a fill is stored once however
// late, early or out of place it comes (D-247): booked to its order and its fief,
// or kept apart with the reason, and that the fief still adds up.
func TestEveryFillIsKeptWheneverItComes(t *testing.T) {
	t.Parallel()
	for name, tt := range lateFills() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := tt.until(t, f)
			got, err := f.fill(t, i, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling", err)
			tt.check(t, &got)
			if state := f.get(t, "fief-1").Fief.State; state != tt.state {
				t.Errorf("the fief is %s, want %s", state, tt.state)
			}
			f.checkKept(t, &tt)
			again, err := f.fill(t, i, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling again", err)
			if !again.Repeated || again.OutsideFief || again.Unexplained {
				t.Errorf("reported again, the fill left %+v, want it repeated alone", again.Outcome)
			}
			f.checkKept(t, &tt)
		})
	}
}

// check checks what booking the fill said.
func (l *lateFill) check(t *testing.T, got *executionapp.Booked) {
	t.Helper()
	if got.Repeated || got.OutsideFief != (l.why == executionapp.WhyOutsideFief) || got.Unexplained != (l.why == executionapp.WhyUnexplained) {
		t.Errorf("the fill left %+v (repeated: %t), want it told as %q", got.Outcome, got.Repeated, l.why)
	}
	if l.booked && !slices.Equal(got.Booking.Breaches, l.breaches) {
		t.Errorf("the fill breached %v, want %v", got.Booking.Breaches, l.breaches)
	}
}

// checkKept checks where the late fill is stored, and that its event is there,
// once.
func (f *ledgerFixture) checkKept(t *testing.T, want *lateFill) {
	t.Helper()
	count := func(sql string) int {
		return one[int](t, f, "SELECT count(*) FROM "+sql+" WHERE execution_id = 'exec-late'")
	}
	booked, ordered := 0, 1
	if want.booked {
		booked = 1
	}
	if want.why == executionapp.WhyUnexplained {
		ordered = 0
	}
	if n := count("fiefs.booking"); n != booked {
		t.Errorf("the fief booked the fill %d times, want %d", n, booked)
	}
	if n := count("execution.fill"); n != ordered {
		t.Errorf("the order has the fill %d times, want %d", n, ordered)
	}
	event := "fill.booked"
	if want.why != "" {
		event = "fill." + string(want.why)
		row := one[string](t, f, `
			SELECT concat_ws(' ', why, account_id, broker_order_id, fief_id, intent_id, side, isin = $1, trim_scale(units), trim_scale(price), trim_scale(fee), currency, filled_at = $2)
			FROM execution.unbooked_fill WHERE execution_id = 'exec-late'`, f.in.ISIN.String(), f.at)
		if wanted := string(want.why) + " account-1 order-buy-1 fief-1 buy-1 buy t 1 100 1 PLN t"; row != wanted {
			t.Errorf("the fill is kept as %q, want %q", row, wanted)
		}
	} else if n := count("execution.unbooked_fill"); n != 0 {
		t.Error("a fill the fief booked is kept apart too")
	}
	if n := one[int](t, f, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1 AND args->'event'->>'Fill' = 'exec-late'", event); n != 1 {
		t.Errorf("%d %s events name the fill, want 1", n, event)
	}
}

// TestAcceptanceKeepsTheOrderAFillStarted checks that the broker's acceptance
// that comes after a fill, once or twice, leaves the order as the fill made it,
// and that one of another order is refused.
func TestAcceptanceKeepsTheOrderAFillStarted(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 2)
	_, err := f.fill(t, i.ID, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling before the acceptance", err)
	for range 2 {
		_, err = f.ledger.Accept(t.Context(), i.ID, orderOf(&i))
		noErr(t, "accepting", err)
	}
	other := orderOf(&i)
	other.BrokerID = "order-other"
	if _, err = f.ledger.Accept(t.Context(), i.ID, other); !errors.Is(err, execution.ErrTransition) {
		t.Errorf("accepting a second order: %v, want ErrTransition", err)
	}
	if _, err = f.ledger.Fill(t.Context(), i.ID, other, f.fillOf(t, "exec-2", 1)); !errors.Is(err, execution.ErrInvalidOrder) {
		t.Errorf("filling another order: %v, want ErrInvalidOrder", err)
	}
	rest := f.fillOf(t, "exec-2", 1)
	rest.Fee = zloty(t, "0") // the order's one fee came with its first fill
	_, err = f.fill(t, i.ID, rest)
	noErr(t, "filling the rest", err)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling", err)
	want := "fief.propose fief.approve fief.activate intent.reserved intent.routed fill.booked order.partially_filled fill.booked order.filled order.committed"
	if got := strings.Join(f.events(t, "fief-1"), " "); got != want {
		t.Errorf("events are %s, want %s", got, want)
	}
}

// TestFillIsBookedWithItsFeeUnchecked checks that a fill past its reservation is
// booked while the fee schedule can't be read, and says so (D-247).
func TestFillIsBookedWithItsFeeUnchecked(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.sources.down = "fees"
	fill := f.fillOf(t, "exec-1", 1)
	fill.Fee = zloty(t, "9")
	booked, err := f.fill(t, i, fill)
	noErr(t, "filling", err)
	if booked.Fief != fiefs.StateSuspended || !slices.Equal(booked.Booking.Breaches, []fiefs.Breach{fiefs.BreachFeeNotChecked}) {
		t.Errorf("the fief is %s with breaches %v, want it suspended for the fee alone", booked.Fief, booked.Booking.Breaches)
	}
	if got := one[string](t, f, "SELECT string_agg(kind, ' ') FROM fiefs.breach WHERE execution_id = 'exec-1'"); got != string(fiefs.BreachFeeNotChecked) {
		t.Errorf("the breach is stored as %q", got)
	}
	f.get(t, "fief-1")
}

// TestAccountsKeepTheirOwnExecutionIDs checks that fills with one execution ID on
// two accounts are both booked, a repeat of each is found, and the ID is still
// refused for another order of either account.
func TestAccountsKeepTheirOwnExecutionIDs(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	accounts := map[fiefs.ID]ledger.AccountID{"fief-1": "account-1", "fief-2": "account-2"}
	for fief, account := range accounts {
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		i := f.route(t, fief, string(fief)+"-buy", execution.SideBuy, 2)
		order := orderOf(&i)
		order.Account = account
		for n := range 2 {
			booked, err := f.ledger.Fill(t.Context(), i.ID, order, f.fillOf(t, "exec-1", 1))
			noErr(t, "filling", err)
			if booked.Repeated != (n == 1) {
				t.Errorf("%s: report %d of the fill was repeated: %t", fief, n, booked.Repeated)
			}
		}
		other := f.route(t, fief, string(fief)+"-other", execution.SideBuy, 1)
		order = orderOf(&other)
		order.Account = account
		if _, err := f.ledger.Fill(t.Context(), other.ID, order, f.fillOf(t, "exec-1", 1)); !errors.Is(err, fiefsapp.ErrFillElsewhere) {
			t.Errorf("%s: the ID for another order: %v, want ErrFillElsewhere", fief, err)
		}
		if got := f.usage(t, fief); got != "202.5 100 0.5 1" {
			t.Errorf("%s: usage is %s, want one unit booked, one still reserved and the other buy", fief, got)
		}
	}
	for _, table := range []string{"execution.fill", "fiefs.booking", "fiefs.lot"} {
		if n := one[int](t, f, "SELECT count(*) FROM "+table+" WHERE execution_id = 'exec-1'"); n != len(accounts) {
			t.Errorf("%s has %d rows of the ID, want one per account", table, n)
		}
	}
}

// TestUnexplainedFillDoesNotBlockItsRealIntent checks that a fill kept for an
// intent that was never routed is booked once it is reported for the right one.
func TestUnexplainedFillDoesNotBlockItsRealIntent(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	wrong := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	right := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
	got, err := f.fill(t, wrong.ID, f.fillOf(t, "exec-1", 1))
	if err != nil || !got.Unexplained {
		t.Fatalf("a fill of an unrouted intent: %+v, %v, want it unexplained", got.Outcome, err)
	}
	got, err = f.fill(t, right, f.fillOf(t, "exec-1", 1))
	if err != nil || got.Repeated {
		t.Errorf("the same fill of the right intent: repeated %t, %v, want it booked", got.Repeated, err)
	}
	if _, err = f.fill(t, right, &execution.Fill{ID: "exec-2", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1")}); !errors.Is(err, execution.ErrInvalidFill) {
		t.Errorf("a fill with no time: %v, want ErrInvalidFill", err)
	}
	if _, err = f.ledger.Fill(t.Context(), right, &execution.Order{BrokerID: "order-buy-2"}, f.fillOf(t, "exec-2", 1)); !errors.Is(err, execution.ErrInvalidOrder) {
		t.Errorf("a fill with no account: %v, want ErrInvalidOrder", err)
	}
	f.get(t, "fief-1")
}
