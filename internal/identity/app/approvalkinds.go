package app

import (
	"cmp"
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
	// TakerTimeout is how long Taker may take; zero is DefaultTakerTimeout, and
	// more than half a minute counts as that.
	TakerTimeout time.Duration
	// Ender lets go of what the context holds for a request that ends without
	// its change. Nil is for a kind that holds nothing.
	Ender ApprovalEnder
	// EnderTimeout is how long Ender may take; zero is DefaultEnderTimeout, and
	// more than half a minute counts as that.
	EnderTimeout time.Duration
}

// ApprovalEnder is the part of the context that asked for an approval when it
// ends without the change it is for: denied, expired, superseded or withdrawn,
// by the owner, by the core or by the context's own call. An approval that is
// used, or that a rule refuses, ends with the ApprovalTaker's part, or the
// change Approvals.Use runs, and not here.
//
// No failure of it keeps an approval in force. What the owner ends, a denial, a
// withdrawal, signing out everywhere or a passkey that goes, and an expiry are
// stored first, with the note that this is still owed. Then it runs in a
// transaction of its own, which ctx carries and which commits only with the
// note that it is done: so it counts once. When it fails, panics or doesn't
// return in its time (ApprovalRules.EnderTimeout), what it wrote is rolled back
// and it is tried again, less and less often, for as long as it takes. What the
// context holds stays held meanwhile. So does what a kind the core no longer
// serves holds.
//
// What the context itself ends, by a new request, Approvals.Withdraw or
// Approvals.Void, it lets go of in its own transaction, before the end is
// stored: there it fails with it, and hangs with it when it ignores its limit,
// since only the context can end its own transaction. A new request also waits for what is still
// owed for the same subject.
//
// ended is the approval as it ends: its State says how. It lets go of what is
// held for that approval's ID and no other, after locking the context's own
// records, as a taker and a kill do. It does nothing outside the transaction,
// and heeds ctx. And it returns nil when it finds nothing left to let go of, as
// after a kill that released the record before it voided its approval.
type ApprovalEnder interface {
	ApprovalEnded(ctx context.Context, ended *identity.Approval) error
}

// WithApprovalKinds has the owner's side serve kinds. An approval of a kind that
// is not among them can't be begun or used. It can be ended, which its context
// hears of once the core serves the kind again. callbacks bounds the calls of
// their takers and enders, and is the process's one.
func WithApprovalKinds(kinds ApprovalKinds, callbacks *Callbacks) AuthOption {
	return func(a *Auth) { a.kinds, a.callbacks = kinds, cmp.Or(callbacks, NewCallbacks(0)) }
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

// owes reports whether the end of an approval of kind leaves something for the
// context that asked to do: it does unless the kind is served and holds nothing.
func (k ApprovalKinds) owes(kind identity.ApprovalKind) bool {
	rules, served := k[kind]
	return !served || rules.Ender != nil
}

// takerTimeout returns how long the ApprovalTaker of kind may take.
func (k ApprovalKinds) takerTimeout(kind identity.ApprovalKind) time.Duration {
	return min(cmp.Or(k[kind].TakerTimeout, DefaultTakerTimeout), maxTakerTimeout)
}

// enderTimeout returns how long the ApprovalEnder of kind may take.
func (k ApprovalKinds) enderTimeout(kind identity.ApprovalKind) time.Duration {
	return min(cmp.Or(k[kind].EnderTimeout, DefaultEnderTimeout), maxEnderTimeout)
}

// ended has the context that asked let go of what it holds for next, a request
// that ended or is about to, in the transaction ctx carries. It fails for a kind
// the core doesn't serve.
func (k ApprovalKinds) ended(ctx context.Context, next *identity.Approval) error {
	kind := next.Request.Item.Kind
	if err := k.check(kind); err != nil {
		return err
	}
	rules := k[kind]
	if rules.Ender == nil {
		return nil
	}
	if err := askEnder(ctx, rules.Ender, next, k.enderTimeout(kind)); err != nil {
		return fmt.Errorf("the context that asked for approval %s, as it ends: %w", next.Request.ID, err)
	}
	return nil
}
