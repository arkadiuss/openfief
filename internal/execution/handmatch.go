package execution

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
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
	Price, Fee kernel.Money
	Date       kernel.Date
}

// TradeID returns the ID of the transaction k as a fill. It says nothing of the key, which may
// name the institution's own account.
func TradeID(k ledger.TransactionKey) fiefs.FillID {
	sum := sha256.Sum256([]byte(k.Source + "\x00" + k.ExternalID))
	return fiefs.FillID("import-" + hex.EncodeToString(sum[:16]))
}

// ImportedTradeOf returns the trade that t is, and false for a transaction that can be no fill:
// one that isn't a purchase or a sale of one instrument for a price.
//
// The price is what the units cost by the unit, rounded down where that has no end, so that an
// order filled just at its limit never seems to have cost more. A fee in several currencies is
// returned in one that isn't the price's: the ledger then keeps the fill for the owner, as it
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
	if units.Sign() <= 0 {
		return ImportedTrade{}, false
	}
	price, err := amount.Amount().Quo(units.Decimal(), tradePlaces, kernel.RoundDown)
	if err != nil || price.Sign() <= 0 {
		return ImportedTrade{}, false
	}
	return ImportedTrade{
		ID: TradeID(t.Key), Instrument: held.Book.Instrument, Side: side, Quantity: units,
		Price: kernel.NewMoney(price, amount.Currency()), Fee: feeOf(t, amount.Currency()), Date: t.Date,
	}, true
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

// Fill returns the trade as a fill. An import knows its day alone.
func (t *ImportedTrade) Fill() Fill {
	return Fill{
		ID: t.ID, Quantity: t.Quantity, Price: t.Price, Fee: t.Fee,
		At: time.Date(t.Date.Year(), t.Date.Month(), t.Date.Day(), 0, 0, 0, 0, time.UTC),
	}
}

// Says returns all that the import says of the trade, to tell when it says something else.
func (t *ImportedTrade) Says() string {
	return string(t.Side) + " " + t.Quantity.String() + " " + t.Instrument.ISIN.String() + " at " + t.Price.String() + ", fee " + t.Fee.String() + ", " + t.Date.String()
}

// HandOrder is an intent whose order the owner places by hand, and that no trade is matched to.
type HandOrder struct {
	Intent     IntentID
	Instrument ledger.Instrument
	Side       Side
	Quantity   kernel.Quantity
	// Sent is the day the agent sent it, in UTC.
	Sent kernel.Date
	// Placed is the day the owner says they placed it, and Marked when they said so. Both are
	// zero for one that still waits for the owner.
	Placed kernel.Date
	Marked time.Time
}

// HandMatch is an intent and a trade that fits it.
type HandMatch struct {
	Intent IntentID
	Trade  fiefs.FillID
}

// HandMatches is what MatchByHand found.
type HandMatches struct {
	// Fills are the trades that are the fills of intents marked as placed.
	Fills []HandMatch
	// Held are the trades that may be the order of an intent still waiting for the owner, once
	// for each such intent. The owner has to say, and until then such a trade is neither a fill
	// nor the owner's own.
	Held []HandMatch
}

// MatchByHand matches the trades of an account's import to the orders placed by hand on it
// (D-291). orders and trades are those that no match was made of yet, and denied are the pairs
// that the owner said don't belong together.
//
// A trade is the fill of an intent marked as placed when the instrument, the side and the
// quantity are the same and it is dated within DaysToMatch of the day of the placing. Of several
// such intents the one marked first takes it, and of several such trades it takes the earliest.
// A trade that is no fill but would fit an intent that still waits is held for the owner's
// answer. Any other is the owner's own.
func MatchByHand(orders []HandOrder, trades []ImportedTrade, denied []HandMatch) HandMatches {
	orders, trades = slices.Clone(orders), slices.Clone(trades)
	slices.SortFunc(orders, func(a, b HandOrder) int { return cmp.Or(a.Marked.Compare(b.Marked), cmp.Compare(a.Intent, b.Intent)) })
	slices.SortFunc(trades, func(a, b ImportedTrade) int { return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.ID, b.ID)) })
	var out HandMatches
	for i := range orders {
		o := &orders[i]
		if o.Placed.IsZero() {
			continue
		}
		at := slices.IndexFunc(trades, func(t ImportedTrade) bool { return o.fits(&t) && !slices.Contains(denied, HandMatch{o.Intent, t.ID}) })
		if at >= 0 {
			out.Fills = append(out.Fills, HandMatch{o.Intent, trades[at].ID})
			trades = slices.Delete(trades, at, at+1)
		}
	}
	for i := range trades {
		for j := range orders {
			m := HandMatch{orders[j].Intent, trades[i].ID}
			if orders[j].Placed.IsZero() && orders[j].fits(&trades[i]) && !slices.Contains(denied, m) {
				out.Held = append(out.Held, m)
			}
		}
	}
	return out
}

// CanBePlacedOn says whether the owner may have placed the order on day, today being the day it
// is in UTC: not before the agent sent it nor later than now, in any time zone.
func (o *HandOrder) CanBePlacedOn(day, today kernel.Date) bool {
	return !day.Before(o.Sent.AddDays(-1)) && !day.After(today.AddDays(1))
}

// Missing says whether the order's trade should be in the import by now: there is anything in it
// dated latest, on or after the last day such a trade can have. Time alone says nothing, since
// the owner may import a file weeks later.
func (o *HandOrder) Missing(latest kernel.Date) bool {
	return !o.Placed.IsZero() && !latest.IsZero() && !latest.Before(o.Placed.AddDays(DaysToMatch))
}

// fits says whether t may be the fill of o. For one that still waits, t may be dated from the
// day before the agent sent it: that day is UTC's, and the institution's may be another.
func (o *HandOrder) fits(t *ImportedTrade) bool {
	if o.Instrument != t.Instrument || o.Side != t.Side || !o.Quantity.Equal(t.Quantity) {
		return false
	}
	if o.Placed.IsZero() {
		return !t.Date.Before(o.Sent.AddDays(-1))
	}
	return !t.Date.Before(o.Placed) && !t.Date.After(o.Placed.AddDays(DaysToMatch))
}
