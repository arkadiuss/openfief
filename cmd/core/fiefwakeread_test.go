package main

import (
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/prototext"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// reviewedSharedWake records a wake of the shared fief's agent with an order sent in it, and the review
// it wrote with the core's records, and returns the wake.
func (f *readersFixture) reviewedSharedWake(t *testing.T) orchestrationapp.ListedWake {
	t.Helper()
	s := orchestrationpg.New(joined(f.pool))
	wake := listedWakeOf(t, s, sharedFief, 2, orchestrationapp.End{State: orchestration.WakeDone})
	f.later()
	sent := f.submission(t, sharedFief, "wake-buy", execution.SideBuy, 1)
	sent.Wake = int64(wake.ID)
	_, err := f.ledger.Submit(t.Context(), sent)
	noErr(t, "sending an order in the wake", err)
	value := zloty(t, "5000")
	fall := kernel.NewDecimal(0, 0)
	noErr(t, "a review", s.AddReview(t.Context(), &orchestrationapp.WrittenReview{
		Wake: wake.ID, Fief: sharedFief, Agent: "agent-1", Install: "install-1", ThesisVersion: 1, Written: wakeDay(2),
		WakeCause: wake.Cause, WakeBegan: wake.Began, WakeEvents: wake.Events,
		Review: orchestration.Review{
			Holds: orchestration.ThesisHoldsYes, Nearest: readersThesis,
			Proposal: &orchestration.ThesisProposal{Why: "A proposedwhy.", Draft: *draftSaying(t, "A proposedtext.")},
			Holdings: []orchestration.ReviewHolding{{ISIN: f.in.ISIN.String(), Symbol: "AGENTSWORD", Reason: "a reason"}},
		},
		Records: &orchestrationapp.ReviewRecords{
			Value: &orchestrationapp.RecordedValue{Value: value, Peak: value}, Fall: &fall,
			LimitUnknown: orchestrationapp.Unknown{Why: orchestrationapp.RecordNotOpen},
			Holdings:     []orchestrationapp.RecordedHolding{{Instrument: recordedInstrument(f.in), Units: quantity(3), Cost: zloty(t, "300")}},
		},
	}))
	return wake
}

// TestAWakeAndItsReviewAreServed reads a fief's wakes through the real core, over its own stores: the
// owner gets the review with the core's records, a viewer without the thesis grant neither, and the agent's
// symbol is nobody's (D-297, D-298, D-320).
func TestAWakeAndItsReviewAreServed(t *testing.T) {
	t.Parallel()
	f := newReadersFixture(t)
	wake := f.reviewedSharedWake(t)
	c := f.client(uiCaller)
	get := func(session string) *viewsv1.GetFiefWakeResponse {
		got, err := c.GetFiefWake(t.Context(), connect.NewRequest(&viewsv1.GetFiefWakeRequest{
			Origin: localUI, SessionToken: session, FiefId: string(sharedFief), WakeId: string(wake.Name),
		}))
		noErr(t, "reading the wake", err)
		return got.Msg
	}
	owner := get(f.owner)
	wantOwnersWake(t, owner)
	wantProposed(t, owner)
	reader := get(f.viewer)
	if text := prototext.Format(reader); reader.GetReview() != nil || strings.Contains(text, readersThesis) || strings.Contains(text, "5000") || strings.Contains(text, "proposed") || !reader.GetWake().GetWithheld() {
		t.Errorf("a viewer without the thesis grant is told %s", text)
	}
	f.exec(t, thesesToAlice)
	if got := get(f.viewer); got.GetReview().GetRecords() == nil || got.GetReview().GetThesisProposal().GetDraft() == nil {
		t.Errorf("a viewer with the thesis grant is told %s", prototext.Format(got))
	}
	f.acceptsTheProposal(t, string(wake.Name))
	for _, session := range []string{f.owner, f.viewer} {
		if got := get(session).GetReview().GetThesisProposal().GetAcceptedVersion(); got != 2 {
			t.Errorf("a reader of the review is told it was accepted as version %d, want 2", got)
		}
	}
}

// wantProposed fails the test unless the owner got the proposal, not yet accepted, under the
// first version.
func wantProposed(t *testing.T, owner *viewsv1.GetFiefWakeResponse) {
	t.Helper()
	p := owner.GetReview().GetThesisProposal()
	if p.GetDraft().GetStatement() != "A proposedtext." || p.GetWhy() != "A proposedwhy." || p.GetAcceptedVersion() != 0 || owner.GetReview().GetThesisVersion() != 1 {
		t.Errorf("the owner is told of the proposal %v", p)
	}
}

// wantOwnersWake fails the test unless the owner got the review with the records stored with it, one order,
// and no word of the agent's for an instrument.
func wantOwnersWake(t *testing.T, owner *viewsv1.GetFiefWakeResponse) {
	t.Helper()
	records := owner.GetReview().GetRecords()
	got := make([]string, 0, 4)
	got = append(got, records.GetValue().GetValue().GetAmount(), records.GetFallPercentOfPeak(), strconv.FormatBool(records.GetDrawdownLimitUnknown().GetFiefNotOpen()))
	for _, h := range records.GetHoldings() {
		got = append(got, h.GetQuantity())
	}
	if diff := cmp.Diff([]string{"5000", "0", "true", "3"}, got); diff != "" {
		t.Errorf("the owner's records (-want +got):\n%s", diff)
	}
	if text := prototext.Format(owner); !strings.Contains(text, readersThesis) || strings.Contains(text, "AGENTSWORD") || len(owner.GetOrders()) != 1 {
		t.Errorf("the owner is told %s", text)
	}
}

// acceptsTheProposal has the owner accept what the wake's review proposes, through the core.
func (f *readersFixture) acceptsTheProposal(t *testing.T, wake string) {
	t.Helper()
	got, err := f.theses.AcceptProposedThesis(t.Context(), connect.NewRequest(&thesisv1.AcceptProposedThesisRequest{
		Origin: localUI, SessionToken: f.owner, FiefId: string(sharedFief), WakeId: wake,
	}))
	noErr(t, "accepting the proposed thesis", err)
	versions := got.Msg.GetThesis().GetVersions()
	if len(versions) != 2 || versions[1].GetDraft().GetStatement() != "A proposedtext." {
		t.Errorf("the accepted thesis is %v", got.Msg.GetThesis())
	}
	// The fief's page has the new version beside the approved one, from which the pages of
	// what was written under the first tell that the text changed since.
	fief, err := f.client(uiCaller).GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{Origin: localUI, SessionToken: f.owner, FiefId: string(sharedFief)}))
	noErr(t, "reading the fief", err)
	if th := fief.Msg.GetFief().GetThesis(); th.GetApprovedVersion() != 1 || th.GetLatestVersion() != 2 {
		t.Errorf("the fief's thesis is %v", th)
	}
}
