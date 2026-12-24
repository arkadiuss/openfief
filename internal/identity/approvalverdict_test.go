package identity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestApprovalVerdict checks what each verdict must name, and that a sentence
// or an amount is no name.
func TestApprovalVerdict(t *testing.T) {
	t.Parallel()
	const taken, ruledOut, notTaken = identity.ApprovalTaken, identity.ApprovalRuledOut, identity.ApprovalNotTaken
	for _, tt := range []struct {
		verdict identity.ApprovalVerdict
		ok      bool
	}{
		{identity.ApprovalVerdict{Outcome: taken}, true},
		{identity.ApprovalVerdict{Outcome: taken, Rule: "price.band"}, false},
		{identity.ApprovalVerdict{Outcome: ruledOut, Rule: "price.band"}, true},
		{identity.ApprovalVerdict{Outcome: ruledOut}, false},
		{identity.ApprovalVerdict{Outcome: ruledOut, Rule: "price.band", Reason: "no_quote"}, false},
		{identity.ApprovalVerdict{Outcome: ruledOut, Rule: "Over the band"}, false},
		{identity.ApprovalVerdict{Outcome: notTaken, Rule: "price.band", Reason: "no_quote"}, true},
		{identity.ApprovalVerdict{Outcome: notTaken, Rule: "price.band"}, false},
		{identity.ApprovalVerdict{Outcome: notTaken, Reason: "no_quote"}, false},
		{identity.ApprovalVerdict{Outcome: notTaken, Rule: "price.band", Reason: "12.50 PLN"}, false},
		{identity.ApprovalVerdict{}, false},
		{identity.ApprovalVerdict{Outcome: "approved"}, false},
	} {
		if err := tt.verdict.Validate(); (err == nil) != tt.ok || (err != nil && !errors.Is(err, identity.ErrInvalidApproval)) {
			t.Errorf("%+v: %v, want ok %t", tt.verdict, err, tt.ok)
		}
	}
}

// TestApprovalRefusedByARule checks that a rule ends an open request only,
// before its expiry, with the rule's ID and no decision or signature.
func TestApprovalRefusedByARule(t *testing.T) {
	t.Parallel()
	for state, want := range map[identity.ApprovalState]error{
		identity.ApprovalOpen: nil, identity.ApprovalApproved: identity.ErrApprovalDecided, identity.ApprovalDenied: identity.ErrApprovalDecided,
		identity.ApprovalExpired: identity.ErrApprovalExpired, identity.ApprovalRefused: identity.ErrApprovalDecided,
	} {
		a := approvalIn(t, state)
		if _, err := a.Refuse(approvalStart(), "price.band"); !errors.Is(err, want) {
			t.Errorf("Refuse of one %s = %v, want %v", state, err, want)
		}
	}
	a := approvalIn(t, identity.ApprovalOpen)
	at := approvalStart().Add(time.Minute)
	got, err := a.Refuse(at, "price.band")
	if err != nil {
		t.Fatalf("Refuse: %v", err)
	}
	want := identity.Approval{Request: a.Request, State: identity.ApprovalRefused, RefusedBy: "price.band", EndedAt: at}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("a refusal by a rule (-want +got):\n%s", diff)
	}
	if _, err := a.Refuse(at, ""); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("Refuse by no rule = %v, want %v", err, identity.ErrInvalidApproval)
	}
	if _, err := a.Refuse(a.Request.ExpiresAt, "price.band"); !errors.Is(err, identity.ErrApprovalExpired) {
		t.Errorf("Refuse at the expiry = %v, want %v", err, identity.ErrApprovalExpired)
	}
}
