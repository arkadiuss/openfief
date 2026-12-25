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
// first fill, and the working orders. Neither its cash nor its units ever go below
// zero, whichever of the working orders fill, each whole.
type Book struct {
	Cash    kernel.Money
	Fee     kernel.Money
	Units   map[ledger.Instrument]kernel.Quantity
	Working []Order
}

// Check says why the account can't take a limit order, or nil: one with no limit
// price (a market order), a buy whose units at the limit price and one fee are more
// than the free cash, a sale of more units than are held and not already offered, or
// one whose units at the limit price and the free cash don't cover the fee.
func (b *Book) Check(in ledger.Instrument, side execution.Side, qty kernel.Quantity, limit kernel.Money) error {
	switch {
	case limit.Currency().IsZero() || limit.Sign() <= 0:
		return ErrNotLimit
	case !limit.Currency().Equal(b.Cash.Currency()) || qty.Sign() <= 0 || (side != execution.SideBuy && side != execution.SideSell):
		return ErrInvalidOrder
	case side == execution.SideSell && qty.Cmp(b.freeUnits(in)) > 0:
		return ErrInsufficientUnits
	case b.takes(side, qty, limit).Cmp(b.freeCash()) > 0:
		return ErrInsufficientCash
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

// takes returns the cash that an order may take when it fills whole, its fee
// included: a buy its units at the limit price, and a sale what they don't bring of
// the fee, which is below zero when they bring more.
func (b *Book) takes(side execution.Side, qty kernel.Quantity, limit kernel.Money) kernel.Decimal {
	value := limit.Mul(qty.Decimal()).Amount()
	if side == execution.SideSell {
		value = value.Neg()
	}
	return value.Add(b.Fee.Amount())
}

// freeCash returns the cash that working orders don't hold: each what its remaining
// units may take, without the fee after its first fill.
func (b *Book) freeCash() kernel.Decimal {
	free := b.Cash.Amount()
	for i := range b.Working {
		o := &b.Working[i]
		held := b.takes(o.Side, o.Remaining(), o.Limit)
		if !o.Filled.IsZero() {
			held = held.Sub(b.Fee.Amount())
		}
		if held.Sign() > 0 {
			free = free.Sub(held)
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
