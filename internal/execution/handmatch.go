package execution

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// DaysToMatch is within how many calendar days of the day the owner placed an order by hand
// an imported transaction is dated that can be its fill (D-291).
const DaysToMatch = 5

// tradePlaces is how many places after the decimal point the price of an imported trade has,
// which the import gives as what all the units cost.
const tradePlaces = 12

// ImportedTrade is a purchase or a sale in an account's import, as the fill of an order placed
// by hand: at the price and fee the import reports (D-291).
type ImportedTrade struct {
	// ID names the transaction for good, by its key in the ledger.
	ID         fiefs.FillID
	Instrument ledger.Instrument
	Side       Side
	Quantity   kernel.Quantity
	// Total is what the units cost or brought, before the fee. It is all the import says, and
	// what the fill is booked at.
	Total, Fee kernel.Money
	Date       kernel.Date
}

// TradeID returns the ID of the transaction k as a fill. It says nothing of the key, which may
// name the institution's own account.
func TradeID(k ledger.TransactionKey) fiefs.FillID {
	sum := sha256.Sum256([]byte(k.Source + "\x00" + k.ExternalID))
	return fiefs.FillID("import-" + hex.EncodeToString(sum[:16]))
}

// ImportedTradeOf returns the trade that t is, and false for a transaction that can be no fill:
// one that isn't a purchase or a sale of one instrument for a price. A fee in several currencies
// is returned in one that isn't the price's: the ledger then keeps the fill for the owner, as it
// does any whose fee it can't book.
func ImportedTradeOf(t *ledger.Transaction) (ImportedTrade, bool) {
	side, held := tradedOf(t)
	if held == nil {
		return ImportedTrade{}, false
	}
	units, amount := held.Quantity, held.Amount
	if side == SideSell {
		units, amount = units.Neg(), amount.Neg()
	}
	out := ImportedTrade{
		ID: TradeID(t.Key), Instrument: held.Book.Instrument, Side: side, Quantity: units,
		Total: amount, Fee: feeOf(t, amount.Currency()), Date: t.Date,
	}
	if units.Sign() <= 0 || out.price().Sign() <= 0 {
		return ImportedTrade{}, false
	}
	return out, true
}

// tradedOf returns the side of t and its posting of the instrument it traded, nil for one that
// isn't a purchase or a sale of just one.
func tradedOf(t *ledger.Transaction) (Side, *ledger.Posting) {
	side := map[ledger.TransactionKind]Side{ledger.KindBuy: SideBuy, ledger.KindSell: SideSell}[t.Kind]
	if side == "" {
		return "", nil
	}
	var held *ledger.Posting
	for i := range t.Postings {
		if t.Postings[i].Book.Kind != ledger.BookHolding {
			continue
		}
		if held != nil {
			return "", nil
		}
		held = &t.Postings[i]
	}
	return side, held
}

// feeOf adds up the fees of t, which are in the currency in or, if any isn't, in that one.
func feeOf(t *ledger.Transaction, in kernel.Currency) kernel.Money {
	fee := kernel.NewMoney(kernel.Decimal{}, in)
	for i := range t.Postings {
		p := &t.Postings[i]
		if p.Book.Kind != ledger.BookFee {
			continue
		}
		sum, err := fee.Add(p.Amount)
		if err != nil {
			return p.Amount
		}
		fee = sum
	}
	return fee
}

// Fill returns the trade as a fill, booked at its total. An import knows its day alone.
func (t *ImportedTrade) Fill() Fill {
	return Fill{
		ID: t.ID, Quantity: t.Quantity, Price: t.price(), Fee: t.Fee, Total: t.Total,
		At: time.Date(t.Date.Year(), t.Date.Month(), t.Date.Day(), 0, 0, 0, 0, time.UTC),
	}
}

// Says returns all that the import says of the trade, to tell when it says something else.
func (t *ImportedTrade) Says() string {
	return string(t.Side) + " " + t.Quantity.String() + " " + t.Instrument.ISIN.String() + " for " + t.Total.String() + ", fee " + t.Fee.String() + ", " + t.Date.String()
}

// MayBe says whether t may be o under another name, or a part of it: of the same instrument, on
// the same side, with no more units and dated within DaysToMatch of it, since an institution may
// report a trade anew by the day it settles.
func (t *ImportedTrade) MayBe(o *ImportedTrade) bool {
	return t.Instrument.ISIN == o.Instrument.ISIN && t.Side == o.Side && t.Quantity.Cmp(o.Quantity) <= 0 &&
		!t.Date.Before(o.Date.AddDays(-DaysToMatch)) && !t.Date.After(o.Date.AddDays(DaysToMatch))
}

// price returns what one unit cost, rounded down where that has no end, and nothing for a trade
// of no units.
func (t *ImportedTrade) price() kernel.Money {
	price, err := t.Total.Amount().Quo(t.Quantity.Decimal(), tradePlaces, kernel.RoundDown)
	if err != nil {
		return kernel.Money{}
	}
	return kernel.NewMoney(price, t.Total.Currency())
}
