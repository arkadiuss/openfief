package identity_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestApprovalAuditEntries checks that every state has an audit action of its
// own, that an entry names the approval alone, and that only one approved names
// the passkey, and only it can be refused (D-211).
func TestApprovalAuditEntries(t *testing.T) {
	t.Parallel()
	owner := identity.Actor{Kind: identity.ActorOwner, ID: string(approvalSession)}
	approval := identity.Ref{Kind: identity.RefApproval, ID: string(approvalID)}
	passkey := identity.Ref{Kind: identity.RefPasskey, ID: "AQIDBAUGBwgJCgsMDQ4PEA"}
	alone, both := []identity.Ref{approval}, []identity.Ref{approval, passkey}
	for state, want := range map[string]identity.AuditAction{
		"open": "approval_requested", "approved": "approval_approved", "denied": "approval_denied", "used": "approval_used",
		"expired": "approval_expired", "superseded": "approval_superseded", "withdrawn": "approval_withdrawn",
		"refused": "approval_refused",
	} {
		parsed, err := identity.ParseApprovalState(state)
		if err != nil {
			t.Fatalf("ParseApprovalState(%s): %v", state, err)
		}
		action, err := identity.ApprovalAction(parsed)
		if err != nil || action != want {
			t.Errorf("ApprovalAction(%s) = %s, %v; want %s", state, action, err, want)
		}
		signed := parsed == identity.ApprovalApproved
		for name, e := range map[string]struct {
			outcome identity.AuditOutcome
			refs    []identity.Ref
			ok      bool
		}{
			"the approval": {identity.OutcomeOK, alone, !signed}, "the approval and a passkey": {identity.OutcomeOK, both, signed},
			"the approval, refused": {identity.OutcomeRefused, alone, signed}, "both, refused": {identity.OutcomeRefused, both, false},
			"a passkey": {identity.OutcomeOK, both[1:], false}, "two approvals": {identity.OutcomeOK, []identity.Ref{approval, approval}, false},
			"nothing": {identity.OutcomeOK, nil, false},
		} {
			if _, entryErr := identity.NewAuditEntry(approvalStart(), owner, action, e.outcome, e.refs...); (entryErr == nil) != e.ok {
				t.Errorf("a %s entry naming %s = %v, want ok %t", action, name, entryErr, e.ok)
			}
		}
	}
}

// TestApprovalStateIsClosed checks that no other text is a state, or has an
// action.
func TestApprovalStateIsClosed(t *testing.T) {
	t.Parallel()
	if _, err := identity.ApprovalAction("nonsense"); !errors.Is(err, identity.ErrInvalidAuditEntry) {
		t.Errorf("ApprovalAction of no state = %v, want %v", err, identity.ErrInvalidAuditEntry)
	}
	if _, err := identity.ParseApprovalState("nonsense"); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("ParseApprovalState of no state = %v, want %v", err, identity.ErrInvalidApproval)
	}
}

// TestApprovalNotTakenEntry checks that an approval that was not taken is
// always entered as refused, with the approval and the passkey.
func TestApprovalNotTakenEntry(t *testing.T) {
	t.Parallel()
	owner := identity.Actor{Kind: identity.ActorOwner, ID: string(approvalSession)}
	approval := identity.Ref{Kind: identity.RefApproval, ID: string(approvalID)}
	passkey := identity.Ref{Kind: identity.RefPasskey, ID: "AQIDBAUGBwgJCgsMDQ4PEA"}
	for _, tt := range []struct {
		outcome identity.AuditOutcome
		refs    []identity.Ref
		ok      bool
	}{
		{identity.OutcomeRefused, []identity.Ref{approval, passkey}, true},
		{identity.OutcomeRefused, []identity.Ref{approval}, false},
		{identity.OutcomeOK, []identity.Ref{approval, passkey}, false},
	} {
		if _, err := identity.NewAuditEntry(approvalStart(), owner, identity.ActionApprovalNotTaken, tt.outcome, tt.refs...); (err == nil) != tt.ok {
			t.Errorf("a %s entry with %d references = %v, want ok %t", tt.outcome, len(tt.refs), err, tt.ok)
		}
	}
}
