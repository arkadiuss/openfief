package ui

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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
	two := []string{"old-main", "flex-main"}
	runs := []*viewsv1.Plugin{{Instance: "flex-main", Phase: "Running", Ready: true}}
	other := []*viewsv1.Plugin{{Instance: "nbp-fx", Phase: "Running", Ready: true}}
	in := func(phase string) []*viewsv1.Plugin { return []*viewsv1.Plugin{{Instance: "flex-main", Phase: phase}} }
	tests := []struct {
		name, institution string
		bound             []string
		installed         []*viewsv1.Plugin
		files             bool
		status            *viewsv1.SyncStatus
		want              accountFeed
	}{
		{"no connector", bondInstitution, nil, runs, false, nil, accountFeed{Way: feedNone}},
		{"bonds", bondInstitution, flex, runs, false, nil, accountFeed{Way: feedLots}},
		{"bonds bound twice", bondInstitution, two, runs, false, nil, accountFeed{Way: feedSeveral, Bonds: true}},
		{"statement files", "xtb", flex, runs, true, nil, accountFeed{Way: feedFiles, Ready: true}},
		{"statement files the core takes none of now", "xtb", flex, nil, false, nil, accountFeed{Way: feedFiles}},
		{"statement files bound twice", "xtb", two, runs, false, nil, accountFeed{Way: feedSeveral}},
		{"statement files, uninstalled", "xtb", flex, []*viewsv1.Plugin{}, false, nil, accountFeed{Way: feedMissing, Connector: "flex-main"}},
		{"bonds, uninstalled", bondInstitution, flex, other, false, nil, accountFeed{Way: feedMissing, Connector: "flex-main"}},
		{"bonds bound twice, uninstalled", bondInstitution, two, other, false, nil, accountFeed{Way: feedSeveral, Bonds: true}},
		{"an unknown institution, uninstalled", "synthetic-bank", flex, other, false, nil, accountFeed{Way: feedMissing, Connector: "flex-main"}},
		{"syncs, uninstalled", "ibkr", flex, other, false, &viewsv1.SyncStatus{Failures: 1}, accountFeed{Way: feedMissing, Connector: "flex-main", Syncs: true}},
		{"bonds, waits for approval", bondInstitution, flex, in("AwaitingApproval"), false, nil, accountFeed{Way: feedUnapproved, Connector: "flex-main"}},
		{"statement files, nothing granted", "xtb", flex, in("NothingGranted"), false, nil, accountFeed{Way: feedUnapproved, Connector: "flex-main"}},
		{"syncs, no grant", "ibkr", flex, in("NoGrant"), false, nil, accountFeed{Way: feedUnapproved, Connector: "flex-main"}},
		{"syncs, blocked", "ibkr", two, in("SignatureNotVerified"), true, nil, accountFeed{Way: feedStopped, Connector: "flex-main"}},
		{"statement files, starting", "xtb", flex, in("Progressing"), false, nil, accountFeed{Way: feedStarting, Connector: "flex-main", Diagnosable: true}},
		{"bonds, waits to be checked", bondInstitution, flex, in("Pending"), false, nil, accountFeed{Way: feedStarting, Connector: "flex-main"}},
		{"syncs, being removed", "ibkr", flex, in("Removing"), false, nil, accountFeed{Way: feedStopped, Connector: "flex-main"}},
		{"syncs, one waits and one runs", "ibkr", two, append([]*viewsv1.Plugin{{Instance: "old-main", Phase: "AwaitingApproval"}}, runs...), false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"syncs, its first instance uninstalled", "ibkr", two, runs, false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"a cluster that can't be read", "ibkr", flex, nil, false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"an unknown institution with files", "synthetic-bank", flex, runs, true, nil, accountFeed{Way: feedFiles, Ready: true}},
		{"an unknown institution without", "synthetic-bank", flex, runs, false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"syncs and takes files", "ibkr", flex, runs, true, &viewsv1.SyncStatus{NextSyncAt: "2026-12-31T18:00:00Z"}, accountFeed{Way: feedSync, Connector: "flex-main", Due: "2026-12-31 18:00 UTC"}},
		{"never synced, unplanned", "ibkr", flex, runs, false, nil, accountFeed{Way: feedSync, Connector: "flex-main"}},
		{"failing", "ibkr", flex, runs, false, &viewsv1.SyncStatus{Failures: 1, NextSyncAt: "2026-12-31T18:00:00Z"}, accountFeed{Way: feedSync, Connector: "flex-main", Failing: true}},
		{
			"synced without bringing any", "ibkr", flex, runs, false, &viewsv1.SyncStatus{LastSuccessAt: "2026-12-31T06:00:00Z", NextSyncAt: "2026-12-31T18:00:00Z"},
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
			if diff := cmp.Diff(tt.want, feedOf(tt.institution, tt.bound, tt.installed, tt.files, statuses, now)); diff != "" {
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
	wantBody(t, files, "Nothing has been booked yet.", `<a class="button primary" href="#upload">Upload a statement</a>`, `id="upload"`)
	wantNoBody(t, files, "Sync now")
	h := emptyHarness(t, "xtb", false)
	busy := h.ownersPage(t, emptyAccount)
	wantBody(t, busy, "Nothing has been booked yet.", "Its connector takes no file right now: look again in a moment.")
	wantNoBody(t, busy, `href="#upload"`, "Sync now")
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
}

// TestEmptyAccountWhileASyncRuns checks that the page says that a sync the owner
// started runs until an attempt ended since, and not for good.
func TestEmptyAccountWhileASyncRuns(t *testing.T) {
	t.Parallel()
	h := emptyHarness(t, "ibkr", true)
	now := time.Now().UTC()
	ago := func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
	page := func(started string, st *viewsv1.SyncStatus) *httptest.ResponseRecorder {
		st.ConnectorInstance = "ibkr-main"
		h.read.locked(func() { h.read.syncs = []*viewsv1.SyncStatus{st} })
		return h.ownersPage(t, emptyAccount+"?"+url.Values{"syncing": {started}}.Encode())
	}
	const button, runs = `<button type="submit">Sync now</button>`, "ibkr-main is syncing now."
	before := &viewsv1.SyncStatus{LastAttemptAt: ago(time.Hour), Failures: 1}
	for name, st := range map[string]*viewsv1.SyncStatus{"no attempt yet": {}, "a failure before": before} {
		rec := page(ago(time.Minute), st)
		if body := rec.Body.String(); !strings.Contains(body, runs) || strings.Contains(body, button) {
			t.Errorf("%s: the page doesn't say that the sync runs", name)
		}
	}
	failed := page(ago(2*time.Minute), &viewsv1.SyncStatus{LastAttemptAt: ago(time.Minute), Failures: 1})
	wantBody(t, failed, "Sync failing</span>", button)
	wantNoBody(t, failed, runs)
	empty := page(ago(2*time.Minute), &viewsv1.SyncStatus{LastAttemptAt: ago(time.Minute), LastSuccessAt: ago(time.Minute)})
	wantBody(t, empty, "brought nothing for this account.", button)
	wantNoBody(t, empty, runs)
	for _, started := range []string{ago(syncShownFor + time.Minute), ago(-time.Hour), "1"} {
		rec := page(started, &viewsv1.SyncStatus{})
		wantBody(t, rec, button)
		wantNoBody(t, rec, runs)
	}
}

// TestEmptyAccountConnectedTwice checks what an account says that more than one
// connector is bound to, whose lots and files the core refuses.
func TestEmptyAccountConnectedTwice(t *testing.T) {
	t.Parallel()
	for institution, takes := range map[string]string{"xtb": "files", bondInstitution: "lots"} {
		h := emptyHarness(t, institution, false)
		h.read.locked(func() { h.read.alsoBound = []string{"old-main"} })
		text := "This account is connected to more than one connector, so OpenFief can't tell which one takes its " + takes + ". Delete it on the Accounts page and add it again from one source."
		rec := h.ownersPage(t, emptyAccount)
		wantBody(t, rec, "Nothing has been booked yet.", text, `href="/accounts#account-acc-synthetic-1">Go to Accounts</a>`)
		wantNoBody(t, rec, "Sync now", "Add your bonds", `href="#upload"`)
		steps := h.ownersPage(t, "/")
		wantBody(t, steps, text, `href="/accounts#account-acc-synthetic-1">Go to Accounts</a>`)
		wantNoBody(t, steps, "Sync now")
	}
}

// TestEmptyAccountWhoseConnectorDoesNotRun checks that an account, and its row
// on the overview, names the connector bound to it that isn't installed, waits
// for approval or doesn't run, and never offers a second one where the core
// takes one alone.
func TestEmptyAccountWhoseConnectorDoesNotRun(t *testing.T) {
	t.Parallel()
	const (
		accounts = `href="/accounts#account-acc-synthetic-1">Go to Accounts</a>`
		plugins  = `href="/plugins">Go to Plugins</a>`
		connects = `href="/accounts#account-acc-synthetic-1">Connect a connector</a>`
		again    = "Its connector ibkr-main isn't installed. Install it again under the same name, or delete the account on the Accounts page and add it again."
	)
	waits := []*viewsv1.Plugin{{Instance: "ibkr-main", Phase: "AwaitingApproval"}}
	stopped := []*viewsv1.Plugin{{Instance: "ibkr-main", Phase: "InvalidConfig"}}
	tests := []struct {
		name, institution string
		installed         []*viewsv1.Plugin
		pill, text, link  string
	}{
		{"bonds, uninstalled", bondInstitution, []*viewsv1.Plugin{}, "Not set up</span>", again, accounts},
		{"files, uninstalled", "xtb", []*viewsv1.Plugin{}, "Not set up</span>", again, accounts},
		{"syncs, uninstalled", "ibkr", []*viewsv1.Plugin{}, "Not set up</span>", "Its connector ibkr-main isn't installed, so nothing arrives.", connects},
		{"bonds, waits", bondInstitution, waits, "Waits for approval</span>", "Its connector ibkr-main waits for your approval.", plugins},
		{"syncs, waits", "ibkr", waits, "Waits for approval</span>", "Its connector ibkr-main waits for your approval.", plugins},
		{"files, stopped", "xtb", stopped, "Not running</span>", "Its connector ibkr-main isn't running.", plugins},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := emptyHarness(t, tt.institution, false)
			h.read.locked(func() { h.read.plugins = tt.installed })
			for _, path := range []string{emptyAccount, "/"} {
				rec := h.ownersPage(t, path)
				wantBody(t, rec, tt.pill, tt.text, tt.link)
				wantNoBody(t, rec, "No connector is connected to it", "Sync now", "Add your bonds", "Add bonds</a>", "Upload a statement", "look again in a moment")
				if tt.link != connects {
					wantNoBody(t, rec, "Connect a connector")
				}
			}
		})
	}
}

// TestEmptyAccountWhoseConnectorStarts checks that an account says that its
// connector is starting, and is no step for the owner to take, and that it
// leads to the plugin's row while that shows how to see what keeps it from
// starting: a pod that keeps crashing stays in this phase.
func TestEmptyAccountWhoseConnectorStarts(t *testing.T) {
	t.Parallel()
	const (
		says = "Its connector ibkr-main is starting. Look again in a few minutes."
		how  = ` If it doesn't start, <a href="/plugins#plugin-ibkr-main">Plugins</a> shows how to see what keeps it from starting.`
	)
	for _, institution := range []string{bondInstitution, "xtb", "ibkr"} {
		for _, phase := range []string{"Progressing", "Pending"} {
			h := emptyHarness(t, institution, false)
			h.read.locked(func() { h.read.plugins = []*viewsv1.Plugin{{Instance: "ibkr-main", Phase: phase}} })
			for _, path := range []string{emptyAccount, "/"} {
				rec := h.ownersPage(t, path)
				wantBody(t, rec, `<span class="pill pill-neutral">Starting</span>`, says)
				wantNoBody(t, rec, "Go to Plugins", "Go to Accounts", "Connect a connector", "Sync now", "Not running", "Add bonds</a>", `class="next"`)
				if offered := strings.Contains(rec.Body.String(), says+how); offered != (phase == "Progressing") {
					t.Errorf("%s on %s: leads to the plugin's row: %t", phase, path, offered)
				}
			}
			rec := h.ownersPage(t, pluginsPath)
			wantBody(t, rec, `<tr id="plugin-ibkr-main">`)
			if shown := strings.Contains(rec.Body.String(), "describe pods -l openfief.io/plugin=ibkr-main"); shown != (phase == "Progressing") {
				t.Errorf("%s: the plugins page shows the command: %t", phase, shown)
			}
		}
	}
}

// TestAccountNamesTheReadThatFailed checks that a failed read of the plugins is
// logged as that, not as one of the transactions.
func TestAccountNamesTheReadThatFailed(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	h := newHarnessLogging(t, slog.New(slog.NewTextHandler(&logs, nil)))
	h.read.locked(func() { h.read.empty, h.read.pluginsFail = true, true })
	h.ownersPage(t, emptyAccount)
	if got := logs.String(); !strings.Contains(got, "method=ListPlugins") {
		t.Errorf("the log says %q, want method=ListPlugins", got)
	}
}

// TestSyncNow checks that "Sync now" starts a sync of the account's connector
// for the owner alone, and that a refusal shows the core's reason there.
func TestSyncNow(t *testing.T) {
	t.Parallel()
	h := emptyHarness(t, "ibkr", true)
	const at = emptyAccount + "/sync"
	wantStatus(t, h.serve(t, withSession(formPost(at, url.Values{"instance": {"ibkr-main"}}), readSession)), http.StatusForbidden)
	wantStatus(t, h.serve(t, withSession(formPost(at, url.Values{}), ownerSession)), http.StatusBadRequest)
	rec := h.serve(t, withSession(formPost(at, url.Values{"instance": {"ibkr-main"}}), ownerSession))
	wantStatus(t, rec, http.StatusSeeOther)
	started := rec.Header().Get("Location")
	if !strings.HasPrefix(started, emptyAccount+"?syncing=2") {
		t.Errorf("Sync now goes to %q, want the account with the time it started", started)
	}
	wantBody(t, h.ownersPage(t, started), "ibkr-main is syncing now.")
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

// TestNoLotEntryTheCoreRefuses checks that a bond account's head offers no lot
// entry, with data or without, while the core would refuse the lot.
func TestNoLotEntryTheCoreRefuses(t *testing.T) {
	t.Parallel()
	in := func(phase string) []*viewsv1.Plugin {
		return []*viewsv1.Plugin{{Instance: "ibkr-main", Phase: phase, Ready: phase == "Running"}}
	}
	tests := []struct {
		name      string
		unbound   bool
		alsoBound []string
		installed []*viewsv1.Plugin
		unknown   bool
		offered   bool
	}{
		{name: "no connector", unbound: true, installed: in("Running")},
		{name: "more than one", alsoBound: []string{"old-main"}, installed: in("Running")},
		{name: "not installed", installed: []*viewsv1.Plugin{}},
		{name: "not approved", installed: in("AwaitingApproval")},
		{name: "starting", installed: in("Progressing")},
		{name: "not running", installed: in("InvalidConfig")},
		{name: "running", installed: in("Running"), offered: true},
		{name: "a cluster that can't be read", unknown: true, offered: true},
	}
	for _, tt := range tests {
		for _, empty := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, empty %t", tt.name, empty), func(t *testing.T) {
				t.Parallel()
				h := bondHarness(t)
				h.read.locked(func() {
					h.read.empty, h.read.unbound, h.read.alsoBound = empty, tt.unbound, tt.alsoBound
					h.read.plugins, h.read.pluginsUnavailable = tt.installed, tt.unknown
				})
				rec := h.ownersPage(t, emptyAccount)
				wantStatus(t, rec, http.StatusOK)
				wantBody(t, rec, "Enter cash balance</a>")
				if offered := strings.Contains(rec.Body.String(), "Add bond lot</a>"); offered != tt.offered {
					t.Errorf("the head offers a lot entry: %t, want %t", offered, tt.offered)
				}
			})
		}
	}
}
