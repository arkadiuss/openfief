package fiefs

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrSaleChanged reports a sell-all of a fief that no longer holds what the owner was shown when they
// signed it, or of a holding they priced for want of a quote that has one now. Nothing of the fief is
// sold: the owner looks again.
var ErrSaleChanged = errors.New("the fief isn't as the owner was shown it")

// SalePricing is how a holding of a sell-all is priced, as the owner was shown it.
type SalePricing string

// The ways, a closed set.
const (
	// SaleAtPercent: the percentage below its latest quote, read anew once the sale is signed (D-266).
	SaleAtPercent SalePricing = "percent"
	// SaleAtPrice: the price the owner gave for want of a quote, as it is.
	SaleAtPrice SalePricing = "price"
	// SaleLeft: it has neither, so it stays unsold (D-271).
	SaleLeft SalePricing = "left"
)

// ShownHolding is a holding of a fief as the owner is shown it before they sign its sale: the units no
// other sale has reserved.
type ShownHolding struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Pricing    SalePricing
	// Price is the owner's, just for SaleAtPrice.
	Price kernel.Money
}

// Check fails with ErrInvalidAmount for a holding with no units, a pricing outside the set, or a price
// that doesn't go with it.
func (h *ShownHolding) Check() error {
	switch h.Pricing {
	case SaleAtPercent, SaleLeft:
		if !h.Price.IsZero() || !h.Price.Currency().IsZero() {
			return fmt.Errorf("%w: a price for a holding that takes none", ErrInvalidAmount)
		}
	case SaleAtPrice:
		if h.Price.Sign() <= 0 || h.Price.Currency().IsZero() {
			return fmt.Errorf("%w: a holding's price isn't above 0", ErrInvalidAmount)
		}
	default:
		return fmt.Errorf("%w: a holding priced in no known way", ErrInvalidAmount)
	}
	if h.Units.Sign() <= 0 {
		return fmt.Errorf("%w: a sale of no units", ErrInvalidAmount)
	}
	return nil
}

// SaleHolding is what a sell-all would do with a holding now.
type SaleHolding struct {
	Instrument ledger.Instrument
	// Units are those no other sale has reserved, and OnSale the others, which it wouldn't sell again.
	Units, OnSale kernel.Quantity
	// Quote is the latest price that prices it, and Limit the lowest it would sell at. Both are zero
	// for one without a price, which stays unsold unless the owner gives it one.
	Quote Quote
	Limit kernel.Money
}

// Priced says whether a quote prices the holding.
func (h *SaleHolding) Priced() bool { return h.Quote.WellFormed() }

// PreviewSale returns what a sell-all of the fief would do with each holding now, by ISIN, at below
// percent under the quotes. A holding whose units are all reserved for another sale has none to sell,
// and no price. It reserves nothing, and is refused as SellAll is.
func (f *Fief) PreviewSale(quotes map[ledger.Instrument]Quote, below kernel.Decimal) ([]SaleHolding, error) {
	if err := f.CanSellAll(); err != nil {
		return nil, err
	}
	if err := CheckSalePercent(below); err != nil {
		return nil, err
	}
	var out []SaleHolding
	for _, in := range f.Budget.instruments() {
		h := SaleHolding{Instrument: in, Units: f.Budget.FreeUnits(in)}
		h.OnSale = fewer(f.Budget.Units(in), h.Units)
		if h.Units.Sign() <= 0 {
			out = append(out, h)
			continue
		}
		if quote := quotes[in]; quote.prices(f.Budget.Lease().Currency()) {
			limit, err := SalePrice(&quote, below)
			if err != nil {
				return nil, err
			}
			h.Quote, h.Limit = quote, limit
		}
		out = append(out, h)
	}
	return out, nil
}

// PriceShown returns r pricing the fief's holdings as the owner was shown them: each at the percentage
// or their own price, and none that was left. It fails with ErrSaleChanged unless the fief has exactly
// the holdings that were shown free to sell, in the same units, and with it too when one the owner
// priced has a quote by now.
func (f *Fief) PriceShown(r *SellAllRequest, shown []ShownHolding) (SellAllRequest, error) {
	out := *r
	out.Quotes, out.Confirmed = map[ledger.Instrument]Quote{}, map[ledger.Instrument]kernel.Money{}
	seen := map[ledger.Instrument]bool{}
	for i := range shown {
		h := &shown[i]
		if err := h.Check(); err != nil {
			return SellAllRequest{}, err
		}
		if seen[h.Instrument] || !f.Budget.FreeUnits(h.Instrument).Equal(h.Units) {
			return SellAllRequest{}, fmt.Errorf("%w: the units of a holding", ErrSaleChanged)
		}
		seen[h.Instrument] = true
		if err := f.priceAs(&out, r.Quotes, h); err != nil {
			return SellAllRequest{}, err
		}
	}
	for _, in := range f.Budget.instruments() {
		if !seen[in] && f.Budget.FreeUnits(in).Sign() > 0 {
			return SellAllRequest{}, fmt.Errorf("%w: a holding that wasn't shown", ErrSaleChanged)
		}
	}
	return out, nil
}

// priceAs prices h in out as the owner was shown it, given the latest quotes.
func (f *Fief) priceAs(out *SellAllRequest, quotes map[ledger.Instrument]Quote, h *ShownHolding) error {
	quote, quoted := quotes[h.Instrument]
	switch h.Pricing {
	case SaleAtPercent:
		if quoted {
			out.Quotes[h.Instrument] = quote
		}
	case SaleAtPrice:
		if quote.prices(f.Budget.Lease().Currency()) {
			return fmt.Errorf("%w: a holding the owner priced has a quote now", ErrSaleChanged)
		}
		out.Confirmed[h.Instrument] = h.Price
	case SaleLeft:
	}
	return nil
}
