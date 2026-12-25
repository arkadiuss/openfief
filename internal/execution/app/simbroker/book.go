package simbroker

import (
	"errors"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Why the simulated broker refuses an order.
var (
	ErrUnknownInstrument = errors.New("unknown instrument")
	ErrNotLimit          = errors.New("only limit orders are accepted")
	ErrInvalidOrder      = errors.New("invalid order")
	ErrInsufficientCash  = errors.New("not enough cash")
	ErrInsufficientUnits = errors.New("not enough units held")
)

// Order is an order the broker took, under the reference it came with, which is
// empty for one that didn't come through the gateway.
type Order struct {
	ID         execution.BrokerOrderID
	Ref        execution.ClientRef
	Instrument ledger.Instrument
	Side       execution.Side
	Quantity   kernel.Quantity
	Limit      kernel.Money
	Filled     kernel.Quantity
	State      execution.ReportedState
	Placed     time.Time
}

// Remaining returns the units of the order not filled.
func (o *Order) Remaining() kernel.Quantity { return o.Quantity.Sub(o.Filled) }

// Book is a cash account without margin, in one currency: its cash and units, what
// working orders hold of them included, the flat fee of each order, taken with its
// first fill, and the working orders.
type Book struct {
	Cash    kernel.Money
	Fee     kernel.Money
	Units   map[ledger.Instrument]kernel.Quantity
	Working []Order
}

// Check says why the account can't take a limit order, or nil: one with no limit
// price (a market order), a buy whose units at the limit price and one fee are more
// than the free cash, or a sale of more units than are held and not already
// offered.
func (b *Book) Check(in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money) error {
	switch {
	case limit.Currency().IsZero() || limit.Sign() <= 0:
		return ErrNotLimit
	case !limit.Currency().Equal(b.Cash.Currency()) || qty.Sign() <= 0 || (side != execution.SideBuy && side != execution.SideSell):
		return ErrInvalidOrder
	case side == execution.SideBuy:
		if need := limit.Mul(qty.Decimal()).Amount().Add(b.Fee.Amount()); need.Cmp(b.freeCash()) > 0 {
			return ErrInsufficientCash
		}
		return nil
	case qty.Cmp(b.freeUnits(in)) > 0:
		return ErrInsufficientUnits
	}
	return nil
}

// Trade moves the cash and the units of a trade of qty units of in at price, less
// fee, both in the account's currency.
func (b *Book) Trade(in ledger.Instrument, side execution.Side, qty kernel.Quantity, price, fee kernel.Money) {
	cost := price.Mul(qty.Decimal()).Amount()
	if side == execution.SideBuy {
		cost, qty = cost.Neg(), qty.Neg()
	}
	b.Cash = kernel.NewMoney(b.Cash.Amount().Add(cost).Sub(fee.Amount()), b.Cash.Currency())
	b.Units[in] = b.Units[in].Sub(qty)
}

// freeCash returns the cash that working buys don't hold: each its remaining units
// at its limit price, and the fee until its first fill.
func (b *Book) freeCash() kernel.Decimal {
	free := b.Cash.Amount()
	for i := range b.Working {
		o := &b.Working[i]
		if o.Side != execution.SideBuy {
			continue
		}
		free = free.Sub(o.Limit.Mul(o.Remaining().Decimal()).Amount())
		if o.Filled.IsZero() {
			free = free.Sub(b.Fee.Amount())
		}
	}
	return free
}

// freeUnits returns the units of in that working sales don't offer.
func (b *Book) freeUnits(in ledger.Instrument) kernel.Quantity {
	free := b.Units[in]
	for i := range b.Working {
		if o := &b.Working[i]; o.Side == execution.SideSell && o.Instrument == in {
			free = free.Sub(o.Remaining())
		}
	}
	return free
}
