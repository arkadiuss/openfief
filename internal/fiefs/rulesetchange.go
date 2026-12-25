package fiefs

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// RuleParameter names one parameter of a rule set.
type RuleParameter string

// The parameters, a closed set.
const (
	ParameterInstruments RuleParameter = "instruments"
	ParameterSides       RuleParameter = "sides"
	ParameterMaxNotional RuleParameter = "max_notional"
	ParameterExpires     RuleParameter = "expires"
	ParameterBandPercent RuleParameter = "band_percent"
	ParameterMaxIntents  RuleParameter = "max_intents"
	ParameterWindow      RuleParameter = "window_seconds"
	ParameterMinTurnover RuleParameter = "min_turnover"
)

// RuleParameters returns every parameter, in the order RuleSet.Canonical writes them.
func RuleParameters() []RuleParameter {
	return []RuleParameter{
		ParameterInstruments, ParameterSides, ParameterMaxNotional, ParameterExpires,
		ParameterBandPercent, ParameterMaxIntents, ParameterWindow, ParameterMinTurnover,
	}
}

// Loosened returns the parameters that next loosens, in the order of RuleParameters:
// those through which it may allow an intent that r denies. They are an instrument or a
// side r doesn't have, a higher maximum notional, a later expiry, a wider price band,
// more intents in the window, a shorter window, and a lower minimum turnover, zero being
// the lowest. An amount in another currency can't be compared, so it counts as loosened,
// and so does everything next to the zero RuleSet, which allows nothing.
//
// The rate limit's two parameters are judged each for itself: fewer intents in a shorter
// window may allow more in an hour, so the shorter window counts whatever the number is.
// One loosened parameter makes the change one that loosens, whatever the others tighten.
func (r *RuleSet) Loosened(next *RuleSet) []RuleParameter {
	if r.IsZero() {
		return RuleParameters()
	}
	was, to := &r.spec, &next.spec
	looser := map[RuleParameter]bool{
		ParameterInstruments: adds(was.Instruments, to.Instruments),
		ParameterSides:       adds(was.Sides, to.Sides),
		ParameterMaxNotional: !atMost(to.MaxNotional, was.MaxNotional),
		ParameterExpires:     to.Expires.After(was.Expires),
		ParameterBandPercent: to.BandPercent.Cmp(was.BandPercent) > 0,
		ParameterMaxIntents:  to.MaxIntents > was.MaxIntents,
		ParameterWindow:      to.Window < was.Window,
		ParameterMinTurnover: !atMost(was.MinTurnover, to.MinTurnover),
	}
	return slices.DeleteFunc(RuleParameters(), func(p RuleParameter) bool { return !looser[p] })
}

// Tightened returns the parameters that next tightens: those that going back from next
// to r would loosen.
func (r *RuleSet) Tightened(next *RuleSet) []RuleParameter { return next.Loosened(r) }

// adds reports whether to has something that was doesn't.
func adds[T comparable](was, to []T) bool {
	return slices.ContainsFunc(to, func(v T) bool { return !slices.Contains(was, v) })
}

// atMost reports whether a is no more than b, and false when they can't be compared.
func atMost(a, b kernel.Money) bool {
	over, err := a.Cmp(b)
	return err == nil && over <= 0
}

// RuleChange is a rule set the owner gives a fief, and the version of the one they saw it
// have when they decided, zero for a fief with none. It takes effect only while that
// version still holds, so what tightened the rules meanwhile is never undone by an owner
// who didn't know of it.
//
// This is the one place that says what an owner's approval covers of a fief's rules
// (D-244):
//
//   - of a new fief: the Terms and the rule set's Canonical, both. Nothing is seen
//     before it, since no earlier rule set of the fief counts any more.
//   - of a change of the rules: the fief and the whole Canonical of the RuleChange,
//     which has the version seen in it.
//   - of a reactivation that brings rules (Reactivation.Rules): the fief, the whole
//     Canonical of that RuleChange, and the rest of the Reactivation. The Canonical
//     names no fief, so an approval without it could be taken for another one.
//
// Whoever makes the text the owner signs puts these in it unchanged, and whoever takes
// the approval compares them with what is about to be done.
type RuleChange struct {
	Seen int
	To   RuleSet
}

// RuleChangeFormat names the encoding of RuleChange.Canonical.
const RuleChangeFormat = "fiefs.rule-change.v1"

// Canonical returns the change as text, the same for two that say the same and different
// for any others: the format's name, the version seen as "seen=number", each on a line of
// its own, and then the rule set's Canonical. It is empty for no rule set.
func (c *RuleChange) Canonical() string {
	if c.To.IsZero() {
		return ""
	}
	return RuleChangeFormat + "\nseen=" + strconv.Itoa(c.Seen) + "\n" + c.To.Canonical()
}

// ChangeRules checks that an active or suspended fief's rule set may change from was to
// to, and returns the fief, of which nothing else changes. A change that loosens any
// parameter (RuleSet.Loosened) needs the owner's passkey approval by, and fails with
// ErrApprovalNeeded without one; one that only tightens doesn't (D-244, D-265). The first
// rule set of a fief that has none, the zero was, loosens. On a suspended fief a rule set
// is only tightened, as every setting is (D-270): loosening it here fails with
// ErrNotActive, approved or not, and goes with its reactivation (Reactivation.Rules).
func (f *Fief) ChangeRules(was, to *RuleSet, by Approval) (Fief, error) {
	next, err := f.move(EventChangeSettings)
	if err != nil {
		return Fief{}, err
	}
	if err := to.checkFor(f); err != nil {
		return Fief{}, err
	}
	loosens := len(was.Loosened(to)) > 0
	switch {
	case loosens && f.State == StateSuspended:
		return Fief{}, fmt.Errorf("%w: a suspended fief's rule set is only tightened", ErrNotActive)
	case loosens && by == "":
		return Fief{}, fmt.Errorf("%w: loosening the rule set", ErrApprovalNeeded)
	}
	return next, nil
}

// checkFor fails with ErrInvalidRuleSet unless r is a rule set in the currency of f's
// lease.
func (r *RuleSet) checkFor(f *Fief) error {
	if r.IsZero() || !r.Currency().Equal(f.Budget.Lease().Currency()) {
		return fmt.Errorf("%w: the fief needs one in its lease's currency", ErrInvalidRuleSet)
	}
	return nil
}
