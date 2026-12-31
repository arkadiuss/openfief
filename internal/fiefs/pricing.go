package fiefs

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrNoQuote reports a sale with no quote to price it from, or only one that is
// too old (Quote.TooOld), and no price the owner confirmed.
var ErrNoQuote = errors.New("no quote to price from")

// QuoteBasis is what an instrument's latest price is, against its trading hours.
type QuoteBasis string

// The bases of a quote, a closed set.
const (
	// QuoteSession: a price from the trading session now open.
	QuoteSession QuoteBasis = "session"
	// QuoteLastClose: the last close, outside a session or before its first trade,
	// which is the ordinary case every morning.
	QuoteLastClose QuoteBasis = "last_close"
	// QuoteLastCloseInSession: the last close, during a session the connector
	// serves no price from. It prices an order then too, and the decision says so
	// (D-278).
	QuoteLastCloseInSession QuoteBasis = "last_close_in_session"
)

// QuoteBases returns every basis of a quote.
func QuoteBases() []QuoteBasis {
	return []QuoteBasis{QuoteSession, QuoteLastClose, QuoteLastCloseInSession}
}

// maxQuoteAge is the oldest a quote may be, in trading days: a price more than
// five trading days old is no quote (D-278).
const maxQuoteAge = 5

// Quote is an instrument's latest quote: the latest price the owner's own
// market-data connector has, delayed where that is what the connector serves
// (D-243, D-278). The caller knows the trading calendar and the hours, so it says
// what the price is and how old; this package reads no clock.
type Quote struct {
	// Price is the price of one unit, positive.
	Price kernel.Money
	// Basis is what the price is. A quote without one prices nothing.
	Basis QuoteBasis
	// AgeTradingDays is how old the price is: the number of the instrument's
	// trading sessions that opened after the one the price is from. It is 0 for a
	// price from the session now open and for the close of the latest session, and
	// at least 1 for a last close used during a later session.
	AgeTradingDays int
	// Tick is the institution's smallest price step for the instrument at
	// this price, in the quote's currency. Zero when it isn't known: a price
	// worked out from the quote is then exact, on no tick, and the
	// institution may refuse the order.
	Tick kernel.Decimal
}

// Usable says whether the quote can price an order: well formed and not too old.
func (q *Quote) Usable() bool { return q.WellFormed() && !q.TooOld() }

// WellFormed says whether the quote is one at all, however old: a positive price
// in a currency, with a basis its age fits. The zero Quote isn't.
func (q *Quote) WellFormed() bool {
	if q.Price.Sign() <= 0 || q.Price.Currency().IsZero() {
		return false
	}
	switch q.Basis {
	case QuoteSession:
		return q.AgeTradingDays == 0
	case QuoteLastClose:
		return q.AgeTradingDays >= 0
	case QuoteLastCloseInSession:
		return q.AgeTradingDays > 0
	}
	return false
}

// TooOld says whether the price is more than five trading days old, and so no
// quote (D-278).
func (q *Quote) TooOld() bool { return q.AgeTradingDays > maxQuoteAge }

// defaultSalePercent is DefaultSalePercent's percentage.
const defaultSalePercent = 3

// DefaultSalePercent is how far below the latest quote, in percent, the
// sell-all's dialog prices its orders unless the owner changes it: 3 (D-266).
func DefaultSalePercent() kernel.Decimal { return kernel.NewDecimal(defaultSalePercent, 0) }

// CheckSalePercent fails unless below is a percentage a sell-all takes: above
// 0, since it is always below the quote, and under 100, which would sell for
// nothing.
func CheckSalePercent(below kernel.Decimal) error {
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
	if err := CheckSalePercent(below); err != nil {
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

// prices says whether the quote prices a sale by a fief whose lease is in currency c.
func (q *Quote) prices(c kernel.Currency) bool {
	return q.Usable() && q.Price.Currency().Equal(c) && q.Tick.Sign() >= 0
}

// limitFor returns the limit price of the sale of in, by a fief whose lease is
// in currency c: SalePrice of its quote, or, with no quote that prices it, the
// price the owner confirmed for it, as it is. A quote prices it if it is
// Usable, in c and with no negative tick. It fails
// with ErrNoQuote with neither, and with ErrInvalidAmount with both, since the
// owner confirmed a price they were shown for want of a quote.
func (r *SellAllRequest) limitFor(in ledger.Instrument, c kernel.Currency) (kernel.Money, error) {
	quote := r.Quotes[in]
	prices := quote.prices(c)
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
