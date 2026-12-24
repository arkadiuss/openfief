package identity_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
)

// Synthetic approvals: IDs and contents that name nothing real.
const (
	approvalID      = identity.ApprovalID("00112233445566aa")
	approvalOther   = identity.ApprovalID("00112233445566bb")
	approvalSession = identity.SessionID("8899aabbccddeeff")
	approvalKind    = identity.ApprovalKind("test.change")
)

func approvalStart() time.Time { return time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC) }

func approvalItem() identity.ApprovalItem {
	return identity.ApprovalItem{
		Kind: approvalKind, Subject: "subject-1",
		Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(`{"to":"b"}`)},
	}
}

func approvalNonce() []byte { return bytes.Repeat([]byte{7}, identity.SigningNonceBytes) }

// approvalRequest returns a request that expires an hour after approvalStart,
// changed by edit.
func approvalRequest(t *testing.T, edit func(*identity.ApprovalRequest)) identity.ApprovalRequest {
	t.Helper()
	item := approvalItem()
	r, err := identity.NewApprovalRequest(approvalID, &item, approvalStart(), approvalStart().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewApprovalRequest: %v", err)
	}
	if edit != nil {
		edit(&r)
	}
	return r
}

func approvalSignature(t *testing.T) *identity.ApprovalSignature {
	t.Helper()
	origin, err := identity.ParseOrigin("http://localhost:8080")
	if err != nil {
		t.Fatalf("ParseOrigin: %v", err)
	}
	part := []byte{1}
	return &identity.ApprovalSignature{
		Nonce: approvalNonce(), Origin: origin, CredentialID: part, PublicKey: part,
		AuthenticatorData: part, ClientDataJSON: part, Signature: part,
	}
}

// TestNewApprovalRequest checks what a request must have, and that it keeps
// its own copy of the content, in whole microseconds.
func TestNewApprovalRequest(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit func(id *identity.ApprovalID, item *identity.ApprovalItem, expires *time.Time)
		ok   bool
	}{
		{name: "valid", edit: func(*identity.ApprovalID, *identity.ApprovalItem, *time.Time) {}, ok: true},
		{name: "the most content", ok: true, edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) {
			i.Content.Bytes = bytes.Repeat([]byte("a"), identity.MaxApprovalContent)
		}},
		{name: "too much content", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) {
			i.Content.Bytes = bytes.Repeat([]byte("a"), identity.MaxApprovalContent+1)
		}},
		{name: "no content", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) { i.Content.Bytes = nil }},
		{name: "a line and a tab", ok: true, edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) {
			i.Content.Bytes = []byte("{\n\t\"to\": \"zażółć\"}")
		}},
		{name: "content that isn't text", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) {
			i.Content.Bytes = []byte{0xff}
		}},
		{name: "no format", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) { i.Content.Format = "" }},
		{name: "no kind", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) { i.Kind = "" }},
		{name: "a kind in capitals", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) { i.Kind = "Order" }},
		{name: "a kind too long", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) {
			i.Kind = identity.ApprovalKind(strings.Repeat("a", 65))
		}},
		{name: "a subject with a space", edit: func(_ *identity.ApprovalID, i *identity.ApprovalItem, _ *time.Time) { i.Subject = "a b" }},
		{name: "no ID", edit: func(id *identity.ApprovalID, _ *identity.ApprovalItem, _ *time.Time) { *id = "" }},
		{name: "expiring as it is made", edit: func(_ *identity.ApprovalID, _ *identity.ApprovalItem, e *time.Time) { *e = approvalStart() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id, item, expires := approvalID, approvalItem(), approvalStart().Add(time.Hour)
			tt.edit(&id, &item, &expires)
			_, err := identity.NewApprovalRequest(id, &item, approvalStart(), expires)
			if tt.ok != (err == nil) || (err != nil && !errors.Is(err, identity.ErrInvalidApproval)) {
				t.Errorf("NewApprovalRequest = %v, want ok %t", err, tt.ok)
			}
		})
	}
	item := approvalItem()
	r, err := identity.NewApprovalRequest(approvalID, &item, approvalStart().Add(1500), approvalStart().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewApprovalRequest: %v", err)
	}
	item.Content.Bytes[0] = 'X'
	if r.Item.Content.Bytes[0] == 'X' {
		t.Error("the request shares the caller's content")
	}
	if want := approvalStart().Add(time.Microsecond); !r.RequestedAt.Equal(want) {
		t.Errorf("requested at %s, want %s", r.RequestedAt, want)
	}
}

// TestApprovalChallengeBindsEverything checks that a change to any part of a
// request, or to the nonce, changes what the passkey signs, that text can't
// move from one part to the next, and that the encoding stays as it is.
func TestApprovalChallengeBindsEverything(t *testing.T) {
	t.Parallel()
	base := approvalRequest(t, nil)
	want, err := base.Challenge(approvalNonce())
	if err != nil {
		t.Fatalf("Challenge: %v", err)
	}
	// Approvals already signed must keep verifying: this value never changes.
	const golden = "3391163d123b0de518fc14e00806fb019c6be708c27c1d744667eacc4dad3207"
	if got := hex.EncodeToString(want); got != golden {
		t.Errorf("challenge = %s, want %s", got, golden)
	}
	edits := map[string]func(*identity.ApprovalRequest){
		"ID":      func(r *identity.ApprovalRequest) { r.ID = approvalOther },
		"kind":    func(r *identity.ApprovalRequest) { r.Item.Kind = "test.other" },
		"subject": func(r *identity.ApprovalRequest) { r.Item.Subject = "subject-2" },
		"format":  func(r *identity.ApprovalRequest) { r.Item.Content.Format = "test.change.v2" },
		"content": func(r *identity.ApprovalRequest) { r.Item.Content.Bytes = []byte(`{"to":"c"}`) },
		"made":    func(r *identity.ApprovalRequest) { r.RequestedAt = r.RequestedAt.Add(time.Microsecond) },
		"expiry":  func(r *identity.ApprovalRequest) { r.ExpiresAt = r.ExpiresAt.Add(time.Microsecond) },
		"shifted": func(r *identity.ApprovalRequest) { r.Item.Kind, r.Item.Subject = "test.changes", "ubject-1" },
	}
	for name, edit := range edits {
		r := approvalRequest(t, edit)
		got, challengeErr := r.Challenge(approvalNonce())
		if challengeErr != nil || bytes.Equal(got, want) {
			t.Errorf("another %s: challenge %x, %v; want another challenge", name, got, challengeErr)
		}
	}
	other := approvalNonce()
	other[0]++
	if got, nonceErr := base.Challenge(other); nonceErr != nil || bytes.Equal(got, want) {
		t.Errorf("another nonce: challenge %x, %v; want another challenge", got, nonceErr)
	}
	if _, nonceErr := base.Challenge(other[1:]); !errors.Is(nonceErr, identity.ErrInvalidApproval) {
		t.Errorf("a short nonce = %v, want %v", nonceErr, identity.ErrInvalidApproval)
	}
}

// TestShownDigestBindsWhatIsShown checks the digest a page makes of what it
// shows against one computed outside this code, as approval.proto describes it,
// and that showing another part, or rendering another format, changes it.
func TestShownDigestBindsWhatIsShown(t *testing.T) {
	t.Parallel()
	base := approvalRequest(t, nil)
	want := base.ShownDigest()
	const golden = "d8f392524c19bd556274d9e5a0d049be2b739520c608144ee48f8b0e4533e4ad"
	if got := hex.EncodeToString(want[:]); got != golden {
		t.Errorf("digest = %s, want %s", got, golden)
	}
	for name, edit := range map[string]func(*identity.ApprovalRequest){
		"ID":      func(r *identity.ApprovalRequest) { r.ID = approvalOther },
		"kind":    func(r *identity.ApprovalRequest) { r.Item.Kind = "test.other" },
		"subject": func(r *identity.ApprovalRequest) { r.Item.Subject = "subject-2" },
		"format":  func(r *identity.ApprovalRequest) { r.Item.Content.Format = "test.change.v2" },
		"content": func(r *identity.ApprovalRequest) { r.Item.Content.Bytes = []byte(`{"to":"c"}`) },
		"expiry":  func(r *identity.ApprovalRequest) { r.ExpiresAt = r.ExpiresAt.Add(time.Microsecond) },
		"shifted": func(r *identity.ApprovalRequest) { r.Item.Kind, r.Item.Subject = "test.changes", "ubject-1" },
	} {
		if r := approvalRequest(t, edit); r.ShownDigest() == want {
			t.Errorf("another %s has the same digest", name)
		}
	}
}

// TestApprovalExpiry checks when a request expires: after its kind's lifetime
// or at the consumer's own time, the earlier of the two.
func TestApprovalExpiry(t *testing.T) {
	t.Parallel()
	lifetimes := identity.ApprovalLifetimes{"test.fixed": time.Hour, "test.told": 0}
	now := approvalStart()
	tests := []struct {
		name    string
		kind    identity.ApprovalKind
		until   time.Time
		want    time.Time
		wantErr error
	}{
		{name: "the kind's lifetime", kind: "test.fixed", want: now.Add(time.Hour)},
		{name: "an earlier time of the consumer", kind: "test.fixed", until: now.Add(time.Minute), want: now.Add(time.Minute)},
		{name: "a later time of the consumer", kind: "test.fixed", until: now.Add(2 * time.Hour), want: now.Add(time.Hour)},
		{name: "only the consumer's time", kind: "test.told", until: now.Add(9 * time.Hour), want: now.Add(9 * time.Hour)},
		{name: "nobody says", kind: "test.told", wantErr: identity.ErrInvalidApproval},
		{name: "now", kind: "test.fixed", until: now, wantErr: identity.ErrInvalidApproval},
		{name: "an unknown kind", kind: "test.unknown", until: now.Add(time.Hour), wantErr: identity.ErrUnknownApprovalKind},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := lifetimes.Expiry(tt.kind, now, tt.until)
			if !errors.Is(err, tt.wantErr) || !got.Equal(tt.want) {
				t.Errorf("Expiry = %s, %v; want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// approvalIn returns the approval of approvalRequest in state.
func approvalIn(t *testing.T, state identity.ApprovalState) identity.Approval {
	t.Helper()
	r := approvalRequest(t, nil)
	a := identity.OpenApproval(&r)
	a.State = state
	switch state {
	case identity.ApprovalOpen:
	case identity.ApprovalDenied, identity.ApprovalExpired, identity.ApprovalSuperseded, identity.ApprovalWithdrawn, identity.ApprovalRefused:
	case identity.ApprovalApproved, identity.ApprovalUsed:
		a.Signature = approvalSignature(t)
	}
	return a
}

// stepResult is the state a step leads to, or the error it fails with.
type stepResult struct {
	to  identity.ApprovalState
	err error
}

// TestApprovalSteps checks every step from every state, just before the
// expiry and at it: the owner decides only on an open request, only an
// approved one is used, once, and at its expiry neither is possible.
func TestApprovalSteps(t *testing.T) {
	t.Parallel()
	item := approvalItem()
	steps := map[string]func(*identity.Approval, time.Time) (identity.Approval, error){
		"approve": func(a *identity.Approval, now time.Time) (identity.Approval, error) {
			return a.Approve(now, approvalSession, approvalSignature(t))
		},
		"deny": func(a *identity.Approval, now time.Time) (identity.Approval, error) {
			return a.Deny(now, approvalSession)
		},
		"use":    func(a *identity.Approval, now time.Time) (identity.Approval, error) { return a.Use(now, &item) },
		"expire": func(a *identity.Approval, now time.Time) (identity.Approval, error) { return a.Expire(now) },
		"supersede": func(a *identity.Approval, now time.Time) (identity.Approval, error) {
			return a.Drop(identity.ApprovalSuperseded, now)
		},
		"withdraw": func(a *identity.Approval, now time.Time) (identity.Approval, error) {
			return a.Drop(identity.ApprovalWithdrawn, now)
		},
	}
	const (
		open, approved, denied = identity.ApprovalOpen, identity.ApprovalApproved, identity.ApprovalDenied
		used, expired          = identity.ApprovalUsed, identity.ApprovalExpired
		superseded, withdrawn  = identity.ApprovalSuperseded, identity.ApprovalWithdrawn
		refused                = identity.ApprovalRefused
	)
	decided, late, unapproved := identity.ErrApprovalDecided, identity.ErrApprovalExpired, identity.ErrNotApproved
	// What a step gives just before the expiry and at it, by the state before.
	tests := []struct {
		step   string
		from   []identity.ApprovalState
		before stepResult
		at     stepResult
	}{
		{"approve", []identity.ApprovalState{open}, stepResult{to: approved}, stepResult{err: late}},
		{"approve", []identity.ApprovalState{approved}, stepResult{err: decided}, stepResult{err: late}},
		{"approve", []identity.ApprovalState{denied, used, superseded, withdrawn, refused}, stepResult{err: decided}, stepResult{err: decided}},
		{"approve", []identity.ApprovalState{expired}, stepResult{err: late}, stepResult{err: late}},
		{"deny", []identity.ApprovalState{open}, stepResult{to: denied}, stepResult{err: late}},
		{"deny", []identity.ApprovalState{approved}, stepResult{err: decided}, stepResult{err: late}},
		{"deny", []identity.ApprovalState{denied, used, superseded, withdrawn, refused}, stepResult{err: decided}, stepResult{err: decided}},
		{"use", []identity.ApprovalState{approved}, stepResult{to: used}, stepResult{err: late}},
		{"use", []identity.ApprovalState{open}, stepResult{err: unapproved}, stepResult{err: late}},
		{"use", []identity.ApprovalState{denied, used, superseded, withdrawn, refused}, stepResult{err: unapproved}, stepResult{err: unapproved}},
		{"use", []identity.ApprovalState{expired}, stepResult{err: late}, stepResult{err: late}},
		{"expire", []identity.ApprovalState{open, approved}, stepResult{err: decided}, stepResult{to: expired}},
		{"expire", []identity.ApprovalState{denied, used, expired, superseded, withdrawn, refused}, stepResult{err: decided}, stepResult{err: decided}},
		{"supersede", []identity.ApprovalState{open, approved}, stepResult{to: superseded}, stepResult{to: expired}},
		{"supersede", []identity.ApprovalState{denied, used, expired, superseded, withdrawn, refused}, stepResult{err: decided}, stepResult{err: decided}},
		{"withdraw", []identity.ApprovalState{open, approved}, stepResult{to: withdrawn}, stepResult{to: expired}},
		{"withdraw", []identity.ApprovalState{denied, used, expired, superseded, withdrawn, refused}, stepResult{err: decided}, stepResult{err: decided}},
	}
	expiry := approvalStart().Add(time.Hour)
	for _, tt := range tests {
		for _, from := range tt.from {
			for when, c := range map[time.Time]stepResult{expiry.Add(-time.Microsecond): tt.before, expiry: tt.at} {
				a := approvalIn(t, from)
				got, err := steps[tt.step](&a, when)
				if got.State != c.to || !errors.Is(err, c.err) {
					t.Errorf("%s from %s at %s = %q, %v; want %q, %v", tt.step, from, when, got.State, err, c.to, c.err)
				}
				if a.State != from {
					t.Errorf("%s changed the approval it was given", tt.step)
				}
			}
		}
	}
}

// TestApprovalRecordsTheDecision checks what a decided and a used approval say.
func TestApprovalRecordsTheDecision(t *testing.T) {
	t.Parallel()
	a, item, sig := approvalIn(t, identity.ApprovalOpen), approvalItem(), approvalSignature(t)
	decided, ended := approvalStart().Add(time.Minute), approvalStart().Add(2*time.Minute)
	approved, err := a.Approve(decided, approvalSession, sig)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	used, err := approved.Use(ended, &item)
	if err != nil {
		t.Fatalf("Use: %v", err)
	}
	want := identity.Approval{
		Request: a.Request, State: identity.ApprovalUsed, DecidedAt: decided, DecidedIn: approvalSession, Signature: sig, EndedAt: ended,
	}
	if diff := cmp.Diff(want, used, cmp.AllowUnexported(identity.Origin{})); diff != "" {
		t.Errorf("the approval used (-want +got):\n%s", diff)
	}
}

// TestApprovalStepsRefuseBadArguments checks a decision in no session, an end
// that is none, and an approval whose evidence is missing.
func TestApprovalStepsRefuseBadArguments(t *testing.T) {
	t.Parallel()
	a, item := approvalIn(t, identity.ApprovalOpen), approvalItem()
	if _, err := a.Deny(approvalStart(), ""); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("Deny in no session = %v, want %v", err, identity.ErrInvalidApproval)
	}
	if _, err := a.Drop(identity.ApprovalUsed, approvalStart()); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("Drop as used = %v, want %v", err, identity.ErrInvalidApproval)
	}
	unsigned := approvalIn(t, identity.ApprovalApproved)
	unsigned.Signature = nil
	if _, err := unsigned.Use(approvalStart(), &item); !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("Use without a signature = %v, want %v", err, identity.ErrNotApproved)
	}
}

// TestApprovalUsedOnlyForWhatWasSigned checks that an approval is of one kind,
// subject and content: anything else is refused.
func TestApprovalUsedOnlyForWhatWasSigned(t *testing.T) {
	t.Parallel()
	edits := map[string]func(*identity.ApprovalItem){
		"kind":    func(i *identity.ApprovalItem) { i.Kind = "test.other" },
		"subject": func(i *identity.ApprovalItem) { i.Subject = "subject-2" },
		"format":  func(i *identity.ApprovalItem) { i.Content.Format = "test.change.v2" },
		"content": func(i *identity.ApprovalItem) { i.Content.Bytes = []byte(`{"to":"c"}`) },
	}
	for name, edit := range edits {
		a, item := approvalIn(t, identity.ApprovalApproved), approvalItem()
		edit(&item)
		if _, err := a.Use(approvalStart(), &item); !errors.Is(err, identity.ErrApprovalMismatch) {
			t.Errorf("Use for another %s = %v, want %v", name, err, identity.ErrApprovalMismatch)
		}
	}
}

// TestApprovalSignatureNeedsEveryPart checks that evidence with a part missing
// approves nothing.
func TestApprovalSignatureNeedsEveryPart(t *testing.T) {
	t.Parallel()
	edits := map[string]func(*identity.ApprovalSignature){
		"nonce":              func(s *identity.ApprovalSignature) { s.Nonce = s.Nonce[1:] },
		"origin":             func(s *identity.ApprovalSignature) { s.Origin = identity.Origin{} },
		"credential ID":      func(s *identity.ApprovalSignature) { s.CredentialID = nil },
		"public key":         func(s *identity.ApprovalSignature) { s.PublicKey = nil },
		"authenticator data": func(s *identity.ApprovalSignature) { s.AuthenticatorData = nil },
		"client data":        func(s *identity.ApprovalSignature) { s.ClientDataJSON = nil },
		"signature":          func(s *identity.ApprovalSignature) { s.Signature = nil },
	}
	for name, edit := range edits {
		a, sig := approvalIn(t, identity.ApprovalOpen), approvalSignature(t)
		edit(sig)
		if _, err := a.Approve(approvalStart(), approvalSession, sig); !errors.Is(err, identity.ErrInvalidApproval) {
			t.Errorf("Approve without the %s = %v, want %v", name, err, identity.ErrInvalidApproval)
		}
	}
}

// TestContentThatMisleads checks that no content holds a character that hides
// or reorders others on the page the owner reads.
func TestContentThatMisleads(t *testing.T) {
	t.Parallel()
	for name, r := range map[string]rune{
		"a null": 0, "a carriage return": '\r', "an escape": 0x1b, "a backspace": '\b', "delete": 0x7f, "a C1 control": 0x85,
		"a right-to-left override": 0x202e, "a left-to-right embedding": 0x202a, "a pop": 0x202c, "an isolate": 0x2066, "its end": 0x2069,
		"a right-to-left mark": 0x200f, "an Arabic letter mark": 0x061c,
		"a zero-width space": 0x200b, "a zero-width joiner": 0x200d, "a word joiner": 0x2060, "a byte order mark": 0xfeff, "a soft hyphen": 0xad,
		"a private character": 0xe000, "a private character of a higher plane": 0xf0000, "an unassigned character": 0x0378,
		"a blank braille pattern": 0x2800, "a no-break space": 0xa0, "an ideographic space": 0x3000, "a thin space": 0x2009,
		"a solidus over the character": 0x0338, "a stroke over it": 0x0336, "a circle around it": 0x20dd,
		"a line separator": 0x2028, "a filler": 0x3164, "a variation selector": 0xfe0f, "a tag": 0xe0041,
	} {
		c := identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte("1" + string(r) + "000")}
		if err := c.Validate(); !errors.Is(err, identity.ErrInvalidApproval) {
			t.Errorf("content with %s (%U) = %v, want %v", name, r, err, identity.ErrInvalidApproval)
		}
	}
}

// TestContentWithALongGap checks that no content pushes what follows out of sight.
func TestContentWithALongGap(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, gap string
		ok        bool
	}{
		{"deep indentation", "\n" + strings.Repeat(" ", 64), true},
		{"two empty lines", "\n\n\n", true},
		{"65 spaces", strings.Repeat(" ", 65), false},
		{"65 spaces and tabs", strings.Repeat(" ", 33) + strings.Repeat("\t", 32), false},
		{"three empty lines", "\n\n\n\n", false},
		{"60,000 newlines", strings.Repeat("\n", 60000), false},
		{"empty lines with a blank in each", strings.Repeat(" \n", 4), false},
	} {
		c := identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte("buy 1" + tt.gap + "000")}
		if err := c.Validate(); (err == nil) != tt.ok || (err != nil && !errors.Is(err, identity.ErrInvalidApproval)) {
			t.Errorf("content with %s = %v, want ok %t", tt.name, err, tt.ok)
		}
	}
}

// TestContentWithPiledMarks checks that a letter carries the marks a script gives it,
// and no pile of them that grows over the lines around.
func TestContentWithPiledMarks(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, text string
		ok         bool
	}{
		{"four accents", "e" + strings.Repeat("\u0301", 4), true},
		{"five accents", "e" + strings.Repeat("\u0301", 5), false},
		{"200 accents", "e" + strings.Repeat("\u0301", 200), false},
		{"accents of two kinds", "e" + strings.Repeat("\u0301\u0323", 3), false},
		{"spacing marks among them", "\u0915" + strings.Repeat("\u093e\u0301", 3), false},
		{"accents on every letter", strings.Repeat("e\u0323\u0302", 50), true},
		{"Hindi", "\u0939\u093f\u0928\u094d\u0926\u0940", true},
		{"Thai", "\u0e17\u0e35\u0e48\u0e19\u0e35\u0e48", true},
		{"pointed Hebrew", "\u05e9\u05bc\u05c1\u05b8", true},
	} {
		c := identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(tt.text)}
		if err := c.Validate(); (err == nil) != tt.ok || (err != nil && !errors.Is(err, identity.ErrInvalidApproval)) {
			t.Errorf("content with %s = %v, want ok %t", tt.name, err, tt.ok)
		}
	}
}

// TestCheckText checks which characters a kind's content may hold.
func TestCheckText(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		text           string
		ascii, unicode bool
	}{
		{"{\n\t\"note\": \"~ buy 1\"}", true, true},
		{"za\u017c\u00f3\u0142\u0107", false, true},
		{"\u05d0 100", false, true}, // Hebrew, which turns the digits around
		{"\u0430pple", false, true}, // a Cyrillic letter that looks like an a
	} {
		c := identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(tt.text)}
		if err := c.Validate(); err != nil {
			t.Errorf("Validate of %q = %v", tt.text, err)
		}
		for set, ok := range map[identity.ApprovalText]bool{identity.ApprovalTextASCII: tt.ascii, identity.ApprovalTextUnicode: tt.unicode} {
			if err := c.CheckText(set); (err == nil) != ok || (err != nil && !errors.Is(err, identity.ErrInvalidApproval)) {
				t.Errorf("CheckText(%d) of %q = %v, want ok %t", set, tt.text, err, ok)
			}
		}
	}
}
