package main

import (
	"context"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// wordy is a connection whose broker's IDs are very long, and differ at their end alone.
type wordy struct{ executionapp.Broker }

func long(id string) string {
	if id == "" {
		return id
	}
	return unpackable(66_000) + id
}

func (w wordy) Place(ctx context.Context, o *executionapp.PlaceOrder) (execution.BrokerOrderID, error) {
	id, err := w.Broker.Place(ctx, o)
	return execution.BrokerOrderID(long(string(id))), err
}

func (w wordy) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	orders, err := w.Broker.Orders(ctx, account, refs)
	return longOrders(orders), err
}

func (w wordy) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	orders, err := w.Broker.OpenOrders(ctx, account)
	return longOrders(orders), err
}

func longOrders(orders []execution.ReportedOrder) []execution.ReportedOrder {
	orders = slices.Clone(orders)
	for i := range orders {
		orders[i].BrokerID = execution.BrokerOrderID(long(string(orders[i].BrokerID)))
	}
	return orders
}

func (w wordy) Events(ctx context.Context, account ledger.AccountID, after string) ([]executionapp.BrokerEvent, string, error) {
	events, next, err := w.Broker.Events(ctx, account, after)
	events = slices.Clone(events)
	for i := range events {
		e := &events[i]
		e.BrokerID, e.Reference = execution.BrokerOrderID(long(string(e.BrokerID))), long(e.Reference)
		e.Fill.ID = fiefs.FillID(long(string(e.Fill.ID)))
	}
	return events, next, err //nolint:wrapcheck // the broker's own error
}

// TestLongIDsOfABrokerStayApart has a broker whose IDs have 66,000 letters and differ at
// their end alone: two orders, three fills, a direct trade and a cancel are booked as with
// short ones, no comparison finds a difference, and what is stored is short and no two IDs
// are one.
func TestLongIDsOfABrokerStayApart(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.through = wordy{f.brokers}
	f.restart(t, gatewayParams())
	f.trading(t, "fief-1")
	first, second := f.placed(t, "buy-1", execution.SideBuy, 3), f.placed(t, "buy-2", execution.SideBuy, 2)
	f.brokerFills(t, first, 1)
	f.brokerFills(t, first, 1)
	f.brokerFills(t, second, 2)
	f.tradedDirectly(t, execution.SideBuy, 1)
	f.run(t)
	f.run(t)
	f.want(t, "buy-1", "routed partially_filled 2")
	f.want(t, "buy-2", "routed committed 2")
	_, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	noErr(t, "killing", err)
	f.run(t)
	f.want(t, "buy-1", "routed committed 2")
	f.wantFindings(t, "")
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
	const ids = `(SELECT execution_id AS id FROM execution.fill UNION ALL SELECT execution_id FROM execution.outside_fill
		UNION ALL SELECT broker_order_id FROM execution.broker_order) t`
	if n := one[int](t, f.ledgerFixture, "SELECT count(DISTINCT id) FROM "+ids); n != 6 {
		t.Errorf("%d different IDs are stored, want 6: of three fills, a direct trade and two orders", n)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT max(length(id)) FROM "+ids); n > 128 {
		t.Errorf("an ID of %d letters is stored, want 128 at most", n)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT max(length(event_key)) FROM execution.broker_event"); n > 1000 {
		t.Errorf("an event is stored under a name of %d letters", n)
	}
}
