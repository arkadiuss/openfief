package ui

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// dayOneHarness serves three accounts without data: treasury bonds with a
// connector, and two that nothing feeds.
func dayOneHarness(t *testing.T) *harness {
	t.Helper()
	h := emptyHarness(t, bondInstitution, false)
	h.read.locked(func() {
		h.read.moreAccounts = []*viewsv1.Account{{Id: "bank", Name: "Synthetic bank", Institution: "synthetic-bank", Sleeve: "core"}, {Id: "other", Name: "Other", Institution: "ibkr", Sleeve: "core"}}
	})
	return h
}

// TestOverviewOnDayOne checks that the overview lists each account with its
// next step in place of the total and the charts while none has data (D-314),
// and its usual cards once one has.
func TestOverviewOnDayOne(t *testing.T) {
	t.Parallel()
	h := dayOneHarness(t)
	rec := h.ownersPage(t, "/")
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Nothing is valued yet: 3 accounts wait for their first data.", "Get your data in", "0 of 3 accounts have data",
		`<li class="next"><div><p class="step-title"><a href="/accounts/acc-synthetic-1">Synthetic brokerage</a>`, "Its bonds are pasted or entered by hand, and none is there yet.",
		`<a class="button primary" href="/accounts/acc-synthetic-1?tab=lots#bond-lot-title">Add bonds</a>`,
		`<a class="button" href="/accounts#account-bank">Connect a connector</a>`, "Add another account</a>")
	wantNoBody(t, rec, "hero-title", `id="over-time"`, "Nothing needs you.")

	h.read.locked(func() { h.read.withData = "bank" })
	rec = h.ownersPage(t, "/")
	wantBody(t, rec, "hero-title", `id="over-time"`)
	wantNoBody(t, rec, "Get your data in", "wait for their first data")
}

// TestOverviewStopsAtTheFirstData checks that the owner's overview reads no
// further account once one has data: the core loads all of an account's
// transactions to tell.
func TestOverviewStopsAtTheFirstData(t *testing.T) {
	t.Parallel()
	h := dayOneHarness(t)
	h.read.locked(func() { h.read.withData = "bank" })
	h.ownersPage(t, "/")
	h.read.locked(func() {
		if slices.Contains(h.read.asked, "other") || !slices.Contains(h.read.asked, "bank") {
			t.Errorf("accounts read: %v, want none after bank, which has data", h.read.asked)
		}
	})
}

// TestViewersOverviewOnDayOne checks that a viewer's overview lists the
// accounts they may see, and no step, in place of the total and the charts
// while none of those has data, and its usual cards once one has.
func TestViewersOverviewOnDayOne(t *testing.T) {
	t.Parallel()
	h := dayOneHarness(t)
	noStep := []string{"hero-title", `id="over-time"`, "Get your data in", "Add bonds", "Connect a connector", "Sync now", "first data"}
	overview := func(session string) *httptest.ResponseRecorder {
		return h.serve(t, withSession(request(http.MethodGet, "/", ""), session))
	}
	rec := overview(readSession)
	wantBody(t, rec, "No data yet.</h2>", "Nothing has been booked in these accounts. Their holdings and value show here once the owner brings the data in.",
		`<a href="/accounts/acc-synthetic-1">Synthetic brokerage</a>`, `<a href="/accounts/bank">Synthetic bank</a>`, `<a href="/accounts/other">Other</a>`)
	wantNoBody(t, rec, noStep...)

	h.read.locked(func() { h.read.withData = "bank" })
	// The one account this viewer may see has none, whatever the others have.
	rec = overview(viewerSession)
	wantBody(t, rec, "No data yet.</h2>", "Nothing has been booked in this account. Its holdings and value show here once the owner brings its data in.", ">Granted brokerage</a>")
	wantNoBody(t, rec, noStep...)
	wantNoBody(t, rec, "Synthetic bank")

	rec = overview(readSession)
	wantBody(t, rec, "hero-title", `id="over-time"`)
	wantNoBody(t, rec, "No data yet.</h2>")
}

// TestWizardEndsWithFirstData checks that the wizard's last step lists every
// account with its next step, those with data ticked.
func TestWizardEndsWithFirstData(t *testing.T) {
	t.Parallel()
	h := dayOneHarness(t)
	h.read.locked(func() { h.read.withData = "bank" })
	wantBody(t, h.ownersPage(t, "/setup?step=done"), `aria-current="step">First data</a>`, "1 of 3 accounts have data", `<li class="done">`, "Its first data is in.", "Add bonds</a>", "Go to the overview")
}

// TestFirstStepOfASyncedAccount checks that an account that syncs by itself
// asks nothing of the owner but may be synced at once.
func TestFirstStepOfASyncedAccount(t *testing.T) {
	t.Parallel()
	h := emptyHarness(t, "ibkr", true)
	const noChecks = "Nothing yet. Checks start once an account has data."
	wantNoBody(t, h.ownersPage(t, "/"), noChecks) // An open item shows instead.
	h.attention.items = nil
	rec := h.ownersPage(t, "/")
	wantBody(t, rec, "Nothing is valued yet: 1 account waits for its first data.", "0 of 1 account has data", "Waiting for the first sync</span>", "the first sync hasn't run yet.",
		`action="/accounts/acc-synthetic-1/sync"`, "Sync now</button>", noChecks)
	wantNoBody(t, rec, `class="next"`)
}
