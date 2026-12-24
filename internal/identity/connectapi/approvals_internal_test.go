package connectapi

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// TestFinishedApprovalOnTheContract checks that the page learns which rule
// refused a request, or why its approval was not taken, and that every state
// has its contract value.
func TestFinishedApprovalOnTheContract(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	r, err := identity.NewApprovalRequest("00112233445566aa", &identity.ApprovalItem{
		Kind: "test.change", Subject: "subject-1", Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte("{}")},
	}, now, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("NewApprovalRequest: %v", err)
	}
	open := identity.OpenApproval(&r)
	refused, err := open.Refuse(now, "price.band")
	if err != nil {
		t.Fatalf("Refuse: %v", err)
	}
	got := pbFinished(&app.FinishedApproval{Approval: refused})
	if a := got.GetApproval(); a.GetState() != identityv1.ApprovalState_APPROVAL_STATE_REFUSED || a.GetRefusedByRule() != "price.band" || got.GetNotTaken() != nil {
		t.Errorf("refused by a rule = %v", got)
	}
	got = pbFinished(&app.FinishedApproval{
		Approval: open, NotTaken: &identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: "price.band", Reason: "no_quote"},
	})
	if diff := cmp.Diff(&identityv1.ApprovalNotTaken{Rule: "price.band", Reason: "no_quote"}, got.GetNotTaken(), protocmp.Transform()); diff != "" {
		t.Errorf("not taken (-want +got):\n%s", diff)
	}
	if states := pbApprovalStates(); len(states) != len(identityv1.ApprovalState_name)-1 || got.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_OPEN {
		t.Errorf("%d states on the contract, and an open request is %v", len(states), got.GetApproval().GetState())
	}
}
