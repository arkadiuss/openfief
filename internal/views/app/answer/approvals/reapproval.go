package approvals

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The kind of approval that makes a suspended fief active again, and its content's format.
const (
	KindReapproval   = "fief.reapprove"
	FormatReapproval = "fief.reapprove.v1"
)

// Reapproval is making a suspended fief active again as the owner approves it: which
// suspension they judged, what the fief is active again with and was suspended with, what
// it was worth when they were asked, and everything they settled by hand.
type Reapproval struct {
	Fief       string     `json:"fief"`
	Agent      string     `json:"agent"`
	Sleeve     string     `json:"sleeve"`
	Thesis     Thesis     `json:"thesis"`
	Account    string     `json:"account"`
	Suspension Suspension `json:"suspension"`
	Lease      Amount     `json:"lease"`
	Was        Autonomy   `json:"was"`
	To         Autonomy   `json:"to"`
	Worth      Worth      `json:"worth"`
	// TopUp is nil for none.
	TopUp              *Amount        `json:"topUp"`
	RestoreExitReserve bool           `json:"restoreExitReserve"`
	Rules              Rules          `json:"rules"`
	SettledOrders      []SettledOrder `json:"settledOrders"`
	AnsweredFills      []AnsweredFill `json:"answeredFills"`
}

// Suspension says which suspension of the fief it is: why, the number of the fief's last
// change, how many breaches and confirmed differences with the broker it had, which of
// those still stand, and how many kills ever reached it.
type Suspension struct {
	Cause       string `json:"cause"`
	Change      int64  `json:"fiefChange"`
	Breaches    int    `json:"breaches"`
	Differences int    `json:"differences"`
	// Compared is when the latest complete comparison with the broker began, in UTC as
	// RFC 3339 to the second, and empty when there never was one.
	Compared string `json:"comparedAt"`
	// Standing are the confirmed differences that this comparison still found.
	Standing []Difference `json:"standingDifferences"`
	Kills    int          `json:"kills"`
}

// Difference is one thing in which the books and the broker differ.
type Difference struct {
	// Kind is one of DifferenceKinds.
	Kind string `json:"kind"`
	// Intent, Order and Symbol are quoted (Quote). Intent and Order name an order, and
	// quote nothing for what the account holds.
	Intent string `json:"intentQuoted"`
	Order  string `json:"orderQuoted"`
	ISIN   string `json:"isin"`
	Symbol string `json:"symbolQuoted"`
	// Currency is empty for a difference in units.
	Currency string `json:"currency"`
	// Short is how much less the broker has than the books, below zero for more, and empty
	// when no amount says what differs.
	Short string `json:"brokerHasLess"`
	// Units and Limit are those of the order as it was sent, when the order itself differs,
	// and empty and nil otherwise.
	Units string  `json:"orderUnits"`
	Limit *Amount `json:"orderLimit"`
}

// DifferenceKinds returns the kinds of difference that a fief can have, as the execution
// context names them.
func DifferenceKinds() []string {
	return []string{
		"unreported_fill", "missing_fill", "unreported_end", "overbooked", "unknown_order", "still_open", "other_terms", "duplicate_order",
		"missing_units", "missing_cash",
	}
}

// Autonomy is a fief's mode with its three settings.
type Autonomy struct {
	Mode  string `json:"mode"`
	Gains string `json:"gains"`
	// Ceiling is nil for a fief whose gains don't compound.
	Ceiling *Amount `json:"ceiling"`
	// DrawdownLimit is a percentage.
	DrawdownLimit string `json:"drawdownLimitPercent"`
}

// Worth is what a fief was worth by the prices there were when the owner was asked.
type Worth struct {
	// Oldest is the day of the oldest of those prices, as YYYY-MM-DD, and empty for a fief
	// that held nothing.
	Oldest string `json:"oldestPrice"`
	Peak   Amount `json:"peak"`
	Value  Amount `json:"value"`
	// Fall is how far the value was below the peak, a percentage.
	Fall string `json:"fallPercent"`
}

// SettledOrder is an order that the owner settled by hand.
type SettledOrder struct {
	// Intent and Symbol are quoted (Quote).
	Intent string `json:"intentQuoted"`
	Side   string `json:"side"`
	ISIN   string `json:"isin"`
	Symbol string `json:"symbolQuoted"`
	Units  string `json:"units"`
	Filled string `json:"filledUnits"`
	Limit  Amount `json:"limit"`
}

// AnsweredFill is a fill that the owner said isn't the fief's, as a broker reported it.
type AnsweredFill struct {
	// Fill, Order, Account and Symbol are quoted (Quote).
	Fill    string `json:"fillQuoted"`
	Order   string `json:"orderQuoted"`
	Account string `json:"accountQuoted"`
	// Side is empty when the report named none, and ISIN when it named no instrument.
	Side   string `json:"side"`
	ISIN   string `json:"isin"`
	Symbol string `json:"symbolQuoted"`
	Units  string `json:"units"`
	Price  Amount `json:"price"`
}

// Quote returns text that an agent or a broker chose in the one form a content has it in:
// in quotation marks, with whatever isn't a printable ASCII character written as an
// escape. So it ends where it seems to, and hides nothing.
func Quote(s string) string { return strconv.QuoteToASCII(s) }

// Unquote returns the text that Quote was given, or fails with ErrContent for anything
// Quote doesn't write.
func Unquote(s string) (string, error) {
	out, err := strconv.Unquote(s)
	if err != nil || Quote(out) != s {
		return "", fmt.Errorf("%w: a text isn't quoted", ErrContent)
	}
	return out, nil
}

// check fails with ErrContent unless every part of r is well formed.
func (r *Reapproval) check() error {
	texts := []string{r.Fief, r.Agent, r.Sleeve, r.Thesis.ID, r.Account, r.Suspension.Cause, r.Was.Mode, r.Was.Gains, r.To.Mode, r.To.Gains}
	if slices.ContainsFunc(texts, func(s string) bool { return !kernel.IsRecordID(s) }) {
		return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
	}
	if err := errors.Join(r.Suspension.check(), r.Rules.check()); err != nil {
		return err
	}
	if day := r.Worth.Oldest; day != "" {
		if d, err := kernel.ParseDate(day); err != nil || d.String() != day {
			return fmt.Errorf("%w: a day is not written as one", ErrContent)
		}
	}
	settledAmounts, settledNumbers, err := r.settled()
	if err != nil {
		return err
	}
	amounts := given(&r.Lease, r.Was.Ceiling, r.To.Ceiling, &r.Worth.Peak, &r.Worth.Value, r.TopUp)
	return checkNumbers(append(amounts, settledAmounts...), append(settledNumbers, r.Was.DrawdownLimit, r.To.DrawdownLimit, r.Worth.Fall), &r.Thesis)
}

// check fails with ErrContent unless s names a suspension and each difference is one.
func (s *Suspension) check() error {
	// One form for no difference.
	if s.Change < 1 || s.Breaches < 0 || s.Differences < 0 || s.Kills < 0 || s.Standing == nil {
		return fmt.Errorf("%w: it names no suspension", ErrContent)
	}
	if err := s.checkCompared(); err != nil {
		return err
	}
	for i := range s.Standing {
		if err := s.Standing[i].check(); err != nil {
			return err
		}
	}
	return nil
}

// checkCompared fails with ErrContent unless Compared is a time in its one form, or empty with
// no difference: without a comparison none was found.
func (s *Suspension) checkCompared() error {
	if s.Compared == "" {
		if len(s.Standing) > 0 {
			return fmt.Errorf("%w: a difference without a comparison", ErrContent)
		}
		return nil
	}
	if at, err := time.Parse(time.RFC3339, s.Compared); err != nil || at.UTC().Format(time.RFC3339) != s.Compared {
		return fmt.Errorf("%w: a time is not written as one", ErrContent)
	}
	return nil
}

func (d *Difference) check() error {
	if !slices.Contains(DifferenceKinds(), d.Kind) {
		return fmt.Errorf("%w: an unknown kind of difference", ErrContent)
	}
	if d.Currency != "" {
		if _, err := kernel.ParseCurrency(d.Currency); err != nil {
			return fmt.Errorf("%w: a difference in no currency", ErrContent)
		}
	}
	if err := checkTraded("", d.ISIN, d.Intent, d.Order, d.Symbol); err != nil {
		return err
	}
	if (d.Units == "") != (d.Limit == nil) {
		return fmt.Errorf("%w: an order with half its terms", ErrContent)
	}
	if d.Limit != nil {
		if err := checkAmount(*d.Limit); err != nil {
			return err
		}
	}
	return errors.Join(checkIfAny(d.Short), checkIfAny(d.Units))
}

// checkIfAny is checkNumber for a number that is empty when there is none, and never zero.
func checkIfAny(s string) error {
	if s == "" {
		return nil
	}
	if s == "0" {
		return fmt.Errorf("%w: a number that says nothing", ErrContent)
	}
	return checkNumber(s)
}

// settled checks the texts of what was settled by hand and returns its amounts and numbers.
func (r *Reapproval) settled() ([]Amount, []string, error) {
	// One form for none.
	if r.SettledOrders == nil || r.AnsweredFills == nil {
		return nil, nil, fmt.Errorf("%w: it doesn't say what was settled by hand", ErrContent)
	}
	var (
		amounts = make([]Amount, 0, len(r.SettledOrders)+len(r.AnsweredFills))
		numbers = make([]string, 0, 2*len(r.SettledOrders)+len(r.AnsweredFills))
	)
	for i := range r.SettledOrders {
		o := &r.SettledOrders[i]
		if err := checkTraded(o.Side, o.ISIN, o.Symbol, o.Intent); err != nil {
			return nil, nil, err
		}
		if o.Side == "" || o.ISIN == "" {
			return nil, nil, fmt.Errorf("%w: an order names no side or no instrument", ErrContent)
		}
		amounts, numbers = append(amounts, o.Limit), append(numbers, o.Units, o.Filled)
	}
	for i := range r.AnsweredFills {
		f := &r.AnsweredFills[i]
		if err := checkTraded(f.Side, f.ISIN, f.Symbol, f.Fill, f.Order, f.Account); err != nil {
			return nil, nil, err
		}
		amounts, numbers = append(amounts, f.Price), append(numbers, f.Units)
	}
	return amounts, numbers, nil
}

// checkTraded fails with ErrContent unless the side and the ISIN are ones or empty, and
// each of quoted is.
func checkTraded(side, isin string, quoted ...string) error {
	if side != "" && side != "buy" && side != "sell" {
		return fmt.Errorf("%w: an unknown side", ErrContent)
	}
	if isin != "" && !kernel.IsRecordID(isin) {
		return fmt.Errorf("%w: no ISIN", ErrContent)
	}
	for _, q := range quoted {
		if _, err := Unquote(q); err != nil {
			return err
		}
	}
	return nil
}

// checkNumbers checks each of the amounts and the numbers, and the thesis.
func checkNumbers(amounts []Amount, numbers []string, t *Thesis) error {
	for _, a := range amounts {
		if err := checkAmount(a); err != nil {
			return err
		}
	}
	for _, n := range numbers {
		if err := checkNumber(n); err != nil {
			return err
		}
	}
	return checkThesis(t)
}
