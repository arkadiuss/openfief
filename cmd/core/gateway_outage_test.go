package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// What the gateway does when a broker, a database or an account is away for long,
// or never says what became of an order.

// tryFor runs the gateway every two seconds for d, whatever it says.
func (f *gatewayFixture) tryFor(t *testing.T, d time.Duration) {
	t.Helper()
	const step = 2 * time.Second
	for ; d > 0; d -= step {
		f.tryOnce(t, step)
	}
}

// secondAccount gives fief-0 an account of its own, with its own broker, which is
// asked before the first's.
func (f *gatewayFixture) secondAccount(t *testing.T) *brokertest.Connection {
	t.Helper()
	const account ledger.AccountID = "account-0"
	b, err := brokertest.New(&brokertest.Config{
		Account: account, Cash: zloty(t, "100000"), Fee: zloty(t, "1"), Instruments: []ledger.Instrument{f.in}, Start: f.at,
	})
	noErr(t, "the second broker", err)
	noErr(t, "its price", b.SetPrice(f.in, zloty(t, "100")))
	f.brokers[account], f.on["fief-0"] = brokertest.Connect(b), account
	f.sources.accounts = append(f.sources.accounts, fiefs.SleeveAccount{ID: account, Connection: fiefs.ConnectionTrading})
	f.sources.accountCash[account] = zloty(t, "100000")
	return f.brokers[account]
}

// TestOrderTheBrokerForgotIsNeverPlacedAgain has an order without an answer fill,
// and nobody ask until the broker has forgotten it.
func TestOrderTheBrokerForgotIsNeverPlacedAgain(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the events fail", "the events are late", "placed directly"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.conn.Hold()
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.placingFails(t, id, brokertest.LoseReply)
			f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy-1")), 10)
			f.clock.pass(24 * time.Hour)
			f.conn.Cut(f.clock.now())
			f.conn.Deafen(how == "the events fail")
			if how == "placed directly" {
				if err := f.gateway.Place(t.Context(), id); err != nil {
					t.Logf("placing: %v", err)
				}
			}
			f.tryFor(t, time.Minute)
			f.wantBroker(t, 1, 0)
			f.want(t, "buy-1", "routed")
			f.conn.Deafen(false)
			f.conn.Release()
			f.tryFor(t, 10*time.Second)
			f.wantBroker(t, 1, 0)
			if got := f.state(t, "buy-1"); got != "routed committed 10" && got != "routed reconciled 10" {
				t.Errorf("once its events came the intent is %q, want it filled", got)
			}
		})
	}
}

// TestLateRejectionEndsOnlyItsOwnAttempt has the first attempt rejected, which is
// told while the second is on its way to the broker.
func TestLateRejectionEndsOnlyItsOwnAttempt(t *testing.T) {
	t.Parallel()
	for _, fault := range []brokertest.Fault{"", brokertest.LoseReply} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 40)
		f.placingFails(t, id, brokertest.RejectLate)
		f.clock.pass(past)
		f.conn.FaultNext(fault)
		other := f.newReplica(t)
		f.conn.BeforePlace = func(*executionapp.PlaceOrder) {
			f.conn.Release()
			f.conn.Hold()
			noErr(t, "receiving", other.gateway.ReceiveEvents(t.Context()))
		}
		if err := f.gateway.Place(t.Context(), id); err != nil && !errors.Is(err, brokertest.ErrLost) {
			t.Fatalf("placing: %v", err)
		}
		f.wantBroker(t, 1, 1)
		if got := f.usage(t, "fief-1"); got == "0 0 0 0" {
			t.Error("the reservation is released while the order is open")
		}
		f.clock.pass(past)
		f.run(t)
		f.wantBroker(t, 1, 1)
		f.want(t, "buy-1", "routed working 0")
	}
}

// TestRejectionIsHeardBeforeTheNextAttempt has an attempt rejected, and nobody read
// the events until another is due.
func TestRejectionIsHeardBeforeTheNextAttempt(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 40)
	f.placingFails(t, id, brokertest.RejectLate)
	f.conn.Release()
	f.clock.pass(past)
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 0, 0)
	f.want(t, "buy-1", "released")
}

// TestRejectionTheBrokerRepeatsReleasesTheIntent has two attempts rejected, the
// second with an answer.
func TestRejectionTheBrokerRepeatsReleasesTheIntent(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 40)
	f.placingFails(t, id, brokertest.RejectLate)
	f.clock.pass(past)
	f.broker.RejectNext()
	f.conn.BeforePlace = func(*executionapp.PlaceOrder) {
		f.conn.Release()
		noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	}
	noErr(t, "placing", f.gateway.Place(t.Context(), id))
	f.wantBroker(t, 0, 0)
	f.want(t, "buy-1", "released")
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("usage is %s, want nothing", got)
	}
}

// TestKillCancelsEverythingWhileTheDatabaseHangs kills with more orders open than
// are cancelled at once, while nothing can be stored of it.
func TestKillCancelsEverythingWhileTheDatabaseHangs(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	const orders = 20
	for k := range orders {
		f.placed(t, fmt.Sprintf("buy-%d", k), execution.SideBuy, 1)
	}
	f.gatewayStore.hang("Request", "Working")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	killed := make(chan struct{})
	go func() {
		defer close(killed)
		if _, err := f.gateway.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID); err == nil {
			t.Error("the kill says nothing of what hangs")
		}
	}()
	if !f.openWithin(t, f.broker, 0, time.Second) {
		t.Errorf("%d orders are open a second after the kill, want none", len(f.broker.OpenOrders()))
	}
	cancel()
	<-killed
}

// openWithin says whether the broker has just n orders open before d is over.
func (f *gatewayFixture) openWithin(t *testing.T, b interface {
	OpenOrders() []brokertest.OrderStatus
}, n int, d time.Duration,
) bool {
	t.Helper()
	tick, over := time.NewTicker(time.Millisecond), time.NewTimer(d)
	defer tick.Stop()
	defer over.Stop()
	for len(b.OpenOrders()) != n {
		select {
		case <-tick.C:
		case <-over.C:
			return false
		}
	}
	return true
}

// TestSlowAccountHoldsUpNoOthersCancels kills with one account's broker hanging
// and no database.
func TestSlowAccountHoldsUpNoOthersCancels(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	slow := f.secondAccount(t)
	f.trading(t, "fief-0")
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-0", "buy-0", execution.SideBuy, 1)))
	slow.Hang()
	f.closePools()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	killed := make(chan struct{})
	go func() {
		defer close(killed)
		if _, err := f.gateway.Kill(ctx, fiefsapp.Scope{}, ownerSessionID); err == nil {
			t.Error("the kill says nothing of what hangs")
		}
	}()
	if !f.openWithin(t, f.broker, 0, time.Second) {
		t.Error("the order of the account that answers waits for the one that doesn't")
	}
	cancel()
	<-killed
}

// TestSaleWithoutAnAnswerExplainsItsUnits has a sale fill whose answer and events
// are lost for a while, and the look-up fail once.
func TestSaleWithoutAnAnswerExplainsItsUnits(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-2")
	f.holds(t)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "other", execution.SideBuy, 1)))
	f.brokerFills(t, f.onlyOrder(t, ref("fief-2", "other")), 1)
	f.runFor(t, time.Minute)
	f.conn.Hold()
	f.placingFails(t, f.routed(t, "fief-1", "sell-1", execution.SideSell, 5), brokertest.LoseReply)
	f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "sell-1")), 5)
	for k := range 45 {
		if k == 8 {
			f.conn.Disconnect()
		}
		f.tryFor(t, 2*time.Second)
		f.conn.Reconnect()
		_, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
		noErr(t, "comparing", err)
		if got := f.findings(t); strings.Contains(got, "missing_units") {
			t.Fatalf("after %d s the comparison found %q", 2*(k+1), got)
		}
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.submit(t, "fief-2", "goes-on", execution.SideBuy, 1)
	f.conn.Release()
	f.runFor(t, time.Minute)
	f.wantFindings(t, "")
}

// TestOrderWithoutAnAnswerSuspendsNobody has a request get lost and the events
// fail, so that nobody can tell for minutes that there is no order.
func TestOrderWithoutAnAnswerSuspendsNobody(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1), brokertest.LoseRequest)
	f.conn.Deafen(true)
	f.tryFor(t, 2*time.Minute)
	f.wantBroker(t, 0, 0)
	f.wantFindings(t, "")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.conn.Deafen(false)
	f.tryFor(t, 4*time.Second)
	f.wantBroker(t, 1, 1)
}

// TestOrdersThatLagBehindTheEventsAreExplained has the broker's list of orders
// still show one open whose fill it reported.
func TestOrdersThatLagBehindTheEventsAreExplained(t *testing.T) {
	t.Parallel()
	for _, thaws := range []bool{true, false} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		order := f.placed(t, "buy-1", execution.SideBuy, 10)
		f.conn.FreezeOrders()
		f.brokerFills(t, order, 10)
		f.tryFor(t, f.params.Lag-2*time.Second)
		f.wantFindings(t, "")
		f.submit(t, "fief-1", "goes-on", execution.SideBuy, 1)
		if thaws {
			f.conn.ThawOrders()
		}
		f.tryFor(t, 2*time.Minute)
		if thaws {
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			f.want(t, "buy-1", "routed reconciled 10")
			continue
		}
		f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	}
}

// TestOrderWhoseEventsAreLostIsFinished loses what the broker says of an order's
// end, or of its fills, for good, while its list of orders shows it.
func TestOrderWhoseEventsAreLostIsFinished(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		lost   executionapp.BrokerEventKind
		cancel bool
		want   string
	}{
		"the end of a cancelled order": {lost: executionapp.EventCancelled, cancel: true, want: "routed reconciled 4"},
		"the fills of a filled order":  {lost: executionapp.EventFill, want: "routed cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			order := f.placed(t, "buy-1", execution.SideBuy, 10)
			if tt.cancel {
				f.brokerFills(t, order, 4)
			}
			f.run(t)
			f.conn.Lose(tt.lost)
			if tt.cancel {
				noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel))
			} else {
				f.brokerFills(t, order, 10)
			}
			f.tryFor(t, 5*time.Minute)
			f.want(t, "buy-1", tt.want)
			if tt.cancel {
				f.wantFief(t, "fief-1", fiefs.StateActive, "")
				return
			}
			_, err := f.replica.ledger.SettleAtBooked(t.Context(), "buy-1", ownerSessionID)
			noErr(t, "the owner settling it", err)
			f.want(t, "buy-1", "released cancelled 0")
			f.approveNaming(t, "buy-1")
		})
	}
}

// TestWithdrawnOrderIsFreeThoughNobodySaidSo has an agent withdraw an order that the broker
// cancels, and the event lost, for good: the broker's list ends it once an event can't be
// on its way any more, however long a difference takes to suspend. The money is free then,
// and the fief isn't suspended. Fills that the list counts and that never came stay
// reserved, and suspend it when the owner's time is over, counted from when they were first
// seen missing.
func TestWithdrawnOrderIsFreeThoughNobodySaidSo(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		confirm time.Duration
		filled  int64
		before  time.Duration // How long the fills are missing when it is withdrawn.
		ends    string
	}{
		"a long time to suspend":  {confirm: 30 * time.Minute, ends: "released cancelled 0"},
		"a short one":             {confirm: 30 * time.Second, ends: "released cancelled 0"},
		"with fills nobody told":  {confirm: 30 * time.Minute, filled: 4, ends: "routed cancelled 0"},
		"with fills missing long": {confirm: 30 * time.Minute, filled: 4, before: 10 * time.Minute, ends: "routed cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.params.Patience.Confirm = tt.confirm
			f.replica = f.newReplica(t)
			f.ledgerFixture.ledger = f.replica.ledger
			f.trading(t, "fief-1")
			order := f.placed(t, "buy-1", execution.SideBuy, 10)
			f.run(t)
			f.conn.Lose(executionapp.EventCancelled, executionapp.EventFill)
			if tt.filled > 0 {
				f.brokerFills(t, order, tt.filled)
			}
			f.clock.pass(time.Minute)
			f.run(t)
			f.runFor(t, tt.before)
			noErr(t, "withdrawing", f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel))
			f.wantBroker(t, 1, 0)
			f.clock.pass(time.Minute)
			f.run(t)
			f.runFor(t, 110*time.Second)
			f.want(t, "buy-1", "routed working 0")
			f.runFor(t, 10*time.Second)
			f.want(t, "buy-1", tt.ends)
			f.wantReservedFor(t, tt.filled)
			f.runFor(t, 30*time.Minute-tt.before-5*time.Minute)
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			f.runFor(t, 5*time.Minute)
			f.want(t, "buy-1", tt.ends)
			f.wantReservedFor(t, tt.filled)
			if tt.filled == 0 {
				f.wantFief(t, "fief-1", fiefs.StateActive, "")
				f.wantFindings(t, "")
				return
			}
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			f.wantAnnouncedOnce(t, "unreported_fill")
		})
	}
}

// wantReservedFor fails the test unless fief-1 has money reserved for this many units.
func (f *gatewayFixture) wantReservedFor(t *testing.T, n int64) {
	t.Helper()
	r := f.get(t, "fief-1")
	used := r.Fief.Budget.Usage().Reserved.Amount()
	low, high := kernel.NewDecimal(n*100, 0), kernel.NewDecimal(n*101, 0)
	if used.Cmp(low) < 0 || used.Cmp(high) > 0 {
		t.Errorf("%s is reserved, want what %d units cost", used, n)
	}
}

// TestFillThatCannotBeBookedIsKept has the broker report fills that no fief can
// take as they are.
func TestFillThatCannotBeBookedIsKept(t *testing.T) {
	t.Parallel()
	pounds, err := kernel.ParseCurrency("GBP")
	noErr(t, "the currency", err)
	one := func(n string) kernel.Money {
		return kernel.NewMoney(kernel.NewDecimal(1, 0), pounds).Mul(decimal(t, n))
	}
	for name, tt := range map[string]struct {
		// why the ledger keeps it, empty for one that is no fill it could keep.
		why    executionapp.Why
		change func(*executionapp.BrokerEvent)
	}{
		"another currency":      {executionapp.WhyInvalidOrder, func(e *executionapp.BrokerEvent) { e.Fill.Price, e.Fill.Fee = one("100"), one("1") }},
		"a fee in another":      {executionapp.WhyFee, func(e *executionapp.BrokerEvent) { e.Fill.Fee = one("1") }},
		"a rebate":              {executionapp.WhyFee, func(e *executionapp.BrokerEvent) { e.Fill.Fee = zloty(t, "-1") }},
		"no fee":                {executionapp.WhyFee, func(e *executionapp.BrokerEvent) { e.Fill.Fee = kernel.Money{} }},
		"no time":               {executionapp.WhyNoTime, func(e *executionapp.BrokerEvent) { e.Fill.At = time.Time{} }},
		"no units":              {"", func(e *executionapp.BrokerEvent) { e.Fill.Quantity = quantity(0) }},
		"no currency":           {"", func(e *executionapp.BrokerEvent) { e.Fill.Price, e.Fill.Fee = kernel.Money{}, kernel.Money{} }},
		"an ID that is no text": {"", func(e *executionapp.BrokerEvent) { e.Fill.ID = "a\xffb\x00c" }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			order := f.placed(t, "buy-1", execution.SideBuy, 10)
			e := executionapp.BrokerEvent{
				Kind: executionapp.EventFill, Ref: ref("fief-1", "buy-1"), BrokerID: order, Quantity: quantity(10), Limit: zloty(t, "100"),
				Fill: execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at},
			}
			tt.change(&e)
			f.conn.Report(&e)
			f.brokerFills(t, order, 2)
			f.tryFor(t, 4*time.Second)
			kept := "SELECT count(*) FROM execution.unreadable_event"
			if tt.why != "" {
				// The fief's books miss it, so the fief is suspended and the order cancelled,
				// but it isn't settled.
				f.want(t, "buy-1", "routed cancelled 2")
				f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
				kept = "SELECT count(*) FROM execution.unbooked_fill WHERE why = '" + string(tt.why) + "'"
			} else {
				f.want(t, "buy-1", "routed partially_filled 2")
			}
			if n := onlyInt(t, f, kept); n != 1 {
				t.Errorf("%d fills are kept, want 1", n)
			}
		})
	}
}

// TestFillWithoutALimitIsBookedFirst has the answer to an order lost, and the first
// that is heard of it be a fill that leaves its limit and quantity out.
func TestFillWithoutALimitIsBookedFirst(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.conn.Hold()
	f.placingFails(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10), brokertest.LoseReply)
	order := f.onlyOrder(t, ref("fief-1", "buy-1"))
	f.conn.Release()
	f.conn.Cut(f.at)
	f.conn.Lose(executionapp.EventFill)
	fill, err := f.conn.Fill(order, quantity(4))
	noErr(t, "filling", err)
	f.conn.Lose()
	f.conn.Report(&executionapp.BrokerEvent{Kind: executionapp.EventFill, Ref: ref("fief-1", "buy-1"), BrokerID: order, Fill: fill})
	f.run(t)
	f.want(t, "buy-1", "routed partially_filled 4")
	f.conn.Report(&executionapp.BrokerEvent{
		Kind: executionapp.EventAccepted, Ref: ref("fief-1", "buy-1"), BrokerID: order, Quantity: quantity(10), Limit: zloty(t, "100"),
	})
	f.tryFor(t, 5*time.Minute)
	f.want(t, "buy-1", "routed partially_filled 4")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.unbooked_fill"); n != 0 {
		t.Errorf("%d fills are kept, want none", n)
	}
}

// TestFillWithoutALimitIsBooked has a fill's event leave out the order's limit,
// which the ledger knows.
func TestFillWithoutALimitIsBooked(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.conn.Report(&executionapp.BrokerEvent{
		Kind: executionapp.EventFill, Ref: ref("fief-1", "buy-1"), BrokerID: order,
		Fill: execution.Fill{ID: "exec-odd", Quantity: quantity(1), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at},
	})
	noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	f.want(t, "buy-1", "routed partially_filled 1")
}

// unpackable returns n letters that hardly compress.
func unpackable(n int) string {
	var b strings.Builder
	for k := 0; b.Len() < n; k++ {
		fmt.Fprintf(&b, "%x", sha256.Sum256([]byte{byte(k), byte(k >> 8)}))
	}
	return b.String()[:n]
}

// onlyInt returns the number sql selects.
func onlyInt(t *testing.T, f *gatewayFixture, sql string) int {
	t.Helper()
	return one[int](t, f.ledgerFixture, sql)
}

// decimal parses a decimal.
func decimal(t *testing.T, s string) kernel.Decimal {
	t.Helper()
	d, err := kernel.ParseDecimal(s)
	noErr(t, "the decimal", err)
	return d
}

// TestKillNeverCancelsASaleConfirmedAfterIt has a kill fail in part, or not be
// stored at all, and the owner then sell what the fief holds.
func TestKillNeverCancelsASaleConfirmedAfterIt(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		stored bool
		damage func(*testing.T, *gatewayFixture) func()
	}{
		"another fief is stuck": {true, func(t *testing.T, f *gatewayFixture) func() {
			t.Helper()
			return f.holdRow(t, "fief-2")
		}},
		"its event can't be told": {true, func(_ *testing.T, f *gatewayFixture) func() {
			f.outbox.fails = "kill.stands"
			return func() { f.outbox.fails = "" }
		}},
		"it couldn't be stored": {false, func(t *testing.T, f *gatewayFixture) func() {
			t.Helper()
			f.sql(t, "ALTER TABLE fiefs.kill RENAME TO kill_away")
			return func() { f.sql(t, "ALTER TABLE fiefs.kill_away RENAME TO kill") }
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-2")
			f.holds(t)
			repair := tt.damage(t, f)
			if err := f.halts()["kill"](t.Context()); err == nil || errors.Is(err, fiefsapp.ErrKillUnrecorded) == tt.stored {
				t.Fatalf("killing: %v, and that it is stored is %t", err, tt.stored)
			}
			repair()
			noErr(t, "selling", f.sellAll(t))
			f.tryFor(t, 30*time.Second)
			f.wantBroker(t, 2, 1)
		})
	}
}

// TestKillIsOverOnceItIsCleared has the owner clear a kill at once and approve the
// fief again: what the kill was to cancel is done, and a new order stays.
func TestKillIsOverOnceItIsCleared(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	noErr(t, "killing", f.halts()["kill"](t.Context()))
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	_, err := f.replica.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval()})
	noErr(t, "approving the fief again", err)
	f.placed(t, "buy-1", execution.SideBuy, 1)
	f.run(t)
	f.wantBroker(t, 1, 1)
}

// TestKillSparesASaleConfirmedWhileItGoesOut has the owner confirm the sale while
// the kill, stored already, is still asking the broker.
func TestKillSparesASaleConfirmedWhileItGoesOut(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	sold := make(chan struct{})
	f.outbox.before = func(kind string) {
		if kind == "fief.suspend" {
			f.gatewayStore.once("Working", func() {
				noErr(t, "selling", f.sellAll(t))
				noErr(t, "placing", f.newReplica(t).gateway.PlaceOrders(t.Context()))
				close(sold)
			})
		}
	}
	var asked atomic.Bool
	f.conn.BeforeOpenOrders = func() {
		if !asked.Swap(true) {
			<-sold
		}
	}
	noErr(t, "killing", f.halts()["kill"](t.Context()))
	f.run(t)
	f.wantBroker(t, 2, 1)
}

// sql runs statements on the database.
func (f *gatewayFixture) sql(t *testing.T, statements string) {
	t.Helper()
	_, err := f.pool.Exec(t.Context(), statements)
	noErr(t, "changing the database", err)
}

// TestHaltedFiefsSaleStaysWhateverFails has the database fail while the orders of a
// suspended fief are swept.
func TestHaltedFiefsSaleStaysWhateverFails(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	noErr(t, "selling", f.sellAll(t))
	noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
	f.gatewayStore.fail("PlacementOf")
	f.tryFor(t, 4*time.Second)
	f.wantBroker(t, 2, 1)
}

// TestCancelOfASecondOrderIsNotTheFirsts has the broker confirm the cancel of
// another order under the same reference.
func TestCancelOfASecondOrderIsNotTheFirsts(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 40)
	f.conn.Report(&executionapp.BrokerEvent{
		Kind: executionapp.EventCancelled, Ref: ref("fief-1", "buy-1"), BrokerID: "sim-99", Quantity: quantity(40), Limit: zloty(t, "100"),
		Reference: "sim-cancel-99",
	})
	noErr(t, "receiving", f.gateway.ReceiveEvents(t.Context()))
	f.want(t, "buy-1", "routed working 0")
	if got := f.usage(t, "fief-1"); got == "0 0 0 0" {
		t.Error("the reservation is released while the order is open")
	}
}

// TestExpiryOfAnIntentThatWaitsReleasesIt expires an intent the owner hasn't approved, before
// its fief's scope ends, which leaves it as it is, and then twice after.
func TestExpiryOfAnIntentThatWaitsReleasesIt(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.sources.params[execution.RuleScopeExpiry][execution.ParamExpires] = f.clock.now().Add(time.Minute).UTC().Format(time.RFC3339)
	f.waitingToo(t)
	noErr(t, "expiring too early", f.gateway.Cancel(t.Context(), "fief-2", "waits", execution.EventExpire))
	f.want(t, "waits", "awaiting_approval")
	f.clock.pass(2 * time.Minute)
	noErr(t, "expiring", f.gateway.Cancel(t.Context(), "fief-2", "waits", execution.EventExpire))
	f.want(t, "waits", "released")
	if got := f.usage(t, "fief-2"); got != "0 0 0 0" {
		t.Errorf("usage is %s, want nothing", got)
	}
	noErr(t, "expiring again", f.gateway.Cancel(t.Context(), "fief-2", "waits", execution.EventExpire))
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.placement"); n != 0 {
		t.Errorf("%d placements are stored, want none", n)
	}
}

// TestOutageLeavesFewRows runs the gateway for two minutes without a broker.
func TestOutageLeavesFewRows(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	before := onlyInt(t, f, "SELECT count(*) FROM execution.reconciliation")
	f.conn.Disconnect()
	f.tryFor(t, 4*time.Minute)
	if n := onlyInt(t, f, "SELECT count(*) FROM execution.reconciliation") - before; n != 1 {
		t.Errorf("the outage left %d comparisons, want 1", n)
	}
	f.conn.Reconnect()
	f.run(t)
	f.submit(t, "fief-1", "goes-on", execution.SideBuy, 1)
}

// TestDifferenceIsntConfirmedAcrossAnOutage has units missing just before an
// outage that is longer than a difference has to stay, and just after it: of the outage
// only as long as a comparison is good for counts.
func TestDifferenceIsntConfirmedAcrossAnOutage(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.params.Patience.Confirm = freshFor + time.Minute
	f.replica = f.newReplica(t)
	f.ledgerFixture.ledger = f.replica.ledger
	f.holds(t)
	f.ownerTrades(t, execution.SideSell, 4)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, unitsSold)
	f.conn.Disconnect()
	f.clock.pass(time.Hour)
	f.tryFor(t, 2*time.Second)
	f.conn.Reconnect()
	f.run(t)
	f.wantFindings(t, unitsSold)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.tryFor(t, 50*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.tryFor(t, 50*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
}

// TestTakenReferenceReleasesItsIntent has an intent's reference taken by another's
// order, as two IDs with one hash would.
func TestTakenReferenceReleasesItsIntent(t *testing.T) {
	t.Parallel()
	for _, expires := range []bool{false, true} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.placed(t, "buy-1", execution.SideBuy, 1)
		f.routed(t, "fief-1", "buy-2", execution.SideBuy, 1)
		_, err := f.pool.Exec(t.Context(), "UPDATE execution.placement SET client_ref = $1", string(ref("fief-1", "buy-2")))
		noErr(t, "taking the reference", err)
		if expires {
			noErr(t, "expiring", f.gateway.Cancel(t.Context(), "fief-1", "buy-2", execution.EventExpire))
		} else {
			noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
		}
		f.want(t, "buy-2", "released")
	}
}

// TestErrorsQuoteWhatTheAgentWrote has an intent's ID hold a line of its own, stored before such
// an ID was refused.
func TestErrorsQuoteWhatTheAgentWrote(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	const id execution.IntentID = "buy\nlevel=info msg=fine"
	f.rename(t, f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1), id)
	f.gatewayStore.fail("Begin")
	placing := f.gateway.PlaceOrders(t.Context())
	stopping := f.gateway.Cancel(t.Context(), "fief-1", id, execution.EventExpire)
	for _, err := range []error{placing, stopping} {
		if err == nil || strings.Contains(err.Error(), "\nlevel=info") {
			t.Errorf("the error is %q, want the ID quoted", err)
		}
	}
}
