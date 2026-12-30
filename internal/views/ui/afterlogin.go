package ui

import (
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
)

// Signing in leads to the page that was asked for without a session. The login
// page's address carries that page in nextParam and the login page hands it to
// each way in. What a request says is read through returnPage each time, so an
// address someone else wrote opens nothing but a page of this UI.
//
// A link in a mail or a chat arrives without the session cookie, which is
// SameSite=Strict, even when the person is signed in. So the UI first opens the
// page once more itself (openAgain): the browser sends the cookie with that
// request. The cookie stays Strict, so what another site can cause is that a
// listed page is opened, and none of them changes anything or asks a model on a
// GET.

const (
	loginPath = "/login"
	// openPath opens a page once more, for a link from another site.
	openPath = "/open"
	// settingsPath is the settings page.
	settingsPath = "/settings"
	// nextParam is the parameter of both with the page to open.
	nextParam = "next"
	// overviewPath is the page that opens when no other one was asked for.
	overviewPath = "/"
	// maxNextLen bounds nextParam, in bytes: every address of the UI is shorter.
	maxNextLen = 1024
	// anySegment stands in returnPages for an ID.
	anySegment = "*"
)

// returnPages are the pages that open after signing in: whole pages that only
// show something. A page that isn't here opens the overview.
func returnPages() []string {
	return []string{
		overviewPath, "/accounts", "/accounts/*", fiefsPath, fiefsPath + "/*", "/holdings", "/instruments/*", inboxPath, approvalsPath, approvalsPath + "/*",
		"/plugins", settingsPath, accessPath, auditPath, modelPath, modelsPath, thesesPath, thesesPath + "/*", "/setup", "/sleeves",
	}
}

// returnParams are the parameters kept of a page's address: those that choose
// what it shows. Every other one is dropped, above all the overview's question,
// which would ask the model (D-203), and the notices of what an action did,
// which nobody took.
func returnParams() []string {
	return []string{
		tabParam, dateParam, startParam, valueParam, chartParam, overParam, accountParam, beforeParam, historyBeforeParam,
		waitingParam, ordersParam, historyParam, sellFiefParam, sellOrderParam,
		"actor", "action", "after", "by", "from", "key", "outcome", "step", "to", "view",
	}
}

// returnPage returns the address of the page of this UI that raw names, or ""
// when it names none: raw is a path on this host with nothing hidden in it, one
// of returnPages, and keeps only returnParams.
func returnPage(raw string) string {
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || len(raw) > maxNextLen || strings.ContainsFunc(raw, notInAddress) {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || !isPlainPath(u) || !isReturnPage(u.Path) {
		return ""
	}
	asked, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return ""
	}
	out := url.URL{Path: u.Path, RawQuery: keptParams(asked).Encode()}
	return out.String()
}

// isPlainPath reports whether u is a path and a query alone and hides nothing
// in the path: no step up, no percent sign or backslash that stood escaped, and,
// as RawPath is set for it, nothing escaped that need not be, such as a slash.
func isPlainPath(u *url.URL) bool {
	if u.IsAbs() || u.Host != "" || u.User != nil || u.RawPath != "" {
		return false
	}
	return path.Clean(u.Path) == u.Path && !strings.ContainsAny(u.Path, `\%`) && !strings.ContainsFunc(u.Path, isControl)
}

// keptParams returns the first value of each of returnParams that asked holds.
func keptParams(asked url.Values) url.Values {
	kept := url.Values{}
	for _, name := range returnParams() {
		if v := asked.Get(name); v != "" {
			kept.Set(name, v)
		}
	}
	return kept
}

// notInAddress reports whether c never stands in an address as a browser sends
// it: a space, a control character, a backslash or anything outside ASCII.
func notInAddress(c rune) bool { return c <= ' ' || c > '~' || c == '\\' }

// isControl reports whether c is a control character.
func isControl(c rune) bool { return c < ' ' || c == 0x7f }

// isReturnPage reports whether p is the path of one of returnPages.
func isReturnPage(p string) bool {
	return slices.ContainsFunc(returnPages(), func(page string) bool {
		want, got := strings.Split(page, "/"), strings.Split(p, "/")
		return slices.EqualFunc(want, got, func(w, g string) bool { return w == g || w == anySegment && g != "" })
	})
}

// askedPage returns the page r was for: its own address when it asked for one,
// the page it sits on when htmx asked for part of it, and "" for an action, whose
// form is gone.
func askedPage(r *http.Request) string {
	if isHTMX(r) {
		current := r.Header.Get(hxCurrentURL)
		on, ok := strings.CutPrefix(current, requestOrigin(r))
		if !ok {
			return ""
		}
		on, _, _ = strings.Cut(on, "#")
		return returnPage(on)
	}
	if r.Method != http.MethodGet {
		return ""
	}
	return returnPage(r.URL.RequestURI())
}

// loginAddress is where r, which had no session or one that ended, is sent: the
// login page with the page r was for, unless that is the overview, where signing
// in leads anyway; or, when another site led here, openPath with that page.
func loginAddress(r *http.Request) string {
	asked := askedPage(r)
	next := "?" + url.Values{nextParam: {asked}}.Encode()
	switch {
	case asked == "":
		return loginPath
	case fromElsewhere(r):
		return openPath + next
	case asked == overviewPath:
		return loginPath
	}
	return loginPath + next
}

// openAgain opens the page a link from another site was for once more, from a
// page of the UI's own. A signed-in browser then sends its cookie; one without a
// session is sent to the login page, since that request no longer comes from
// elsewhere, so nobody comes back here.
func (s *server) openAgain(w http.ResponseWriter, r *http.Request) {
	next := returnPage(r.URL.Query().Get(nextParam))
	if next == "" {
		http.Redirect(w, r, loginPath, http.StatusSeeOther)
		return
	}
	s.show(w, r, http.StatusOK, "opening", page{Title: "Opening your page", Data: next})
}

// fromElsewhere reports whether another site led the browser here, so that it
// sent no cookie whether or not the person is signed in. A browser that doesn't
// say gets the login page.
func fromElsewhere(r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	return site == "cross-site" || site == "same-site"
}

// afterLogin returns where signing in leads when next is what the login page
// handed on: the page it names, or the overview.
func afterLogin(next string) string {
	if p := returnPage(next); p != "" {
		return p
	}
	return overviewPath
}
