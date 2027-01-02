package main

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// holds opens fief-1 and has it buy 10 units.
func (f *gatewayFixture) holds(t *testing.T) {
	t.Helper()
	const id, n = "fief-1", 10
	f.trading(t, id)
	f.brokerFills(t, f.placed(t, "bought", execution.SideBuy, n), n)
	f.run(t)
	f.clock.pass(time.Minute)
	f.run(t)
}

// ownerTrades has the owner trade n units directly at the broker.
func (f *gatewayFixture) ownerTrades(t *testing.T, side execution.Side, n int64) {
	t.Helper()
	_, err := f.broker.ManualTrade(f.in, side, quantity(n), zloty(t, "100"))
	noErr(t, "the owner's trade", err)
}

// runFor runs the gateway every ten seconds for d.
func (f *gatewayFixture) runFor(t *testing.T, d time.Duration) {
	t.Helper()
	const step = 10 * time.Second
	for ; d > 0; d -= step {
		f.clock.pass(step)
		f.run(t)
	}
}

// unitsSold is what a comparison finds once somebody sold 4 of the 10 units that fief-1
// holds directly and nobody reported it: nobody can tell where the cash came from either.
const unitsSold = "missing_units fief-1 10/6, other_cash  98999/99398"

// findings returns what the latest comparison found, by kind and fief.
func (f *gatewayFixture) findings(t *testing.T) string {
	t.Helper()
	latest, err := f.gatewayStore.Latest(t.Context(), gatewayAccount)
	noErr(t, "reading the latest comparison", err)
	found := latest.Last.Findings
	out := make([]string, 0, len(found))
	for i := range found {
		d := &found[i]
		out = append(out, string(d.Kind)+" "+string(d.Fief)+" "+d.Ledger.String()+"/"+d.Broker.String())
	}
	return strings.Join(out, ", ")
}

// wantFindings fails the test unless the latest comparison found these.
func (f *gatewayFixture) wantFindings(t *testing.T, want string) {
	t.Helper()
	if got := f.findings(t); got != want {
		t.Errorf("the comparison found %q, want %q", got, want)
	}
}

// TestUnitsMissingFromTheAccountSuspendTheFiefsThatHoldThem has the owner sell
// some of the fiefs' units by hand.
func TestUnitsMissingFromTheAccountSuspendTheFiefsThatHoldThem(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-2")
	f.holds(t)
	f.placed(t, "sell-1", execution.SideSell, 1)
	f.run(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, unitsSold)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-2", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("an intent of a fief whose share differs: %v, want ErrUnavailable", err)
	}
	f.runFor(t, 30*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.wantBroker(t, 2, 0)
	f.runFor(t, 3*time.Minute)
	f.wantAnnouncedOnce(t, "missing_units")
}

// wantAnnouncedOnce fails the test unless one event announced the difference, by
// the ID of a record that has the numbers and without any itself.
func (f *gatewayFixture) wantAnnouncedOnce(t *testing.T, kind string) {
	t.Helper()
	const of = "FROM river.river_job WHERE kind = 'fiefs.event' AND args->'event'->>'Kind' = $1"
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) "+of, "reconciliation."+kind); n != 1 {
		t.Fatalf("%d events announce the difference, want 1", n)
	}
	found := one[bool](t, f.ledgerFixture, `
		SELECT EXISTS (SELECT FROM execution.difference WHERE kind = $1 AND confirmed AND reconciliation_id || '/' || seq = (
			SELECT args->'event'->>'Reconciliation' FROM river.river_job WHERE args->'event'->>'Kind' = 'reconciliation.' || $1))`, kind)
	if !found {
		t.Error("the event names no record of the difference")
	}
}

// TestGrowingShortageSuspends has the owner sell a unit of the fief's every 20 seconds: the
// fief is short all the while, so it is suspended as if the shortage had stayed as it was.
func TestGrowingShortageSuspends(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.clock.pass(time.Minute) // so that the first comparison is due at once
	for range 2 {
		f.wantFief(t, "fief-1", fiefs.StateActive, "")
		f.ownerTrades(t, execution.SideSell, 1)
		f.runFor(t, 20*time.Second)
	}
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
}

// TestShortageSuspendsThoughComparisonsFail has one run or three fail to reach the broker
// for each that does while a fief is short: the fief is suspended as soon as without that,
// since no comparison is older than it may be.
func TestShortageSuspendsThoughComparisonsFail(t *testing.T) {
	t.Parallel()
	for _, fails := range []int{1, 3} {
		t.Run(strconv.Itoa(fails)+" fail for each good one", func(t *testing.T) {
			t.Parallel()
			const suspends = 12 * time.Minute
			f := newGatewayFixture(t)
			f.params.Patience.Confirm = suspends
			f.replica = f.newReplica(t)
			f.ledgerFixture.ledger = f.replica.ledger
			f.holds(t)
			f.ownerTrades(t, execution.SideSell, 4)
			f.clock.pass(time.Minute)
			f.run(t)
			f.wantFindings(t, unitsSold)
			for after := time.Duration(0); after < suspends; after += time.Duration(fails+1) * 30 * time.Second {
				f.wantFief(t, "fief-1", fiefs.StateActive, "")
				f.conn.Disconnect()
				for range fails {
					f.clock.pass(30 * time.Second)
					if err := f.gateway.Run(t.Context()); !errors.Is(err, brokertest.ErrDisconnected) {
						t.Errorf("running while disconnected: %v, want ErrDisconnected", err)
					}
				}
				f.conn.Reconnect()
				f.clock.pass(30 * time.Second)
				f.run(t)
			}
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
		})
	}
}

// TestShortageSuspendsOnASlowSchedule has comparisons come a little later than one is good
// for, each time: only what goes beyond that is discounted, so a fief that is short is
// suspended not much later than the owner set, and never sooner.
func TestShortageSuspendsOnASlowSchedule(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		step   time.Duration
		fails  bool // Every second run.
		within time.Duration
	}{
		"none fails":          {step: 11 * time.Second, within: 31 * time.Minute},
		"every second, fails": {step: 40 * time.Second, fails: true, within: 40 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			const suspends = 30 * time.Minute
			f := newGatewayFixture(t)
			f.params.Every, f.params.Stale = time.Minute, time.Minute
			f.params.Settle, f.params.Lag = 30*time.Second, 30*time.Second
			f.params.Patience = execution.Patience{Confirm: suspends, InFlight: 2 * time.Minute}
			f.replica = f.newReplica(t)
			f.ledgerFixture.ledger = f.replica.ledger
			f.holds(t)
			f.ownerTrades(t, execution.SideSell, 4)
			f.clock.pass(time.Minute + time.Second)
			f.run(t)
			f.wantFindings(t, unitsSold)
			after, suspended := time.Duration(0), false
			for n := 1; !suspended && after < tt.within; n++ {
				if tt.fails && n%2 == 1 {
					f.conn.Disconnect()
				}
				f.tryOnce(t, tt.step)
				f.conn.Reconnect()
				after += tt.step
				r := f.get(t, "fief-1")
				suspended = r.Fief.State == fiefs.StateSuspended
			}
			if !suspended || after < suspends {
				t.Errorf("suspended: %t, after %s, want it between %s and %s", suspended, after, suspends, tt.within)
			}
		})
	}
}

// tryOnce runs the gateway once after d, and logs an error.
func (f *gatewayFixture) tryOnce(t *testing.T, d time.Duration) {
	t.Helper()
	f.clock.pass(d)
	if err := f.gateway.Run(t.Context()); err != nil {
		t.Logf("running: %v", err)
	}
}

// TestDifferenceOfAMomentSuspendsNobody has units gone in one comparison and
// back in the next, twice, as a fill between two readings would.
func TestDifferenceOfAMomentSuspendsNobody(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	for _, left := range []string{"98997", "98995"} { // Each trade cost 1 PLN.
		f.ownerTrades(t, execution.SideSell, 4)
		f.clock.pass(time.Minute)
		f.run(t)
		if got := f.findings(t); !strings.HasPrefix(got, "missing_units fief-1 10/6") {
			t.Errorf("the comparison found %q, want the missing units", got)
		}
		f.ownerTrades(t, execution.SideBuy, 4)
		f.clock.pass(time.Minute)
		f.run(t)
		f.wantFindings(t, "other_cash  98999/"+left)
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
}

// TestFiguresThatLagBehindAFillAreExplained checks a buy and a sale the broker
// reported and doesn't show in its holdings and cash yet.
func TestFiguresThatLagBehindAFillAreExplained(t *testing.T) {
	t.Parallel()
	for _, thaws := range []bool{true, false} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		order := f.placed(t, "buy-1", execution.SideBuy, 10)
		f.conn.Freeze()
		f.brokerFills(t, order, 10)
		f.run(t)
		f.runFor(t, 20*time.Second)
		f.wantFindings(t, "")
		if thaws {
			f.conn.Thaw()
		}
		f.runFor(t, 3*time.Minute)
		if thaws {
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			continue
		}
		f.wantFindings(t, "missing_units fief-1 10/0, other_cash  98999/100000")
		f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	}
}

// TestLateFillIsExplainedForAWhile holds a sale's fill back.
func TestLateFillIsExplainedForAWhile(t *testing.T) {
	t.Parallel()
	for _, comes := range []bool{true, false} {
		f := newGatewayFixture(t)
		f.holds(t)
		order := f.placed(t, "sell-1", execution.SideSell, 10)
		_, err := f.conn.FillLate(order, quantity(4))
		noErr(t, "filling late", err)
		f.runFor(t, 90*time.Second)
		f.wantFindings(t, "unreported_fill fief-1 0/4")
		f.wantFief(t, "fief-1", fiefs.StateActive, "")
		if comes {
			f.conn.Release()
		}
		f.runFor(t, 2*time.Minute)
		if comes {
			f.wantFindings(t, "")
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			continue
		}
		f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
		f.wantBroker(t, 2, 0)
		f.conn.Release()
		f.run(t)
		f.want(t, "sell-1", "routed committed 4")
	}
}

// TestLateFillIsUnexplainedInTheEnd holds a fill back for longer than one may take, while
// the owner has set that a difference suspends much later: new intents are refused by then,
// and the fief is still active.
func TestLateFillIsUnexplainedInTheEnd(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.params.Patience.Confirm = 10 * time.Minute
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-1")
	_, err := f.conn.FillLate(f.placed(t, "buy-1", execution.SideBuy, 10), quantity(4))
	noErr(t, "filling late", err)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, "unreported_fill fief-1 0/4")
	f.clock.pass(2*time.Minute - time.Second)
	f.submit(t, "fief-1", "in-time", execution.SideBuy, 1)
	f.clock.pass(time.Second)
	if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "too-late", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("an intent once nothing on its way explains the difference: %v, want ErrUnavailable", err)
	}
	f.run(t)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.conn.Release()
	f.runFor(t, time.Minute)
	f.submit(t, "fief-1", "after-it-came", execution.SideBuy, 1)
}

// TestOverReportedCancelWaitsForTheCorrection has a cancel confirmed with more
// filled than was, which suspends the fief unless it is corrected in time, and
// releases nothing on its own.
func TestOverReportedCancelWaitsForTheCorrection(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.brokerFills(t, order, 2)
	f.run(t)
	f.conn.OverReportNext(quantity(3))
	noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel))
	f.runFor(t, time.Minute)
	f.wantFindings(t, "missing_fill fief-1 2/5")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.runFor(t, 90*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.want(t, "buy-1", "routed cancelled 2")
	noErr(t, "correcting", f.conn.Correct(order))
	f.runFor(t, time.Minute)
	f.want(t, "buy-1", "routed reconciled 2")
	f.wantFindings(t, "")
}

// TestStrayOrderUnderOurReferenceIsCancelled puts an order at the broker that the
// gateway never recorded, one with its fief's tag and one of nobody known, and has
// the reconciler find them before their events come.
func TestStrayOrderUnderOurReferenceIsCancelled(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.conn.Hold()
	for _, r := range []execution.ClientRef{ref("fief-1", "never-sent"), execution.NewClientRef("agent-9", "sleeve-9", "fief-9", "x")} {
		_, err := f.conn.Place(t.Context(), &executionapp.PlaceOrder{
			Ref: r, Account: gatewayAccount, Instrument: f.in, Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "100"),
		})
		noErr(t, "the stray order", err)
	}
	f.runFor(t, 4*time.Minute)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.wantBroker(t, 2, 1)
	f.wantFindings(t, "still_open  0/0")
	f.conn.Release()
	f.run(t)
	f.wantBroker(t, 2, 0)
}

// TestOrderThatLandsTooLateIsFoundTwice has the first of two orders for an intent
// reach the broker after all, later than a broker is taken to need. Nothing but
// the broker could prevent it, so it has to be noticed and both cancelled.
func TestOrderThatLandsTooLateIsFoundTwice(t *testing.T) {
	t.Parallel()
	for _, told := range []bool{true, false} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.conn.FaultNext(brokertest.DelayRequest)
		id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
			t.Fatalf("placing: %v, want the lost answer", err)
		}
		f.clock.pass(past)
		f.run(t)
		f.wantBroker(t, 1, 1)
		if !told {
			f.conn.Hold()
		}
		f.conn.Land()
		f.wantBroker(t, 2, 2)
		f.runFor(t, 2*time.Minute)
		f.wantBroker(t, 2, 0)
		f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	}
}

// TestMissingCashSuspendsTheFiefsThatNeedIt takes nearly all the cash out of the
// account.
func TestMissingCashSuspendsTheFiefsThatNeedIt(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.ownerTrades(t, execution.SideBuy, 960)
	f.runFor(t, 2*time.Minute)
	f.wantFindings(t, "other_units  0/960, missing_cash fief-1 5000/3999")
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
}

// TestIntentsNeedARecentReconciliation checks that intents are refused, and
// routed ones held, until the account was reconciled and again once that is old, also
// when later ones failed, and that cancels aren't.
func TestIntentsNeedARecentReconciliation(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	refused := func(when, id string) {
		t.Helper()
		if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
			t.Errorf("%s: %v, want ErrUnavailable", when, err)
		}
	}
	refused("never reconciled", "a")
	f.run(t)
	open := f.placed(t, "b", execution.SideBuy, 1)
	id := f.routed(t, "fief-1", "c", execution.SideBuy, 1)
	f.clock.pass(freshFor + time.Second)
	refused("too old", "d")
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 1, 1)
	_, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "reconciling", err)
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 2, 2)
	f.clock.pass(freshFor - time.Minute)
	f.conn.Disconnect()
	if _, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount); !errors.Is(err, brokertest.ErrDisconnected) {
		t.Errorf("reconciling while disconnected: %v, want it to fail", err)
	}
	f.submit(t, "fief-1", "last-completed-recent", execution.SideBuy, 1)
	f.clock.pass(time.Minute + time.Second)
	refused("failed lately, and the last completed too old", "e")
	f.conn.Reconnect()
	noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-1", "b", execution.EventCancel))
	if s, err := f.broker.Status(open); err != nil || s.State != brokertest.OrderCancelled {
		t.Errorf("the order is %s, %v, want it cancelled", s.State, err)
	}
}

// TestFiefThatCannotBeReadFailsTheReconciliation checks that a comparison without
// one fief's share isn't taken for a good one.
func TestFiefThatCannotBeReadFailsTheReconciliation(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	_, err := f.pool.Exec(t.Context(), "ALTER TABLE fiefs.fief DISABLE TRIGGER USER; UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	noErr(t, "damaging the fief", err)
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	if err == nil || c.Failed != executionapp.FailedLedger {
		t.Fatalf("reconciling: failed %q with %v, want the ledger's side to fail", c.Failed, err)
	}
	f.clock.pass(freshFor + time.Second)
	if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-2", "buy", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("an intent: %v, want ErrUnavailable", err)
	}
}

// TestDefaultsOfTheOwnersTwoDurations has the owner sell some of a fief's units by hand and
// the broker go away later, with the two durations at their defaults: the fief is suspended
// once the difference has lasted 30 minutes, and another fief's intents are refused once the
// last completed comparison is more than 15 minutes old.
func TestDefaultsOfTheOwnersTwoDurations(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.params.Stale, f.params.Patience.Confirm = executionapp.DefaultStale, executionapp.DefaultConfirm
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.trading(t, "fief-2")
	f.holds(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, unitsSold)
	before := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.reconciliation")
	f.clock.pass(10 * time.Second)
	_, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount) // so that none is due by chance at the half hour
	noErr(t, "reconciling", err)
	f.runFor(t, 30*time.Minute-20*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.reconciliation") - before; n > 75 {
		t.Errorf("%d comparisons in half an hour, want about one in 25 seconds", n)
	}
	f.runFor(t, 10*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	_, err = f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "reconciling", err)
	f.clock.pass(15 * time.Minute)
	f.submit(t, "fief-2", "just-in-time", execution.SideBuy, 1)
	f.clock.pass(time.Second)
	if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-2", "too-late", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("an intent after 15 minutes without a comparison: %v, want ErrUnavailable", err)
	}
}

// TestReplicasDoNotConfirmForEachOther has one replica's comparison overtake
// another's, and then several at one moment.
func TestReplicasDoNotConfirmForEachOther(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.clock.pass(time.Minute)
	f.run(t)
	other := f.newReplica(t)
	f.gatewayStore.meanwhile = func() {
		f.clock.pass(30 * time.Second)
		_, err := other.gateway.ReconcileAccount(t.Context(), gatewayAccount)
		noErr(t, "comparing meanwhile", err)
	}
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "comparing", err)
	if c.ID != 0 {
		t.Error("a comparison that another overtook was kept")
	}
	var all sync.WaitGroup
	for range 4 {
		r := f.newReplica(t)
		all.Go(func() {
			if _, err := r.gateway.ReconcileAccount(t.Context(), gatewayAccount); err != nil {
				t.Errorf("reconciling at once: %v", err)
			}
		})
	}
	all.Wait()
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantAnnouncedOnce(t, "missing_units")
}

// TestSuspensionThatFailedIsDoneByTheNextRun crashes between the record of a
// difference and the suspension.
func TestSuspensionThatFailedIsDoneByTheNextRun(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.clock.pass(time.Minute)
	f.run(t)
	f.clock.pass(30 * time.Second)
	f.outbox.fails = fiefsapp.KindFiefSuspend
	if err := f.gateway.Run(t.Context()); !errors.Is(err, errOutboxDown) {
		t.Fatalf("running: %v, want the outbox's failure", err)
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.outbox.fails = ""
	f.run(t)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantAnnouncedOnce(t, "missing_units")
}
