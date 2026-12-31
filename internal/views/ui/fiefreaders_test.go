package ui

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// toYou finds a word to the reader of a page.
var toYou = regexp.MustCompile(`(?i)\byou(r|rs|rself)?\b`)

// mainOf returns the main part of a page.
func mainOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	_, body, ok := strings.Cut(rec.Body.String(), "<main")
	if !ok {
		t.Fatalf("the page has no main part: %s", rec.Body)
	}
	body, _, _ = strings.Cut(body, "</main>")
	return body
}

// TestAReadersPagesHaveNothingOfTheOwners opens every fief as a reader: there is nothing to press, no way
// to a page of the owner's and no word to the owner, and the core is asked for nothing that is theirs.
func TestAReadersPagesHaveNothingOfTheOwners(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	h.fiefs.history[proposedFiefID] = []*viewsv1.FiefHistoryEntry{transition(60, &viewsv1.FiefTransition{
		From: viewsv1.FiefState_FIEF_STATE_APPROVED, To: viewsv1.FiefState_FIEF_STATE_PROPOSED, Voided: viewsv1.FiefVoiding_FIEF_VOIDING_PASSKEY_REMOVED,
	})}
	for _, sess := range []string{viewerSession, demoSession} {
		wantBody(t, h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), sess)), fiefsLink)
		checkReadersPage(t, h, sess, fiefsPath)
		for _, f := range h.fiefs.fiefs {
			checkReadersPage(t, h, sess, fiefsPath+"/"+f.GetId())
		}
	}
	if n := h.fiefs.called("GetFiefWaiting"); n != 0 {
		t.Errorf("the core was asked %d times for what waits for the owner", n)
	}
}

// checkReadersPage checks that the page at path has nothing of the owner's.
func checkReadersPage(t *testing.T, h *harness, sess, path string) {
	t.Helper()
	rec := h.serve(t, withSession(request(http.MethodGet, path+"?changed=revoked&unsure", ""), sess))
	wantStatus(t, rec, http.StatusOK)
	body := strings.NewReplacer("this fief's numbers with you", "", "shared with you", "").Replace(mainOf(t, rec))
	for _, not := range []string{
		"<form", "<button", "/inbox", "/plugins", "/fiefs/kill", "/fiefs/new", "/fiefs/change", "/fiefs/again", "/fiefs/end", "/fiefs/sell", "/fiefs/terms",
		"asskey", "signed out", "The log says", "disagree", "finished", "intent-", "data-fief-changed", "data-fief-unsure",
	} {
		if strings.Contains(body, not) {
			t.Errorf("%s, %s has %q", sess, path, not)
		}
	}
	if at := toYou.FindStringIndex(body); at != nil {
		t.Errorf("%s, %s speaks to the owner: %s", sess, path, body[max(0, at[0]-80):min(len(body), at[1]+80)])
	}
}

// TestAReaderSeesTheFiefItself checks what a reader does get: the budget, the terms, the orders with the rules'
// decisions and their fills, the history, why nothing is traded, and the thesis with its grant alone.
func TestAReaderSeesTheFiefItself(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	page := func(sess, id string) *httptest.ResponseRecorder {
		rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+id, ""), sess))
		wantStatus(t, rec, http.StatusOK)
		return rec
	}
	const notShared = "The owner shares this fief's numbers with you, but not its thesis."
	for _, sess := range []string{viewerSession, demoSession} {
		rec := page(sess, activeFiefID)
		wantBody(t, rec, "56,75% of the lease used", "agent-forest", "Every order waits for the owner&#39;s approval.", "Waits for the owner", "Price band", "Terms approved",
			"With the owner&#39;s approval.", "15 <bdi>")
		wantBody(t, page(sess, suspendedFiefID), "Why it is suspended", "A kill of its agent holds it", "Unaccounted for", "It keeps its part of the lease until the owner settles it.", "Settled by the owner")
		wantBody(t, page(sess, proposedFiefID), "Why it isn't trading", "Its approval no longer holds", "It goes on once the owner approves it again.")
		wantBody(t, page(sess, manualFiefID), "whether the owner's own trades there", "The owner placed it", "Cancelled by the owner")
		list := h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), sess))
		if sess == viewerSession {
			wantBody(t, rec, "Synthetic Fund keeps compounding", "The owner read version 1 when they approved this fief.")
			wantBody(t, list, "Synthetic Fund keeps")
			wantNoBody(t, rec, notShared)
			wantBody(t, page(sess, revokedFiefID), "Its text can't be read.")
			continue
		}
		wantBody(t, rec, notShared)
		wantBody(t, list, "Its thesis isn't shared with you.")
		wantNoBody(t, rec, "keeps compounding", "The owner read version")
		wantNoBody(t, list, "keeps compounding", "can't be read.</p>\n    <dl")
		wantNoBody(t, page(sess, revokedFiefID), "Its text can't be read.", "thesis-lost")
	}
}

// TestAReaderOfNoFiefFindsNone opens the pages as a viewer who may see none: the list says that there is none,
// a fief of the owner's is as one that never was, and nothing links to them.
func TestAReaderOfNoFiefFindsNone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	for _, sess := range []string{emptyViewerSession, readSession} {
		wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), sess)), fiefsLink)
		rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), sess))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "No fiefs yet.", "A fief appears here once the owner has approved it on an account you can see.")
		hidden := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+activeFiefID, ""), sess))
		never := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/none", ""), sess))
		wantStatus(t, hidden, http.StatusNotFound)
		if mainOf(t, hidden) != mainOf(t, never) {
			t.Errorf("a hidden fief: %s\none there never was: %s", mainOf(t, hidden), mainOf(t, never))
		}
	}
	wantStatus(t, h.serve(t, request(http.MethodGet, fiefsPath, "")), http.StatusSeeOther)
}

// TestAReaderIsToldWhenTheCoreCantAnswer has the core unable to say who may see what: no page says that there
// is no fief, and the accounts link to none.
func TestAReaderIsToldWhenTheCoreCantAnswer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	h.fiefs.hasErr, h.fiefs.listErr = codeErr(connect.CodeUnavailable, nil), codeErr(connect.CodeUnavailable, nil)
	wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), viewerSession)), fiefsLink)
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), viewerSession))
	if rec.Code < http.StatusInternalServerError {
		t.Errorf("the list answers %d", rec.Code)
	}
	wantNoBody(t, rec, "No fiefs yet.")
}

// TestNoWordForAReaderSpeaksToTheOwner has every word the pages have for a fief, in a reader's words.
func TestNoWordForAReaderSpeaksToTheOwner(t *testing.T) {
	t.Parallel()
	all := append(fiefWordsSaid(), orderWordsSaid()...)
	all = append(all, ruleOf("owner.sell-all").Words, newerCore, upgradeWords(&viewsv1.FiefAgentUpgrade{}))
	for _, w := range all {
		if got := toReader(w); toYou.MatchString(got) || strings.Contains(got, "log says") {
			t.Errorf("%q reads as %q", w, got)
		}
	}
}

// wordAndSays is a word and what it says, as one text.
func wordAndSays(w fiefWord) string { return w.Label + ". " + w.Says }

// titled is a title and its detail, as one text.
func titled(title, detail string) string { return title + ". " + detail }

// fiefWordsSaid are the words for a fief and for its history.
func fiefWordsSaid() []string {
	const roughly = 200
	out := make([]string, 0, roughly)
	out = append(out, wordAndSays(voidingWord(viewsv1.FiefVoiding_FIEF_VOIDING_WITHHELD)))
	for n := range viewsv1.FiefState_name {
		out = append(out, wordAndSays(stateWord(viewsv1.FiefState(n))))
		for from := range viewsv1.FiefState_name {
			out = append(out, titled(transitionWords(&viewsv1.FiefTransition{From: viewsv1.FiefState(from), To: viewsv1.FiefState(n)})))
		}
	}
	for n := range viewsv1.FiefMode_name {
		out = append(out, wordAndSays(modeWord(viewsv1.FiefMode(n))))
	}
	for n := range viewsv1.FiefGains_name {
		out = append(out, wordAndSays(gainsWord(viewsv1.FiefGains(n))))
	}
	for n := range viewsv1.FiefSuspension_name {
		out = append(out, wordAndSays(suspensionWord(viewsv1.FiefSuspension(n))))
	}
	for n := range viewsv1.FiefBreachKind_name {
		out = append(out, breachWords(viewsv1.FiefBreachKind(n)))
	}
	for n := range viewsv1.FiefTermsEvent_name {
		out = append(out, titled(termsWords(&viewsv1.FiefTermsDecision{Event: viewsv1.FiefTermsEvent(n), Approved: true})))
	}
	for n := range viewsv1.FiefValueUnknownReason_name {
		out = append(out, whyUnknown(&viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason(n)}).Before)
	}
	return out
}

// orderWordsSaid are the words for an order.
func orderWordsSaid() []string {
	out := make([]string, 0, 4*len(viewsv1.FiefOrderStatus_name)+len(viewsv1.FiefUnaccounted_name))
	for n := range viewsv1.FiefOrderStatus_name {
		for _, byHand := range []bool{false, true} {
			o := &viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus(n), ByHand: byHand}
			out = append(out, wordAndSays(orderWord(o)))
			o.SettledByOwnerAt = fiefTime(1)
			out = append(out, wordAndSays(orderWord(o)))
		}
	}
	for n := range viewsv1.FiefUnaccounted_name {
		out = append(out, wordAndSays(orderWord(&viewsv1.FiefOrder{Unaccounted: viewsv1.FiefUnaccounted(n)})))
	}
	return out
}
