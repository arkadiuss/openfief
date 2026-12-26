package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// approvalNavLink is a link to the approvals, as the Inbox and the overview have it.
const approvalNavLink = `<a href="/inbox/approvals"`

// shownGolden is the digest of the request the tests show, computed outside this
// code from what approval.proto says; the core's own test has the same one
// (internal/identity/approval_test.go).
const shownGolden = "d8f392524c19bd556274d9e5a0d049be2b739520c608144ee48f8b0e4533e4ad"

// TestApprovalsNeedACoreThatAsks checks that nothing of the approvals shows with a
// core that serves no kind of approval, which is also how an older one answers, and
// in a UI without the client: no link, and pages that say so.
func TestApprovalsNeedACoreThatAsks(t *testing.T) {
	t.Parallel()
	for name, h := range map[string]*harness{
		"no kind":   newHarness(t),
		"no client": newHarnessWith(t, nil, func(c *Config) { c.Approvals = nil }),
	} {
		for _, path := range []string{"/", "/inbox"} {
			rec := h.serve(t, withSession(request(http.MethodGet, path, ""), ownerSession))
			wantStatus(t, rec, http.StatusOK)
			wantNoBody(t, rec, approvalNavLink)
		}
		for _, r := range []*http.Request{
			request(http.MethodGet, "/inbox/approvals", ""), request(http.MethodGet, "/inbox/approvals/"+waitingID, ""),
			form("/inbox/approvals/"+waitingID+"/deny", ""), form("/inbox/approvals/"+waitingID+"/withdraw", ""),
			request(http.MethodPost, "/inbox/approvals/"+waitingID+"/sign/finish", `{"ceremonyId":"c","credential":"{}"}`),
		} {
			if rec := h.serve(t, withSession(r, ownerSession)); rec.Code != http.StatusNotFound {
				t.Errorf("%s: %s %s = %d, want 404", name, r.Method, r.URL.Path, rec.Code)
			}
		}
	}
}

// TestApprovalsLinkOutlivesAFailure checks that a core that can't say what waits
// doesn't hide that something may, nor break the other pages.
func TestApprovalsLinkOutlivesAFailure(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t)
	h.attention.items = nil
	h.approvals.locked(func() { h.approvals.down = true })
	for _, path := range []string{"/", "/inbox"} {
		rec := h.serve(t, withSession(request(http.MethodGet, path, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, approvalNavLink)
		wantNoBody(t, rec, `<p class="state-title">Nothing needs you.</p>`)
	}
}

// TestInboxGathersApprovals checks that a request that waits shows where everything
// that needs the owner does (D-192): counted with the Inbox's items, on the overview
// and in the Inbox, which then never says that nothing needs the owner; and that the
// navigation keeps its four places.
func TestInboxGathersApprovals(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	h.attention.items = nil
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox", ""), ownerSession))
	wantBody(t, rec, `title="1 open"`, "1 approval request(s) wait for you", approvalNavLink)
	wantNoBody(t, rec, "Nothing needs you.")
	wantBody(t, h.serve(t, withSession(request(http.MethodGet, "/", ""), ownerSession)), approvalNavLink+">1 approval request(s)</a> wait for you.")
	rec = h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	_, nav, _ := strings.Cut(rec.Body.String(), `<nav aria-label="Main">`)
	nav, _, _ = strings.Cut(nav, "</nav>")
	if places := strings.Count(nav, "<a "); places != 4 || !strings.Contains(nav, `<a href="/inbox" aria-current="page">`) {
		t.Errorf("the navigation has %d places, want four with the Inbox the current one:\n%s", places, nav)
	}

	h = newApprovalsHarness(t)
	h.attention.items = nil
	rec = h.serve(t, withSession(request(http.MethodGet, "/inbox", ""), ownerSession))
	wantBody(t, rec, "Nothing needs you.", approvalNavLink)
}

// TestApprovalsPageListsWhatWaits checks the list: each request with its kind, what
// it asks, what it is about and when it ends; those approved and not used apart; and
// the count of the ones that wait in the navigation.
func TestApprovalsPageListsWhatWaits(t *testing.T) {
	t.Parallel()
	unknown := askedFor(unknownKindID, `{"limit":"5"}`)
	unknown.Approval.Kind = "test.later"
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`),
		inState(askedFor(approvedID, `{"to":"b"}`), identityv1.ApprovalState_APPROVAL_STATE_APPROVED), unknown)
	h.attention.items = nil
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `href="/inbox/approvals/`+waitingID+`">Test change</a>`, "Change the setting of a test record.", "Test record subject-1", "2026-11-02 10:00 UTC",
		`href="/inbox/approvals/`+unknownKindID+`">A kind this UI doesn't know</a>`, `<span class="shown-text mono ident">test.later</span>`, "can't show this request in words", `title="2 open"`)
	waiting, unused, _ := strings.Cut(rec.Body.String(), `id="unused-title"`)
	if strings.Contains(waiting, approvedID) || !strings.Contains(unused, approvedID) {
		t.Error("an approval not used yet is not listed apart from what waits")
	}
	wantNoBody(t, rec, "data-webauthn", `action="/inbox/approvals`)

	h = newApprovalsHarness(t)
	rec = h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantBody(t, rec, "Nothing waits for your approval.", approvalNavLink)
}

// TestApprovalsPageHasPages checks that a list longer than a page links to the next.
func TestApprovalsPageHasPages(t *testing.T) {
	t.Parallel()
	many := make([]*identityv1.GetApprovalResponse, 0, approvalsPageSize+1)
	for i := range approvalsPageSize + 1 {
		many = append(many, askedFor(fmt.Sprintf("%016x", i+1), `{"to":"b"}`))
	}
	h := newApprovalsHarness(t, many...)
	last := many[approvalsPageSize].GetApproval().GetId()
	next := "/inbox/approvals?after=" + many[approvalsPageSize-1].GetApproval().GetId()
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantBody(t, rec, `href="`+next+`"`)
	wantNoBody(t, rec, last)
	rec = h.serve(t, withSession(request(http.MethodGet, next, ""), ownerSession))
	wantBody(t, rec, last)
	wantNoBody(t, rec, `rel="next"`)
}

// TestApprovalPageShowsWhatIsSigned checks a request's page: its content in words
// and as it is signed, with its hash and everything signed with it, what approving
// does before the button that does it, and the digest of exactly that.
func TestApprovalPageShowsWhatIsSigned(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Waiting for you", "Test change", "Change the setting of a test record.", "Test record subject-1", "<dt>To</dt>",
		"{&#34;to&#34;:&#34;b&#34;}", "5c0b4715e94efb1eb4b2700535a346acb94f85c71e0bf9ed4d1a43b7d78db0ed", waitingID, testKind, "subject-1", testFormat,
		"2026-11-02 09:00:00 UTC", "2026-11-02 10:00:00 UTC", `data-shown="`+shownGolden+`"`, `action="/inbox/approvals/`+waitingID+`/deny"`)
	body := rec.Body.String()
	if does, button := strings.Index(body, "Sets the test record&#39;s setting."), strings.Index(body, `data-webauthn="approve"`); does < 0 || button < does {
		t.Errorf("what approving does is at %d, the button at %d: want it stated first", does, button)
	}
}

// TestDecidedApprovalsOfferNothing checks that a request that can't be decided on
// any more says what became of it and offers no action, and that one approved and not
// used can only be taken back.
func TestDecidedApprovalsOfferNothing(t *testing.T) {
	t.Parallel()
	expired := func(r *identityv1.GetApprovalResponse) *identityv1.GetApprovalResponse {
		r.Approval.ExpiresAt.Seconds -= 30 * 60 // it ends at approvalsNow
		return r
	}
	for name, tt := range map[string]struct {
		state   identityv1.ApprovalState
		expired bool
		says    string
	}{
		"denied":                  {identityv1.ApprovalState_APPROVAL_STATE_DENIED, false, "You denied it at 2026-11-02 09:25 UTC"},
		"used":                    {identityv1.ApprovalState_APPROVAL_STATE_USED, false, "used again"},
		"expired":                 {identityv1.ApprovalState_APPROVAL_STATE_EXPIRED, false, "Its time ran out"},
		"expired, not noted yet":  {identityv1.ApprovalState_APPROVAL_STATE_OPEN, true, "Its time ran out"},
		"superseded":              {identityv1.ApprovalState_APPROVAL_STATE_SUPERSEDED, false, "A newer request about the same record"},
		"voided":                  {identityv1.ApprovalState_APPROVAL_STATE_WITHDRAWN, false, "removing the passkey that signed it"},
		"refused":                 {identityv1.ApprovalState_APPROVAL_STATE_REFUSED, false, `<dt>Rule</dt><dd><span class="shown-text mono ident">test.rule</span></dd>`},
		"a state of a newer core": {99, false, "The core is newer than this UI"},
	} {
		r := inState(askedFor(waitingID, `{"to":"b"}`), tt.state)
		r.Approval.RefusedByRule = "test.rule"
		if tt.expired {
			r = expired(r)
		}
		h := newApprovalsHarness(t, r)
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, tt.says) {
			t.Errorf("%s: status %d, want a page that says %q", name, rec.Code, tt.says)
		}
		if strings.Contains(body, `action="/inbox/approvals/`) || strings.Contains(body, "data-shown") {
			t.Errorf("%s: the page offers to decide", name)
		}
	}
	// It can be taken back also past its expiry by this clock: the core's may be behind.
	for _, r := range []*identityv1.GetApprovalResponse{askedFor(approvedID, `{"to":"b"}`), expired(askedFor(approvedID, `{"to":"b"}`))} {
		h := newApprovalsHarness(t, inState(r, identityv1.ApprovalState_APPROVAL_STATE_APPROVED))
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+approvedID, ""), ownerSession))
		wantBody(t, rec, `action="/inbox/approvals/`+approvedID+`/withdraw"`, "You approved it at")
		wantNoBody(t, rec, "/deny", "data-shown")
		wantBody(t, h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession)), approvedID)
		if says := strings.Contains(rec.Body.String(), "Its time has probably run out"); says != r.GetApproval().GetExpiresAt().AsTime().Equal(approvalsNow()) {
			t.Errorf("a request that ends at %v says that its time has run out: %v", r.GetApproval().GetExpiresAt().AsTime(), says)
		}
	}
}

// TestUnreadableApprovalsCantBeApproved checks that a request this UI can't put in
// words whole, as an older UI finds with a newer core, shows its text and can only be
// denied.
func TestUnreadableApprovalsCantBeApproved(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*identityv1.GetApprovalResponse){
		"a kind it doesn't know":       func(r *identityv1.GetApprovalResponse) { r.Approval.Kind = "test.later" },
		"a format it doesn't know":     func(r *identityv1.GetApprovalResponse) { r.Approval.ContentFormat = "test.change.v2" },
		"a field it doesn't know":      func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"b","more":"c"}`) },
		"something after it":           func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"b"}{}`) },
		"another record":               func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"b","about":"subject-2"}`) },
		"a value said twice":           func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"1000000","to":"b"}`) },
		"a value said in another case": func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"1000000","TO":"b"}`) },
		"a blank between":              func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to": "b"}`) },
		"an escaped letter":            func(r *identityv1.GetApprovalResponse) { r.Content = []byte(`{"to":"\u0062"}`) },
		"no text":                      func(r *identityv1.GetApprovalResponse) { r.Content = []byte("{\"to\":\"\xff\"}") },
	} {
		r := askedFor(waitingID, `{"to":"b"}`)
		edit(r)
		h := newApprovalsHarness(t, r)
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, "it can't be approved here") || !strings.Contains(body, "/deny\"") {
			t.Errorf("%s: status %d, want a page that offers to deny it and says it can't be approved", name, rec.Code)
		}
		if strings.Contains(body, "data-shown") || strings.Contains(body, `data-webauthn="approve"`) {
			t.Errorf("%s: the page offers to approve it", name)
		}
		if shown := strings.Contains(body, "&#34;to&#34;"); shown == (name == "no text") {
			t.Errorf("%s: the content shows = %v", name, shown)
		}
	}
}

// TestApprovalSignature checks the passkey's part: the digest the page was served
// with goes to the core, which refuses another one; the signature goes there with its
// ceremony; and the owner lands on the request's page.
func TestApprovalSignature(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	post := func(step, body string) *http.Request {
		return withSession(request(http.MethodPost, "/inbox/approvals/"+waitingID+"/sign/"+step, body), ownerSession)
	}
	rec := h.serve(t, post("begin", `{"shown":"zz"}`))
	wantStatus(t, rec, http.StatusBadRequest)
	rec = h.serve(t, post("begin", `{"shown":"`+strings.Repeat("00", 32)+`"}`))
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, "Reload it")
	rec = h.serve(t, post("begin", `{"shown":"`+shownGolden+`"}`))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `"ceremonyId":"c-approve-`+waitingID+`"`, "userVerification")

	finish := `{"ceremonyId":"c-approve-` + waitingID + `","credential":"{\"id\":\"x\"}"}`
	h.approvals.locked(func() { h.approvals.notTaken = &identityv1.ApprovalNotTaken{Rule: "test.rule", Reason: "no_quote"} })
	rec = h.serve(t, post("finish", finish))
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, "Not approved", "test.rule", "no_quote", "still waits")

	h.approvals.locked(func() { h.approvals.notTaken = nil })
	rec = h.serve(t, post("finish", finish))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `"redirect":"/inbox/approvals/`+waitingID+`"`)
	rec = h.serve(t, post("begin", `{"shown":"`+shownGolden+`"}`))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "not open")
}

// TestDenyAndWithdraw checks the two decisions that take no passkey, and that one
// that comes too late leads to the page that says what became of the request.
func TestDenyAndWithdraw(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`),
		inState(askedFor(approvedID, `{"to":"b"}`), identityv1.ApprovalState_APPROVAL_STATE_APPROVED))
	for _, tt := range []struct{ action, late string }{{waitingID + "/deny", ""}, {waitingID + "/deny", ""}, {waitingID + "/withdraw", "?not-withdrawn"}, {approvedID + "/withdraw", ""}} {
		action := tt.action
		rec := h.serve(t, withSession(form("/inbox/approvals/"+action, ""), ownerSession))
		wantStatus(t, rec, http.StatusSeeOther)
		if to, want := rec.Header().Get("Location"), "/inbox/approvals/"+action[:len(waitingID)]+tt.late; to != want {
			t.Errorf("%s leads to %q, want %q", action, to, want)
		}
	}
	for id, want := range map[string]string{waitingID: "You denied it", approvedID: "Withdrawn"} {
		wantBody(t, h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+id, ""), ownerSession)), want)
	}
	rec := h.serve(t, withSession(form("/inbox/approvals/00000000000000ff/deny", ""), ownerSession))
	wantStatus(t, rec, http.StatusNotFound)
	wantBody(t, rec, "There is no such approval request.")
}

// TestOpeningAnApprovalDecidesNothing checks that no GET decides on a request, so a
// link in a notification can only open it (D-244).
func TestOpeningAnApprovalDecidesNothing(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	for _, path := range []string{"", "?approve=1", "/deny", "/withdraw", "/sign/begin?shown=" + shownGolden, "/sign/finish"} {
		h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID+path, ""), ownerSession))
	}
	if got := h.approvals.decisions(); len(got) != 0 {
		t.Errorf("GET requests decided: %v", got)
	}
}

// TestApprovalsAreTheOwnersAlone checks that a viewer, a demo session and a request
// from another site get nothing of the approvals, and that the core isn't even asked
// for them.
func TestApprovalsAreTheOwnersAlone(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	paths := []string{"/deny", "/withdraw", "/sign/begin", "/sign/finish"}
	for _, session := range []string{viewerSession, demoSession, readSession} {
		wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, "/", ""), session)), approvalNavLink)
		for _, path := range []string{"/inbox/approvals", "/inbox/approvals/" + waitingID} {
			rec := h.serve(t, withSession(request(http.MethodGet, path, ""), session))
			wantStatus(t, rec, http.StatusForbidden)
			wantNoBody(t, rec, "Test change", "subject-1")
		}
		for _, p := range paths {
			wantStatus(t, h.serve(t, withSession(form("/inbox/approvals/"+waitingID+p, ""), session)), http.StatusForbidden)
		}
	}
	for _, p := range paths {
		r := withSession(form("/inbox/approvals/"+waitingID+p, ""), ownerSession)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		wantStatus(t, h.serve(t, r), http.StatusForbidden)
	}
	if got := seen(h.approvals, func() []string { return h.approvals.calls }); len(got) != 0 {
		t.Errorf("the core was asked %v", got)
	}
	rec := h.serve(t, request(http.MethodGet, "/inbox/approvals/"+waitingID, ""))
	if to := locationOf(rec); to != "/login?next=%2Finbox%2Fapprovals%2F"+waitingID {
		t.Errorf("without a session the page leads to %q, want the login page, which leads back", to)
	}
}

// TestApprovalTextIsSetApart checks that a text in anybody's words can't pass for the
// page's: it is escaped, each line is isolated by direction, and what wouldn't show
// has a sign.
func TestApprovalTextIsSetApart(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b","note":"\u003cb\u003ex\u003c/b\u003e א 12\n\n a\u2028b"}`))
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
	wantBody(t, rec, `<span class="shown-line" dir="auto">&lt;b&gt;x&lt;/b&gt; א 12</span>`,
		`title="empty line">(empty line)</span></span>`, `title="space">·</span>a<span class="shown-sign" title="character U&#43;2028">U&#43;2028</span>b`)
	wantNoBody(t, rec, "<b>x</b>", "\u2028")
}

// TestShownText checks which characters of a text get a sign.
func TestShownText(t *testing.T) {
	t.Parallel()
	const sign = "\x01" // stands before a sign in the wanted texts
	for text, want := range map[string]string{
		"":         sign + "(empty line)",
		"a b":      "a b",
		" a":       sign + "·a",
		"a ":       "a" + sign + "·",
		"a  b":     "a" + sign + "·" + sign + "·b",
		"a\tb":     "a" + sign + "→b",
		"a\n\nb":   "a\n" + sign + "(empty line)\nb",
		"a\n":      "a\n" + sign + "(empty line)",
		"a\u00a0b": "a" + sign + "U+00A0b",
		"a\u200bb": "a" + sign + "U+200Bb",
		"a\ufe0f":  "a" + sign + "U+FE0F",
		"a\u2800":  "a" + sign + "U+2800",
		"a\r":      "a" + sign + "U+000D",
		"a\u0301":  "a\u0301",
		"0\u0336":  "0" + sign + "U+0336",
		"a\u0301\u0302\u0303\u0304\u0305\u0306b\u0301": "a\u0301\u0302\u0303\u0304" + sign + "U+0305" + sign + "U+0306b\u0301",
		"zażółć · 1 → ":                                "zażółć · 1 →" + sign + "·",
	} {
		lines := make([]string, 0, 1)
		for _, l := range shownText(text) {
			var b strings.Builder
			for _, p := range l {
				if p.Mark != "" {
					b.WriteString(sign)
				}
				b.WriteString(p.Text)
			}
			lines = append(lines, b.String())
		}
		if diff := cmp.Diff(want, strings.Join(lines, "\n")); diff != "" {
			t.Errorf("%q (-want +got):\n%s", text, diff)
		}
	}
}

// TestApprovalViewsAreWhole checks that the UI doesn't start with a view that lacks a
// part or a second one for the same kind and format, and that a view that leaves out
// what is asked or done, or puts another's text in the page's words, shows nothing to
// approve.
func TestApprovalViewsAreWhole(t *testing.T) {
	t.Parallel()
	codec := ApprovalCodec[testChange]{Decode: decodeTestChange, Encode: encodeTestChange}
	good := testApprovalView()
	for name, views := range map[string][]ApprovalView{
		"no decoder": {NewApprovalView(testKind, testFormat, "Test", ApprovalCodec[testChange]{Encode: encodeTestChange}, wordTestChange)},
		"no encoder": {NewApprovalView(testKind, testFormat, "Test", ApprovalCodec[testChange]{Decode: decodeTestChange}, wordTestChange)},
		"no words":   {NewApprovalView(testKind, testFormat, "Test", codec, nil)},
		"no name":    {NewApprovalView(testKind, testFormat, "", codec, wordTestChange)},
		"no kind":    {NewApprovalView("", testFormat, "Test", codec, wordTestChange)},
		"no format":  {NewApprovalView(testKind, "", "Test", codec, wordTestChange)},
		"none":       {{}},
		"twice":      {good, good},
	} {
		if _, err := approvalViewsOf(views); !errors.Is(err, errBadApprovalView) {
			t.Errorf("%s: %v, want %v", name, err, errBadApprovalView)
		}
	}
	whole := func() ApprovalWords {
		return ApprovalWords{Asks: "Asks.", About: "a", Does: "Does.", Facts: []ApprovalFact{{"To", ""}}}
	}
	for name, edit := range map[string]func(*ApprovalWords){
		"no question": func(w *ApprovalWords) { w.Asks = "" }, "no effect": func(w *ApprovalWords) { w.Does = "" },
		"no record": func(w *ApprovalWords) { w.About = "" }, "no facts": func(w *ApprovalWords) { w.Facts = nil },
		"a label that turns the text around": func(w *ApprovalWords) { w.Facts[0].Label = "\u05d0" },
	} {
		w := whole()
		if !w.complete() {
			t.Fatal("whole words count as incomplete")
		}
		edit(&w)
		if w.complete() {
			t.Errorf("%s: the words count as complete", name)
		}
	}
}

// testTree is a value of a type in itself.
type testTree struct {
	Name string
	Kids []*testTree
}

// rawTree is a testTree with bytes further in.
type rawTree struct {
	Kids  []*rawTree
	Extra map[string]json.RawMessage
}

// refusedAsValue reports whether a view that reads contents as a T is refused.
func refusedAsValue[T any]() bool {
	_, err := approvalViewsOf([]ApprovalView{NewApprovalView(testKind, testFormat, "Test", ApprovalCodec[T]{
		Decode: func([]byte) (T, error) { return *new(T), nil }, Encode: func(T) ([]byte, error) { return nil, nil },
	}, func(string, T) (ApprovalWords, error) { return ApprovalWords{}, nil })})
	return errors.Is(err, errBadApprovalView)
}

// TestViewThatKeepsBytesIsRefused checks that a view whose value may hold a part of the
// content as it came, and so vouch for no more of it than that it is there, is refused
// when the UI starts, however deep that part is.
func TestViewThatKeepsBytesIsRefused(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ refused, want bool }{
		"plain fields":       {refusedAsValue[testChange](), false},
		"a type in itself":   {refusedAsValue[testTree](), false},
		"a map of texts":     {refusedAsValue[map[string]string](), false},
		"the content":        {refusedAsValue[[]byte](), true},
		"raw JSON":           {refusedAsValue[struct{ Order json.RawMessage }](), true},
		"bytes in an array":  {refusedAsValue[struct{ Hash [4]byte }](), true},
		"anything":           {refusedAsValue[any](), true},
		"a map of anything":  {refusedAsValue[struct{ Rest map[string]any }](), true},
		"raw JSON in itself": {refusedAsValue[rawTree](), true},
		"behind a pointer": {refusedAsValue[struct {
			to *struct{ raw []json.RawMessage }
		}](), true},
	} {
		if tt.refused != tt.want {
			t.Errorf("a view that reads %s: refused %v, want %v", name, tt.refused, tt.want)
		}
	}
}

// TestRefusedTakeBackIsNotOfferedAgain checks that an approval the core no longer takes
// back, and hasn't noted the end of, doesn't lead to the page that offers it.
func TestRefusedTakeBackIsNotOfferedAgain(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, inState(askedFor(approvedID, `{"to":"b"}`), identityv1.ApprovalState_APPROVAL_STATE_APPROVED))
	h.approvals.locked(func() { h.approvals.late = true })
	rec := h.serve(t, withSession(form("/inbox/approvals/"+approvedID+"/withdraw", ""), ownerSession))
	to := rec.Header().Get("Location")
	if rec.Code != http.StatusSeeOther || to != "/inbox/approvals/"+approvedID+"?not-withdrawn" {
		t.Fatalf("a refused take-back answers %d and leads to %q", rec.Code, to)
	}
	page := h.serve(t, withSession(request(http.MethodGet, to, ""), ownerSession))
	wantBody(t, page, "didn&#39;t take your approval back", "Reload this page")
	wantNoBody(t, page, "/withdraw", "You can still")
	h.approvals.locked(func() { inState(h.approvals.requests[0], identityv1.ApprovalState_APPROVAL_STATE_EXPIRED) })
	wantBody(t, h.serve(t, withSession(request(http.MethodGet, to, ""), ownerSession)), "Its time ran out")
}

// TestViewThatPanicsHidesNoOther checks that a request whose view panics is unreadable,
// and the list shows the others.
func TestViewThatPanicsHidesNoOther(t *testing.T) {
	t.Parallel()
	v := NewApprovalView(testKind, testFormat, "Test change", ApprovalCodec[testChange]{Decode: decodeTestChange, Encode: encodeTestChange}, func(subject string, c testChange) (ApprovalWords, error) {
		if c.To == "panic" {
			return ApprovalWords{Asks: []string{}[len(c.Note)]}, nil
		}
		return wordTestChange(subject, c)
	})
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = []ApprovalView{v}, approvalsNow })
	h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{askedFor(waitingID, `{"to":"panic"}`), askedFor(freeTextID, `{"to":"b"}`)}
	wantBody(t, h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession)), "can't show this request in words", "Change the setting of a test record.")
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
	wantBody(t, rec, "it can't be approved here")
	wantNoBody(t, rec, "data-shown")
}

// TestListWaitsOnceForTheCore checks that the reads of a page of requests share one
// time limit: with a core that answers none of them the page still comes, with a row
// for each.
func TestListWaitsOnceForTheCore(t *testing.T) {
	t.Parallel()
	h := newHarnessWith(t, nil, func(c *Config) {
		c.ApprovalViews, c.Now, c.approvalsTime = []ApprovalView{testApprovalView()}, approvalsNow, 300*time.Millisecond
	})
	h.approvals.served, h.approvals.stuck = true, true
	for i := range approvalsPageSize {
		h.approvals.requests = append(h.approvals.requests, askedFor(fmt.Sprintf("%016x", i+1), `{"to":"b"}`))
	}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	if n := strings.Count(rec.Body.String(), "didn't give this request just now"); n != approvalsPageSize {
		t.Errorf("%d rows say that they aren't read, want %d", n, approvalsPageSize)
	}
	if n := h.approvals.reads(); n > 1 {
		t.Errorf("the core was asked for %d requests, want the first alone: its time was everyone's", n)
	}
}

// TestListAsksNoMoreAfterADeadline checks that the first read whose time ended is the last,
// also while the page's own clock still runs: the two end at the same moment, and either
// may be first.
func TestListAsksNoMoreAfterADeadline(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor("0000000000000001", `{"to":"b"}`), askedFor("0000000000000002", `{"to":"b"}`), askedFor("0000000000000003", `{"to":"b"}`))
	h.approvals.locked(func() { h.approvals.tired = true })
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	if n := strings.Count(rec.Body.String(), "didn't give this request just now"); n != 3 {
		t.Errorf("%d rows say that they aren't read, want 3", n)
	}
	if n := h.approvals.reads(); n != 1 {
		t.Errorf("the core was asked for %d requests, want the first alone", n)
	}
}

// TestLostAnswerIsNoFailure checks that a decision the core gave no answer to is never
// called failed: the owner lands on the request's page, which says that nobody knows
// and shows what the core says now.
func TestLostAnswerIsNoFailure(t *testing.T) {
	t.Parallel()
	const unsure = "nobody can say yet whether it counts"
	for action, want := range map[string]string{"sign/finish": "Approved, not used yet", "deny": "You denied it", "withdraw": "Withdrawn"} { // the last two are known by then
		r := askedFor(waitingID, `{"to":"b"}`)
		if action == "withdraw" {
			r = inState(r, identityv1.ApprovalState_APPROVAL_STATE_APPROVED)
		}
		h := newApprovalsHarness(t, r)
		h.approvals.locked(func() { h.approvals.silent = true })
		req := form("/inbox/approvals/"+waitingID+"/"+action, "")
		if action == "sign/finish" {
			req = request(http.MethodPost, "/inbox/approvals/"+waitingID+"/"+action, `{"ceremonyId":"c-approve-`+waitingID+`","credential":"{}"}`)
		}
		rec := h.serve(t, withSession(req, ownerSession))
		to := "/inbox/approvals/" + waitingID + "?unsure"
		if got := rec.Header().Get("Location"); got != to && !strings.Contains(rec.Body.String(), `"redirect":"`+to+`"`) {
			t.Errorf("%s leads to %q with %s, want %q", action, got, rec.Body, to)
		}
		wantNoBody(t, rec, "Try again")
		page := h.serve(t, withSession(request(http.MethodGet, to, ""), ownerSession))
		wantBody(t, page, want)
		if said := strings.Contains(page.Body.String(), unsure); said != (action == "sign/finish") {
			t.Errorf("%s: the page says that nobody knows: %v", action, said)
		}
	}
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession)), unsure)
	// The core may still be away when the page opens again.
	h.approvals.locked(func() { h.approvals.unread = waitingID })
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID+"?unsure", ""), ownerSession))
	wantStatus(t, rec, http.StatusBadGateway)
	wantBody(t, rec, unsure)
	wantNoBody(t, rec, "Try again")
}

// TestOneUnreadRequestHidesNoOther checks that the list shows the others, and that
// one, when the core doesn't give one of them.
func TestOneUnreadRequestHidesNoOther(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`), askedFor(freeTextID, `{"to":"b"}`))
	h.approvals.locked(func() { h.approvals.unread = waitingID })
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "/inbox/approvals/"+waitingID, "didn't give this request just now", "/inbox/approvals/"+freeTextID, "Change the setting of a test record.")
}

// TestWhatIsSignedIsNamedAlone checks that only what the signature covers stands under
// the exact text: when it was asked for isn't in the digest.
func TestWhatIsSignedIsNamedAlone(t *testing.T) {
	t.Parallel()
	h := newApprovalsHarness(t, askedFor(waitingID, `{"to":"b"}`))
	body := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession)).Body.String()
	above, signed, _ := strings.Cut(body, "Exactly what you sign")
	if !strings.Contains(above, "<dt>Asked</dt>") || strings.Contains(signed, "<dt>Asked</dt>") {
		t.Error("when it was asked for stands with what is signed")
	}
}

// TestSignsMatchTheCore checks that every character the core refuses in a content gets
// a sign, so one that came in as an escape doesn't slip by.
func TestSignsMatchTheCore(t *testing.T) {
	t.Parallel()
	for r := rune(1); r <= unicode.MaxRune; r++ {
		if r == '\n' || !utf8.ValidRune(r) {
			continue
		}
		c := identity.ApprovalContent{Format: testFormat, Bytes: []byte("a" + string(r) + "b")}
		parts := shownLine([]rune("a" + string(r) + "b"))
		signed := len(parts) > 1
		if refused := c.Validate() != nil; refused && !signed {
			t.Errorf("%U has no sign, and the core refuses it", r)
		}
	}
}

// TestNotTakenSaysWhatToDo checks that a request that waits for the owner's own decisions
// says so, and doesn't send them away until later.
func TestNotTakenSaysWhatToDo(t *testing.T) {
	t.Parallel()
	own := notTakenWords(&identityv1.ApprovalNotTaken{Rule: "waiting_intents", Reason: "undecided"})
	if !strings.Contains(own, "orders that wait for your decision") || strings.Contains(own, "later") {
		t.Errorf("for intents that wait: %q", own)
	}
	if other := notTakenWords(&identityv1.ApprovalNotTaken{Rule: "fief_state", Reason: "busy"}); !strings.Contains(other, "“fief_state”") || !strings.Contains(other, "later") {
		t.Errorf("for another rule: %q", other)
	}
}
