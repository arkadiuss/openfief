package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// maxBrokerID is how many bytes an ID the broker chose may have to be kept as it is. The
// owner's approval names such IDs, and what is signed has a limit.
const maxBrokerID = 128

// shortIDs is a connection whose broker's IDs all have a bound: that of an order, an
// execution and a confirmation. The gateway reads through it, so an ID is the same one
// wherever the broker says it. It never says one back: it names orders by our reference.
type shortIDs struct{ Broker }

// shortID returns id, or for one of more than maxBrokerID bytes "sha256-" and its SHA-256 in
// hex. It isn't cut, since two that begin alike would become one.
func shortID(id string) string {
	if len(id) <= maxBrokerID {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	return "sha256-" + hex.EncodeToString(sum[:])
}

// Place is the connection's.
func (b shortIDs) Place(ctx context.Context, o *PlaceOrder) (execution.BrokerOrderID, error) {
	id, err := b.Broker.Place(ctx, o)
	return execution.BrokerOrderID(shortID(string(id))), err
}

// Orders is the connection's.
func (b shortIDs) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	orders, err := b.Broker.Orders(ctx, account, refs)
	return shortOrders(orders), err
}

// OpenOrders is the connection's.
func (b shortIDs) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	orders, err := b.Broker.OpenOrders(ctx, account)
	return shortOrders(orders), err
}

// shortOrders returns the orders with their IDs in bounds.
func shortOrders(orders []execution.ReportedOrder) []execution.ReportedOrder {
	orders = slices.Clone(orders)
	for i := range orders {
		orders[i].BrokerID = execution.BrokerOrderID(shortID(string(orders[i].BrokerID)))
	}
	return orders
}

// Events is the connection's.
func (b shortIDs) Events(ctx context.Context, account ledger.AccountID, after string) ([]BrokerEvent, string, error) {
	events, next, err := b.Broker.Events(ctx, account, after)
	events = slices.Clone(events)
	for i := range events {
		e := &events[i]
		e.BrokerID, e.Reference = execution.BrokerOrderID(shortID(string(e.BrokerID))), shortID(e.Reference)
		e.Fill.ID = fiefs.FillID(shortID(string(e.Fill.ID)))
	}
	return events, next, err //nolint:wrapcheck // the connection's own error
}
