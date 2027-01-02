package orchestration

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// ThesisHolds is what an agent says of its thesis in a review.
type ThesisHolds string

// The answers, a closed set.
const (
	ThesisHoldsYes    ThesisHolds = "yes"
	ThesisHoldsNo     ThesisHolds = "no"
	ThesisHoldsUnsure ThesisHolds = "unsure"
)

// The limits of a review. A text is counted in characters.
const (
	// MaxReviewTextRunes is how long any text of a review may be but a source.
	MaxReviewTextRunes = 500
	// MaxReviewSourceRunes is how long one source may be.
	MaxReviewSourceRunes = 300
	// MaxReviewChanges, MaxReviewSources (of one change), MaxReviewHoldings and
	// MaxReviewIntentions are how many of each a review may have.
	MaxReviewChanges    = 10
	MaxReviewSources    = 5
	MaxReviewHoldings   = 100
	MaxReviewIntentions = 10
	// MaxReviewRunes is how long all texts of a review may be together.
	MaxReviewRunes = 12000
)

const (
	isinLength     = 12
	maxSymbolRunes = 32
)

// Review is what a fief's agent writes about it in one wake (D-298). Every text is
// the agent's and untrusted: it is shown as text and never read as markup or as an
// instruction. A review changes nothing, and says nothing the core relies on.
type Review struct {
	// Holds says whether the thesis still holds, and Nearest which of its
	// invalidation conditions is nearest.
	Holds   ThesisHolds
	Nearest string
	// Changes are what changed since the last review.
	Changes []ReviewChange
	// Holdings are what the fief holds and why.
	Holdings []ReviewHolding
	// Intentions are what the agent intends next.
	Intentions []ReviewIntention
	// LooksAgain is when it expects to look again, zero when it doesn't know.
	LooksAgain kernel.Date
	// Proposal is the text the agent proposes for its thesis, nil when it proposes none (D-301).
	Proposal *ThesisProposal
}

// ThesisProposal is a text an agent proposes for its thesis, and why. It changes nothing:
// only the owner makes it the thesis's next version.
type ThesisProposal struct {
	Draft thesis.Draft
	Why   string
}

// same says whether two proposals say the same, none and none alike.
func (p *ThesisProposal) same(o *ThesisProposal) bool {
	if p == nil || o == nil {
		return p == o
	}
	return p.Why == o.Why && p.Draft.Statement == o.Draft.Statement && p.Draft.Horizon == o.Draft.Horizon &&
		slices.Equal(p.Draft.Instruments, o.Draft.Instruments) && slices.Equal(p.Draft.Invalidation, o.Draft.Invalidation) &&
		slices.Equal(p.Draft.Sources, o.Draft.Sources)
}

// ReviewChange is something that changed, and where the agent has it from.
type ReviewChange struct {
	Change  string
	Sources []string
}

// ReviewHolding is why the fief holds an instrument.
type ReviewHolding struct {
	ISIN, Symbol string
	Reason       string
}

// ReviewIntention is something the agent intends, and the price or condition it
// waits for.
type ReviewIntention struct {
	Intention string
	WaitsFor  string
}

var (
	// ErrInvalidReview reports a review that is over a limit or not of the shape. Each
	// case says which part (kernel.Refuse), and quotes nothing of it.
	ErrInvalidReview = &kernel.RefusalError{Text: "the review is invalid", Public: "The review wasn't one the contract allows, so it wasn't saved."}
	// ErrReviewWritten reports a second, different review of a wake.
	ErrReviewWritten = &kernel.RefusalError{Text: "the wake has a review", Public: "This wake has a review already, and a review is never written over."}
)

func invalidReview(format string, args ...any) error {
	text := fmt.Sprintf(format, args...)
	return fmt.Errorf("%w: %s", kernel.Refuse(ErrInvalidReview, kernel.PublicText("The review wasn't saved: "+text+".")), text)
}

// Check fails with ErrInvalidReview unless the review is within every limit. Its
// public text says which part isn't.
func (r *Review) Check() error {
	if r.Holds != ThesisHoldsYes && r.Holds != ThesisHoldsNo && r.Holds != ThesisHoldsUnsure {
		return invalidReview("whether the thesis holds is yes, no or unsure")
	}
	t := reviewTexts{}
	t.add("the nearest invalidation condition", r.Nearest, MaxReviewTextRunes)
	t.checkChanges(r.Changes)
	t.checkHoldings(r.Holdings)
	t.checkIntentions(r.Intentions)
	if t.err == nil && t.runes > MaxReviewRunes {
		return invalidReview("its texts together are longer than %d characters", MaxReviewRunes)
	}
	// A proposed thesis has limits of its own and isn't counted with the rest.
	t.checkProposal(r.Proposal)
	return t.err
}

// reviewTexts checks the texts of a review and counts their characters. It keeps
// the first error.
type reviewTexts struct {
	runes int
	err   error
}

// add checks the text that what names: not blank, at most limit characters, valid
// UTF-8 and without a character that isn't seen or that changes how others are.
func (t *reviewTexts) add(what, text string, limit int) {
	t.addText(what, text, limit, unshown)
}

// addLines checks a text as add does, but one that may have line breaks.
func (t *reviewTexts) addLines(what, text string, limit int) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	t.addText(what, text, limit, func(r rune) bool { return r != '\n' && unshown(r) })
}

func (t *reviewTexts) addText(what, text string, limit int, refused func(rune) bool) {
	if t.err != nil {
		return
	}
	switch n := utf8.RuneCountInString(text); {
	case !utf8.ValidString(text) || strings.IndexFunc(text, refused) >= 0:
		t.err = invalidReview("%s has a control or invisible character, such as a line break, or isn't UTF-8", what)
	case strings.TrimSpace(text) == "":
		t.err = invalidReview("%s is empty", what)
	case n > limit:
		t.err = invalidReview("%s is longer than %d characters", what, limit)
	default:
		t.runes += n
	}
}

// unshown says whether r is a control or format character, or separates lines or paragraphs.
// The format ones turn the direction of a text (U+202E) or can't be seen (U+200B, U+200D), so
// that a text would read as another than it is.
func unshown(r rune) bool { return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) }

// count checks that a list has at most limit items.
func (t *reviewTexts) count(what string, items, limit int) {
	if t.err == nil && items > limit {
		t.err = invalidReview("it has more than %d %s", limit, what)
	}
}

func (t *reviewTexts) checkChanges(changes []ReviewChange) {
	t.count("changes", len(changes), MaxReviewChanges)
	for i := range changes {
		c := &changes[i]
		t.add(fmt.Sprintf("change %d", i+1), c.Change, MaxReviewTextRunes)
		if t.err == nil && len(c.Sources) == 0 {
			t.err = invalidReview("change %d has no source", i+1)
		}
		t.count(fmt.Sprintf("sources of change %d", i+1), len(c.Sources), MaxReviewSources)
		for k, s := range c.Sources {
			t.add(fmt.Sprintf("source %d of change %d", k+1, i+1), s, MaxReviewSourceRunes)
		}
	}
}

func (t *reviewTexts) checkHoldings(holdings []ReviewHolding) {
	t.count("holdings", len(holdings), MaxReviewHoldings)
	for i := range holdings {
		h := &holdings[i]
		if t.err == nil && (len(h.ISIN) != isinLength || strings.IndexFunc(h.ISIN, notUpperAlnum) >= 0) {
			t.err = invalidReview("the ISIN of holding %d isn't 12 capital letters and digits", i+1)
		}
		t.add(fmt.Sprintf("the symbol of holding %d", i+1), h.Symbol, maxSymbolRunes)
		t.add(fmt.Sprintf("the reason of holding %d", i+1), h.Reason, MaxReviewTextRunes)
		if t.err == nil && slices.ContainsFunc(holdings[:i], func(o ReviewHolding) bool { return o.ISIN == h.ISIN && o.Symbol == h.Symbol }) {
			t.err = invalidReview("holding %d names an instrument that an earlier one names", i+1)
		}
	}
}

func notUpperAlnum(r rune) bool { return (r < 'A' || r > 'Z') && (r < '0' || r > '9') }

func (t *reviewTexts) checkIntentions(intentions []ReviewIntention) {
	t.count("intentions", len(intentions), MaxReviewIntentions)
	for i := range intentions {
		t.add(fmt.Sprintf("intention %d", i+1), intentions[i].Intention, MaxReviewTextRunes)
		t.add(fmt.Sprintf("what intention %d waits for", i+1), intentions[i].WaitsFor, MaxReviewTextRunes)
	}
}

// checkProposal checks the text an agent proposes for its thesis: each part's characters
// and length as it was sent, and then that the whole is a thesis as the owner could save it.
// Only a statement may have line breaks, as a thesis's own.
func (t *reviewTexts) checkProposal(p *ThesisProposal) {
	if p == nil {
		return
	}
	t.addLines("the proposed statement", p.Draft.Statement, thesis.MaxStatementRunes)
	t.checkItems("instrument", p.Draft.Instruments, thesis.MaxInstruments, thesis.MaxInstrumentRunes)
	t.checkItems("invalidation condition", p.Draft.Invalidation, thesis.MaxInvalidation, thesis.MaxInvalidationRunes)
	t.checkItems("source", p.Draft.Sources, thesis.MaxSources, thesis.MaxSourceRunes)
	t.add("why the thesis is proposed", p.Why, MaxReviewTextRunes)
	if t.err != nil {
		return
	}
	if _, err := thesis.New(&p.Draft); err != nil {
		t.err = invalidReview("the proposed thesis lacks its statement, horizon, instruments, invalidation conditions or sources, or names a lease size or an amount")
	}
}

// checkItems checks a list of a proposed thesis, whose items are each called what.
func (t *reviewTexts) checkItems(what string, items []string, limit, runes int) {
	t.count("proposed "+what+"s", len(items), limit)
	for i, item := range items {
		t.add(fmt.Sprintf("proposed %s %d", what, i+1), item, runes)
	}
}

// Same says whether two reviews say the same, an empty list and none alike.
func (r *Review) Same(o *Review) bool {
	return r.Holds == o.Holds && r.Nearest == o.Nearest && r.LooksAgain == o.LooksAgain &&
		slices.EqualFunc(r.Changes, o.Changes, func(a, b ReviewChange) bool {
			return a.Change == b.Change && slices.Equal(a.Sources, b.Sources)
		}) &&
		slices.Equal(r.Holdings, o.Holdings) && slices.Equal(r.Intentions, o.Intentions) && r.Proposal.same(o.Proposal)
}
