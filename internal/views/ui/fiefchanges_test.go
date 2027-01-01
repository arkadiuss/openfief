package ui

import (
	"bytes"
	"html"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// The pages of the tests, by the fief they are about.
const (
	changeActive    = fiefChangePath + "/" + activeFiefID
	changeSuspended = fiefChangePath + "/" + suspendedFiefID
	againSuspended  = fiefAgainPath + "/" + suspendedFiefID
	termsProposed   = fiefTermsPath + "/" + proposedFiefID
	endActive       = fiefEndPath + "/" + activeFiefID
	// revokeButton is the button that asks for the passkey.
	revokeButton = `data-webauthn="revoke"`
)

// changesHarness is a harness whose core has the made-up fiefs and takes changes of them.
func changesHarness(t *testing.T) *harness {
	t.Helper()
	h := killsHarness(t)
	h.changes.useChanges()
	return h
}

// post sends the form as the owner.
func (h *harness) post(t *testing.T, path string, values url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return h.serve(t, withSession(form(path, values.Encode()), ownerSession))
}

// said is what a page says, as its reader sees it.
func said(rec *httptest.ResponseRecorder) string {
	return strings.ReplaceAll(html.UnescapeString(rec.Body.String()), "\u202f", " ")
}

// wantSaid is wantBody for what the reader sees.
func wantSaid(t *testing.T, rec *httptest.ResponseRecorder, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(said(rec), part) {
			t.Errorf("the page lacks %q: %s", part, said(rec))
		}
	}
}

// wantLocation fails t unless rec leads to the address want.
func wantLocation(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	wantStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); got != want {
		t.Errorf("it leads to %q, want %q", got, want)
	}
}

// wantAsked fails t unless want is what the core was asked last, the session left out.
func (h *harness) wantAsked(t *testing.T, want proto.Message) {
	t.Helper()
	got := h.changes.last()
	if got == nil {
		t.Fatalf("the core wasn't asked for %T", want)
	}
	if diff := cmp.Diff(want, got, protocmp.Transform(), protocmp.IgnoreFields(want, "origin", "session_token")); diff != "" {
		t.Errorf("the core was asked (-want +got):\n%s", diff)
	}
}

// termsTyped is a filled-in form of the owner's terms.
func termsTyped() url.Values {
	return url.Values{
		"mode": {modeEach}, "gains": {gainsSweep}, "ceiling": {""}, "drawdown": {"20"}, "instruments": {"xs0000000009 SYNF\r\n\r\nXS0000000017  SYNB\r\n"},
		"largest": {"500,00"}, "band": {"5"}, "rate": {"10"}, "turnover": {"0"}, "until": {"2026-09-30"}, "buy": {"1"}, "sell": {"1"},
	}
}

// proposalTyped is a filled-in form of a new fief.
func proposalTyped() url.Values {
	v := termsTyped()
	for name, value := range map[string]string{"id": "fief-new", "thesis": "thesis-one", "agent": "agent-forest", "sleeve": "sleeve-offensive", "account": "EUR/" + accountID, "lease": "1 000,00"} {
		v.Set(name, value)
	}
	return v
}

// conditionsAsked are the terms of termsTyped as the core gets them.
func conditionsAsked() *viewsv1.FiefConditions {
	rules := madeUpRules()
	rules.LargestBuy, rules.MinTurnover = eur("500"), eur("0")
	rules.ExpiresAt.Seconds -= 17 * 3600
	return &viewsv1.FiefConditions{
		AccountId: accountID, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, Rules: rules,
		Settings: &viewsv1.FiefSettings{Gains: viewsv1.FiefGains_FIEF_GAINS_SWEEP, DrawdownLimitPercent: "20"},
	}
}

func TestTheOwnerProposesAFief(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	wantSaid(t, h.ownersPage(t, fiefsPath), `href="/fiefs/new">Propose a fief</a>`)
	rec := h.ownersPage(t, proposePath+"?thesis=thesis-one")
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "You lease part of a sleeve to one agent, for one thesis. Nothing starts from this page",
		`<option value="thesis-one" selected>Synthetic Fund keeps compounding, and its feesU+200B stay low.</option>`,
		`value="approve-each" checked`, `value="sweep" checked`, `name="drawdown" inputmode="decimal" autocomplete="off" value="20"`, `name="rate" class="mono" inputmode="numeric" autocomplete="off" value="10"`,
		"2 400,00 EUR</span> of the sleeve and of this account is free.", "Agents EUR has a trading connection, so you place no order by hand there.",
		`name="buy" value="1" checked`, `name="sell" value="1" checked`, "Go on to your approval</button>")
	if h.changes.last() != nil {
		t.Error("opening the page asked for a change")
	}
	wantLocation(t, h.post(t, proposePath, proposalTyped()), approvalPath(waitingID))
	h.wantAsked(t, &viewsv1.ProposeFiefRequest{
		FiefId: "fief-new", AgentId: "agent-forest", SleeveId: "sleeve-offensive", ThesisId: "thesis-one", Lease: eur("1000"), Conditions: conditionsAsked(),
	})
	compound := proposalTyped()
	compound.Set("gains", gainsCompound)
	compound.Set("ceiling", "1500")
	wantLocation(t, h.post(t, proposePath, compound), approvalPath(waitingID))
	want := conditionsAsked()
	want.Settings.Gains, want.Settings.Ceiling = viewsv1.FiefGains_FIEF_GAINS_COMPOUND, eur("1500")
	h.wantAsked(t, &viewsv1.ProposeFiefRequest{
		FiefId: "fief-new", AgentId: "agent-forest", SleeveId: "sleeve-offensive", ThesisId: "thesis-one", Lease: eur("1000"), Conditions: want,
	})
}

// TestAWrongFieldIsSaid types one thing wrong at a time, and then many: the form names each, keeps what
// was typed and asks the core for nothing.
func TestAWrongFieldIsSaid(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	for _, tt := range []struct{ field, typed, says string }{
		{"thesis", "", "Thesis: choose one."},
		{"agent", "", "Agent: choose one."},
		{"account", "EUR/elsewhere", "Account: choose one of the sleeve that has cash free."},
		{"sleeve", "elsewhere", "Account: choose one of the sleeve that has cash free."},
		{"lease", "", "Lease: type an amount."},
		{"lease", "much", "Lease: “much” isn't an amount. Write it like 1000,50."},
		{"lease", "1.000", "Lease: “1.000” can be read in two ways. Write it like 1000,50."},
		{"lease", "1.000,50", "Lease: “1.000,50” isn't an amount."},
		{"lease", "-5", "Lease: “-5” isn't an amount."},
		{"lease", "0", "Lease: it has to be more than 0."},
		{"lease", "2400,01", "Lease: only 2 400,00 EUR is free there."},
		{"mode", "manual", "Choose what the agent may do on its own."},
		{"gains", "", "Choose what becomes of gains."},
		{"drawdown", "0", "Drawdown limit: it has to be above 0 and at most 100."},
		{"drawdown", "100,1", "Drawdown limit: it has to be above 0 and at most 100."},
		{"band", "100", "Limit price: it has to be above 0 and below 100."},
		{"instruments", " \r\n", "Instruments it may buy: name at least one."},
		{"instruments", "XS0000000009 SYNF\r\nSYNB", "Instruments it may buy, line 2: “SYNB” isn't an ISIN. Write the ISIN, then the symbol."},
		{"instruments", "XS0000000008 SYNF", "Instruments it may buy, line 1: “XS0000000008” isn't an ISIN."},
		{"instruments", "XS0000000009", "Instruments it may buy, line 1: the symbol is missing."},
		{"instruments", "XS0000000009 SYNF\r\nxs0000000009 SYNF", "Instruments it may buy, line 2: it is there already."},
		{"largest", "", "Largest purchase: type an amount."},
		{"rate", "2,5", "Orders a day: type a whole number, at least 1."},
		{"turnover", "", "Least turnover of an instrument: type an amount."},
		{"until", "", "The rules end: choose a day."},
		{"until", "2026-04-01", "The rules end: pick a later day."},
	} {
		typed := proposalTyped()
		typed.Set(tt.field, tt.typed)
		rec := h.post(t, proposePath, typed)
		if body := said(rec); rec.Code != http.StatusBadRequest || !strings.Contains(body, tt.says) {
			t.Errorf("%s %q answers %d without %q", tt.field, tt.typed, rec.Code, tt.says)
		}
	}
	many := proposalTyped()
	many.Set("lease", "3 000")
	many.Set("instruments", "XS0000000009 SYNF\r\nSYNB")
	many.Set("until", "")
	many.Set("gains", gainsCompound)
	many.Set("ceiling", "900")
	many.Del("buy")
	many.Del("sell")
	rec := h.post(t, proposePath, many)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Nothing was sent yet:", "Lease: only 2 400,00 EUR is free there.", "Ceiling, for compound: it has to be at least the lease.", "line 2:", "The rules end: choose a day.",
		"Let it buy, sell or both.", `value="3 000"`, `value="compound" checked`, "XS0000000009 SYNF\r\nSYNB</textarea>", `value="fief-new"`)
	if n := strings.Count(rec.Body.String(), "<li>"); n < 5 {
		t.Errorf("the page names %d wrong fields at once", n)
	}
	if h.changes.last() != nil {
		t.Error("a form with a wrong field reached the core")
	}
	h.changes.refuses = ruleRefuses(ruleSleeveCash, "")
	rec = h.post(t, proposePath, proposalTyped())
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Lease: the sleeve has less cash free than that.", `value="1 000,00"`)
}

func TestSeveralAccountsAreNamedWithWhatTheyHaveFree(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.choices.Sleeves = append(h.changes.choices.GetSleeves(), &viewsv1.FiefChoiceSleeve{Id: "sleeve-other", Name: "Other", Accounts: []*viewsv1.FiefChoiceAccount{
		{Id: "acc-pln", Name: "Agents PLN", Free: []*viewsv1.Money{{Amount: "900.00", Currency: "PLN"}}}, {Id: "acc-unsaid", Name: "Agents three", FreeUnknown: true},
	}})
	rec := h.ownersPage(t, proposePath)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "2 400,00 EUR</span> in Agents EUR, from Offensive", "900,00 PLN</span> in Agents PLN, from Other", `value="PLN/acc-pln">Agents PLN, in PLN</option>`,
		"OpenFief can't say just now what is free in Agents three.", "OpenFief can't trade in Agents PLN yet, so choose draft-only for a fief there.")
	wantNoBody(t, rec, "<span>EUR</span>")
	typed := proposalTyped()
	typed.Set("sleeve", "sleeve-other")
	typed.Set("account", "PLN/acc-pln")
	typed.Set("lease", "900")
	rec = h.post(t, proposePath, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Mode: OpenFief can't trade in this account yet, so choose draft-only.")
	typed.Set("mode", modeDraft)
	wantLocation(t, h.post(t, proposePath, typed), approvalPath(waitingID))
	got, ok := h.changes.last().(*viewsv1.ProposeFiefRequest)
	if !ok || got.GetLease().GetCurrency() != "PLN" || got.GetConditions().GetAccountId() != "acc-pln" {
		t.Errorf("the core was asked for %v in %q", got.GetLease(), got.GetConditions().GetAccountId())
	}
}

// TestWhatAFiefNeedsFirstIsSaid takes away one thing a fief is made of at a time: the page says which,
// links to where it is added, and offers no form.
func TestWhatAFiefNeedsFirstIsSaid(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		take func(*viewsv1.GetFiefChoicesResponse)
		want []string
	}{
		"no thesis":       {func(c *viewsv1.GetFiefChoicesResponse) { c.Theses = nil }, []string{"you have none yet", `href="/">Open the Ask box`}},
		"no agent":        {func(c *viewsv1.GetFiefChoicesResponse) { c.AgentIds = nil }, []string{"An agent. None is installed.", "<code>openfief plugin install</code>", `href="/plugins"`}},
		"agents not said": {func(c *viewsv1.GetFiefChoicesResponse) { c.AgentIds, c.AgentsUnknown = nil, true }, []string{agentsUnsaid, `href="/plugins"`}},
		"no sleeve":       {func(c *viewsv1.GetFiefChoicesResponse) { c.Sleeves = nil }, []string{"An offensive sleeve.", `href="/sleeves"`}},
		"no account":      {func(c *viewsv1.GetFiefChoicesResponse) { c.Sleeves[0].Accounts = nil }, []string{"An account in an offensive sleeve.", `href="/sleeves"`}},
		"no cash":         {func(c *viewsv1.GetFiefChoicesResponse) { c.Sleeves[0].Accounts[0].Free = nil }, []string{"Free cash. No account", `href="/accounts"`}},
		"cash not to be known": {func(c *viewsv1.GetFiefChoicesResponse) {
			c.Sleeves[0].Accounts[0].Free, c.Sleeves[0].Accounts[0].FreeUnknown = nil, true
		}, []string{"Free cash. OpenFief can't say just now"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := changesHarness(t)
			tt.take(h.changes.choices)
			rec := h.ownersPage(t, proposePath)
			wantStatus(t, rec, http.StatusOK)
			wantSaid(t, rec, append(tt.want, "Something is missing before you can propose a fief.")...)
			wantNoBody(t, rec, "Go on to your approval")
			if n := strings.Count(rec.Body.String(), `">Open the `); n != 1 {
				t.Errorf("the page names %d things that are missing", n)
			}
		})
	}
}

// TestAFiefIsProposedOnce sends the same form again, and then has the core's answer get lost.
func TestAFiefIsProposedOnce(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.refuses = reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_EXISTS)
	wantLocation(t, h.post(t, proposePath, proposalTyped()), fiefsPath+"/fief-new")
	h.changes.refuses = codeErr(connect.CodeUnavailable, nil)
	rec := h.post(t, proposePath, proposalTyped())
	wantLocation(t, rec, fiefsPath+"/fief-new?unsure")
	rec = h.ownersPage(t, rec.Header().Get("Location"))
	wantStatus(t, rec, http.StatusNotFound)
	wantSaid(t, rec, neverProposed)
	wantStatus(t, h.ownersPage(t, fiefsPath+"/fief-new"), http.StatusNotFound)
	wantSaid(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID+"?unsure"), "data-fief-unsure")
	// Every new form has an ID of its own.
	a, b := h.ownersPage(t, proposePath).Body.String(), h.ownersPage(t, proposePath).Body.String()
	if fiefIDOf(t, a) == fiefIDOf(t, b) {
		t.Error("two forms propose the same fief")
	}
}

func fiefIDOf(t *testing.T, body string) string {
	t.Helper()
	_, rest, _ := strings.Cut(body, `name="id" value="`)
	id, _, ok := strings.Cut(rest, `"`)
	if !ok || len(id) < 20 {
		t.Fatalf("the form has no fief's ID: %q", id)
	}
	return id
}

func TestAProposedFiefGetsItsTermsOrIsRejected(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	wantSaid(t, h.ownersPage(t, fiefsPath+"/"+proposedFiefID), `href="`+termsProposed+`">Set its terms</a>`)
	rec := h.ownersPage(t, termsProposed)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "It is only proposed.", "250,00 EUR", "The lease and the thesis are as proposed.", `value="EUR/`+accountID+`"`, "Reject this fief</button>")
	wantNoBody(t, rec, `name="lease"`, `name="thesis"`, "Ignore the rules\u202e")
	typed := termsTyped()
	rec = h.post(t, termsProposed, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Account: choose one of the sleeve that has cash free.")
	typed.Set("account", "EUR/"+accountID)
	wantLocation(t, h.post(t, termsProposed, typed), approvalPath(waitingID))
	h.wantAsked(t, &viewsv1.AskFiefApprovalRequest{FiefId: proposedFiefID, Conditions: conditionsAsked()})

	rec = h.post(t, termsProposed+"/reject", nil)
	wantLocation(t, rec, fiefsPath+"/"+proposedFiefID+"?changed=rejected")
	h.wantAsked(t, &viewsv1.RejectFiefRequest{FiefId: proposedFiefID})
	rec = h.ownersPage(t, rec.Header().Get("Location"))
	wantSaid(t, rec, "You rejected it. Nothing was leased.")
	wantNoBody(t, rec, "Set its terms")
	// Its page answers for a fief that has no terms to set any more.
	wantLocation(t, h.ownersPage(t, termsProposed), fiefsPath+"/"+proposedFiefID)
	wantLocation(t, h.post(t, termsProposed, typed), fiefsPath+"/"+proposedFiefID)
}

func TestAnApprovalCanBeTakenBackBeforeTheFiefOpens(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.becomes(proposedFiefID, viewsv1.FiefState_FIEF_STATE_APPROVED)
	rec := h.ownersPage(t, fiefsPath+"/"+proposedFiefID)
	wantSaid(t, rec, "Changed your mind? Take your approval back. The fief is then only proposed again.", `action="`+termsProposed+`/take-back"`)
	wantNoBody(t, rec, "Set its terms", "Change it</a>")
	h.changes.refuses = ruleRefuses(ruleFiefState, "")
	rec = h.post(t, termsProposed+"/take-back", nil)
	wantStatus(t, rec, http.StatusConflict)
	wantSaid(t, rec, "The fief isn't in a state for that any more.")
	h.changes.refuses = nil
	rec = h.post(t, termsProposed+"/take-back", nil)
	wantLocation(t, rec, fiefsPath+"/"+proposedFiefID+"?changed=taken-back")
	h.wantAsked(t, &viewsv1.TakeBackFiefApprovalRequest{FiefId: proposedFiefID})
	wantSaid(t, h.ownersPage(t, rec.Header().Get("Location")), "Your approval is taken back.", "Set its terms</a>")
}

func TestAnActiveFiefIsChanged(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	wantSaid(t, h.ownersPage(t, fiefsPath+"/"+activeFiefID), `href="`+changeActive+`">Change it</a>`, `href="`+endActive+`">End it</a>`, "Kill this agent</a>")
	wantLocation(t, h.post(t, changeActive+"/lease", url.Values{"lease": {"1200"}}), approvalPath(waitingID))
	h.wantAsked(t, &viewsv1.ChangeFiefLeaseRequest{FiefId: activeFiefID, Lease: eur("1200")})
	wantLocation(t, h.post(t, changeActive+"/mode", url.Values{"mode": {modeAuto}}), approvalPath(waitingID))

	h.changes.holds = &viewsv1.FiefChanged{EndedOrders: 1}
	rec := h.post(t, changeActive+"/mode", url.Values{"mode": {modeDraft}})
	wantLocation(t, rec, fiefsPath+"/"+activeFiefID+"?changed=mode&ended=1")
	h.wantAsked(t, &viewsv1.ChangeFiefModeRequest{FiefId: activeFiefID, Mode: viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY})
	wantSaid(t, h.ownersPage(t, rec.Header().Get("Location")), "The mode is draft-only now. 1 order that waited for you has ended.", "and nothing is placed")

	h.changes.holds = &viewsv1.FiefChanged{}
	rules := termsTyped()
	rules.Set("seen", "3")
	rec = h.post(t, changeActive+"/rules", rules)
	wantLocation(t, rec, fiefsPath+"/"+activeFiefID+"?changed=rules")
	// The day wasn't changed, so its hour stays.
	want := conditionsAsked().GetRules()
	want.ExpiresAt = madeUpRules().GetExpiresAt()
	h.wantAsked(t, &viewsv1.ChangeFiefRulesRequest{FiefId: activeFiefID, SeenVersion: 3, Rules: want})
	wantSaid(t, h.ownersPage(t, rec.Header().Get("Location")), "The new rules hold now")

	h.changes.holds = &viewsv1.FiefChanged{Suspended: true}
	rec = h.post(t, changeActive+"/settings", url.Values{
		"gains": {gainsCompound}, "ceiling": {"1200"}, "drawdown": {"4,5"}, "seen-gains": {gainsCompound}, "seen-ceiling": {"1500.00"}, "seen-drawdown": {"20"},
	})
	h.wantAsked(t, &viewsv1.ChangeFiefSettingsRequest{FiefId: activeFiefID, Settings: &viewsv1.FiefSettings{
		Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: eur("1200"), DrawdownLimitPercent: "4.5",
	}, Seen: &viewsv1.FiefSettings{Gains: viewsv1.FiefGains_FIEF_GAINS_COMPOUND, Ceiling: eur("1500.00"), DrawdownLimitPercent: "20"}})
	wantSaid(t, h.ownersPage(t, rec.Header().Get("Location")), "so it is suspended. The suspension sold nothing.")

	wantStatus(t, h.post(t, changeActive+"/thesis", nil), http.StatusNotFound)
}

func TestTheChangePageShowsWhatHolds(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	rec := h.ownersPage(t, changeActive)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, `<a href="/fiefs/fief-active">Fief in Agents EUR</a>`, "At least the <span class=\"mono\">567,50 EUR</span> it uses.", "At most <span class=\"mono\">1 500,00 EUR</span>, its ceiling.",
		`value="approve-each" checked`, `value="compound" checked`, "ends the orders that wait for you: 1 now.", "XS0000000009 SYNF\nXS0000000017 SYNB</textarea>", `type="date" value="2026-09-30"`, `name="seen" value="3"`,
		"<strong>The fief is 5% below its highest value now.</strong> A drawdown limit of 5% or less suspends it as soon as you send this.")
	// A wrong field keeps what was typed in its form, and the others show what holds.
	rec = h.post(t, changeActive+"/settings", url.Values{"gains": {gainsCompound}, "ceiling": {"900"}, "drawdown": {"30"}})
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Nothing was changed:", "Ceiling, for compound: it has to be at least the lease.", `value="900"`, `value="30"`, `name="lease" inputmode="decimal" autocomplete="off" value="1000.00"`)
	h.changes.fiefOf(activeFiefID).LatestValue, h.changes.fiefOf(activeFiefID).Value = nil, nil
	wantSaid(t, h.ownersPage(t, changeActive), "Nobody can say now how far the fief is below its highest value. Its page says why. Until that is known, the lease can't change and the drawdown limit can't be made narrower. You can change everything else here as always.")
	h.changes.fiefOf(activeFiefID).Connected = false
	h.changes.fiefOf(activeFiefID).Mode = viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY
	rec = h.ownersPage(t, changeActive)
	wantSaid(t, rec, "OpenFief can't trade in this account yet, so it stays draft-only.")
	wantNoBody(t, rec, "Change the mode", `value="autotrade"`)
	h.fiefs.ordersErr = codeErr(connect.CodeUnavailable, nil)
	h.changes.fiefOf(activeFiefID).Connected = true
	wantStatus(t, h.ownersPage(t, changeActive), http.StatusOK)
}

// TestTheChangePageSaysWhichOrdersStay checks the open orders that a lower mode and tighter rules leave
// alone (D-268, D-302): said for those two and not for the settings, whose drawdown limit may suspend the
// fief, and nowhere when there is none, nobody can say, or the orders don't stay or a kill can't stop them.
func TestTheChangePageSaysWhichOrdersStay(t *testing.T) {
	t.Parallel()
	const one, more = "1 of its orders is open and stays as it is. A kill stops it.", "3 of its orders are open and stay as they are. A kill stops them."
	h := changesHarness(t)
	fief := h.changes.fiefOf(activeFiefID)
	fief.Mode = viewsv1.FiefMode_FIEF_MODE_AUTOTRADE
	for n, says := range map[int32]string{1: one, 3: more} {
		fief.OpenOrders = &n
		rec := h.ownersPage(t, changeActive)
		wantSaid(t, rec, "that wait for you: 1 now. "+says, "Tighter ones hold at once. "+says+"</p>\n  <form method=\"post\" action=\""+changeActive+"/rules\">")
		if got := strings.Count(rec.Body.String(), says); got != 2 {
			t.Errorf("the page says it of %d orders %d times, want for the mode and the rules", n, got)
		}
	}
	for name, less := range map[string]func(f *viewsv1.Fief){
		"none":      func(f *viewsv1.Fief) { f.OpenOrders = new(int32) },
		"not told":  func(f *viewsv1.Fief) { f.OpenOrders = nil },
		"suspended": func(f *viewsv1.Fief) { f.State = viewsv1.FiefState_FIEF_STATE_SUSPENDED },
		"killed": func(f *viewsv1.Fief) {
			f.Kills = []*viewsv1.FiefKill{{Scope: viewsv1.FiefKillScope_FIEF_KILL_SCOPE_EVERYTHING}}
		},
		"unconnected": func(f *viewsv1.Fief) { f.Connected = false },
		"by hand":     func(f *viewsv1.Fief) { f.Mode = viewsv1.FiefMode_FIEF_MODE_MANUAL },
	} {
		h := changesHarness(t)
		fief := h.changes.fiefOf(activeFiefID)
		less(fief)
		rec := h.ownersPage(t, changeActive)
		wantStatus(t, rec, http.StatusOK)
		if strings.Contains(rec.Body.String(), "of its orders") {
			t.Errorf("%s: the page says that orders stay", name)
		}
	}
}

func TestASuspendedFiefIsOnlyMadeStricter(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	fief := h.changes.fiefOf(suspendedFiefID)
	fief.Mode = viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH
	rec := h.ownersPage(t, changeSuspended)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "The fief is suspended, so it can only be made stricter here. For more, <a href=\""+againSuspended+"\">approve it again</a>.", "Tighter rules hold at once.", `value="draft-only"`, `value="approve-each" checked`)
	wantNoBody(t, rec, "Ask for this lease", "takes your passkey", "take your passkey", `value="autotrade"`)
	rec = h.post(t, changeSuspended+"/lease", url.Values{"lease": {"600"}})
	wantStatus(t, rec, http.StatusBadRequest)
	if h.changes.last() != nil {
		t.Error("the lease of a suspended fief was asked for")
	}
	h.changes.refuses = reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_LOOSER_WHILE_SUSPENDED)
	rec = h.post(t, changeSuspended+"/settings", url.Values{"gains": {gainsSweep}, "drawdown": {"40"}})
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "For more, approve it again.", `value="40"`)
	fief.LatestValue, fief.Value = nil, nil
	wantSaid(t, h.ownersPage(t, changeSuspended), "Until that is known, the drawdown limit can't be made narrower. You can change everything else here as always.")
}

func TestASuspendedFiefIsApprovedAgain(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	wantSaid(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), `href="`+againSuspended+`">Approve it again</a>`)
	rec := h.ownersPage(t, againSuspended)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "Lease breach.", "A kill over this fief stands. Clear it first.")
	wantNoBody(t, rec, "Go on to your approval")

	fief := h.changes.fiefOf(suspendedFiefID)
	fief.Kills, fief.Usage.Shortfall = nil, eur("15.00")
	fief.LatestValue = &viewsv1.FiefLatestValue{Value: eur("350.00"), Peak: eur("500.00"), FallPercentOfPeak: "30"}
	rec = h.ownersPage(t, againSuspended)
	wantSaid(t, rec, "The fief is 30% below its highest value now.</strong> The limit has to be wider than that.", "took <span class=\"mono\">15,00 EUR</span> of the lease",
		`name="drawdown" inputmode="decimal" autocomplete="off" value=""`, `value="autotrade" checked`)
	typed := url.Values{"mode": {modeEach}, "drawdown": {"30"}, "restore": {"1"}}
	rec = h.post(t, againSuspended, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Drawdown limit: it has to be wider than what the fief is down now.", `name="restore" value="1" checked`)
	typed.Set("drawdown", "40")
	wantLocation(t, h.post(t, againSuspended, typed), approvalPath(waitingID))
	h.wantAsked(t, &viewsv1.AskFiefReapprovalRequest{FiefId: suspendedFiefID, Mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, DrawdownLimitPercent: "40", RestoreLease: true})
	h.changes.refuses = ruleRefuses(ruleKill, "unfinished")
	wantSaid(t, h.post(t, againSuspended, typed), "The kill hasn't stopped every fief it reaches yet.")
	// Only a suspended fief has anything to approve again.
	wantLocation(t, h.ownersPage(t, fiefAgainPath+"/"+activeFiefID), fiefsPath+"/"+activeFiefID)
}

func TestAnEmptyFiefIsClosedWithAClick(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	fief := h.changes.fiefOf(activeFiefID)
	fief.Holdings, fief.Reservations = nil, nil
	rec := h.ownersPage(t, endActive)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, "Close this fief</button>", "A closed fief never opens again. For the same thesis, propose a new one.")
	wantNoBody(t, rec, revokeButton)
	h.changes.refuses = reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_EMPTY)
	rec = h.post(t, endActive+"/close", nil)
	wantStatus(t, rec, http.StatusConflict)
	wantSaid(t, rec, "so it can't be closed.")
	h.changes.refuses = nil
	rec = h.post(t, endActive+"/close", nil)
	wantLocation(t, rec, fiefsPath+"/"+activeFiefID+"?changed=closed")
	h.wantAsked(t, &viewsv1.CloseFiefRequest{FiefId: activeFiefID})
	wantSaid(t, h.ownersPage(t, rec.Header().Get("Location")), "You closed it. Its lease went back to the sleeve.")
	wantLocation(t, h.ownersPage(t, endActive), fiefsPath+"/"+activeFiefID)
}

// TestRevokingLeavesTheOwnersSaleOpen says of the open orders just what a revocation does to each: it
// cancels the agent's, and the owner's own sale goes on.
func TestRevokingLeavesTheOwnersSaleOpen(t *testing.T) {
	t.Parallel()
	const (
		agents = "The agent's open orders are cancelled at the broker."
		byHand = "The agent's orders that OpenFief hasn't sent yet end here. OpenFief has no trading connection to this account now, so cancel any that is open at your broker there yourself."
		owners = "A sale you ordered is still open. It goes on after you revoke the fief. You can cancel it on the fief's page."
		lost   = "A sale you ordered is still open. It goes on after you revoke the fief. OpenFief has no trading connection to this account now, so to stop it, cancel it at your broker."
	)
	agentsOrder, sale := &viewsv1.FiefReservation{Id: "sell-1"}, &viewsv1.FiefReservation{Id: "sale-1", Owners: true}
	for name, tt := range map[string]struct {
		open        []*viewsv1.FiefReservation
		unconnected bool
		wants, not  []string
	}{
		"an agent's order":                      {open: []*viewsv1.FiefReservation{agentsOrder}, wants: []string{agents}, not: []string{owners, byHand}},
		"the owner's sale":                      {open: []*viewsv1.FiefReservation{sale}, wants: []string{owners}, not: []string{agents, byHand}},
		"both":                                  {open: []*viewsv1.FiefReservation{agentsOrder, sale}, wants: []string{agents, owners}, not: []string{byHand}},
		"neither":                               {not: []string{agents, owners, byHand}},
		"an agent's order without a connection": {open: []*viewsv1.FiefReservation{agentsOrder}, unconnected: true, wants: []string{byHand}, not: []string{agents, owners, lost}},
		"the owner's sale without a connection": {open: []*viewsv1.FiefReservation{sale}, unconnected: true, wants: []string{lost}, not: []string{agents, byHand, owners}},
	} {
		h := changesHarness(t)
		fief := h.changes.fiefOf(activeFiefID)
		fief.Reservations, fief.Connected = tt.open, !tt.unconnected
		rec := h.ownersPage(t, endActive)
		wantStatus(t, rec, http.StatusOK)
		wantSaid(t, rec, append(tt.wants, "Revoking sells nothing.")...)
		for _, says := range tt.not {
			if strings.Contains(html.UnescapeString(rec.Body.String()), says) {
				t.Errorf("%s: the page says %q", name, says)
			}
		}
	}
}

// signRevocation begins and finishes a revocation as the page's script does.
func (h *harness) signRevocation(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	begun := h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/begin", `{}`), ownerSession))
	wantStatus(t, begun, http.StatusOK)
	wantSaid(t, begun, `"ceremonyId":"`+revokeCeremony+`"`)
	return h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/finish", `{"ceremonyId":"`+revokeCeremony+`","credential":"made-up-credential"}`), ownerSession))
}

func TestAFiefWithHoldingsIsRevokedWithThePasskey(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	rec := h.ownersPage(t, endActive)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, revokeButton, `data-action="`+endActive+`"`, "The agent's open orders are cancelled at the broker.", "Revoking sells nothing. Once each order is done and booked, what the fief holds is yours, outside any fief.", "It can't be undone. For the same thesis, propose a new fief.")
	wantNoBody(t, rec, "Close this fief")
	if h.changes.last() != nil {
		t.Error("opening the page asked for something")
	}
	done := h.signRevocation(t)
	wantStatus(t, done, http.StatusOK)
	to := redirectOf(t, done)
	if want := fiefsPath + "/" + activeFiefID + "?changed=revoked"; to != want {
		t.Fatalf("revoking leads to %q, want %q", to, want)
	}
	wantSaid(t, h.ownersPage(t, to), "You revoked it. Revoking sold nothing.")
	// A signature counts once.
	rec = h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/finish", `{"ceremonyId":"`+revokeCeremony+`","credential":"{}"}`), ownerSession))
	wantStatus(t, rec, http.StatusConflict)
	wantSaid(t, rec, "Nothing was revoked. The passkey prompt was too old, or used already. Try again.")
	h.changes.refuses = codeErr(connect.CodeUnavailable, nil)
	rec = h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/finish", `{"ceremonyId":"x","credential":"{}"}`), ownerSession))
	if to = redirectOf(t, rec); to != fiefsPath+"/"+activeFiefID+"?unsure" {
		t.Errorf("without the core's answer it leads to %q", to)
	}
	wantStatus(t, h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/finish", `no`), ownerSession)), http.StatusBadRequest)
}

func TestRevokingNeedsAPasskeyForTheAddress(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.auth.locked(func() { h.auth.noPasskey = true })
	rec := h.ownersPage(t, endActive)
	wantStatus(t, rec, http.StatusOK)
	wantSaid(t, rec, noPasskeyToRevoke+` <a href="/settings">Add one in the settings</a>.`)
	wantNoBody(t, rec, revokeButton)
	h.changes.refuses = reasonRefuses(viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NO_PASSKEY)
	rec = h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/begin", `{}`), ownerSession))
	wantStatus(t, rec, http.StatusConflict)
	wantSaid(t, rec, "Nothing was revoked. "+noPasskeyToRevoke)
}

// changePages are the pages that change a fief, one that is in the state for each.
func changePages() []string {
	return []string{proposePath, termsProposed, changeActive, changeSuspended, againSuspended, endActive}
}

// changePosts are the addresses that change something.
func changePosts() []string {
	return []string{
		proposePath, termsProposed, termsProposed + "/reject", termsProposed + "/take-back", changeActive + "/lease", changeActive + "/mode", changeActive + "/rules", changeActive + "/settings",
		againSuspended, endActive + "/close", endActive + "/sign/begin", endActive + "/sign/finish",
	}
}

func TestOnlyTheOwnerReachesThePagesThatChangeAFief(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	for _, path := range changePages() {
		wantStatus(t, h.serve(t, withSession(request(http.MethodGet, path, ""), viewerSession)), http.StatusForbidden)
	}
	for _, path := range changePosts() {
		wantStatus(t, h.serve(t, withSession(form(path, ""), viewerSession)), http.StatusForbidden)
		cross := withSession(form(path, ""), ownerSession)
		cross.Header.Set("Sec-Fetch-Site", "cross-site")
		wantStatus(t, h.serve(t, cross), http.StatusForbidden)
	}
	if h.changes.last() != nil {
		t.Error("someone else's request reached the core")
	}
}

// TestWithoutChangesNothingOffersOne covers a core whose trading is off, an older one and a UI that
// isn't wired to the changes.
func TestWithoutChangesNothingOffersOne(t *testing.T) {
	t.Parallel()
	off := killsHarness(t)
	older := killsHarness(t)
	older.changes.serves, older.changes.servedErr = true, codeErr(connect.CodeUnimplemented, nil)
	unwired := newHarnessWith(t, nil, func(c *Config) { c.FiefChanges = nil })
	unwired.fiefs.useFiefs()
	for name, h := range map[string]*harness{"trading is off": off, "an older core": older, "not wired": unwired} {
		wantNoBody(t, h.ownersPage(t, fiefsPath), "Propose a fief")
		for _, id := range []string{activeFiefID, suspendedFiefID, proposedFiefID} {
			wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+id), "Change it</a>", "End it</a>", "Approve it again</a>", "Set its terms</a>")
		}
		for _, path := range changePages() {
			rec := h.ownersPage(t, path)
			if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "so no fief can be changed") {
				t.Errorf("%s: %s answers %d", name, path, rec.Code)
			}
		}
		if h.changes.last() != nil {
			t.Errorf("%s: a change was asked for", name)
		}
	}
	// Without a fief, only a core that takes one has the Accounts page lead to them.
	for _, h := range []*harness{off, changesHarness(t)} {
		h.fiefs.fiefs = nil
		if got, want := strings.Contains(h.ownersPage(t, accountsPath).Body.String(), `href="/fiefs"`), h.changes.serves; got != want {
			t.Errorf("the accounts link to the fiefs: %v, want %v", got, want)
		}
	}
	// One that can't say now may take them.
	h := changesHarness(t)
	h.changes.servedErr = codeErr(connect.CodeUnavailable, nil)
	wantSaid(t, h.ownersPage(t, fiefsPath), "Propose a fief")
}

// TestEveryRefusalOfAChangeHasWords gives each reason and each rule the core may refuse a change by.
func TestEveryRefusalOfAChangeHasWords(t *testing.T) {
	t.Parallel()
	for n, name := range viewsv1.FiefChangeRefusalReason_name {
		reason := viewsv1.FiefChangeRefusalReason(n)
		if reason == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_UNSPECIFIED || reason == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE {
			continue
		}
		if words := changeRefusal(reasonRefuses(reason)); words == "" || strings.Contains(words, newerCore) {
			t.Errorf("%s has no words: %q", name, words)
		}
	}
}

// TestEveryRuleThatRefusesAChangeHasWords gives each rule, and each reason it may have to wait.
func TestEveryRuleThatRefusesAChangeHasWords(t *testing.T) {
	t.Parallel()
	for _, rule := range []string{
		ruleSleeveCash, ruleAccountCash, "account", ruleAccountConnection, "lease_ceiling", "lease_usage", ruleDrawdownLimit, "rule_set", "rule_set_expired", "too_many_rules", "changed_since",
		ruleAgentInstalled, "agent_replaced", ruleKill, "kept_fill", "thesis_version", "open_orders", "exit_reserve", ruleFiefValue, ruleFiefState, "agent_eval", "too_much_by_hand",
	} {
		if words := changeRefusal(ruleRefuses(rule, "")); words == "" || strings.Contains(words, "The rule “") {
			t.Errorf("%s has no words: %q", rule, words)
		}
	}
	for rule, reason := range map[string]string{
		"waiting_intents": "waiting", ruleKill: "unfinished", ruleFiefValue: "unknown", ruleAccountConnection: "unknown", ruleFiefState: "busy", ruleSleeveCash: "busy", ruleAccountCash: "busy",
		"agents": "off", ruleAgentInstalled: "not_running",
	} {
		if words := changeRefusal(ruleRefuses(rule, reason)); words == "" || strings.Contains(words, "The rule “") {
			t.Errorf("%s has no words while it waits: %q", rule, words)
		}
	}
	if got := changeRefusal(ruleRefuses("made_up", "")); got != "The rule “made_up” refused it." {
		t.Errorf("a rule of a later core says %q", got)
	}
	if got := changeRefusal(codeErr(connect.CodeInvalidArgument, nil)); got != invalidChange {
		t.Errorf("a value the core can't take says %q", got)
	}
	if got := changeRefusal(codeErr(connect.CodeInternal, nil)); got != "" {
		t.Errorf("a failure says %q", got)
	}
}

func TestTheLogOfAChangeHasNoAmount(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	h := newHarnessLogging(t, slog.New(slog.NewTextHandler(&log, nil)))
	h.fiefs.useFiefs()
	h.changes.useChanges()
	h.changes.refuses = codeErr(connect.CodeUnavailable, nil)
	typed := proposalTyped()
	typed.Set("lease", "1234,56")
	h.post(t, proposePath, typed)
	h.post(t, changeActive+"/lease", url.Values{"lease": {"1234,56"}})
	h.serve(t, withSession(request(http.MethodPost, endActive+"/sign/finish", `{"ceremonyId":"`+revokeCeremony+`","credential":"made-up-credential"}`), ownerSession))
	logged := log.String()
	for _, method := range []string{"ProposeFief", "ChangeFiefLease", "RevokeFief"} {
		if !strings.Contains(logged, method) {
			t.Errorf("the log doesn't say that %s failed: %s", method, logged)
		}
	}
	for _, private := range []string{"1234", "made-up-credential", revokeCeremony, "SYNF"} {
		if strings.Contains(logged, private) {
			t.Errorf("the log has %q: %s", private, logged)
		}
	}
}

func TestTheNavigationMarksAccountsOnThePagesThatChangeAFief(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	for _, path := range changePages() {
		rec := h.ownersPage(t, path)
		wantStatus(t, rec, http.StatusOK)
		if !strings.Contains(rec.Body.String(), `<a href="/accounts" aria-current="page">`) {
			t.Errorf("%s doesn't mark Accounts", path)
		}
	}
}

func TestManualIsOfferedOnceTheCoreServesIt(t *testing.T) {
	t.Parallel()
	const manual = `value="manual"`
	h := changesHarness(t)
	h.changes.choices.ServesManual = true
	fief := h.changes.fiefOf(activeFiefID)
	wantNoBody(t, h.ownersPage(t, changeActive), manual) // its account has a trading connection
	fief.Connected, fief.Mode = false, viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY
	rec := h.ownersPage(t, changeActive)
	wantBody(t, rec, manual, "Change the mode")
	wantNoBody(t, rec, "stays draft-only", `value="approve-each"`)
	wantStatus(t, h.post(t, changeActive+"/mode", url.Values{"mode": {"manual"}}), http.StatusSeeOther)
	h.wantAsked(t, &viewsv1.ChangeFiefModeRequest{FiefId: activeFiefID, Mode: viewsv1.FiefMode_FIEF_MODE_MANUAL})
	rec = h.post(t, changeActive+"/mode", url.Values{"mode": {modeEach}})
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "without one the agent places none")
	h.changes.fiefOf(suspendedFiefID).Connected, h.changes.fiefOf(suspendedFiefID).Kills = false, nil
	wantBody(t, h.ownersPage(t, againSuspended), manual)
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/new"), manual)
	for _, a := range h.changes.choices.GetSleeves()[0].GetAccounts() {
		a.Connected = false
	}
	wantBody(t, h.ownersPage(t, fiefsPath+"/new"), manual)
}

func TestManualIsNotOffered(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	for _, path := range changePages() {
		wantNoBody(t, h.ownersPage(t, path), `value="manual"`)
	}
	if words := changeRefusal(ruleRefuses(ruleAccountConnection, "")); words != "Mode: "+onlyDraft {
		t.Errorf("a mode that doesn't fit says %q", words)
	}
}

// TestATypedNumberMeansOneThing reads what an owner may type, in either way of writing decimals.
func TestATypedNumberMeansOneThing(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]string{
		"1000": "1000", "1 000,50": "1000.50", "1\u00a0000\u202f000.5": "1000000.5", "0,125": "0.125", "0.125": "0.125", "1000.125": "1000.125", "7,5": "7.5",
		"1.000": "?", "12,345": "?", "": "", ",5": "", "5,": "", "1,000,000": "", "1.000,50": "", "-1": "", "1e3": "", "٣": "",
	} {
		got, sure := typedNumber(typed)
		if !sure {
			got = "?"
		}
		if got != want {
			t.Errorf("%q is read as %q, want %q", typed, got, want)
		}
	}
	// What a form is filled in with is read back as the same number.
	for _, stored := range []string{"12.345", "1000.00", "0.125", "20000"} {
		got, sure := typedNumber(typedAs(stored))
		a, errA := kernel.ParseDecimal(stored)
		b, errB := kernel.ParseDecimal(got)
		if !sure || errA != nil || errB != nil || a.Cmp(b) != 0 {
			t.Errorf("%s comes back as %q", stored, got)
		}
	}
}

func TestAnISINHasItsCheckDigit(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"XS0000000009": true, "XS0000000017": true, "XS000000000A": false, "XS0000000008": false, "1S0000000009": false, "XS000000009": false, "xs0000000009": false, "XS00000000é": false, "": false,
	} {
		if got := isISIN(text); got != want {
			t.Errorf("%q is an ISIN: %v, want %v", text, got, want)
		}
	}
}
