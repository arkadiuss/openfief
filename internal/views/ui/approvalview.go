package ui

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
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
// Config.ApprovalViews; only NewApprovalView makes one. A request without a view can
// be denied and not approved.
type ApprovalView struct {
	kind, format, name string
	// read puts a content in words, and encodes what it read of it anew.
	read func(subject string, content []byte) (ApprovalWords, []byte, error)
}

// ApprovalCodec reads and writes the content of a kind in one format. T holds what
// the content says in fields of its own, never its bytes or text: a T with bytes, a
// json.RawMessage or an interface anywhere in it is refused.
type ApprovalCodec[T any] struct {
	// Decode reads a content; it keeps nothing of the slice.
	Decode func(content []byte) (T, error)
	// Encode writes a value in the one form the core accepts, as the context that
	// asks does (identity.ApprovalContent): with the same code where both can reach it.
	Encode func(value T) ([]byte, error)
}

// NewApprovalView returns the view of the kind in the content format, spelled here
// and not taken from a response: the core refuses a signature for another. name is
// what the owner calls the kind, such as "Lease change".
//
// words puts a decoded value about the record subject in words. It sees the value
// alone, and the page encodes that value anew: a content that is not those very bytes,
// because it says something twice, in another spelling or that T has no field for,
// can't be approved. So words can leave out only what T holds, and names every field
// of it. It fails for a value about another record than subject.
func NewApprovalView[T any](kind, format, name string, codec ApprovalCodec[T], words func(subject string, value T) (ApprovalWords, error)) ApprovalView {
	v := ApprovalView{kind: kind, format: format, name: name}
	if codec.Decode == nil || codec.Encode == nil || words == nil || !readWhole(reflect.TypeFor[T](), nil) {
		return v // approvalViewsOf refuses it
	}
	v.read = func(subject string, content []byte) (ApprovalWords, []byte, error) {
		buf := slices.Clone(content)
		value, err := codec.Decode(buf)
		if err != nil {
			return ApprovalWords{}, nil, fmt.Errorf("decoding the content: %w", err)
		}
		clear(buf) // a value that kept the bytes instead of reading them doesn't match
		again, err := codec.Encode(value)
		if err != nil {
			return ApprovalWords{}, nil, fmt.Errorf("encoding the content again: %w", err)
		}
		out, err := words(subject, value)
		if err != nil {
			return ApprovalWords{}, nil, fmt.Errorf("putting the content in words: %w", err)
		}
		return out, again, nil
	}
	return v
}

// readWhole reports whether a value of type t holds only what was read of a content:
// no bytes, such as a json.RawMessage, and nothing that may hold anything, such as an
// interface, in it, at any depth. What such a field holds would be encoded again as it
// came, so nobody would notice what the words leave out. seen are the types t is in.
func readWhole(t reflect.Type, seen []reflect.Type) bool {
	if slices.Contains(seen, t) {
		return true // a type in itself: its other parts decide
	}
	seen = append(slices.Clone(seen), t)
	switch t.Kind() { //nolint:exhaustive // the others are plain values
	case reflect.Interface, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return false
	case reflect.Slice, reflect.Array:
		return t.Elem().Kind() != reflect.Uint8 && readWhole(t.Elem(), seen)
	case reflect.Pointer:
		return readWhole(t.Elem(), seen)
	case reflect.Map:
		return readWhole(t.Key(), seen) && readWhole(t.Elem(), seen)
	case reflect.Struct:
		return fieldsReadWhole(t, seen)
	}
	return true
}

// fieldsReadWhole is readWhole for every field of the struct t.
func fieldsReadWhole(t reflect.Type, seen []reflect.Type) bool {
	for f := range t.Fields() {
		if !readWhole(f.Type, seen) {
			return false
		}
	}
	return true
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
	// Thesis is the version of a thesis whose text the owner decides on, if any: the page
	// shows that text, and offers no approval when it can't.
	Thesis *approvals.Thesis
	// WorthOf is the fief whose worth as it is now the page shows while the request is
	// open, empty for none (D-246).
	WorthOf string
	// written is the version of the thesis that an order was written under, if it is one: the
	// page says while the request is open whether the text changed since.
	written *writtenUnder
	// Instruments are those that an agent may trade once it is approved, if any: the page
	// says of each whether there is a price of it now (D-244).
	Instruments []approvals.Listed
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
		key := approvalFormat{v.kind, v.format}
		if _, twice := out[key]; twice || v.kind == "" || v.format == "" || v.read == nil || !ownWords(v.name) {
			return nil, fmt.Errorf("%w: kind %q, format %q", errBadApprovalView, v.kind, v.format)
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
// wrapping errUnreadableApproval, which says nothing of the content. A content that is
// not what its view reads of it, encoded anew, is unreadable.
func (s *server) readApproval(a *identityv1.Approval, content []byte) (ApprovalView, ApprovalWords, error) {
	v, known := s.approvalViews[approvalFormat{a.GetKind(), a.GetContentFormat()}]
	if !known || !utf8.Valid(content) || a.GetExpiresAt() == nil {
		return ApprovalView{}, ApprovalWords{}, errUnreadableApproval
	}
	words, again, err := v.readSafely(a.GetSubject(), content)
	if err != nil || !bytes.Equal(again, content) || !words.complete() {
		return v, ApprovalWords{}, errUnreadableApproval
	}
	return v, words, nil
}

// readSafely is read, with a panic as an error: a view that breaks on one request
// makes that one unreadable, and hides no other. What it says may quote the content.
func (v *ApprovalView) readSafely(subject string, content []byte) (ApprovalWords, []byte, error) {
	words, again, err := ApprovalWords{}, []byte(nil), errUnreadableApproval
	func() {
		defer func() {
			if recover() != nil {
				err = errUnreadableApproval
			}
		}()
		words, again, err = v.read(subject, content)
	}()
	return words, again, err
}

// shownDigest returns the digest of what the page shows of the request a, read by
// v, as approval.proto describes it (BeginApprovalRequest.shown_sha256): the core
// refuses to begin a signature for anything else.
func shownDigest(v *ApprovalView, a *identityv1.Approval, content []byte) [sha256.Size]byte {
	hash := sha256.Sum256(content)
	h := sha256.New()
	for _, part := range []string{
		"openfief.approval.shown.v1", a.GetId(), v.kind, a.GetSubject(), v.format, string(hash[:]),
		strconv.FormatInt(a.GetExpiresAt().AsTime().UnixMicro(), 10),
	} {
		h.Write([]byte(strconv.Itoa(len(part)) + ":" + part)) // a hash never fails
	}
	return [sha256.Size]byte(h.Sum(nil))
}
