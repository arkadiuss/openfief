package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// What the gateway does with a fill the ledger keeps, or can't take for now.

// reported returns the broker's report of a fill of buy-1, ten units at 100 zloty.
func (f *gatewayFixture) reported(t *testing.T, order execution.BrokerOrderID, fill *execution.Fill) *executionapp.BrokerEvent {
	t.Helper()
	return &executionapp.BrokerEvent{
		Kind: executionapp.EventFill, Ref: ref("fief-1", "buy-1"), BrokerID: order, Quantity: quantity(10), Limit: zloty(t, "100"), Fill: *fill,
	}
}

// agreedOn has the broker fill that many units of buy-1's order, and, if over, the
// order end as state and be matched.
func (f *gatewayFixture) agreedOn(t *testing.T, fills int64, over bool, state string) execution.BrokerOrderID {
	t.Helper()
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	if fills > 0 {
		f.brokerFills(t, order, fills)
	}
	if !over {
		return order
	}
	noErr(t, "cancelling", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	f.runFor(t, 2*time.Minute)
	f.want(t, "buy-1", state)
	if !f.matched(t) {
		t.Fatal("the order is still compared, though both sides agree on it")
	}
	return order
}

// TestOrderWithAKeptFillIsComparedOn has the broker agree with the books of an order
// one of whose fills is kept: the order is neither settled nor compared no more.
func TestOrderWithAKeptFillIsComparedOn(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		fills int64
		// late has the fill reported once the order is over and matched.
		late bool
		want string
	}{
		"filled in part":            {4, false, "routed cancelled 4"},
		"never filled":              {0, false, "routed cancelled 0"},
		"filled whole":              {10, false, "routed committed 10"},
		"filled in part, then over": {4, true, "routed reconciled 4"},
		"never filled, then over":   {0, true, "released cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			order := f.agreedOn(t, tt.fills, tt.late, tt.want)
			rebate := execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "-1"), At: f.at}
			f.conn.Report(f.reported(t, order, &rebate))
			f.runFor(t, 2*time.Minute)
			f.want(t, "buy-1", tt.want)
			f.wantFindings(t, "")
			if f.matched(t) {
				t.Error("the order is compared no more, though a fill of it is kept")
			}
			f.wantWaiting(t, 0)
		})
	}
}

// TestFillKeptElsewhereHasItsOrderComparedOn has a fill reported for fief-2's intent
// that names the order of fief-1's: that order can't be marked as compared.
func TestFillKeptElsewhereHasItsOrderComparedOn(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	order := f.agreedOn(t, 4, true, "routed reconciled 4")
	f.trading(t, "fief-2")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
	f.run(t)
	wrong := f.reported(t, order, &execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at})
	wrong.Ref = ref("fief-2", "buy-2")
	f.conn.Report(wrong)
	f.run(t)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.sql(t, "UPDATE execution.placement SET matched_at = NULL WHERE intent_id = 'buy-1'")
	f.clock.pass(time.Second)
	noErr(t, "matching", f.gatewayStore.Match(t.Context(), "buy-1", f.clock.now(), f.clock.now()))
	if f.matched(t) {
		t.Error("the order is compared no more, though a fill that names it is kept")
	}
}

// TestMisreportedFillCancelsTheOrdersOfTheFiefItNames has a late fill of fief-1's order
// reported for an intent of fief-2, and for one nobody has: fief-1's other order is
// cancelled at the broker as soon as the fill is kept.
func TestMisreportedFillCancelsTheOrdersOfTheFiefItNames(t *testing.T) {
	t.Parallel()
	for intent, left := range map[string]int{"buy-2": 0, "nobody's": 1} {
		t.Run(intent, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			order := f.agreedOn(t, 0, true, "released cancelled 0")
			f.trading(t, "fief-2")
			for id, fief := range map[string]fiefs.ID{"open-1": "fief-1", "buy-2": "fief-2"} {
				noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, fief, id, execution.SideBuy, 1)))
			}
			f.run(t)
			f.wantBroker(t, 3, 2)
			wrong := f.reported(t, order, &execution.Fill{ID: "exec-late", Quantity: quantity(10), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at})
			wrong.Ref = ref("fief-2", intent)
			f.conn.Report(wrong)
			noErr(t, "booking", f.gateway.ReceiveEvents(t.Context()))
			f.wantBroker(t, 3, left)
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			f.run(t)
			f.want(t, "open-1", "released cancelled 0")
		})
	}
}

// TestOrderWithAKeptFillIsNotSettledByTheOwner has the broker forget an order that a
// kept fill is of, though the account holds nothing more than the books.
func TestOrderWithAKeptFillIsNotSettledByTheOwner(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	rebate := execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "-1"), At: f.at}
	f.conn.Report(f.reported(t, order, &rebate))
	f.conn.Lose(executionapp.EventCancelled)
	f.run(t)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, 5*time.Minute)
	f.want(t, "buy-1", "routed working 0")
	if err := f.settle(t, "buy-1"); !errors.Is(err, executionapp.ErrFillKept) {
		t.Errorf("settling: %v, want ErrFillKept", err)
	}
	if slices.Contains(f.events(t, "fief-1"), "order.settled_by_owner") {
		t.Error("an event says that the owner settled it")
	}
}

// TestKeptFillHoldsUpNoOtherEvent has a kept fill and the end of its order reported
// before the fill of another fief's: all are booked at once and tried once, though the
// first order isn't settled, and nothing says that it failed.
func TestKeptFillHoldsUpNoOtherEvent(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
	f.run(t)
	rebate := execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "-1"), At: f.at}
	f.conn.Report(f.reported(t, order, &rebate))
	noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	f.brokerFills(t, f.onlyOrder(t, ref("fief-2", "buy-2")), 10)
	noErr(t, "booking", f.gateway.ReceiveEvents(t.Context()))
	f.want(t, "buy-1", "routed cancelled 0")
	f.want(t, "buy-2", "routed committed 10")
	f.wantWaiting(t, 0)
}

// wantWaiting checks how many events still wait to be booked.
func (f *gatewayFixture) wantWaiting(t *testing.T, want int) {
	t.Helper()
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.broker_event WHERE outcome = ''"); n != want {
		t.Errorf("%d events wait to be booked, want %d", n, want)
	}
}

// newImpatientFixture is newGatewayFixture with changes that soon give up on a lock.
func newImpatientFixture(t *testing.T) *gatewayFixture {
	t.Helper()
	return newGatewayFixtureOn(t, newLedgerFixtureOf(t, func(cfg *pgxpool.Config) {
		cfg.MaxConns = ledgerConns
		cfg.ConnConfig.RuntimeParams["lock_timeout"] = "200ms"
	}))
}

// keepsNothing keeps every fill from being kept until what it returns is called.
func (f *gatewayFixture) keepsNothing(t *testing.T) func() {
	t.Helper()
	tx, err := f.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	_, err = tx.Exec(t.Context(), "LOCK TABLE execution.unbooked_fill IN SHARE MODE")
	noErr(t, "locking the kept fills", err)
	return func() { noErr(t, "letting go", tx.Rollback(t.Context())) }
}

// reportOdd has the broker report a fill of buy-1 that names another order than the
// intent's, which only its rows show.
func (f *gatewayFixture) reportOdd(t *testing.T) {
	t.Helper()
	odd := f.reported(t, "sim-other", &execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at})
	f.conn.Report(odd)
}

// TestFillThatCouldNotBeKeptIsTriedAgain has the ledger neither book nor keep a fill,
// and say both why it isn't the order's and that it wasn't stored.
func TestFillThatCouldNotBeKeptIsTriedAgain(t *testing.T) {
	t.Parallel()
	f := newImpatientFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	f.run(t)
	f.reportOdd(t)
	letGo := f.keepsNothing(t)
	if err := f.gateway.ReceiveEvents(t.Context()); !errors.Is(err, fiefsapp.ErrBusy) {
		t.Errorf("booking a fill that can't be kept: %v, want ErrBusy", err)
	}
	f.wantWaiting(t, 1)
	letGo()
	f.run(t)
	f.wantWaiting(t, 0)
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.unbooked_fill WHERE why = 'invalid_order'"); n != 1 {
		t.Errorf("%d fills are kept, want 1", n)
	}
}

// TestEventWaitsForAFillThatCouldNotBeKept has a cancel confirmed once the rows are
// repaired that a fill was kept for, which turns out to be none of the order's and
// can't be kept as that: the cancel isn't refused for it.
func TestEventWaitsForAFillThatCouldNotBeKept(t *testing.T) {
	t.Parallel()
	f := newImpatientFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	f.run(t)
	f.sql(t, "UPDATE fiefs.fief SET reserved = reserved + 1")
	f.reportOdd(t)
	noErr(t, "keeping the fill", f.gateway.ReceiveEvents(t.Context()))
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.unbooked_fill WHERE why = 'unreadable'"); n != 1 {
		t.Fatalf("%d fills are kept until the repair, want 1", n)
	}
	f.sql(t, "UPDATE fiefs.fief SET reserved = reserved - 1")
	noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	letGo := f.keepsNothing(t)
	if err := f.gateway.ReceiveEvents(t.Context()); !errors.Is(err, fiefsapp.ErrBusy) {
		t.Errorf("booking a cancel before the fill: %v, want ErrBusy", err)
	}
	f.wantWaiting(t, 1)
	letGo()
	f.run(t)
	f.wantWaiting(t, 0)
	f.want(t, "buy-1", "routed cancelled 0")
}

// TestCorrectedReportOfAKeptFillIsBooked has the broker report a fill without a time,
// and later as it was, under the same execution ID.
func TestCorrectedReportOfAKeptFillIsBooked(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.conn.Lose(executionapp.EventFill)
	fill, err := f.conn.Fill(order, quantity(10))
	noErr(t, "filling", err)
	f.conn.Lose()
	wrong := fill
	wrong.At = time.Time{}
	f.conn.Report(f.reported(t, order, &wrong))
	f.run(t)
	f.want(t, "buy-1", "routed working 0")
	f.conn.Report(f.reported(t, order, &fill))
	f.runFor(t, 2*time.Minute)
	f.want(t, "buy-1", "routed reconciled 10")
	if !f.matched(t) {
		t.Error("the order is still compared, though its fill is booked now")
	}
}

// TestReportUnderATakenIDStopsItsFief has the broker report a fill under the execution ID of
// another order's: it is kept once, and its fief stopped.
func TestReportUnderATakenIDStopsItsFief(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	first, err := f.conn.Fill(f.placed(t, "buy-1", execution.SideBuy, 10), quantity(10))
	noErr(t, "filling", err)
	f.run(t)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
	second := f.onlyOrder(t, ref("fief-2", "buy-2"))
	taken := f.reported(t, second, &first)
	taken.Ref = ref("fief-2", "buy-2")
	f.conn.Report(taken)
	f.run(t)
	f.runFor(t, 10*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantBroker(t, 2, 0)
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.unbooked_fill WHERE why = 'execution_id_taken' AND intent_id = 'buy-2'"); n != 1 {
		t.Errorf("%d fills are kept, want 1", n)
	}
}

// TestFillsOfABusyFiefAreBookedLater holds a fief while the broker reports fills of
// it and of another: the other's is booked, the held one is waited for once, and its
// fills are booked by a later run.
func TestFillsOfABusyFiefAreBookedLater(t *testing.T) {
	t.Parallel()
	f := newImpatientFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	free := f.placed(t, "buy-1", execution.SideBuy, 10)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
	f.run(t)
	held := f.onlyOrder(t, ref("fief-2", "buy-2"))
	letGo := f.holdRow(t, "fief-2")
	f.brokerFills(t, held, 1)
	f.brokerFills(t, held, 2)
	f.brokerFills(t, free, 4)
	err := f.gateway.ReceiveEvents(t.Context())
	if !errors.Is(err, fiefsapp.ErrBusy) || strings.Count(err.Error(), "booking an event") != 1 {
		t.Errorf("booking while a fief is held: %v, want ErrBusy, once", err)
	}
	f.want(t, "buy-1", "routed partially_filled 4")
	f.want(t, "buy-2", "routed working 0")
	letGo()
	f.run(t)
	f.want(t, "buy-2", "routed partially_filled 3")
}

// TestKillStopsOrdersWithThePoolFull kills through the gateway while changes that
// wait for one fief hold every connection of the core's pool: the kill is recorded,
// and the order is cancelled meanwhile, whether the broker lists it yet or only the
// ledger does.
func TestKillStopsOrdersWithThePoolFull(t *testing.T) {
	t.Parallel()
	for _, listed := range []bool{true, false} {
		t.Run(fmt.Sprintf("listed by the broker %t", listed), func(t *testing.T) {
			t.Parallel()
			killWithThePoolFull(t, listed)
		})
	}
}

// killWithThePoolFull does so with the order on the broker's list of open orders or not.
func killWithThePoolFull(t *testing.T, listed bool) {
	t.Helper()
	f := newGatewayFixtureOn(t, newLedgerFixtureOf(t, func(cfg *pgxpool.Config) {
		cfg.MaxConns = fewConns
		cfg.ConnConfig.RuntimeParams["lock_timeout"] = "1min"
	}))
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	if !listed {
		f.conn.FreezeOrders()
	}
	f.placed(t, "buy-1", execution.SideBuy, 10)
	letGo := f.takeEveryConnection(t, "fief-2")
	// Until then one may still be free between two statements.
	waiting := fmt.Sprintf(`SELECT count(*) = %d FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`, fewConns-1)
	if !f.within(t, 5*time.Second, waiting) {
		t.Fatal("the changes don't wait for the fief on every connection")
	}
	killed := make(chan error, 1)
	go func() {
		_, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
		killed <- err
	}()
	soon := 2 * time.Second
	if !listed {
		// The kill waits as long for the changes under way before it stops a fief.
		soon = 5 * time.Second
	}
	if !f.cancelledWithin(t, 0, soon) {
		t.Error("the order is still open at the broker while the pool is full")
	}
	if !f.within(t, 5*time.Second, "SELECT EXISTS (SELECT FROM fiefs.kill)") {
		t.Error("the kill isn't recorded while the pool is full")
	}
	letGo()
	if err := <-killed; errors.Is(err, fiefsapp.ErrKillUnrecorded) {
		t.Errorf("the kill says %v, want it to stand", err)
	}
	f.run(t)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionKill)
	f.wantBroker(t, 1, 0)
}

// within says whether the query says true before d is over, asked on the connection that
// records kills.
func (f *gatewayFixture) within(t *testing.T, d time.Duration, query string) bool {
	t.Helper()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for end := time.After(d); ; {
		var is bool
		noErr(t, "asking", f.kills.recording.QueryRow(t.Context(), query).Scan(&is))
		if is {
			return true
		}
		select {
		case <-tick.C:
		case <-end:
			return false
		}
	}
}

// misreported has somebody buy n units directly, which the broker reports as a fill of the
// intent's order, saying what was traded.
func (f *gatewayFixture) misreported(t *testing.T, r execution.ClientRef, id fiefs.FillID, side execution.Side, n int64) {
	t.Helper()
	f.ownerTrades(t, side, n)
	f.conn.Report(&executionapp.BrokerEvent{
		Kind: executionapp.EventFill, Ref: r, BrokerID: "direct-" + execution.BrokerOrderID(id), Quantity: quantity(100), Limit: zloty(t, "100"),
		Fill:       execution.Fill{ID: id, Quantity: quantity(n), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at},
		Instrument: f.in, Side: side,
	})
}

// TestMisreportedFillIsTheAccounts has the broker report a direct trade as a fill of
// buy-1's order, also while the fief can't be read: once the owner said that it isn't the
// fief's, it is booked on the account as it was traded, the account agrees with its
// ledger, and the fief goes on (D-294).
func TestMisreportedFillIsTheAccounts(t *testing.T) {
	t.Parallel()
	for name, damaged := range map[string]bool{"in order": false, "after a repair": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.placed(t, "buy-1", execution.SideBuy, 10)
			f.run(t)
			if damaged {
				f.sql(t, "UPDATE fiefs.fief SET reserved = reserved + 1")
			}
			f.misreported(t, ref("fief-1", "buy-1"), "exec-direct", execution.SideBuy, 2)
			noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
			if damaged {
				f.sql(t, "UPDATE fiefs.fief SET reserved = reserved - 1")
			}
			f.runFor(t, 3*time.Minute)
			f.wantFindings(t, "other_units  0/2, other_cash  100000/99799")
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			if got := f.answers(t, "fief-1", f.keptFor(t, "fief-1")); !got.Booked {
				t.Errorf("the answer did %+v, want the fill booked", got)
			}
			f.wantEvents(t, "kept_fill.booked_outside", 1)
			f.runFor(t, 3*time.Minute)
			f.wantFindings(t, "")
			f.want(t, "buy-1", "released cancelled 0")
			noErr(t, "approving again", f.approveAgain(t, "fief-1"))
		})
	}
}
