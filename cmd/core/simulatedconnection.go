package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// simulatedTerms are what an account is opened with at the simulated broker.
type simulatedTerms struct {
	account   ledger.AccountID
	cash, fee kernel.Money
}

// simulatedConnection is the trading connection to the simulated broker (D-233, D-300). It
// opens the account when it is first called and the demo's marker is there, since the core of
// a new demo starts before the loader has written one, and again after a call that failed:
// the loader may have dropped the broker's records with the rest. On a database without the
// marker every call fails with simbrokerpg.ErrNotDemo.
type simulatedConnection struct {
	pool   *pgxpool.Pool
	loaded func(ctx context.Context) (demoLoad, bool, error)
	terms  simulatedTerms
	// loc is the time zone whose midnight begins a day.
	loc *time.Location
	// played is the clock of a past that is played; nil goes by the database's.
	played func() time.Time

	mu     sync.Mutex
	broker *simbroker.Broker
}

var _ executionapp.Broker = (*simulatedConnection)(nil)

// Place places the order (executionapp.Broker).
func (c *simulatedConnection) Place(ctx context.Context, o *executionapp.PlaceOrder) (execution.BrokerOrderID, error) {
	return asked(ctx, c, func(b *simbroker.Broker) (execution.BrokerOrderID, error) { return b.Place(ctx, o) })
}

// Cancel cancels the open orders under the reference (executionapp.Broker).
func (c *simulatedConnection) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	_, err := asked(ctx, c, func(b *simbroker.Broker) (struct{}, error) { return struct{}{}, b.Cancel(ctx, account, ref) })
	return err
}

// Orders returns the orders under the references (executionapp.Broker).
func (c *simulatedConnection) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	return asked(ctx, c, func(b *simbroker.Broker) ([]execution.ReportedOrder, error) { return b.Orders(ctx, account, refs) })
}

// Remembers says whether the account was open at since (executionapp.Broker).
func (c *simulatedConnection) Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	return asked(ctx, c, func(b *simbroker.Broker) (bool, error) { return b.Remembers(ctx, account, since) })
}

// OpenOrders returns the account's open orders (executionapp.Broker).
func (c *simulatedConnection) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	return asked(ctx, c, func(b *simbroker.Broker) ([]execution.ReportedOrder, error) { return b.OpenOrders(ctx, account) })
}

// Holdings returns the units the account holds (executionapp.Broker).
func (c *simulatedConnection) Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	return asked(ctx, c, func(b *simbroker.Broker) (map[ledger.Instrument]kernel.Quantity, error) {
		return b.Holdings(ctx, account)
	})
}

// Cash returns the account's cash (executionapp.Broker).
func (c *simulatedConnection) Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error) {
	return asked(ctx, c, func(b *simbroker.Broker) (map[kernel.Currency]kernel.Money, error) { return b.Cash(ctx, account) })
}

// Events returns what happened to the account's orders after the cursor (executionapp.Broker).
func (c *simulatedConnection) Events(ctx context.Context, account ledger.AccountID, after string) ([]executionapp.BrokerEvent, string, error) {
	next := after
	out, err := asked(ctx, c, func(b *simbroker.Broker) ([]executionapp.BrokerEvent, error) {
		events, cursor, askErr := b.Events(ctx, account, after)
		next = cursor
		return events, askErr //nolint:wrapcheck // the broker's own error
	})
	return out, next, err
}

// open returns the broker with the account open.
func (c *simulatedConnection) open(ctx context.Context) (*simbroker.Broker, error) {
	c.mu.Lock()
	b := c.broker
	c.mu.Unlock()
	if b != nil {
		return b, nil
	}
	load, there, err := c.loaded(ctx)
	switch {
	case err != nil:
		return nil, fmt.Errorf("connecting to the simulated broker: %w", err)
	case !there:
		return nil, fmt.Errorf("connecting to the simulated broker: %w", simbrokerpg.ErrNotDemo)
	}
	if err := simbrokerpg.Migrate(ctx, c.pool); err != nil {
		return nil, fmt.Errorf("connecting to the simulated broker: %w", err)
	}
	store, closes := simbrokerpg.New(c.pool, load.seed), demoCloses{seed: load.seed}
	b = simbroker.New(store, closes, c.loc)
	if c.played != nil {
		b = simbroker.NewPlayed(store, closes, func() time.Time { return c.played().In(c.loc) })
	}
	if err := b.Open(ctx, c.terms.account, c.terms.cash, c.terms.fee); err != nil {
		return nil, fmt.Errorf("connecting to the simulated broker: %w", err)
	}
	c.mu.Lock()
	c.broker = b
	c.mu.Unlock()
	return b, nil
}

// asked returns what ask returns of the broker. After a failure other than the refusal of an
// order the next call opens the account again, which changes nothing if it is open.
func asked[T any](ctx context.Context, c *simulatedConnection, ask func(b *simbroker.Broker) (T, error)) (T, error) { //nolint:ireturn // T is a plain value of the broker's
	b, err := c.open(ctx)
	if err != nil {
		var none T
		return none, err
	}
	out, err := ask(b)
	if err != nil && !errors.Is(err, executionapp.ErrBrokerRejected) {
		c.mu.Lock()
		c.broker = nil
		c.mu.Unlock()
	}
	return out, err
}
