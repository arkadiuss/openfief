package ui

import (
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// orderPage serves the page of a request to approve an order that names version of its
// thesis, over a core that has versions of it, or fails with fails.
func orderPage(t *testing.T, version, versions int, fails connect.Code, state identityv1.ApprovalState) string {
	t.Helper()
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	o := approvals.Order{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: "00000000000000a1", Account: "account-1", Intent: `"buy-1"`, ThesisVersion: version,
		Side: "buy", ISIN: "XX0000000001", Symbol: `"AAA"`, Units: "3", Limit: approvals.Amount{Amount: "101.5", Currency: "PLN"}, Fee: approvals.Amount{Amount: "5", Currency: "PLN"},
	}
	content, err := approvals.Encode(o)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	asked := inState(askedFor(newFiefID, string(content)), state)
	asked.Approval.Kind, asked.Approval.ContentFormat, asked.Approval.Subject = approvals.KindOrder, approvals.FormatOrder, approvals.OrderSubject("buy-1")
	stored := make([]*thesisv1.ThesisVersion, 0, versions)
	for n := range versions {
		stored = append(stored, h.theses.version(n+1, agentsDraft()))
	}
	if versions > 0 {
		h.theses.byID[o.Thesis] = stored
	}
	h.theses.fails = fails
	h.approvals.locked(func() { h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{asked} })
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+newFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	return rec.Body.String()
}

// TestOrderSaysWhetherItsThesisChanged checks that the page of an order names the version of
// the thesis it was written under and says whether the text changed since, that none of this
// keeps the owner from approving it, and that a request that is over says nothing.
func TestOrderSaysWhetherItsThesisChanged(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		version, versions int
		fails             connect.Code
		says              string
	}{
		"the same text":     {version: 2, versions: 2, says: "Its text is the same as when the agent wrote this order."},
		"a newer text":      {version: 1, versions: 3, says: "Its text has changed since the agent wrote this order: it is at version 3 now."},
		"no such version":   {version: 4, versions: 3, says: "OpenFief has no version 4 of this thesis"},
		"no such thesis":    {version: 1, says: "OpenFief has no version 1 of this thesis"},
		"a core that fails": {version: 1, versions: 1, fails: connect.CodeUnavailable, says: "Not known: OpenFief gave no answer."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := orderPage(t, tt.version, tt.versions, tt.fails, identityv1.ApprovalState_APPROVAL_STATE_OPEN)
			_, now, found := strings.Cut(page, "data-approval-thesis-since")
			now, _, _ = strings.Cut(now, "</dd>")
			if !found || !strings.Contains(now, tt.says) || !strings.Contains(now, "isn't part of what you sign") {
				t.Errorf("the page says %q, want %q", now, tt.says)
			}
			if !strings.Contains(page, approveButton) || !strings.Contains(page, "except what is said to be no part of it") {
				t.Error("the page offers no approval, or says that all its words are signed")
			}
		})
	}
	if page := orderPage(t, 1, 3, 0, identityv1.ApprovalState_APPROVAL_STATE_DENIED); strings.Contains(page, "data-approval-thesis-since") {
		t.Error("a request that is over says whether the thesis changed")
	}
}
