package approvals

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The kind of approval of a looser rule set, and its content's format.
const (
	KindRuleChange   = "fief.rules"
	FormatRuleChange = "fief.rules.v1"
)

// The first lines of the texts of a rule set and of a change of one. The fiefs write
// both, and a content holds them unchanged.
const (
	RuleSetText    = "fiefs.rule-set.v1"
	RuleChangeText = "fiefs.rule-change.v1"
)

// RuleChange is a looser rule set of an active fief as the owner approves it, with the one
// it has and what the agent may do with it on its own.
type RuleChange struct {
	Fief    string `json:"fief"`
	Agent   string `json:"agent"`
	Sleeve  string `json:"sleeve"`
	Thesis  Thesis `json:"thesis"`
	Account string `json:"account"`
	Mode    string `json:"mode"`
	Rules   Rules  `json:"rules"`
}

// Rules are the texts of the rule set a fief has and of the change it gets.
type Rules struct {
	// Now is the text of the rule set in force (ReadRuleSet), empty for none.
	Now string `json:"now"`
	// Change is the text of the change (ReadRuleChange), empty for none.
	Change string `json:"change"`
}

// RuleSet is what the text of a rule set says.
type RuleSet struct {
	Instruments []Listed
	// Sides are buy, sell or both.
	Sides []string
	// MaxNotional is the most one order may be worth at its limit price.
	MaxNotional Amount
	// Expires is the first moment the agent's orders are no longer taken.
	Expires time.Time
	// BandPercent is how far a limit price may be from the latest quote, a percentage.
	BandPercent string
	// MaxIntents is how many orders the agent may send in Window.
	MaxIntents int
	Window     time.Duration
	// MinTurnover is the lowest average daily turnover of an instrument, zero for any.
	MinTurnover Amount
}

// Listed is one listing of an instrument, which a rule set names whole.
type Listed struct {
	ISIN, Symbol string
}

// ReadRuleSet reads the text of a rule set, and fails with ErrContent for any that the
// fiefs wouldn't write so.
func ReadRuleSet(text string) (RuleSet, error) {
	r := &lines{rest: text}
	r.must(r.next() == RuleSetText)
	out := RuleSet{
		Instruments: r.instruments("instruments"), Sides: r.sides("sides"), MaxNotional: r.amount("max_notional"), Expires: r.time("expires"),
		BandPercent: r.number("band_percent"), MaxIntents: r.count("max_intents"), Window: r.seconds("window_seconds"), MinTurnover: r.amount("min_turnover"),
	}
	r.must(r.rest == "")
	if r.bad {
		return RuleSet{}, fmt.Errorf("%w: a rule set isn't written as one", ErrContent)
	}
	return out, nil
}

// ReadRuleChange reads the text of a change of a rule set: the version of the one that the
// owner saw, zero for none, and the one there is to be.
func ReadRuleChange(text string) (int, RuleSet, error) {
	r := &lines{rest: text}
	r.must(r.next() == RuleChangeText)
	seen := r.count("seen")
	if r.bad {
		return 0, RuleSet{}, fmt.Errorf("%w: a change of a rule set isn't written as one", ErrContent)
	}
	to, err := ReadRuleSet(r.rest)
	return seen, to, err
}

// lines reads a text line by line, and keeps whether one wasn't as it has to be.
type lines struct {
	rest string
	bad  bool
}

func (l *lines) must(good bool) { l.bad = l.bad || !good }

// next returns the next line, which has to have an end.
func (l *lines) next() string {
	line, rest, ended := strings.Cut(l.rest, "\n")
	l.must(ended)
	l.rest = rest
	return line
}

// value returns the value on the next line, which has to be name's.
func (l *lines) value(name string) string {
	v, ok := strings.CutPrefix(l.next(), name+"=")
	l.must(ok)
	return v
}

func (l *lines) number(name string) string {
	v := l.value(name)
	l.must(checkNumber(v) == nil)
	return v
}

func (l *lines) amount(name string) Amount {
	number, currency, _ := strings.Cut(l.value(name), " ")
	a := Amount{Amount: number, Currency: currency}
	l.must(checkAmount(a) == nil)
	return a
}

// count reads a whole number that isn't below zero.
func (l *lines) count(name string) int {
	v := l.value(name)
	n, err := strconv.ParseInt(v, 10, 0)
	l.must(err == nil && n >= 0 && strconv.FormatInt(n, 10) == v)
	return int(n)
}

func (l *lines) time(name string) time.Time {
	v := l.value(name)
	t, err := time.Parse(time.RFC3339, v)
	l.must(err == nil && t.UTC().Format(time.RFC3339) == v)
	return t.UTC()
}

// seconds reads a time above zero in whole seconds.
func (l *lines) seconds(name string) time.Duration {
	n := l.count(name)
	l.must(n > 0 && n <= int(math.MaxInt64/time.Second))
	return time.Duration(n) * time.Second
}

// sides reads the sides, each once and in the order the fiefs have them in.
func (l *lines) sides(name string) []string {
	v := l.value(name)
	l.must(v == "buy" || v == "sell" || v == "buy,sell")
	return strings.Split(v, ",")
}

// instruments reads the instruments, each once and in the order the fiefs have them in.
func (l *lines) instruments(name string) []Listed {
	all := strings.Split(l.value(name), ",")
	out := make([]Listed, 0, len(all))
	for i, s := range all {
		isin, symbol, _ := strings.Cut(s, "/")
		l.must(kernel.IsRecordID(isin) && plainSymbol(symbol) && (i == 0 || all[i-1] < s))
		out = append(out, Listed{ISIN: isin, Symbol: symbol})
	}
	return out
}

// plainSymbol reports whether s is a symbol that shows whole: printable ASCII that doesn't
// begin or end with a space.
func plainSymbol(s string) bool {
	hidden := func(c rune) bool { return c < ' ' || c > '~' }
	return s != "" && strings.TrimSpace(s) == s && !strings.ContainsFunc(s, hidden)
}

func checkRuleSet(text string) error {
	_, err := ReadRuleSet(text)
	return err
}

// check fails with ErrContent unless each text of r is one, and there is a rule set the
// fief is to have.
func (r *Rules) check() error {
	if r.Now == "" && r.Change == "" {
		return fmt.Errorf("%w: it names no rule set", ErrContent)
	}
	if r.Now != "" {
		if err := checkRuleSet(r.Now); err != nil {
			return err
		}
	}
	if r.Change != "" {
		if _, _, err := ReadRuleChange(r.Change); err != nil {
			return err
		}
	}
	return nil
}

// check fails with ErrContent unless every part of c is well formed.
func (c *RuleChange) check() error {
	for _, s := range []string{c.Fief, c.Agent, c.Sleeve, c.Thesis.ID, c.Account, c.Mode} {
		if !kernel.IsRecordID(s) {
			return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
		}
	}
	if c.Rules.Change == "" {
		return fmt.Errorf("%w: it names no change", ErrContent)
	}
	if err := c.Rules.check(); err != nil {
		return err
	}
	return checkThesis(&c.Thesis)
}
