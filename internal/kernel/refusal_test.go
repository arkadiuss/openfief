package kernel_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

const (
	saysCategory = "The lot can't be right, so nothing was added. Check it."
	saysReason   = "The series doesn't exist, so nothing was added. Check it."
	saysCount    = "This account still has 3 transactions, so it can't be deleted."
)

var (
	errCategory error = &kernel.RefusalError{
		Text:   "invalid lot",
		Public: saysCategory,
	}
	errReason error = &kernel.RefusalError{
		Text:   "invalid series",
		Public: saysReason,
	}
	errPlain = errors.New("account acc-1: 1234.56 PLN at XX0000000001")
)

// countError is an error type with a public text of its own.
type countError struct{}

func (countError) Error() string                 { return "account acc-1 in use" }
func (countError) PublicText() kernel.PublicText { return saysCount }

func TestPublicTextOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want kernel.PublicText
	}{
		{"nobody wrote a text", errPlain, kernel.TextFailed},
		{"no error", nil, kernel.TextFailed},
		{"a sentinel", errCategory, saysCategory},
		{"a sentinel deep in a chain", fmt.Errorf("deleting: %w", fmt.Errorf("in one transaction: %w", errCategory)), saysCategory},
		{"the reason after its category", fmt.Errorf("%w: series: %w", errCategory, errReason), saysReason},
		{"a category whose reason has no text", fmt.Errorf("%w: %w", errCategory, errPlain), saysCategory},
		{"a text given to one case", kernel.Refuse(fmt.Errorf("%w: %w", errCategory, errReason), saysCount), saysCount},
		{"the outermost given text", kernel.Refuse(kernel.Refuse(errCategory, saysReason), saysCount), saysCount},
		{"an error type's own", fmt.Errorf("%w: deleting: %w", errCategory, countError{}), saysCount},
		{"joined errors", errors.Join(errPlain, errReason), saysReason},
		{"a public text itself", fmt.Errorf("asking: %w", kernel.PublicText(saysCount)), saysCount},
		{"the authorization model is down", fmt.Errorf("checking: %w", kernel.ErrAuthzUnavailable), "OpenFief can't check right now whether you may do this, so nothing was changed. Try again in a moment."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := kernel.PublicTextOf(tt.err); got != tt.want {
				t.Errorf("PublicTextOf = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRefuse(t *testing.T) {
	t.Parallel()
	err := kernel.Refuse(fmt.Errorf("adding: %w", errReason), saysCount)
	if !errors.Is(err, errReason) || err.Error() != "adding: invalid series" {
		t.Errorf("Refuse = %q, want the error's own text and chain", err)
	}
	if kernel.Refuse(nil, saysCount) != nil {
		t.Error("Refuse made an error of nil")
	}
	if got := kernel.PublicTextOr(errPlain, saysReason); got != saysReason {
		t.Errorf("PublicTextOr of an error without a text = %q, want the caller's", got)
	}
	if got := kernel.PublicTextOr(errCategory, saysReason); got != saysCategory {
		t.Errorf("PublicTextOr = %q, want the error's own", got)
	}
	if got, want := kernel.TextFailed.With("req-1"), kernel.TextFailed+": req-1"; got != want {
		t.Errorf("With = %q, want %q", got, want)
	}
}

func TestLogSafeNamesASentinelByItsFixedText(t *testing.T) {
	t.Parallel()
	if got := kernel.LogSafe(kernel.Refuse(fmt.Errorf("lot of 1234.56 PLN: %w", errReason), saysCount)); got != "invalid series" {
		t.Errorf("LogSafe = %q, want the sentinel's fixed text alone", got)
	}
	if got := kernel.LogSafe(kernel.Refuse(errPlain, saysCount)); got != "unclassified error of type *errors.errorString" {
		t.Errorf("LogSafe of an error with only a public text = %q", got)
	}
}
