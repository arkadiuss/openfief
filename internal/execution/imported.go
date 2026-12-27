package execution

import (
	"errors"
	"maps"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var (
	// ErrTradeNotBooked reports a trade in the ledger of an account with a trading connection
	// that no booked fill has the execution ID of. It may be a fill that is still to be booked,
	// or one that is booked under another ID, and counting both would show cash and units twice.
	ErrTradeNotBooked = errors.New("the ledger of an account with a trading connection has a trade that is no fill booked under its execution ID")
	// ErrTradeDiffers reports a trade in that ledger that isn't what was booked under its
	// execution ID: other units, such as several fills in one, or a second trade under it.
	ErrTradeDiffers = errors.New("the ledger of an account with a trading connection has a trade that differs from the fill booked under its execution ID")
)

// BookedFill is a fill that the broker reported and that is booked on an account, and what
// it changed there.
type BookedFill struct {
	ID      fiefs.FillID
	Changed Amounts
}

// BesidesFills returns what the account's ledger, txs, has until today besides the booked
// fills, so that adding what these changed gives all that the account has, with each fill in
// it once (D-280, D-300).
//
// An import brings the broker's fills into the ledger as well, each under its execution ID.
// The ledger's own trade counts then, and the result has the booked fill's cash taken off: the
// two may say it differently, as when the import brings the fee as a transaction of its own.
// A trade that can't be told from the booked fills for sure fails, with ErrTradeNotBooked or
// ErrTradeDiffers, and nothing is guessed from its day or its amount.
func BesidesFills(txs []ledger.Transaction, booked []BookedFill, today kernel.Date) (Amounts, error) {
	left := make(map[fiefs.FillID]*Amounts, len(booked))
	for i := range booked {
		left[booked[i].ID] = &booked[i].Changed
	}
	seen := map[fiefs.FillID]bool{}
	var out Amounts
	for i := range txs {
		t := &txs[i]
		if t.Date.After(today) {
			continue
		}
		posted := PostedTo(t)
		out.Add(posted)
		if !IsTrade(t) {
			continue
		}
		id := fiefs.FillID(t.Key.ExternalID)
		fill, ok := left[id]
		switch {
		case !ok:
			return Amounts{}, ErrTradeNotBooked
		case seen[id] || !maps.EqualFunc(posted.Units, fill.Units, kernel.Quantity.Equal):
			return Amounts{}, ErrTradeDiffers
		}
		seen[id] = true
		out.Add(fill.negated())
	}
	return out, nil
}

// IsTrade says whether t is a buy or a sale.
func IsTrade(t *ledger.Transaction) bool {
	return t.Kind == ledger.KindBuy || t.Kind == ledger.KindSell
}

// PostedTo returns what the transaction changes in its account's cash and units.
func PostedTo(t *ledger.Transaction) *Amounts {
	out := Amounts{Units: map[ledger.Instrument]kernel.Quantity{}, Cash: map[kernel.Currency]kernel.Decimal{}}
	for i := range t.Postings {
		p := &t.Postings[i]
		switch p.Book.Kind { //nolint:exhaustive // the other books are no part of what an account has
		case ledger.BookCash:
			out.Cash[p.Book.Currency] = out.Cash[p.Book.Currency].Add(p.Amount.Amount())
		case ledger.BookHolding:
			out.Units[p.Book.Instrument] = out.Units[p.Book.Instrument].Add(p.Quantity)
		}
	}
	return &out
}

// negated returns what undoes a.
func (a *Amounts) negated() *Amounts {
	out := Amounts{Units: map[ledger.Instrument]kernel.Quantity{}, Cash: map[kernel.Currency]kernel.Decimal{}}
	for in, units := range a.Units {
		out.Units[in] = units.Neg()
	}
	for c, cash := range a.Cash {
		out.Cash[c] = cash.Neg()
	}
	return &out
}
