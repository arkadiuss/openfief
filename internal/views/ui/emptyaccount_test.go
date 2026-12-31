package ui

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const emptyAccount = "/accounts/" + accountID

// emptyHarness serves the account without data, at institution.
func emptyHarness(t *testing.T, institution string, files bool) *harness {
	t.Helper()
	h := newHarness(t)
	h.read.locked(func() { h.read.empty, h.read.institution = true, institution })
	h.statements.locked(func() { h.statements.noFiles = !files })
	return h
}

// TestFeedOf checks how an account's data is said to arrive.
func TestFeedOf(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.December, 31, 12, 0, 0, 0, time.UTC)
	flex := []string{"flex-main"}
	tests := []struct {
		name, institution string
		instances         []string
		files             bool
		status            *viewsv1.SyncStatus
		want              accountFeed
	}{
		{"no connector", bondInstitution, nil, false, nil, accountFeed{Way: feedNone}},
		{"bonds", bondInstitution, []string{"bonds-main"}, false, nil, accountFeed{Way: feedLots}},
		{"statement files", "xtb", []string{"xtb-main"}, true, nil, accountFeed{Way: feedFiles}},
		{"syncs and takes files", "ibkr", flex, true, &viewsv1.SyncStatus{NextSyncAt: "2026-12-31T18:00:00Z"}, accountFeed{Way: feedSync, Connector: "flex-main", Due: "2026-12-31 18:00 UTC"}},
		{"never synced, unplanned", "ibkr", flex, false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"failing", "ibkr", flex, false, &viewsv1.SyncStatus{Failures: 1, NextSyncAt: "2026-12-31T18:00:00Z"}, accountFeed{Way: feedSync, Connector: "flex-main", Failing: true}},
		{
			"synced without bringing any", "ibkr", flex, false, &viewsv1.SyncStatus{LastSuccessAt: "2026-12-31T06:00:00Z", NextSyncAt: "2026-12-31T18:00:00Z"},
			accountFeed{Way: feedSync, Connector: "flex-main", Due: "2026-12-31 18:00 UTC", Synced: "2026-12-31 06:00 UTC"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			statuses := []*viewsv1.SyncStatus{{ConnectorInstance: "nbp-fx", Failures: 2}}
			if tt.status != nil {
				tt.status.ConnectorInstance = "flex-main"
				statuses = append(statuses, tt.status)
			}
			if diff := cmp.Diff(tt.want, feedOf(tt.institution, tt.instances, tt.files, statuses, now)); diff != "" {
				t.Errorf("feedOf (-want +got):\n%s", diff)
			}
		})
	}
}

// TestEmptyAccountSaysItsFirstStep checks that the first tab of an account
// without data says how its data arrives and offers that one step, in place of
// its value, its holdings and its charts (D-314).
func TestEmptyAccountSaysItsFirstStep(t *testing.T) {
	t.Parallel()
	bonds := emptyHarness(t, bondInstitution, false).ownersPage(t, emptyAccount)
	wantBody(t, bonds, "No data yet</span>", "No bonds entered yet.", "OpenFief has no connection to the bond registry. Paste the table from the bond service, or enter your lots one by one.", `href="/accounts/acc-synthetic-1?tab=lots#bond-lot-title">Add your bonds</a>`)
	wantNoBody(t, bonds, "Gross, with cash", "Holdings on", "Over time", "not valued yet")
	files := emptyHarness(t, "xtb", true).ownersPage(t, emptyAccount)
	wantBody(t, files, "No statement uploaded yet.", `<a class="button primary" href="#upload">Upload a statement</a>`, `id="upload"`)
	wantNoBody(t, files, "Sync now")
	h := emptyHarness(t, "ibkr", false)
	h.read.locked(func() { h.read.unbound = true })
	none := h.ownersPage(t, emptyAccount)
	wantBody(t, none, "Not set up</span>", "Nothing brings data into this account.", `href="/accounts#account-acc-synthetic-1">Connect a connector</a>`, "Enter a cash balance instead</a>")
	wantBody(t, h.ownersPage(t, accountsPath), `<tr id="account-acc-synthetic-1">`)
}

// TestEmptyAccountWaitsForItsSync checks what an account that a connector fills
// by itself says before its first sync, after one that failed or brought
// nothing, and after the owner started one.
func TestEmptyAccountWaitsForItsSync(t *testing.T) {
	t.Parallel()
	h := emptyHarness(t, "ibkr", true)
	next := time.Now().Add(time.Hour).UTC()
	status := func(st *viewsv1.SyncStatus) {
		st.ConnectorInstance = "ibkr-main"
		h.read.locked(func() { h.read.syncs = []*viewsv1.SyncStatus{st} })
	}
	const button = `<button type="submit">Sync now</button>`
	wantBody(t, h.ownersPage(t, emptyAccount), "Waiting for the first sync</span>", "Its first sync hasn't run yet.", "You can start it now.", button)
	status(&viewsv1.SyncStatus{NextSyncAt: next.Format(time.RFC3339)})
	wantBody(t, h.ownersPage(t, emptyAccount), "ibkr-main fills this account by itself.", `Its first sync is due at <span class="mono">`+when(next)+"</span>.", "Nothing to do, or start it now.", button)
	status(&viewsv1.SyncStatus{Failures: 1})
	failing := h.ownersPage(t, emptyAccount)
	wantBody(t, failing, "Sync failing</span>", "but its last sync failed. OpenFief tries again by itself.", button)
	wantNoBody(t, failing, "Nothing to do", "Waiting for the first sync")
	status(&viewsv1.SyncStatus{LastSuccessAt: "2026-03-31T06:00:00Z", NextSyncAt: next.Format(time.RFC3339)})
	synced := h.ownersPage(t, emptyAccount)
	wantBody(t, synced, "Its last sync, on 2026-03-31 06:00 UTC, brought nothing for this account.", "which account at your broker is booked here", button)
	wantNoBody(t, synced, "Waiting for the first sync")
	started := h.ownersPage(t, emptyAccount+"?syncing=1")
	wantBody(t, started, "ibkr-main is syncing now.")
	wantNoBody(t, started, button)
}

// TestSyncNow checks that "Sync now" starts a sync of the account's connector
// for the owner alone, and that a refusal shows the core's reason there.
func TestSyncNow(t *testing.T) {
	t.Parallel()
	h := emptyHarness(t, "ibkr", true)
	const at = emptyAccount + "/sync"
	wantStatus(t, h.serve(t, withSession(formPost(at, url.Values{"instance": {"ibkr-main"}}), readSession)), http.StatusForbidden)
	wantStatus(t, h.serve(t, withSession(formPost(at, url.Values{}), ownerSession)), http.StatusBadRequest)
	wantGoesTo(t, h.serve(t, withSession(formPost(at, url.Values{"instance": {"ibkr-main"}}), ownerSession)), emptyAccount+"?syncing=1")
	if diff := cmp.Diff([]string{"ibkr-main"}, h.syncs.retried); diff != "" {
		t.Errorf("syncs started (-want +got):\n%s", diff)
	}
	busy := h.serve(t, withSession(formPost(at, url.Values{"instance": {"busy-main"}}), ownerSession))
	wantStatus(t, busy, http.StatusServiceUnavailable)
	wantBody(t, busy, errSyncRuns.Error(), "Nothing has arrived yet.")
}

// TestEmptyAccountForAViewer checks that someone who can't bring data in sees
// that there is none and no step to take.
func TestEmptyAccountForAViewer(t *testing.T) {
	t.Parallel()
	for _, institution := range []string{bondInstitution, "xtb", "ibkr"} {
		h := emptyHarness(t, institution, true)
		rec := h.serve(t, withSession(request(http.MethodGet, emptyAccount, ""), readSession))
		wantBody(t, rec, "No data yet.", "Nothing has been booked in this account.")
		wantNoBody(t, rec, "Add your bonds", "Upload a statement", "Sync now", "Connect a connector", "Enter a cash balance", "head-actions")
	}
}

// TestEntryActionInTheHead checks that an account's entry action sits in its
// head on every tab, with data or without (D-314).
func TestEntryActionInTheHead(t *testing.T) {
	t.Parallel()
	const add = `<a class="button primary" href="/accounts/acc-synthetic-1?tab=lots#bond-lot-title">Add bond lot</a>`
	h := bondHarness(t)
	for _, tab := range accountTabs() {
		wantBody(t, h.ownersPage(t, emptyAccount+"?tab="+tab.Key), add)
	}
	wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, emptyAccount, ""), readSession)), "Add bond lot")
	wantNoBody(t, h.ownersPage(t, emptyAccount), "No bonds entered yet.")
}
