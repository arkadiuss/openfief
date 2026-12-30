package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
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
	// released is how many of its fief's waiting intents it releases.
	released int
}

// cancelled places a buy of 2 units and confirms its cancel with none filled.
func cancelled(t *testing.T, f *ledgerFixture) execution.IntentID {
	t.Helper()
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
	_, err := f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventCancel, 0))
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
	_, err := f.ledger.Revoke(t.Context(), revoking("fief-1"))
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
			_, err := f.ledger.ConfirmCancel(t.Context(), i.ID, cancelOf(execution.EventKill, 0))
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
		"of an intent never routed": {state: fiefs.StateSuspended, why: executionapp.WhyUnexplained, released: 1, until: func(t *testing.T, f *ledgerFixture) execution.IntentID {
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
			if !again.Repeated || again.Unbooked != "" {
				t.Errorf("reported again, the fill left %+v, want it repeated alone", again.Outcome)
			}
			f.checkKept(t, &tt)
		})
	}
}

// check checks what booking the fill said.
func (l *lateFill) check(t *testing.T, got *executionapp.Booked) {
	t.Helper()
	if got.Repeated || got.Unbooked != l.why {
		t.Errorf("the fill left %+v (repeated: %t), want it told as %q", got.Outcome, got.Repeated, l.why)
	}
	if len(got.Released) != l.released {
		t.Errorf("the fill is said to have released %v, want %d", got.Released, l.released)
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

// TestCancelledOrderWithNothingFilledIsReleased checks that settling such an
// order releases its intent and its reservation once, that a late fill is still
// booked with its breaches, and that the order can then be settled (D-249).
func TestCancelledOrderWithNothingFilledIsReleased(t *testing.T) {
	t.Parallel()
	for name, cancel := range map[string]func(*testing.T, *ledgerFixture) execution.IntentID{
		"accepted": cancelled,
		"killed before the acceptance": func(t *testing.T, f *ledgerFixture) execution.IntentID {
			t.Helper()
			i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 2)
			_, err := f.ledger.ConfirmCancel(t.Context(), i.ID, cancelOf(execution.EventKill, 0))
			noErr(t, "killing", err)
			return i.ID
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := cancel(t, f)
			_, err := f.ledger.Settle(t.Context(), i)
			noErr(t, "settling", err)
			f.wantSettled(t, "released cancelled", "0 0 0 0")
			if _, err = f.ledger.Settle(t.Context(), i); !errors.Is(err, execution.ErrTransition) {
				t.Errorf("settling again with nothing new: %v, want ErrTransition", err)
			}
			late, err := f.fill(t, i, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling late", err)
			if want := []fiefs.Breach{fiefs.BreachPastOrder, fiefs.BreachPastReservation}; !slices.Equal(late.Booking.Breaches, want) {
				t.Errorf("the late fill breached %v, want %v", late.Booking.Breaches, want)
			}
			_, err = f.ledger.Settle(t.Context(), i)
			noErr(t, "settling after the late fill", err)
			f.wantSettled(t, "released committed", "0 100 1 1")
			if got := f.events(t, "fief-1"); got[len(got)-1] != "order.committed" || slices.Index(got, "intent.released") < 0 {
				t.Errorf("events are %v, want the release, then the commit last", got)
			}
		})
	}
}

// wantSettled checks the states of buy-1 and its order, that its reservation was
// released once, and the fief's usage.
func (f *ledgerFixture) wantSettled(t *testing.T, states, usage string) {
	t.Helper()
	if got := one[string](t, f, "SELECT i.state || ' ' || o.state FROM execution.intent i JOIN execution.broker_order o USING (intent_id)"); got != states {
		t.Errorf("the intent and its order are %s, want %s", got, states)
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.reservation WHERE released_at IS NOT NULL"); n != 1 {
		t.Errorf("%d reservations are released, want 1", n)
	}
	if got := f.usage(t, "fief-1"); got != usage {
		t.Errorf("usage is %s, want %s", got, usage)
	}
}

// TestOrderAfterARejectionIsSettled checks that an order the broker filled after
// rejecting it is settled though its reservation is long released.
func TestOrderAfterARejectionIsSettled(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 1)
	_, err := f.ledger.BrokerReject(t.Context(), i.ID)
	noErr(t, "rejecting", err)
	_, err = f.fill(t, i.ID, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling", err)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling", err)
	f.wantSettled(t, "released committed", "0 100 1 1")
}

// TestFillWithinItsMoneyIsBookedWithTheExitUnchecked checks that a fill of more
// units than its order, for less than its reservation holds, is booked while the
// fees can't be read, and that its fief reads back.
func TestFillWithinItsMoneyIsBookedWithTheExitUnchecked(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
	f.sources.down = "fees"
	fill := f.fillOf(t, "exec-1", 3)
	fill.Price = zloty(t, "50")
	got, err := f.fill(t, i, fill)
	noErr(t, "filling", err)
	want := []fiefs.Breach{fiefs.BreachPastOrder, fiefs.BreachPastReservation, fiefs.BreachFeeNotChecked}
	if !slices.Equal(got.Booking.Breaches, want) || len(f.get(t, "fief-1").Fief.Breaches) != len(want) {
		t.Errorf("the fill breached %v, want %v, all of them stored", got.Booking.Breaches, want)
	}
}

// TestCommittedOrderTakesAFillItsCancelConfirmed checks that the store keeps a
// committed order whose cancel confirmed more than is booked, and that a fill
// within that raises no breach.
func TestCommittedOrderTakesAFillItsCancelConfirmed(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
	_, err := f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventCancel, 1))
	noErr(t, "cancelling", err)
	if _, err = f.ledger.Settle(t.Context(), i); !errors.Is(err, execution.ErrFillsPending) {
		t.Errorf("settling before the confirmed fill came: %v, want ErrFillsPending", err)
	}
	// No use case leaves an order so; the row stands for one that did.
	_, err = f.pool.Exec(t.Context(), "UPDATE execution.broker_order SET state = 'committed'")
	noErr(t, "committing by hand", err)
	got, err := f.fill(t, i, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling", err)
	if len(got.Booking.Breaches) != 0 || got.Fief != fiefs.StateActive {
		t.Errorf("the fill breached %v and left the fief %s, want none and active", got.Booking.Breaches, got.Fief)
	}
}

// TestSuspendedFiefOverItsLeaseSellsEverything checks that a fief late fills took
// past its lease reads back, and that the owner's sell-all sells every holding of
// it (D-266).
func TestSuspendedFiefOverItsLeaseSellsEverything(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	f.sources.params[execution.RuleAllowList][execution.ParamInstruments] = ins[0].String() + "," + ins[1].String()
	f.open(t, "fief-1", "1000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 4)
	f.in = ins[1]
	f.buy(t, "fief-1", "buy-2", 4)
	late, err := f.fill(t, "buy-2", f.fillOf(t, "exec-late", 3))
	noErr(t, "filling late", err)
	if late.Fief != fiefs.StateSuspended || !slices.Contains(late.Booking.Breaches, fiefs.BreachPastLease) {
		t.Fatalf("the late fill left the fief %s with %v, want it suspended past its lease", late.Fief, late.Booking.Breaches)
	}
	for _, i := range f.sellAll(t, 2) {
		_, err = f.ledger.Accept(t.Context(), i.ID, orderOf(&i))
		noErr(t, "accepting", err)
		fill := f.fillOf(t, "exec-"+string(i.ID), 1)
		fill.Quantity, fill.Price = i.Quantity, i.Limit
		sold, bad := f.fill(t, i.ID, fill)
		noErr(t, "selling", bad)
		if len(sold.Booking.Breaches) != 0 {
			t.Errorf("the sale breached %v", sold.Booking.Breaches)
		}
		_, err = f.ledger.Settle(t.Context(), i.ID)
		noErr(t, "settling", err)
	}
	r := f.get(t, "fief-1")
	if u := r.Fief.Budget.Usage(); len(r.Lots) != 0 || !u.Cost.IsZero() || !u.Reserved.IsZero() || !u.ExitReserve.IsZero() {
		t.Errorf("sold out, the fief has %d lots and uses %s", len(r.Lots), f.usage(t, "fief-1"))
	}
}

// sellAll has the owner sell what fief-1 holds, so many holdings, and returns the routed
// intents.
func (f *ledgerFixture) sellAll(t *testing.T, holdings int) []execution.Intent {
	t.Helper()
	out, err := f.ledger.SellAll(t.Context(), "fief-1", f.signedSale(t, "fief-1"))
	noErr(t, "selling all", err)
	if len(out.Intents) != holdings || len(out.Unpriced) != 0 {
		t.Errorf("the sell-all makes %d sales and leaves %d holdings, want %d sold", len(out.Intents), len(out.Unpriced), holdings)
	}
	return out.Intents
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
	rest := f.fillOf(t, "exec-2", 1)
	rest.Fee = zloty(t, "0") // the order's one fee came with its first fill
	_, err = f.fill(t, i.ID, rest)
	noErr(t, "filling the rest", err)
	_, err = f.ledger.Settle(t.Context(), i.ID)
	noErr(t, "settling", err)
	want := "fief.propose fief.approve fief.change_rules fief.activate intent.reserved intent.routed fill.booked order.partially_filled fill.booked order.filled order.committed"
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

// TestFillWaitsWhileItsFiefIsUnread checks that a fill isn't booked while nobody can read whose fees
// its fief pays, as its owner's rule may tell them (D-291): nothing changes, and it is booked the next
// time, by the schedule.
func TestFillWaitsWhileItsFiefIsUnread(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 1)
	fill := f.fillOf(t, "exec-1", 1)
	f.sources.down = "fief"
	if _, err := f.fill(t, i, fill); !errors.Is(err, executionapp.ErrFiefUnread) {
		t.Errorf("filling while the fief can't be read = %v, want ErrFiefUnread", err)
	}
	if n, state := one[int](t, f, "SELECT count(*) FROM fiefs.booking WHERE execution_id = 'exec-1'"), f.get(t, "fief-1").Fief.State; n != 0 || state != fiefs.StateActive {
		t.Errorf("%d bookings and the fief is %s, want none and active", n, state)
	}
	f.sources.down = ""
	booked, err := f.fill(t, i, fill)
	noErr(t, "filling again", err)
	if booked.Fief != fiefs.StateActive || len(booked.Booking.Breaches) != 0 {
		t.Errorf("the fief is %s with breaches %v, want it active with none", booked.Fief, booked.Booking.Breaches)
	}
}

// TestFillOfAFiefThatIsGoneIsKept checks that a fill whose fief's account can't be read for good, as
// when its row is gone, isn't tried again in silence: it is kept, and the owner is told of it as of any
// fill that can't be booked.
func TestFillOfAFiefThatIsGoneIsKept(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.sources.down = "fief gone"
	booked, err := f.fill(t, i, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling", err)
	if booked.Unbooked != executionapp.WhyUnreadable {
		t.Fatalf("the fill is kept as %q, want it kept as unreadable", booked.Unbooked)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill WHERE execution_id = 'exec-1'"); n != 1 {
		t.Errorf("%d fills are kept, want 1", n)
	}
}

// TestAccountsKeepTheirOwnExecutionIDs checks that fills with one execution ID on
// two accounts are both booked, a repeat of each is found, and the ID is still
// taken for another order of either account.
func TestAccountsKeepTheirOwnExecutionIDs(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	accounts := map[fiefs.ID]ledger.AccountID{"fief-1": "account-1", "fief-2": "account-2"}
	f.on = accounts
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
		f.wantTaken(t, fief, other.ID, order, f.fillOf(t, "exec-1", 1))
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
	if err != nil || got.Unbooked != executionapp.WhyUnexplained {
		t.Fatalf("a fill of an unrouted intent: %+v, %v, want it unexplained", got.Outcome, err)
	}
	got, err = f.fill(t, right, f.fillOf(t, "exec-1", 1))
	if err != nil || got.Repeated {
		t.Errorf("the same fill of the right intent: repeated %t, %v, want it booked", got.Repeated, err)
	}
	f.get(t, "fief-1")
}
