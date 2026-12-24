package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// damage is a change made by hand to the rows a fill needs, and what repairs it.
type damage struct {
	do, undo []string
	// intentRead says the intent can still be read, so the kept fill has its
	// instrument.
	intentRead bool
}

// asOwner is sql with the triggers of table off, as only the schema's owner can.
func asOwner(table, sql string) []string {
	return []string{"ALTER TABLE " + table + " DISABLE TRIGGER USER", sql, "ALTER TABLE " + table + " ENABLE TRIGGER USER"}
}

// damages are the kinds of damage, by what is damaged. The fief holds one unit,
// and its order buy-1 of 5 units is filled with one.
func damages() map[string]damage {
	return map[string]damage{
		"the fief's totals": {
			do: []string{"UPDATE fiefs.fief SET reserved = reserved + 1"}, undo: []string{"UPDATE fiefs.fief SET reserved = reserved - 1"}, intentRead: true,
		},
		"the fief's lots": {
			do: []string{"UPDATE fiefs.lot SET units = units + 1"}, undo: []string{"UPDATE fiefs.lot SET units = units - 1"}, intentRead: true,
		},
		"a reservation": {
			do:   []string{"UPDATE fiefs.reservation SET isin = '?' WHERE reservation_id = 'buy-1'"},
			undo: []string{"UPDATE fiefs.reservation r SET isin = i.isin FROM execution.intent i WHERE reservation_id = 'buy-1' AND intent_id = 'buy-1'"}, intentRead: true,
		},
		"the history, so that it takes no breach": {
			do:   []string{"INSERT INTO fiefs.breach VALUES ('fief-1', 2, 'past_order', '', now())"},
			undo: asOwner("fiefs.breach", "DELETE FROM fiefs.breach WHERE execution_id = ''"), intentRead: true,
		},
		"the intent": {
			do:   []string{"UPDATE execution.intent SET isin = '?' WHERE intent_id = 'buy-1'"},
			undo: []string{"UPDATE execution.intent SET isin = (SELECT isin FROM fiefs.reservation WHERE reservation_id = 'buy-1') WHERE intent_id = 'buy-1'"},
		},
		"the intent's decision": {
			do:   asOwner("execution.policy_decision", "UPDATE execution.policy_decision SET rules = ARRAY[NULL]::text[] WHERE intent_id = 'buy-1'"),
			undo: asOwner("execution.policy_decision", "UPDATE execution.policy_decision SET rules = '{}' WHERE intent_id = 'buy-1'"),
		},
		"the intent's decision, gone": {
			do: asOwner("execution.policy_decision", "DELETE FROM execution.policy_decision WHERE intent_id = 'buy-1'"),
			undo: []string{`INSERT INTO execution.policy_decision (
					intent_id, outcome, rules, policy_version, reservation_id, decided_at, band_price, band_currency, band_basis, band_age_days, band_tick)
				SELECT 'buy-1', outcome, rules, policy_version, 'buy-1', decided_at, band_price, band_currency, band_basis, band_age_days, band_tick FROM execution.policy_decision WHERE intent_id = 'held'`},
		},
		"the order": {
			do:   []string{"UPDATE execution.broker_order SET units = repeat('9', 500)::numeric WHERE intent_id = 'buy-1'"},
			undo: []string{"UPDATE execution.broker_order SET units = 5 WHERE intent_id = 'buy-1'"},
		},
		"the order's fills": {
			do:   asOwner("execution.fill", "UPDATE execution.fill SET filled_at = 'infinity' WHERE intent_id = 'buy-1'"),
			undo: asOwner("execution.fill", "UPDATE execution.fill SET filled_at = booked_at WHERE intent_id = 'buy-1'"),
		},
		"the order's fills, so that it takes no more": {
			do:   asOwner("execution.fill", "UPDATE execution.fill SET seq = 2 WHERE intent_id = 'buy-1'"),
			undo: asOwner("execution.fill", "UPDATE execution.fill SET seq = 1 WHERE intent_id = 'buy-1'"), intentRead: true,
		},
	}
}

// exec runs the statements in one transaction.
func (f *ledgerFixture) exec(t *testing.T, sql ...string) {
	t.Helper()
	tx, err := f.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	// A statement that fails ends the test, which then waits for the connection.
	defer func() {
		if undone := tx.Rollback(context.WithoutCancel(t.Context())); undone != nil && !errors.Is(undone, pgx.ErrTxClosed) {
			t.Errorf("rolling back: %v", undone)
		}
	}()
	for _, s := range sql {
		_, err = tx.Exec(t.Context(), s)
		noErr(t, s, err)
	}
	noErr(t, "committing", tx.Commit(t.Context()))
}

// openWithOrder opens fief-1 holding one unit, with the order buy-1 of 5 units
// filled with one, and returns the order as the broker names it.
func (f *ledgerFixture) openWithOrder(t *testing.T) *execution.Order {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "held", 1)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 5)
	order := orderOf(&i)
	_, err := f.ledger.Accept(t.Context(), i.ID, order)
	noErr(t, "accepting", err)
	_, err = f.ledger.Fill(t.Context(), i.ID, order, f.fillOf(t, "exec-first", 1))
	noErr(t, "filling", err)
	return order
}

// TestFillIsKeptUntilItsRowsAreRepaired damages in turn each kind of row a fill
// needs: the fill is kept once with its event, suspends the fief and changes
// nothing else, and is booked once when the rows are repaired, the oldest first (D-247).
func TestFillIsKeptUntilItsRowsAreRepaired(t *testing.T) {
	t.Parallel()
	for name, tt := range damages() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			order := f.openWithOrder(t)
			f.exec(t, tt.do...)
			before := f.booked(t)
			// Both raise a breach, the last by its units and the early one by its price.
			// The last is reported first.
			last, first := f.fillOf(t, "exec-last", 4), f.fillOf(t, "exec-early", 1)
			first.At, first.Price = f.at.Add(-1), zloty(t, "101")
			for _, fill := range []*execution.Fill{last, first} {
				f.wantKept(t, order, fill, tt.intentRead)
			}
			if got := one[string](t, f, "SELECT state || ' ' || suspension FROM fiefs.fief"); got != "suspended reconciliation_mismatch" {
				t.Errorf("a fill that couldn't be booked left the fief %s, want it suspended for the reconciler", got)
			}
			if after := f.booked(t); after != before {
				t.Errorf("fills that couldn't be booked took the books from %s to %s", before, after)
			}
			if got, err := f.ledger.BookKept(t.Context(), "fief-1"); len(got) != 0 || (!errors.Is(err, fiefsapp.ErrCorrupt) && !errors.Is(err, executionapp.ErrCorrupt) && !errors.Is(err, executionapp.ErrUnknownIntent)) {
				t.Errorf("booking %d kept fills before the repair: %v, want none and the damage told", len(got), err)
			}
			f.exec(t, tt.undo...)
			f.wantBookedInOrder(t, order, []*execution.Fill{first, last})
		})
	}
}

// booked counts the rows that booking a fill adds, with what the fiefs use.
func (f *ledgerFixture) booked(t *testing.T) string {
	t.Helper()
	return one[string](t, f, `
		SELECT concat_ws(' ', (SELECT count(*) FROM fiefs.booking), (SELECT count(*) FROM execution.fill), (SELECT sum(cost) + sum(reserved) FROM fiefs.fief))`)
}

// wantKept reports a fill of buy-1 twice and checks that it is kept once.
func (f *ledgerFixture) wantKept(t *testing.T, order *execution.Order, fill *execution.Fill, intentRead bool) {
	t.Helper()
	for n := range 2 {
		got, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
		noErr(t, "filling", err)
		if (got.Unbooked == executionapp.WhyUnreadable) != (n == 0) || got.Repeated != (n == 1) {
			t.Errorf("report %d of %s left %+v (repeated: %t), want it kept once as unreadable", n, fill.ID, got.Outcome, got.Repeated)
		}
	}
	row := one[string](t, f, `
		SELECT concat_ws(' ', why, account_id, broker_order_id, fief_id, intent_id, trim_scale(units), trim_scale(price), trim_scale(fee), trim_scale(order_units),
			trim_scale(order_limit), currency, filled_at = $2, side IS NOT NULL AND isin IS NOT NULL AND symbol IS NOT NULL)
		FROM execution.unbooked_fill WHERE execution_id = $1`, string(fill.ID), fill.At)
	named := map[bool]string{true: "t", false: "f"}[intentRead]
	if want := fmt.Sprintf("unreadable account-1 order-buy-1 fief-1 buy-1 %s %s 1 5 100 PLN t %s", fill.Quantity.Decimal(), fill.Price.Amount(), named); row != want {
		t.Errorf("the fill is kept as %q, want %q", row, want)
	}
	if n := f.fillEvents(t, "fill.unreadable", fill.ID); n != 1 {
		t.Errorf("%d events say %s is kept, want 1", n, fill.ID)
	}
}

// fillEvents counts the events of a kind that name the fill.
func (f *ledgerFixture) fillEvents(t *testing.T, kind string, fill fiefs.FillID) int {
	t.Helper()
	return one[int](t, f, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1 AND args->'event'->>'Fill' = $2", kind, string(fill))
}

// wantBookedInOrder books the kept fills of fief-1, twice, and checks that each
// is booked once and in this order, and that a repeated report finds it booked.
func (f *ledgerFixture) wantBookedInOrder(t *testing.T, order *execution.Order, fills []*execution.Fill) {
	t.Helper()
	got, err := f.ledger.BookKept(t.Context(), "fief-1")
	noErr(t, "booking the kept fills", err)
	if len(got) != len(fills) {
		t.Fatalf("%d fills were booked, want %d", len(got), len(fills))
	}
	for i, fill := range fills {
		if got[i].Fill != fill.ID || got[i].Intent != "buy-1" || got[i].Repeated || got[i].Unbooked != "" {
			t.Errorf("booking %s left %+v", fill.ID, got[i])
		}
	}
	f.wantSuspendedWith(t, &got[len(got)-1], fills)
	if again, err := f.ledger.BookKept(t.Context(), "fief-1"); len(again) != 0 || err != nil {
		t.Errorf("booking again booked %d fills: %v, want none", len(again), err)
	}
	f.wantRepeated(t, order, fills)
}

// wantSuspendedWith checks that the last fill suspended fief-1, and that buy-1
// and the fief have the fills, in their order.
func (f *ledgerFixture) wantSuspendedWith(t *testing.T, last *executionapp.KeptFill, fills []*execution.Fill) {
	t.Helper()
	if !slices.Contains(last.Booking.Breaches, fiefs.BreachPastOrder) || last.Fief != fiefs.StateSuspended {
		t.Errorf("the fill past its order breached %v and left the fief %s", last.Booking.Breaches, last.Fief)
	}
	want := make([]string, 0, 1+len(fills))
	want = append(want, "exec-first")
	for _, fill := range fills {
		want = append(want, string(fill.ID))
	}
	stored := one[[]string](t, f, "SELECT array_agg(execution_id ORDER BY seq) FROM execution.fill WHERE intent_id = 'buy-1'")
	if diff := cmp.Diff(want, stored); diff != "" {
		t.Errorf("the order's fills (-want +got):\n%s", diff)
	}
	if units := one[string](t, f, "SELECT trim_scale(units)::text FROM fiefs.holding"); units != "7" {
		t.Errorf("the fief holds %s units, want the 2 it had and the 5 kept", units)
	}
}

// wantRepeated reports fills of buy-1 again and checks that each was booked once.
func (f *ledgerFixture) wantRepeated(t *testing.T, order *execution.Order, fills []*execution.Fill) {
	t.Helper()
	for _, fill := range fills {
		repeat, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
		noErr(t, "filling again", err)
		if n := f.fillEvents(t, "fill.booked", fill.ID); !repeat.Repeated || n != 1 {
			t.Errorf("%s reported again: repeated %t, booked by %d events, want it repeated and booked once", fill.ID, repeat.Repeated, n)
		}
	}
}

// TestBookedFillIsNotKeptAgain checks that a report repeated after the damage
// finds the fill booked, and that one the database can't store stays an error.
func TestBookedFillIsNotKeptAgain(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	f.exec(t, damages()["the fief's totals"].do...)
	again, err := f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-first", 1))
	noErr(t, "filling again", err)
	if !again.Repeated || again.Unbooked != "" {
		t.Errorf("a booked fill reported again left %+v (repeated: %t), want it repeated", again.Outcome, again.Repeated)
	}
	unfit := f.fillOf(t, "exec-2", 1)
	unfit.Quantity = quantity(0)
	if _, err = f.ledger.Fill(t.Context(), "buy-1", order, unfit); !errors.Is(err, execution.ErrInvalidFill) {
		t.Errorf("a fill of no units: %v, want ErrInvalidFill", err)
	}
	f.outbox.fails = "fill.unreadable"
	if _, err = f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-2", 1)); !errors.Is(err, errOutboxDown) {
		t.Errorf("a fill whose event can't be stored: %v, want errOutboxDown", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.unbooked_fill"); n != 0 {
		t.Errorf("%d fills are kept, want none", n)
	}
}

// TestKeptFillEndsWhereItBelongs checks that a fill kept for unreadable rows goes
// where it would have gone: to the account once the fief is handed over, to the
// reconciler for an intent never routed.
func TestKeptFillEndsWhereItBelongs(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		until func(*testing.T, *ledgerFixture) execution.IntentID
		why   executionapp.Why
	}{
		"handed over":  {why: executionapp.WhyOutsideFief, until: lateFills()["to a fief handed over"].until},
		"never routed": {why: executionapp.WhyUnexplained, until: lateFills()["of an intent never routed"].until},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			i := tt.until(t, f)
			order := &execution.Order{BrokerID: "order-buy-1", Account: "account-1", Quantity: quantity(2), Limit: zloty(t, "100")}
			f.exec(t, "UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric")
			kept, err := f.ledger.Fill(t.Context(), i, order, f.fillOf(t, "exec-late", 1))
			noErr(t, "filling", err)
			f.exec(t, "UPDATE fiefs.fief SET shortfall = 0")
			got, err := f.ledger.BookKept(t.Context(), "fief-1")
			noErr(t, "booking the kept fill", err)
			if kept.Unbooked != executionapp.WhyUnreadable || len(got) != 1 || got[0].Unbooked != tt.why {
				t.Errorf("the kept fill ended as %+v, want it %s", got, tt.why)
			}
			if again, err := f.ledger.BookKept(t.Context(), "fief-1"); len(again) != 0 || err != nil {
				t.Errorf("booking again booked %d fills: %v, want none", len(again), err)
			}
		})
	}
}

// TestKeptFillOnAnotherAccountIsKeptForThat checks that a kept fill that turns out
// to be on another account than the fief's is kept for that reason instead, while
// the others are booked.
func TestKeptFillOnAnotherAccountIsKeptForThat(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	other := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
	wrong := orderOf(&other)
	wrong.Account = "account-2"
	f.exec(t, damages()["the fief's totals"].do...)
	early := f.fillOf(t, "exec-early", 1)
	early.At = f.at.Add(-1)
	_, err := f.ledger.Fill(t.Context(), other.ID, wrong, early)
	noErr(t, "filling on another account", err)
	_, err = f.ledger.Fill(t.Context(), "buy-1", order, f.fillOf(t, "exec-2", 1))
	noErr(t, "filling", err)
	f.exec(t, damages()["the fief's totals"].undo...)
	got, err := f.ledger.BookKept(t.Context(), "fief-1")
	noErr(t, "booking the kept fills", err)
	if len(got) != 2 || got[0].Unbooked != executionapp.WhyOtherAccount || got[1].Unbooked != "" || got[1].Repeated {
		t.Errorf("the kept fills ended as %+v, want the first kept for its account and the second booked", got)
	}
	if again, err := f.ledger.BookKept(t.Context(), "fief-1"); len(again) != 0 || err != nil {
		t.Errorf("booking again booked %d fills: %v, want none", len(again), err)
	}
}

// TestKeptFillAnotherOrderHasHoldsUpNoOther checks that a kept fill whose ID was
// booked to another order since is kept for that, once, while the others are booked.
func TestKeptFillAnotherOrderHasHoldsUpNoOther(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	order := f.openWithOrder(t)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	other := f.place(t, "fief-2", "buy-2", execution.SideBuy, 1)
	f.exec(t, "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	early := f.fillOf(t, "exec-early", 1)
	early.At = f.at.Add(-1)
	for _, fill := range []*execution.Fill{early, f.fillOf(t, "exec-2", 1)} {
		_, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
		noErr(t, "filling", err)
	}
	_, err := f.fill(t, other, early)
	noErr(t, "filling the other order", err)
	f.exec(t, "UPDATE fiefs.fief SET reserved = reserved - 1 WHERE fief_id = 'fief-1'")
	got, err := f.ledger.BookKept(t.Context(), "fief-1")
	noErr(t, "booking the kept fills", err)
	if len(got) != 2 || got[0].Unbooked != executionapp.WhyTaken || got[1].Unbooked != "" || got[1].Repeated {
		t.Errorf("the kept fills ended as %+v, want the first kept as taken and the second booked", got)
	}
	if again, err := f.ledger.BookKept(t.Context(), "fief-1"); len(again) != 0 || err != nil {
		t.Errorf("booking again booked %d fills: %v, want none", len(again), err)
	}
}

// TestFiefTradesOnOneAccount checks that an order on another account than the
// fief's is refused, and leaves nothing.
func TestFiefTradesOnOneAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.openWithOrder(t)
	other := f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
	wrong := orderOf(&other)
	wrong.Account = "account-2"
	before := f.booked(t)
	if _, err := f.ledger.Accept(t.Context(), other.ID, wrong); !errors.Is(err, executionapp.ErrOtherAccount) {
		t.Errorf("accepting on another account: %v, want ErrOtherAccount", err)
	}
	if after := f.booked(t); after != before {
		t.Errorf("the books went from %s to %s", before, after)
	}
}
