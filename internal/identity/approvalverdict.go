package identity

import (
	"cmp"
	"fmt"
	"time"
)

// ApprovalOutcome is what the context that asked for an approval made of it the
// moment the owner gave it.
type ApprovalOutcome string

// The outcomes, a closed set.
const (
	// ApprovalTaken: its rules allow what the owner approved, and it is done.
	ApprovalTaken ApprovalOutcome = "taken"
	// ApprovalRuledOut: a rule now denies what the owner approved. The request
	// ends (ApprovalRefused): it is neither approved nor denied by the owner.
	ApprovalRuledOut ApprovalOutcome = "ruled_out"
	// ApprovalNotTaken: a rule can't be checked just now, such as for want of a
	// price. The request stays open, the signature is dropped, and the owner
	// approves again later with a new one.
	ApprovalNotTaken ApprovalOutcome = "not_taken"
)

// ApprovalVerdict is the answer of the context that asked for an approval when
// the owner gives it. The zero value is none.
type ApprovalVerdict struct {
	Outcome ApprovalOutcome
	// Rule is the ID of the rule that denies or can't be checked, and Reason
	// says why it can't, both names in the shape of a kind's
	// (ApprovalKind), such as "no_quote": never a sentence or an amount.
	Rule   string
	Reason string
}

// Validate returns nil when v is an outcome with what goes with it: a rule
// unless it was taken, and a reason when it was not taken.
func (v ApprovalVerdict) Validate() error {
	ok := false
	switch v.Outcome {
	case ApprovalTaken:
		ok = v.Rule == "" && v.Reason == ""
	case ApprovalRuledOut:
		ok = isApprovalName(v.Rule) && v.Reason == ""
	case ApprovalNotTaken:
		ok = isApprovalName(v.Rule) && isApprovalName(v.Reason)
	}
	if !ok {
		return fmt.Errorf("%w: a verdict names the rule that denies, or that can't be checked and why", ErrInvalidApproval)
	}
	return nil
}

// Refuse returns the open approval a ended at now because rule denies what it
// asks for. The owner's signature is not kept: nothing was approved with it.
func (a *Approval) Refuse(now time.Time, rule string) (Approval, error) {
	if err := a.CheckOpen(now); err != nil {
		return Approval{}, err
	}
	if !isApprovalName(rule) {
		return Approval{}, fmt.Errorf("%w: a refusal names the rule", ErrInvalidApproval)
	}
	next := a.end(ApprovalRefused, now)
	next.RefusedBy = rule
	return next, nil
}

// ApprovalSubject names what approvals of one kind are about: a record.
type ApprovalSubject struct {
	Kind ApprovalKind
	ID   string
}

// Compare orders subjects by kind, then ID: the order several are locked in.
func (s ApprovalSubject) Compare(other ApprovalSubject) int {
	return cmp.Or(cmp.Compare(s.Kind, other.Kind), cmp.Compare(s.ID, other.ID))
}
