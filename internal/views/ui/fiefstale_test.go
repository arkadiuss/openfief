package ui

import (
	"net/http"
	"net/url"
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestAStalePageShowsWhatHoldsNow sends rules and settings that the owner decided on before others were
// signed: the page shows the ones that hold, under their version, and what was sent beside them.
func TestAStalePageShowsWhatHoldsNow(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	fief := h.changes.fiefOf(activeFiefID)
	h.changes.refuses = ruleRefuses(ruleChangedSince, "")
	fief.Rules.LargestBuy, fief.RulesVersion = eur("250.00"), 4
	stale := termsTyped()
	stale.Set("seen", "3")
	stale.Set("largest", "900")
	rec := h.post(t, changeActive+"/rules", stale)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, "Something of the fief changed after you opened this page.", `name="seen" value="4"`, `name="largest" inputmode="decimal" autocomplete="off" value="250.00"`,
		"<h2 id=\"sent-title\">What you sent</h2>", "<dt>Largest purchase</dt><dd>900 EUR</dd>")
	wantNoBody(t, rec, "<dt>Ceiling, for compound</dt>", "<dt>It may sell</dt>", "<dt>Limit price</dt>")

	fief.Ceiling = eur("3000.00")
	rec = h.post(t, changeActive+"/settings", url.Values{
		"gains": {gainsCompound}, "ceiling": {"1200"}, "drawdown": {"20,0"}, "seen-gains": {gainsCompound}, "seen-ceiling": {"1500.00"}, "seen-drawdown": {"20"},
	})
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, `name="seen-ceiling" value="3000.00"`, `name="ceiling" inputmode="decimal" autocomplete="off" value="3000.00"`, "<dt>Ceiling, for compound</dt><dd>1200 EUR</dd>")
	wantNoBody(t, rec, "<dt>Drawdown limit</dt>")
}

// TestAWrongFieldKeepsWhatTheOwnerSaw mends a field of a stale page: sending it again still says which
// rules and settings the owner decided on.
func TestAWrongFieldKeepsWhatTheOwnerSaw(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.fiefOf(activeFiefID).RulesVersion = 4
	stale := termsTyped()
	stale.Set("seen", "3")
	stale.Set("largest", "much")
	wantSaid(t, h.post(t, changeActive+"/rules", stale), `value="much"`, `name="seen" value="3"`)
	h.changes.fiefOf(activeFiefID).Ceiling = eur("3000.00")
	wantSaid(t, h.post(t, changeActive+"/settings", url.Values{
		"gains": {gainsCompound}, "ceiling": {"much"}, "drawdown": {"20"}, "seen-gains": {gainsCompound}, "seen-ceiling": {"1500.00"}, "seen-drawdown": {"20"},
	}), `value="much"`, `name="seen-ceiling" value="1500.00"`)
	if h.changes.last() != nil {
		t.Error("a wrong field reached the core")
	}
}

// TestAStalePageOfAFiefThatIsSuspendedNow leads to the fief's page, which says why.
func TestAStalePageOfAFiefThatIsSuspendedNow(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.refuses, h.changes.meanwhile = ruleRefuses(ruleChangedSince, ""), viewsv1.FiefState_FIEF_STATE_SUSPENDED
	stale := termsTyped()
	stale.Set("seen", "3")
	wantLocation(t, h.post(t, changeActive+"/rules", stale), fiefsPath+"/"+activeFiefID)
}

// TestTheFeesOfSellingArePutBackOpenly approves a fief again that lost nothing and lacks what it keeps
// for the fees of selling: the page says what is put back, and asks for nothing the fief can't have.
func TestTheFeesOfSellingArePutBackOpenly(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	fief := h.changes.fiefOf(suspendedFiefID)
	fief.Kills, fief.Usage.Shortfall, fief.Usage.Left, fief.ExitReserveLacks = nil, eur("0.00"), eur("40.00"), eur("9.00")
	fief.LatestValue = &viewsv1.FiefLatestValue{Value: eur("490.00"), Peak: eur("500.00"), FallPercentOfPeak: "2"}
	rec := h.ownersPage(t, againSuspended)
	wantSaid(t, rec, "Fees of selling</h2>", "<span class=\"mono\">9,00 EUR</span> of that is missing", "so your approval puts it back, from what the fief has available")
	wantNoBody(t, rec, "What it lost", "It has only")
	typed := url.Values{"mode": {modeEach}, "drawdown": {"30"}}
	wantLocation(t, h.post(t, againSuspended, typed), approvalPath(waitingID))

	fief.Usage.Total, fief.Usage.Left, fief.Usage.Shortfall = eur("496.00"), eur("4.00"), eur("5.00")
	wantSaid(t, h.ownersPage(t, againSuspended), "It has only <span class=\"mono\">4,00 EUR</span> available, so give it back what it lost as well.")
	rec = h.post(t, againSuspended, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, feesNeedLost)
	typed.Set("restore", "1")
	wantLocation(t, h.post(t, againSuspended, typed), approvalPath(waitingID))

	// It uses 4 past its lease, so only 13 given back leave the 9 it lacks.
	fief.Usage.Total, fief.Usage.Left, fief.Usage.Shortfall = eur("504.00"), eur("0.00"), eur("13.00")
	wantSaid(t, h.ownersPage(t, againSuspended), "so give it back what it lost as well.")
	fief.Usage.Shortfall = eur("12.99")
	wantSaid(t, h.ownersPage(t, againSuspended), "so it can't be approved again now.")

	fief.Usage.Total, fief.Usage.Left, fief.Usage.Shortfall = eur("496.00"), eur("4.00"), eur("4.99")
	rec = h.ownersPage(t, againSuspended)
	wantSaid(t, rec, "so it can't be approved again now. You can <a href=\""+sellFiefHref(suspendedFiefID)+"\">sell what it holds</a>, or <a href=\""+fiefEndPath+"/"+suspendedFiefID+"\">end it</a>.")
	wantNoBody(t, rec, "Go on to your approval")
	rec = h.post(t, againSuspended, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, feesNeedSale)

	// Without a trading connection nothing can be sold here, unless the owner places the orders by hand.
	fief.Connected = false
	rec = h.ownersPage(t, againSuspended)
	wantSaid(t, rec, "so it can't be approved again. You can <a href=\""+fiefEndPath+"/"+suspendedFiefID+"\">end it</a>.")
	wantNoBody(t, rec, "sell what it holds")
	typed.Set("mode", modeDraft)
	rec = h.post(t, againSuspended, typed)
	wantStatus(t, rec, http.StatusBadRequest)
	wantSaid(t, rec, feesTooLittle)
	h.changes.choices.ServesManual = true
	wantSaid(t, h.ownersPage(t, againSuspended), "sell what it holds")
}

// TestAFiefThatLostItsConnectionIsNotDraftOnly shows a fief in approve-each whose account has no trading
// connection now: only one that is draft-only is said to stay so.
func TestAFiefThatLostItsConnectionIsNotDraftOnly(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	h.changes.fiefOf(suspendedFiefID).Kills = nil
	for id, page := range map[string]string{activeFiefID: changeActive, suspendedFiefID: againSuspended} {
		fief := h.changes.fiefOf(id)
		fief.Connected, fief.Mode = false, viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH
		rec := h.ownersPage(t, page)
		wantSaid(t, rec, "The account has no trading connection now, so", `value="draft-only"`)
		wantNoBody(t, rec, "so it stays draft-only", `value="approve-each"`, "More on its own")
		fief.Mode = viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY
		rec = h.ownersPage(t, page)
		wantSaid(t, rec, "OpenFief can't trade in this account yet, so it stays draft-only.")
		wantNoBody(t, rec, "no trading connection now")
	}
	h.changes.fiefOf(activeFiefID).Mode = viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH
	wantSaid(t, h.ownersPage(t, changeActive), "<strong>Less on its own</strong> holds at once.", "Change the mode</button>")
}

// TestTooManyRequestsSayWhatHelps checks the advice for each limit, on a proposal too: it isn't said to
// have had no answer.
func TestTooManyRequestsSayWhatHelps(t *testing.T) {
	t.Parallel()
	h := changesHarness(t)
	for reason, helps := range map[viewsv1.FiefChangeRefusalReason]string{
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_ASKED_TOO_OFTEN: "Try again in an hour.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_TOO_MANY_WAIT:   "Decide on some of them in the Inbox",
	} {
		h.changes.refuses = reasonRefuses(reason)
		for path, form := range map[string]url.Values{proposePath: proposalTyped(), changeActive + "/lease": {"lease": {"1200"}}} {
			rec := h.post(t, path, form)
			wantStatus(t, rec, http.StatusBadRequest)
			wantSaid(t, rec, helps)
		}
	}
}
