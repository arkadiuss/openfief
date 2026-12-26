package brokertest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.Broker = (*Connection)(nil)

var (
	// ErrLost is a call whose answer never came.
	ErrLost = errors.New("no answer from the broker")
	// ErrDisconnected is a call while the connection is down.
	ErrDisconnected = errors.New("disconnected from the broker")
	// ErrOtherAccount is a call about an account the broker hasn't.
	ErrOtherAccount = errors.New("no such account at the broker")
)

// Fault is something that goes wrong with one call to place or cancel.
type Fault string

// The faults of a call.
const (
	// LoseReply: the broker does what was asked, and the answer is lost.
	LoseReply Fault = "lose_reply"
	// LoseRequest: the broker never hears of it.
	LoseRequest Fault = "lose_request"
	// DelayRequest: the answer is lost and the broker does what was asked at the
	// next Land.
	DelayRequest Fault = "delay_request"
	// RejectLate: the broker rejects the order, the answer is lost, and the event
	// that says so comes at the next Release.
	RejectLate Fault = "reject_late"
)

// Connection is the trading connection to a simulated broker (app.Broker), with
// faults a test switches on. It repeats the client reference of each order, and
// takes a second order under a reference it has, as a broker may: nothing but the
// gateway keeps an order from being placed twice. Its cursor counts the events it
// has reported. It is safe for concurrent use.
type Connection struct {
	mu     sync.Mutex
	broker *Broker
	ids    map[execution.ClientRef][]execution.BrokerOrderID
	refs   map[execution.BrokerOrderID]execution.ClientRef

	log     []app.BrokerEvent
	held    []app.BrokerEvent
	holding bool
	faults  []Fault
	cancels []Fault
	over    []kernel.Quantity
	late    []*app.PlaceOrder
	down    bool
	frozen  *figures
	// listed are the orders as Orders and OpenOrders show them, while they lag.
	listed map[execution.BrokerOrderID]OrderStatus
	// forgotten are the orders Orders doesn't show any more, and lost the kinds of
	// event that never come.
	forgotten map[execution.BrokerOrderID]bool
	lost      []app.BrokerEventKind
	// cut is when the broker last forgot, and past how many of the events are gone
	// since then.
	cut  time.Time
	past int
	// deaf says that Events fails, and hung is closed when the calls that hang go
	// on.
	deaf     bool
	hung     chan struct{}
	placed   int
	confirms int

	// BeforePlace is called with each order before the broker sees it, and
	// AfterPlace once the broker has it and before the answer, if set.
	BeforePlace, AfterPlace func(*app.PlaceOrder)
	// BeforeOpenOrders is called before the open orders are listed, if set.
	BeforeOpenOrders func()
	// Odd changes each order that Orders returns, if set.
	Odd func(*execution.ReportedOrder)

	// silent says that Remembers fails.
	silent bool
}

// figures are the units and the cash as they were.
type figures struct {
	units map[ledger.Instrument]kernel.Quantity
	cash  kernel.Money
}

// Connect returns a connection to b.
func Connect(b *Broker) *Connection {
	return &Connection{
		broker: b, ids: map[execution.ClientRef][]execution.BrokerOrderID{}, refs: map[execution.BrokerOrderID]execution.ClientRef{},
		forgotten: map[execution.BrokerOrderID]bool{},
	}
}

// FaultNext scripts what goes wrong with the next orders placed, one each.
func (c *Connection) FaultNext(faults ...Fault) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.faults = append(c.faults, faults...)
}

// FaultNextCancel scripts what goes wrong with the next cancels.
func (c *Connection) FaultNextCancel(faults ...Fault) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cancels = append(c.cancels, faults...)
}

// OverReportNext scripts the next cancel's confirmation to say that n more units
// were filled than were.
func (c *Connection) OverReportNext(n kernel.Quantity) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.over = append(c.over, n)
}

// ClearFaults forgets the scripted faults that haven't come yet.
func (c *Connection) ClearFaults() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.faults, c.cancels, c.over = nil, nil, nil
}

// Disconnect makes every call fail until Reconnect. What happens at the broker
// meanwhile is reported after it.
func (c *Connection) Disconnect() { c.setDown(true) }

// Reconnect ends what Disconnect began.
func (c *Connection) Reconnect() { c.setDown(false) }

// Hold keeps the events from now on back until Release.
func (c *Connection) Hold() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.holding = true
}

// Release reports the events held back, the latest first.
func (c *Connection) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	slices.Reverse(c.held)
	c.log = append(c.log, c.held...)
	c.held, c.holding = nil, false
}

// Repeat reports every event so far once more.
func (c *Connection) Repeat() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.log = append(c.log, slices.Clone(c.log)...)
}

// Freeze makes the holdings and the cash stay as they are until Thaw, as a
// broker's figures that lag behind its fills.
func (c *Connection) Freeze() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.frozen = &figures{units: c.broker.Holdings(), cash: c.broker.Cash()}
}

// Thaw ends what Freeze began.
func (c *Connection) Thaw() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.frozen = nil
}

// FreezeOrders makes Orders and OpenOrders show the orders as they are now until
// ThawOrders, as a list that lags behind the events.
func (c *Connection) FreezeOrders() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.listed = map[execution.BrokerOrderID]OrderStatus{}
	for id := range c.refs {
		if s, err := c.broker.Status(id); err == nil {
			c.listed[id] = s
		}
	}
}

// ThawOrders ends what FreezeOrders began.
func (c *Connection) ThawOrders() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.listed = nil
}

// Cut has the broker forget at at, as one does each midnight: Orders doesn't show
// the orders it is done with any more, however lately that was, and Events not what
// it reported before. The events held back still come.
func (c *Connection) Cut(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cut, c.past = at, len(c.log)
	for id := range c.refs {
		if s, err := c.broker.Status(id); err == nil && s.State != OrderWorking {
			c.forgotten[id] = true
		}
	}
}

// Lose makes the events of these kinds from now on never come, and those of all
// others come again.
func (c *Connection) Lose(kinds ...app.BrokerEventKind) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lost = kinds
}

// Deafen makes Events alone fail, or no more.
func (c *Connection) Deafen(deaf bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deaf = deaf
}

// Silence has Remembers fail, or answer again.
func (c *Connection) Silence(silent bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.silent = silent
}

// Hang makes every call wait until its context is done, or until Resume.
func (c *Connection) Hang() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hung == nil {
		c.hung = make(chan struct{})
	}
}

// Resume ends what Hang began.
func (c *Connection) Resume() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hung != nil {
		close(c.hung)
		c.hung = nil
	}
}

// Report reports the event as it is, whatever it says.
func (c *Connection) Report(e *app.BrokerEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.report(*e)
}

// Land has the broker get the orders that DelayRequest delayed.
func (c *Connection) Land() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, o := range c.late {
		// Whether it takes the order is for its events to say.
		_, _ = c.take(o) //nolint:errcheck // see above
	}
	c.late = nil
}

// Direct places an order that somebody makes at the broker directly, not through us: it
// has no reference, and nothing but its fills tells of it (Fill).
func (c *Connection) Direct(in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money) (execution.BrokerOrderID, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	placed, err := c.broker.Place(in, side, qty, limit)
	if err != nil {
		return "", err
	}
	c.refs[placed.BrokerID] = ""
	return placed.BrokerID, nil
}

// Delayed returns how many orders DelayRequest delayed and Land hasn't landed.
func (c *Connection) Delayed() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.late)
}

// Placed returns how many orders the broker took.
func (c *Connection) Placed() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.placed
}

// IDs returns the broker's orders under the reference.
func (c *Connection) IDs(ref execution.ClientRef) []execution.BrokerOrderID {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.ids[ref])
}

// Fill fills qty units of the order id and reports it (Broker.Fill).
func (c *Connection) Fill(id execution.BrokerOrderID, qty kernel.Quantity) (execution.Fill, error) {
	return c.fill(id, qty, false)
}

// FillLate fills qty units of the order id, and holds the report back until
// Release, while others are reported.
func (c *Connection) FillLate(id execution.BrokerOrderID, qty kernel.Quantity) (execution.Fill, error) {
	return c.fill(id, qty, true)
}

// pop returns the first of queue and removes it, or the zero value.
func pop[T any](queue *[]T) T { //nolint:ireturn // T is a plain value
	var first T
	if len(*queue) > 0 {
		first, *queue = (*queue)[0], (*queue)[1:]
	}
	return first
}

// Place places the order (app.Broker).
func (c *Connection) Place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	if c.BeforePlace != nil {
		c.BeforePlace(o)
	}
	id, err := c.place(ctx, o)
	if c.AfterPlace != nil {
		c.AfterPlace(o)
	}
	return id, err
}

// Cancel cancels every open order under the reference (app.Broker).
func (c *Connection) Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return err
	}
	fault := pop(&c.cancels)
	if fault == LoseRequest || fault == DelayRequest {
		return ErrLost
	}
	for _, id := range c.ids[ref] {
		if err := c.cancelOne(id); err != nil {
			return err
		}
	}
	if fault == LoseReply {
		return ErrLost
	}
	return nil
}

// Correct reports another confirmation of the order's cancel, with what was
// really filled.
func (c *Connection) Correct(id execution.BrokerOrderID) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.broker.Status(id)
	if err != nil {
		return err
	}
	e := c.event(app.EventCancelled, &s)
	c.confirms++
	e.Filled, e.Reference = s.Filled, "sim-cancel-"+strconv.Itoa(c.confirms)
	c.report(e)
	return nil
}

// Orders returns the orders under the references (app.Broker).
func (c *Connection) Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return nil, err
	}
	var out []execution.ReportedOrder
	for _, ref := range refs {
		for _, id := range c.ids[ref] {
			s, known, err := c.status(id)
			if err != nil {
				return nil, err
			}
			if known && !c.forgotten[id] {
				o := c.reported(&s)
				if c.Odd != nil {
					c.Odd(&o)
				}
				out = append(out, o)
			}
		}
	}
	return out, nil
}

// Remembers says whether since is no earlier than the last Cut (app.Broker).
func (c *Connection) Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return false, err
	}
	if c.silent {
		return false, ErrLost
	}
	return !since.Before(c.cut), nil
}

// OpenOrders returns the account's open orders (app.Broker).
func (c *Connection) OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error) {
	c.wait(ctx)
	if do := c.BeforeOpenOrders; do != nil {
		do()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return nil, err
	}
	open := c.broker.OpenOrders()
	if c.listed != nil {
		open = slices.DeleteFunc(slices.Collect(maps.Values(c.listed)), func(s OrderStatus) bool { return s.State != OrderWorking })
	}
	out := make([]execution.ReportedOrder, 0, len(open))
	for i := range open {
		out = append(out, c.reported(&open[i]))
	}
	return out, nil
}

// Holdings returns the units the account holds (app.Broker).
func (c *Connection) Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return nil, err
	}
	if c.frozen != nil {
		return maps.Clone(c.frozen.units), nil
	}
	return c.broker.Holdings(), nil
}

// Cash returns the account's cash (app.Broker).
func (c *Connection) Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return nil, err
	}
	cash := c.broker.Cash()
	if c.frozen != nil {
		cash = c.frozen.cash
	}
	return map[kernel.Currency]kernel.Money{cash.Currency(): cash}, nil
}

// Events returns the events after the cursor (app.Broker).
func (c *Connection) Events(ctx context.Context, account ledger.AccountID, after string) ([]app.BrokerEvent, string, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, account); err != nil {
		return nil, "", err
	}
	if c.deaf {
		return nil, "", ErrDisconnected
	}
	from := 0
	if after != "" {
		n, err := strconv.Atoi(after)
		if err != nil || n < 0 || n > len(c.log) {
			return nil, "", fmt.Errorf("%w: a cursor it never gave", ErrInvalidOrder)
		}
		from = n
	}
	return slices.Clone(c.log[max(from, c.past):]), strconv.Itoa(len(c.log)), nil
}

func (c *Connection) setDown(down bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.down = down
}

func (c *Connection) fill(id execution.BrokerOrderID, qty kernel.Quantity, late bool) (execution.Fill, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, err := c.broker.Fill(id, qty)
	if err != nil {
		return execution.Fill{}, err
	}
	s, err := c.broker.Status(id)
	if err != nil {
		return execution.Fill{}, err
	}
	e := c.event(app.EventFill, &s)
	e.Fill = f
	if late && !slices.Contains(c.lost, e.Kind) {
		c.held = append(c.held, e)
	} else {
		c.report(e)
	}
	return f, nil
}

// event returns an event of the order.
func (c *Connection) event(kind app.BrokerEventKind, s *OrderStatus) app.BrokerEvent {
	id := s.Order.BrokerID
	return app.BrokerEvent{
		Kind: kind, Ref: c.refs[id], BrokerID: id, Quantity: s.Order.Quantity, Limit: s.Order.Limit, Instrument: s.Instrument, Side: s.Side,
	}
}

// report logs the event, or holds it back.
func (c *Connection) report(e app.BrokerEvent) { //nolint:gocritic // it is kept by value
	if slices.Contains(c.lost, e.Kind) {
		return
	}
	if c.holding {
		c.held = append(c.held, e)
		return
	}
	c.log = append(c.log, e)
}

// wait waits while the calls hang.
func (c *Connection) wait(ctx context.Context) {
	c.mu.Lock()
	hung := c.hung
	c.mu.Unlock()
	if hung == nil {
		return
	}
	select {
	case <-hung:
	case <-ctx.Done():
	}
}

// status returns the order as Orders shows it, and whether it shows it.
func (c *Connection) status(id execution.BrokerOrderID) (OrderStatus, bool, error) {
	if c.listed != nil {
		s, known := c.listed[id]
		return s, known, nil
	}
	s, err := c.broker.Status(id)
	return s, err == nil, err
}

// up says whether a call can be made about the account.
func (c *Connection) up(ctx context.Context, account ledger.AccountID) error {
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("%w: %w", ErrLost, ctx.Err())
	case c.down:
		return ErrDisconnected
	case account != c.broker.account:
		return ErrOtherAccount
	}
	return nil
}

func (c *Connection) place(ctx context.Context, o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	c.wait(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.up(ctx, o.Account); err != nil {
		return "", err
	}
	switch pop(&c.faults) {
	case LoseRequest:
		return "", ErrLost
	case DelayRequest:
		c.late = append(c.late, o)
		return "", ErrLost
	case RejectLate:
		c.held = append(c.held, app.BrokerEvent{Kind: app.EventRejected, Ref: o.Ref, Quantity: o.Quantity, Limit: o.Limit})
		return "", ErrLost
	case LoseReply:
		_, _ = c.take(o) //nolint:errcheck // nobody hears of it
		return "", ErrLost
	}
	return c.take(o)
}

// take has the broker take or reject the order, and reports which.
func (c *Connection) take(o *app.PlaceOrder) (execution.BrokerOrderID, error) {
	placed, err := c.broker.Place(o.Instrument, o.Side, o.Quantity, o.Limit)
	if err != nil {
		c.report(app.BrokerEvent{Kind: app.EventRejected, Ref: o.Ref, Quantity: o.Quantity, Limit: o.Limit})
		return "", fmt.Errorf("%w: %w", app.ErrBrokerRejected, err)
	}
	c.placed++
	c.refs[placed.BrokerID] = o.Ref
	c.ids[o.Ref] = append(c.ids[o.Ref], placed.BrokerID)
	c.report(app.BrokerEvent{Kind: app.EventAccepted, Ref: o.Ref, BrokerID: placed.BrokerID, Quantity: o.Quantity, Limit: o.Limit})
	return placed.BrokerID, nil
}

// cancelOne cancels the order id if it is open, and reports it.
func (c *Connection) cancelOne(id execution.BrokerOrderID) error {
	ack, err := c.broker.Cancel(id)
	if errors.Is(err, ErrNotOpen) {
		return nil
	}
	if err != nil {
		return err
	}
	s, err := c.broker.Status(id)
	if err != nil {
		return err
	}
	e := c.event(app.EventCancelled, &s)
	c.confirms++
	e.Filled, e.Reference = ack.Filled.Add(pop(&c.over)), "sim-cancel-"+strconv.Itoa(c.confirms)
	c.report(e)
	return nil
}

// reported is the order as app.Broker returns it.
func (c *Connection) reported(s *OrderStatus) execution.ReportedOrder {
	states := map[OrderState]execution.ReportedState{
		OrderWorking: execution.ReportedOpen, OrderFilled: execution.ReportedFilled, OrderCancelled: execution.ReportedCancelled,
	}
	return execution.ReportedOrder{
		Ref: c.refs[s.Order.BrokerID], BrokerID: s.Order.BrokerID, Account: s.Order.Account, Instrument: s.Instrument, Side: s.Side,
		Quantity: s.Order.Quantity, Limit: s.Order.Limit, Filled: s.Filled, Average: s.Average, State: states[s.State],
	}
}
