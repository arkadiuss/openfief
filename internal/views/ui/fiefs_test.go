package ui

import (
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefsLink is the Accounts page's link to the fiefs.
const fiefsLink = `<a href="/fiefs"`

func TestTheAccountsPageLinksToTheFiefsOnceThereIsOne(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantNoBody(t, rec, fiefsLink)
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "No fiefs yet.")

	h.fiefs.useFiefs()
	rec = h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), ownerSession))
	wantBody(t, rec, fiefsLink+">Fiefs</a>")
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), ownerSession))
	wantBody(t, rec, fiefsLink+` aria-current="page">Fiefs</a>`)
	// The navigation keeps its four places (D-192), with Accounts the current one.
	_, nav, _ := strings.Cut(rec.Body.String(), `<nav aria-label="Main">`)
	nav, _, _ = strings.Cut(nav, "</nav>")
	if strings.Count(nav, "<a ") != 4 || !strings.Contains(nav, `<a href="/accounts" aria-current="page">`) {
		t.Errorf("the navigation: %s", nav)
	}

	// A core older than fiefs has none; one that can't say now may have some.
	h.fiefs.hasErr = codeErr(connect.CodeUnimplemented, nil)
	rec = h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), ownerSession))
	wantNoBody(t, rec, fiefsLink)
	h.fiefs.hasErr = codeErr(connect.CodeUnavailable, nil)
	rec = h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, fiefsLink)
}

func TestTheFiefsPagesAreTheOwnersAlone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	for _, sess := range []string{readSession, demoSession, viewerSession, emptyViewerSession} {
		rec := h.serve(t, withSession(request(http.MethodGet, "/accounts", ""), sess))
		wantNoBody(t, rec, fiefsLink)
		for _, path := range []string{fiefsPath, fiefsPath + "/" + activeFiefID} {
			rec = h.serve(t, withSession(request(http.MethodGet, path, ""), sess))
			wantStatus(t, rec, http.StatusForbidden)
			wantNoBody(t, rec, "agent-forest", "Synthetic Fund keeps")
		}
	}
	for _, method := range []string{"HasFiefs", "ListFiefs", "GetFief", "ListFiefOrders", "ListFiefHistory", "GetFiefWaiting"} {
		if n := h.fiefs.called(method); n != 0 {
			t.Errorf("%s was called %d times for someone who isn't the owner", method, n)
		}
	}
	rec := h.serve(t, request(http.MethodGet, fiefsPath, ""))
	wantStatus(t, rec, http.StatusSeeOther)
}

// TestAFiefsPageOpensAfterSigningIn asks for the fiefs' pages without a session: the
// sign-in keeps the page and where each of its parts stood.
func TestAFiefsPageOpensAfterSigningIn(t *testing.T) {
	t.Parallel()
	for asked, want := range map[string]string{
		fiefsPath + "?after=abc":                                 fiefsPath + "?after=abc",
		fiefsPath + "/fief-1?waiting=a&orders=b&history=c&ask=d": fiefsPath + "/fief-1?history=c&orders=b&waiting=a",
		fiefsPath + "/fief-1/kill":                               "",
	} {
		if got := returnPage(asked); got != want {
			t.Errorf("%s: %q, want %q", asked, got, want)
		}
	}
}

func TestTheFiefsPagesWithACoreThatServesNone(t *testing.T) {
	t.Parallel()
	for name, h := range map[string]*harness{
		"an older UI wiring": newHarnessWith(t, nil, func(c *Config) { c.Fiefs = nil }),
		"an older core":      newHarness(t),
	} {
		h.fiefs.listErr = codeErr(connect.CodeUnimplemented, nil)
		rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), ownerSession))
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), noFiefs) {
			t.Errorf("%s: status %d", name, rec.Code)
		}
	}
}

func TestTheListShowsEachFiefWithItsBudget(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec,
		`<a href="/fiefs/fief-active">Fief in Agents EUR</a>`, `<span class="pill pill-ok">Active</span>`, `<span class="pill pill-neutral">Approve-each</span>`,
		"56,75% of the lease used", "1\u202f000,00 EUR", "567,50 EUR", "432,50 EUR left", "988,00 EUR", `<span class="mono">5%</span> below its peak`, `suspended at <span class="mono">20%</span>`,
		`<span class="shown-text mono ident">agent-forest</span>`, "Synthetic Fund keeps compounding",
		// The parts lie side by side, and a breach's end at the lease.
		`<rect class="fill series-1" x="0" width="40" height="4"/><rect class="fill series-2" x="40" width="15.05" height="4"/>`,
		"103% of the lease used", `<rect class="fill series-1" x="0" width="100" height="4"/>`, "Not known: the latest price of",
		`<span class="pill pill-danger">Suspended</span>`, `<span class="pill pill-neutral">Revoked</span>`, "canton canton-over",
		// One that can't be read says so and hides no other.
		"A fief that can't be read", "The core can't read this fief's record",
	)
	// The meter has nothing past its end.
	wantNoBody(t, rec, `width="102"`, `x="102"`)
	h.fiefs.page = 2
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath, ""), ownerSession))
	wantBody(t, rec, `<a href="/fiefs?after=2" rel="next">More fiefs</a>`)
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath+"?after=4", ""), ownerSession))
	wantBody(t, rec, "/fiefs/fief-revoked")
	wantNoBody(t, rec, "/fiefs/fief-active", "More fiefs")
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath+"?after=nothing", ""), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
}

func TestAFiefsPageShowsItsTermsThesisBudgetOrdersAndHistory(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+activeFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec,
		"Waits for you", "It holds its part of the lease until you decide or it ends.",
		"Compound", "1\u202f500,00 EUR", "Every order waits for your approval.", "Offensive",
		"You read version 1 when you approved this fief. The text has changed since: this is version 2, which the fief follows now.", "Wrong if", "Its fees double.", "The show card for Synthetic Fund.",
		"Text in a frame is the agent's own.",
		"Holdings, at cost", "15,05%", "Kept for the fees of selling", "Losses and fees not won back", "Reservations", "150,50 EUR",
		"Denied", `title="price-band">Price band`, "<code>house.made-up-rule</code>",
		"the last close, the exchange being closed, 1 trading day old", "a quote of the open session", "Before it went out",
		"Booked", "2,00 EUR", "Can't be read", "-unreadable",
		"Terms approved", "With your approval.", "Settings changed", "It took no approval.", "Proposed",
	)
	// An agent's symbol can't turn the text around it around.
	wantBody(t, rec, "<bdi>Synthetic Fund · SYNF (XS0000000000)</bdi>")
	// It only reads.
	wantNoBody(t, rec, "\u202e")
	body := rec.Body.String()
	if _, main, ok := strings.Cut(body, "<main>"); !ok || strings.Contains(main, "<form") {
		t.Error("the page has a form")
	}
	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/fief-nobody", ""), ownerSession))
	wantStatus(t, rec, http.StatusNotFound)
}

// TestAFiefsPageNamesTheAgentsVersion shows the image that the agent's plugin runs, or ran last once it was
// uninstalled, claims neither while the core can't tell, and says so when none was seen; a fief that is
// only proposed has none to name (D-307).
func TestAFiefsPageNamesTheAgentsVersion(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	const image = `<span class="shown-text mono ident">made-up/agent-forest:1.2.0</span>`
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), `<p class="help">Runs `, image+" since <span")
	h.fiefs.fiefs[0].AgentInstalled = new(false)
	rec := h.ownersPage(t, fiefsPath+"/"+activeFiefID)
	wantBody(t, rec, `<p class="help">Last ran `, image+".</p>")
	wantNoBody(t, rec, `<p class="help">Runs `)
	h.fiefs.fiefs[0].AgentInstalled = nil
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), image+"</p>")
	const unseen = "OpenFief hasn't seen it run yet."
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), unseen)
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+proposedFiefID), unseen)
}

// TestAFiefsPageSaysThatItUsesMoreThanItsLease says it of an active fief alone, since the page of a suspended
// one says why it is suspended (D-236). In draft-only it promises no sale, since nothing is placed.
func TestAFiefsPageSaysThatItUsesMoreThanItsLease(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	const (
		words = "This fief uses more than its lease, so nothing is available for a buy."
		sells = "It can still sell what it holds."
	)
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), words)
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), words)
	h.fiefs.fiefs[0].Usage.Total = eur("1000.00")
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), words)
	h.fiefs.fiefs[0].Usage.Total = eur("1000.01")
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), words+" "+sells)
	h.fiefs.fiefs[0].Mode = viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY
	rec := h.ownersPage(t, fiefsPath+"/"+activeFiefID)
	wantBody(t, rec, words)
	wantNoBody(t, rec, sells)
}

func TestAFiefsPageSaysWhyItIsHeld(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	for _, tt := range []struct {
		id         string
		want, lack []string
	}{
		{
			suspendedFiefID,
			[]string{"Why it is suspended", "<strong>Lease breach.</strong>", "A kill of its agent holds it since", "It goes on only when you approve it again.", "A fill took the usage past the lease.", `title="character U&#43;200B"`, `title="character U&#43;202E"`, "Suspended: Lease breach", "No version that you approved is recorded; this is the latest, version 1."},
			[]string{"Why your approval no longer holds", "\u202e", "\u200b"},
		},
		{
			proposedFiefID,
			[]string{"Why your approval no longer holds", "Passkey removed.", "You haven't approved a version of it yet; this is the latest, version 1.", "It opens only when you approve it.", "Not set yet", "Not chosen yet", "shown-sign", "The lease isn't open yet, and nothing uses it."},
			[]string{"Why it is suspended", "\u202e", "of the lease used", "Fall from the peak"},
		},
		{activeFiefID, []string{"Waits for you", `title="character U&#43;200B"`}, []string{"Why it is suspended", "Why your approval no longer holds", "A kill holds it", "\u202e", "\u200b"}},
		{
			revokedFiefID,
			[]string{"Handed over", "The lease is over, and nothing uses it.", "Its account took over what it held on", "Its text can't be read.", "Nothing waits for you.", "Its agent has asked for no trade yet.", "Nothing is recorded yet."},
			[]string{"banner", "of the lease used", "<dt>Left"},
		},
		{unreadableFiefID, []string{"its terms, thesis and budget aren't here", "Orders and fills", "History", "Kills that stand", "A kill of an agent or a sleeve may hold it since", "The record has to be repaired first. It is active"}, []string{nothingWaits, "A kill holds it", `id="budget"`, `id="terms"`, `id="thesis"`}},
	} {
		rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+tt.id, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, tt.want...)
		wantNoBody(t, rec, tt.lack...)
	}
}

func TestAFiefsOrdersAndHistoryPageApart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	h.fiefs.page = 1
	path := fiefsPath + "/" + activeFiefID
	rec := h.serve(t, withSession(request(http.MethodGet, path+"?orders=1&history=2", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec,
		`<a href="/fiefs/fief-active?history=2&amp;orders=2#orders" rel="next">Earlier ones</a>`,
		`<a href="/fiefs/fief-active?history=2#orders">Back to the latest</a>`,
		`<a href="/fiefs/fief-active?history=3&amp;orders=1#history" rel="next">Earlier ones</a>`,
	)
	// A token the core doesn't take gives that part's first page, and only that one's.
	for _, param := range []string{waitingParam, ordersParam, historyParam} {
		rec = h.serve(t, withSession(request(http.MethodGet, path+"?"+param+"=nothing", ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "Buy 15 ", "Settings changed")
		wantNoBody(t, rec, "Back to the latest", "just now")
	}
	rec = h.serve(t, withSession(request(http.MethodGet, path+"?orders=nothing&history=2", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Terms approved", `#history">Back to the latest</a>`)
	wantNoBody(t, rec, `#orders">Back to the latest</a>`)
}

func TestAPartOfAFiefsPageThatFailsTakesNothingElse(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	h.fiefs.ordersErr = codeErr(connect.CodeInternal, nil)
	h.fiefs.historyErr = codeErr(connect.CodeUnavailable, nil)
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+activeFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "The core didn't give the orders just now.", "The core didn't give the orders that wait for you just now.", "The core didn't give the history just now.", "56,75% of the lease used")
	// Nothing says that there is none.
	wantNoBody(t, rec, "Nothing waits for you.", "Its agent has asked for no trade yet.", "Nothing is recorded yet.")
}

// TestWhatThisUIDoesntKnowOfAFiefReadsAsUnknown opens the pages over a newer core's
// values: each says that it is unknown, and the rest of the page shows.
func TestWhatThisUIDoesntKnowOfAFiefReadsAsUnknown(t *testing.T) {
	t.Parallel()
	const newer = 99
	h := newHarness(t)
	h.fiefs.useFiefs()
	for _, f := range h.fiefs.fiefs {
		if f.GetId() == activeFiefID {
			f.State, f.Mode, f.Gains = newer, newer, newer
		}
	}
	for _, o := range h.fiefs.orders[activeFiefID] {
		o.Status = newer
	}
	h.fiefs.history[activeFiefID] = []*viewsv1.FiefHistoryEntry{
		{}, {What: &viewsv1.FiefHistoryEntry_Transition{Transition: &viewsv1.FiefTransition{To: newer}}},
	}
	for _, path := range []string{fiefsPath, fiefsPath + "/" + activeFiefID} {
		rec := h.serve(t, withSession(request(http.MethodGet, path, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, unknownWord, "Agents EUR")
	}
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+activeFiefID, ""), ownerSession))
	wantBody(t, rec, "The core is newer than this UI", "Orders and fills", "History")
}

// TestEveryWordOfTheFiefContractHasOneHere keeps the pages from calling a value of
// the contract unknown.
func TestEveryWordOfTheFiefContractHasOneHere(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		names map[int32]string
		word  func(n int32) fiefWord
	}{
		"state": {viewsv1.FiefState_name, func(n int32) fiefWord { return stateWord(viewsv1.FiefState(n)) }},
		"mode":  {viewsv1.FiefMode_name, func(n int32) fiefWord { return modeWord(viewsv1.FiefMode(n)) }},
		"gains": {viewsv1.FiefGains_name, func(n int32) fiefWord { return gainsWord(viewsv1.FiefGains(n)) }},
		"unaccounted": {viewsv1.FiefUnaccounted_name, func(n int32) fiefWord {
			w, _ := endWord(&viewsv1.FiefOrder{Unaccounted: viewsv1.FiefUnaccounted(n)})
			return w
		}},
		"suspension": {viewsv1.FiefSuspension_name, func(n int32) fiefWord { return suspensionWord(viewsv1.FiefSuspension(n)) }},
		"voiding":    {viewsv1.FiefVoiding_name, func(n int32) fiefWord { return voidingWord(viewsv1.FiefVoiding(n)) }},
		"order":      {viewsv1.FiefOrderStatus_name, func(n int32) fiefWord { return orderWord(&viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus(n)}) }},
	} {
		for n, name := range c.names {
			w := c.word(n)
			if known := w.Label != "" && w.Label != unknownWord && w.Says != ""; known != (n != 0) {
				t.Errorf("%s: %s says %+v", what, name, w)
			}
		}
	}
}

// TestEveryEventOfAFiefHasWordsHere is TestEveryWordOfTheFiefContractHasOneHere for
// the words that are sentences.
func TestEveryEventOfAFiefHasWordsHere(t *testing.T) {
	t.Parallel()
	for n, name := range viewsv1.FiefBreachKind_name {
		if got := breachWords(viewsv1.FiefBreachKind(n)); (got == newerCore) != (n == 0) {
			t.Errorf("%s: %q", name, got)
		}
	}
	for n, name := range viewsv1.FiefTermsEvent_name {
		if title, _ := termsWords(&viewsv1.FiefTermsDecision{Event: viewsv1.FiefTermsEvent(n)}); (title == "Terms changed") != (n == 0) {
			t.Errorf("%s: %q", name, title)
		}
	}
	for n, name := range viewsv1.FiefQuoteBasis_name {
		got := basisWords(&viewsv1.FiefDecision{QuotePrice: eur("1.00"), QuoteBasis: viewsv1.FiefQuoteBasis(n)})
		if strings.Contains(got, "doesn't know") != (n == 0) {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestEveryEntryOfAFiefsHistoryIsKnownHere has an entry of each kind the contract has.
func TestEveryEntryOfAFiefsHistoryIsKnownHere(t *testing.T) {
	t.Parallel()
	kinds := (&viewsv1.FiefHistoryEntry{}).ProtoReflect().Descriptor().Oneofs().ByName("what").Fields()
	for i := range kinds.Len() {
		e := (&viewsv1.FiefHistoryEntry{}).ProtoReflect()
		e.Set(kinds.Get(i), e.NewField(kinds.Get(i)))
		entry, ok := e.Interface().(*viewsv1.FiefHistoryEntry)
		if !ok {
			t.Fatalf("%T is no entry", e.Interface())
		}
		// A transition to no state is unknown, whatever wrote it.
		if got := entryOf(entry); got.Title == "" || (got.Title == unknownWord && kinds.Get(i).Name() != "transition") {
			t.Errorf("%s is said as %q, %q", kinds.Get(i).Name(), got.Title, got.Detail)
		}
	}
	got := entryOf(&viewsv1.FiefHistoryEntry{What: &viewsv1.FiefHistoryEntry_AgentUpgrade{AgentUpgrade: &viewsv1.FiefAgentUpgrade{FromImage: "made-up/agent:1", ToImage: "made-up/agent:2"}}})
	if want := "It runs made-up/agent:2 since, and ran made-up/agent:1 before."; got.Title != "Agent upgraded" || !strings.HasPrefix(got.Detail, want) {
		t.Errorf("an upgrade is said as %q, %q, want %q", got.Title, got.Detail, want)
	}
}

func TestTheHistorysWordsForAChangeOfState(t *testing.T) {
	t.Parallel()
	const (
		none      = viewsv1.FiefState_FIEF_STATE_UNSPECIFIED
		proposed  = viewsv1.FiefState_FIEF_STATE_PROPOSED
		approved  = viewsv1.FiefState_FIEF_STATE_APPROVED
		active    = viewsv1.FiefState_FIEF_STATE_ACTIVE
		suspended = viewsv1.FiefState_FIEF_STATE_SUSPENDED
		revoked   = viewsv1.FiefState_FIEF_STATE_REVOKED
		closed    = viewsv1.FiefState_FIEF_STATE_CLOSED
	)
	for _, tt := range []struct {
		tr            *viewsv1.FiefTransition
		title, detail string
	}{
		{&viewsv1.FiefTransition{From: none, To: proposed}, "Proposed", "no authority until you approve"},
		{&viewsv1.FiefTransition{From: approved, To: proposed, Voided: viewsv1.FiefVoiding_FIEF_VOIDING_KILL}, "Back to proposed: A kill", "voided your approval"},
		{&viewsv1.FiefTransition{From: active, To: suspended, Suspension: viewsv1.FiefSuspension_FIEF_SUSPENSION_DRAWDOWN_LIMIT}, "Suspended: Drawdown limit", "wider limit"},
		{&viewsv1.FiefTransition{From: suspended, To: active}, "Active again", "approved it again"},
		{&viewsv1.FiefTransition{From: proposed, To: closed}, "Closed", "rejected or withdrawn"},
		{&viewsv1.FiefTransition{From: approved, To: closed}, "Closed", "before your approval ended"},
		{&viewsv1.FiefTransition{From: active, To: closed}, "Closed", "back to the sleeve"},
		{&viewsv1.FiefTransition{From: suspended, To: revoked}, "Revoked", "for good"},
		{&viewsv1.FiefTransition{From: active, To: 99}, unknownWord, "newer"},
	} {
		title, detail := transitionWords(tt.tr)
		if title != tt.title || !strings.Contains(detail, tt.detail) {
			t.Errorf("%v to %v: %q, %q", tt.tr.GetFrom(), tt.tr.GetTo(), title, detail)
		}
	}
}
