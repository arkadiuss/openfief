package ui

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

var (
	// errBadApprovalView reports an ApprovalView that lacks a part, or a second one
	// for the same kind and format.
	errBadApprovalView = errors.New("ui: bad approval view")
	// errUnreadableApproval reports a request this UI can't put in words, so it
	// offers no way to approve it.
	errUnreadableApproval = errors.New("this UI can't show every part of the request")
)

// ApprovalView puts the requests of one kind of approval, in one format of its
// content, in words (D-244). Each kind the core asks for registers one in
// Config.ApprovalViews. A request without one can be denied and not approved.
type ApprovalView struct {
	// Kind and Format are the kind and the content format it reads, spelled here and
	// not taken from a response: the core refuses a signature for another.
	Kind, Format string
	// Name is what the owner calls the kind, such as "Lease change".
	Name string
	// Read puts the content of a request about the record subject in words. It fails
	// for a content that has any part the words leave out, such as a field it doesn't
	// know, and for one about another record than subject.
	Read func(subject string, content []byte) (ApprovalWords, error)
}

// ApprovalWords is a request in words. Asks, Does and the facts' labels are the
// view's own, in printable ASCII: a text somebody else wrote goes in About or a
// fact's value, which the page sets apart.
type ApprovalWords struct {
	// Asks says in a sentence what is asked.
	Asks string
	// About names the record it is about, such as the fief.
	About string
	// Facts are every part of the content.
	Facts []ApprovalFact
	// Does says what approving does.
	Does string
}

// ApprovalFact is one part of a content: what it is, and its value.
type ApprovalFact struct{ Label, Value string }

// approvalFormat is a kind and a content format.
type approvalFormat struct{ kind, format string }

// approvalViewsOf returns views by what each reads, or an error wrapping
// errBadApprovalView.
func approvalViewsOf(views []ApprovalView) (map[approvalFormat]ApprovalView, error) {
	out := make(map[approvalFormat]ApprovalView, len(views))
	for _, v := range views {
		key := approvalFormat{v.Kind, v.Format}
		if _, twice := out[key]; twice || v.Kind == "" || v.Format == "" || v.Read == nil || !ownWords(v.Name) {
			return nil, fmt.Errorf("%w: kind %q, format %q", errBadApprovalView, v.Kind, v.Format)
		}
		out[key] = v
	}
	return out, nil
}

// ownWords reports whether s is a text of the page's own: not empty, in printable
// ASCII, which can't turn the text around it or hide.
func ownWords(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < ' ' || r > '~' })
}

// complete reports whether w says what is asked and what approving does.
func (w *ApprovalWords) complete() bool {
	return ownWords(w.Asks) && ownWords(w.Does) && w.About != "" && len(w.Facts) > 0 &&
		!slices.ContainsFunc(w.Facts, func(f ApprovalFact) bool { return !ownWords(f.Label) })
}

// readApproval returns the view of a request and its content in words, or an error
// wrapping errUnreadableApproval, which says nothing of the content.
func (s *server) readApproval(a *identityv1.Approval, content []byte) (ApprovalView, ApprovalWords, error) {
	v, known := s.approvalViews[approvalFormat{a.GetKind(), a.GetContentFormat()}]
	if !known || !utf8.Valid(content) || a.GetExpiresAt() == nil {
		return ApprovalView{}, ApprovalWords{}, errUnreadableApproval
	}
	words, err := v.Read(a.GetSubject(), slices.Clone(content))
	if err != nil || !words.complete() {
		return v, ApprovalWords{}, errUnreadableApproval
	}
	return v, words, nil
}

// shownDigest returns the digest of what the page shows of the request a, read by
// v, as approval.proto describes it (BeginApprovalRequest.shown_sha256): the core
// refuses to begin a signature for anything else.
func shownDigest(v *ApprovalView, a *identityv1.Approval, content []byte) [sha256.Size]byte {
	hash := sha256.Sum256(content)
	h := sha256.New()
	for _, part := range []string{
		"openfief.approval.shown.v1", a.GetId(), v.Kind, a.GetSubject(), v.Format, string(hash[:]),
		strconv.FormatInt(a.GetExpiresAt().AsTime().UnixMicro(), 10),
	} {
		h.Write([]byte(strconv.Itoa(len(part)) + ":" + part)) // a hash never fails
	}
	return [sha256.Size]byte(h.Sum(nil))
}
