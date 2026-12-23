package fiefs

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrNoQuote reports a sale with no quote from the current trading day to
// price it from, and no price the owner confirmed.
var ErrNoQuote = errors.New("no quote from the current trading day")

// Quote is an instrument's latest quote from the owner's own market-data
// connector, delayed where that is what the connector serves (D-243).
type Quote struct {
	// Price is the price of one unit, positive.
	Price kernel.Money
	// CurrentTradingDay says the quote is from the instrument's current
	// trading day. The caller knows the calendar; this package reads no clock.
	CurrentTradingDay bool
	// Tick is the institution's smallest price step for the instrument at
	// this price, in the quote's currency. Zero when it isn't known: a price
	// worked out from the quote is then exact, on no tick, and the
	// institution may refuse the order.
	Tick kernel.Decimal
}

// Usable says whether the quote can price an order: from the current trading
// day, with a positive price in a currency. There is no fallback to an earlier
// close, which is only proposed (P-71).
func (q *Quote) Usable() bool {
	return q.CurrentTradingDay && q.Price.Sign() > 0 && !q.Price.Currency().IsZero()
}

// defaultSalePercent is DefaultSalePercent's percentage.
const defaultSalePercent = 3

// DefaultSalePercent is how far below the latest quote, in percent, the
// sell-all's dialog prices its orders unless the owner changes it: 3 (D-266).
func DefaultSalePercent() kernel.Decimal { return kernel.NewDecimal(defaultSalePercent, 0) }

// checkSalePercent fails unless below is a percentage a sell-all takes: above
// 0, since it is always below the quote, and under 100, which would sell for
// nothing.
func checkSalePercent(below kernel.Decimal) error {
	if below.Sign() <= 0 || below.Cmp(hundred()) >= 0 {
		return fmt.Errorf("%w: a sale is priced above 0 and under 100 percent below the quote", ErrInvalidAmount)
	}
	return nil
}

// SalePrice returns the limit price of a sale below percent below the quote q:
// q's price * (100 - below) / 100. That is exact in decimal. With a tick it is
// then rounded once, up to a whole number of ticks, so the order never asks for
// less than the percentage says; from a quote that is itself on a tick, it is
// never above the quote. It fails with ErrNoQuote for a quote that isn't
// Usable, and with ErrInvalidAmount for a percentage that isn't above 0 and
// under 100 or a negative tick.
func SalePrice(q *Quote, below kernel.Decimal) (kernel.Money, error) {
	if !q.Usable() {
		return kernel.Money{}, ErrNoQuote
	}
	if err := checkSalePercent(below); err != nil {
		return kernel.Money{}, err
	}
	const hundredth = -2
	price := q.Price.Amount().Mul(hundred().Sub(below)).Mul(kernel.NewDecimal(1, hundredth))
	switch q.Tick.Sign() {
	case -1:
		return kernel.Money{}, fmt.Errorf("%w: a negative tick", ErrInvalidAmount)
	case 1:
		ticks, err := quoUp(price, q.Tick, 0)
		if err != nil {
			return kernel.Money{}, fmt.Errorf("rounding to a tick: %w", err)
		}
		price = ticks.Mul(q.Tick)
	}
	return kernel.NewMoney(price, q.Price.Currency()), nil
}

// limitFor returns the limit price of the sale of in, by a fief whose lease is
// in currency c: SalePrice of its quote, or, with no quote that prices it, the
// price the owner confirmed for it, as it is. A quote prices it if it is from
// the current trading day, positive, in c and with no negative tick. It fails
// with ErrNoQuote with neither, and with ErrInvalidAmount with both, since the
// owner confirmed a price they were shown for want of a quote.
func (r *SellAllRequest) limitFor(in ledger.Instrument, c kernel.Currency) (kernel.Money, error) {
	quote := r.Quotes[in]
	prices := quote.Usable() && quote.Price.Currency().Equal(c) && quote.Tick.Sign() >= 0
	confirmed, ok := r.Confirmed[in]
	switch {
	case ok && prices:
		return kernel.Money{}, fmt.Errorf("%w: a confirmed price for an instrument with a quote", ErrInvalidAmount)
	case ok:
		return confirmed, nil
	case !prices:
		return kernel.Money{}, ErrNoQuote
	}
	return SalePrice(&quote, r.BelowPercent)
}
