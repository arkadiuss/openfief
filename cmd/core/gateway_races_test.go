package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// What two replicas, a halt or the broker do between two steps of the gateway's.

// TestOrderOnItsWayIsntPlacedAgain looks for an order without an answer once its
// call is over, but before the broker has had the time to know it.
func TestOrderOnItsWayIsntPlacedAgain(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.placingFails(t, id, brokertest.DelayRequest)
	for range 7 {
		f.clock.pass(2 * time.Second)
		noErr(t, "placing", f.gateway.Place(t.Context(), id))
		f.wantBroker(t, 0, 0)
	}
	f.conn.Land()
	f.clock.pass(2 * time.Second)
	f.run(t)
	f.wantBroker(t, 1, 1)
	f.want(t, "buy-1", "routed working 0")
}

// TestHaltBetweenTheAttemptAndTheCallPlacesNothing halts the fief, or has the
// order expire, once the attempt is stored and before the broker is called.
func TestHaltBetweenTheAttemptAndTheCallPlacesNothing(t *testing.T) {
	t.Parallel()
	for name, halt := range map[string]func(*testing.T, *gatewayFixture){
		"suspended": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
			noErr(t, "suspending", err)
		},
		"expired": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "expiring", f.newReplica(t).gateway.Cancel(t.Context(), "buy-1", execution.EventExpire))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.gatewayStore.once("Requested", func() { halt(t, f) })
			noErr(t, "placing", f.gateway.Place(t.Context(), id))
			f.wantBroker(t, 0, 0)
			f.want(t, "buy-1", "released cancelled 0")
		})
	}
}

// TestReplicaThatStoodStillPlacesNothing has another replica take an attempt over
// before its own calls the broker.
func TestReplicaThatStoodStillPlacesNothing(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	other := f.newReplica(t)
	f.gatewayStore.once("Requested", func() {
		f.clock.pass(past)
		noErr(t, "placing elsewhere", other.gateway.Place(t.Context(), id))
	})
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 1, 1)
}

// TestOrderHeldIsntPlacedOnARetry has an attempt lost, and the account not
// reconciled by the time of the next.
func TestOrderHeldIsntPlacedOnARetry(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.placingFails(t, id, brokertest.LoseRequest)
	f.clock.pass(freshFor + time.Second)
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 0, 0)
	f.run(t)
	f.clock.pass(past)
	f.run(t)
	f.wantBroker(t, 1, 1)
}

// TestKillSweepsOnceMore has an order reach the broker after the kill's first
// sweep, while the kill is stored and the ledger can't list it.
func TestKillSweepsOnceMore(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	id := f.routed(t, "fief-1", "buy-2", execution.SideBuy, 1)
	other := f.newReplica(t)
	arrived, goes, killed, placed := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	f.conn.BeforePlace = func(*executionapp.PlaceOrder) {
		close(arrived)
		<-goes
	}
	// Its answer is no help either.
	f.conn.AfterPlace = func(*executionapp.PlaceOrder) { <-killed }
	go func() {
		defer close(placed)
		noErr(t, "placing", other.gateway.PlaceOrders(t.Context()))
	}()
	<-arrived
	f.gatewayStore.fail("Working")
	f.outbox.before = func(kind string) {
		if kind != "kill.stands" {
			return
		}
		if !f.openWithin(t, f.broker, 0, 10*time.Second) {
			t.Error("the first sweep never came")
		}
		close(goes)
		if !f.openWithin(t, f.broker, 1, 10*time.Second) {
			t.Errorf("intent %s never reached the broker", id)
		}
	}
	if _, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}); err == nil {
		t.Error("the kill says nothing of what failed")
	}
	f.wantBroker(t, 2, 0)
	close(killed)
	<-placed
}

// TestStrayOrderOfASuspendedFiefIsCancelled has an order nobody recorded turn up
// when its fief is suspended already.
func TestStrayOrderOfASuspendedFiefIsCancelled(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	_, err = f.conn.Place(t.Context(), &executionapp.PlaceOrder{
		Ref: ref("fief-1", "never-sent"), Account: gatewayAccount, Instrument: f.in, Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "100"),
	})
	noErr(t, "the stray order", err)
	noErr(t, "cancelling", f.gateway.CancelOrders(t.Context()))
	f.wantBroker(t, 1, 0)
}

// TestSlowReadingDoesntMoveTheCursorBack stores two replicas' readings of one
// account, the older one last.
func TestSlowReadingDoesntMoveTheCursorBack(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	for _, r := range []executionapp.Reading{
		{Next: "5", Began: f.at.Add(time.Minute)},
		{Next: "3", Began: f.at},
	} {
		noErr(t, "receiving", f.gatewayStore.Receive(t.Context(), gatewayAccount, &r, f.at.Add(time.Hour)))
	}
	at, err := f.gatewayStore.Reached(t.Context(), gatewayAccount)
	noErr(t, "reading the cursor", err)
	if at.Cursor != "5" || !at.Read.Equal(f.at.Add(time.Minute)) {
		t.Errorf("the events are read until %q at %s, want 5 a minute later", at.Cursor, at.Read)
	}
}

// matched says whether the order of buy-1 is compared no more.
func (f *gatewayFixture) matched(t *testing.T) bool {
	t.Helper()
	var matched bool
	noErr(t, "reading the placement", f.pool.QueryRow(t.Context(),
		"SELECT matched_at IS NOT NULL FROM execution.placement WHERE intent_id = 'buy-1'").Scan(&matched))
	return matched
}

// TestEventOfAReconciledOrderHasItComparedAgain has an event come while the order
// is being matched, and after.
func TestEventOfAReconciledOrderHasItComparedAgain(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.brokerFills(t, order, 4)
	noErr(t, "cancelling", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	f.runFor(t, 2*time.Minute)
	f.want(t, "buy-1", "routed reconciled 4")
	if !f.matched(t) {
		t.Fatal("the order is still compared, though both sides agree on it")
	}
	f.conn.Report(&executionapp.BrokerEvent{
		Kind: executionapp.EventFill, Ref: ref("fief-1", "buy-1"), BrokerID: order, Quantity: quantity(10), Limit: zloty(t, "100"),
		Fill: execution.Fill{ID: "exec-late", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at},
	})
	noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	if f.matched(t) {
		t.Error("an event came, and the order isn't compared again")
	}
	noErr(t, "matching by an older comparison", f.gatewayStore.Match(t.Context(), "buy-1", f.clock.now(), f.clock.now()))
	if f.matched(t) {
		t.Error("a comparison that began before the event has ended the comparing")
	}
	noErr(t, "matching", f.gatewayStore.Match(t.Context(), "buy-1", f.clock.now().Add(time.Second), f.clock.now()))
	if !f.matched(t) {
		t.Error("a comparison that began after the event hasn't ended the comparing")
	}
}

// TestKeptFillIsBookedBeforeTheNextEvent has a fill kept while the fief can't be
// read, and the order cancelled once it can.
func TestKeptFillIsBookedBeforeTheNextEvent(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.sql(t, "ALTER TABLE fiefs.fief DISABLE TRIGGER ALL; UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-1'")
	f.brokerFills(t, order, 4)
	noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	f.sql(t, "UPDATE fiefs.fief SET reserved = reserved - 1 WHERE fief_id = 'fief-1'")
	f.want(t, "buy-1", "routed working 0")
	noErr(t, "cancelling", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	f.want(t, "buy-1", "routed committed 4")
}

// TestCashOfALateSaleIsExplained has a sale's cash show late in an account that has
// no more than its fief's.
func TestCashOfALateSaleIsExplained(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	// The fief's 3,998 PLN unspent and little more are left.
	f.ownerTrades(t, execution.SideBuy, 949)
	f.runFor(t, time.Minute)
	f.wantFindings(t, "")
	order := f.placed(t, "sell-1", execution.SideSell, 5)
	f.conn.Freeze()
	f.brokerFills(t, order, 5)
	f.run(t)
	f.wantFindings(t, "")
	f.conn.Thaw()
	f.runFor(t, 2*time.Minute)
	f.wantFindings(t, "")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
}

// TestOrderSentDuringAComparisonIsNoDifference has an order reach the broker
// between the reading of the ledger and that of the broker, with its answer lost.
func TestOrderSentDuringAComparisonIsNoDifference(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.gatewayStore.meanwhile = func() { f.placingFails(t, id, brokertest.LoseReply) }
	_, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "comparing", err)
	f.wantBroker(t, 1, 1)
	f.wantFindings(t, "")
}

// TestAttemptIsStoredUnderTheFiefsLock checks that no halt can be stored between
// the reading of the fief and the storing of the attempt.
func TestAttemptIsStoredUnderTheFiefsLock(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	locked := false
	f.gatewayStore.once("Begin", func() { locked = f.lockedFief(t, "fief-1") })
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	if !locked {
		t.Error("the fief can be halted while the attempt is stored")
	}
}

// TestServeCancelsWhileAnOrderIsPlaced serves while another account's broker takes
// its time to take an order, and has an order cancelled.
func TestServeCancelsWhileAnOrderIsPlaced(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	slow := f.secondAccount(t, "fief-0")
	f.trading(t, "fief-0")
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	f.routed(t, "fief-0", "buy-0", execution.SideBuy, 1)
	arrived, goes := make(chan struct{}), make(chan struct{})
	slow.BeforePlace = func(*executionapp.PlaceOrder) {
		close(arrived)
		<-goes
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan struct{})
	go func() {
		defer close(served)
		f.gateway.Serve(ctx, time.Millisecond, func(error) {})
	}()
	<-arrived
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	if !f.openWithin(t, f.broker, 0, 2*time.Second) {
		t.Error("the order isn't cancelled while another is placed")
	}
	close(goes)
	cancel()
	<-served
}

// TestOwnerSettlesAnOrderNobodyKnows has the broker forget an order whose placing
// was never answered, or whose end was never told, and the owner settle it.
func TestOwnerSettlesAnOrderNobodyKnows(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		fault      brokertest.Fault
		was, ended string
	}{
		"never answered": {brokertest.LoseRequest, "routed", "released cancelled 0"},
		"never ended":    {"", "routed partially_filled 4", "routed committed 4"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.conn.FaultNext(tt.fault)
			if err := f.gateway.Place(t.Context(), id); err != nil && !errors.Is(err, brokertest.ErrLost) {
				t.Fatalf("placing: %v", err)
			}
			f.wantMaybeOpen(t, id)
			if tt.fault == "" {
				f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy-1")), 4)
				f.run(t)
				f.conn.Lose(executionapp.EventCancelled)
				noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
			}
			f.clock.pass(time.Hour)
			f.conn.Cut(f.clock.now())
			f.run(t)
			f.wantMaybeOpen(t, id)
			f.tryFor(t, 3*time.Minute)
			f.want(t, "buy-1", tt.was)
			f.wantFindings(t, "unknown_order fief-1 "+map[bool]string{true: "4", false: "0"}[tt.fault == ""]+"/0")
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			if err := f.gateway.SettleOrder(t.Context(), id, &executionapp.OwnersWord{}); !errors.Is(err, fiefs.ErrOwnerNeeded) {
				t.Errorf("settling without the owner: %v, want ErrOwnerNeeded", err)
			}
			f.settleOnceCancelled(t, id, tt.was)
			f.want(t, "buy-1", tt.ended)
			_, err := f.replica.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Account: fiefs.ConnectionTrading, Approval: newApproval()})
			noErr(t, "approving the fief again", err)
		})
	}
}

// settleOnceCancelled has the owner settle the intent's order, first while the broker
// can't be asked to cancel it, which leaves it as it was.
func (f *gatewayFixture) settleOnceCancelled(t *testing.T, id execution.IntentID, was string) {
	t.Helper()
	f.conn.FaultNextCancel(brokertest.LoseRequest)
	if err := f.settle(t, id, 0); !errors.Is(err, brokertest.ErrLost) {
		t.Errorf("settling while the broker can't be asked to cancel: %v, want ErrLost", err)
	}
	f.want(t, string(id), was)
	noErr(t, "settling", f.settle(t, id, 0))
}

// wantMaybeOpen checks that the owner can't settle the intent's order, since it may
// be open.
func (f *gatewayFixture) wantMaybeOpen(t *testing.T, id execution.IntentID) {
	t.Helper()
	if err := f.settle(t, id, 0); !errors.Is(err, executionapp.ErrOrderOpen) {
		t.Errorf("settling: %v, want ErrOrderOpen", err)
	}
}

// settle has the owner settle the intent's order, saying that own units of the
// instrument in the account are theirs.
func (f *gatewayFixture) settle(t *testing.T, id execution.IntentID, own int64) error {
	t.Helper()
	return f.gateway.SettleOrder(t.Context(), id, &executionapp.OwnersWord{Session: ownerSessionID, OwnUnits: quantity(own)}) //nolint:wrapcheck // the test reads the gateway's own error
}

// TestOpenOrderIsNeverSettled has the owner settle an order while the broker's list
// lags and doesn't show it, before and after a fill, for as long as the list may lag
// and longer than a comparison takes to confirm that it isn't there (N1 of the second
// review: 8,000 PLN were spent on a lease of 5,000).
func TestOpenOrderIsNeverSettled(t *testing.T) {
	t.Parallel()
	for _, filled := range []int64{0, 4} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.conn.FreezeOrders()
		order := f.placed(t, "buy-1", execution.SideBuy, 40)
		if filled > 0 {
			f.brokerFills(t, order, filled)
		}
		for range 5 {
			f.wantMaybeOpen(t, "buy-1")
			f.clock.pass(2 * time.Second)
			f.run(t)
		}
		if got := f.usage(t, "fief-1"); got == "0 0 0 0" {
			t.Error("the money of an open order is free")
		}
		f.conn.ThawOrders()
		f.brokerFills(t, order, 40-filled)
		f.run(t)
		f.want(t, "buy-1", "routed committed 40")
	}
}

// TestUnreportedFillKeepsAnOrderFromBeingSettled has fills of an order never
// reported and the broker forget the order: the account holds more units than the
// ledger knows, or fewer after a sale, so what was spent isn't given back.
func TestUnreportedFillKeepsAnOrderFromBeingSettled(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		side      execution.Side
		cancelled bool
		// listed says the broker hasn't forgotten the order.
		listed bool
		owners int64
	}{
		"a buy":                              {side: execution.SideBuy},
		"a sale":                             {side: execution.SideSell},
		"a buy beside the owner's":           {side: execution.SideBuy, owners: 3},
		"a buy whose cancel says so":         {side: execution.SideBuy, cancelled: true},
		"a buy whose cancel and list say so": {side: execution.SideBuy, cancelled: true, listed: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.holds(t)
			if tt.owners > 0 {
				f.ownerTrades(t, execution.SideBuy, tt.owners)
			}
			order := f.placed(t, "odd", tt.side, 10)
			lost := []executionapp.BrokerEventKind{executionapp.EventFill, executionapp.EventCancelled}
			if tt.cancelled {
				lost = lost[:1]
			}
			f.conn.Lose(lost...)
			f.brokerFills(t, order, 5)
			noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "odd")))
			f.run(t)
			if !tt.listed {
				f.conn.Cut(f.clock.now())
			}
			f.tryFor(t, 5*time.Minute)
			f.wantFillMissing(t, "odd", tt.owners)
		})
	}
}

// wantFillMissing checks that the owner can't settle the intent's order, since a fill
// of it may be missing, and that trying changes nothing.
func (f *gatewayFixture) wantFillMissing(t *testing.T, id execution.IntentID, own int64) {
	t.Helper()
	was, held := f.state(t, string(id)), f.usage(t, "fief-1")
	if err := f.settle(t, id, own); !errors.Is(err, executionapp.ErrFillMayBeMissing) {
		t.Errorf("settling: %v, want ErrFillMayBeMissing", err)
	}
	f.want(t, string(id), was)
	if got := f.usage(t, "fief-1"); got != held {
		t.Errorf("usage is %s, want %s as before", got, held)
	}
}

// TestSettlingBooksWhatWasReportedFirst has the fill of an order the broker forgot
// be reported just before the owner settles it.
func TestSettlingBooksWhatWasReportedFirst(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.conn.Hold()
	f.brokerFills(t, order, 10)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, 5*time.Minute)
	f.conn.Release()
	if err := f.settle(t, "buy-1", 0); err == nil {
		t.Error("an order filled in full is settled by the owner")
	}
	f.want(t, "buy-1", "routed committed 10")
}

// TestKillStopsAFiefWhileAnothersBrokerHangs has the broker of the first fief a kill
// stops hang, and the list of the other's lag: what the ledger lists of the other is
// cancelled without waiting for the first.
func TestKillStopsAFiefWhileAnothersBrokerHangs(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	hangs := f.secondAccount(t, "fief-0")
	f.trading(t, "fief-0")
	f.trading(t, "fief-1")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-0", "buy-0", execution.SideBuy, 1)))
	f.conn.FreezeOrders()
	f.placed(t, "buy-1", execution.SideBuy, 1)
	hangs.Hang()
	killed := make(chan struct{})
	go func() {
		defer close(killed)
		if err := f.halts()["kill"](t.Context()); err != nil {
			t.Logf("killing: %v", err)
		}
	}()
	if !f.openWithin(t, f.broker, 0, 3*time.Second) {
		t.Error("the order isn't cancelled while another account's broker hangs")
	}
	hangs.Resume()
	<-killed
}

// TestKillThatMissedASaleSaysToRepeatIt has a sale the owner confirmed for a halted
// fief not be at the broker yet when a kill can't list it, or can't store that it is
// to be cancelled: the error says that the kill stands and is to be repeated, and
// the repeated one cancels the sale.
func TestKillThatMissedASaleSaysToRepeatIt(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		broken string
		sent   bool
	}{"it can't be listed": {broken: "Working"}, "its cancel can't be stored": {broken: "Request", sent: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.holds(t)
			_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
			noErr(t, "suspending", err)
			noErr(t, "selling", f.sellAll(t))
			if tt.sent {
				f.conn.FaultNext(brokertest.DelayRequest)
				if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, brokertest.ErrLost) {
					t.Fatalf("placing: %v, want the lost answer", err)
				}
			}
			f.gatewayStore.fail(tt.broken)
			f.wantRepeat(t)
			f.gatewayStore.fail()
			noErr(t, "killing again", f.halts()["kill"](t.Context()))
			f.conn.Land()
			f.clock.pass(past)
			f.run(t)
			f.run(t)
			f.wantBroker(t, f.conn.Placed(), 0)
		})
	}
}

// wantRepeat kills and checks that the kill stands and has to be repeated.
func (f *gatewayFixture) wantRepeat(t *testing.T) {
	t.Helper()
	if err := f.halts()["kill"](t.Context()); !errors.Is(err, executionapp.ErrRepeatKill) || errors.Is(err, executionapp.ErrKillNotStored) {
		t.Errorf("killing: %v, want ErrRepeatKill alone", err)
	}
	if f.newest(t, fiefsapp.Scope{Agent: "agent-1"}).ID == 0 {
		t.Error("no kill stands")
	}
}

// TestOrderForgottenAtOnceIsNeverPlacedAgain has the broker forget an order right
// after it was filled, seconds after it was sent, as at midnight.
func TestOrderForgottenAtOnceIsNeverPlacedAgain(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.conn.Lose(executionapp.EventAccepted, executionapp.EventFill)
	f.placingFails(t, id, brokertest.LoseReply)
	f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy-1")), 10)
	f.conn.Cut(f.clock.now())
	f.tryFor(t, time.Minute)
	f.wantBroker(t, 1, 0)
	f.want(t, "buy-1", "routed")
	pl, err := f.gatewayStore.Placement(t.Context(), id)
	noErr(t, "the placement", err)
	if pl.State != executionapp.PlacementUnknown {
		t.Errorf("the placement is %s, want unknown", pl.State)
	}
}

// lockedFief says whether another transaction holds the fief's row.
func (f *gatewayFixture) lockedFief(t *testing.T, id fiefs.ID) bool {
	t.Helper()
	_, err := f.pool.Exec(t.Context(), "SELECT FROM fiefs.fief WHERE fief_id = $1 FOR UPDATE NOWAIT", string(id))
	var refused *pgconn.PgError
	if err != nil && (!errors.As(err, &refused) || refused.Code != "55P03") {
		t.Errorf("trying the fief's lock: %v", err)
	}
	return err != nil
}
