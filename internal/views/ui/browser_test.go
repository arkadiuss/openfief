package ui

import (
	"errors"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// serveMargin is how long before the test's deadline the server stops.
	serveMargin = 5 * time.Second
	// browserSignIn is where the browser checks get the owner's session.
	browserSignIn = "/test/sign-in"
	// browserSignInViewer is where they get the session of a viewer the
	// owner granted nothing yet (D-210).
	browserSignInViewer = "/test/sign-in-viewer"
	// browserSignInReader is where they get the session of a reader of the fiefs
	// (D-297): one with the thesis grant when the query has theses.
	browserSignInReader = "/test/sign-in-reader"
	// browserEndedSession is where they get a session the core rejects.
	browserEndedSession = "/test/ended-session"
	// browserTurnstile is the environment variable that puts Turnstile on the Ask
	// box in the served UI (D-208).
	browserTurnstile = "OPENFIEF_UI_TURNSTILE"

	// browserAskModel is where they set up the Ask box's model (D-203): the
	// tiers query parameter lists the data tiers the model may receive, and
	// "off" takes the model away again.
	browserAskModel = "/test/ask-model"
	// browserAuditBehind is where they put an audit-log-behind item among the
	// open ones (the count of changes waiting is the n query parameter) and
	// take it away again ("off"), for the banner on the Audit log page
	// (D-211).
	browserAuditBehind = "/test/audit-behind"
	// browserSale is where they set what there is to sell (browserSetUpSale), and open the page that
	// sells it.
	browserSale = "/test/sale"
	// browserAdvanceClock is where they move the Turnstile UI's clock forward, by the
	// minutes query parameter, so that the pass a visitor holds (D-208) can expire
	// without the check waiting half an hour.
	browserAdvanceClock = "/test/advance-clock"
)

// browserClock is the Turnstile UI's clock for the browser checks: the real one,
// moved forward by what the checks ask. The browser keeps the pass cookie by its own
// clock, which stays behind this one, so a pass the server has let expire is still
// sent, and refused.
type browserClock struct {
	mu     sync.Mutex
	offset time.Duration
}

func (c *browserClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().Add(c.offset)
}

func (c *browserClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset += d
}

// auditBehindItem is the open attention item the core raises while n changes'
// audit entries wait in the outbox, worded as the core words it.
func auditBehindItem(n int) *viewsv1.AttentionItem {
	return &viewsv1.AttentionItem{
		Id: 70, Kind: kindAuditLogBehind, Subject: "audit-log",
		Detail: strconv.Itoa(n) + " changes are waiting to enter the audit log; OpenFief keeps retrying. Check the database's health.",
		State:  viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN, Group: viewsv1.AttentionItemGroup_ATTENTION_ITEM_GROUP_DATA_COMING_IN,
	}
}

// setAuditBehind puts the audit-log-behind item among the fake's items, with n
// changes waiting, or takes it away when n is zero.
func (f *fakeAttention) setAuditBehind(n int) {
	f.mu.Lock()
	f.items = slices.DeleteFunc(f.items, func(it *viewsv1.AttentionItem) bool { return it.GetKind() == kindAuditLogBehind })
	f.mu.Unlock()
	if n > 0 {
		f.add(auditBehindItem(n))
	}
}

// browserInboxItems adds an item of each kind the Inbox settles in place
// or shows evidence for (D-196): tickers to confirm, a flagged price check,
// a sync that keeps failing, missing prices, an unmapped broker account and a flagged
// balance assertion, so the browser checks see each at phone width.
func browserInboxItems(h *harness) {
	tickerItems(h)
	priceCheckItem(h)
	syncItem(h, 40, "xtb-main")
	missingPrices(h)
	h.attention.add(proposalItem(viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN))
	h.attention.add(&viewsv1.AttentionItem{
		Id: 60, Kind: kindBrokerUnmapped, Subject: "ibkr-main", Detail: "last seen 2026-03-31",
		State: viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN, Group: viewsv1.AttentionItemGroup_ATTENTION_ITEM_GROUP_DATA_COMING_IN,
		ConnectorInstance: "ibkr-main",
	}, &viewsv1.AttentionItem{
		Id: 50, Kind: kindAssertion, Subject: accountID + "/2026-03-15/cash:EUR", Detail: "reported 100.00, derived 90.00",
		State: viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN, Group: viewsv1.AttentionItemGroup_ATTENTION_ITEM_GROUP_NUMBERS_TO_CHECK,
		AccountId: accountID, AccountIds: []string{accountID}, OwnerResolves: true,
	})
}

// browserTheses gives the served core a draft thesis of two versions (D-229), so
// the Theses page and its version history show something at phone width.
func browserTheses(h *harness) {
	id := h.theses.seed(&thesisv1.ThesisDraft{
		Statement: "A seeded draft: the world fund keeps compounding.", Instruments: []string{"Synthetic Fund"}, Horizon: thesisv1.Horizon_HORIZON_LONG_TERM,
		Invalidation: []string{"Its fees double."}, Sources: []string{"The show card for Synthetic Fund."},
	})
	h.theses.seedEdit(id, &thesisv1.ThesisDraft{
		Statement: "A seeded draft, edited: the world fund keeps compounding, and its fees stay low.", Instruments: []string{"Synthetic Fund"},
		Horizon: thesisv1.Horizon_HORIZON_SHORT_TERM, Invalidation: []string{"Its fees double.", "It stops being listed."},
		Sources: []string{"The show card for Synthetic Fund."},
	})
}

// browserHarness is the UI a browser sees, over a core that asks for approvals of the
// test-only kind and one for a new fief (D-244). With OPENFIEF_UI_TURNSTILE it is over one that asks for
// none, and the Ask box has Turnstile in front of its model (D-208), checked by a fake
// Cloudflare that takes the tokens a fake widget makes ("ok-...").
func browserHarness(t *testing.T, clock *browserClock) *harness {
	t.Helper()
	if os.Getenv(browserTurnstile) != "" {
		cloudflare := newFakeSiteverify(t)
		return newHarnessWith(t, nil, func(c *Config) { c.Turnstile, c.Now = cloudflare.config(), clock.now })
	}
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews = append(FiefApprovalViews(), testApprovalView()) })
	browserApprovals(h)
	return h
}

// browserFiefChanges has the served core take changes of the fiefs, a lower mode holding at once, and gives it
// a fief for each page that no other one shows: one that is approved and not open yet, one that fell to its drawdown
// limit, and one that holds nothing.
func browserFiefChanges(h *harness) {
	h.changes.useChanges()
	h.changes.holds = &viewsv1.FiefChanged{EndedOrders: 1}
	made := func(id string, s viewsv1.FiefState) *viewsv1.Fief {
		return &viewsv1.Fief{
			Id: id, State: s, StateSince: fiefTime(100), AgentId: "agent-forest", SleeveId: "sleeve-offensive", SleeveName: "Offensive", AccountId: accountID, AccountName: "Agents EUR",
			Connected: true, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Lease: eur("500.00"), Usage: noUsage("500.00"), Gains: viewsv1.FiefGains_FIEF_GAINS_SWEEP,
			DrawdownLimitPercentOfPeak: "20", Rules: madeUpRules(), RulesVersion: 1, Thesis: madeUpThesis("Synthetic Fund keeps compounding, and its fees stay low."),
		}
	}
	fallen := made("fief-fallen", viewsv1.FiefState_FIEF_STATE_SUSPENDED)
	fallen.Suspension, fallen.Usage.Shortfall = viewsv1.FiefSuspension_FIEF_SUSPENSION_DRAWDOWN_LIMIT, eur("15.00")
	fallen.Usage.Total, fallen.Usage.Left, fallen.Usage.ShortfallPercentOfLease, fallen.Usage.TotalPercentOfLease = eur("15.00"), eur("485.00"), "3", "3"
	fallen.LatestValue = &viewsv1.FiefLatestValue{Value: eur("390.00"), Peak: eur("500.00"), FallPercentOfPeak: "22", OldestPriceOn: "2026-03-05"}
	h.fiefs.unlisted = append(h.fiefs.unlisted, made("fief-approved", viewsv1.FiefState_FIEF_STATE_APPROVED), fallen, made("fief-empty", viewsv1.FiefState_FIEF_STATE_ACTIVE))
}

// TestServeForBrowser serves the UI over the in-memory fakes on the
// address in OPENFIEF_UI_SERVE (such as localhost:8099) until the test's
// deadline, for the browser checks in scripts/ui-browser.mjs (task
// ui:browser): screenshots at phone and desktop width, no sideways scroll,
// an installable manifest. Without the variable it skips, so go test never
// listens on a port.
func TestServeForBrowser(t *testing.T) {
	t.Parallel()
	addr := os.Getenv("OPENFIEF_UI_SERVE")
	if addr == "" {
		t.Skip("set OPENFIEF_UI_SERVE to serve the UI over the fakes for a browser")
	}
	clock := &browserClock{}
	h := browserHarness(t, clock)
	h.read.locked(func() { h.read.modelOn = true })
	// The actions D-183 protects ask for a passkey check first, which the
	// browser checks run with a virtual authenticator.
	h.auth.locked(func() { h.auth.stale = true })
	browserInboxItems(h)
	browserTheses(h)
	h.fiefs.useFiefs()
	h.sales.fiefs = []*viewsv1.SaleFief{saleOfTwo()}
	h.sales.ordered = h.fiefs.onSale
	// The fief of the reapproval that waits.
	h.fiefs.unlisted = []*viewsv1.Fief{{Id: signedReapproval().Fief, Value: &viewsv1.FiefValue{Value: eur("4200.00"), Peak: eur("5600.00"), FallPercentOfPeak: "25"}}}
	browserFiefChanges(h)
	mux := http.NewServeMux()
	mux.Handle("/", h.handler)
	// The browser signs in here instead of with a passkey: the cookie comes
	// from a Set-Cookie header, as the UI's own sign-in sends it.
	mux.HandleFunc("GET "+browserSignIn, func(w http.ResponseWriter, r *http.Request) {
		setSession(w, ownerSession, issued(identityv1.SessionScope_SESSION_SCOPE_OWNER))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("GET "+browserSignInViewer, func(w http.ResponseWriter, r *http.Request) {
		setSession(w, emptyViewerSession, issued(identityv1.SessionScope_SESSION_SCOPE_READ))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	// Here the browser gets a session the core no longer accepts, as one
	// that expired or was revoked (D-151's wipe when the session ends).
	mux.HandleFunc("GET "+browserSignInReader, func(w http.ResponseWriter, r *http.Request) {
		token := demoSession
		if r.URL.Query().Has("theses") {
			token = viewerSession
		}
		setSession(w, token, issued(identityv1.SessionScope_SESSION_SCOPE_READ))
		http.Redirect(w, r, fiefsPath, http.StatusSeeOther)
	})
	mux.HandleFunc("GET "+browserEndedSession, func(w http.ResponseWriter, r *http.Request) {
		setSession(w, "session-ended", issued(identityv1.SessionScope_SESSION_SCOPE_OWNER))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("GET "+browserAskModel, func(w http.ResponseWriter, r *http.Request) {
		browserSetUpAskModel(h.askModel, r.URL.Query().Get("tiers"), r.URL.Query().Get("opinions") == "1")
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("GET "+browserAdvanceClock, func(w http.ResponseWriter, r *http.Request) {
		minutes, err := strconv.Atoi(r.URL.Query().Get("minutes"))
		if err != nil || minutes < 0 {
			http.Error(w, "minutes is a whole number", http.StatusBadRequest)
			return
		}
		clock.advance(time.Duration(minutes) * time.Minute)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET "+browserAuditBehind, func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.URL.Query().Get("n"))
		if err != nil {
			n = 0 // no count takes the item away
		}
		h.attention.setAuditBehind(n)
		http.Redirect(w, r, "/settings/audit", http.StatusSeeOther)
	})
	mux.HandleFunc("GET "+browserSale, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, browserSetUpSale(h.sales, r.URL.Query().Get("is")), http.StatusSeeOther)
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: time.Second}
	stop := 10 * time.Minute
	if deadline, ok := t.Deadline(); ok {
		stop = time.Until(deadline) - serveMargin
	}
	timer := time.AfterFunc(stop, func() {
		if err := srv.Close(); err != nil {
			t.Log(err)
		}
	})
	defer timer.Stop()
	t.Logf("serving the UI over the fakes on http://%s", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		t.Fatal(err)
	}
}
