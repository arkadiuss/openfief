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
	wantOwnersWake(t, get(f.owner))
	reader := get(f.viewer)
	if text := prototext.Format(reader); reader.GetReview() != nil || strings.Contains(text, readersThesis) || strings.Contains(text, "5000") || !reader.GetWake().GetWithheld() {
		t.Errorf("a viewer without the thesis grant is told %s", text)
	}
	f.exec(t, thesesToAlice)
	if got := get(f.viewer); got.GetReview().GetRecords() == nil {
		t.Errorf("a viewer with the thesis grant is told %s", prototext.Format(got))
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
