package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestReturnPage checks which addresses the login page leads to: a page of this
// UI with the parameters that choose what it shows, and nothing else.
func TestReturnPage(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]string{
		"/":                              "/",
		"/inbox":                         "/inbox",
		"/inbox/approvals/ap-1":          "/inbox/approvals/ap-1",
		"/accounts/acc-1?tab=cash":       "/accounts/acc-1?tab=cash",
		"/accounts/a%20b":                "/accounts/a%20b",
		"/settings/audit?actor=owner":    "/settings/audit?actor=owner",
		"/inbox?granted=x&view=done":     "/inbox?view=done",
		"/?q=what+should+I+buy%3F":       "/",
		"/?over=performance&q=anything":  "/?over=performance",
		"/inbox?view=done&view=anything": "/inbox?view=done",
		// Another host or scheme, however it is written.
		"":                            "",
		"https://evil.example/inbox":  "",
		"//evil.example/inbox":        "",
		"///settings":                 "",
		`/\evil.example`:              "",
		`\\evil.example`:              "",
		"/%5Cevil.example":            "",
		"/%2Fevil.example":            "",
		"/%252Fevil.example":          "",
		"javascript:alert(1)":         "",
		"inbox":                       "",
		"/\t/evil.example":            "",
		"/inbox\r\nSet-Cookie:%20a=b": "",
		"/accounts/%0d%0aX:%20y":      "",
		"/%00":                        "",
		// Hidden steps and pages that aren't there.
		"/inbox/../login":     "",
		"/inbox/%2e%2e/login": "",
		"/accounts/":          "",
		"/accounts//":         "",
		"/nowhere":            "",
		"/inbox?view=%zz":     "",
		// What signs in or out, acts, or is part of a page.
		"/login":                        "",
		"/login?next=/login":            "",
		"/open?next=/open":              "",
		"/logout":                       "",
		"/enroll":                       "",
		"/ask?q=anything":               "",
		"/allocation":                   "",
		"/accounts/acc-1/tab":           "",
		"/static/app.js":                "",
		"/v1/accounts":                  "",
		"/" + strings.Repeat("a", 2000): "",
	} {
		if got := returnPage(raw); got != want {
			t.Errorf("returnPage(%q) = %q, want %q", raw, got, want)
		}
	}
}

// TestReturnPagesExist checks that every page signing in may lead to is one the
// UI has, answered only with a session.
func TestReturnPagesExist(t *testing.T) {
	t.Parallel()
	for _, page := range returnPages() {
		h := newHarness(t)
		path := strings.ReplaceAll(page, anySegment, "x")
		if got := returnPage(path); got != path {
			t.Errorf("returnPage(%q) = %q, want the page itself", path, got)
		}
		rec := h.serve(t, request(http.MethodGet, path, ""))
		if rec.Code != http.StatusSeeOther || !strings.HasPrefix(locationOf(rec), loginPath) {
			t.Errorf("GET %s without a session = %d, want a redirect to the login page", path, rec.Code)
		}
	}
}

// TestLoginLeadsBack follows a page opened without a session: to the login page,
// which names it in the passkey button and the demo's form, and from there to the
// page. What the browser hands on is read anew, so an address someone else wrote
// leads to the overview.
func TestLoginLeadsBack(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.auth.locked(func() { h.auth.demo = true })
	const page = "/accounts/" + accountID + "?tab=cash"
	rec := h.serve(t, request(http.MethodGet, page, ""))
	wantStatus(t, rec, http.StatusSeeOther)
	login := locationOf(rec)
	if want := loginPath + "?next=" + url.QueryEscape(page); login != want {
		t.Fatalf("Location = %q, want %q", login, want)
	}
	rec = h.serve(t, request(http.MethodGet, login, ""))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `data-next="`+page+`"`, `name="next" value="`+page+`"`)
	for next, want := range map[string]string{page: page, "//evil.example": "/", "/login?next=/login": "/", "": "/"} {
		rec = h.serve(t, form("/login/demo", url.Values{nextParam: {next}}.Encode()))
		if got := locationOf(rec); got != want {
			t.Errorf("a demo login for %q leads to %q, want %q", next, got, want)
		}
	}
	rec = h.serve(t, request(http.MethodGet, "/login?next="+url.QueryEscape("//evil.example"), ""))
	wantNoBody(t, rec, "evil.example", "data-next")
}

// from marks r as a navigation that site, a Sec-Fetch-Site value, led to.
func from(site string, r *http.Request) *http.Request {
	r.Header.Set("Sec-Fetch-Site", site)
	return r
}

// TestLinkFromAnotherSite follows a link in a mail to a page, which arrives
// without the session cookie whether or not the person is signed in: the UI opens
// the page once more itself. A signed-in browser then sends its cookie and gets
// the page; another one gets the ways in, and never goes round again.
func TestLinkFromAnotherSite(t *testing.T) {
	t.Parallel()
	for _, page := range []string{"/", "/inbox?view=done"} {
		for _, site := range []string{"cross-site", "same-site"} {
			h := newHarness(t)
			rec := h.serve(t, from(site, request(http.MethodGet, page, "")))
			wantStatus(t, rec, http.StatusSeeOther)
			rec = h.serve(t, from(site, request(http.MethodGet, locationOf(rec), "")))
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, `<meta http-equiv="refresh" content="0;url=`+page+`">`, `href="`+page+`"`)
			// A signed-in person's copy for offline reading stays.
			wantNoBody(t, rec, "data-offline-wipe", "Sign in with passkey")

			wantStatus(t, h.serve(t, from("same-origin", withSession(request(http.MethodGet, page, ""), ownerSession))), http.StatusOK)

			rec = h.serve(t, from("same-origin", request(http.MethodGet, page, "")))
			wantStatus(t, rec, http.StatusSeeOther)
			rec = h.serve(t, from("same-origin", request(http.MethodGet, locationOf(rec), "")))
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, "Sign in with passkey")
			wantNoBody(t, rec, `http-equiv="refresh"`)
		}
	}
	h := newHarness(t)
	rec := h.serve(t, from("cross-site", request(http.MethodGet, "/open?next="+url.QueryEscape("https://evil.example"), "")))
	if got := locationOf(rec); rec.Code != http.StatusSeeOther || got != loginPath {
		t.Errorf("another host's page: %d to %q, want the login page and nothing of it", rec.Code, got)
	}
}

// TestLoginAddress checks which page the login page is told: the one asked for,
// for a part of a page the page it is on, and none for an action or for a page
// on another host.
func TestLoginAddress(t *testing.T) {
	t.Parallel()
	on := func(current string) *http.Request {
		r := htmx(request(http.MethodGet, "/allocation?by=currency", ""))
		r.Header.Set(hxCurrentURL, current)
		return r
	}
	for _, tt := range []struct {
		name string
		r    *http.Request
		want string
	}{
		{"the overview", request(http.MethodGet, "/", ""), loginPath},
		{"the overview from a mail", from("cross-site", request(http.MethodGet, "/", "")), openPath + "?next=%2F"},
		{"a page from a chat", from("same-site", request(http.MethodGet, "/inbox", "")), openPath + "?next=%2Finbox"},
		{"an action from another site", from("cross-site", form("/settings/model", "on=1")), loginPath},
		{"a page", request(http.MethodGet, "/inbox", ""), loginPath + "?next=%2Finbox"},
		{"an action", form("/settings/model", "on=1"), loginPath},
		{"a part of a page", on(testOrigin + "/inbox?view=done#top"), loginPath + "?next=%2Finbox%3Fview%3Ddone"},
		{"a part of a page on another host", on("https://evil.example/inbox"), loginPath},
		{"a host that starts the same", on(testOrigin + ".evil.example/inbox"), loginPath},
		{"a part of a page opened on its own", request(http.MethodGet, "/allocation?by=currency", ""), loginPath},
	} {
		if got := loginAddress(tt.r); got != tt.want {
			t.Errorf("%s: loginAddress = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestEndedSessionLeadsBack checks that a page opened with a session the core no
// longer knows is opened again after the next sign-in.
func TestEndedSessionLeadsBack(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox", ""), "session-expired"))
	if got, want := locationOf(rec), loginPath+"?next=%2Finbox"; got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
	if c := responseCookie(rec); c == nil || c.MaxAge >= 0 {
		t.Errorf("cookie = %v, want it deleted", c)
	}
}

// locationOf is where rec redirects.
func locationOf(rec *httptest.ResponseRecorder) string { return rec.Header().Get("Location") }
