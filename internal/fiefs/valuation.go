package fiefs

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors about money moving in or out of a fief, and about its drawdown when
// it is reactivated.
var (
	// ErrNoValue reports money put into a fief whose value is zero, which
	// needs a new fief instead: there is no unit left to measure by (D-272).
	ErrNoValue = errors.New("a fief whose value is zero takes no money")
	// ErrAboveValue reports as much money taken out of a fief as it is worth, or more.
	ErrAboveValue = errors.New("money out of a fief is less than its value")
	// ErrLimitNotWider reports a reactivation whose drawdown limit is not
	// wider than the fief's fall from its peak (D-267).
	ErrLimitNotWider = errors.New("the drawdown limit is not wide enough to reactivate the fief")
)

// peakPlaces is how many decimal places a scaled peak keeps (Valuation.Flow),
// and percentPlaces how many Valuation.FallPercent has.
const (
	peakPlaces    = 12
	percentPlaces = 8
)

// Valuation is a fief's highest value so far, its peak, and its value now, in
// its lease's currency. The caller computes the value, since valuing the fief
// is outside this package, and keeps the valuation between calls.
//
// The peak is never reset (D-267). It changes in two ways only: a value above
// it raises it (At), and money moving in or out scales it by the same factor
// as the value (Flow), so the fall between the two is measured per unit, as a
// fund measures it, and only a gain or a loss moves it (D-272).
type Valuation struct {
	Peak  kernel.Money
	Value kernel.Money
}

// At returns the valuation once prices moved the fief's value to value, with
// no money moving in or out: a value above the peak is the new peak.
func (v *Valuation) At(value kernel.Money) (Valuation, error) {
	next := Valuation{Peak: v.Peak, Value: value}
	if err := next.check(v.Peak.Currency()); err != nil {
		return Valuation{}, err
	}
	next.Peak = larger(v.Peak, value)
	return next, nil
}

// Flow returns the valuation once amount moved into the fief, or out of it when
// negative, at unchanged prices: a gain swept out, a top-up, or a lease change.
// The peak is scaled by the same factor as the value, peak * after / before, so
// the fall in percent is the same before and after (D-272). A value above the
// peak is the peak first, as in At.
//
// The division isn't exact, so the new peak is rounded up, once, at 12 decimal
// places: the fall can only come out larger, by less than 0.000000000001 of
// the currency's unit a flow, and a fief is suspended that much earlier, never
// later.
//
// It fails with ErrNoValue for money into a fief whose value is zero, and with
// ErrAboveValue for as much money out as the fief's value or more, which
// would leave nothing to measure the fall by. An amount of zero changes
// nothing.
func (v *Valuation) Flow(amount kernel.Money) (Valuation, error) {
	if err := v.check(amount.Currency()); err != nil {
		return Valuation{}, err
	}
	before := v.Value.Amount()
	after := before.Add(amount.Amount())
	switch {
	case amount.IsZero():
		return *v, nil
	case before.IsZero() && amount.Sign() > 0:
		return Valuation{}, ErrNoValue
	case after.Sign() <= 0:
		return Valuation{}, fmt.Errorf("%w: %w", ErrAboveValue, ErrInvalidAmount)
	}
	peak, err := quoUp(larger(v.Peak, v.Value).Amount().Mul(after), before, peakPlaces)
	if err != nil {
		return Valuation{}, fmt.Errorf("scaling a peak: %w", err)
	}
	c := amount.Currency()
	return Valuation{Peak: kernel.NewMoney(peak, c), Value: kernel.NewMoney(after, c)}, nil
}

// FallPercent returns how far the value is below the peak, in percent of the
// peak: (peak - value) * 100 / peak, zero for a value at or above it, rounded up
// at 8 decimal places, so what the owner is shown is never less than the fall.
// The checks against a drawdown limit compare exactly instead (fell).
func (v *Valuation) FallPercent() (kernel.Decimal, error) {
	if err := v.check(v.Peak.Currency()); err != nil {
		return kernel.Decimal{}, err
	}
	if v.Value.Amount().Cmp(v.Peak.Amount()) >= 0 {
		return kernel.Decimal{}, nil
	}
	fall, err := quoUp(v.Peak.Amount().Sub(v.Value.Amount()).Mul(hundred()), v.Peak.Amount(), percentPlaces)
	if err != nil {
		return kernel.Decimal{}, fmt.Errorf("measuring a fall: %w", err)
	}
	return fall, nil
}

// check fails unless the valuation is in currency c, its peak is positive and
// its value not negative.
func (v *Valuation) check(c kernel.Currency) error {
	for _, m := range []kernel.Money{v.Peak, v.Value} {
		if !m.Currency().Equal(c) {
			return &kernel.CurrencyMismatchError{Left: c, Right: m.Currency()}
		}
	}
	if v.Peak.Sign() <= 0 || v.Value.Sign() < 0 {
		return fmt.Errorf("%w: a peak is positive and a value not negative", ErrInvalidAmount)
	}
	return nil
}

// fell says whether the value is at least percent below the peak, compared
// exactly: (peak - value) * 100 >= percent * peak, with no division.
func (v *Valuation) fell(percent kernel.Decimal) bool {
	peak := v.Peak.Amount()
	return peak.Sub(v.Value.Amount()).Mul(hundred()).Cmp(percent.Mul(peak)) >= 0
}

// flowIn returns now once amount moved into the fief f, or out of it when
// negative (Valuation.Flow). A step that may move money needs the valuation:
// without one it fails with ErrInvalidAmount.
func (f *Fief) flowIn(now *Valuation, amount kernel.Money) (Valuation, error) {
	if now == nil {
		return Valuation{}, fmt.Errorf("%w: the step needs the fief's peak and value", ErrInvalidAmount)
	}
	if err := now.check(f.Budget.Lease().Currency()); err != nil {
		return Valuation{}, err
	}
	return now.Flow(amount)
}

// quoUp returns n / d rounded up at places, for an n that isn't negative and a
// positive d.
func quoUp(n, d kernel.Decimal, places int32) (kernel.Decimal, error) {
	q, err := n.Quo(d, places, kernel.RoundDown)
	if err != nil {
		return kernel.Decimal{}, fmt.Errorf("dividing: %w", err)
	}
	if q.Mul(d).Cmp(n) < 0 {
		q = q.Add(kernel.NewDecimal(1, -places))
	}
	return q, nil
}
