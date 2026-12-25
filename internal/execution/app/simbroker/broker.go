package simbroker

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.Broker = (*Broker)(nil)

var (
	// ErrNoAccount reports an account that wasn't opened at the broker.
	ErrNoAccount = errors.New("no such account at the simulated broker")
	// ErrOtherTerms reports an account opened before with other cash or another fee.
	ErrOtherTerms = errors.New("the account is open with other cash or another fee")
	// ErrBadTerms reports cash or a fee that no account can open with.
	ErrBadTerms = errors.New("the cash and the fee are amounts of zero or more, of a sensible length, in one currency")
	// ErrNoReference reports an order without the reference the gateway gives each.
	ErrNoReference = errors.New("the order has no client reference")
)

// lookback is how many days back an instrument needs a close to be traded.
const lookback = 7

// Closes is where the broker's prices come from: one price for each trading day,
// which never changes once it is there. Today's may come late.
type Closes interface {
	// Closes returns the closes of in on the trading days from first to last, in
	// date order. A day without one is no trading day, and an instrument without
	// any in a week isn't traded. It is called while the account is locked, so it
	// makes no network call.
	Closes(ctx context.Context, in ledger.Instrument, first, last kernel.Date) ([]Close, error)
}

// Store keeps the broker's accounts.
type Store interface {
	// Now returns the time, by one clock for all replicas.
	Now(ctx context.Context) (time.Time, error)
	// Open adds the account under a Stream it chooses, unless it has it, and
	// returns the account as it is then.
	Open(ctx context.Context, s *State) (*State, error)
	// Change has do change the account, and keeps the account, the orders Changed
	// and the News, together or not at all. It keeps nothing if do fails. The
	// changes of an account run one after another, whichever replica asks. It fails
	// with ErrNoAccount for an account that isn't open.
	Change(ctx context.Context, account ledger.AccountID, do func(*State) error) error
	// Orders returns the account's orders under the references, whatever became of
	// them, in the order they were placed.
	Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]Order, error)
	// Events returns the account's events after the first n, in order.
	Events(ctx context.Context, account ledger.AccountID, n int64) ([]app.BrokerEvent, error)
}

// Broker is the simulated broker as a trading connection (app.Broker).
//
// It has no timer. Every call first makes up for the days since the last one, once,
// so what it says is the same however seldom it is asked, by whichever replica, and
// after a restart. A call that can't read the prices changes nothing and fails, but
// for a cancel, which leaves those days to be made up for.
type Broker struct {
	store  Store
	prices Closes
	now    func(ctx context.Context) (time.Time, error)
}

// New returns the broker of the store's accounts, whose fills come from prices and
// happen by the store's clock, so that no replica's own can move an account ahead. A
// day begins at midnight in loc.
func New(store Store, prices Closes, loc *time.Location) *Broker {
	return &Broker{store: store, prices: prices, now: func(ctx context.Context) (time.Time, error) {
		at, err := store.Now(ctx)
		return at.In(loc), err
	}}
}

// NewPlayed is New with a clock of the caller's, whose location says when a day
// begins, to play a time that is past. An account never goes back behind the latest
// time it was asked at.
func NewPlayed(store Store, prices Closes, now func() time.Time) *Broker {
	return &Broker{store: store, prices: prices, now: func(context.Context) (time.Time, error) { return now(), nil }}
}

// Open opens an account with the cash and the flat fee of each order. Opening it
// again with the same ones changes nothing.
//
// Open it well before anything trades on it. Asked about an order whose answer was
// lost, the gateway needs to know that the broker remembers the time from a little
// before the order on (Remembers), and an account that was opened within that time
// says no.
func (b *Broker) Open(ctx context.Context, account ledger.AccountID, cash, fee kernel.Money) error {
	if account == "" || !terms(cash, fee) {
		return ErrBadTerms
	}
	at, err := b.clock(ctx)
	if err != nil {
		return err
	}
	today, err := dayOf(at)
	if err != nil {
		return err
	}
	s, err := b.store.Open(ctx, &State{
		Book:    Book{Cash: cash, Fee: fee, Units: map[ledger.Instrument]kernel.Quantity{}},
		Account: account, Opening: cash, Opened: at.UTC(), Clock: at.UTC(), Through: today,
	})
	if err != nil {
		return fmt.Errorf("opening an account at the simulated broker: %w", err)
	}
	if !s.Opening.Equal(cash) || !s.Fee.Equal(fee) {
		return ErrOtherTerms
	}
	return nil
}

// terms says whether an account can be opened with the cash and the fee.
func terms(cash, fee kernel.Money) bool {
	return !cash.Currency().IsZero() && fee.Currency().Equal(cash.Currency()) && cash.Sign() >= 0 && fee.Sign() >= 0 &&
		fit(maxTraded, cash.Amount(), fee.Amount())
}

// Place places the order, which may fill at once at today's price (app.Broker).
func (b *Broker) Place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	if o.Ref == "" {
		return "", fmt.Errorf("%w: %w", app.ErrBrokerRejected, ErrNoReference)
	}
	return b.place(ctx, o)
}

// Direct places an order as somebody trading at the broker directly does, not
// through the gateway: it has no reference, and nothing but its fills tells of it.
func (b *Broker) Direct(
	ctx context.Context, account ledger.AccountID, in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money,
) (execution.BrokerOrderID, error) {
	return b.place(ctx, &app.PlaceOrder{Account: account, Instrument: in, Side: side, Quantity: qty, Limit: limit})
}

// Cancel cancels every open order under the reference (app.Broker). It does so even
// while the prices can't be read, so that a kill never waits for them: the days since
// the last call are then left to the next one, for the orders that are still open.
func (b *Broker) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	return b.lock(ctx, account, func(s *State, at time.Time, today kernel.Date) error {
		if b.pass(ctx, s, at, today) != nil {
			s.Clock = at.UTC()
		}
		if ref != "" {
			s.Cancel(ref, at)
		}
		return nil
	})
}

// Orders returns the orders under the references (app.Broker).
func (b *Broker) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	if _, err := b.settled(ctx, account); err != nil {
		return nil, err
	}
	orders, err := b.store.Orders(ctx, account, refs)
	if err != nil {
		return nil, fmt.Errorf("reading the simulated broker's orders: %w", err)
	}
	return reported(account, orders), nil
}

// Remembers says whether the account was open at since: the broker forgets no order,
// but one of an account that was removed and opened anew is gone (app.Broker).
func (b *Broker) Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	s, err := b.settled(ctx, account)
	if err != nil {
		return false, err
	}
	return !since.Before(s.Opened), nil
}

// OpenOrders returns the account's open orders (app.Broker).
func (b *Broker) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	s, err := b.settled(ctx, account)
	if err != nil {
		return nil, err
	}
	return reported(account, s.Working), nil
}

// Holdings returns the units the account holds (app.Broker).
func (b *Broker) Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	s, err := b.settled(ctx, account)
	if err != nil {
		return nil, err
	}
	out := map[ledger.Instrument]kernel.Quantity{}
	for in, q := range s.Units {
		if !q.IsZero() {
			out[in] = q
		}
	}
	return out, nil
}

// Cash returns the account's cash (app.Broker).
func (b *Broker) Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error) {
	s, err := b.settled(ctx, account)
	if err != nil {
		return nil, err
	}
	return map[kernel.Currency]kernel.Money{s.Cash.Currency(): s.Cash}, nil
}

// Events returns the events after the cursor (app.Broker). A cursor that isn't one
// of this account's, such as one from before it was removed and opened anew, returns
// them all.
func (b *Broker) Events(ctx context.Context, account ledger.AccountID, after string) ([]app.BrokerEvent, string, error) {
	s, err := b.settled(ctx, account)
	if err != nil {
		return nil, "", err
	}
	from := s.reached(after)
	events, err := b.store.Events(ctx, account, from)
	if err != nil {
		return nil, "", fmt.Errorf("reading the simulated broker's events: %w", err)
	}
	return events, s.Stream + ":" + strconv.FormatInt(from+int64(len(events)), 10), nil
}

// reached returns how many of the account's events the cursor is past.
func (s *State) reached(cursor string) int64 {
	stream, count, _ := strings.Cut(cursor, ":")
	n, err := strconv.ParseInt(count, 10, 64)
	if err != nil || stream != s.Stream || n < 0 || n > s.Events+int64(len(s.News)) {
		return 0
	}
	return n
}

// place places the order, whatever its reference.
func (b *Broker) place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	var (
		id      execution.BrokerOrderID
		refused error
	)
	err := b.change(ctx, o.Account, func(s *State, at time.Time, today kernel.Date) error {
		lately, err := b.closes(ctx, o.Instrument, today.AddDays(-lookback), today)
		if err != nil {
			return err
		}
		id, refused = s.takeAt(o, at, today, lately)
		return nil
	})
	switch {
	case err != nil: // The order wasn't kept, or nobody can say.
		return "", err
	case refused != nil:
		return "", fmt.Errorf("%w: %w", app.ErrBrokerRejected, refused)
	}
	return id, nil
}

// takeAt takes the order on the day today, given its instrument's closes of the last
// days: one without any isn't traded, nor is one priced in another currency.
func (s *State) takeAt(o *app.PlaceOrder, at time.Time, today kernel.Date, lately []Close) (execution.BrokerOrderID, error) {
	if len(lately) == 0 || !lately[0].Price.Currency().Equal(s.Cash.Currency()) {
		return s.refuse(o, at, ErrUnknownInstrument)
	}
	if last := len(lately) - 1; lately[last].Day.Equal(today) {
		return s.Take(o, at, today, lately[last:])
	}
	return s.Take(o, at, today, nil)
}

// settled returns the account once the days up to now have passed.
func (b *Broker) settled(ctx context.Context, account ledger.AccountID) (*State, error) {
	var out *State
	err := b.change(ctx, account, func(s *State, _ time.Time, _ kernel.Date) error {
		out = s.Clone()
		return nil
	})
	return out, err
}

// change passes the days up to now, and has do change the account at that time, on the
// day today.
func (b *Broker) change(ctx context.Context, account ledger.AccountID, do func(s *State, at time.Time, today kernel.Date) error) error {
	return b.lock(ctx, account, func(s *State, at time.Time, today kernel.Date) error {
		if err := b.pass(ctx, s, at, today); err != nil {
			return err
		}
		return do(s, at, today)
	})
}

// lock has do change the account now, or at the account's own latest time if that is
// later, on the day today.
func (b *Broker) lock(ctx context.Context, account ledger.AccountID, do func(s *State, at time.Time, today kernel.Date) error) error {
	now, err := b.clock(ctx)
	if err != nil {
		return err
	}
	err = b.store.Change(ctx, account, func(s *State) error {
		at := now
		if at.Before(s.Clock) {
			at = s.Clock.In(at.Location())
		}
		today, dayErr := dayOf(at)
		if dayErr != nil {
			return dayErr
		}
		return do(s, at, today)
	})
	if err != nil {
		return fmt.Errorf("the simulated broker: %w", err)
	}
	return nil
}

// clock returns the time, as exactly as PostgreSQL keeps one.
func (b *Broker) clock(ctx context.Context) (time.Time, error) {
	at, err := b.now(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("the simulated broker's clock: %w", err)
	}
	return at.Truncate(time.Microsecond), nil
}

// pass brings the account to the time at on the day today, or leaves it as it is when
// the prices since the last time can't be read.
func (b *Broker) pass(ctx context.Context, s *State, at time.Time, today kernel.Date) error {
	closes := map[ledger.Instrument][]Close{}
	for i := range s.Working {
		in := s.Working[i].Instrument
		if _, read := closes[in]; read {
			continue
		}
		var err error
		if closes[in], err = b.closes(ctx, in, s.Through.AddDays(1), today); err != nil {
			return err
		}
		if len(closes[in]) > 0 && !closes[in][0].Price.Currency().Equal(s.Cash.Currency()) {
			return ErrBadClose
		}
	}
	s.Pass(at, today, closes)
	return nil
}

// closes returns the instrument's closes from first to last, none if first is after
// last, and refuses ones that can't be used.
func (b *Broker) closes(ctx context.Context, in ledger.Instrument, first, last kernel.Date) ([]Close, error) {
	if first.After(last) {
		return nil, nil
	}
	out, err := b.prices.Closes(ctx, in, first, last)
	if err != nil {
		return nil, fmt.Errorf("reading the prices: %w", err)
	}
	return out, checkCloses(out, first, last)
}

// reported are the orders as app.Broker returns them.
func reported(account ledger.AccountID, orders []Order) []execution.ReportedOrder {
	out := make([]execution.ReportedOrder, 0, len(orders))
	for i := range orders {
		o := &orders[i]
		out = append(out, execution.ReportedOrder{
			Ref: o.Ref, BrokerID: o.ID, Account: account, Instrument: o.Instrument, Side: o.Side,
			Quantity: o.Quantity, Limit: o.Limit, Filled: o.Filled, State: o.State,
		})
	}
	return out
}

// dayOf returns the day at is on, in its location.
func dayOf(at time.Time) (kernel.Date, error) {
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the simulated broker's clock: %w", err)
	}
	return d, nil
}
