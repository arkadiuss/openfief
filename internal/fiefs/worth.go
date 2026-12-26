package fiefs

import (
	"errors"
	"fmt"
	"maps"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrValueUnknown reports a fief whose value can't be told. Every such error is a
// *ValueUnknownError, which says why.
var ErrValueUnknown = errors.New("the fief's value isn't known")

// UnknownWhy says why a fief's value isn't known.
type UnknownWhy string

// The reasons, a closed set. All but the last two are of one instrument, and Passes tells
// those that are no fault.
const (
	// UnknownNoPrice: nothing has a close of the instrument, under its ISIN and symbol, however
	// old.
	UnknownNoPrice UnknownWhy = "no_price"
	// UnknownPriceTooOld: its latest close is more than five trading days old (D-278).
	UnknownPriceTooOld UnknownWhy = "price_too_old"
	// UnknownPriceBeforeBuy: its latest close is too old and the fief
	// bought more of it since. By that close a buy above it would look like a loss.
	UnknownPriceBeforeBuy UnknownWhy = "price_before_buy"
	// UnknownOtherCurrency: its close is in another currency than the lease.
	UnknownOtherCurrency UnknownWhy = "other_currency"
	// UnknownNoCalendar: nothing knows its market's trading days, so how old the close is
	// can't be told.
	UnknownNoCalendar UnknownWhy = "no_calendar"
	// UnknownPriceDisputed: another source's price of it differs, and the owner hasn't
	// acknowledged that (D-110, D-112).
	UnknownPriceDisputed UnknownWhy = "price_disputed"
	// UnknownCloseAwaited: the close of a day's own session isn't in yet, so the day can't
	// be valued. It keeps no value of the present from being known.
	UnknownCloseAwaited UnknownWhy = "close_awaited"
	// UnknownCloseProvisional: the close that a day ends with is the newest one stored, so its
	// source may still correct it, and the day has no value yet. The value of the present is
	// known by it.
	UnknownCloseProvisional UnknownWhy = "close_provisional"
	// UnknownCloseUnconfirmed: the close that a day ends with is still the newest one stored of
	// something the fief holds, after longer than a price may be old. Its source is likely
	// down, and may correct it once it is back.
	UnknownCloseUnconfirmed UnknownWhy = "close_unconfirmed"
	// UnknownCloseMissing: the close of a day's own session never came, and no later one
	// either for as long as a price may be old. Whether the instrument fell that day isn't
	// known, and waiting is unlikely to tell.
	UnknownCloseMissing UnknownWhy = "close_missing"
	// UnknownNoHistory: what the fief held then was never stored, as for a fief opened
	// before it was.
	UnknownNoHistory UnknownWhy = "no_history"
	// UnknownFlowWaits: a cash flow of the fief has no value yet, so its peak isn't known.
	UnknownFlowWaits UnknownWhy = "flow_unvalued"
)

// Passes says whether the reason is part of every day: it passes once the next closes are
// in, and nobody has to be told.
func (w UnknownWhy) Passes() bool {
	return w == UnknownCloseAwaited || w == UnknownCloseProvisional
}

// ValueUnknownError is why a fief's value isn't known, and of which instrument, if it is
// one's. It names no amount (GR-12).
type ValueUnknownError struct {
	Why        UnknownWhy
	Instrument ledger.Instrument
}

func (e *ValueUnknownError) Error() string {
	if e.Instrument == (ledger.Instrument{}) {
		return fmt.Sprintf("%s: %s", ErrValueUnknown, e.Why)
	}
	return fmt.Sprintf("%s: %s of %s", ErrValueUnknown, e.Why, e.Instrument)
}

// Unwrap returns ErrValueUnknown.
func (e *ValueUnknownError) Unwrap() error { return ErrValueUnknown }

// Close is what is known of the latest close of an instrument at some moment.
type Close struct {
	// Price is what one unit cost at it, and Day the day of the session it is of.
	Price kernel.Money
	Day   kernel.Date
	// AgeTradingDays is how many sessions opened after the one it is of. With UnknownNoCalendar
	// it is how many days from Monday to Friday began since, which is at least as many.
	AgeTradingDays int
	// Awaited says that a later session has closed by then and that its close isn't in yet.
	Awaited bool
	// Provisional says that no later close is stored. Its source is asked for it again
	// together with the next one, and may correct it then.
	Provisional bool
	// Overdue says that the newest close stored has had no later one for longer than a price
	// may be old (Quote.TooOld): nobody holds the instrument any more, so its source isn't
	// asked, or its source is down.
	Overdue bool
	// Unknown is why there is no close to value by, empty when there is one. A close whose
	// age nothing can tell for sure has its Price and Day beside UnknownNoCalendar (LatestValue).
	Unknown UnknownWhy
}

// Book is what a fief has at one moment: its cash and the units it holds.
type Book struct {
	// Cash is the fief's money that is in no holding, in its lease's currency. It is
	// below zero for a fief that a fill took past its lease by more than its holdings
	// can hide.
	Cash  kernel.Money
	Units map[ledger.Instrument]kernel.Quantity
}

// Book returns what the fief has now. Its cash is the lease less what its holdings cost
// and less its shortfall, the losses and fees not won back (D-236, D-237). What
// reservations and the exit-fee reserve hold is still its own, since it isn't spent.
func (b *Budget) Book() Book {
	cash := b.lease.amount.Amount().Sub(b.cost.Amount()).Sub(b.shortfall.Amount())
	return Book{Cash: kernel.NewMoney(cash, b.lease.Currency()), Units: maps.Clone(b.units)}
}

// Equal says whether o has the same cash and holds the same.
func (b *Book) Equal(o *Book) bool {
	return b.Cash.Equal(o.Cash) && maps.EqualFunc(b.Units, o.Units, kernel.Quantity.Equal)
}

// Value returns what the book is worth: its cash and its units at their closes. The value
// is known as a whole or not at all: it fails with a *ValueUnknownError for the first
// holding, by ISIN and symbol, that has no close to value it by. Nothing stands in for
// one: neither its cost nor a converted amount. A book worth less than nothing is worth
// nothing, which is below any drawdown limit.
func (b *Book) Value(closes map[ledger.Instrument]Close) (kernel.Money, error) {
	return b.valueUnless(closes, func(_ ledger.Instrument, c *Close) UnknownWhy { return c.unusable(b.Cash.Currency()) })
}

// LatestValue is Value for checking the drawdown limit now, by the latest close of each
// holding however old it is, so that one late price doesn't leave the others' fall unseen
// (D-246). bought is the day the fief last bought each. A close that is too old values
// no holding that the fief bought more of after its day; without a calendar, its age counts
// weekdays. It is for
// nothing else: an old close that is too high would raise the peak for good, and any would
// scale a flow wrongly.
func (b *Book) LatestValue(closes map[ledger.Instrument]Close, bought map[ledger.Instrument]kernel.Date) (kernel.Money, error) {
	return b.valueUnless(closes, func(in ledger.Instrument, c *Close) UnknownWhy {
		why := c.unusable(b.Cash.Currency())
		if why != UnknownPriceTooOld && why != UnknownNoCalendar {
			return why
		}
		ageless := *c
		ageless.Unknown, ageless.AgeTradingDays = "", 0
		if why = ageless.unusable(b.Cash.Currency()); why != "" {
			return why
		}
		if day, ok := bought[in]; ok && day.After(c.Day) && c.AgeTradingDays > maxQuoteAge {
			return UnknownPriceBeforeBuy
		}
		return ""
	})
}

// OldestClose returns the day of the oldest of closes that the book is valued by, zero for
// one that holds only cash. The owner is told it beside the value: a close may be up to five
// trading days old.
func (b *Book) OldestClose(closes map[ledger.Instrument]Close) kernel.Date {
	var oldest kernel.Date
	for in := range b.Units {
		if day := closes[in].Day; oldest.IsZero() || day.Before(oldest) {
			oldest = day
		}
	}
	return oldest
}

// DayValue is Value at the end of a day, for good: a day is valued once and may raise the
// fief's peak. It fails while one of the day's own closes is awaited, which an earlier one
// would hide, and while one is provisional, since a close corrected later would leave a wrong
// peak behind. Once they are overdue it depends on now, what the fief has at present. A
// provisional close of what it holds no more is taken as final, or a high just before a
// holding is sold would never count. One of what it still holds is unconfirmed, since a later
// close is still to come. An awaited one is missing either way.
func (b *Book) DayValue(closes map[ledger.Instrument]Close, now *Book) (kernel.Money, error) {
	for _, in := range sortedInstruments(b.Units) {
		if c := closes[in]; c.Awaited && c.Overdue {
			return kernel.Money{}, &ValueUnknownError{Why: UnknownCloseMissing, Instrument: in}
		} else if c.Awaited {
			return kernel.Money{}, &ValueUnknownError{Why: UnknownCloseAwaited, Instrument: in}
		}
	}
	value, err := b.Value(closes)
	if err != nil {
		return kernel.Money{}, err
	}
	for _, in := range sortedInstruments(b.Units) {
		c := closes[in]
		if why := c.unsettled(now.Units[in].Sign() > 0); why != "" {
			return kernel.Money{}, &ValueUnknownError{Why: why, Instrument: in}
		}
	}
	return value, nil
}

// valueUnless returns the book's value at the closes, unless unusable says why one of its
// holdings has none.
func (b *Book) valueUnless(closes map[ledger.Instrument]Close, unusable func(ledger.Instrument, *Close) UnknownWhy) (kernel.Money, error) {
	total := b.Cash.Amount()
	for _, in := range sortedInstruments(b.Units) {
		c, ok := closes[in]
		if !ok {
			c.Unknown = UnknownNoPrice
		}
		if why := unusable(in, &c); why != "" {
			return kernel.Money{}, &ValueUnknownError{Why: why, Instrument: in}
		}
		total = total.Add(b.Units[in].Decimal().Mul(c.Price.Amount()))
	}
	if total.Sign() < 0 {
		total = kernel.Decimal{}
	}
	return kernel.NewMoney(total, b.Cash.Currency()), nil
}

// unsettled says why no day can end with c for good, and is empty when one can. held says
// whether the fief still holds what c is of.
func (c *Close) unsettled(held bool) UnknownWhy {
	switch {
	case !c.Provisional:
		return ""
	case !c.Overdue:
		return UnknownCloseProvisional
	case held:
		return UnknownCloseUnconfirmed
	}
	return ""
}

// unusable says why c values nothing in currency, and is empty when it does.
func (c *Close) unusable(currency kernel.Currency) UnknownWhy {
	switch {
	case c.Unknown != "":
		return c.Unknown
	case c.Price.Sign() <= 0:
		return UnknownNoPrice
	case !c.Price.Currency().Equal(currency):
		return UnknownOtherCurrency
	case c.AgeTradingDays > maxQuoteAge:
		return UnknownPriceTooOld
	}
	return ""
}
