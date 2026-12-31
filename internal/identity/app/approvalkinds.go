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

// DefaultMaxPerHour is how many requests of one kind one subject may have in an
// hour, unless its rules say otherwise: more often than an owner can read what
// changed. Every request is kept for good, so this also bounds what whatever asks
// without end can store.
const DefaultMaxPerHour = 20

// DefaultUseTimeout is how long a transaction that uses an approval may sit idle or
// in one statement, unless its kind's rules say less (ApprovalRules.UseTimeout).
const DefaultUseTimeout = 30 * time.Second

var (
	// ErrTooManyApprovals reports a request of a kind that has as many pending as
	// it may (ApprovalRules.MaxPending), or for a subject that had as many in the
	// last hour as it may (ApprovalRules.MaxPerHour).
	ErrTooManyApprovals = errors.New("too many approval requests")
	// ErrAskedTooOften is the ErrTooManyApprovals of a subject that had as many in the
	// last hour as it may: only time helps.
	ErrAskedTooOften = fmt.Errorf("%w for one subject within an hour", ErrTooManyApprovals)
	// ErrKindWithoutTaker reports a kind whose rules are to be checked again as
	// the owner approves, without the part that does it.
	ErrKindWithoutTaker = errors.New("a kind of approval that is checked again as the owner approves has no taker")
)

// ApprovalKinds are the kinds of approval the core serves (D-244), each with
// the rules of the context that asks for it.
//
// Whoever adds a kind says what becomes of its approval when the passkey that signed it is
// removed, or the owner takes every approval back, before anything acted on it (D-276). A kind whose approval is used first and acted
// on later, as a new fief is approved and then activated, or as an order would be that is
// approved and not sent yet, needs a Voider of its own, and has to ask Approvals.HoldSigner
// in the transaction that acts on it. Nothing can check that for it.
//
// The owner's side (WithApprovalKinds) and the consumers' (NewApprovals) are given the same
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
	// MaxPerHour is how many requests one subject may have in an hour, not
	// counting one that asks again for what already waits; zero is
	// DefaultMaxPerHour.
	MaxPerHour int
	// MaxContent is how many bytes of content a request may hold; zero is
	// identity.MaxApprovalContent, which is also the most. A kind sets it near what its
	// largest honest request takes.
	MaxContent int
	// Text is which characters the content may hold; zero is
	// identity.ApprovalTextASCII. Only a kind that carries free text of a person's or an
	// agent's sets another, and its page isolates and marks that text
	// (approval.proto).
	Text identity.ApprovalText
	// RecheckAtApproval is set by a kind whose rules must be checked again as the
	// owner approves, which every kind that authorizes orders is (D-277). The core
	// doesn't start with one that has no Taker.
	RecheckAtApproval bool
	// Taker acts on the approval in the transaction that gives it. Without one
	// an approval waits, approved, for the context to use it (Approvals.Use).
	Taker ApprovalTaker
	// TakerTimeout is how long Taker may take; zero is DefaultTakerTimeout, which
	// is also the most.
	TakerTimeout time.Duration
	// Ender lets go of what the context holds for a request that ends without
	// its change. Nil is for a kind that holds nothing.
	Ender ApprovalEnder
	// Voider takes back what a used approval of the kind did, as far as nothing acted on
	// it yet, when the passkey that signed it is removed or the owner takes every approval
	// back (D-276), which Approvals.TakenBack tells apart. Nil is for a kind whose
	// approval is acted on as it is used, so that it stands. It is called as an Ender is,
	// with the approval used: after that, which waits for nobody, in a transaction
	// of its own, and again until it returns nil.
	Voider ApprovalEnder
	// Unacted returns the used approvals of the kind that may not have been acted on yet, for
	// a kind that uses many: the removal of a passkey then has the Voider called for those
	// alone. It only reads, in the transaction of the removal, and waits for no lock, since
	// the removal waits for it. When it fails, and without one, the Voider is called for every
	// used approval of the kind that the passkey signed.
	Unacted func(ctx context.Context) ([]identity.ApprovalID, error)
	// EnderTimeout is how long Ender and Voider may take; zero is DefaultEnderTimeout, and
	// more than half a minute counts as that.
	EnderTimeout time.Duration
	// UseTimeout is how long the context's transaction may sit idle, or in one
	// statement, from Approvals.Use on, and from PostgreSQL 17 on how long it may go
	// on at all; zero is DefaultUseTimeout, which is also the most. After that the
	// database ends it.
	UseTimeout time.Duration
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
	return func(a *Auth) { a.kinds, a.callbacks = kinds, cmp.Or(callbacks, NewCallbacks(0, len(kinds), nil)) }
}

// WithContextStore has the transactions in which the contexts' takers and enders
// run open on store, for a process that gives the owner's side connections of its
// own. Whatever a context does in one, it holds none of those then. Without it
// they open on the owner's.
func WithContextStore(store ApprovalStore) AuthOption {
	return func(a *Auth) { a.contexts = store }
}

// Validate returns nil when every kind has what its rules need.
func (k ApprovalKinds) Validate() error {
	for kind := range k {
		if rules := k[kind]; rules.RecheckAtApproval && rules.Taker == nil {
			return fmt.Errorf("%w: %s", ErrKindWithoutTaker, kind)
		}
	}
	return nil
}

// lifetimes returns how long a request of each kind lives.
func (k ApprovalKinds) lifetimes() identity.ApprovalLifetimes {
	out := make(identity.ApprovalLifetimes, len(k))
	for kind := range k {
		out[kind] = k[kind].Lifetime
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

// checkContent returns nil when item's content is one its kind may have.
func (k ApprovalKinds) checkContent(item *identity.ApprovalItem) error {
	rules := k[item.Kind]
	if limit := cmp.Or(rules.MaxContent, identity.MaxApprovalContent); len(item.Content.Bytes) > limit {
		return fmt.Errorf("%w: a request of kind %s holds at most %d bytes", identity.ErrInvalidApproval, item.Kind, limit)
	}
	if err := item.Content.CheckText(rules.Text); err != nil {
		return fmt.Errorf("a request of kind %s: %w", item.Kind, err)
	}
	return nil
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

// voids reports whether the removal of the passkey that signed a used approval of kind
// leaves something for the context that asked to do: as owes, for what is used.
func (k ApprovalKinds) voids(kind identity.ApprovalKind) bool {
	rules, served := k[kind]
	return !served || rules.Voider != nil
}

// takerTimeout returns how long the ApprovalTaker of kind may take.
func (k ApprovalKinds) takerTimeout(kind identity.ApprovalKind) time.Duration {
	return min(cmp.Or(k[kind].TakerTimeout, DefaultTakerTimeout), DefaultTakerTimeout)
}

// enderTimeout returns how long the ApprovalEnder of kind may take.
func (k ApprovalKinds) enderTimeout(kind identity.ApprovalKind) time.Duration {
	return min(cmp.Or(k[kind].EnderTimeout, DefaultEnderTimeout), maxEnderTimeout)
}

// useTimeout returns how long the database lets a transaction that uses an
// approval of kind sit.
func (k ApprovalKinds) useTimeout(kind identity.ApprovalKind) time.Duration {
	return min(cmp.Or(k[kind].UseTimeout, DefaultUseTimeout), DefaultUseTimeout)
}

// ended has the context that asked let go of what it holds for next, a request
// that ended or is about to, in the transaction ctx carries; for a used one, take back
// what it did (ApprovalRules.Voider). It fails for a kind the core doesn't serve.
func (k ApprovalKinds) ended(ctx context.Context, next *identity.Approval) error {
	kind := next.Request.Item.Kind
	if err := k.check(kind); err != nil {
		return err
	}
	ender := k[kind].Ender
	if next.State == identity.ApprovalUsed {
		ender = k[kind].Voider
	}
	if ender == nil {
		return nil
	}
	if err := askEnder(ctx, ender, next, k.enderTimeout(kind)); err != nil {
		return fmt.Errorf("the context that asked for approval %s, as it ends: %w", next.Request.ID, err)
	}
	return nil
}
