package main

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// tradedDirectly has somebody trade n units directly at the broker, at 100 PLN each and a
// fee of 1 PLN, which the broker reports.
func (f *gatewayFixture) tradedDirectly(t *testing.T, side execution.Side, n int64) {
	t.Helper()
	id, err := f.conn.Direct(f.in, side, quantity(n), zloty(t, "100"))
	noErr(t, "the direct order", err)
	f.brokerFills(t, id, n)
}

// directFill is the report of a direct buy of 2 units under the execution ID.
func (f *gatewayFixture) directFill(t *testing.T, id fiefs.FillID) *executionapp.BrokerEvent {
	t.Helper()
	return &executionapp.BrokerEvent{
		Kind: executionapp.EventFill, BrokerID: "direct", Instrument: f.in, Side: execution.SideBuy, Quantity: quantity(2), Limit: zloty(t, "100"),
		Fill: execution.Fill{ID: id, Quantity: quantity(2), Price: zloty(t, "100"), Fee: zloty(t, "1"), At: f.at},
	}
}

// wantEvents fails the test unless this many events of the kind were published.
func (f *gatewayFixture) wantEvents(t *testing.T, kind string, want int) {
	t.Helper()
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1", kind); n != want {
		t.Errorf("%d events %s, want %d", n, kind, want)
	}
}

// wantOutside fails the test unless this many fills are booked outside any fief.
func (f *gatewayFixture) wantOutside(t *testing.T, want int) {
	t.Helper()
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.outside_fill"); n != want {
		t.Errorf("%d fills are booked outside any fief, want %d", n, want)
	}
}

// TestAccountIsComparedExactly has units and cash come to the account that nobody reported,
// more and fewer than the ledger has: each is found and announced once, by its record, and
// suspends nobody while every fief has what is its own.
func TestAccountIsComparedExactly(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.wantFindings(t, "")
	f.ownerTrades(t, execution.SideBuy, 5)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, "other_units  10/15, other_cash  98999/98498")
	f.wantEvents(t, "reconciliation.other_units", 0)
	f.runFor(t, 3*time.Minute)
	f.wantAnnouncedOnce(t, "other_units")
	f.wantAnnouncedOnce(t, "other_cash")
	f.ownerTrades(t, execution.SideSell, 5)
	f.runFor(t, time.Minute)
	f.wantFindings(t, "other_cash  98999/98997")
	in := map[kernel.Currency]kernel.Decimal{zloty(t, "1").Currency(): zloty(t, "99998").Amount()}
	f.sources.besides = execution.Amounts{Cash: in} // The ledger learns of the 2 PLN.
	f.runFor(t, time.Minute)
	f.wantFindings(t, "")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.placed(t, "buy-1", execution.SideBuy, 1)
}

// TestDirectTradeThatLeavesEnoughSuspendsNobody has somebody buy and sell directly on the
// account, which the broker reports twice: each trade is booked outside any fief and
// announced once, and nothing differs.
func TestDirectTradeThatLeavesEnoughSuspendsNobody(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.conn.Freeze()
	f.tradedDirectly(t, execution.SideBuy, 30)
	f.run(t)
	f.wantOutside(t, 1)
	f.wantFindings(t, "") // The broker's figures lag behind the trade.
	f.conn.Thaw()
	f.runFor(t, time.Minute)
	f.wantFindings(t, "")
	f.tradedDirectly(t, execution.SideSell, 30)
	f.conn.Repeat()
	f.runFor(t, 2*time.Minute)
	f.wantOutside(t, 2)
	f.wantFindings(t, "")
	f.wantEvents(t, "direct_trade.booked", 2)
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.placed(t, "buy-1", execution.SideBuy, 1)
}

// TestDirectTradeSuspendsTheFiefsItLeavesShort has somebody sell units that fief-1 holds, or
// spend cash that both fiefs still have to spend: each fief that is short is suspended by
// the very run that hears of it, before anything of its is sent, and no other.
func TestDirectTradeSuspendsTheFiefsItLeavesShort(t *testing.T) {
	t.Parallel()
	active, suspended := fiefs.StateActive, fiefs.StateSuspended
	for name, tt := range map[string]struct {
		side     execution.Side
		units    int64
		second   fiefs.State
		findings string
	}{
		"units": {execution.SideSell, 4, active, "missing_units fief-1 10/6"},
		"cash":  {execution.SideBuy, 900, suspended, "missing_cash fief-1 8999/8998, missing_cash fief-2 8999/8998"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-2")
			f.holds(t)
			f.routed(t, "fief-1", "buy-1", execution.SideBuy, 1)
			f.routed(t, "fief-2", "buy-2", execution.SideBuy, 1)
			f.tradedDirectly(t, tt.side, tt.units)
			f.run(t)
			f.wantFindings(t, tt.findings)
			f.wantFief(t, "fief-1", suspended, fiefs.SuspensionReconciliation)
			f.runFor(t, 2*time.Minute)
			f.want(t, "buy-1", "released cancelled 0")
			if tt.second == active {
				f.wantFief(t, "fief-2", active, "")
				f.wantBroker(t, 2, 1)
			} else {
				f.want(t, "buy-2", "released cancelled 0")
				f.wantFief(t, "fief-2", suspended, fiefs.SuspensionReconciliation)
				f.wantBroker(t, 1, 0)
			}
			f.wantEvents(t, "direct_trade.booked", 1)
		})
	}
}

// TestDirectOrderIsAnnounced has somebody place an order directly that is still open: it is
// announced at once, by the broker's ID, and once, and suspends and cancels nothing.
func TestDirectOrderIsAnnounced(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	id, err := f.conn.Direct(f.in, execution.SideBuy, quantity(3), zloty(t, "50"))
	noErr(t, "the direct order", err)
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantFindings(t, "direct_order  0/3")
	if got := one[string](t, f.ledgerFixture, "SELECT broker_order_id FROM execution.difference WHERE kind = 'direct_order' LIMIT 1"); got != string(id) {
		t.Errorf("the record names order %q, want %q", got, id)
	}
	f.runFor(t, 3*time.Minute)
	f.wantAnnouncedOnce(t, "direct_order")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantBroker(t, 1, 1)
}

// TestDirectTradeThatCannotBeBookedIsKept has the broker report direct fills that don't say
// what they are, or that can't be told from another: none is booked, each is kept and
// announced once, and the events behind it are booked.
func TestDirectTradeThatCannotBeBookedIsKept(t *testing.T) {
	t.Parallel()
	booked := func(t *testing.T, f *gatewayFixture) string {
		t.Helper()
		return one[string](t, f.ledgerFixture, "SELECT execution_id FROM execution.fill WHERE intent_id = 'bought'")
	}
	for name, change := range map[string]func(*testing.T, *gatewayFixture, *executionapp.BrokerEvent){
		"no time":       func(_ *testing.T, _ *gatewayFixture, e *executionapp.BrokerEvent) { e.Fill.At = time.Time{} },
		"no instrument": func(_ *testing.T, _ *gatewayFixture, e *executionapp.BrokerEvent) { e.Instrument = ledger.Instrument{} },
		"no side":       func(_ *testing.T, _ *gatewayFixture, e *executionapp.BrokerEvent) { e.Side = "" },
		"no units":      func(_ *testing.T, _ *gatewayFixture, e *executionapp.BrokerEvent) { e.Fill.Quantity = quantity(0) },
		"a fee of nothing": func(t *testing.T, _ *gatewayFixture, e *executionapp.BrokerEvent) {
			t.Helper()
			e.Fill.Fee = kernel.NewMoney(zloty(t, "1").Amount(), kernel.Currency{})
		},
		"a fief's execution": func(t *testing.T, f *gatewayFixture, e *executionapp.BrokerEvent) {
			t.Helper()
			e.Fill.ID = fiefs.FillID(booked(t, f))
		},
		"an order of ours": func(t *testing.T, f *gatewayFixture, e *executionapp.BrokerEvent) {
			t.Helper()
			e.BrokerID = f.onlyOrder(t, ref("fief-1", "bought"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.holds(t)
			e := f.directFill(t, "direct-exec")
			change(t, f, e)
			f.conn.Report(e)
			f.brokerFills(t, f.placed(t, "buy-1", execution.SideBuy, 1), 1)
			f.conn.Repeat()
			f.runFor(t, 30*time.Second)
			f.wantOutside(t, 0)
			f.wantEvents(t, "broker_event.unreadable", 1)
			f.want(t, "buy-1", "routed committed 1")
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
		})
	}
}

// TestDirectTradeWithAnOddFeeIsBooked books direct trades as the broker charged them: with a
// rebate, with no fee and in another currency. The account's cash is all that has to add up.
func TestDirectTradeWithAnOddFeeIsBooked(t *testing.T) {
	t.Parallel()
	euro, err := kernel.ParseCurrency("EUR")
	noErr(t, "the currency", err)
	f := newGatewayFixture(t)
	f.holds(t)
	for id, fee := range map[fiefs.FillID]kernel.Money{
		"rebate": zloty(t, "-0.5"), "none": {}, "euro": kernel.NewMoney(zloty(t, "2").Amount(), euro),
	} {
		e := f.directFill(t, id)
		e.Fill.Fee = fee
		f.conn.Report(e)
	}
	f.runFor(t, 2*time.Minute)
	f.wantOutside(t, 3)
	f.wantFindings(t, "other_units  16/10, other_cash  -2/0, other_cash  98399.5/98999")
}

// TestFillIsBookedOnce checks that an execution ID booked outside any fief is booked to no
// order, which keeps the fief's fill (D-247), nor the other way round, whoever tries.
func TestFillIsBookedOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	f.conn.Report(f.directFill(t, "direct-exec"))
	f.run(t)
	order := f.placed(t, "buy-1", execution.SideBuy, 1)
	fill := f.fillOf(t, "direct-exec", 1)
	fill.ID = "direct-exec"
	got, err := f.replica.ledger.Fill(t.Context(), "buy-1", &execution.Order{BrokerID: order, Account: gatewayAccount, Quantity: quantity(1), Limit: zloty(t, "100")}, fill)
	noErr(t, "booking", err)
	if got.Unbooked != executionapp.WhyTaken {
		t.Errorf("the fief's fill is kept as %q, want %q", got.Unbooked, executionapp.WhyTaken)
	}
	_, err = f.pool.Exec(t.Context(), `
		INSERT INTO execution.outside_fill (account_id, execution_id, broker_order_id, side, isin, symbol, units, price, currency, fee, fee_currency, filled_at, booked_at)
		SELECT account_id, execution_id, 'direct', 'buy', 'X', 'X', units, price, 'PLN', fee, 'PLN', filled_at, booked_at FROM execution.fill`)
	if err == nil {
		t.Error("a fief's fill was booked outside it too")
	}
}

// TestFillBookedWhileTheBooksAreRead has a fill booked after a comparison read the fief's
// share and before it added up the fills, in an account with no more cash than the fief
// needs: the books are read again, and nobody is short.
func TestFillBookedWhileTheBooksAreRead(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.tradedDirectly(t, execution.SideBuy, 949) // 5,099 PLN are left.
	f.run(t)
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	f.gatewayStore.meanwhile = func() {
		f.brokerFills(t, order, 10)
		noErr(t, "receiving", f.newReplica(t).gateway.ReceiveEvents(t.Context()))
	}
	c, err := f.gateway.ReconcileAccount(t.Context(), gatewayAccount)
	noErr(t, "reconciling", err)
	if f.gatewayStore.meanwhile != nil || len(c.Findings) != 0 {
		t.Errorf("found %+v, want nothing", c.Findings)
	}
	f.want(t, "buy-1", "routed committed 10")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
}
