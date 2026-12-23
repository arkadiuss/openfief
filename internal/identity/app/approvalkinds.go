package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// DefaultMaxPending is how many requests of one kind may be pending at once,
// unless its rules say otherwise: far more than an owner can read, and few
// enough that whatever asks without end doesn't bury the others.
const DefaultMaxPending = 100

// ErrTooManyApprovals reports a request of a kind that has as many pending as it
// may (ApprovalRules.MaxPending).
var ErrTooManyApprovals = errors.New("too many approval requests of this kind are pending")

// ApprovalKinds are the kinds of approval the core serves (D-244), each with
// the rules of the context that asks for it. The owner's side
// (WithApprovalKinds) and the consumers' (NewApprovals) are given the same
// ones, so no end of a request misses the context that asked.
type ApprovalKinds map[identity.ApprovalKind]ApprovalRules

// ApprovalRules is what the context that asks for one kind says of it.
type ApprovalRules struct {
	// Lifetime is how long a request lives at most; zero has the context say
	// when each one expires (identity.ApprovalLifetimes). D-276 sets it: seven
	// days for a new fief, a lease change, a mode change and a looser setting,
	// and for an order the context says, since only it knows the session.
	Lifetime time.Duration
	// MaxPending is how many requests of the kind may be pending at once; zero is
	// DefaultMaxPending.
	MaxPending int
	// Taker acts on the approval in the transaction that gives it. Without one
	// an approval waits, approved, for the context to use it (Approvals.Use). A
	// kind that authorizes orders must have one (ApprovalTaker).
	Taker ApprovalTaker
	// Ender lets go of what the context holds for a request that ends without
	// its change. Nil is for a kind that holds nothing.
	Ender ApprovalEnder
}

// ApprovalEnder is the part of the context that asked for an approval when it
// ends without the change it is for: denied, expired, superseded or withdrawn,
// by the owner, by the core or by the context's own call. An approval that is
// used, or that a rule refuses, ends with the ApprovalTaker's part, or the
// change Approvals.Use runs, and not here.
//
// It runs in the transaction that ends the request, which ctx carries, before
// the end is stored, so that it locks the context's own records first and the
// approval last, as a taker and a kill do. ended is the approval as it will be:
// its State says how it ends. When it fails, the request does not end: it stays
// as it was, and the step that ended it fails or, for an expiry, comes again. A
// request past its expiry can't be approved or used meanwhile.
//
// It does nothing outside the transaction, which may still roll back: another
// step can have ended the request first. And it returns nil when it finds
// nothing left to let go of, as after a kill that released the record before it
// voided its approval.
type ApprovalEnder interface {
	ApprovalEnded(ctx context.Context, ended *identity.Approval) error
}

// WithApprovalKinds has the owner's side serve kinds. An approval of a kind that
// is not among them can't be begun, used or
// ended: nothing would tell who asked.
func WithApprovalKinds(kinds ApprovalKinds) AuthOption {
	return func(a *Auth) { a.kinds = kinds }
}

// lifetimes returns how long a request of each kind lives.
func (k ApprovalKinds) lifetimes() identity.ApprovalLifetimes {
	out := make(identity.ApprovalLifetimes, len(k))
	for kind, rules := range k {
		out[kind] = rules.Lifetime
	}
	return out
}

// maxPending returns how many requests of kind may be pending at once.
func (k ApprovalKinds) maxPending(kind identity.ApprovalKind) int {
	if n := k[kind].MaxPending; n > 0 {
		return n
	}
	return DefaultMaxPending
}

// check returns nil when the core serves kind.
func (k ApprovalKinds) check(kind identity.ApprovalKind) error {
	if _, ok := k[kind]; !ok {
		return fmt.Errorf("%w: %s", identity.ErrUnknownApprovalKind, kind)
	}
	return nil
}

// ended has the context that asked let go of what it holds for next, a request
// about to end, in the transaction ctx carries. It fails for a kind the core
// doesn't serve, rather than end a request whose context isn't told.
func (k ApprovalKinds) ended(ctx context.Context, next *identity.Approval) error {
	kind := next.Request.Item.Kind
	if err := k.check(kind); err != nil {
		return err
	}
	if k[kind].Ender == nil {
		return nil
	}
	if err := k[kind].Ender.ApprovalEnded(ctx, next); err != nil {
		return fmt.Errorf("the context that asked for approval %s, as it ends: %w", next.Request.ID, err)
	}
	return nil
}
