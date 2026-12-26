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
	// ErrEndSettled reports an end that is no longer owed.
	ErrEndSettled = errors.New("the end of the approval is not owed")
)

// ApprovalStore keeps approval requests with what became of them (D-244).
// *identity/postgres.Store implements it for the owner's side, and
// *identity/postgres.Approvals for the contexts that ask, in their own
// transactions.
type ApprovalStore interface {
	Atomic
	ApprovalLists
	ApprovalEnds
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
	// CountApprovalRequests returns how many approvals of kind were requested for
	// subject since since, whatever became of them.
	CountApprovalRequests(ctx context.Context, kind identity.ApprovalKind, subject string, since time.Time) (int, error)
	// ApprovalStands reports whether the passkey that signed the approval id
	// still works, and no EndApprovalRound came since it was given. It has
	// nothing wait. A transaction that gives or uses an approval that no longer
	// stands as it commits, or gives one in a session revoked by then, fails with
	// an error wrapping identity.ErrNotApproved and ErrUnknownPasskey or
	// ErrUnknownSession.
	ApprovalStands(ctx context.Context, id identity.ApprovalID) (bool, error)
	// VoidApprovals returns every approval approved and not used that no longer
	// stands, and every request still open that waited as EndApprovalRound came,
	// expired or not, by kind and subject. Inside a transaction every
	// other step of them waits until it ends. It passes over one that another
	// transaction holds.
	VoidApprovals(ctx context.Context) ([]identity.Approval, error)
	// UsedApprovals returns every used approval that the passkey credentialID signed and
	// whose end isn't owed, by kind and subject. It has nothing wait.
	UsedApprovals(ctx context.Context, credentialID []byte) ([]identity.ApprovalSummary, error)
	// UsedInEndedRound returns every used approval given since the EndApprovalRound before
	// the last one and until that, and whose end isn't owed, by kind and subject. It has
	// nothing wait.
	UsedInEndedRound(ctx context.Context) ([]identity.ApprovalSummary, error)
	// TakenBack reports whether an EndApprovalRound came since the approval id was given,
	// while the passkey that signed it still works. It has nothing wait.
	TakenBack(ctx context.Context, id identity.ApprovalID) (bool, error)
	// HoldSigner has a removal of the passkey that signed the used approval id, and an
	// EndApprovalRound, wait until the transaction ctx carries ends. It fails with an error
	// wrapping ErrUnknownPasskey when that passkey is removed or disabled already, or when
	// no used approval has that ID, and with ErrTakenBack when an EndApprovalRound came
	// since the approval was given.
	HoldSigner(ctx context.Context, id identity.ApprovalID) error
	// DueApprovals returns up to limit pending approvals whose expiry has come
	// by at, in the order of their cursors, from the one that follows after.
	DueApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.Approval, error)
}

// ApprovalEnds keeps which approvals ended while the context that asked has not
// yet let go of what it holds for them (identity.OwedEnd). A used approval is among them
// from the removal of the passkey that signed it, or the end of the round it was given in,
// until that context took back what nothing acted on (ApprovalRules.Voider).
type ApprovalEnds interface {
	// OweEnd notes that the end of the approval id, which came at at, is owed,
	// to be tried from then on. The caller does it in the transaction that ends
	// the approval.
	OweEnd(ctx context.Context, id identity.ApprovalID, at time.Time) error
	// OwedEnds returns up to limit owed ends whose next try has come by at, those
	// tried least first, then those that wait longest.
	OwedEnds(ctx context.Context, at time.Time, limit int) ([]identity.OwedEnd, error)
	// OwedEndsOf returns the approvals of kind for subject whose end is owed, the
	// one that ended first first, whenever their next try is.
	OwedEndsOf(ctx context.Context, kind identity.ApprovalKind, subject string) ([]identity.ApprovalID, error)
	// EndingSubjects returns the subjects of the approvals of kind that ended after since and
	// whose end is owed, and of those whose expiry has come after since and by at with
	// nothing noted of it yet.
	EndingSubjects(ctx context.Context, kind identity.ApprovalKind, since, at time.Time) ([]string, error)
	// ClaimEnd counts one more try of owed and sets the next to next, and reports
	// whether it did: not when it was tried since owed was read, or is settled.
	ClaimEnd(ctx context.Context, owed *identity.OwedEnd, next time.Time) (bool, error)
	// LimitTransaction has the database end the transaction ctx carries, and give
	// back what it locked, once it sat idle or ran one statement for limit, or,
	// where the database can, once limit is over whatever it does.
	LimitTransaction(ctx context.Context, limit time.Duration) error
	// SettleEnd notes that the end of the approval id is no longer owed, or fails
	// with an error wrapping ErrEndSettled when it wasn't. Inside a transaction it
	// waits for another that settles it, so only one of two succeeds.
	SettleEnd(ctx context.Context, id identity.ApprovalID) error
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
