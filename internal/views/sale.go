package views

import (
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// MaxSaleHoldings is how many holdings one sale of the owner's may have.
const MaxSaleHoldings = 200

// ErrInvalidSale reports a sale that names no fief or no holding, or one in no known way.
var ErrInvalidSale error = &kernel.RefusalError{
	Text:   "the sale names nothing that can be sold",
	Public: "This names nothing that can be sold, so nothing was sold. Open the page again.",
}

// ErrSaleTooLarge reports a sale of more than MaxSaleHoldings holdings.
var ErrSaleTooLarge error = &kernel.RefusalError{
	Text:   "the sale has more holdings than one takes",
	Public: "These are more holdings than one sale takes, so nothing was sold. Sell from each fief's own page.",
}

// SaleOf is what the owner sells everything of (D-245, D-246): the fiefs named, the fief that an order
// is of, or every fief in a kill's scope. Just one of them is set.
type SaleOf struct {
	Fiefs []string
	Order string
	Scope *KillScope
}

// Validate returns nil, or an error wrapping ErrInvalidSale or ErrInvalidKillScope.
func (s *SaleOf) Validate() error {
	named := []bool{len(s.Fiefs) > 0, s.Order != "", s.Scope != nil}
	if len(slices.DeleteFunc(named, func(is bool) bool { return !is })) != 1 {
		return ErrInvalidSale
	}
	if len(s.Fiefs) > MaxSaleHoldings || slices.Contains(s.Fiefs, "") {
		return ErrInvalidSale
	}
	if s.Scope != nil {
		return s.Scope.Validate()
	}
	return nil
}

// SalePreview is what a sale would do now. Trading says whether the core trades: without it nothing
// can be sold.
type SalePreview struct {
	Fiefs        []SaleFief
	BelowPercent kernel.Decimal
	Trading      bool
}

// SaleFief is a fief with what the owner's sale of it would sell. Sellable says that it is suspended or
// revoked: another one's holdings are its agent's to sell. Connected says that its account has a trading
// connection now, and ByHand that it has none and this core serves the orders the owner places by hand.
// Without either nothing of it is sold here.
type SaleFief struct {
	ID, Agent, SleeveName, AccountName, State string

	Currency  kernel.Currency
	Connected bool
	ByHand    bool
	Sellable  bool
	Holdings  []SaleHolding
}

// SaleHolding is a holding of such a fief: Units are what a sale would sell, and OnSale what open sales
// have reserved already. Latest and Lowest are nil for one without a
// price, which stays unsold unless the owner gives it one.
type SaleHolding struct {
	Instrument    ledger.Instrument
	Units, OnSale kernel.Quantity
	// Latest is the price it goes by, from AgeTradingDays trading sessions ago, and Lowest what it
	// would sell at the least.
	Latest, Lowest *kernel.Money
	AgeTradingDays int
	// CloseUnknown says that nobody can tell now when its trading session closes, so that a sale of it
	// would stay open until the owner cancels it.
	CloseUnknown bool
}

// SalePricing is how a holding is priced, by the words the fiefs context keeps them by.
type SalePricing string

// The ways, a closed set.
const (
	SaleAtPercent SalePricing = "percent"
	SaleAtPrice   SalePricing = "price"
	SaleLeft      SalePricing = "left"
)

// SaleOrder is what the owner signs: the percentage and the holdings they were shown (D-266).
type SaleOrder struct {
	BelowPercent kernel.Decimal
	Holdings     []SaleOrderHolding
}

// SaleOrderHolding is a fief's holding as the owner was shown it. Price is the owner's, just for
// SaleAtPrice.
type SaleOrderHolding struct {
	Fief       string
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Pricing    SalePricing
	Price      *kernel.Money
}

// Validate returns nil, or an error wrapping ErrInvalidSale or ErrSaleTooLarge.
func (o *SaleOrder) Validate() error {
	if len(o.Holdings) == 0 {
		return ErrInvalidSale
	}
	if len(o.Holdings) > MaxSaleHoldings {
		return ErrSaleTooLarge
	}
	for i := range o.Holdings {
		if h := &o.Holdings[i]; h.Fief == "" || h.Units.Sign() <= 0 || !h.priced() {
			return ErrInvalidSale
		}
	}
	return nil
}

// priced says whether the holding is priced in a way there is, with a price just where it needs one.
func (h *SaleOrderHolding) priced() bool {
	switch h.Pricing {
	case SaleAtPrice:
		return h.Price != nil && h.Price.Sign() > 0
	case SaleAtPercent, SaleLeft:
		return h.Price == nil
	}
	return false
}

// SaleOutcome is what came of the sale for one fief.
type SaleOutcome string

// The outcomes, a closed set.
const (
	// SaleSold: its sales are ordered, but for the holdings without a price.
	SaleSold SaleOutcome = "sold"
	// SaleChanged: it no longer has just what the owner was shown, or a holding they priced has a latest
	// price now, so nothing of it is sold.
	SaleChanged SaleOutcome = "changed"
	// SaleUnavailable: what a sale needs can't be read now, so nothing of it is sold.
	SaleUnavailable SaleOutcome = "unavailable"
	// SaleRefused: it is no fief whose holdings the owner sells, by now.
	SaleRefused SaleOutcome = "refused"
	// SaleFailed: it isn't known whether anything of it is sold.
	SaleFailed SaleOutcome = "failed"
	// SaleNoConnection: its account has no trading connection now, so nothing of it is sold.
	SaleNoConnection SaleOutcome = "no_connection"
)

// SoldFief is what the sale did for one fief: how many orders it made, and how many holdings have no
// price and stay unsold. OpenEnded are those of the orders that stay open until the owner cancels them,
// since nobody could tell when their trading session closes.
type SoldFief struct {
	ID                          string
	Outcome                     SaleOutcome
	Orders, Unpriced, OpenEnded int
}

// SaleResult is what a signed sale did, fief by fief in the order they were signed.
type SaleResult struct {
	Fiefs        []SoldFief
	BelowPercent kernel.Decimal
}
