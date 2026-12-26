package fiefs

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrInvalidRuleSet reports a rule set with a parameter that is missing or out of
// range. None has a default: the owner sets every one (D-242).
var ErrInvalidRuleSet = errors.New("invalid rule set")

// Side is a side of the market a fief's agent may trade on (D-240).
type Side string

// The sides, a closed set.
const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// RuleSpec has the parameters of a rule set, for NewRuleSet to check. Each is
// required.
type RuleSpec struct {
	// Instruments are the instruments the agent may buy, at least one, each whole: its
	// ISIN and the symbol of one listing, as the fief's holdings name it. Another listing
	// of the same ISIN is another instrument. What the fief holds may be sold also when it
	// isn't among them.
	Instruments []ledger.Instrument
	// Sides are the sides it may trade on, at least one.
	Sides []Side
	// MaxNotional is the most one buy may be worth at its limit price, above zero. It
	// bounds each order alone: what all of them together may use is the lease's to bound.
	// A sale isn't bounded by it, so that all a fief holds can go in one order.
	MaxNotional kernel.Money
	// Expires is the first moment the agent's intents are no longer accepted, to the
	// second.
	Expires time.Time
	// BandPercent is how far from the latest quote a limit price may be, on either side,
	// in percent of the quote: above 0 and under 100 (D-243).
	BandPercent kernel.Decimal
	// MaxIntents is how many intents the agent may send in Window, at least one.
	MaxIntents int
	// Window is the rate limit's window, in whole seconds and at most MaxRateWindow.
	Window time.Duration
	// MinTurnover is the lowest average daily turnover of an instrument. Zero, in the
	// lease's currency, switches the rule off, which the owner has to say (D-273).
	MinTurnover kernel.Money
}

// RuleSet is what bounds the intents of a fief's agent: the fief's scope (D-240) and
// the parameters the owner set for its pre-trade rules (D-242). It never changes: another
// parameter makes another rule set. Limit orders only and no leverage have no parameter,
// so they hold for every fief. The zero RuleSet is none.
type RuleSet struct {
	spec RuleSpec
}

// NewRuleSet returns the rule set of s for a fief whose lease is in currency lease,
// which its amounts have to be in. It fails with ErrInvalidRuleSet for a parameter that
// is missing or out of range, naming it, and quotes no amount (GR-12).
func NewRuleSet(s *RuleSpec, lease kernel.Currency) (RuleSet, error) {
	checks := []struct {
		of  RuleParameter
		bad bool
	}{
		{ParameterInstruments, !distinct(s.Instruments, listable)},
		{ParameterSides, !distinct(s.Sides, func(side Side) bool { return side == SideBuy || side == SideSell })},
		{ParameterMaxNotional, !amountIn(s.MaxNotional, lease) || s.MaxNotional.Sign() <= 0},
		{ParameterExpires, !wholeSecond(s.Expires)},
		{ParameterBandPercent, !storable(s.BandPercent) || s.BandPercent.Sign() <= 0 || s.BandPercent.Cmp(hundred()) >= 0},
		{ParameterMaxIntents, s.MaxIntents < 1},
		{ParameterWindow, s.Window <= 0 || s.Window > MaxRateWindow || s.Window%time.Second != 0},
		{ParameterMinTurnover, !amountIn(s.MinTurnover, lease) || s.MinTurnover.Sign() < 0},
	}
	for _, c := range checks {
		if c.bad {
			return RuleSet{}, fmt.Errorf("%w: %s is missing or out of range", ErrInvalidRuleSet, c.of)
		}
	}
	return RuleSet{spec: s.ordered()}, nil
}

// distinct reports whether there is at least one of all, none twice and each one good.
func distinct[T comparable](all []T, good func(T) bool) bool {
	for i, v := range all {
		if !good(v) || slices.Contains(all[:i], v) {
			return false
		}
	}
	return len(all) > 0
}

// MaxRateWindow is the longest window of a rate limit. What an agent sent is kept for that
// long, so that a longer window holds at once for what was sent before it.
const MaxRateWindow = 7 * 24 * time.Hour

// maxSymbol is the longest symbol a rule set takes.
const maxSymbol = 64

// listable reports whether an instrument can be in a rule set: it has an ISIN and a
// symbol, and nothing in the symbol could be read as the end of it where instruments
// are listed one after another, as Canonical does. So the symbol is printable ASCII
// without a comma, and doesn't begin or end with a space.
func listable(in ledger.Instrument) bool {
	odd := func(r rune) bool { return r < ' ' || r > '~' || r == ',' }
	return in.Validate() == nil && len(in.Symbol) <= maxSymbol && !strings.ContainsFunc(in.Symbol, odd) && strings.TrimSpace(in.Symbol) == in.Symbol
}

// amountIn reports whether m is an amount in c that a store can keep.
func amountIn(m kernel.Money, c kernel.Currency) bool {
	return !c.IsZero() && m.Currency().Equal(c) && storable(m.Amount())
}

// storable reports whether the kernel reads d back once it is written.
func storable(d kernel.Decimal) bool { return len(d.String()) <= kernel.MaxDecimalBytes }

// lastYear is the last year a time is written with, in four digits.
const lastYear = 9999

// wholeSecond reports whether t is a time to the second that is written in four digits
// for its year.
func wholeSecond(t time.Time) bool {
	return !t.IsZero() && t.Nanosecond() == 0 && t.UTC().Year() >= 1 && t.UTC().Year() <= lastYear
}

// ordered returns a copy of s with its lists sorted and its time in UTC, so that two
// that say the same are the same.
func (s *RuleSpec) ordered() RuleSpec {
	out := *s
	out.Instruments = slices.SortedFunc(slices.Values(s.Instruments), func(a, b ledger.Instrument) int { return cmp.Compare(a.String(), b.String()) })
	out.Sides = slices.Sorted(slices.Values(s.Sides))
	out.Expires = s.Expires.UTC()
	return out
}

// Spec returns a copy of the rule set's parameters, its lists sorted.
func (r *RuleSet) Spec() RuleSpec { return r.spec.ordered() }

// IsZero reports whether r is no rule set.
func (r *RuleSet) IsZero() bool { return len(r.spec.Instruments) == 0 }

// Currency returns the currency of the rule set's amounts, the lease's.
func (r *RuleSet) Currency() kernel.Currency { return r.spec.MaxNotional.Currency() }

// RuleSetFormat names the encoding of Canonical.
const RuleSetFormat = "fiefs.rule-set.v1"

// Canonical returns the rule set as text, the same for two that say the same and
// different for any others. It is ASCII: the format's name and then every parameter, in
// the order of RuleParameters, each on a line of its own as "name=value" with a newline
// after it. Lists are sorted and separated by commas, an instrument is its ISIN, a slash
// and its symbol, a number has no trailing zeros, an
// amount is a number, a space and its currency, a time is RFC 3339 in UTC to the second,
// and the window is in seconds.
//
// An approval of the owner's covers it as part of a larger text: RuleChange says which.
func (r *RuleSet) Canonical() string {
	if r.IsZero() {
		return ""
	}
	var b strings.Builder
	b.WriteString(RuleSetFormat + "\n")
	values := r.values()
	for _, p := range RuleParameters() {
		b.WriteString(string(p) + "=" + values[p] + "\n")
	}
	return b.String()
}

// Equal reports whether r and o say the same.
func (r *RuleSet) Equal(o *RuleSet) bool { return r.Canonical() == o.Canonical() }

// values returns each parameter as Canonical writes it.
func (r *RuleSet) values() map[RuleParameter]string {
	s := &r.spec
	codes, sides := make([]string, 0, len(s.Instruments)), make([]string, 0, len(s.Sides))
	for _, i := range s.Instruments {
		codes = append(codes, i.String())
	}
	for _, side := range s.Sides {
		sides = append(sides, string(side))
	}
	return map[RuleParameter]string{
		ParameterInstruments: strings.Join(codes, ","),
		ParameterSides:       strings.Join(sides, ","),
		ParameterMaxNotional: amountText(s.MaxNotional),
		ParameterExpires:     s.Expires.Format(time.RFC3339),
		ParameterBandPercent: s.BandPercent.String(),
		ParameterMaxIntents:  strconv.Itoa(s.MaxIntents),
		ParameterWindow:      strconv.FormatInt(int64(s.Window/time.Second), 10),
		ParameterMinTurnover: amountText(s.MinTurnover),
	}
}

// amountText is m as Canonical writes it.
func amountText(m kernel.Money) string { return m.Amount().String() + " " + m.Currency().String() }
