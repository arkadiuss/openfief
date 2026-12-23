package app

import (
	"context"
	"errors"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// Errors the ApprovalStore returns, wrapped.
var (
	// ErrUnknownApproval reports an approval ID that is not stored.
	ErrUnknownApproval = errors.New("unknown approval")
	// ErrApprovalMoved reports an approval that is no longer in the state its
	// next step starts from, or that expired: something else came first.
	ErrApprovalMoved = errors.New("the approval changed meanwhile")
)

// ApprovalStore keeps approval requests with what became of them (D-244).
// *identity/postgres.Store implements it for the owner's side, and
// *identity/postgres.Approvals for the contexts that ask, in their own
// transactions.
type ApprovalStore interface {
	Atomic
	ApprovalLists
	// AddApproval stores a new open approval. There is at most one pending
	// approval of a kind for a subject.
	AddApproval(ctx context.Context, a *identity.Approval) error
	// Approval returns the approval id, or an error wrapping
	// ErrUnknownApproval.
	Approval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error)
	// HoldApproval is Approval that, inside a transaction, has every other step
	// of the approval wait until it ends.
	HoldApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error)
	// ApprovalEntered reports whether the audit log holds the entry of the owner
	// approving a, in the session and with the passkey a names. FinishApproval
	// writes it in the transaction that stores the signature, so an approval
	// without it was not given there.
	ApprovalEntered(ctx context.Context, a *identity.Approval) (bool, error)
	// PendingApproval returns the pending approval of kind for subject, or an
	// error wrapping ErrUnknownApproval. Inside a transaction it has every
	// other request of that kind for that subject wait until it ends, and any
	// other step of the approval.
	PendingApproval(ctx context.Context, kind identity.ApprovalKind, subject string) (identity.Approval, error)
	// MoveApproval stores next, the approval's next step, in one conditional
	// write: it fails with an error wrapping ErrApprovalMoved unless the
	// approval is in state was, with the same content, and, for a decision of
	// the owner or a use, not expired at that step's time. So of two steps from
	// one state only one succeeds.
	MoveApproval(ctx context.Context, was identity.ApprovalState, next *identity.Approval) error
}

// ApprovalLists is what an ApprovalStore finds by where approvals are.
type ApprovalLists interface {
	// PendingApprovals returns up to limit approvals the owner can still do
	// something about at at, open, or approved and not used, in the order of
	// their cursors, from the one that follows after.
	PendingApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.ApprovalSummary, error)
	// CountPendingApprovals returns how many approvals of kind PendingApprovals
	// has at at.
	CountPendingApprovals(ctx context.Context, kind identity.ApprovalKind, at time.Time) (int, error)
	// ApprovedApprovals returns every approval approved and not used, and not
	// expired at at, by kind and subject.
	ApprovedApprovals(ctx context.Context, at time.Time) ([]identity.Approval, error)
	// DueApprovals returns up to limit pending approvals whose expiry has come
	// by at, in the order of their cursors, from the one that follows after.
	DueApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.Approval, error)
}

// ApprovalVerifier checks the evidence of an approval again.
// *identity/webauthn.Ceremonies implements it.
type ApprovalVerifier interface {
	VerifyApproval(request *identity.ApprovalRequest, sig *identity.ApprovalSignature) error
}

// EntryQueue enqueues an audit entry in the transaction ctx carries, for a
// worker to write to the log (D-211). cmd/core's outbox implements it. It fails
// outside a transaction, so no step of an approval goes without its entry.
type EntryQueue interface {
	Enqueue(ctx context.Context, e *identity.AuditEntry) error
}
