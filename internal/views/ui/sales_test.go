package ui

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// sellSuspended is the page that sells what the suspended fief holds.
	sellSuspended = sellPath + "?fief=" + suspendedFiefID
	// sellButton is the button that asks for the passkey.
	sellButton = `data-webauthn="sell"`
	// shownHoldings are that fief's as the page's script sends them, with a price typed for the second.
	shownHoldings = `[{"fief":"fief-suspended","isin":"XS0000000000","symbol":"SYNB","units":"51","currency":"EUR","quoted":true,"price":""},` +
		`{"fief":"fief-suspended","isin":"XS0000000000","symbol":"SYNF","units":"4","currency":"EUR","quoted":false,"price":"1 009,40"}]`
)

// salesHarness is a harness whose core has the made-up fiefs, and the suspended one's holdings to sell.
func salesHarness(t *testing.T) *harness {
	t.Helper()
	h := killsHarness(t)
	h.sales.fiefs = []*viewsv1.SaleFief{saleOfTwo()}
	return h
}

// signSale begins and finishes a sale as the page's script does, and returns where it leads.
func (h *harness) signSale(t *testing.T) string {
	t.Helper()
	begun := h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/begin", `{"below":"3","holdings":`+shownHoldings+`}`), ownerSession))
	wantStatus(t, begun, http.StatusOK)
	wantBody(t, begun, `"ceremonyId":"c-sale"`)
	done := h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/finish", `{"ceremonyId":"c-sale","credential":"{}"}`), ownerSession))
	wantStatus(t, done, http.StatusOK)
	return redirectOf(t, done)
}

func TestThePagesLeadToSelling(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), `href="/fiefs/sell?fief=fief-suspended"`, "Sell what it holds")
	for _, id := range []string{activeFiefID, proposedFiefID, revokedFiefID} {
		wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+id), "Sell what it holds")
	}
	h.changes.fiefOf(suspendedFiefID).Connected = false
	wantNoBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), "Sell what it holds")
	h.changes.serves, h.changes.choices = true, &viewsv1.GetFiefChoicesResponse{ServesManual: true}
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), "Sell what it holds")
	h.kills.stands(viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT, "agent-river", "", true)
	wantBody(t, h.ownersPage(t, killsPath+"/1"), `href="/fiefs/sell?id=agent-river&amp;scope=agent"`)
	for kind, want := range map[string]string{"sale-unsold": "/fiefs/sell?order=sale-1", "fief-suspended": "/fiefs/sell?fief=sale-1", "fill-kept": ""} {
		got := ""
		for _, l := range itemLinks(&viewsv1.AttentionItem{Kind: kind, Subject: "agents-two/sale-1"}) {
			if strings.HasPrefix(l.Href, sellPath) {
				got = l.Href
			}
		}
		if got != want {
			t.Errorf("an item %s leads to %q, want %q", kind, got, want)
		}
	}
}

// TestASaleShowsWhatItSellsAndAtLeastForWhat checks the page of a sale: the units, the latest and the
// lowest price, the age of the price, and a field for the price of the holding that has none.
func TestASaleShowsWhatItSellsAndAtLeastForWhat(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	rec := h.ownersPage(t, sellSuspended)
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Fief in Agents two", "9,50 EUR", "9,22 EUR", "1 trading day old", "data-sale-price", `data-units="51"`, "data-quoted", sellButton, `data-below="3"`,
		"You sign the 3% and the units above, not the prices.", "ends then", "stays unsold, unless you give it")
	if n := strings.Count(rec.Body.String(), "data-sale-price"); n != 1 {
		t.Errorf("%d holdings take a price, want 1", n)
	}
	rec = h.ownersPage(t, sellSuspended+"&below=2%2C5")
	wantBody(t, rec, `data-below="2.5"`)
	if got := h.sales.asked.GetBelowPercent(); got != "2.5" {
		t.Errorf("the core was asked for %q percent", got)
	}
	h.ownersPage(t, sellPath+"?scope=agent&id=agent-river")
	if got := h.sales.asked.GetScope(); got.GetId() != "agent-river" || got.GetKind() != viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT {
		t.Errorf("the core was asked for %v", got)
	}
}

func TestASaleThatCantBeIsNotOffered(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set   func(*harness)
		wants string
	}{
		"trading is off": {func(h *harness) { h.sales.noTrading = true }, "data-sale-trading-off"},
		"an active fief": {func(h *harness) {
			h.sales.fiefs = []*viewsv1.SaleFief{{FiefId: activeFiefID, State: viewsv1.FiefState_FIEF_STATE_ACTIVE}}
		}, "This fief is active."},
		"a fief handed over": {func(h *harness) {
			h.sales.fiefs = []*viewsv1.SaleFief{{FiefId: revokedFiefID, State: viewsv1.FiefState_FIEF_STATE_REVOKED}}
		}, "What this fief held is yours already"},
		"it holds nothing": {func(h *harness) { h.sales.fiefs[0].Holdings = nil }, "It holds nothing to sell."},
		"all is on sale": {func(h *harness) {
			for _, held := range h.sales.fiefs[0].GetHoldings() {
				held.OnSaleQuantity, held.Quantity = held.GetQuantity(), "0"
			}
		}, "Everything it holds is on sale now."},
		"its account lost its connection": {func(h *harness) { h.sales.fiefs[0].Connected = false }, "data-sale-no-connection"},
		"more than one sale takes":        {func(h *harness) { h.sales.most = 1 }, "This fief has 2 holdings to sell, and one sale takes at most 1. Sell them at your broker."},
		"more than one takes of several": {func(h *harness) {
			h.sales.most = 3
			h.sales.fiefs = append(h.sales.fiefs, saleOfTwo())
		}, "There are 4 holdings to sell here, and one sale takes at most 3. Open each fief above and sell from its own page."},
		"no fief holds any":  {func(h *harness) { h.sales.fiefs = nil }, "No fief here holds anything you can sell."},
		"no passkey is here": {func(h *harness) { h.auth.noPasskey = true }, "data-sale-no-passkey"},
	} {
		h := salesHarness(t)
		tt.set(h)
		rec := h.ownersPage(t, sellSuspended)
		wantStatus(t, rec, http.StatusOK)
		if body := rec.Body.String(); !strings.Contains(body, tt.wants) || strings.Contains(body, sellButton) {
			t.Errorf("%s: the page lacks %q or offers the sale", name, tt.wants)
		}
	}
	h := salesHarness(t)
	for _, query := range []string{"", "?fief=a&order=b", "?scope=agent", "?id=agent-river"} {
		wantStatus(t, h.ownersPage(t, sellPath+query), http.StatusNotFound)
	}
	h.sales.previewErr = codeErr(connect.CodeInvalidArgument, nil)
	wantStatus(t, h.ownersPage(t, sellSuspended+"&below=200"), http.StatusBadRequest)
	h.sales.previewErr = codeErr(connect.CodeUnimplemented, nil)
	wantStatus(t, h.ownersPage(t, sellSuspended), http.StatusNotFound)
	unwired := newHarnessWith(t, nil, func(c *Config) { c.Sales = nil })
	wantStatus(t, unwired.ownersPage(t, sellSuspended), http.StatusNotFound)
	unwired.fiefs.useFiefs()
	wantNoBody(t, unwired.ownersPage(t, fiefsPath+"/"+suspendedFiefID), "Sell what it holds")
}

// TestTheOwnerSignsWhatThePageShows has the core asked to have just the units and the percentage signed
// that the page shows, and the price that was typed.
func TestTheOwnerSignsWhatThePageShows(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	h.signSale(t)
	want := []*viewsv1.SaleOrderHolding{
		{FiefId: suspendedFiefID, Instrument: &viewsv1.Instrument{Isin: "XS0000000000", Symbol: "SYNB"}, Quantity: "51", Pricing: viewsv1.SalePricing_SALE_PRICING_PERCENT},
		{
			FiefId: suspendedFiefID, Instrument: &viewsv1.Instrument{Isin: "XS0000000000", Symbol: "SYNF"}, Quantity: "4", Pricing: viewsv1.SalePricing_SALE_PRICING_PRICE,
			Price: &viewsv1.Money{Amount: "1009.40", Currency: "EUR"},
		},
	}
	if diff := cmp.Diff(want, h.sales.begun.GetHoldings(), protocmp.Transform()); diff != "" || h.sales.begun.GetBelowPercent() != "3" {
		t.Errorf("signed at %s%% (-want +got):\n%s", h.sales.begun.GetBelowPercent(), diff)
	}
	left := strings.Replace(strings.Replace(shownHoldings, `"quoted":true`, `"quoted":false`, 1), "1 009,40", " ", 1)
	rec := h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/begin", `{"below":"3","holdings":`+left+`}`), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "Give a holding a price first.")
}

// TestASaleSaysWhatCameOfEachFief leads back to the page, which says what came of each fief and shows
// what there is to sell now at the same percentage. Only this UI's own answer to the session says so.
func TestASaleSaysWhatCameOfEachFief(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	to := h.signSale(t)
	at, err := url.Parse(to)
	if err != nil {
		t.Fatal(err)
	}
	if q := at.Query(); at.Path != sellPath || q.Get("fief") != suspendedFiefID || q.Get("below") != "3" {
		t.Fatalf("the sale leads to %s", to)
	}
	rec := h.ownersPage(t, to)
	wantBody(t, rec, "What came of your sale", ">Fief in <bdi>Agents two</bdi></a>: 2 sales are ordered.", "Everything it holds is on sale now.", "51 <bdi>", "4 <bdi>")
	wantNoBody(t, rec, sellButton, "data-sale-holding", "Fief fief-suspended")
	forged := at.Query()
	forged.Set(sellResultParam, "W10"+forged.Get(sellResultParam))
	wantNoBody(t, h.ownersPage(t, sellPath+"?"+forged.Encode()), "What came of your sale")

	for outcome, wants := range map[viewsv1.SaleOutcome]string{
		viewsv1.SaleOutcome_SALE_OUTCOME_CHANGED:       "The fief or the price of a holding is no longer as this page showed.",
		viewsv1.SaleOutcome_SALE_OUTCOME_UNAVAILABLE:   "Try again in a moment.",
		viewsv1.SaleOutcome_SALE_OUTCOME_REFUSED:       "no longer suspended, or its account has what it held",
		viewsv1.SaleOutcome_SALE_OUTCOME_NO_CONNECTION: "Nothing was sold. The fief&#39;s account has no trading connection now",
		viewsv1.SaleOutcome_SALE_OUTCOME_FAILED:        "Nobody can say yet whether it was sold.",
		99:                                             "Nobody can say yet whether it was sold.",
	} {
		h.sales.outcomes = map[string]*viewsv1.SoldFief{suspendedFiefID: {FiefId: suspendedFiefID, Outcome: outcome}}
		rec := h.ownersPage(t, h.signSale(t))
		if !strings.Contains(rec.Body.String(), wants) {
			t.Errorf("%s: the page lacks %q", outcome, wants)
		}
	}
}

// TestASecondPressOnAnOldPageSellsNothing signs the same page twice, as from a tab that still shows it:
// the second sells nothing and says that the fief changed. A holding without a price stays to sell.
func TestASecondPressOnAnOldPageSellsNothing(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	unpriced := strings.Replace(shownHoldings, "1 009,40", "", 1)
	press := func() string {
		wantStatus(t, h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/begin", `{"below":"3","holdings":`+unpriced+`}`), ownerSession)), http.StatusOK)
		done := h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/finish", `{"ceremonyId":"c-sale","credential":"{}"}`), ownerSession))
		return redirectOf(t, done)
	}
	rec := h.ownersPage(t, press())
	wantBody(t, rec, "1 sale is ordered. 1 holding without a price stays unsold.", "On sale now", "51 <bdi>", `data-units="4"`, sellButton)
	wantNoBody(t, rec, `data-units="51"`)
	wantBody(t, h.ownersPage(t, press()), "The fief or the price of a holding is no longer as this page showed.", `data-units="4"`)
}

// TestASaleSaysWhenItEnds says before and after the signature what becomes of what isn't sold: it ends
// as the market closes, or, where nobody can tell when that is, stays open until the owner cancels it.
func TestASaleSaysWhenItEnds(t *testing.T) {
	t.Parallel()
	const (
		ends  = "What isn't sold when the market closes ends then. Your Inbox tells you"
		stays = "data-sale-open-ended"
	)
	for _, tt := range []struct {
		name          string
		unknown       []bool
		orders, open  int32
		before, after []string
		not           string
	}{
		{"both close", []bool{false, false}, 2, 0, []string{ends}, []string{"2 sales are ordered. What isn&#39;t sold when the market closes ends then"}, stays},
		{
			"one can't be told",
			[]bool{false, true},
			2, 1,
			[]string{ends, stays, "What isn't sold of it stays open until you cancel it."},
			[]string{"1 of them stays open until you cancel it", "What isn&#39;t sold of the others when the market closes ends then"},
			"of these stays open",
		},
		{
			"neither can",
			[]bool{true, true},
			2, 2,
			[]string{stays, "What isn't sold of these stays open until you cancel it."},
			[]string{"2 sales are ordered. OpenFief can&#39;t tell when the market closes, so what isn&#39;t sold stays open until you cancel it"},
			ends,
		},
	} {
		h := salesHarness(t)
		for i, held := range h.sales.fiefs[0].GetHoldings() {
			held.CloseUnknown, held.LatestPrice = tt.unknown[i], eur("9.50")
		}
		rec := h.ownersPage(t, sellSuspended)
		wantBody(t, rec, tt.before...)
		wantNoBody(t, rec, tt.not)
		h.sales.outcomes = map[string]*viewsv1.SoldFief{suspendedFiefID: {FiefId: suspendedFiefID, Outcome: viewsv1.SaleOutcome_SALE_OUTCOME_SOLD, Orders: tt.orders, OpenEnded: tt.open}}
		wantBody(t, h.ownersPage(t, h.signSale(t)), tt.after...)
	}
}

// TestAnUnpricedHoldingStaysOpenOnlyIfItIsSold names a holding without a latest price, whose market's close
// nobody can tell, only where the page says that the owner may give it a price.
func TestAnUnpricedHoldingStaysOpenOnlyIfItIsSold(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	const own = "unless you give it a lowest price of your own. If you do, what isn't sold of "
	wantNoBody(t, h.ownersPage(t, sellSuspended), own)
	h.sales.fiefs[0].GetHoldings()[1].CloseUnknown = true
	rec := h.ownersPage(t, sellSuspended)
	wantBody(t, rec, own, " stays open until you cancel it, since OpenFief can't tell when the market closes.", "What isn't sold when the market closes ends then.")
	wantNoBody(t, rec, "data-sale-open-ended")
}

// TestTheOwnerPlacesTheOrdersOfASaleByHand offers a sale without a trading connection just where the core
// serves what the owner places by hand.
func TestTheOwnerPlacesTheOrdersOfASaleByHand(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	const offered = "Everything the fief holds is offered for sale at once."
	h.sales.fiefs[0].Connected = false
	wantNoBody(t, h.ownersPage(t, sellSuspended), offered)
	h.sales.fiefs[0].Connected, h.sales.fiefs[0].ByHand = false, true
	wantBody(t, h.ownersPage(t, sellSuspended), offered, sellButton, "so you place these orders at your broker yourself.")
}

func TestASaleThatSoldNothingSaysWhy(t *testing.T) {
	t.Parallel()
	for reason, words := range viewsv1.SaleRefusalReason_name {
		if want := saleRefusalWords(viewsv1.SaleRefusalReason(reason)); (want == "") != (reason == 0) {
			t.Errorf("%s has the words %q", words, want)
		}
	}
	h := salesHarness(t)
	h.sales.refuses = viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_SIGNED
	rec := h.serve(t, withSession(request(http.MethodPost, sellPath+"/sign/finish", `{"ceremonyId":"c-sale","credential":"{}"}`), ownerSession))
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, "Nothing was sold.")

	// Without an answer the page's script says that nobody knows.
	h.sales.refuses, h.sales.silent = 0, true
	if to := h.signSale(t); to != "" {
		t.Errorf("a sale without an answer leads to %q", to)
	}
	wantBody(t, h.ownersPage(t, sellSuspended), `data-unsure="/fiefs/sell?below=3&amp;fief=fief-suspended&amp;unsure"`)
	wantBody(t, h.ownersPage(t, sellSuspended+"&"+unsureParam), "data-sale-unsure")
}

// TestAnOpenSaleIsCancelledOnItsFiefsPage lists the owner's open sale with the way to cancel it.
func TestAnOpenSaleIsCancelledOnItsFiefsPage(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	h.fiefs.waits[suspendedFiefID].OwnSales = []*viewsv1.FiefOrder{{
		Id: "sale-1", Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "51", FilledQuantity: "15", LimitPrice: eur("9.22"),
		Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_WORKING, Owners: true,
	}}
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+suspendedFiefID), "Sales you ordered", "15 of 51", `name="order" value="sale-1"`, "Cancel this sale")
	post := func() int {
		rec := h.serve(t, withSession(form(sellPath+"/cancel", "order=sale-1&fief="+suspendedFiefID), ownerSession))
		return rec.Code
	}
	if code := post(); code != http.StatusSeeOther || h.sales.cancelled != "sale-1" {
		t.Errorf("the cancel answers %d and cancelled %q", code, h.sales.cancelled)
	}
	h.sales.refuses = viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CANCEL_UNCONFIRMED
	if code := post(); code != http.StatusConflict {
		t.Errorf("a cancel that isn't confirmed answers %d", code)
	}
}

// TestARevokedFiefsSaleIsCancelledOnItsPage has the page of a revoked fief list the owner's open sale with
// the way to cancel it, as the page that revokes says.
func TestARevokedFiefsSaleIsCancelledOnItsPage(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	h.fiefs.waits[revokedFiefID] = &viewsv1.GetFiefWaitingResponse{TradingConnection: viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED, OwnSales: []*viewsv1.FiefOrder{{
		Id: "sale-1", Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "51", FilledQuantity: "0", LimitPrice: eur("9.22"),
		Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_WORKING, Owners: true,
	}}}
	wantBody(t, h.ownersPage(t, fiefsPath+"/"+revokedFiefID), "Sales you ordered", `name="order" value="sale-1"`, `name="fief" value="`+revokedFiefID+`"`, "Cancel this sale")
}

func TestOnlyTheOwnerSells(t *testing.T) {
	t.Parallel()
	h := salesHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, sellSuspended, ""), viewerSession))
	wantNoBody(t, rec, sellButton)
	for _, step := range []string{"/sign/begin", "/sign/finish"} {
		rec = h.serve(t, withSession(request(http.MethodPost, sellPath+step, `{"below":"3","holdings":`+shownHoldings+`}`), viewerSession))
		if rec.Code == http.StatusOK {
			t.Errorf("a viewer's %s answers %s", step, rec.Body)
		}
	}
	rec = h.serve(t, withSession(form(sellPath+"/cancel", "order=sale-1"), viewerSession))
	if h.sales.begun != nil || h.sales.cancelled != "" {
		t.Errorf("a viewer sold or cancelled (%d)", rec.Code)
	}
}
