package main

import (
	"testing"
	"time"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// What an item of agent trading stands for outlasts what found it.

// TestAnOutageIsToldOfOnceWhicheverSideFails has the broker and the books fail in turn: the
// account isn't compared either way, so its item doesn't open again.
func TestAnOutageIsToldOfOnceWhicheverSideFails(t *testing.T) {
	t.Parallel()
	const late = "broker-comparison-late account-1"
	f := newTold(t)
	f.holds(t)
	f.conn.Disconnect()
	f.tryOnce(t, f.params.Stale+time.Minute)
	f.wantOpen(t, late)
	for _, side := range []executionapp.FailedSide{executionapp.FailedLedger, executionapp.FailedBroker} {
		_, err := f.pool.Exec(t.Context(), "INSERT INTO execution.reconciliation (account_id, started_at, finished_at, failed) VALUES ('account-1', $1, $1, $2)", f.clock.now(), string(side))
		noErr(t, "a comparison that fails", err)
		if n := len(f.wantOpen(t, late)[late].Changes); n != 1 {
			t.Errorf("after %s failed the outage was told of %d times, want once", side, n)
		}
	}
}

// TestReportsWithoutAReferenceAreToldOfApart has the broker send two events that name no order.
func TestReportsWithoutAReferenceAreToldOfApart(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	for _, id := range []fiefs.FillID{"direct-1", "direct-2"} {
		e := f.directFill(t, id)
		e.Side = ""
		f.conn.Report(e)
	}
	f.run(t)
	found := 0
	for _, it := range f.sweep(t) {
		if it.Kind == attentiondomain.KindBrokerReportUnbooked && it.State() == attentiondomain.StateOpen {
			found++
		}
	}
	if found != 2 {
		t.Errorf("%d items tell of two reports", found)
	}
}

// TestWhatDiffersOutlivesItsFief has units missing at the broker and an order nobody can
// account for on an account whose last fief is then revoked and handed over, and whose trading
// connection is gone: the causes stand, and so do the items.
func TestWhatDiffersOutlivesItsFief(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.buyAndSaleForgotten(t, 0)
	f.wantOpen(t, "fief-suspended account-1/fief-1", "order-unaccounted account-1/buy-1", "order-unaccounted account-1/sell-1")
	f.byHand = true
	_, err := f.pool.Exec(t.Context(), `INSERT INTO execution.difference (reconciliation_id, seq, kind, client_ref, isin, symbol, ledger_has, broker_has, since, confirmed)
		SELECT max(reconciliation_id), 99, 'other_units', '', 'IE00TEST0001', 'ETF1', 2, 1, now(), true FROM execution.reconciliation WHERE failed = ''`)
	noErr(t, "a difference", err)
	f.notices = noticesOf(t, f.ledgerFixture, nil, noTroubles{}, f.clock.now) // the core started again without it
	_, err = f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET state = 'revoked', suspension = '', reserved = 0, cost = 0, exit_reserve = 0, handed_over_at = now(), handed_over_cost = 0, handed_over_exit = 0 WHERE fief_id = 'fief-1'")
	noErr(t, "handing the fief over", err)
	f.wantOpen(t, "broker-difference-left account-1/units/IE00TEST0001/ETF1", "order-unaccounted account-1/buy-1", "order-unaccounted account-1/sell-1", "orders-unwatched account-1")
}

// TestOwnerIsToldOfAFiefWithNoValue has a gain swept out of a fief that can't be valued then:
// the owner is told once that took longer than valuing takes, until it is valued.
func TestOwnerIsToldOfAFiefWithNoValue(t *testing.T) {
	t.Parallel()
	f, told := newToldLedger(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sources.down = "value"
	f.sweep(t, "sale-1")
	since := one[time.Time](t, f, "SELECT min(at) FROM fiefs.cash_flow WHERE moves_value AND flow_id NOT IN (SELECT flow_id FROM fiefs.flow_value)")
	open := func() bool {
		it, there := told.sweep(t)["fief-value-unknown account-1/fief-1"]
		return there && it.State() == attentiondomain.StateOpen
	}
	f.at = since.Add(unvaluedAfter - time.Second)
	if open() {
		t.Error("it is told of before valuing it had its time")
	}
	f.at = since.Add(unvaluedAfter)
	if !open() {
		t.Error("it isn't told of")
	}
	f.sources.down = ""
	noErr(t, "valuing the flows", f.fiefs.ValueFlows(t.Context(), "fief-1"))
	if open() {
		t.Error("it is still told of once it is valued")
	}
}
