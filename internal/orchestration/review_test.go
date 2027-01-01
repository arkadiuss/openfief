package orchestration_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// aReview returns a review that has one of everything.
func aReview(t *testing.T) orchestration.Review {
	t.Helper()
	return orchestration.Review{
		Holds:      orchestration.ThesisHoldsUnsure,
		Nearest:    "The margin falls.",
		Changes:    []orchestration.ReviewChange{{Change: "A close of 10 PLN.", Sources: []string{"daily closes"}}},
		Holdings:   []orchestration.ReviewHolding{{ISIN: "PL0000000011", Symbol: "AAA", Reason: "It fits."}},
		Intentions: []orchestration.ReviewIntention{{Intention: "Buy AAA.", WaitsFor: "10 PLN or less."}},
		LooksAgain: date(t, "2026-11-09"),
	}
}

func TestReviewCheck(t *testing.T) {
	t.Parallel()
	long := func(n int) string { return strings.Repeat("ż", n) }
	change := orchestration.ReviewChange{Change: "x", Sources: []string{"s"}}
	tests := []struct {
		name string
		edit func(r *orchestration.Review)
		// want is a part of the public text, empty for a review that is allowed.
		want string
	}{
		{name: "one of everything", edit: func(*orchestration.Review) {}},
		{name: "only what it has to have", edit: func(r *orchestration.Review) {
			*r = orchestration.Review{Holds: orchestration.ThesisHoldsNo, Nearest: "None."}
		}},
		{name: "no answer", edit: func(r *orchestration.Review) { r.Holds = "" }, want: "yes, no or unsure"},
		{name: "another answer", edit: func(r *orchestration.Review) { r.Holds = "maybe" }, want: "yes, no or unsure"},
		{name: "no condition", edit: func(r *orchestration.Review) { r.Nearest = " " }, want: "the nearest invalidation condition is empty"},
		{name: "the longest text", edit: func(r *orchestration.Review) { r.Nearest = long(500) }},
		{name: "a text too long", edit: func(r *orchestration.Review) { r.Nearest = long(501) }, want: "the nearest invalidation condition is longer than 500"},
		{name: "a line break", edit: func(r *orchestration.Review) { r.Changes[0].Change = "a\nb" }, want: "change 1 has a control or invisible character"},
		{name: "an escape", edit: func(r *orchestration.Review) { r.Holdings[0].Reason = "a\x1b[31m" }, want: "the reason of holding 1 has a control or invisible character"},
		{name: "a C1 control", edit: func(r *orchestration.Review) { r.Intentions[0].WaitsFor = "a\u0085" }, want: "what intention 1 waits for has a control or invisible"},
		{name: "a turned direction", edit: func(r *orchestration.Review) { r.Changes[0].Change = "a\u202eb" }, want: "change 1 has a control or invisible character"},
		{name: "an isolate", edit: func(r *orchestration.Review) { r.Holdings[0].Symbol = "A\u2066B" }, want: "the symbol of holding 1 has a control or invisible"},
		{name: "a zero-width space", edit: func(r *orchestration.Review) { r.Holdings[0].Reason = "a\u200bb" }, want: "the reason of holding 1 has a control or invisible"},
		{name: "a byte order mark", edit: func(r *orchestration.Review) { r.Changes[0].Sources = []string{"\ufeffa"} }, want: "source 1 of change 1 has a control or invisible"},
		{name: "a zero-width joiner", edit: func(r *orchestration.Review) { r.Nearest = "a\u200db" }, want: "the nearest invalidation condition has a control or invisible"},
		{name: "a line separator", edit: func(r *orchestration.Review) { r.Intentions[0].Intention = "a\u2028b" }, want: "intention 1 has a control or invisible"},
		{name: "not UTF-8", edit: func(r *orchestration.Review) { r.Intentions[0].Intention = "a\xff" }, want: "intention 1 has a control or invisible character, such as a line break, or isn't UTF-8"},
		{name: "a change without a source", edit: func(r *orchestration.Review) { r.Changes[0].Sources = nil }, want: "change 1 has no source"},
		{name: "a blank source", edit: func(r *orchestration.Review) { r.Changes[0].Sources = []string{""} }, want: "source 1 of change 1 is empty"},
		{name: "a source too long", edit: func(r *orchestration.Review) { r.Changes[0].Sources = []string{long(301)} }, want: "source 1 of change 1 is longer than 300"},
		{name: "too many sources", edit: func(r *orchestration.Review) { r.Changes[0].Sources = []string{"a", "b", "c", "d", "e", "f"} }, want: "more than 5 sources of change 1"},
		{name: "the most changes", edit: func(r *orchestration.Review) { r.Changes = repeated(change, 10) }},
		{name: "too many changes", edit: func(r *orchestration.Review) { r.Changes = repeated(change, 11) }, want: "more than 10 changes"},
		{name: "too many intentions", edit: func(r *orchestration.Review) {
			r.Intentions = repeated(r.Intentions[0], 11)
		}, want: "more than 10 intentions"},
		{name: "too many holdings", edit: func(r *orchestration.Review) { r.Holdings = manyHoldings(101) }, want: "more than 100 holdings"},
		{name: "an instrument twice", edit: func(r *orchestration.Review) { r.Holdings = append(r.Holdings, r.Holdings[0]) }, want: "holding 2 names an instrument that an earlier one names"},
		{name: "another listing of it", edit: func(r *orchestration.Review) {
			other := r.Holdings[0]
			other.Symbol = "BBB"
			r.Holdings = append(r.Holdings, other)
		}},
		{name: "no ISIN", edit: func(r *orchestration.Review) { r.Holdings[0].ISIN = "<b>" }, want: "the ISIN of holding 1"},
		{name: "a symbol too long", edit: func(r *orchestration.Review) { r.Holdings[0].Symbol = long(33) }, want: "the symbol of holding 1 is longer than 32"},
		{name: "too long together", edit: func(r *orchestration.Review) {
			r.Changes = repeated(orchestration.ReviewChange{Change: long(500), Sources: []string{long(300), long(300), long(300)}}, 10)
		}, want: "together are longer than 12000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := aReview(t)
			tt.edit(&r)
			checkRefused(t, r.Check(), tt.want)
		})
	}
}

// checkRefused checks that err is nil for no want, and else a refusal whose public
// text says want.
func checkRefused(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Fatalf("Check() = %v", err)
	case want == "":
	case !errors.Is(err, orchestration.ErrInvalidReview):
		t.Fatalf("Check() = %v, want ErrInvalidReview", err)
	default:
		if got := string(kernel.PublicTextOf(err)); !strings.Contains(got, want) {
			t.Errorf("the public text is %q, want it to say %q", got, want)
		}
	}
}

// manyHoldings returns n holdings of as many listings.
func manyHoldings(n int) []orchestration.ReviewHolding {
	out := make([]orchestration.ReviewHolding, n)
	for i := range out {
		out[i] = orchestration.ReviewHolding{ISIN: "PL0000000011", Symbol: "S" + strconv.Itoa(i), Reason: "x"}
	}
	return out
}

func repeated[T any](v T, n int) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestReviewSame(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit func(r *orchestration.Review)
		want bool
	}{
		{name: "itself", edit: func(*orchestration.Review) {}, want: true},
		{name: "another answer", edit: func(r *orchestration.Review) { r.Holds = orchestration.ThesisHoldsYes }},
		{name: "another condition", edit: func(r *orchestration.Review) { r.Nearest = "other" }},
		{name: "another change", edit: func(r *orchestration.Review) { r.Changes[0].Change = "other" }},
		{name: "another source", edit: func(r *orchestration.Review) { r.Changes[0].Sources[0] = "other" }},
		{name: "another holding", edit: func(r *orchestration.Review) { r.Holdings[0].Reason = "other" }},
		{name: "another intention", edit: func(r *orchestration.Review) { r.Intentions[0].WaitsFor = "other" }},
		{name: "another day", edit: func(r *orchestration.Review) { r.LooksAgain = kernel.Date{} }},
		{name: "one intention fewer", edit: func(r *orchestration.Review) { r.Intentions = nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, b := aReview(t), aReview(t)
			tt.edit(&b)
			if got := a.Same(&b); got != tt.want {
				t.Errorf("Same() = %v, want %v", got, tt.want)
			}
		})
	}
	t.Run("an empty list and none", func(t *testing.T) {
		t.Parallel()
		a := orchestration.Review{Changes: []orchestration.ReviewChange{}}
		if !a.Same(&orchestration.Review{}) {
			t.Error("Same() = false, want true")
		}
	})
}
