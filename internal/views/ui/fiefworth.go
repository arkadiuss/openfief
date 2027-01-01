package ui

import (
	"github.com/arkadiuss/openfief/internal/kernel"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefWorth is what a fief is worth, as the pages say it: by the latest prices, which its
// drawdown limit is checked by. An older core gives only the value by prices that aren't too old.
type fiefWorth struct {
	// Value and Peak are nil while the value isn't known, and Unknown says why then.
	Value, Peak *viewsv1.Money
	Fall        string
	Unknown     unknownWords
	// Oldest is the day of the oldest price it is by, and Says what the figure is and isn't.
	Oldest, Says string
}

// fallPlaces is how many decimal places of a fall the fief pages show.
const fallPlaces = 2

// fall writes a fall from the peak for reading, cut to two places. It is never rounded up, so that
// a fief just above its drawdown limit doesn't read as at it. What the owner signs has every digit.
func (f numberFormat) fall(percent string) string {
	d, err := kernel.ParseDecimal(percent)
	if err != nil {
		return percent
	}
	if d, err = d.Round(fallPlaces, kernel.RoundDown); err != nil {
		return percent
	}
	return f.amount(d.String())
}

// unknownWords says why a value isn't known, with the name of the instrument Of, if it is for
// one, between Before and After.
type unknownWords struct {
	Before string
	Of     *viewsv1.Instrument
	After  string
}

// worthOf puts what a fief is worth in words.
func worthOf(f *viewsv1.Fief) fiefWorth {
	latest, strict := f.GetLatestValue(), f.GetValue()
	switch {
	case latest != nil:
		out := fiefWorth{Value: latest.GetValue(), Peak: latest.GetPeak(), Fall: latest.GetFallPercentOfPeak(), Oldest: latest.GetOldestPriceOn()}
		out.Says = "It holds only cash."
		if out.Oldest != "" {
			out.Says = "By the latest prices, the oldest from " + out.Oldest + "."
		}
		if f.GetState() == viewsv1.FiefState_FIEF_STATE_ACTIVE {
			out.Says += " The drawdown limit is checked by this value."
		} else {
			out.Says += " The drawdown limit is checked again once the fief is active."
		}
		if strict == nil {
			out.Says += " A price is too old, or of unknown age, so this value doesn't raise the peak."
		}
		return out
	case strict != nil:
		return fiefWorth{Value: strict.GetValue(), Peak: strict.GetPeak(), Fall: strict.GetFallPercentOfPeak()}
	}
	return fiefWorth{Unknown: whyUnknown(f.GetValueUnknown())}
}

// whyUnknown says why nothing values a fief, in the words of the Inbox's item about it; empty
// when the core gave no reason.
func whyUnknown(u *viewsv1.FiefValueUnknown) unknownWords {
	if u == nil {
		return unknownWords{}
	}
	words, known := map[viewsv1.FiefValueUnknownReason]unknownWords{
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED:       {Before: "this core values no fief while its trading is off"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_FAILED:           {Before: "working it out failed. The core's log says why"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_PRICE:         {Before: "no price of", After: "is stored"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_TOO_OLD:    {Before: "the latest price of", After: "is too old"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_BEFORE_BUY: {Before: "the latest price of", After: "is from before the fief last bought it, so it may show a loss there isn't"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_OTHER_CURRENCY:   {Before: "the price of", After: "is in another currency than the fief's lease"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_CALENDAR:      {Before: "OpenFief doesn't know the trading days of"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_DISPUTED:   {Before: "two sources disagree on the price of"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_HISTORY:       {Before: "what the fief held then was never stored"},
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_FLOW_UNVALUED:    {Before: "cash left the fief, and what it was worth then isn't known"},
	}[u.GetReason()]
	if !known {
		return unknownWords{Before: "its value can't be worked out"}
	}
	words.Of = u.GetInstrument()
	return words
}

// Unchecked reports that the drawdown limit goes unchecked now for want of a value, on a core that
// would check it.
func (w *fiefWorth) Unchecked() bool {
	return w.Value == nil && w.Unknown.Before != ""
}
