package main

import (
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestRouteChecksTheRulesAgain routes an intent that was left reserved: the rules
// that deny it by now release it and are kept, one that can't be checked or whose
// policy changed stays reserved, and an expired one is only expired.
func TestRouteChecksTheRulesAgain(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		change func(*testing.T, *ledgerFixture)
		want   error
		state  execution.State
		stored string
	}{
		"allowed":  {change: func(*testing.T, *ledgerFixture) {}, state: execution.StateRouted, stored: "allow -"},
		"denied":   {change: func(t *testing.T, f *ledgerFixture) { t.Helper(); f.quoteAt(t, "200") }, state: execution.StateReleased, stored: "deny price-band -"},
		"no quote": {change: func(_ *testing.T, f *ledgerFixture) { f.sources.market.Quote = nil }, want: executionapp.ErrUnavailable, state: execution.StateReserved},
		"no rules": {change: func(_ *testing.T, f *ledgerFixture) { f.sources.down = "policy" }, want: executionapp.ErrUnavailable, state: execution.StateReserved},
		"expired":  {change: func(_ *testing.T, f *ledgerFixture) { f.at = f.at.Add(time.Hour) }, want: executionapp.ErrExpired, state: execution.StateReserved},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
			s.ExpiresAt = f.at.Add(time.Hour)
			_, err := f.ledger.Submit(t.Context(), s)
			noErr(t, "submitting", err)
			tt.change(t, f)
			out, err := f.ledger.Route(t.Context(), "buy-1")
			if !errors.Is(err, tt.want) || (len(out.Released) == 1) != (tt.state == execution.StateReleased) {
				t.Errorf("routing: %v, and released %v, want %v", err, out.Released, tt.want)
			}
			if got := f.intentState(t, "buy-1"); got != string(tt.state) {
				t.Errorf("the intent is %s, want %s", got, tt.state)
			}
			got := one[string](t, f, "SELECT COALESCE((SELECT concat_ws(' ', outcome, CASE outcome WHEN 'deny' THEN array_to_string(rules, ',') END, COALESCE(approval_ref, '-')) FROM execution.routing_decision), '')")
			if got != tt.stored {
				t.Errorf("the routing decision is stored as %q, want %q", got, tt.stored)
			}
			r := f.get(t, "fief-1")
			if held := len(r.Fief.Budget.Reservations()); (held == 0) != (tt.state == execution.StateReleased) {
				t.Errorf("the fief holds %d reservations with the intent %s", held, tt.state)
			}
		})
	}
}

// TestExpiredIntentIsRefused checks that an intent sent past its own expiry is no
// intent, and that the owner can't approve one that expired since.
func TestExpiredIntentIsRefused(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
	s.ExpiresAt = f.at
	if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, execution.ErrInvalidIntent) {
		t.Errorf("submitting an expired intent: %v, want ErrInvalidIntent", err)
	}
	s.ExpiresAt = f.at.Add(time.Second)
	_, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	f.at = f.at.Add(time.Second)
	if _, err = f.ledger.Approve(t.Context(), "buy-1", newApproval()); !errors.Is(err, executionapp.ErrExpired) {
		t.Errorf("approving an expired intent: %v, want ErrExpired", err)
	}
	_, err = f.ledger.Expire(t.Context(), "buy-1")
	noErr(t, "expiring", err)
}

// TestWaitingIntentsOfEveryFiefAreListed checks what a restart finds: every intent
// that holds a reservation and is no order yet, also with rows that can't be read.
func TestWaitingIntentsOfEveryFiefAreListed(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	f.route(t, "fief-1", "routed", execution.SideBuy, 1)
	expires := f.at.Add(time.Hour)
	s := f.submission(t, "fief-1", "reserved", execution.SideBuy, 1)
	s.ExpiresAt = expires
	_, err := f.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	f.submit(t, "fief-2", "awaiting", execution.SideBuy, 1)
	f.exec(t, "UPDATE execution.intent SET isin = '?'")
	got, err := f.ledger.Waiting(t.Context())
	noErr(t, "listing", err)
	ends := time.Date(2036, time.January, 1, 0, 0, 0, 0, time.UTC)
	want := []executionapp.Waiting{
		{Intent: "awaiting", Fief: "fief-2", Origin: execution.OriginAgent, State: execution.StateAwaitingApproval, SubmittedAt: f.at, Install: "uid-of-agent-1", ExpiresAt: f.sources.market.Closes, ScopeEndsAt: ends},
		{Intent: "reserved", Fief: "fief-1", Origin: execution.OriginAgent, State: execution.StateReserved, SubmittedAt: f.at, Install: "uid-of-agent-1", ExpiresAt: expires, ScopeEndsAt: ends},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the waiting intents (-want +got):\n%s", diff)
	}
	if fee := one[string](t, f, "SELECT string_agg(DISTINCT trim_scale(max_fee)::text, ' ') FROM execution.intent"); fee != "1" {
		t.Errorf("the fees the agents expected are stored as %q, want 1", fee)
	}
}

// TestRulesThatChangedMeanwhileDecideNothing changes the version of the rules, or
// lets the market data grow old, after they were read and before the fief is held:
// submitting, approving and routing are refused, and store nothing.
func TestRulesThatChangedMeanwhileDecideNothing(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*ledgerFixture){
		"the rules":       func(f *ledgerFixture) { f.sources.version = "test-2" },
		"the market data": func(f *ledgerFixture) { f.at = f.at.Add(11 * time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "auto", "5000", fiefs.ModeAutotrade)
			f.open(t, "owner", "5000", fiefs.ModeApproveEach)
			f.submit(t, "auto", "reserved", execution.SideBuy, 1)
			f.submit(t, "owner", "awaiting", execution.SideBuy, 1)
			before := f.everything(t)
			f.sources.onMarket = func() { change(f) }
			_, submitted := f.ledger.Submit(t.Context(), f.submission(t, "auto", "new", execution.SideBuy, 1))
			f.sources.version = "test-1"
			// The lease has no room for it, so it is a denial that isn't stored.
			_, denied := f.ledger.Submit(t.Context(), f.submission(t, "auto", "big", execution.SideBuy, 60))
			f.sources.version = "test-1"
			_, approved := f.ledger.Approve(t.Context(), "awaiting", newApproval())
			f.sources.version = "test-1"
			_, routed := f.ledger.Route(t.Context(), "reserved")
			for doing, err := range map[string]error{"submitting": submitted, "submitting too much": denied, "approving": approved, "routing": routed} {
				if !errors.Is(err, executionapp.ErrUnavailable) {
					t.Errorf("%s: %v, want ErrUnavailable", doing, err)
				}
			}
			if diff := cmp.Diff(before, f.everything(t)); diff != "" {
				t.Errorf("something was stored (-before +after):\n%s", diff)
			}
		})
	}
}

// TestLeasesAndCashAreOfOneMoment compounds a gain while a fief of the same sleeve
// is approved, between the reading of the leases and that of the cash: the approval
// counts the raised lease, and is refused when the fiefs never stand still.
func TestLeasesAndCashAreOfOneMoment(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	to := fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "6000"), DrawdownLimit: kernel.NewDecimal(20, 0)}
	_, _, err := f.ledger.ChangeSettings(t.Context(), "fief-1", &to, newApproval())
	noErr(t, "changing the settings", err)
	f.propose(t, "fief-2", "5048")
	f.sources.cash = zloty(t, "10000")
	f.sources.onCash = func() {
		f.sources.onCash = nil
		f.sellAt(t, "gain", "105")
		f.sources.cash = zloty(t, "10048")
	}
	if err = f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)); !errors.Is(err, fiefsapp.ErrSleeveCash) {
		t.Errorf("approving 5,048 PLN beside 5,048 with 10,048 in the sleeve: %v, want ErrSleeveCash", err)
	}
	f.sources.cash = zloty(t, "20000")
	f.sources.onCash = func() { f.exec(t, "UPDATE fiefs.fief SET version = version + 1 WHERE fief_id = 'fief-1'") }
	if err = f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)); !errors.Is(err, fiefsapp.ErrSleeveBusy) {
		t.Errorf("approving while the sleeve keeps changing: %v, want ErrSleeveBusy", err)
	}
	f.sources.onCash = nil
	noErr(t, "approving when it stands still", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
}

// TestLotKeepsWhenItWasOpened checks that a lot has the time of its fill, and keeps
// it when a part of it is sold.
func TestLotKeepsWhenItWasOpened(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	opened := f.at
	f.buy(t, "fief-1", "buy-1", 3)
	f.at = f.at.Add(time.Minute)
	i := f.place(t, "fief-1", "sell-1", execution.SideSell, 1)
	_, err := f.fill(t, i, f.fillOf(t, "exec-sell", 1))
	noErr(t, "selling a part", err)
	if !one[bool](t, f, "SELECT units = 2 AND opened_at = $1 FROM fiefs.lot", opened) {
		t.Error("the lot left doesn't have the time of its buy")
	}
}

// TestLotsOfOneDaySellByTheirFills checks that of two buys of one day the one the
// broker filled first is sold first, read back from the database, though as text
// the key of order 10 comes before that of order 9. A row without its fill's time
// still reads, and goes first.
func TestLotsOfOneDaySellByTheirFills(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		forget string
		cost   string
	}{"with their times": {cost: "400"}, "one stored without": {forget: "sim-10-fill", cost: "500"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			for n, buy := range []struct{ fill, price string }{{"sim-9-fill", "50"}, {"sim-10-fill", "40"}} {
				f.at = f.at.Add(time.Minute)
				i := f.place(t, "fief-1", "buy-"+strconv.Itoa(n), execution.SideBuy, 10)
				fill := f.fillOf(t, buy.fill, 10)
				fill.Price = zloty(t, buy.price)
				_, err := f.fill(t, i, fill)
				noErr(t, "buying", err)
				_, err = f.ledger.Settle(t.Context(), i)
				noErr(t, "settling", err)
			}
			if tt.forget != "" {
				f.exec(t, "UPDATE fiefs.lot SET opened_at = NULL WHERE execution_id = '"+tt.forget+"'")
			}
			f.at = f.at.Add(time.Minute)
			i := f.place(t, "fief-1", "sell-1", execution.SideSell, 10)
			_, err := f.fill(t, i, f.fillOf(t, "sim-11-fill", 10))
			noErr(t, "selling", err)
			if got := f.get(t, "fief-1").Lots; len(got) != 1 || !got[0].Cost.Equal(zloty(t, tt.cost)) {
				t.Errorf("the lot left is %v, want one of cost %s", got, tt.cost)
			}
		})
	}
}

// TestHoldingGoneIsDamage checks that a lot of an instrument the fief doesn't hold
// is told, also when the fief's totals agree. The schema refuses one too (D-248).
func TestHoldingGoneIsDamage(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 1)
	f.exec(t, "ALTER TABLE fiefs.lot DROP CONSTRAINT lot_fief_id_isin_symbol_fkey", "DELETE FROM fiefs.holding", "UPDATE fiefs.fief SET exit_reserve = 0")
	if _, err := f.fiefs.Get(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrCorrupt) {
		t.Errorf("reading a fief with a lot of nothing it holds: %v, want ErrCorrupt", err)
	}
}

// TestRepeatedFillTellsItsUnvaluedFlow checks that a fill reported again says that
// its sweep has no value yet, until it has.
func TestRepeatedFillTellsItsUnvaluedFlow(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sources.down = "value"
	f.sweep(t, "sale-1")
	again := func() executionapp.Booked {
		fill := f.fillOf(t, "exec-sale-1", 10)
		fill.Price = zloty(t, "120")
		got, err := f.fill(t, "sale-1", fill)
		noErr(t, "filling again", err)
		return got
	}
	if got := again(); !got.Repeated || !got.Unvalued {
		t.Errorf("the fill again is repeated: %t, unvalued: %t, want both", got.Repeated, got.Unvalued)
	}
	f.sources.down = ""
	if got := again(); !got.Repeated || got.Unvalued {
		t.Errorf("the fill again is repeated: %t, unvalued: %t, want it valued", got.Repeated, got.Unvalued)
	}
}

// TestStoreTellsTheDatabasesTime checks that the time goes on within a transaction.
func TestStoreTellsTheDatabasesTime(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	store := executionapp.Fiefs(f.store.Store)
	first := one[time.Time](t, f, "SELECT clock_timestamp()")
	got, err := store.Now(t.Context())
	noErr(t, "reading the time", err)
	if last := one[time.Time](t, f, "SELECT clock_timestamp()"); got.Before(first) || got.After(last) {
		t.Errorf("the store says %s, want it between %s and %s", got, first, last)
	}
}

// unreleasable are the ways an intent can be damaged so that it isn't released,
// with their repairs.
func unreleasable() map[string]damage {
	return map[string]damage{
		"unreadable": {
			do:   []string{"UPDATE execution.intent SET isin = '?' WHERE intent_id = 'damaged'"},
			undo: []string{"UPDATE execution.intent SET isin = (SELECT isin FROM execution.intent WHERE intent_id = 'sound') WHERE intent_id = 'damaged'"},
		},
		"of no reservation": {
			do:   asOwner("execution.policy_decision", "UPDATE execution.policy_decision SET reservation_id = 'gone' WHERE intent_id = 'damaged'"),
			undo: asOwner("execution.policy_decision", "UPDATE execution.policy_decision SET reservation_id = 'damaged' WHERE intent_id = 'damaged'"),
		},
	}
}

// damagedSibling opens fief-1 with the order buy-1, an intent damaged by d and a
// sound one, both reserved.
func (f *ledgerFixture) damagedSibling(t *testing.T, d damage) *execution.Order {
	t.Helper()
	order := f.openWithOrder(t)
	f.submit(t, "fief-1", "damaged", execution.SideBuy, 1)
	f.submit(t, "fief-1", "sound", execution.SideBuy, 1)
	f.exec(t, d.do...)
	return order
}

// TestDamagedIntentKeepsNoFiefFromBeingStopped stops a fief one of whose intents
// can't be read or released, in every way there is: it is stopped, the other intent released
// and the damaged one told, which is released once it is repaired (D-248).
func TestDamagedIntentKeepsNoFiefFromBeingStopped(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(*testing.T, *ledgerFixture, *execution.Order) (executionapp.Outcome, error){
		"suspend": func(t *testing.T, f *ledgerFixture, _ *execution.Order) (executionapp.Outcome, error) {
			t.Helper()
			return f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
		},
		"revoke": func(t *testing.T, f *ledgerFixture, _ *execution.Order) (executionapp.Outcome, error) {
			t.Helper()
			return f.ledger.Revoke(t.Context(), revoking("fief-1"))
		},
		"kill": func(t *testing.T, f *ledgerFixture, _ *execution.Order) (executionapp.Outcome, error) {
			t.Helper()
			out, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
			return out["fief-1"], err
		},
		"a breaching fill": func(t *testing.T, f *ledgerFixture, o *execution.Order) (executionapp.Outcome, error) {
			t.Helper()
			fill := f.fillOf(t, "exec-dear", 1)
			fill.Price = zloty(t, "120")
			booked, err := f.ledger.Fill(t.Context(), "buy-1", o, fill)
			if !slices.Contains(booked.Booking.Breaches, fiefs.BreachPastLimit) {
				t.Errorf("the fill breached %v, want its limit told", booked.Booking.Breaches)
			}
			return booked.Outcome, err //nolint:wrapcheck // the test reads the ledger's own error
		},
	} {
		for kind, d := range unreleasable() {
			t.Run(name+"/"+kind, func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				out, err := stop(t, f, f.damagedSibling(t, d))
				noErr(t, "stopping", err)
				f.wantStoppedAround(t, &out, d)
			})
		}
	}
}

// wantStoppedAround checks that fief-1 was stopped, and that the damaged intent is
// released once it is repaired.
func (f *ledgerFixture) wantStoppedAround(t *testing.T, out *executionapp.Outcome, d damage) {
	t.Helper()
	if !slices.Equal(out.Released, []execution.IntentID{"sound"}) || !slices.Equal(out.Unreleased, []execution.IntentID{"damaged"}) || len(out.Cancel) != 1 {
		t.Errorf("stopping left %+v, want sound released, damaged told and an order to cancel", out)
	}
	if got := f.get(t, "fief-1").Fief.State; got != out.Fief || got == fiefs.StateActive {
		t.Errorf("the fief is %s and said to be %s, want it stopped", got, out.Fief)
	}
	f.exec(t, d.undo...)
	again, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "stopping again after the repair", err)
	if !slices.Equal(again.Released, []execution.IntentID{"damaged"}) {
		t.Errorf("stopping again released %v, want the repaired intent", again.Released)
	}
}
