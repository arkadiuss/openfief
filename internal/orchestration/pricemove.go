package orchestration

import "github.com/arkadiuss/openfief/internal/kernel"

// SuggestedPriceMovePercent is the price move a form suggests to the owner (D-304). It is
// never set by itself: a fief whose owner set none has no price wakes.
const SuggestedPriceMovePercent = 5

// ErrInvalidPriceMove reports a percentage that no price move can be measured by.
var ErrInvalidPriceMove error = &kernel.RefusalError{
	Text:   "a price move is above zero and below 100 percent",
	Public: "A price move is more than 0 and less than 100 percent, so nothing was changed. Enter a percentage such as 5.",
}

// CheckPriceMove fails with ErrInvalidPriceMove unless percent is above zero and below 100.
func CheckPriceMove(percent kernel.Decimal) error {
	if percent.Sign() <= 0 || percent.Cmp(hundred()) >= 0 {
		return ErrInvalidPriceMove
	}
	return nil
}

func hundred() kernel.Decimal {
	const whole = 100
	return kernel.NewDecimal(whole, 0)
}

// DayClose is an instrument's stored close of a day.
type DayClose struct {
	Day   kernel.Date
	Price kernel.Money
	// Disputed says that another source's differs from it, which the owner hasn't
	// acknowledged (D-112). It counts for nothing until then.
	Disputed bool
}

// PriceMove answers whether an instrument's newest close moved further than percent from the
// one before it, up or down (D-304). closes are its stored ones, the oldest first, completed
// is the venue's last completed trading day, and passed is the day of the newest close that
// was stored already when the owner set the percentage, zero for none.
//
// Only a newest close of the last completed day, later than passed, moves: an old pair wakes
// nobody, as after a restart or an import of history. Unknown is an answer that can't be
// told: there is no pair of closes, one is disputed or none, or they are in two currencies.
func PriceMove(closes []DayClose, completed, passed kernel.Date, percent kernel.Decimal) Answer {
	n := len(closes)
	if n == 0 {
		return Unknown
	}
	newest := closes[n-1]
	if newest.Day != completed || !newest.Day.After(passed) {
		return No
	}
	if n == 1 || newest.Disputed || closes[n-2].Disputed {
		return Unknown
	}
	return movedFurther(closes[n-2].Price, newest.Price, percent)
}

// movedFurther answers whether to is further than percent from from. A move of exactly the
// percentage isn't further.
func movedFurther(from, to kernel.Money, percent kernel.Decimal) Answer {
	if from.Currency() != to.Currency() || from.Amount().Sign() <= 0 || to.Amount().Sign() <= 0 || CheckPriceMove(percent) != nil {
		return Unknown
	}
	moved := to.Amount().Sub(from.Amount())
	if moved.Sign() < 0 {
		moved = moved.Neg()
	}
	if moved.Mul(hundred()).Cmp(from.Amount().Mul(percent)) > 0 {
		return Yes
	}
	return No
}
