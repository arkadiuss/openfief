package brokertest

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ simbroker.Store = (*Memory)(nil)

// Memory keeps the accounts of a simbroker.Broker in memory, for tests without a
// database. It is safe for concurrent use.
type Memory struct {
	mu       sync.Mutex
	now      time.Time
	accounts map[ledger.AccountID]*remembered
}

// remembered is an account with all its orders and events.
type remembered struct {
	state  *simbroker.State
	orders []simbroker.Order
	events []app.BrokerEvent
}

// NewMemory returns a store without accounts.
func NewMemory() *Memory { return &Memory{accounts: map[ledger.AccountID]*remembered{}} }

// Now returns the time SetNow set (simbroker.Store).
func (m *Memory) Now(context.Context) (time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now, nil
}

// SetNow sets the store's time, which stands still.
func (m *Memory) SetNow(at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = at
}

// Open adds the account, unless it is there (simbroker.Store).
func (m *Memory) Open(_ context.Context, s *simbroker.State) (*simbroker.State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[s.Account]
	if !ok {
		a = &remembered{state: s.Clone()}
		a.state.Stream = "memory" + strconv.Itoa(len(m.accounts)+1)
		m.accounts[s.Account] = a
	}
	return a.state.Clone(), nil
}

// Change has do change a copy of the account, and keeps it unless do fails
// (simbroker.Store).
func (m *Memory) Change(_ context.Context, account ledger.AccountID, do func(*simbroker.State) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[account]
	if !ok {
		return simbroker.ErrNoAccount
	}
	s := a.state.Clone()
	if err := do(s); err != nil {
		return err
	}
	for i := range s.Changed {
		o := s.Changed[i]
		if at := slices.IndexFunc(a.orders, func(k simbroker.Order) bool { return k.ID == o.ID }); at >= 0 {
			a.orders[at] = o
		} else {
			a.orders = append(a.orders, o)
		}
	}
	a.events = append(a.events, s.News...)
	s.Events, s.Changed, s.News = int64(len(a.events)), nil, nil
	a.state = s
	return nil
}

// Orders returns the account's orders under the references (simbroker.Store).
func (m *Memory) Orders(_ context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]simbroker.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[account]
	if !ok {
		return nil, simbroker.ErrNoAccount
	}
	var out []simbroker.Order
	for i := range a.orders {
		if ref := a.orders[i].Ref; ref != "" && slices.Contains(refs, ref) {
			out = append(out, a.orders[i])
		}
	}
	return out, nil
}

// Events returns the account's events after the first n (simbroker.Store).
func (m *Memory) Events(_ context.Context, account ledger.AccountID, n int64) ([]app.BrokerEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[account]
	if !ok {
		return nil, simbroker.ErrNoAccount
	}
	return slices.Clone(a.events[min(n, int64(len(a.events))):]), nil
}
