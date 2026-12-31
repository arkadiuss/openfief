package ui

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// killForest is the page that kills the active fief's agent.
	killForest = killPath + "?id=agent-forest&scope=agent"
	// killButton is the button that asks for the passkey.
	killButton = `data-webauthn="kill"`
	// scopeForest is that agent as the page's script sends it.
	scopeForest = `"scope":"agent","id":"agent-forest"`
)

// killsHarness is a harness whose core has the made-up fiefs.
func killsHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.fiefs.useFiefs()
	return h
}

func (h *harness) ownersPage(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	return h.serve(t, withSession(request(http.MethodGet, path, ""), ownerSession))
}

// signKill begins and finishes a kill of the active fief's agent as the page's script does, and
// returns where it leads.
func (h *harness) signKill(t *testing.T) string {
	t.Helper()
	begun := h.serve(t, withSession(request(http.MethodPost, killPath+"/sign/begin", `{`+scopeForest+`}`), ownerSession))
	wantStatus(t, begun, http.StatusOK)
	wantBody(t, begun, `"ceremonyId":"c-kill"`)
	done := h.serve(t, withSession(request(http.MethodPost, killPath+"/sign/finish", `{`+scopeForest+`,"ceremonyId":"c-kill","credential":"{}"}`), ownerSession))
	wantStatus(t, done, http.StatusOK)
	return redirectOf(t, done)
}

func redirectOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var to struct {
		Redirect string `json:"redirect"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &to); err != nil {
		t.Fatal(err)
	}
	return to.Redirect
}

func TestTheFiefsPagesLeadToKilling(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	rec := h.ownersPage(t, fiefsPath)
	wantBody(t, rec, `<a class="button" href="/fiefs/kill">Kill agents</a>`)
	wantNoBody(t, rec, "Kills that stand")
	for id, killable := range map[string]bool{activeFiefID: true, suspendedFiefID: true, proposedFiefID: true, revokedFiefID: false, unreadableFiefID: false} {
		if got := strings.Contains(h.ownersPage(t, fiefsPath+"/"+id).Body.String(), "Kill this agent"); got != killable {
			t.Errorf("%s offers to kill its agent: %v, want %v", id, got, killable)
		}
	}
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), `href="/fiefs/kill?id=agent-forest&amp;scope=agent"`)
}

// TestWithoutTheKillsNothingOffersOne checks the fiefs' pages over a core that is older than the
// kills, and in a UI that isn't wired to them.
func TestWithoutTheKillsNothingOffersOne(t *testing.T) {
	t.Parallel()
	older := killsHarness(t)
	older.kills.listErr = codeErr(connect.CodeUnimplemented, nil)
	unwired := newHarnessWith(t, nil, func(c *Config) { c.Kills = nil })
	unwired.fiefs.useFiefs()
	for name, h := range map[string]*harness{"an older core": older, "not wired": unwired} {
		rec := h.ownersPage(t, fiefsPath)
		wantStatus(t, rec, http.StatusOK)
		wantNoBody(t, rec, "Kill agents")
		for _, path := range []string{killPath, killForest} {
			rec = h.ownersPage(t, path)
			if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), noKills) {
				t.Errorf("%s: %s answers %d: %s", name, path, rec.Code, rec.Body)
			}
		}
	}
	for _, step := range []string{"/sign/begin", "/sign/finish"} {
		rec := unwired.serve(t, withSession(request(http.MethodPost, killPath+step, `{`+scopeForest+`}`), ownerSession))
		wantStatus(t, rec, http.StatusBadRequest)
	}
}

func TestTheOwnerChoosesWhatToKill(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	rec := h.ownersPage(t, killPath)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "It sells nothing.", `href="/fiefs/kill?id=agent-forest&amp;scope=agent"`, `href="/fiefs/kill?id=sleeve-offensive&amp;scope=sleeve"`,
		"<bdi>Offensive</bdi>", `href="/fiefs/kill?scope=everything"`)
	wantNoBody(t, rec, killButton, "agent-hill")
	// An agent of two fiefs is there once.
	if n := strings.Count(rec.Body.String(), `id=agent-forest&amp;scope=agent`); n != 1 {
		t.Errorf("the agent of two fiefs is offered %d times", n)
	}
	// A scope that names nothing leads here too, and never to a kill of everything.
	for _, query := range []string{"?scope=agent", "?scope=sleeve&id=", "?scope=everything&id=agent-forest", "?scope=broker&id=x", "?id=agent-forest"} {
		rec = h.ownersPage(t, killPath+query)
		wantStatus(t, rec, http.StatusOK)
		wantNoBody(t, rec, killButton)
	}
	h.fiefs.fiefs = nil
	wantBody(t, h.ownersPage(t, killPath), "None has anything to stop now")
	h.kills.previewErr = codeErr(connect.CodeUnavailable, nil)
	rec = h.ownersPage(t, killPath)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "You can still kill every agent.", `href="/fiefs/kill?scope=everything"`)
}

func TestAKillIsConfirmedOnItsPage(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	h.kills.clearing = true
	for path, wants := range map[string][]string{
		killForest: {
			`Kill the agent <bdi class="mono ident">agent-forest</bdi>?`, "It reaches 2 fiefs:", "active, with 2 open orders.", "waits for your approval.",
			"A kill sells nothing.", "You confirm it with your passkey.", `data-scope="agent" data-id="agent-forest"`, ">Kill this agent</button>",
		},
		killPath + "?scope=sleeve&id=sleeve-offensive": {"Kill every agent of the sleeve <bdi>Offensive</bdi>?", ">Kill this sleeve&#39;s agents</button>"},
		killPath + "?scope=everything": {
			"Kill every agent?", "with orders that OpenFief can&#39;t read", "A sale you ordered yourself stays open.",
			"Its account has no trading connection, so cancel its orders at your broker yourself.", ">Kill every agent</button>",
		},
		killPath + "?scope=agent&id=agent-gone": {"No fief here has anything to stop now.", ">Kill this agent</button>"},
	} {
		rec := h.ownersPage(t, path)
		wantStatus(t, rec, http.StatusOK)
		body := strings.NewReplacer("Kill this sleeve's agents", "Kill this sleeve&#39;s agents", "OpenFief can't read", "OpenFief can&#39;t read").Replace(rec.Body.String())
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s does not say %q: %s", path, want, body)
			}
		}
		wantNoBody(t, rec, "data-kill-trading-off", "data-kill-cant-clear", "data-kill-no-passkey", "data-kill-unsure", "data-kill-not-recorded")
	}
	// Opening the page does nothing.
	if got := h.kills.called("BeginKill", "Kill", "AskKillClear"); len(got) != 0 {
		t.Errorf("opening the pages called %v", got)
	}
	h.kills.noTrading, h.kills.clearing = true, false
	rec := h.ownersPage(t, killForest)
	wantBody(t, rec, "Trading is off, so OpenFief can't cancel anything at the broker. Cancel open orders there.", "data-kill-cant-clear")
	wantNoBody(t, rec, "are cancelled at the broker")
	// The owner can kill also while the core can't say what it reaches.
	h.kills.previewErr, h.kills.listErr = codeErr(connect.CodeUnavailable, nil), codeErr(connect.CodeUnavailable, nil)
	rec = h.ownersPage(t, killForest)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "You can kill all the same.", killButton)
	wantNoBody(t, rec, "data-kill-trading-off", "data-kill-cant-clear")
}

func TestKillingNeedsAPasskeyForTheAddress(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	h.auth.locked(func() { h.auth.noPasskey = true })
	rec := h.ownersPage(t, killForest)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Killing needs a passkey for this address.", `<a href="/settings/models">Settings</a>: then no agent is woken`, "An order the agent already asked for may still go out.")
	wantNoBody(t, rec, killButton)
	h.kills.refuses = viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NO_PASSKEY
	rec = h.serve(t, withSession(request(http.MethodPost, killPath+"/sign/begin", `{`+scopeForest+`}`), ownerSession))
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, "Nothing was stopped.")
}

func TestASignedKillLeadsToWhatCameOfIt(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	to := h.signKill(t)
	if want := killsPath + "/1"; to != want {
		t.Fatalf("a kill leads to %q, want %q", to, want)
	}
	if got, want := h.kills.called("BeginKill", "Kill"), []string{"BeginKill AGENT agent-forest", "Kill AGENT agent-forest"}; !slices.Equal(got, want) {
		t.Errorf("the core was asked %v, want %v", got, want)
	}
	rec := h.ownersPage(t, to)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `You killed the agent <bdi class="mono ident">agent-forest</bdi>`, ">Done</span>", "The kill sold nothing.")
	wantNoBody(t, rec, "data-kill-unfinished", killButton, "Still open or not stopped")
	wantBody(t, h.ownersPage(t, fiefsPath), "Kills that stand", `<a href="/fiefs/kills/1">A kill of the agent`)
	wantBody(t, h.ownersPage(t, killForest), `A kill of this <a href="/fiefs/kills/1">stands already</a>`)

	h.kills.outcome = viewsv1.KillOutcome_KILL_OUTCOME_UNFINISHED
	rec = h.ownersPage(t, h.signKill(t))
	wantBody(t, rec, ">Not finished</span>", "OpenFief goes on by itself, and you have nothing to do.")
	wantNoBody(t, rec, killButton)
	wantBody(t, h.ownersPage(t, fiefsPath), "not finished yet")

	for _, path := range []string{killsPath + "/9", killsPath + "/x"} {
		rec = h.ownersPage(t, path)
		wantStatus(t, rec, http.StatusNotFound)
		wantBody(t, rec, "No such kill stands.")
	}
	h.kills.previewErr = codeErr(connect.CodeUnavailable, nil)
	rec = h.ownersPage(t, to)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "The core didn't say just now what is still open.")
	h.kills.listErr = codeErr(connect.CodeUnavailable, nil)
	wantStatus(t, h.ownersPage(t, to), http.StatusBadGateway)
	rec = h.ownersPage(t, fiefsPath)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "The core didn't say just now which kills stand.", "Kill agents</a>")
}

// TestAKillThatDoesntStandIsSaidPlainly has the core unable to record the kill, and then has its
// answer get lost: neither is ever shown as a kill that worked.
func TestAKillThatDoesntStandIsSaidPlainly(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	h.kills.outcome = viewsv1.KillOutcome_KILL_OUTCOME_NOT_RECORDED
	rec := h.ownersPage(t, h.signKill(t))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "The kill doesn't stand.", "your agents may go on", killButton, ">Kill again</button>")

	h.kills.outcome, h.kills.silent = viewsv1.KillOutcome_KILL_OUTCOME_NOT_RECORDED, true
	to := h.signKill(t)
	rec = h.ownersPage(t, to)
	wantBody(t, rec, "nobody can say yet whether it ran", "None stands by now.", killButton)
	h.kills.outcome = viewsv1.KillOutcome_KILL_OUTCOME_DONE
	rec = h.ownersPage(t, h.signKill(t))
	wantBody(t, rec, "nobody can say yet whether it ran", "A kill of this stands, as below.", "stands already")
	h.kills.listErr = codeErr(connect.CodeUnavailable, nil)
	rec = h.ownersPage(t, to)
	wantBody(t, rec, "Nor does it say which kills stand.")
	wantNoBody(t, rec, "None stands by now.")
}

// TestAKillWhoseNumberIsntKnownStands has the core record a kill without saying its number: the owner
// reads that it stands and what isn't known, and gets to its page once the core says which kills stand.
// A core that says that none stands is believed. While it can't say, an address that the UI didn't give to
// this very session for this very kill claims nothing.
func TestAKillWhoseNumberIsntKnownStands(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	h.kills.unnumbered, h.kills.listErr = true, codeErr(connect.CodeInternal, nil)
	to := h.signKill(t)
	rec := h.ownersPage(t, to)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "data-kill-ran", `You killed the agent <bdi class="mono ident">agent-forest</bdi>`, "The kill stands.", "can't say yet whether every fief is stopped",
		`href="/fiefs/kill?id=agent-forest&amp;scope=agent&amp;ran=`)
	wantNoBody(t, rec, killButton)
	_, proof, _ := strings.Cut(to, "&ran=")
	at, mac, _ := strings.Cut(proof, ".")
	for name, address := range map[string]string{
		"no proof": killForest + "&ran", "a made-up one": killForest + "&ran=" + at + ".bWFkZS11cA", "another time": killForest + "&ran=" + at + "0." + mac,
		"another agent": strings.Replace(to, "agent-forest", "agent-other", 1), "every agent": killPath + "?scope=everything&ran=" + proof,
	} {
		rec = h.ownersPage(t, address)
		wantStatus(t, rec, http.StatusOK)
		if body := rec.Body.String(); strings.Contains(body, "data-kill-ran") || strings.Contains(body, "The kill stands") || !strings.Contains(body, "say yet whether this kill stands") {
			t.Errorf("%s: the page claims a kill, or doesn't say that it can't tell", name)
		}
	}
	h.kills.listErr = nil
	rec = h.ownersPage(t, to)
	wantStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); got != killsPath+"/1" {
		t.Errorf("once its number is known it leads to %q", got)
	}
	h.kills.kills = nil
	rec = h.ownersPage(t, to)
	wantBody(t, rec, killButton)
	wantNoBody(t, rec, "data-kill-ran", "The kill stands.")
}

// TestTheKillsAnswerSaysWhereItLeads covers the answers a page's script gets that no fake core gives.
func TestTheKillsAnswerSaysWhereItLeads(t *testing.T) {
	t.Parallel()
	k, _ := killNamed(killsAgent, "agent&unsure")
	for name, tt := range map[string]struct {
		did  *viewsv1.KillResponse
		want string
	}{
		"done, its number unknown":   {&viewsv1.KillResponse{Outcome: viewsv1.KillOutcome_KILL_OUTCOME_DONE}, "/fiefs/kill?id=agent%26unsure&scope=agent&ran=proof"},
		"an outcome of a later core": {&viewsv1.KillResponse{Outcome: 99, KillId: 4}, "/fiefs/kill?id=agent%26unsure&scope=agent&unsure"},
	} {
		if got := killLeadsTo(tt.did, k, "proof"); got != tt.want {
			t.Errorf("%s leads to %q, want %q", name, got, tt.want)
		}
	}
}

// TestARefusedKillStopsNothing gives every reason the core may have, and checks that each has words
// and that nothing of the signature reaches the log.
func TestARefusedKillStopsNothing(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	h := newHarnessLogging(t, slog.New(slog.NewTextHandler(&log, nil)))
	h.fiefs.useFiefs()
	for n := range viewsv1.KillRefusalReason_name {
		reason := viewsv1.KillRefusalReason(n)
		if reason == viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNSPECIFIED {
			continue
		}
		h.kills.refuses = reason
		rec := h.serve(t, withSession(request(http.MethodPost, killPath+"/sign/finish", `{`+scopeForest+`,"ceremonyId":"c-kill","credential":"made-up-credential"}`), ownerSession))
		if rec.Code != http.StatusConflict || killRefusalWords(reason) == "" {
			t.Errorf("%s answers %d: %s", reason, rec.Code, rec.Body)
		}
	}
	h.kills.refuses = 0
	for _, body := range []string{`{}`, `{"scope":"agent","id":""}`, `{"scope":"everything","id":"x"}`, `{"scope":"agent","id":"x","more":1}`} {
		for _, step := range []string{"/sign/begin", "/sign/finish"} {
			wantStatus(t, h.serve(t, withSession(request(http.MethodPost, killPath+step, body), ownerSession)), http.StatusBadRequest)
		}
	}
	h.kills.silent = true
	h.signKill(t)
	if said := log.String(); strings.Contains(said, "made-up-credential") || strings.Contains(said, "c-kill") || strings.Contains(said, "agent-forest") {
		t.Errorf("the log has a part of a kill: %s", said)
	}
}

func TestTheOwnerAsksToClearAKill(t *testing.T) {
	t.Parallel()
	const agent = viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT
	h := killsHarness(t)
	h.kills.stands(agent, "agent-forest", "", true)
	h.kills.stands(viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE, "sleeve-offensive", "Offensive", false)
	h.kills.stands(agent, "agent-forest", "", true)
	const ask = "Ask to clear this kill"
	rec := h.ownersPage(t, killsPath+"/3")
	wantBody(t, rec, "data-kill-cant-clear")
	wantNoBody(t, rec, ask)
	h.kills.clearing = true
	for number, want := range map[string]string{"1": `<a href="/fiefs/kills/3">Clear that one.</a>`, "2": "You can clear it once it is finished.", "3": ask} {
		rec = h.ownersPage(t, killsPath+"/"+number)
		wantBody(t, rec, want)
		if number != "3" {
			wantNoBody(t, rec, ask)
		}
	}
	rec = h.serve(t, withSession(form(killsPath+"/3/clear", ""), ownerSession))
	wantStatus(t, rec, http.StatusSeeOther)
	if to := locationOf(rec); to != approvalPath(waitingID) {
		t.Errorf("asking leads to %q", to)
	}
	h.kills.refuses = viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CHANGED
	rec = h.serve(t, withSession(form(killsPath+"/3/clear", ""), ownerSession))
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, "Nothing was asked.")
	wantStatus(t, h.serve(t, withSession(form(killsPath+"/9/clear", ""), ownerSession)), http.StatusNotFound)
}

func TestKillsAreTheOwnersAlone(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	h.kills.stands(viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT, "agent-forest", "", true)
	posts := []string{killPath + "/sign/begin", killPath + "/sign/finish", killsPath + "/1/clear"}
	for _, sess := range []string{readSession, demoSession, viewerSession, emptyViewerSession} {
		for _, path := range []string{killPath, killForest, killsPath + "/1"} {
			rec := h.serve(t, withSession(request(http.MethodGet, path, ""), sess))
			wantStatus(t, rec, http.StatusForbidden)
			wantNoBody(t, rec, "agent-forest")
		}
		for _, path := range posts {
			wantStatus(t, h.serve(t, withSession(form(path, ""), sess)), http.StatusForbidden)
		}
	}
	for _, path := range posts {
		r := withSession(form(path, ""), ownerSession)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		wantStatus(t, h.serve(t, r), http.StatusForbidden)
	}
	if len(h.kills.calls) != 0 {
		t.Errorf("the core was asked %v", h.kills.calls)
	}
	// Signing in leads back to the choice, never to a kill that a link elsewhere names.
	if got := returnPage(killForest); got != killPath {
		t.Errorf("signing in leads to %q", got)
	}
}

func TestTheNavigationMarksAccountsOnAKillsPages(t *testing.T) {
	t.Parallel()
	h := killsHarness(t)
	for _, path := range []string{killPath, killForest} {
		wantBody(t, h.ownersPage(t, path), `<a href="/accounts" aria-current="page">Accounts</a>`)
	}
}

// TestAKillsProofIsOfOneSessionAndForAWhile checks whom and how long a proof is good for.
func TestAKillsProofIsOfOneSessionAndForAWhile(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	var p, other killProofs
	k, _ := killNamed(killsAgent, "agent-forest")
	proof := p.of("session-1", k, at)
	if !p.good(proof, "session-1", k, at) || p.good(proof, "session-2", k, at) || other.good(proof, "session-1", k, at) || p.good("", "session-1", k, at) {
		t.Error("a proof is good for another session or process, or not for its own")
	}
	if p.good(proof, "session-1", k, at.Add(killProofFor)) {
		t.Error("a proof is still good after its time")
	}
}
