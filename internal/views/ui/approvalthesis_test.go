package ui

import (
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// agentsDraft is the text of a thesis as an agent might write it: with markup, a line that
// turns around and a character that doesn't show.
func agentsDraft() *thesisv1.ThesisDraft {
	return &thesisv1.ThesisDraft{
		Statement: "Chips stay scarce.<script>alert(1)</script>", Instruments: []string{"AAA", "BB\u200bB"},
		Horizon: thesisv1.Horizon_HORIZON_SHORT_TERM, Invalidation: []string{"Orders fall\u202e."}, Sources: []string{"A report."},
	}
}

// newFiefPage serves the page of a request for a new fief of a thesis stored with draft,
// after edit changed what is stored.
func newFiefPage(t *testing.T, draft *thesisv1.ThesisDraft, edit func(*fakeTheses, *thesisv1.ThesisVersion)) string {
	t.Helper()
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	asked := newFiefRequest(h, newFiefID, draft)
	h.approvals.locked(func() { h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{asked} })
	edit(h.theses, h.theses.byID["00000000000000a1"][0])
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+newFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	return rec.Body.String()
}

// approveButton is on a page that offers an approval.
const approveButton = `data-webauthn="approve"`

// TestNewFiefShowsItsThesis checks that the owner reads the whole text of the thesis
// version before they can sign its hash, as text of somebody else's.
func TestNewFiefShowsItsThesis(t *testing.T) {
	t.Parallel()
	page := newFiefPage(t, agentsDraft(), func(*fakeTheses, *thesisv1.ThesisVersion) {})
	for _, want := range []string{
		approveButton, "The text of version 1", "Chips stay scarce.&lt;script&gt;alert(1)&lt;/script&gt;", "Short-term", "AAA",
		`title="character U&#43;200B"`, `title="character U&#43;202E"`, "A report.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't have %q", want)
		}
	}
	for _, bad := range []string{"<script>alert", "\u200b", "\u202e"} {
		if strings.Contains(page, bad) {
			t.Errorf("the page has %q as it came", bad)
		}
	}
}

// TestNoApprovalWithoutTheThesis checks that a request whose thesis text isn't there, or is
// another, can be denied and not approved, and that no other text is shown for it.
func TestNoApprovalWithoutTheThesis(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		edit func(*fakeTheses, *thesisv1.ThesisVersion)
		says string
	}{
		"another text under the version": {func(_ *fakeTheses, v *thesisv1.ThesisVersion) { v.Draft.Sources = []string{"Another report."} }, thesisIsOther},
		"the text under another version": {func(_ *fakeTheses, v *thesisv1.ThesisVersion) { v.Version = 2 }, thesisIsOther},
		"a horizon this UI doesn't know": {func(_ *fakeTheses, v *thesisv1.ThesisVersion) { v.Draft.Horizon = 9 }, thesisIsOther},
		"no text":                        {func(_ *fakeTheses, v *thesisv1.ThesisVersion) { v.Draft = nil }, thesisIsOther},
		"no such thesis":                 {func(f *fakeTheses, _ *thesisv1.ThesisVersion) { clear(f.byID) }, thesisIsOther},
		"a core that fails":              {func(f *fakeTheses, _ *thesisv1.ThesisVersion) { f.fails = connect.CodeUnavailable }, thesisNotGiven},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := newFiefPage(t, agentsDraft(), tt.edit)
			if strings.Contains(page, approveButton) || strings.Contains(page, "data-shown") {
				t.Error("the page offers an approval")
			}
			if strings.Contains(page, "Chips stay scarce") {
				t.Error("the page shows a text that isn't the one signed")
			}
			if !strings.Contains(page, strings.ReplaceAll(tt.says, "'", "&#39;")) || !strings.Contains(page, ">Deny<") {
				t.Errorf("the page doesn't say %q, or offers no way to deny", tt.says)
			}
		})
	}
}

// TestNoApprovalOfAThesisWithoutAPart checks that a request can't be approved when the text
// it names has the hash the owner would sign, but lacks a part or has an unknown horizon.
func TestNoApprovalOfAThesisWithoutAPart(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*thesisv1.ThesisDraft){
		"no statement":               func(d *thesisv1.ThesisDraft) { d.Statement = "" },
		"no horizon":                 func(d *thesisv1.ThesisDraft) { d.Horizon = thesisv1.Horizon_HORIZON_UNSPECIFIED },
		"an unknown horizon":         func(d *thesisv1.ThesisDraft) { d.Horizon = 9 },
		"no instruments":             func(d *thesisv1.ThesisDraft) { d.Instruments = nil },
		"an instrument with no name": func(d *thesisv1.ThesisDraft) { d.Instruments = []string{"AAA", ""} },
		"nothing it is wrong by":     func(d *thesisv1.ThesisDraft) { d.Invalidation = nil },
		"no sources":                 func(d *thesisv1.ThesisDraft) { d.Sources = nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			draft := agentsDraft()
			edit(draft)
			page := newFiefPage(t, draft, func(*fakeTheses, *thesisv1.ThesisVersion) {})
			if strings.Contains(page, approveButton) || strings.Contains(page, "data-shown") {
				t.Error("the page offers an approval")
			}
			if !strings.Contains(page, strings.ReplaceAll(thesisNotWhole, "'", "&#39;")) || !strings.Contains(page, ">Deny<") {
				t.Error("the page doesn't say that a part is missing, or offers no way to deny")
			}
		})
	}
}
