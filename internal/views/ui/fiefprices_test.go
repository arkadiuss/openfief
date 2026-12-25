package ui

import (
	"net/http"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestFiefPriceSource checks what is said of the closes of what fiefs may trade: which
// connector is asked for them, or what the owner can do when none is.
func TestFiefPriceSource(t *testing.T) {
	t.Parallel()
	old := &viewsv1.Plugin{Instance: "prices-old", MarketData: true, RequestedMarketData: true}
	waits := &viewsv1.Plugin{Instance: "prices-new", MarketData: true, RequestedMarketData: true, RequestedFiefInstruments: true}
	told := &viewsv1.Plugin{Instance: "prices-told", MarketData: true, RequestedMarketData: true, RequestedFiefInstruments: true, FiefInstruments: true}
	nothing := &viewsv1.Plugin{Instance: "prices-bare", RequestedMarketData: true, RequestedFiefInstruments: true}
	broker := &viewsv1.Plugin{Instance: "broker"}
	for _, tt := range []struct {
		name    string
		plugins []*viewsv1.Plugin
		asked   bool
		says    string
	}{
		{name: "none", plugins: []*viewsv1.Plugin{broker}, says: "No market-data connector is installed"},
		{name: "a version that doesn't ask", plugins: []*viewsv1.Plugin{broker, old}, says: "The installed version of prices-old doesn't ask"},
		{name: "not approved", plugins: []*viewsv1.Plugin{old, waits}, says: "You haven't approved that prices-new is told"},
		{name: "neither approved", plugins: []*viewsv1.Plugin{broker, nothing}, says: "You haven't approved that prices-bare is told what you hold and what your fiefs may trade, so it isn't asked for their closes. Approve both marketData and fiefInstruments"},
		{name: "one approved for market data and one for neither", plugins: []*viewsv1.Plugin{nothing, waits}, says: "You haven't approved that prices-new is told what your fiefs"},
		{name: "approved", plugins: []*viewsv1.Plugin{old, waits, told}, asked: true, says: "Each sync of prices-told asks"},
	} {
		if got := fiefPriceSourceOf(tt.plugins); got.Asked != tt.asked || !strings.HasPrefix(got.Says, tt.says) {
			t.Errorf("%s: %+v, want %q", tt.name, got, tt.says)
		}
	}
}

// TestAFiefsPageSaysWhyThereIsNoPrice checks that the page lists what the fief may trade,
// marks what has no price and says why, and says nothing when each has one.
func TestAFiefsPageSaysWhyThereIsNoPrice(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	page := func(priced bool) string {
		h.fiefs.fiefs[0].Tradable = []*viewsv1.FiefTradable{
			{Instrument: madeUpFund("SYNF", "Synthetic Fund"), Priced: true}, {Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Priced: priced},
		}
		rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+activeFiefID, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		return rec.Body.String()
	}
	const why = "The installed version of prices-main doesn&#39;t ask to be told what your fiefs may trade"
	if body := page(false); !strings.Contains(body, "What it may trade") || strings.Count(body, "No price<") != 1 || !strings.Contains(body, why) {
		t.Errorf("the page of a fief with an instrument without a price doesn't mark it and say why:\n%s", body)
	}
	h.read.locked(func() { h.read.pluginsUnavailable = true })
	if body := page(false); !strings.Contains(body, "OpenFief can&#39;t read the installed plugins now") {
		t.Error("the page guesses why there is no price when the plugins can't be read")
	}
	if body := page(true); strings.Contains(body, "No price<") || strings.Contains(body, "installed plugins now") {
		t.Error("the page says that a price is missing when none is")
	}
}

// TestANewFiefsApprovalSaysWhyThereIsNoPrice checks that the approval of a new fief says
// that its instruments would get no price, and a lease change's says nothing of it.
func TestANewFiefsApprovalSaysWhyThereIsNoPrice(t *testing.T) {
	t.Parallel()
	const warning = "The instruments of this fief may get no price"
	page := func(kind, format string, content []byte, err error) string {
		if err != nil {
			t.Fatal(err)
		}
		r := askedFor(waitingID, string(content))
		r.Approval.Kind, r.Approval.Subject, r.Approval.ContentFormat = kind, "fief-1", format
		h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
		h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{r}
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		return rec.Body.String()
	}
	content, err := approvals.Encode(signedNewFief())
	if body := page(approvals.KindNewFief, approvals.FormatNewFief, content, err); !strings.Contains(body, warning) || !strings.Contains(body, "prices-main") {
		t.Errorf("the approval of a new fief doesn't say why its instruments have no price:\n%s", body)
	}
	content, err = approvals.Encode(signedLeaseChange())
	if body := page(approvals.KindLeaseChange, approvals.FormatLeaseChange, content, err); strings.Contains(body, warning) {
		t.Error("a lease change speaks of the prices of a new fief")
	}
}
