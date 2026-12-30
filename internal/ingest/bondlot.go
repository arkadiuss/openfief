package ingest

import (
	"fmt"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrInvalidBondLot reports a bond lot that cannot be booked: no purchase
// date, a purchase date after today, a negative margin, or anything
// pl.ValueLot refuses for a lot bought at its price on that date (an
// unknown bond type, a purchase date that doesn't match the series, a
// quantity that is not a positive whole number, a negative rate or fee), a
// purchase neither cash nor exchange, or a deleted lot without a series or
// purchase date.
var ErrInvalidBondLot error = &kernel.RefusalError{
	Text:   "invalid bond lot",
	Public: "The lot's details don't fit together, so nothing was changed. Check the series, the purchase date and the number of bonds.",
}

// BondPurchase is how the bonds of a lot were bought (D-100). The zero
// purchase is a cash purchase.
type BondPurchase int

// The bond purchases.
const (
	// PurchaseCash is a purchase for cash at the nominal, 100 PLN per bond.
	PurchaseCash BondPurchase = iota
	// PurchaseExchange is a purchase by exchange (zamiana) of maturing bonds
	// at the series' exchange price, 99.90 PLN per bond (pl.ExchangePrice).
	PurchaseExchange
)

// String returns "cash" or "exchange", or a placeholder for an invalid
// purchase.
func (p BondPurchase) String() string {
	switch p {
	case PurchaseCash:
		return "cash"
	case PurchaseExchange:
		return "exchange"
	}
	return fmt.Sprintf("BondPurchase(%d)", int(p))
}

// BondLot is a lot of Polish retail treasury bonds the owner entered by hand
// (D-9): its series, how many bonds and when and how they were bought, plus
// the series terms, which valuing the lot needs. The owner may leave the
// first-period rate and margin, the early-redemption fee, or all three to
// the treasury bond connector, which reads the rates from the ministry's
// published data and the fee from its reviewed table (D-97); terms the
// owner enters override those. The bonds were bought for cash at the
// nominal (pl.Nominal) or by exchange at the exchange price
// (pl.ExchangePrice, D-100), so the lot cost Quantity times that price.
type BondLot struct {
	// Terms are the series and the terms the owner entered.
	Terms pl.Terms
	// PublishedRates says the owner left the first-period rate and the
	// margin to the connector: Terms holds neither.
	PublishedRates bool
	// ReviewedFee says the owner left the early-redemption fee to the
	// connector: Terms holds none.
	ReviewedFee bool
	Quantity    kernel.Quantity
	Purchased   kernel.Date
	Purchase    BondPurchase
}

// BondLotKey names one entered lot by its series and purchase date, which
// make it unique in its account (D-98).
type BondLotKey struct {
	Series    pl.Series
	Purchased kernel.Date
}

// BondLotEntries is what the owner hands a treasury bond connector in one
// batch: the lots to add and the lots to delete (D-100), with the account
// the owner entered them on (D-118) and its go-live date, which decides how
// each lot is booked (D-98).
type BondLotEntries struct {
	// Account is the account the lots are entered on; the connector books
	// them there, so one instance serves every bond account.
	Account ledger.AccountID
	// GoLive is the go-live date of an account seeded with opening lots
	// before D-98 was rewritten, and zero for every other account, whose
	// lots are all deposits and buys on their purchase dates.
	GoLive  kernel.Date
	Lots    []BondLot
	Deleted []BondLotKey
	// Booked are, only with Deleted, the account's current transactions
	// the connector instance delivered, keyed as the connector keyed them
	// (BookedBy), so a connector that stores nothing can delete everything
	// it booked for a deleted lot, its coupons and their cash included
	// (D-154).
	Booked []ledger.TransactionHeader
}

// Key returns the lot's key: its series and purchase date.
func (l *BondLot) Key() BondLotKey { return BondLotKey{Series: l.Series(), Purchased: l.Purchased} }

// Pending reports whether a term the owner left to the connector is still
// missing from l, as when the ministry's data doesn't list its series yet
// (D-97): the lot is booked without its series' terms, and a later sync
// fills them in.
func (l *BondLot) Pending() bool { return l.PublishedRates || l.ReviewedFee }

// Series returns the lot's bond series.
func (l *BondLot) Series() pl.Series { return l.Terms.Series }

// Price returns what one bond of the lot cost: the nominal for a cash
// purchase, the exchange price for an exchange (D-100), or false for an
// invalid purchase.
func (l *BondLot) Price() (kernel.Money, bool) {
	switch l.Purchase {
	case PurchaseCash:
		return pl.Nominal(), true
	case PurchaseExchange:
		return pl.ExchangePrice(l.Series().Type), true
	}
	return kernel.Money{}, false
}

// Cost returns what the lot cost: its price per bond times the quantity, in
// PLN; zero for an invalid purchase, which Validate refuses.
func (l *BondLot) Cost() kernel.Money {
	price, _ := l.Price()
	return price.Mul(l.Quantity.Decimal())
}

// Validate reports whether l can be booked as of today: it was bought on a
// date no later than today, for cash or by exchange, its margin is not
// negative, and pl.ValueLot values it on its purchase date at its price,
// with zero for any term the owner left to the connector (the connector
// fills them in before it books the lot). Otherwise it returns an
// error wrapping ErrInvalidBondLot that names the rule broken; the error
// carries the series and dates, never an amount.
func (l *BondLot) Validate(today kernel.Date) error {
	switch {
	case l.Purchased.IsZero():
		return fmt.Errorf("%w: %s has no purchase date", kernel.Refuse(ErrInvalidBondLot,
			"The lot has no purchase date, so it wasn't added. Enter the day you bought the bonds."), l.Series())
	case l.Purchased.After(today):
		return fmt.Errorf("%w: %s bought on %s, after today %s", kernel.Refuse(ErrInvalidBondLot,
			"The purchase date is in the future, so the lot wasn't added. Enter the day you bought the bonds."), l.Series(), l.Purchased, today)
	case l.entered().Margin.Sign() < 0:
		return fmt.Errorf("%w: %s has a negative margin", kernel.Refuse(ErrInvalidBondLot,
			"The margin is below zero, so the lot wasn't added. Enter it as in the series' letter of issue, or leave both rates empty."), l.Series())
	}
	price, ok := l.Price()
	if !ok {
		return fmt.Errorf("%w: %s bought by %s", ErrInvalidBondLot, l.Series(), l.Purchase)
	}
	p := pl.Purchase{Date: l.Purchased, Price: price}
	terms := l.entered()
	if _, err := pl.ValueLot(&terms, nil, l.Quantity, p, pl.Taxable, l.Purchased); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBondLot, err)
	}
	return nil
}

// entered returns the lot's terms with zero rates or a zero fee in place of
// those the owner left to the connector.
func (l *BondLot) entered() pl.Terms {
	t := l.Terms
	if l.PublishedRates {
		t.FirstPeriodRate, t.Margin = kernel.Decimal{}, kernel.Decimal{}
	}
	if l.ReviewedFee {
		t.EarlyRedemptionFee = kernel.NewMoney(kernel.Decimal{}, pl.Nominal().Currency())
	}
	return t
}

// BondTerms are a treasury bond series' terms as a connector delivers them:
// the instrument they belong to and the terms. Recording them makes the
// core value holdings of the instrument as bonds (valuation's
// RecordBondTerms).
type BondTerms struct {
	Instrument ledger.Instrument
	Terms      pl.Terms
	// Source is the connector instance that delivered them, which is
	// stored with them (D-179); the core sets it.
	Source string
}

// Validate reports whether k names a lot: a known bond type and a purchase
// date. Otherwise it returns an error wrapping ErrInvalidBondLot.
func (k BondLotKey) Validate() error {
	if _, err := k.Series.Type.Structure(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBondLot, err)
	}
	if k.Purchased.IsZero() {
		return fmt.Errorf("%w: %s has no purchase date", ErrInvalidBondLot, k.Series)
	}
	return nil
}
