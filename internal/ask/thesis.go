package ask

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// With opinions on (D-225), the Ask box's model may suggest a thesis (D-229): a
// statement, its instruments, a horizon, the conditions that would invalidate
// it and its sources, and no lease size. The page shows it as a card the owner
// may save as a draft thesis. The checks here are the box's own, applied to
// what the model wrote before the page draws it; the core checks the draft again
// when it is saved (the thesis context's own rules, of which these are a copy
// that tools/askbench's tests keep in step), and a draft is only ever text: it
// has no agent, no fief and no lease.

// The horizons of a thesis suggestion, as the contract spells them.
const (
	HorizonLongTerm  = "long_term"
	HorizonShortTerm = "short_term"
)

// The limits of a thesis suggestion, in characters and items: the thesis
// context's own.
const (
	maxThesisStatementRunes    = 1000
	maxThesisInstruments       = 10
	maxThesisInstrumentRunes   = 60
	maxThesisInvalidation      = 8
	maxThesisInvalidationRunes = 300
	maxThesisSources           = 10
	maxThesisSourceRunes       = 200
)

// opinionsSchemaJSON is the JSON Schema of the structured answer with
// opinions on: answerSchemaJSON with the kind "thesis" and a thesis member
// that is empty for every other kind. It names no lease size or amount: the
// thesis has no field for one.
const opinionsSchemaJSON = `{"type":"object","properties":{` +
	`"kind":{"type":"string","enum":["answer","clarify","refuse","thesis"]},` +
	`"text":{"type":"string"},` +
	`"cards":{"type":"array","items":{"type":"string"}},` +
	`"candidates":{"type":"array","items":{"type":"string"}},` +
	`"thesis":{"type":"object","properties":{` +
	`"statement":{"type":"string"},` +
	`"instruments":{"type":"array","items":{"type":"string"}},` +
	`"horizon":{"type":"string","enum":["","long_term","short_term"]},` +
	`"invalidation":{"type":"array","items":{"type":"string"}},` +
	`"sources":{"type":"array","items":{"type":"string"}}},` +
	`"required":["statement","instruments","horizon","invalidation","sources"],"additionalProperties":false}},` +
	`"required":["kind","text","cards","candidates","thesis"],"additionalProperties":false}`

// checkThesis returns why a thesis answer is not valid, or nil. A "thesis"
// answer names at least one card it read and suggests a thesis the box accepts
// (Thesis.check) whose instruments the cards it read name; every
// other kind's thesis is dropped, since the page shows only a thesis answer's.
func (a *Reply) checkThesis(read []Card) error {
	if a.Kind != KindThesis {
		a.Thesis = nil
		return nil
	}
	if a.Thesis.empty() || len(a.Cards) == 0 {
		return errThesisMissing
	}
	a.Thesis.tidy()
	return a.Thesis.check(cardsText(read, true))
}

// Thesis is the thesis a model suggests, as it writes it.
type Thesis struct {
	Statement    string   `json:"statement"`
	Instruments  []string `json:"instruments"`
	Horizon      string   `json:"horizon"`
	Invalidation []string `json:"invalidation"`
	Sources      []string `json:"sources"`
}

// Why a thesis suggestion is not accepted. None quotes the reply (GR-12).
var (
	errThesisMissing    = errors.New("kind thesis needs thesis filled in, and cards naming the cards you read")
	errThesisFields     = errors.New("thesis needs a statement, 1 to 10 instruments, a horizon of long_term or short_term, 1 to 8 invalidation conditions and 1 to 10 sources, each within its length")
	errThesisInstrument = errors.New("thesis names an instrument that no card you read names")
	errThesisSize       = errors.New("a thesis holds no amount, lease size, share of the portfolio or order")
	errThesisText       = errors.New("thesis holds a control character")
)

// CheckThesis returns why t is not a thesis suggestion the box shows, or nil,
// given the cards the model read: the checks ParseReply makes, for a harness that
// grades by them. It leaves t as it is.
func CheckThesis(t *Thesis, read []Card) error {
	tidied := *t
	tidied.tidy()
	return tidied.check(cardsText(read, true))
}

// ThesisLimits are the most a thesis suggestion may hold: the statement's
// characters, and the items and each item's characters of its instruments,
// invalidation conditions and sources.
type ThesisLimits struct {
	StatementRunes                  int
	Instruments, InstrumentRunes    int
	Invalidation, InvalidationRunes int
	Sources, SourceRunes            int
}

// ThesisLimitsOf returns the limits the box holds a thesis suggestion to.
func ThesisLimitsOf() ThesisLimits {
	return ThesisLimits{
		StatementRunes: maxThesisStatementRunes, Instruments: maxThesisInstruments, InstrumentRunes: maxThesisInstrumentRunes,
		Invalidation: maxThesisInvalidation, InvalidationRunes: maxThesisInvalidationRunes, Sources: maxThesisSources, SourceRunes: maxThesisSourceRunes,
	}
}

// empty reports whether t holds nothing: what every kind but "thesis" carries.
func (t *Thesis) empty() bool {
	return t == nil || (strings.TrimSpace(t.Statement) == "" && t.Horizon == "" && len(t.Instruments) == 0 && len(t.Invalidation) == 0 && len(t.Sources) == 0)
}

// tidy trims the thesis's text and drops an item that is empty or an
// instrument a line before names, the way the thesis context tidies a draft.
func (t *Thesis) tidy() {
	t.Statement = strings.TrimSpace(t.Statement)
	t.Instruments = dedupeFold(tidyItems(t.Instruments))
	t.Invalidation = tidyItems(t.Invalidation)
	t.Sources = tidyItems(t.Sources)
}

// tidyItems trims each item, makes each run of white space one space and drops
// the empty ones.
func tidyItems(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.Join(strings.Fields(s), " "); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// dedupeFold drops an item that an earlier one equals without regard to case.
func dedupeFold(in []string) []string {
	var out []string
	for _, s := range in {
		if !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, s) }) {
			out = append(out, s)
		}
	}
	return out
}

// check returns why t is not a thesis the box shows, or nil: every field there
// and within its limit, a horizon of the two, no control character, no amount or
// lease size in any of its text, and every instrument one that the text of a
// card the model read names (cards, in lower case, joined).
func (t *Thesis) check(cards string) error {
	if t.fieldsOutside() {
		return errThesisFields
	}
	text := append(slices.Concat(t.Instruments, t.Invalidation, t.Sources), t.Statement)
	if slices.ContainsFunc(text, hasControlRune) {
		return errThesisText
	}
	if slices.ContainsFunc(text, ThesisMentionsSize) {
		return errThesisSize
	}
	for _, inst := range t.Instruments {
		if !strings.Contains(cards, strings.ToLower(inst)) {
			return errThesisInstrument
		}
	}
	return nil
}

// fieldsOutside reports whether a field of t is missing or beyond its limit: no
// statement or one too long, a horizon that is neither of the two, and a list with
// none, too many or an item too long.
func (t *Thesis) fieldsOutside() bool {
	return t.Statement == "" || utf8.RuneCountInString(t.Statement) > maxThesisStatementRunes ||
		(t.Horizon != HorizonLongTerm && t.Horizon != HorizonShortTerm) ||
		itemsOutside(t.Instruments, maxThesisInstruments, maxThesisInstrumentRunes) ||
		itemsOutside(t.Invalidation, maxThesisInvalidation, maxThesisInvalidationRunes) ||
		itemsOutside(t.Sources, maxThesisSources, maxThesisSourceRunes)
}

// itemsOutside reports whether a list has none, more than most, or an item longer
// than runes characters.
func itemsOutside(items []string, most, runes int) bool {
	return len(items) == 0 || len(items) > most || slices.ContainsFunc(items, func(s string) bool { return utf8.RuneCountInString(s) > runes })
}

// hasControlRune reports whether s holds a control character other than a line
// break.
func hasControlRune(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }) >= 0
}

// thesisSizePatterns are the patterns of what a lease's size looks like in words:
// the word "lease", a share of the portfolio, a sleeve or a budget, a position
// size, and an amount or a percentage that a verb of sizing (allocate, invest,
// put, stake, commit, spend, deploy) puts to work. A price or a figure of the
// company's own, such as "closed at 46.15 USD" or "grew 12%", is no lease size
// and passes. A function, not a variable: the domain holds no package-level
// state.
func thesisSizePatterns() []*regexp.Regexp {
	const unit = `(?:%|pln|zł|zl|eur|usd|gbp|chf|€|\$|£)`
	const verb = `\b(?:allocat\w+|invest(?:ing|s|ed)?|put(?:ting)?|stak(?:e|es|ing)|commit(?:s|ting)?|spend(?:ing)?|deploy(?:s|ing)?|przeznacz\w*|zainwestuj\w*|zaalokuj\w*)`
	return []*regexp.Regexp{
		regexp.MustCompile(`(?i)\blease[sd]?\b|\bdzier[żz]aw\w*`),
		regexp.MustCompile(`(?i)` + verb + `[^.;\n]{0,40}?\d[\d .,]*\s?` + unit),
		regexp.MustCompile(`(?i)` + verb + `[^.;\n]{0,40}?(?:€|\$|£)\s?\d`),
		regexp.MustCompile(`(?i)\d+(?:[.,]\d+)?\s?%\s+(?:of\s+)?(?:the\s+|your\s+|my\s+|our\s+)?(?:portfolio|sleeve|satellite|fief|lease|budget|pool|capital|net worth|portfel\w*)`),
		regexp.MustCompile(`(?i)\bposition size\b|\bwielko[śs][ćc] pozycji\b`),
	}
}

// ThesisMentionsSize reports whether s names a lease's size or an amount of
// money, which a thesis never holds (D-229).
func ThesisMentionsSize(s string) bool {
	return slices.ContainsFunc(thesisSizePatterns(), func(p *regexp.Regexp) bool { return p.MatchString(s) })
}

// cardsText is the text of cards in lower case, in which a name an answer
// gives must be found: their titles, texts and the labels and details of their
// rows, and the figures too when withFigures is set.
func cardsText(cards []Card, withFigures bool) string {
	var b strings.Builder
	for i := range cards {
		b.WriteString(strings.ToLower(cards[i].Title + "\n" + cards[i].Text))
		for _, row := range cards[i].Rows {
			b.WriteString("\n" + strings.ToLower(row.Label+"\n"+row.Detail))
			if withFigures {
				b.WriteString("\n" + strings.ToLower(row.Figure))
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
