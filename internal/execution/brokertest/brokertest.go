// Package brokertest is a deterministic, in-process simulated broker for
// tests of the execution context, the one D-233 asks for next to the paper
// account. It holds one cash balance in one currency, the
// units of made-up instruments, and limit orders that the test fills, in part
// or in full, at prices it scripts; it accepts or rejects each order as a
// cash account without margin would. Every fill carries an execution ID. A
// test can hold a fill's execution report back (FillLate) so that a cancel's
// confirmation, which carries the cumulative filled quantity, overtakes it,
// and deliver it afterwards (Deliver). ManualTrade books a trade no order made,
// as an owner placing one directly at the broker would, for reconciliation
// tests (D-233 6). It opens no connection and reads no clock: every fill is
// dated from the start time it is given. FlatFee is a fee schedule of its flat
// fee, for the fiefs' exit-fee reserves (fiefs.FeeSchedule).
//
// Everything in it is synthetic: its instruments' ISINs carry the XSSIMU
// marker, which no real ISIN has.
package brokertest

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors of the simulated broker. A rejection of an order wraps ErrRejected
// and one of the reasons after it.
var (
	ErrRejected          = errors.New("order rejected")
	ErrUnknownInstrument = errors.New("unknown instrument")
	ErrNotLimit          = errors.New("only limit orders are accepted")
	ErrInvalidOrder      = errors.New("invalid order")
	ErrInsufficientCash  = errors.New("not enough cash")
	ErrInsufficientUnits = errors.New("not enough units held")
	ErrScripted          = errors.New("rejected as the test scripted")
	ErrNoOrder           = errors.New("no such order")
	ErrNotOpen           = errors.New("the order is not open")
	ErrNoPrice           = errors.New("no price for the instrument")
	ErrNotMarketable     = errors.New("the price does not reach the order's limit")
	ErrOverfill          = errors.New("more than the order has left")
)

// fillStep is how far apart the broker dates its fills and manual trades.
const fillStep = time.Minute

// OrderState is where a simulated order is.
type OrderState string

// The states of a simulated order.
const (
	OrderWorking   OrderState = "working"
	OrderFilled    OrderState = "filled"
	OrderCancelled OrderState = "cancelled"
)

// OrderStatus is what the broker reports about one order.
type OrderStatus struct {
	Order      execution.Order
	Instrument ledger.Instrument
	Side       execution.Side
	Filled     kernel.Quantity
	// Average is the price of the units filled, zero when they had more than one: the broker
	// doesn't say then, as one may not.
	Average kernel.Money
	State   OrderState
}

// Remaining returns the units of the order not filled.
func (s *OrderStatus) Remaining() kernel.Quantity { return s.Order.Quantity.Sub(s.Filled) }

// Report is an execution report: one fill of one order.
type Report struct {
	Order execution.BrokerOrderID
	Fill  execution.Fill
}

// CancelAck is the broker's confirmation of a cancel: the order, the
// cumulative quantity it filled before the cancel took hold, which counts
// fills whose reports are still held back, and the quantity cancelled.
type CancelAck struct {
	Order     execution.BrokerOrderID
	Filled    kernel.Quantity
	Cancelled kernel.Quantity
}

// Trade is a trade booked directly at the broker, with no order: what
// ManualTrade made.
type Trade struct {
	Instrument ledger.Instrument
	Side       execution.Side
	Quantity   kernel.Quantity
	Price      kernel.Money
	Fee        kernel.Money
	At         time.Time
}

// Config is how a broker starts: its account, its cash, the flat fee it
// charges per order, on its first fill, and per manual trade, the instruments it trades and the time of its first
// fill.
type Config struct {
	Account     ledger.AccountID
	Cash        kernel.Money
	Fee         kernel.Money
	Instruments []ledger.Instrument
	Start       time.Time
}

// FlatFee is a synthetic fee schedule (fiefs.FeeSchedule), no real broker's:
// Amount for any execution, as the simulated broker charges its flat fee.
type FlatFee struct {
	Amount kernel.Money
}

// Fee returns Amount, whatever the units and the price, which must be in
// Amount's currency.
func (f FlatFee) Fee(_ kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	if !price.Currency().Equal(f.Amount.Currency()) {
		return kernel.Money{}, &kernel.CurrencyMismatchError{Left: f.Amount.Currency(), Right: price.Currency()}
	}
	return f.Amount, nil
}

// Broker is the simulated broker. It is safe for concurrent use.
type Broker struct {
	mu       sync.Mutex
	account  ledger.AccountID
	cash     kernel.Money
	fee      kernel.Money
	known    map[ledger.Instrument]bool
	units    map[ledger.Instrument]kernel.Quantity
	prices   map[ledger.Instrument]kernel.Money
	orders   map[execution.BrokerOrderID]*OrderStatus
	ids      []execution.BrokerOrderID
	rejects  []error
	manual   []Trade
	held     []Report
	next     time.Time
	sequence int
	execs    int
}

// New returns a broker as cfg starts it. The fee must be in the cash's
// currency.
func New(cfg *Config) (*Broker, error) {
	if cfg.Cash.Currency().IsZero() || cfg.Cash.Sign() < 0 || cfg.Fee.Sign() < 0 || !cfg.Fee.Currency().Equal(cfg.Cash.Currency()) {
		return nil, fmt.Errorf("%w: the cash and the fee are amounts of zero or more in one currency", ErrInvalidOrder)
	}
	b := &Broker{
		account: cfg.Account, cash: cfg.Cash, fee: cfg.Fee, next: cfg.Start,
		known:  map[ledger.Instrument]bool{},
		units:  map[ledger.Instrument]kernel.Quantity{},
		prices: map[ledger.Instrument]kernel.Money{},
		orders: map[execution.BrokerOrderID]*OrderStatus{},
	}
	for _, in := range cfg.Instruments {
		b.known[in] = true
	}
	return b, nil
}

// Instruments returns n made-up instruments, SIM1 to SIMn, with valid ISINs
// that carry the XSSIMU marker.
func Instruments(n int) ([]ledger.Instrument, error) {
	out := make([]ledger.Instrument, 0, n)
	for k := 1; k <= n; k++ {
		isin, err := syntheticISIN(k)
		if err != nil {
			return nil, err
		}
		out = append(out, ledger.Instrument{ISIN: isin, Symbol: "SIM" + strconv.Itoa(k)})
	}
	return out, nil
}

// syntheticISIN returns XSSIMU, five digits of k and the check digit that
// makes them a valid ISIN.
func syntheticISIN(k int) (ledger.ISIN, error) {
	body := fmt.Sprintf("XSSIMU%05d", k)
	for d := range 10 {
		if isin, err := ledger.ParseISIN(body + strconv.Itoa(d)); err == nil {
			return isin, nil
		}
	}
	return ledger.ISIN{}, fmt.Errorf("%w: no check digit for %s", ErrUnknownInstrument, body)
}

// SetPrice scripts the instrument's current price, at which the next fills
// of its orders happen.
func (b *Broker) SetPrice(in ledger.Instrument, price kernel.Money) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.known[in] {
		return ErrUnknownInstrument
	}
	if price.Sign() <= 0 || !price.Currency().Equal(b.cash.Currency()) {
		return fmt.Errorf("%w: a price is positive and in the account's currency", ErrInvalidOrder)
	}
	b.prices[in] = price
	return nil
}

// RejectNext scripts the broker to reject the next order placed, whatever
// it is.
func (b *Broker) RejectNext() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rejects = append(b.rejects, ErrScripted)
}

// Place accepts or rejects a limit order. It rejects an order for an
// instrument it does not trade, one with no limit price (a market order), a
// buy whose units at the limit price and one fee are more than the free cash,
// a sale of more units than are held and not already offered, and an order
// RejectNext scripted. An accepted order is working: its cash or units are
// held until it is filled or cancelled.
func (b *Broker) Place(in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money) (execution.Order, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.check(in, side, qty, limit); err != nil {
		return execution.Order{}, fmt.Errorf("%w: %w", ErrRejected, err)
	}
	if len(b.rejects) > 0 {
		err := b.rejects[0]
		b.rejects = b.rejects[1:]
		return execution.Order{}, fmt.Errorf("%w: %w", ErrRejected, err)
	}
	b.sequence++
	id := execution.BrokerOrderID("sim-" + strconv.Itoa(b.sequence))
	o := execution.Order{BrokerID: id, Account: b.account, Quantity: qty, Limit: limit}
	b.orders[id] = &OrderStatus{Order: o, Instrument: in, Side: side, State: OrderWorking}
	b.ids = append(b.ids, id)
	return o, nil
}

// Fill fills qty units of a working order at the instrument's current price,
// which must reach the order's limit (at or below it for a buy, at or above
// it for a sale), charges the broker's fee on the order's first fill only,
// and returns the execution report's fill, with its execution ID. It is the
// final fill when it fills the rest of the order.
func (b *Broker) Fill(id execution.BrokerOrderID, qty kernel.Quantity) (execution.Fill, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.execute(id, qty)
}

// FillLate fills qty units of a working order as Fill does, but holds its
// execution report back until Deliver, so that a cancel's confirmation can
// overtake it.
func (b *Broker) FillLate(id execution.BrokerOrderID, qty kernel.Quantity) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	f, err := b.execute(id, qty)
	if err != nil {
		return err
	}
	b.held = append(b.held, Report{Order: id, Fill: f})
	return nil
}

// Deliver returns the execution reports FillLate held back, oldest first,
// and holds none after that.
func (b *Broker) Deliver() []Report {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.held
	b.held = nil
	return out
}

// FillRest fills what is left of a working order, as Fill does.
func (b *Broker) FillRest(id execution.BrokerOrderID) (execution.Fill, error) {
	s, err := b.Status(id)
	if err != nil {
		return execution.Fill{}, err
	}
	return b.Fill(id, s.Remaining())
}

// Cancel cancels the rest of a working order, releases what it held and
// returns its confirmation: the cumulative quantity filled, reports held back
// included, and the quantity cancelled.
func (b *Broker) Cancel(id execution.BrokerOrderID) (CancelAck, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	o, ok := b.orders[id]
	if !ok {
		return CancelAck{}, ErrNoOrder
	}
	if o.State != OrderWorking {
		return CancelAck{}, ErrNotOpen
	}
	o.State = OrderCancelled
	return CancelAck{Order: id, Filled: o.Filled, Cancelled: o.Remaining()}, nil
}

// ManualTrade books a trade no order made, as the owner trading directly at
// the broker would: the cash and the units change at once and nothing is
// checked but the instrument, so a test can make the broker disagree with
// the ledger (D-233 6).
func (b *Broker) ManualTrade(in ledger.Instrument, side execution.Side, qty kernel.Quantity, price kernel.Money) (Trade, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.known[in] {
		return Trade{}, ErrUnknownInstrument
	}
	if qty.Sign() <= 0 || price.Sign() <= 0 || !price.Currency().Equal(b.cash.Currency()) || (side != execution.SideBuy && side != execution.SideSell) {
		return Trade{}, ErrInvalidOrder
	}
	b.book(in, side, qty, price, b.fee)
	t := Trade{Instrument: in, Side: side, Quantity: qty, Price: price, Fee: b.fee, At: b.tick()}
	b.manual = append(b.manual, t)
	return t, nil
}

// MoveCash has cash come to the account, or leave it for an amount below none, without a
// trade, as a deposit and a withdrawal do. Nothing reports it.
func (b *Broker) MoveCash(amount kernel.Money) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !amount.Currency().Equal(b.cash.Currency()) {
		return ErrInvalidOrder
	}
	b.cash = plus(b.cash, amount)
	return nil
}

// Cash returns the account's cash, what working buys hold included.
func (b *Broker) Cash() kernel.Money {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cash
}

// Units returns the units of in the account holds, what working sales offer
// included.
func (b *Broker) Units(in ledger.Instrument) kernel.Quantity {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.units[in]
}

// Holdings returns the units of every instrument the account holds any of.
func (b *Broker) Holdings() map[ledger.Instrument]kernel.Quantity {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := maps.Clone(b.units)
	maps.DeleteFunc(out, func(_ ledger.Instrument, q kernel.Quantity) bool { return q.IsZero() })
	return out
}

// Status returns what the broker reports about order id.
func (b *Broker) Status(id execution.BrokerOrderID) (OrderStatus, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	o, ok := b.orders[id]
	if !ok {
		return OrderStatus{}, ErrNoOrder
	}
	return *o, nil
}

// OpenOrders returns the working orders, in the order they were placed.
func (b *Broker) OpenOrders() []OrderStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []OrderStatus
	for _, id := range b.ids {
		if o := b.orders[id]; o.State == OrderWorking {
			out = append(out, *o)
		}
	}
	return out
}

// ManualTrades returns the trades ManualTrade booked, oldest first.
func (b *Broker) ManualTrades() []Trade {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.manual)
}

// execute fills qty units of order id and returns the fill, with its
// execution ID. The caller holds the lock.
func (b *Broker) execute(id execution.BrokerOrderID, qty kernel.Quantity) (execution.Fill, error) {
	o, price, err := b.fillable(id, qty)
	if err != nil {
		return execution.Fill{}, err
	}
	fee := kernel.NewMoney(kernel.Decimal{}, b.cash.Currency())
	if o.Filled.IsZero() {
		fee = b.fee
	}
	b.book(o.Instrument, o.Side, qty, price, fee)
	switch {
	case o.Filled.IsZero():
		o.Average = price
	case !o.Average.Equal(price):
		o.Average = kernel.NewMoney(kernel.Decimal{}, price.Currency())
	}
	o.Filled = o.Filled.Add(qty)
	if o.Remaining().IsZero() {
		o.State = OrderFilled
	}
	b.execs++
	exec := fiefs.FillID(string(id) + "-exec-" + strconv.Itoa(b.execs))
	return execution.Fill{ID: exec, Quantity: qty, Price: price, Fee: fee, At: b.tick()}, nil
}

// fillable returns order id and the price it fills qty units at, or why it
// cannot. The caller holds the lock.
func (b *Broker) fillable(id execution.BrokerOrderID, qty kernel.Quantity) (*OrderStatus, kernel.Money, error) {
	o, ok := b.orders[id]
	switch {
	case !ok:
		return nil, kernel.Money{}, ErrNoOrder
	case o.State != OrderWorking:
		return nil, kernel.Money{}, ErrNotOpen
	case qty.Sign() <= 0 || qty.Cmp(o.Remaining()) > 0:
		return nil, kernel.Money{}, ErrOverfill
	}
	price, ok := b.prices[o.Instrument]
	if !ok {
		return nil, kernel.Money{}, ErrNoPrice
	}
	beyond := price.Amount().Cmp(o.Order.Limit.Amount())
	if (o.Side == execution.SideBuy && beyond > 0) || (o.Side == execution.SideSell && beyond < 0) {
		return nil, kernel.Money{}, ErrNotMarketable
	}
	return o, price, nil
}

// check says why an order is rejected, or nil. The caller holds the lock.
func (b *Broker) check(in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money) error {
	switch {
	case !b.known[in]:
		return ErrUnknownInstrument
	case limit.Currency().IsZero() || limit.Sign() <= 0:
		return ErrNotLimit
	case !limit.Currency().Equal(b.cash.Currency()) || qty.Sign() <= 0 || (side != execution.SideBuy && side != execution.SideSell):
		return ErrInvalidOrder
	case side == execution.SideBuy:
		return b.checkCash(qty, limit)
	case qty.Cmp(b.freeUnits(in)) > 0:
		return ErrInsufficientUnits
	}
	return nil
}

// checkCash says whether the free cash covers a buy of qty units at limit
// with its fee. The caller holds the lock.
func (b *Broker) checkCash(qty kernel.Quantity, limit kernel.Money) error {
	need := plus(limit.Mul(qty.Decimal()), b.fee)
	if need.Amount().Cmp(b.freeCash().Amount()) > 0 {
		return ErrInsufficientCash
	}
	return nil
}

// freeCash returns the cash that working buys do not hold: each its
// remaining units at its limit price, and the fee until its first fill. The caller holds the lock.
func (b *Broker) freeCash() kernel.Money {
	free := b.cash
	for _, o := range b.orders {
		if o.State == OrderWorking && o.Side == execution.SideBuy {
			free = minus(free, o.Order.Limit.Mul(o.Remaining().Decimal()))
			if o.Filled.IsZero() {
				free = minus(free, b.fee)
			}
		}
	}
	return free
}

// freeUnits returns the units of in that working sales do not offer. The
// caller holds the lock.
func (b *Broker) freeUnits(in ledger.Instrument) kernel.Quantity {
	free := b.units[in]
	for _, o := range b.orders {
		if o.State == OrderWorking && o.Side == execution.SideSell && o.Instrument == in {
			free = free.Sub(o.Remaining())
		}
	}
	return free
}

// book moves the cash and units of a trade of qty units of in at price, less
// fee. The caller holds the lock.
func (b *Broker) book(in ledger.Instrument, side execution.Side, qty kernel.Quantity, price, fee kernel.Money) {
	cost := price.Mul(qty.Decimal())
	if side == execution.SideBuy {
		b.cash = minus(b.cash, cost, fee)
		b.units[in] = b.units[in].Add(qty)
		return
	}
	b.cash = minus(plus(b.cash, cost), fee)
	b.units[in] = b.units[in].Sub(qty)
}

// tick returns the time of the next fill or manual trade. The caller holds
// the lock.
func (b *Broker) tick() time.Time {
	at := b.next
	b.next = b.next.Add(fillStep)
	return at
}

// plus adds amounts of the account's one currency.
func plus(a kernel.Money, rest ...kernel.Money) kernel.Money {
	total := a.Amount()
	for _, m := range rest {
		total = total.Add(m.Amount())
	}
	return kernel.NewMoney(total, a.Currency())
}

// minus subtracts amounts of the account's one currency from a.
func minus(a kernel.Money, rest ...kernel.Money) kernel.Money {
	total := a.Amount()
	for _, m := range rest {
		total = total.Sub(m.Amount())
	}
	return kernel.NewMoney(total, a.Currency())
}
