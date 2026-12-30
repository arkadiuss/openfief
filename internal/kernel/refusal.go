package kernel

import "slices"

// PublicText is what whoever made a call reads of an error: one or two plain
// sentences that say what wasn't done, why and what to do next. It is an
// error, so a Connect error can be made of it, and the only kind one is made
// of (docs/dev/code-organization.md, "Architecture tests"): an error that
// wraps others never reaches a page. It names no broker account number, and
// not whether something exists to someone who may not see it.
type PublicText string //nolint:errname // a text to show, and an error only so that Connect takes it

// What every context says of the failures they share.
//
//nolint:errname // texts to show (PublicText)
const (
	// TextNoSession answers a call without a valid session.
	TextNoSession PublicText = "Your session has ended, so nothing was changed. Sign in again."
	// TextNotOwner answers someone who may not make the change.
	TextNotOwner PublicText = "Only the owner can do this, so nothing was changed. Sign in as the owner."
	// TextFailed answers a failure nobody wrote a text for. It can't say
	// whether anything was saved.
	TextFailed PublicText = "Something went wrong in OpenFief, and this may not have been saved. Reload the page to check before you try again; the core's log names the failure."
)

// Error returns the text.
func (t PublicText) Error() string { return string(t) }

// PublicText returns the text itself.
func (t PublicText) PublicText() PublicText { return t }

// With returns the text followed by a reference, such as a request ID, that
// finds the failure in the log.
func (t PublicText) With(reference string) PublicText { return t + ": " + PublicText(reference) }

// RefusalError is a sentinel error of an expected failure, with the text
// whoever asked reads about it. Both texts are constants and name no value,
// which is why LogSafe may name the error.
type RefusalError struct {
	// Text is the error's own text, for the log and the command line.
	Text string
	// Public is what whoever asked reads.
	Public PublicText
}

// Error returns the error's own text, never the public one.
func (r *RefusalError) Error() string { return r.Text }

// toldError is an error given a public text for the case at hand (Refuse).
type toldError struct {
	cause  error
	public PublicText
}

// Refuse returns err with public as its public text, in place of any err
// wraps: for a text that knows more than the sentinel's, such as which field
// is wrong. The error's own text and chain stay as they are, so errors.Is and
// errors.As find what err wraps. A nil err stays nil.
func Refuse(err error, public PublicText) error {
	if err == nil {
		return nil
	}
	return &toldError{public: public, cause: err}
}

// Error returns the error's own text, never the public one.
func (t *toldError) Error() string { return t.cause.Error() }

// Unwrap returns the error Refuse was given.
func (t *toldError) Unwrap() error { return t.cause }

// PublicText returns what whoever asked reads.
func (t *toldError) PublicText() PublicText { return t.public }

// PublicTextOf returns what whoever made the call reads of err, never err's
// own text. The outermost text that knows the case wins: one Refuse gave, or
// an error type's own. Without one it is the text of the last sentinel in
// err's chain, since an error names its category before its reason ("%w: %w"),
// and TextFailed when nobody wrote a text for err.
func PublicTextOf(err error) PublicText { return PublicTextOr(err, TextFailed) }

// PublicTextOr is PublicTextOf with a general text of the caller's own, such
// as what a connector says of a file it can't read.
func PublicTextOr(err error, general PublicText) PublicText {
	if t := publicText(err); t != "" {
		return t
	}
	return general
}

// publicText returns err's public text, or "".
func publicText(err error) PublicText {
	sentinel := PublicText("")
	for next := []error{err}; len(next) > 0; {
		e := next[0]
		next = next[1:]
		if e == nil {
			continue
		}
		if r, ok := e.(*RefusalError); ok { //nolint:errorlint // the walk looks at one link at a time
			sentinel = r.Public
			continue
		}
		if said, ok := e.(interface{ PublicText() PublicText }); ok {
			return said.PublicText()
		}
		next = append(wrapped(e), next...)
	}
	return sentinel
}

// wrapped returns the errors err wraps itself, in their order.
func wrapped(err error) []error {
	switch w := err.(type) { //nolint:errorlint // one link of the chain, not a search
	case interface{ Unwrap() error }:
		return []error{w.Unwrap()}
	case interface{ Unwrap() []error }:
		return slices.Clone(w.Unwrap())
	}
	return nil
}
