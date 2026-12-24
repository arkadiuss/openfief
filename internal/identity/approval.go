package identity

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Errors about approvals (D-244). None quotes the content (GR-12).
var (
	// ErrInvalidApproval reports a request without a valid ID, kind, subject,
	// content or expiry, or a signature that lacks a part.
	ErrInvalidApproval = errors.New("invalid approval request")
	// ErrUnknownApprovalKind reports a kind nobody configured a lifetime for.
	ErrUnknownApprovalKind = errors.New("unknown kind of approval")
	// ErrApprovalExpired reports an approval request decided on, or an approval
	// used, at or after its expiry.
	ErrApprovalExpired = errors.New("the approval has expired")
	// ErrApprovalDecided reports a request that is no longer open: approved,
	// denied, superseded, withdrawn or used already.
	ErrApprovalDecided = errors.New("the approval request is no longer open")
	// ErrNotApproved reports a request used without the owner's approval in
	// force: still open, denied, superseded, withdrawn or used before.
	ErrNotApproved = errors.New("no approval of the owner is in force")
	// ErrApprovalMismatch reports an approval used for something else than what
	// the owner signed: another kind, subject or content.
	ErrApprovalMismatch = errors.New("the owner approved something else")
)

const (
	// MaxApprovalContent is the most bytes of content a request holds.
	MaxApprovalContent = 64 << 10
	// maxApprovalNameLen is the longest kind, and the longest content format.
	maxApprovalNameLen = 64
	// approvalShownV1 names the encoding of what a page showed the owner
	// (ShownDigest).
	approvalShownV1 = "openfief.approval.shown.v1"
)

// ApprovalID identifies an approval request, and the approval it becomes. It
// is not secret.
type ApprovalID string

// ApprovalKind says what sort of thing is approved, such as an order or a
// lease change. The consumer names its kinds; this package knows none.
type ApprovalKind string

// ApprovalContent is exactly what the owner approves, as the consumer encodes
// it: canonical bytes, so the same thing always has the same ones, and the
// versioned name of the encoding, such as "execution.intent.v1". The bytes are
// UTF-8 text without a character that hides, imitates a blank or commands others.
// Letters of a script written from right to left still turn the digits and signs
// next to them around: only a kind that asks for ApprovalTextUnicode may hold
// them, and its page isolates such text. An encoding that escapes characters, as
// JSON does, refuses the same ones itself: here the escape is only plain letters.
type ApprovalContent struct {
	Format string
	Bytes  []byte
}

// Hash returns the SHA-256 of the content's bytes.
func (c *ApprovalContent) Hash() [sha256.Size]byte { return sha256.Sum256(c.Bytes) }

// Equal reports whether c and d are the same bytes in the same format.
func (c *ApprovalContent) Equal(d *ApprovalContent) bool {
	return c.Format == d.Format && bytes.Equal(c.Bytes, d.Bytes)
}

// Validate returns nil when c names its format and holds 1 to
// MaxApprovalContent bytes of UTF-8 text that shows all it holds.
func (c *ApprovalContent) Validate() error {
	switch {
	case !isApprovalName(c.Format):
		return fmt.Errorf("%w: bad content format", ErrInvalidApproval)
	case len(c.Bytes) == 0 || len(c.Bytes) > MaxApprovalContent:
		return fmt.Errorf("%w: want 1 to %d bytes of content", ErrInvalidApproval, MaxApprovalContent)
	case !utf8.Valid(c.Bytes):
		return fmt.Errorf("%w: the content is not UTF-8 text", ErrInvalidApproval)
	case bytes.ContainsFunc(c.Bytes, misleads):
		return fmt.Errorf("%w: the content has a control or an invisible character", ErrInvalidApproval)
	case hasLongGap(c.Bytes):
		return fmt.Errorf("%w: the content has more than %d blanks or %d line breaks in a row", ErrInvalidApproval, maxBlanks, maxLineBreaks)
	case hasPiledMarks(c.Bytes):
		return fmt.Errorf("%w: the content has more than %d combining marks in a row", ErrInvalidApproval, maxMarks)
	}
	return nil
}

// ApprovalText is which characters the contents of a kind may hold.
type ApprovalText int

const (
	// ApprovalTextASCII is what a keyboard types: the visible ASCII characters,
	// the space, newline and tab. No letter of it looks like another script's, and
	// none turns the text around. It is what a kind has unless it says otherwise.
	ApprovalTextASCII ApprovalText = iota
	// ApprovalTextUnicode is everything ApprovalContent.Validate accepts, for a
	// kind that carries what a person or an agent wrote.
	ApprovalTextUnicode
)

// CheckText returns nil when c holds only what text allows.
func (c *ApprovalContent) CheckText(text ApprovalText) error {
	if text == ApprovalTextUnicode {
		return nil
	}
	if bytes.ContainsFunc(c.Bytes, func(r rune) bool { return r != '\n' && r != '\t' && (r < ' ' || r > '~') }) {
		return fmt.Errorf("%w: the content has a character that isn't ASCII", ErrInvalidApproval)
	}
	return nil
}

const (
	// maxBlanks and maxLineBreaks are how many spaces and tabs, and how many
	// newlines, a content may have in a row. More pushes what follows out of sight.
	maxBlanks     = 64
	maxLineBreaks = 3
	// maxMarks is how many combining marks a content may have in a row. No script
	// writes more on one letter, and a pile of them covers the lines around it.
	maxMarks = 4
)

// isOverlay reports whether r is a mark that strikes through the character before
// it, so that a 0 passes for a crossed one or a sign for another.
func isOverlay(r rune) bool {
	return r >= '\u0334' && r <= '\u0338' || r >= '\u20d2' && r <= '\u20d3' || r >= '\u20d8' && r <= '\u20da' ||
		r >= '\u20e5' && r <= '\u20e6' || r >= '\u20ea' && r <= '\u20eb'
}

// brailleBlank is the braille character without dots, which counts as a symbol.
const brailleBlank = '\u2800'

// misleads reports whether r can make a text show something else than it holds:
// it has no agreed look, as a control character but newline and tab, a format
// character, which every bidirectional override and zero-width character is, a
// line or paragraph separator, and a private or unassigned character; it shows as
// nothing, or as a blank that isn't the space; or it covers the one before.
func misleads(r rune) bool {
	switch r {
	case '\n', '\t', ' ':
		return false
	case brailleBlank:
		return true
	}
	return !unicode.IsGraphic(r) || isOverlay(r) || unicode.In(r, unicode.Zs, unicode.Me, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// hasLongGap reports whether text has more blanks or line breaks in a row than a
// content may, whichever way they are mixed.
func hasLongGap(text []byte) bool {
	blanks, breaks := 0, 0
	for _, b := range text {
		switch b {
		case ' ', '\t':
			blanks++
		case '\n':
			blanks, breaks = 0, breaks+1
		default:
			blanks, breaks = 0, 0
		}
		if blanks > maxBlanks || breaks > maxLineBreaks {
			return true
		}
	}
	return false
}

// hasPiledMarks reports whether text has more combining marks in a row than a
// content may.
func hasPiledMarks(text []byte) bool {
	marks := 0
	for _, r := range string(text) {
		if !unicode.In(r, unicode.Mn, unicode.Mc) {
			marks = 0
			continue
		}
		marks++
		if marks > maxMarks {
			return true
		}
	}
	return false
}

// ApprovalItem is what an approval is of: the kind, the record it is about by
// the consumer's ID, and the content.
type ApprovalItem struct {
	Kind    ApprovalKind
	Subject string
	Content ApprovalContent
}

// Validate returns nil when i names a kind and a record and has valid content.
func (i *ApprovalItem) Validate() error {
	if !isApprovalName(string(i.Kind)) {
		return fmt.Errorf("%w: bad kind", ErrInvalidApproval)
	}
	if !isPlainRecordID(i.Subject) {
		return fmt.Errorf("%w: the subject is a record's ID", ErrInvalidApproval)
	}
	return i.Content.Validate()
}

// isApprovalName reports whether s is 1 to 64 lowercase letters, digits, dots,
// underscores and hyphens, starting with a letter.
func isApprovalName(s string) bool {
	if s == "" || len(s) > maxApprovalNameLen || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !isLowerAlnum(r) && r != '.' && r != '_' && r != '-' })
}

// ApprovalLifetimes are the kinds of approval there are and how long a request
// of each lives at most. D-276 says how long each kind does; the consumers name
// their kinds, so nothing here has a default.
// Zero means that the consumer says when each request expires, as it does for
// an order, which lives until the trading session it would trade in closes.
type ApprovalLifetimes map[ApprovalKind]time.Duration

// Expiry returns when a request of kind made at now expires: after the kind's
// lifetime, or at until if the consumer names a time and that is earlier. It
// fails with ErrUnknownApprovalKind for a kind that isn't configured, and with
// ErrInvalidApproval when neither says a time after now.
func (l ApprovalLifetimes) Expiry(kind ApprovalKind, now, until time.Time) (time.Time, error) {
	life, ok := l[kind]
	if !ok {
		return time.Time{}, ErrUnknownApprovalKind
	}
	at := until
	if latest := now.Add(life); life > 0 && (at.IsZero() || latest.Before(at)) {
		at = latest
	}
	if !at.After(now) {
		return time.Time{}, fmt.Errorf("%w: it would expire at once", ErrInvalidApproval)
	}
	return at, nil
}

// ApprovalRequest asks the owner to approve one item (D-244). It never
// changes: another content is another request.
type ApprovalRequest struct {
	ID   ApprovalID
	Item ApprovalItem
	// RequestedAt and ExpiresAt are in whole microseconds, as stored.
	RequestedAt time.Time
	ExpiresAt   time.Time
}

// NewApprovalRequest returns the request id for item, made at now and expiring
// at expires.
func NewApprovalRequest(id ApprovalID, item *ApprovalItem, now, expires time.Time) (ApprovalRequest, error) {
	r := ApprovalRequest{
		ID: id, Item: *item, RequestedAt: now.UTC().Truncate(time.Microsecond), ExpiresAt: expires.UTC().Truncate(time.Microsecond),
	}
	r.Item.Content.Bytes = slices.Clone(item.Content.Bytes)
	if err := r.Validate(); err != nil {
		return ApprovalRequest{}, err
	}
	return r, nil
}

// Validate returns nil when r has an ID, a valid item and an expiry after it
// was made.
func (r *ApprovalRequest) Validate() error {
	if !isHexID(string(r.ID)) {
		return fmt.Errorf("%w: bad ID", ErrInvalidApproval)
	}
	if err := r.Item.Validate(); err != nil {
		return err
	}
	if r.RequestedAt.IsZero() || !r.ExpiresAt.After(r.RequestedAt) {
		return fmt.Errorf("%w: it expires before it is made", ErrInvalidApproval)
	}
	return nil
}

// ExpiredAt reports whether r has expired at now: its expiry is the first
// moment it is no longer good.
func (r *ApprovalRequest) ExpiredAt(now time.Time) bool { return !now.Before(r.ExpiresAt) }

// Covers reports whether r already asks for all that another request does: the
// same item, for no longer.
func (r *ApprovalRequest) Covers(other *ApprovalRequest) bool {
	return r.Item.Kind == other.Item.Kind && r.Item.Subject == other.Item.Subject && r.Item.Content.Equal(&other.Item.Content) &&
		!r.ExpiredAt(other.RequestedAt) && !r.ExpiresAt.After(other.ExpiresAt)
}

// ApprovalCursor is a place in a list of requests, which are ordered by expiry,
// then ID. The zero value is before the first.
type ApprovalCursor struct {
	ExpiresAt time.Time
	ID        ApprovalID
}

// Cursor returns r's place in a list of requests.
func (r *ApprovalRequest) Cursor() ApprovalCursor {
	return ApprovalCursor{ExpiresAt: r.ExpiresAt, ID: r.ID}
}

// Compare orders places as the list does.
func (c ApprovalCursor) Compare(other ApprovalCursor) int {
	return cmp.Or(c.ExpiresAt.Compare(other.ExpiresAt), cmp.Compare(c.ID, other.ID))
}

// Challenge returns the WebAuthn challenge the owner's passkey signs to approve
// r: the SHA-256 of the encoding's name, the request's ID, kind, subject,
// content format, content hash and times, and nonce, each written as its
// length in decimal, a colon and its bytes, so no two requests encode alike.
// So a signature is good for this request alone, whatever another one asks for,
// and nonce, random bytes the core makes each time a signing begins, makes it
// good for that signing alone.
func (r *ApprovalRequest) Challenge(nonce []byte) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	content := r.Item.Content.Hash()
	challenge, err := signingChallenge(approvalChallengeV1, nonce, []byte(r.ID), []byte(r.Item.Kind), []byte(r.Item.Subject),
		[]byte(r.Item.Content.Format), content[:], signedTime(r.RequestedAt), signedTime(r.ExpiresAt))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidApproval, err)
	}
	return challenge, nil
}

// ShownDigest returns what a page that shows the owner r, and nothing else,
// computes of what it shows: the SHA-256 of the encoding's name, the request's
// ID, kind, subject, the content format it rendered, the hash of the content's
// bytes and the expiry, each written as in Challenge. The page makes it itself
// (approval.proto), so one that shows another request, an older one, or a
// content it doesn't know how to render comes to another digest or has none.
func (r *ApprovalRequest) ShownDigest() [sha256.Size]byte {
	content := r.Item.Content.Hash()
	return hashParts([]byte(approvalShownV1), []byte(r.ID), []byte(r.Item.Kind), []byte(r.Item.Subject), []byte(r.Item.Content.Format),
		content[:], signedTime(r.ExpiresAt))
}

// ApprovalSignature is the evidence of an approval: the owner's passkey
// assertion with all that checking it again takes, without the browser and
// after the passkey is gone. It is good for the one approval it was given for,
// and accepted once.
type ApprovalSignature struct {
	// Nonce is the nonce of the challenge it answers.
	Nonce []byte
	// Origin is where the owner's browser signed.
	Origin Origin
	// CredentialID and PublicKey, a COSE key, are the passkey's as it was then.
	CredentialID []byte
	PublicKey    []byte
	// AuthenticatorData and ClientDataJSON are what Signature is over.
	AuthenticatorData []byte
	ClientDataJSON    []byte
	Signature         []byte
}

// Validate returns nil when no part of s is missing. It doesn't check the
// signature, which takes a WebAuthn library (identity/webauthn.VerifyApproval).
func (s *ApprovalSignature) Validate() error {
	if len(s.Nonce) != SigningNonceBytes || s.Origin.IsZero() {
		return fmt.Errorf("%w: a signature has a nonce and an origin", ErrInvalidApproval)
	}
	for _, part := range [][]byte{s.CredentialID, s.PublicKey, s.AuthenticatorData, s.ClientDataJSON, s.Signature} {
		if len(part) == 0 {
			return fmt.Errorf("%w: a signature lacks a part", ErrInvalidApproval)
		}
	}
	return nil
}

// ApprovalState is where an approval request is.
type ApprovalState string

// The states, a closed set.
const (
	// ApprovalOpen: it waits for the owner.
	ApprovalOpen ApprovalState = "open"
	// ApprovalApproved: the owner approved it, and it was not used yet.
	ApprovalApproved ApprovalState = "approved"
	// ApprovalDenied: the owner denied it.
	ApprovalDenied ApprovalState = "denied"
	// ApprovalUsed: what it approved was done. It can't be used again.
	ApprovalUsed ApprovalState = "used"
	// ApprovalExpired: its expiry came before it was used.
	ApprovalExpired ApprovalState = "expired"
	// ApprovalSuperseded: a later request of the same kind for the same
	// subject took its place.
	ApprovalSuperseded ApprovalState = "superseded"
	// ApprovalWithdrawn: the consumer no longer asks, such as for an intent a
	// kill released.
	ApprovalWithdrawn ApprovalState = "withdrawn"
	// ApprovalRefused: a rule denied it when the owner approved (Refuse).
	ApprovalRefused ApprovalState = "refused"
)

// ParseApprovalState parses a state as its constant spells it.
func ParseApprovalState(s string) (ApprovalState, error) {
	states := []ApprovalState{
		ApprovalOpen, ApprovalApproved, ApprovalDenied, ApprovalUsed, ApprovalExpired, ApprovalSuperseded, ApprovalWithdrawn, ApprovalRefused,
	}
	if i := slices.Index(states, ApprovalState(s)); i >= 0 {
		return states[i], nil
	}
	return "", fmt.Errorf("%w: unknown state", ErrInvalidApproval)
}

// Pending reports whether an approval in state s may still lead to what it
// asks for: it is open, or approved and not used.
func (s ApprovalState) Pending() bool { return s == ApprovalOpen || s == ApprovalApproved }

// Approval is a request with what became of it. It is a value: every step
// returns the next one.
type Approval struct {
	Request ApprovalRequest
	State   ApprovalState
	// DecidedAt is when the owner approved or denied it, in the session
	// DecidedIn; zero and empty while they did neither.
	DecidedAt time.Time
	DecidedIn SessionID
	// Signature is the owner's, once they approved it, whatever came later.
	Signature *ApprovalSignature
	// RefusedBy is the ID of the rule that refused it; empty otherwise.
	RefusedBy string
	// EndedAt is when it was used, expired, superseded, withdrawn or refused.
	EndedAt time.Time
}

// ApprovalSummary is an approval in a list: what it is of and where it is,
// without its content and its evidence.
type ApprovalSummary struct {
	ID          ApprovalID
	Kind        ApprovalKind
	Subject     string
	Format      string
	RequestedAt time.Time
	ExpiresAt   time.Time
	State       ApprovalState
	DecidedAt   time.Time
	RefusedBy   string
}

// Cursor returns s's place in a list of requests.
func (s *ApprovalSummary) Cursor() ApprovalCursor {
	return ApprovalCursor{ExpiresAt: s.ExpiresAt, ID: s.ID}
}

// Summary returns a as a list shows it.
func (a *Approval) Summary() ApprovalSummary {
	r := &a.Request
	return ApprovalSummary{
		ID: r.ID, Kind: r.Item.Kind, Subject: r.Item.Subject, Format: r.Item.Content.Format,
		RequestedAt: r.RequestedAt, ExpiresAt: r.ExpiresAt, State: a.State, DecidedAt: a.DecidedAt, RefusedBy: a.RefusedBy,
	}
}

// OpenApproval returns the approval of r waiting for the owner.
func OpenApproval(r *ApprovalRequest) Approval { return Approval{Request: *r, State: ApprovalOpen} }

// CheckOpen returns nil when the owner may decide on a at now; otherwise
// ErrApprovalDecided or ErrApprovalExpired.
func (a *Approval) CheckOpen(now time.Time) error {
	switch {
	case a.State == ApprovalExpired, a.State.Pending() && a.Request.ExpiredAt(now):
		return ErrApprovalExpired
	case a.State != ApprovalOpen:
		return ErrApprovalDecided
	}
	return nil
}

// Approve returns a approved at now in the session by with sig, which the
// caller verified.
func (a *Approval) Approve(now time.Time, by SessionID, sig *ApprovalSignature) (Approval, error) {
	if err := sig.Validate(); err != nil {
		return Approval{}, err
	}
	next, err := a.decide(ApprovalApproved, now, by)
	if err != nil {
		return Approval{}, err
	}
	next.Signature = sig
	return next, nil
}

// Deny returns a denied at now in the session by.
func (a *Approval) Deny(now time.Time, by SessionID) (Approval, error) {
	return a.decide(ApprovalDenied, now, by)
}

// Use returns a used at now for item, which must be exactly what the owner
// signed. It fails with ErrApprovalMismatch for anything else, ErrApprovalExpired
// from the expiry on, and ErrNotApproved unless the owner approved it and it was
// not used yet.
func (a *Approval) Use(now time.Time, item *ApprovalItem) (Approval, error) {
	signed := &a.Request.Item
	switch {
	case signed.Kind != item.Kind || signed.Subject != item.Subject || !signed.Content.Equal(&item.Content):
		return Approval{}, ErrApprovalMismatch
	case a.State == ApprovalExpired, a.State.Pending() && a.Request.ExpiredAt(now):
		return Approval{}, ErrApprovalExpired
	case a.State != ApprovalApproved || a.Signature == nil:
		return Approval{}, ErrNotApproved
	}
	return a.end(ApprovalUsed, now), nil
}

// Drop returns a ended at now as to, ApprovalSuperseded or ApprovalWithdrawn,
// or as expired when its expiry had come by then. It fails with
// ErrApprovalDecided when there is nothing left to end.
func (a *Approval) Drop(to ApprovalState, now time.Time) (Approval, error) {
	switch {
	case to != ApprovalSuperseded && to != ApprovalWithdrawn:
		return Approval{}, fmt.Errorf("%w: a request is superseded or withdrawn", ErrInvalidApproval)
	case !a.State.Pending():
		return Approval{}, ErrApprovalDecided
	case a.Request.ExpiredAt(now):
		return a.end(ApprovalExpired, now), nil
	}
	return a.end(to, now), nil
}

// Expire returns a expired, when it is pending and its expiry has come by now;
// otherwise it fails with ErrApprovalDecided.
func (a *Approval) Expire(now time.Time) (Approval, error) {
	if !a.State.Pending() || !a.Request.ExpiredAt(now) {
		return Approval{}, ErrApprovalDecided
	}
	return a.end(ApprovalExpired, now), nil
}

// decide returns a decided on as to at now in the session by.
func (a *Approval) decide(to ApprovalState, now time.Time, by SessionID) (Approval, error) {
	if err := a.CheckOpen(now); err != nil {
		return Approval{}, err
	}
	if !isHexID(string(by)) {
		return Approval{}, fmt.Errorf("%w: a decision names the owner's session", ErrInvalidApproval)
	}
	next := *a
	next.State, next.DecidedAt, next.DecidedIn = to, now.UTC(), by
	return next, nil
}

// end returns a in the final state to since now.
func (a *Approval) end(to ApprovalState, now time.Time) Approval {
	next := *a
	next.State, next.EndedAt = to, now.UTC()
	return next
}
