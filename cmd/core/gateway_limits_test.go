package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// twoOrders has the broker get two orders of 40 for buy-1, since the first request landed
// later than it promises, and be done with both, the second with n units filled. None of
// that is reported.
func (f *gatewayFixture) twoOrders(t *testing.T, n int64) {
	t.Helper()
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 40), brokertest.DelayRequest)
	f.clock.pass(past)
	f.run(t)
	f.conn.Lose(executionapp.EventAccepted, executionapp.EventFill, executionapp.EventCancelled)
	f.conn.Land()
	ids := f.conn.IDs(ref("fief-1", "buy-1"))
	if len(ids) != 2 {
		t.Fatalf("the broker has %d orders, want 2", len(ids))
	}
	if n > 0 {
		f.brokerFills(t, ids[1], n)
	}
	noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	f.wantBroker(t, 2, 0)
}

// TestSettlingCountsEveryOrderUnderTheReference has the owner settle an intent the broker
// has two orders for, of which only the second was filled.
func TestSettlingCountsEveryOrderUnderTheReference(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		filled, direct int64
		// told says that the broker reported the direct trade.
		told, refused bool
		want          string
	}{
		"filled in full":               {filled: 40, want: "routed cancelled 0"},
		"filled in part":               {filled: 15, want: "routed cancelled 0"},
		"not filled":                   {want: "released cancelled 0"},
		"beside a trade nobody booked": {filled: 40, direct: 3, refused: true, want: "routed working 0"},
		"beside a direct trade":        {filled: 40, direct: 3, told: true, want: "routed cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.twoOrders(t, tt.filled)
			f.boughtBeside(t, tt.direct, tt.told)
			if err := f.settle(t, "buy-1"); errors.Is(err, executionapp.ErrFillMayBeMissing) != tt.refused || (err != nil) != tt.refused {
				t.Errorf("settling: %v, want it refused: %t", err, tt.refused)
			}
			f.want(t, "buy-1", tt.want)
			if got := f.usage(t, "fief-1"); (got == "0 0 0 0") != (tt.filled == 0) {
				t.Errorf("usage is %s with %d units filled at the broker", got, tt.filled)
			}
			if !tt.refused {
				f.wantOnWord(t, "buy-1")
			}
			if tt.filled > 0 {
				f.wantFillMissing(t, "buy-1")
			}
		})
	}
}

// boughtBeside has the owner buy n units directly, if any, and the gateway hear of it or not.
func (f *gatewayFixture) boughtBeside(t *testing.T, n int64, told bool) {
	t.Helper()
	if told {
		f.conn.Lose()
		f.tradedDirectly(t, execution.SideBuy, n)
		noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
		f.clock.pass(time.Minute)
	} else if n > 0 {
		f.ownerTrades(t, execution.SideBuy, n)
	}
}

// wantOnWord checks that fief-1's order was settled on the owner's word, as that two orders
// are all there are is.
func (f *gatewayFixture) wantOnWord(t *testing.T, id execution.IntentID) {
	t.Helper()
	f.wantByHand(t, "fief-1", id)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantEvents(t, "order.settled_by_owner", 1)
}

// TestOddTimeHoldsUpNoEvent has the broker confirm a cancel at a time of no year there
// is: it is booked, and so is another fief's fill.
func TestOddTimeHoldsUpNoEvent(t *testing.T) {
	t.Parallel()
	for _, year := range []int{-5000, 0, 10000, 300000} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.trading(t, "fief-2")
		order := f.placed(t, "buy-1", execution.SideBuy, 10)
		noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
		f.conn.Report(&executionapp.BrokerEvent{
			Kind: executionapp.EventCancelled, Ref: ref("fief-1", "buy-1"), BrokerID: order, Quantity: quantity(10), Limit: zloty(t, "100"),
			Reference: "sim-cancel-odd", At: time.Date(year, time.March, 2, 10, 0, 0, 0, time.UTC),
		})
		f.brokerFills(t, f.onlyOrder(t, ref("fief-2", "buy-2")), 10)
		noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
		f.want(t, "buy-1", "released cancelled 0")
		f.want(t, "buy-2", "routed committed 10")
	}
}

// TestOddNumberFailsOneComparison has the broker's list say a number no account has: the
// comparison fails for the broker's side and stores none of it, and the next is good.
func TestOddNumberFailsOneComparison(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	odd, err := kernel.ParseDecimal("1" + strings.Repeat("0", 200))
	noErr(t, "the number", err)
	f.conn.Odd = func(o *execution.ReportedOrder) { o.Filled = kernel.NewQuantity(odd) }
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	if !errors.Is(err, executionapp.ErrOddFigures) || c.Failed != executionapp.FailedBroker {
		t.Errorf("comparing: failed %q with %v, want the broker's side and ErrOddFigures", c.Failed, err)
	}
	f.conn.Odd = nil
	f.run(t)
	f.wantFindings(t, "")
}

// expiring submits and routes an intent of fief-1 that expires a minute from now.
func (f *gatewayFixture) expiring(t *testing.T, id string) execution.IntentID {
	t.Helper()
	s := f.submission(t, "fief-1", id, execution.SideBuy, 10)
	s.ExpiresAt = f.clock.now().Add(time.Minute)
	i, err := f.replica.ledger.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	_, err = f.replica.ledger.Route(t.Context(), i.ID)
	noErr(t, "routing", err)
	return i.ID
}

// TestExpiredIntentIsNotPlaced has nobody place a routed intent until it is too late for
// it, before a first attempt and after one the broker never got: its order isn't placed,
// and its money is free. One not late yet is placed.
func TestExpiredIntentIsNotPlaced(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		tried bool
		wait  time.Duration
		took  int
		want  string
	}{
		"in time":                {wait: 59 * time.Second, took: 1, want: "routed working 0"},
		"just too late":          {wait: time.Minute, want: "released cancelled 0"},
		"a day too late":         {wait: 24 * time.Hour, want: "released cancelled 0"},
		"after an attempt":       {tried: true, wait: time.Minute, want: "released cancelled 0"},
		"in time for the second": {tried: true, wait: 50 * time.Second, took: 1, want: "routed working 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			id := f.expiring(t, "buy-1")
			if tt.tried {
				f.placingFails(t, id, brokertest.LoseRequest)
			}
			f.clock.pass(tt.wait)
			noErr(t, "placing", f.gateway.Place(t.Context(), id))
			f.wantBroker(t, tt.took, tt.took)
			f.want(t, "buy-1", tt.want)
			if got := f.usage(t, "fief-1"); (got == "0 0 0 0") != (tt.took == 0) {
				t.Errorf("usage is %s with %d orders placed", got, tt.took)
			}
			f.run(t)
			f.wantBroker(t, tt.took, tt.took)
			f.wantNoCancelLeft(t)
		})
	}
}

// TestBrokerThatNeverSaysWhatItRemembersIsInDoubt has a request get lost and Remembers
// fail: after a while the order is one the owner settles, and never placed again.
func TestBrokerThatNeverSaysWhatItRemembersIsInDoubt(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.placingFails(t, id, brokertest.LoseRequest)
	f.conn.Silence(true)
	state := func() executionapp.PlacementState {
		pl, err := f.gatewayStore.Placement(t.Context(), id)
		noErr(t, "the placement", err)
		return pl.State
	}
	f.tryFor(t, 2*time.Minute)
	if got := state(); got != executionapp.PlacementSending {
		t.Errorf("after two minutes the placement is %s, want it to wait for the answer", got)
	}
	f.tryFor(t, 3*time.Minute)
	if got := state(); got != executionapp.PlacementUnknown {
		t.Errorf("after five minutes the placement is %s, want unknown", got)
	}
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.conn.Silence(false)
	f.tryFor(t, 10*time.Second)
	f.wantBroker(t, 0, 0)
	noErr(t, "settling", f.settle(t, id))
	f.want(t, "buy-1", "released cancelled 0")
}

// TestOrderLongWithoutAnAnswerIsADifference has a request get lost and the events fail
// for longer than anything on its way explains: the owner is shown it.
func TestOrderLongWithoutAnAnswerIsADifference(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1), brokertest.LoseRequest)
	f.conn.Deafen(true)
	f.tryFor(t, 4*time.Minute)
	f.wantFindings(t, "unknown_order fief-1 0/0")
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantBroker(t, 0, 0)
}

// TestOtherAccountsEventHoldsUpNoSettling has a cancel of another account's order be one
// that can't be booked, as its fief can't be read, while the owner settles an order.
func TestOtherAccountsEventHoldsUpNoSettling(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	other := f.secondAccount(t)
	f.trading(t, "fief-0")
	f.trading(t, "fief-1")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-0", "buy-0", execution.SideBuy, 1)))
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10), brokertest.LoseRequest)
	f.clock.pass(time.Hour)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, 3*time.Minute)
	f.sql(t, "ALTER TABLE fiefs.fief DISABLE TRIGGER USER; UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-0'")
	noErr(t, "cancelling at the broker", other.Cancel(t.Context(), "account-0", ref("fief-0", "buy-0")))
	if err := f.gateway.ReceiveEvents(t.Context()); err == nil {
		t.Fatal("the other fief's event is booked, though the fief can't be read")
	}
	noErr(t, "settling", f.settle(t, "buy-1"))
	f.want(t, "buy-1", "released cancelled 0")
}

// TestRepairedFillThatBreachesCancelsAtOnce has a fill that breaches the lease be kept
// while its fief can't be read, and booked before another event whose own booking then
// fails: the fief's other order is cancelled in that run.
func TestRepairedFillThatBreachesCancelsAtOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	open := f.placed(t, "open-1", execution.SideBuy, 2)
	f.run(t)
	f.sql(t, "ALTER TABLE fiefs.fief DISABLE TRIGGER USER; UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	f.conn.Report(f.reported(t, order, &execution.Fill{ID: "exec-dear", Quantity: quantity(10), Price: zloty(t, "600"), Fee: zloty(t, "1"), At: f.at}))
	// The fill's own halt cancels nothing, since the broker doesn't hear of it.
	f.conn.FaultNextCancel(slices.Repeat([]brokertest.Fault{brokertest.LoseRequest}, 20)...)
	if err := f.gateway.ReceiveEvents(t.Context()); !errors.Is(err, brokertest.ErrLost) {
		t.Errorf("receiving: %v, want the lost cancels", err)
	}
	f.conn.ClearFaults()
	f.sql(t, "UPDATE fiefs.fief SET reserved = reserved - 1, state = 'active', suspension = '' WHERE fief_id = 'fief-1'")
	f.wantBroker(t, 2, 2)
	f.brokerFills(t, open, 1)
	f.gatewayStore.fail("Booked")
	if err := f.gateway.ReceiveEvents(t.Context()); err == nil {
		t.Error("the event is booked, though its outcome can't be stored")
	}
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantBroker(t, 2, 0)
}

// TestOldFindingSettlesNoLaterAttempt has the first request for the owner's sale get lost
// and the events fail until a comparison confirms that the broker doesn't know the order.
// Then the second attempt is live while the broker's list lags: what was found of the
// first one says nothing of it, neither to the owner's settling nor to the next
// comparison.
func TestOldFindingSettlesNoLaterAttempt(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	noErr(t, "selling", f.sellAll(t))
	f.conn.FaultNext(brokertest.LoseRequest)
	if err = f.gateway.PlaceOrders(t.Context()); err == nil {
		t.Fatal("the request isn't lost")
	}
	f.conn.Deafen(true)
	f.tryFor(t, 5*time.Minute)
	f.wantFindings(t, "unknown_order fief-1 0/0")
	f.conn.FreezeOrders()
	f.conn.Deafen(false)
	noErr(t, "placing again", f.gateway.PlaceOrders(t.Context()))
	f.wantBroker(t, 2, 1)
	sale := one[execution.IntentID](t, f.ledgerFixture, "SELECT intent_id FROM execution.owner_sale")
	for range 5 {
		f.wantMaybeOpen(t, sale)
		f.clock.pass(2 * time.Second)
	}
	f.wantBroker(t, 2, 1)
	f.clock.pass(time.Minute)
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "comparing", err)
	if len(c.Findings) != 1 || c.Findings[0].Confirmed {
		t.Errorf("the first comparison since found %+v, want one difference that isn't confirmed yet", c.Findings)
	}
	f.wantMaybeOpen(t, sale)
}
