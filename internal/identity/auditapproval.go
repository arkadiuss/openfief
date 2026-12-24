package identity

import "fmt"

// The audit actions of approvals (D-211, D-244, D-250), each naming the
// approval by its ID. What is asked, its kind and its subject are in the
// approval's record, never in the log.
const (
	// ActionApprovalRequested is a context of the core asking the owner to
	// approve something. The actor is the system, or the owner when they asked for
	// the change themself.
	ActionApprovalRequested AuditAction = "approval_requested"
	// ActionApprovalApproved is the owner approving a request with a passkey,
	// which the entry names, or, refused, an assertion that didn't verify.
	ActionApprovalApproved AuditAction = "approval_approved"
	// ActionApprovalDenied is the owner denying a request.
	ActionApprovalDenied AuditAction = "approval_denied"
	// ActionApprovalUsed is the change an approval was for being made with it.
	// The change has an entry of its own.
	ActionApprovalUsed AuditAction = "approval_used"
	// ActionApprovalExpired is a request whose expiry came before it was used.
	ActionApprovalExpired AuditAction = "approval_expired"
	// ActionApprovalSuperseded is a request a later one took the place of.
	ActionApprovalSuperseded AuditAction = "approval_superseded"
	// ActionApprovalWithdrawn is a request the context that made it no longer
	// asks.
	ActionApprovalWithdrawn AuditAction = "approval_withdrawn"
	// ActionApprovalRefused is a rule denying a request when the owner approved
	// it. The rule is in the approval's record.
	ActionApprovalRefused AuditAction = "approval_refused"
	// ActionApprovalNotTaken is the owner's approval, with the passkey named,
	// not being taken, because a rule could not be checked, the context that asked
	// failed, or something else ended the request first: always refused. The
	// signature is spent.
	ActionApprovalNotTaken AuditAction = "approval_not_taken"
)

// RefApproval is an approval request and the approval it becomes, by its ID.
const RefApproval RefKind = "approval"

// approvalActionKinds returns the kinds of record each action of an approval may
// name, for actionKinds.
func approvalActionKinds() map[AuditAction][]RefKind {
	return map[AuditAction][]RefKind{
		ActionApprovalRequested:  {RefApproval},
		ActionApprovalApproved:   {RefApproval, RefPasskey},
		ActionApprovalDenied:     {RefApproval},
		ActionApprovalUsed:       {RefApproval},
		ActionApprovalExpired:    {RefApproval},
		ActionApprovalSuperseded: {RefApproval},
		ActionApprovalWithdrawn:  {RefApproval},
		ActionApprovalRefused:    {RefApproval},
		ActionApprovalNotTaken:   {RefApproval, RefPasskey},
	}
}

// isApprovalAction reports whether a is an action of an approval.
func isApprovalAction(a AuditAction) bool {
	_, ok := approvalActionKinds()[a]
	return ok
}

// ApprovalAction returns the action of the entry for an approval that came to
// state.
func ApprovalAction(state ApprovalState) (AuditAction, error) {
	actions := map[ApprovalState]AuditAction{
		ApprovalOpen: ActionApprovalRequested, ApprovalApproved: ActionApprovalApproved, ApprovalDenied: ActionApprovalDenied,
		ApprovalUsed: ActionApprovalUsed, ApprovalExpired: ActionApprovalExpired, ApprovalSuperseded: ActionApprovalSuperseded,
		ApprovalWithdrawn: ActionApprovalWithdrawn, ApprovalRefused: ActionApprovalRefused,
	}
	action, ok := actions[state]
	if !ok {
		return "", fmt.Errorf("%w: unknown state of an approval", ErrInvalidAuditEntry)
	}
	return action, nil
}

// validateApprovalEntry checks an entry of an approval: it names the approval
// once, and one approved names the passkey too. An approval can be refused, and
// then no passkey is named, since none was proven; one that was not taken
// always is, with the passkey that was. No other step is refused.
func validateApprovalEntry(e *AuditEntry) error {
	count := map[RefKind]int{}
	for _, r := range e.Refs {
		count[r.Kind]++
	}
	outcome, keys := OutcomeOK, 0
	switch {
	case e.Action == ActionApprovalNotTaken:
		outcome, keys = OutcomeRefused, 1
	case e.Action == ActionApprovalApproved && e.Outcome == OutcomeRefused:
		outcome = OutcomeRefused
	case e.Action == ActionApprovalApproved:
		keys = 1
	}
	if e.Outcome != outcome || count[RefApproval] != 1 || count[RefPasskey] != keys {
		return fmt.Errorf("%w: a %s entry names its approval, and the passkey that approved it", ErrInvalidAuditEntry, e.Action)
	}
	return nil
}
