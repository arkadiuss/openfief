package ui

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// priceOn is a stored price of a listing on a day, of the source it is valued at.
func priceOn(isin, symbol, day, volume string) *viewsv1.InstrumentPrice {
	return &viewsv1.InstrumentPrice{Instrument: &viewsv1.Instrument{Isin: isin, Symbol: symbol}, Date: day, Primary: true, Volume: volume}
}

// wholePrices has a close and a volume of both instruments of signedRuleSet.
func wholePrices(isin string) ([]*viewsv1.InstrumentPrice, error) {
	return []*viewsv1.InstrumentPrice{priceOn(isin, "AAA", "2026-11-20", "5"), priceOn(isin, "B&B", "2026-11-20", "7")}, nil
}

// pageWithPrices serves the page of the request asked with the prices, and returns it with
// the ISINs that were asked for.
func pageWithPrices(t *testing.T, asked func(h *harness) *identityv1.GetApprovalResponse, prices func(isin string) ([]*viewsv1.InstrumentPrice, error)) (page string, isins []string) { //nolint:nonamedreturns // two values of plain types
	t.Helper()
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	r := asked(h)
	h.approvals.locked(func() { h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{r} })
	h.read.pricesOf = func(isin string) ([]*viewsv1.InstrumentPrice, error) {
		isins = append(isins, isin)
		return prices(isin)
	}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+r.GetApproval().GetId(), ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	return strings.NewReplacer(`<span class="mono">`, "", "</span>", "").Replace(rec.Body.String()), isins
}

func askedNewFief(h *harness) *identityv1.GetApprovalResponse {
	return newFiefRequest(h, newFiefID, agentsDraft())
}

const (
	lacksPrices  = "data-approval-lacking"
	pricesUnread = "OpenFief doesn't give the prices"
)

// TestApprovalSaysWhichPricesThereAre checks that the page of each request that names
// instruments says of each, whole, the days of its latest close and volume, that a missing
// one is a warning which stands in the way of no approval, and that neither another source's
// price nor another listing's counts (D-244).
func TestApprovalSaysWhichPricesThereAre(t *testing.T) {
	t.Parallel()
	page, isins := pageWithPrices(t, askedNewFief, func(isin string) ([]*viewsv1.InstrumentPrice, error) {
		if isin != "PL0000000001" {
			return []*viewsv1.InstrumentPrice{priceOn(isin, "OTHER", "2026-11-20", "9")}, nil
		}
		check := priceOn(isin, "AAA", "2026-11-21", "3")
		check.Primary = false
		return []*viewsv1.InstrumentPrice{priceOn(isin, "AAA", "2026-11-18", "5"), priceOn(isin, "AAA", "2026-11-19", "0"), priceOn(isin, "AAA", "2026-11-20", ""), check}, nil
	})
	for _, want := range []string{
		approveButton, lacksPrices, "PL0000000001 (AAA)", "Close: 2026-11-20<br>Volume: 2026-11-19", "PL0000000002 (B&amp;B)", "Close: none<br>Volume: none", "it isn't part of what you sign",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't have %q", want)
		}
	}
	if strings.Contains(page, pricesUnread) || !slices.Equal(isins, []string{"PL0000000001", "PL0000000002"}) {
		t.Errorf("the page asked for %v, want each ISIN once and every one known", isins)
	}
	for name, asked := range map[string]func(*harness) *identityv1.GetApprovalResponse{
		"a new fief": askedNewFief, "a reapproval": func(*harness) *identityv1.GetApprovalResponse { return reapprovalRequest(reapprovalID) },
	} {
		page, _ = pageWithPrices(t, asked, wholePrices)
		if strings.Count(page, "Close: 2026-11-20<br>Volume: 2026-11-20") != 2 || strings.Contains(page, lacksPrices) || !strings.Contains(page, approveButton) {
			t.Errorf("the page of %s doesn't say that every price is there", name)
		}
	}
}

// TestApprovalWithoutItsPrices checks that a core that fails keeps the owner from no
// decision, says of no instrument that it has no price, and doesn't hide the others.
func TestApprovalWithoutItsPrices(t *testing.T) {
	t.Parallel()
	page, _ := pageWithPrices(t, askedNewFief, func(isin string) ([]*viewsv1.InstrumentPrice, error) {
		if isin == "PL0000000001" {
			return nil, codeErr(connect.CodeUnavailable, nil)
		}
		return wholePrices(isin)
	})
	for _, want := range []string{approveButton, pricesUnread, "Close: not known now<br>Volume: not known now", "Close: 2026-11-20"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't have %q", want)
		}
	}
	if strings.Contains(page, lacksPrices) || strings.Contains(page, "none<br>") {
		t.Error("the page says that there is no price, which it doesn't know")
	}
	over := func(h *harness) *identityv1.GetApprovalResponse {
		return inState(askedNewFief(h), identityv1.ApprovalState_APPROVAL_STATE_DENIED)
	}
	if page, isins := pageWithPrices(t, over, wholePrices); len(isins) > 0 || strings.Contains(page, "data-approval-prices") {
		t.Errorf("the page of a request that is over looks up the prices of %v", isins)
	}
}
