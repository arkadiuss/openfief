package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// MaxItemsOfADay is how many things of one kind have an item of their own that somebody
// outside can make happen as often as they like, such as direct trades, for each account and
// day. The others of the day share one, so a flood doesn't bury the rest of the Inbox.
const MaxItemsOfADay = 10

// when returns where and when the trade was first seen.
func (t *OutsideTrade) when() (ledger.AccountID, time.Time) { return t.Account, t.First }

// when returns where and when the first of the reports came.
func (r *UnbookedReport) when() (ledger.AccountID, time.Time) { return r.Account, r.First }

func (t *OutsideTrade) filled() int { return t.Fills }

func (t *OutsideTrade) of() string { return t.Symbol }

func (r *UnbookedReport) filled() int { return r.Reports }

func (*UnbookedReport) of() string { return "" }

// dated is what happened on an account at a time.
type dated[T any] interface {
	*T

	when() (ledger.AccountID, time.Time)
	// filled returns how many fills, or reports, it stands for.
	filled() int
	// of returns the symbol it is of, empty when that isn't known.
	of() string
}

// theDay is an account and a day, in UTC.
type theDay struct {
	account ledger.AccountID
	day     string
}

// theRest are the things of a day that have no item of their own: how
// many, how many fills they have, and the symbols they are of, each once and the one that came
// first before the others.
type theRest struct {
	theDay

	more, fills int
	symbols     []string
	has         map[string]bool
}

// add counts one more thing among the rest.
func (r *theRest) add(fills int, symbol string) {
	r.more++
	r.fills += fills
	if symbol == "" || r.has[symbol] {
		return
	}
	if r.has == nil {
		r.has = map[string]bool{}
	}
	r.has[symbol] = true
	r.symbols = append(r.symbols, symbol)
}

// fewOfADay is the check of kind that gives an item of its own to each of what list returns that
// has one already, and to the first others of an account and day until it has MaxItemsOfADay.
// The others of the day share one. So a thing never loses its item to one that comes later.
func fewOfADay[T any, P dated[T]](kind attention.Kind, list func(context.Context) ([]T, error), say func(P) saying, sayRest func(*theRest) counted) Check {
	among := func(ctx context.Context, items []attention.Item) ([]attention.Condition, error) {
		found, err := list(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", kind, err)
		}
		slices.SortStableFunc(found, func(a, b T) int {
			inA, atA := P(&a).when()
			inB, atB := P(&b).when()
			return cmp.Or(cmp.Compare(inA, inB), atA.Compare(atB))
		})
		told := make(map[string]string, len(items))
		for i := range items {
			told[items[i].Subject] = items[i].Current().Detail
		}
		out := make([]saying, 0, len(found))
		for from := 0; from < len(found); {
			to := from + 1
			for to < len(found) && dayOf(P(&found[to])) == dayOf(P(&found[from])) {
				to++
			}
			out = append(out, sayDay(found[from:to], told, say, sayRest)...)
			from = to
		}
		return conditions(kind, out), nil
	}
	return Check{Kind: kind, Among: among, Find: func(ctx context.Context) ([]attention.Condition, error) { return among(ctx, nil) }}
}

// dayOf returns the account and the day of the thing.
func dayOf[T any, P dated[T]](of P) theDay {
	account, at := of.when()
	return theDay{account: account, day: at.UTC().Format(time.DateOnly)}
}

// sayDay says what the items say of the things of one account and day, oldest first, beside
// the items there are, told, by subject.
func sayDay[T any, P dated[T]](things []T, told map[string]string, say func(P) saying, sayRest func(*theRest) counted) []saying {
	out := make([]saying, 0, min(len(things), MaxItemsOfADay+1))
	var others []T
	for i := range things {
		said := say(&things[i])
		if _, has := told[said.about]; has {
			out = append(out, said)
		} else {
			others = append(others, things[i])
		}
	}
	own := min(max(0, MaxItemsOfADay-len(out)), len(others))
	for i := range others[:own] {
		out = append(out, say(&others[i]))
	}
	rest := theRest{theDay: dayOf(P(&things[0]))}
	for i := range others[own:] {
		rest.add(P(&others[own+i]).filled(), P(&others[own+i]).of())
	}
	before, has := told[rest.subject()]
	if rest.more == 0 && !has {
		return out
	}
	return append(out, saying{rest.subject(), sayRest(&rest).since(before)})
}

// subject names the account and the day.
func (r *theRest) subject() string { return subjectOf(r.account, "day", r.day) }

// counted is a text with counts in its first parentheses, which grow in steps, so that the owner
// is told of a flood a few times and not at each sweep.
type counted struct {
	before string
	counts []count
	after  string
}

// count is a number of what, which is one of it for 1. An each count is said as it is below
// firstStep, so that the owner is told of every one until there are many.
type count struct {
	n         int
	what, one string
	each      bool
}

// firstStep is the first number that is said, and by how much each next one is larger.
const firstStep = 10

// step returns the step n is on: 0, 1 for fewer than firstStep, or else the largest power of
// firstStep that n reaches.
func step(n int) int {
	if n <= 0 {
		return 0
	}
	out := 1
	for n/firstStep >= out {
		out *= firstStep
	}
	return out
}

func (c *count) String() string {
	switch s := c.at(); {
	case s == 0:
		return "no " + c.what
	case c.each && s == 1:
		return "1 " + c.one
	case c.each && s < firstStep:
		return fmt.Sprintf("%d %s", s, c.what)
	case s == 1:
		return fmt.Sprintf("fewer than %d %s", firstStep, c.what)
	default:
		return fmt.Sprintf("%d or more %s", s, c.what)
	}
}

// at returns the step the count is on: for an each count below firstStep, the count.
func (c *count) at() int {
	if c.each && c.n < firstStep {
		return max(0, c.n)
	}
	return step(c.n)
}

// saidStep is the step that a count's text is on, 0 for one it can't read.
func saidStep(said string) int {
	var n int
	if strings.HasPrefix(said, "fewer than ") {
		return 1
	}
	if _, err := fmt.Sscanf(said, "%d ", &n); err != nil {
		return 0
	}
	return n
}

// since returns the text to follow told, the item's last one, empty for none: told itself until
// a count reaches a higher step, and then the new one, in which no count is below what was told.
func (c counted) since(told string) string {
	_, rest, _ := strings.Cut(told, "(")
	inside, _, _ := strings.Cut(rest, ")")
	was := strings.Split(inside, ", ")
	grown := told == "" || len(was) != len(c.counts)
	texts := make([]string, len(c.counts))
	for i := range c.counts {
		if len(was) == len(c.counts) {
			grown = grown || c.counts[i].at() > saidStep(was[i])
			c.counts[i].n = max(c.counts[i].at(), saidStep(was[i]))
		}
		texts[i] = c.counts[i].String()
	}
	if !grown {
		return told
	}
	return c.before + "(" + strings.Join(texts, ", ") + ")" + c.after
}

// maxSymbolsInText is how many symbols the text of the rest names.
const maxSymbolsInText = 3

// named says which symbols the rest are of: the last that came first, so that a new one is
// always named, and how many more there are while the count of them is exact. It is empty when no symbol is known.
func (r *theRest) named() string {
	if len(r.symbols) == 0 {
		return ""
	}
	some := make([]string, 0, maxSymbolsInText)
	for _, s := range slices.Backward(r.symbols) {
		if len(some) == maxSymbolsInText {
			break
		}
		some = append(some, cut(s, maxNameInText/2)) //nolint:mnd // half as long, since there are more of them
	}
	out := ", the last for " + strings.Join(some, ", ")
	if more := len(r.symbols) - len(some); more > 0 && len(r.symbols) < firstStep { // else the count says it
		out += fmt.Sprintf(" and %d more", more)
	}
	return out
}

func sayMoreDirect(r *theRest) counted {
	return counted{
		"Somebody traded in this broker account directly, unusually often: beside the orders of " + r.day + " UTC with items of their own there are others ",
		[]count{{n: r.more, what: "orders"}, {n: r.fills, what: "fills"}, {n: len(r.symbols), what: "symbols", one: "symbol", each: true}},
		r.named() + ". If it wasn't you, act now: sign in at the broker, cancel what you don't know, change the password and call them. " +
			"What filled is booked outside any fief. If it was you, resolve this.",
	}
}

func sayMoreReports(r *theRest) counted {
	return counted{
		"The broker sent many reports that OpenFief can't book: beside those of " + r.day + " UTC with items of their own there are others ",
		[]count{{n: r.more, what: "names"}, {n: r.fills, what: "reports"}},
		", so the books may lack trades. Look in the broker's own history for what happened that day. " +
			"If the account's units or cash differ, another item says so. Then resolve this.",
	}
}
