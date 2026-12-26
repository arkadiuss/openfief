package fiefs

import (
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// DrawdownCheck is what checking a fief's value against its drawdown limit
// found (Fief.CheckDrawdown).
type DrawdownCheck struct {
	// Reached says the value is the fief's drawdown limit or more below its
	// peak.
	Reached bool
	// RaiseSellAll says the check suspended the fief, so an attention item
	// (D-130) that offers the owner a sell-all should be raised. Nothing sells by itself:
	// only the owner's own confirmation does (Fief.SellAll).
	RaiseSellAll bool
}

// SuspendedAtLimit says whether the fief is suspended for its drawdown limit, so that the
// owner is to be offered a sell-all. It is read from what is stored with the fief, however
// long ago that was, so whoever died before raising the attention item can still raise it.
func (f *Fief) SuspendedAtLimit() bool {
	return f.State == StateSuspended && f.Suspension == SuspensionDrawdownLimit
}

// CheckDrawdown checks the fief's value against its drawdown limit (glossary:
// Drawdown limit): the percentage below its peak value at which it is
// suspended. The peak and the value are inputs, in the lease's currency, a
// Valuation's; the peak is positive and
// the value not negative. An active fief whose value is its limit or more
// below the peak, value <= peak * (100 - limit) / 100, compared exactly with
// no rounding, is suspended with
// cause drawdown_limit, and the check says an attention item (D-130)
// offering a sell-all should be raised (D-246). A fief in any other state is
// left as it is, a suspended one keeping its cause. A limit of 100% suspends
// only a fief that has lost everything, whose value is zero, and which no limit
// can then reactivate: it is revoked or closed.
func (f *Fief) CheckDrawdown(peak, value kernel.Money) (Fief, DrawdownCheck, error) {
	now := Valuation{Peak: peak, Value: value}
	if err := now.check(f.Budget.Lease().Currency()); err != nil {
		return Fief{}, DrawdownCheck{}, err
	}
	if f.DrawdownLimit.Sign() <= 0 {
		return Fief{}, DrawdownCheck{}, fmt.Errorf("%w: a fief not yet approved has no drawdown limit", ErrInvalidFief)
	}
	reached := now.fell(f.DrawdownLimit)
	if !reached || f.State != StateActive {
		return *f, DrawdownCheck{Reached: reached}, nil
	}
	next, err := f.Suspend(SuspensionDrawdownLimit)
	if err != nil {
		return Fief{}, DrawdownCheck{}, err
	}
	return next, DrawdownCheck{Reached: true, RaiseSellAll: true}, nil
}
