package ui

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestPluginsPage checks that a session of either scope sees the installed
// plugins with their capabilities, trust, signer and status, reached from
// the navigation, and that the page offers nothing that changes a plugin
// (D-46): its only form is the header's sign-out.
func TestPluginsPage(t *testing.T) {
	t.Parallel()
	for _, token := range []string{ownerSession, readSession, demoSession} {
		t.Run(token, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			rec := h.serve(t, withSession(request(http.MethodGet, "/plugins", ""), token))
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, `href="/plugins"`, "Installed plugins",
				"ibkr-main", "connector", "Unreviewed", "Signed by OpenFief", "openfief-ci", "Running", "sha256:a1a1",
				"ui-local", "requests view", "Blocked", "Refused", "UntrustedSigner", ">Blocked</span>",
				"OpenFief couldn&#39;t verify the signature of its image",
				"Signed only by a signer you don't trust:", "the image may be forged",
				"https://example.com/stranger/.github/workflows/sign.yml@refs/heads/main (issuer https://token.actions.githubusercontent.com)")
			if forms := strings.Count(rec.Body.String(), "<form"); forms != 1 {
				t.Errorf("%d forms on the plugins page, want only sign-out", forms)
			}
			wantNoBody(t, rec, "<button type=\"submit\">", `action="/plugins`, "SignatureNotVerified")
			// Only the owner is told what to type; the others read whose step it is.
			if step := "kubectl -n openfief describe plugin.openfief.io/ui-local"; token == ownerSession {
				wantBody(t, rec, step, "openfief plugin install &lt;name&gt;")
				wantNoBody(t, rec, "Only the owner can do this.")
			} else {
				wantBody(t, rec, "Only the owner can do this.")
				wantNoBody(t, rec, step, "openfief plugin install")
			}
			// The session reads the settings and the open attention items, then the plugins and their syncs.
			if got := seen(h.read, func() []string { return h.read.bearers }); len(got) != 4 || slices.ContainsFunc(got, func(b string) bool { return b != "Bearer "+token }) {
				t.Errorf("read API bearers = %q, want the session's token four times", got)
			}
		})
	}
}

// TestPluginsPageMarketData checks that the plugins page shows the owner
// which plugin is a market-data connector and so learns every instrument
// they hold (D-123), and only that one.
func TestPluginsPageMarketData(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/plugins", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	body := rec.Body.String()
	_, after, found := strings.Cut(body, "prices-main")
	row, _, _ := strings.Cut(after, "</tr>")
	if !found || !strings.Contains(row, "Market data") || !strings.Contains(row, "every instrument you hold") {
		t.Errorf("prices-main's row doesn't say it learns what the owner holds:\n%s", row)
	}
	if !strings.Contains(row, `Books for <span class="mono ident">eodhd</span> only.`) {
		t.Errorf("the market-data connector's row doesn't name the institution it books for (D-182):\n%s", row)
	}
	if !strings.Contains(row, `Asks to book for <span class="mono ident">eodhd-eu</span>; not approved`) {
		t.Errorf("the market-data connector's row doesn't name the institution its grant doesn't approve (D-185):\n%s", row)
	}
	if n := strings.Count(body, ">Market data<"); n != 1 {
		t.Errorf("%d plugins marked as market data, want 1", n)
	}
}

// TestPluginsPageDeliveries checks that the plugins page shows the owner
// which bond terms and index levels (D-179) and index readings (D-186) a
// connector delivers are stored, as its grant approves, and which are
// dropped for want of approval.
func TestPluginsPageDeliveries(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/plugins", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	body := rec.Body.String()
	_, after, found := strings.Cut(body, "prices-main")
	row, _, _ := strings.Cut(after, "</tr>")
	if !found || !strings.Contains(row, ">Index levels<") || !strings.Contains(row, "Delivers Polish treasury bond series terms; not approved, so they are dropped.") {
		t.Errorf("prices-main's row doesn't show its index levels stored and its bond terms dropped:\n%s", row)
	}
	if !strings.Contains(row, "Delivers index readings such as CPI; not approved, so they are dropped.") {
		t.Errorf("prices-main's row doesn't show its index readings dropped:\n%s", row)
	}
	if n := strings.Count(body, ">Bond terms<") + strings.Count(body, ">Index readings<"); n != 0 {
		t.Errorf("%d plugins marked as delivering bond terms, want none approved", n)
	}
}

// missingPrices has prices-main's last sync end without prices, its request
// limit used up, with the open item the core raises for it.
func missingPrices(h *harness) {
	h.read.locked(func() {
		h.read.syncs = []*viewsv1.SyncStatus{{
			ConnectorInstance: "prices-main", LastSuccessAt: "2026-03-31T18:00:00Z", LastPricesAt: "2026-03-30T18:00:00Z", BroughtNoPrices: true,
			MissingPrices: []*viewsv1.MissingPrices{{Kind: viewsv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP, Count: 5}},
		}}
	})
	h.attention.add(&viewsv1.AttentionItem{
		Id: 45, Kind: kindPricesMissing, Subject: "prices-main/quota-used-up", ConnectorInstance: "prices-main",
		Detail: "5 instruments and indices got no new prices in a sync. OpenFief asks for them first in the next sync, what you hold before the rest.",
		State:  viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN, Group: viewsv1.AttentionItemGroup_ATTENTION_ITEM_GROUP_DATA_COMING_IN,
	})
}

// TestPluginsPageWithoutSyncStatuses checks that a core that can't say how the
// syncs stand still has the page list the plugins with who signed them, without
// the notes on their syncs, and say that it can't tell whether prices are missing:
// only then, and only with a market-data connector.
func TestPluginsPageWithoutSyncStatuses(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	missingPrices(h)
	const cantTell = "OpenFief can't tell right now whether prices are missing."
	page := func() *httptest.ResponseRecorder {
		rec := h.serve(t, withSession(request(http.MethodGet, "/plugins", ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		return rec
	}
	if strings.Contains(page().Body.String(), cantTell) {
		t.Error("the page says that it can't tell, though the core said how the syncs stand")
	}
	h.read.locked(func() { h.read.syncsUnavailable = true })
	rec := page()
	wantBody(t, rec, "prices-main", "sha256:c3c3", "Signed by OpenFief&#39;s CI", cantTell)
	if strings.Contains(rec.Body.String(), "Prices missing") {
		t.Error("the page has a note on a sync the core said nothing about")
	}
	h.read.locked(func() { h.read.noMarketData = true })
	if strings.Contains(page().Body.String(), cantTell) {
		t.Error("the page speaks of prices though no plugin brings any")
	}
}

// TestInboxMissingPrices checks the Inbox's item about missing prices: its
// reason, how many, that the next sync asks for them first, and the way to
// the plugins page.
func TestInboxMissingPrices(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	missingPrices(h)
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "The request limit of prices-main for the day was used up",
		"5 instruments and indices got no new prices in a sync. OpenFief asks for them first in the next sync, what you hold before the rest.", "Open the plugins")
}

// TestPluginsPageMissingPrices checks that the plugins page says in a
// market-data connector's status why prices were missing in the last day, what the
// owner can do, and that its last sync brought none; and says nothing of it
// for the others, or for a session that may not see the connector's syncs.
func TestPluginsPageMissingPrices(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	page := func() string {
		rec := h.serve(t, withSession(request(http.MethodGet, "/plugins", ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		return rec.Body.String()
	}
	if body := page(); strings.Contains(body, "Prices missing") {
		t.Errorf("the page says prices are missing without a sync that said so:\n%s", body)
	}
	missingPrices(h)
	_, after, _ := strings.Cut(page(), "prices-main")
	row, rest, _ := strings.Cut(after, "</tr>")
	for _, want := range []string{
		"Prices missing", "prices-main used up its request limit for the day: 5 instruments and indices got no new prices in a sync.",
		"OpenFief asks for them first in the next sync, what you hold before the rest.", "A larger plan with the provider raises the limit.",
		"The last sync, at 2026-03-31T18:00:00Z, brought no prices. The last one that did was at 2026-03-30T18:00:00Z.",
	} {
		if !strings.Contains(row, want) {
			t.Errorf("prices-main's row lacks %q:\n%s", want, row)
		}
	}
	if strings.Contains(rest, "Prices missing") {
		t.Errorf("another plugin says prices are missing:\n%s", rest)
	}
}

// TestPluginsPageUnavailable checks that a core that can't read its
// cluster leaves a sentence on the plugins and settings pages instead of
// failing them.
func TestPluginsPageUnavailable(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.read.locked(func() { h.read.pluginsUnavailable = true })
	for _, path := range []string{"/plugins", "/settings"} {
		rec := h.serve(t, withSession(request(http.MethodGet, path, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "Installed plugins", "be read now")
		wantNoBody(t, rec, "ibkr-main")
	}
}

// TestSettingsShowsPlugins checks that the owner's settings page lists the
// installed plugins next to the owner's other settings.
func TestSettingsShowsPlugins(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/settings", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Installed plugins", "ibkr-main", "Signed by OpenFief", "ui-local", "Refused", "Script tokens")
}

// TestPluginsPageNeedsASession checks that /plugins sends a browser
// without a session to the login page before calling the core.
func TestPluginsPageNeedsASession(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, request(http.MethodGet, "/plugins", ""))
	wantStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); got != "/login?next=%2Fplugins" {
		t.Errorf("Location = %q, want /login, leading back", got)
	}
	if got := seen(h.read, func() []string { return h.read.bearers }); len(got) != 0 {
		t.Errorf("read API called without a session: %q", got)
	}
}

// TestTransactionsMarkRemovedInstance checks that an account's transactions
// name the connector instance that brought each in and mark one that is no
// longer installed (D-58), on the page and in the next page's fragment.
func TestTransactionsMarkRemovedInstance(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, r := range []*http.Request{
		request(http.MethodGet, "/accounts/"+accountID+"?tab=transactions", ""),
		htmx(request(http.MethodGet, "/accounts/"+accountID+"/transactions?page_token=page-2", "")),
	} {
		rec := h.serve(t, withSession(r, readSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, "synthetic", "ibkr-old", `class="pill pill-neutral removed"`, "removed instance")
		wantNoBody(t, rec, "plugin:ibkr-old:ibkr")
	}
}
