package ui

import (
	"net/http"
	"strings"
	"testing"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestReapprovalShowsTheWorthNow checks that the page of an open reapproval shows what the
// fief is worth now beside what it was worth when the owner was asked, that a worth that
// isn't known is said to be so and stands in the way of no approval, and that a request
// that is over reads none (D-246).
func TestReapprovalShowsTheWorthNow(t *testing.T) {
	t.Parallel()
	worth := &viewsv1.FiefValue{Value: eur("4200.00"), Peak: eur("5600.00"), FallPercentOfPeak: "25"}
	for name, tt := range map[string]struct {
		fief *viewsv1.Fief
		says string
	}{
		"a fief with a worth":    {&viewsv1.Fief{Id: "fief-1", Value: worth}, "which is 25% below its highest value"},
		"a fief nothing values":  {&viewsv1.Fief{Id: "fief-1"}, "OpenFief can't value the fief now"},
		"a core that gives none": {&viewsv1.Fief{Id: "fief-2", Value: worth}, "OpenFief gave no answer"},
	} {
		h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
		h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{reapprovalRequest(reapprovalID)}
		h.fiefs.fiefs = []*viewsv1.Fief{tt.fief}
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+reapprovalID, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		page := rec.Body.String()
		_, now, found := strings.Cut(page, "data-approval-worth")
		now, _, _ = strings.Cut(now, "</dd>")
		if !found || !strings.Contains(now, tt.says) || !strings.Contains(now, "isn't part of what you sign") {
			t.Errorf("%s: the page says %q, want %q", name, now, tt.says)
		}
		if !strings.Contains(page, "Worth when you were asked") || !strings.Contains(page, approveButton) {
			t.Errorf("%s: the page lacks the worth that is signed, or offers no approval", name)
		}
	}
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	h.approvals.served = true
	h.approvals.requests = []*identityv1.GetApprovalResponse{inState(reapprovalRequest(reapprovalID), identityv1.ApprovalState_APPROVAL_STATE_DENIED)}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+reapprovalID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	if h.fiefs.called("GetFief") != 0 || strings.Contains(rec.Body.String(), "data-approval-worth") {
		t.Error("the page of a request that is over shows what the fief is worth now")
	}
}

// TestReapprovalOfACoreWithoutFiefs checks that a UI that isn't given the fiefs says that
// the worth isn't known.
func TestReapprovalOfACoreWithoutFiefs(t *testing.T) {
	t.Parallel()
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now, c.Fiefs = FiefApprovalViews(), approvalsNow, nil })
	h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{reapprovalRequest(reapprovalID)}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+reapprovalID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Not known: OpenFief gave no answer", approveButton)
}
