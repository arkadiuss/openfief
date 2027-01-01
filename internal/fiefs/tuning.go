package fiefs

import (
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Settings are what the owner may change of an approved fief besides its lease
// and its mode (D-265), each as Terms describes it.
type Settings struct {
	Gains         Gains
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
}

// percentBase is what a percentage is a part of.
const percentBase = 100

// hundred is 100%.
func hundred() kernel.Decimal { return kernel.NewDecimal(percentBase, 0) }

// Loosens says whether changing s to next loosens any of the settings, which
// needs the owner's passkey approval: sweep to compound, a higher ceiling, or
// a wider drawdown limit. One loosened setting makes the whole change one that
// loosens, whatever it tightens besides (D-265).
func (s *Settings) Loosens(next *Settings) bool {
	compounds := next.Gains == GainsCompound
	switch {
	case next.DrawdownLimit.Cmp(s.DrawdownLimit) > 0:
		return true
	case s.Gains != GainsCompound:
		return compounds
	}
	return compounds && next.Ceiling.Amount().Cmp(s.Ceiling.Amount()) > 0
}

// Same reports whether s and o set the same. A ceiling counts only while gains compound.
func (s *Settings) Same(o *Settings) bool {
	compounds := s.Gains == GainsCompound
	return compounds == (o.Gains == GainsCompound) && s.DrawdownLimit.Equal(o.DrawdownLimit) && (!compounds || s.Ceiling.Equal(o.Ceiling))
}

// check checks the settings against the lease l: a known gains setting, a
// ceiling only for compounding gains, in the lease's currency and at least the
// lease, and a drawdown limit above 0 and up to 100%.
func (s *Settings) check(l Lease) error {
	if s.DrawdownLimit.Sign() <= 0 || s.DrawdownLimit.Cmp(hundred()) > 0 {
		return fmt.Errorf("%w: a drawdown limit is a percentage above 0 and up to 100", ErrInvalidFief)
	}
	switch s.Gains {
	case GainsSweep:
		if !s.Ceiling.IsZero() {
			return fmt.Errorf("%w: a ceiling is for compounding gains", ErrInvalidFief)
		}
	case GainsCompound:
		if !s.Ceiling.Currency().Equal(l.Currency()) {
			return &kernel.CurrencyMismatchError{Left: l.Currency(), Right: s.Ceiling.Currency()}
		}
		if s.Ceiling.Amount().Cmp(l.Amount().Amount()) < 0 {
			return fmt.Errorf("%w: the ceiling is below the lease", ErrInvalidFief)
		}
	default:
		return fmt.Errorf("%w: unknown gains setting", ErrInvalidFief)
	}
	return nil
}

// Settings returns the fief's settings the owner may change (D-265).
func (f *Fief) Settings() Settings {
	return Settings{Gains: f.Budget.gains, Ceiling: f.Budget.ceiling, DrawdownLimit: f.DrawdownLimit}
}

// ChangeSettings replaces an active or suspended fief's gains setting, ceiling
// and drawdown limit with to, all three as they are to be (D-265). A change that
// loosens any of them (Settings.Loosens) needs the owner's passkey approval by,
// and fails with ErrApprovalNeeded without one; one that only tightens doesn't.
// A suspended fief's settings are only tightened here, and it stays suspended
// for the same cause: loosening one fails with ErrNotActive, approved or not,
// since only its reactivation may (Reactivation.Settings; D-270).
//
// The settings are checked as a new fief's are: a ceiling lowered below the
// lease as it is now, compounded gains included, fails with ErrInvalidFief,
// since the lease would be above its own ceiling. Going back to sweep keeps
// the lease compounding raised.
//
// A narrowed drawdown limit is checked at once against now, which it then
// needs (ErrInvalidAmount without it): a fief already that far below its peak
// comes back suspended, as CheckDrawdown does it. A refused change changes
// nothing.
func (f *Fief) ChangeSettings(to *Settings, by Approval, now *Valuation) (Fief, DrawdownCheck, error) {
	next, err := f.move(EventChangeSettings)
	if err != nil {
		return Fief{}, DrawdownCheck{}, err
	}
	if err := to.check(f.Budget.Lease()); err != nil {
		return Fief{}, DrawdownCheck{}, err
	}
	was := f.Settings()
	loosens := was.Loosens(to)
	switch {
	case loosens && f.State == StateSuspended:
		return Fief{}, DrawdownCheck{}, fmt.Errorf("%w: a suspended fief's setting is loosened only by its reactivation", ErrNotActive)
	case loosens && by == "":
		return Fief{}, DrawdownCheck{}, fmt.Errorf("%w: loosening a setting", ErrApprovalNeeded)
	}
	next.Budget = f.Budget.clone()
	next.Budget.gains, next.Budget.ceiling, next.DrawdownLimit = to.Gains, to.Ceiling, to.DrawdownLimit
	if to.DrawdownLimit.Cmp(was.DrawdownLimit) >= 0 {
		return next, DrawdownCheck{}, nil
	}
	if now == nil {
		return Fief{}, DrawdownCheck{}, fmt.Errorf("%w: a narrowed drawdown limit needs the fief's peak and value", ErrInvalidAmount)
	}
	return next.CheckDrawdown(now.Peak, now.Value)
}
