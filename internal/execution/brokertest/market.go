package brokertest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.Broker = (*Market)(nil)

// ErrBadClose reports a price source whose closes are out of order, outside the
// days asked for, not positive or not in the account's currency.
var ErrBadClose = errors.New("the price source gave a close that can't be used")

// closeLookback is how many days back NewMarket looks for a close of each
// instrument.
const closeLookback = 7

// Close is an instrument's one price of a trading day.
type Close struct {
	Day   kernel.Date
	Price kernel.Money
}

// Closes is where a market's prices come from: one price for each trading day,
// which never changes once the day has begun.
type Closes interface {
	// Closes returns the closes of in on the trading days from first to last, in
	// date order. A day without one is no trading day.
	Closes(ctx context.Context, in ledger.Instrument, first, last kernel.Date) ([]Close, error)
}

// FirstReached returns the first of closes, which are in date order, that a limit
// order fills at: at or under the limit for a buy, at or above it for a sale.
func FirstReached(side execution.Side, limit kernel.Money, closes []Close) (Close, bool) {
	for _, c := range closes {
		beyond := c.Price.Amount().Cmp(limit.Amount())
		if (side == execution.SideBuy && beyond <= 0) || (side == execution.SideSell && beyond >= 0) {
			return c, true
		}
	}
	return Close{}, false
}

// Market is the trading connection to a simulated broker that fills orders by
// itself (app.Broker), at the prices of its days: a buy on the first trading day
// whose price is at or under its limit, a sale on the first at or above it, from
// the day it was placed on, whole, at that day's price, with the broker's flat
// fee. A fill is dated at the start of its day, or when the order was placed if
// that was later.
//
// It has no timer. Every call first fills what the days up to the clock's bring,
// a day at a time and the orders of a day as they were placed, so what it says is
// the same however seldom it is asked. It keeps everything in memory. It is safe
// for concurrent use.
type Market struct {
	mu     sync.Mutex
	conn   *Connection
	prices Closes
	now    func() time.Time
	// since is when each working order was placed, and next the first day it wasn't
	// tried on yet.
	since map[execution.BrokerOrderID]time.Time
	next  map[execution.BrokerOrderID]kernel.Date
}

// NewMarket returns the connection to a broker that cfg starts, whose fills come
// from prices and happen by now, the clock, whose location says when a day
// begins. cfg.Start isn't used. Each of its instruments must have a close in the
// last week, in the currency of the account's cash.
func NewMarket(ctx context.Context, cfg *Config, prices Closes, now func() time.Time) (*Market, error) {
	b, err := New(cfg)
	if err != nil {
		return nil, err
	}
	m := &Market{
		conn: Connect(b), prices: prices, now: now,
		since: map[execution.BrokerOrderID]time.Time{}, next: map[execution.BrokerOrderID]kernel.Date{},
	}
	today, err := dayOf(now())
	if err != nil {
		return nil, err
	}
	for _, in := range cfg.Instruments {
		closes, err := m.closes(ctx, in, today.AddDays(-closeLookback), today)
		if err != nil {
			return nil, err
		}
		if len(closes) == 0 {
			return nil, fmt.Errorf("%w: %s", ErrNoPrice, in)
		}
	}
	return m, nil
}

// Place places the order, which may fill at once at today's price (app.Broker).
func (m *Market) Place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.settle(ctx); err != nil {
		return "", err
	}
	at := m.now()
	today, err := dayOf(at)
	if err != nil {
		return "", err
	}
	id, err := m.conn.Place(ctx, o)
	if err != nil {
		return "", err
	}
	m.since[id], m.next[id] = at, today
	// The broker has the order, so a price that can't be read now is the next
	// call's to report.
	_ = m.settle(ctx) //nolint:errcheck // see above
	return id, nil
}

// Cancel cancels every open order under the reference (app.Broker).
func (m *Market) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.settle(ctx); err != nil {
		return err
	}
	return m.conn.Cancel(ctx, account, ref)
}

// Orders returns the orders under the references (app.Broker).
func (m *Market) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	return settled(ctx, m, func() ([]execution.ReportedOrder, error) { return m.conn.Orders(ctx, account, refs) })
}

// Remembers says yes: the market forgets nothing while it runs (app.Broker).
func (m *Market) Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	return m.conn.Remembers(ctx, account, since)
}

// OpenOrders returns the account's open orders (app.Broker).
func (m *Market) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	return settled(ctx, m, func() ([]execution.ReportedOrder, error) { return m.conn.OpenOrders(ctx, account) })
}

// Holdings returns the units the account holds (app.Broker).
func (m *Market) Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	return settled(ctx, m, func() (map[ledger.Instrument]kernel.Quantity, error) { return m.conn.Holdings(ctx, account) })
}

// Cash returns the account's cash (app.Broker).
func (m *Market) Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error) {
	return settled(ctx, m, func() (map[kernel.Currency]kernel.Money, error) { return m.conn.Cash(ctx, account) })
}

// Events returns the events after the cursor (app.Broker).
func (m *Market) Events(ctx context.Context, account ledger.AccountID, after string) ([]app.BrokerEvent, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.settle(ctx); err != nil {
		return nil, "", err
	}
	return m.conn.Events(ctx, account, after)
}

// settled returns what read reads once the market is settled.
func settled[T any](ctx context.Context, m *Market, read func() (T, error)) (T, error) { //nolint:ireturn // T is a plain value
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.settle(ctx); err != nil {
		var none T
		return none, err
	}
	return read()
}

// due is a fill that a day brings an order.
type due struct {
	order OrderStatus
	close Close
}

// settle fills every working order that a day up to today reached, in the order
// of the days. It fills none unless it can read the prices of them all. The
// caller holds the lock.
func (m *Market) settle(ctx context.Context) error {
	today, err := dayOf(m.now())
	if err != nil {
		return err
	}
	var fills []due
	open := m.conn.broker.OpenOrders()
	for i := range open {
		o := &open[i]
		closes, err := m.closes(ctx, o.Instrument, m.next[o.Order.BrokerID], today)
		if err != nil {
			return err
		}
		if c, ok := FirstReached(o.Side, o.Order.Limit, closes); ok {
			fills = append(fills, due{order: *o, close: c})
		} else if tomorrow := today.AddDays(1); m.next[o.Order.BrokerID].Before(tomorrow) {
			m.next[o.Order.BrokerID] = tomorrow
		}
	}
	slices.SortStableFunc(fills, func(a, b due) int { return a.close.Day.Compare(b.close.Day) })
	for i := range fills {
		if err := m.fill(&fills[i]); err != nil {
			return err
		}
	}
	return nil
}

// fill fills the whole order at the day's price.
func (m *Market) fill(f *due) error {
	id := f.order.Order.BrokerID
	b := m.conn.broker
	if err := b.SetPrice(f.order.Instrument, f.close.Price); err != nil {
		return err
	}
	begins := time.Date(f.close.Day.Year(), f.close.Day.Month(), f.close.Day.Day(), 0, 0, 0, 0, m.now().Location())
	if placed := m.since[id]; placed.After(begins) {
		begins = placed
	}
	b.setNext(begins)
	if _, err := m.conn.Fill(id, f.order.Remaining()); err != nil {
		return fmt.Errorf("filling an order at its day's price: %w", err)
	}
	delete(m.since, id)
	delete(m.next, id)
	return nil
}

// closes returns the instrument's closes from first to last, none if first is
// after last, and refuses ones that can't be used.
func (m *Market) closes(ctx context.Context, in ledger.Instrument, first, last kernel.Date) ([]Close, error) {
	if first.After(last) {
		return nil, nil
	}
	closes, err := m.prices.Closes(ctx, in, first, last)
	if err != nil {
		return nil, fmt.Errorf("reading the prices of %s: %w", in, err)
	}
	cash := m.conn.broker.Cash().Currency()
	from := first
	for _, c := range closes {
		if c.Day.Before(from) || c.Day.After(last) || c.Price.Sign() <= 0 || !c.Price.Currency().Equal(cash) {
			return nil, fmt.Errorf("%w: %s on %s", ErrBadClose, in, c.Day)
		}
		from = c.Day.AddDays(1)
	}
	return closes, nil
}

// setNext sets when the broker's next fill is.
func (b *Broker) setNext(at time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next = at
}

// dayOf returns the day at is on, in its location.
func dayOf(at time.Time) (kernel.Date, error) {
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the market's clock: %w", err)
	}
	return d, nil
}
