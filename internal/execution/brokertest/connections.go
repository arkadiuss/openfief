package brokertest

import (
	"context"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Connections are the connections to several accounts, each its own broker, taken
// for one (app.Broker).
type Connections map[ledger.AccountID]*Connection

var _ app.Broker = Connections(nil)

// Place places the order on its account's connection (app.Broker).
func (m Connections) Place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	c, err := m.of(o.Account)
	if err != nil {
		return "", err
	}
	return c.Place(ctx, o)
}

// Cancel cancels on the account's connection (app.Broker).
func (m Connections) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	c, err := m.of(account)
	if err != nil {
		return err
	}
	return c.Cancel(ctx, account, ref)
}

// Orders asks the account's connection (app.Broker).
func (m Connections) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	c, err := m.of(account)
	if err != nil {
		return nil, err
	}
	return c.Orders(ctx, account, refs)
}

// Remembers asks the account's connection (app.Broker).
func (m Connections) Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	c, err := m.of(account)
	if err != nil {
		return false, err
	}
	return c.Remembers(ctx, account, since)
}

// OpenOrders asks the account's connection (app.Broker).
func (m Connections) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	c, err := m.of(account)
	if err != nil {
		return nil, err
	}
	return c.OpenOrders(ctx, account)
}

// Holdings asks the account's connection (app.Broker).
func (m Connections) Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	c, err := m.of(account)
	if err != nil {
		return nil, err
	}
	return c.Holdings(ctx, account)
}

// Cash asks the account's connection (app.Broker).
func (m Connections) Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error) {
	c, err := m.of(account)
	if err != nil {
		return nil, err
	}
	return c.Cash(ctx, account)
}

// Events asks the account's connection (app.Broker).
func (m Connections) Events(ctx context.Context, account ledger.AccountID, after string) ([]app.BrokerEvent, string, error) {
	c, err := m.of(account)
	if err != nil {
		return nil, "", err
	}
	return c.Events(ctx, account, after)
}

// of returns the connection of the account.
func (m Connections) of(account ledger.AccountID) (*Connection, error) {
	c, ok := m[account]
	if !ok {
		return nil, ErrOtherAccount
	}
	return c, nil
}
