package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
)

const (
	// DefaultTakerTimeout is how long an ApprovalTaker may take, unless its
	// kind's rules say less: the owner waits for it.
	DefaultTakerTimeout = 10 * time.Second
	// LongestTaking is the most that a taker's call keeps the owner who approves
	// waiting: checking that the signer is still there, room for the call, the call
	// with its grace, and the entry in the audit log each run into their limit. The
	// built-in UI's calls to the core give up after half a minute, so it stays well
	// below that, or the owner would often not hear what became of the approval.
	LongestTaking = 3*ownerPatience + DefaultTakerTimeout + tryGrace
)

// Errors of an ApprovalTaker, whose approval is then not taken: nothing it did
// is kept, and the request stays open.
var (
	// ErrApprovalTaker reports one that broke its contract, such as saying an
	// approval was taken without having called approve.
	ErrApprovalTaker = errors.New("the approval's taker broke its contract")
	// ErrTakerPanicked reports one that panicked.
	ErrTakerPanicked = errors.New("the approval's taker panicked")
	// ErrTakerTimeout reports one that did not return in its time.
	ErrTakerTimeout error = &kernel.RefusalError{
		Text:   "the approval was not taken in time",
		Public: "The approval wasn't used in time, so nothing was changed. Try again in a moment.",
	}
)

// errVerdictNotTaken rolls back what a taker did before it said "not taken".
var errVerdictNotTaken = errors.New("the approval was not taken")

// Approve marks the approval as given and used for item, what a taker is about
// to apply, encoded anew. It fails, and the taker must then fail too, when item
// is not what the owner signed or something else ended the request first. ctx is
// the taker's own or made from it: another one is not in the approval's
// transaction, and what it wrote could stay when the rest rolls back, so it is
// refused, as is a call after the taker returned.
type Approve func(ctx context.Context, item *identity.ApprovalItem) error

// ApprovalTaker is the part of the context that asked for an approval in the
// moment the owner gives it, for the kinds that act on it at once
// (ApprovalRules). It runs in the transaction of the approval, which ctx
// carries, after the signature was verified.
//
// It locks its own records first, as a kill does (Approvals.Void), so the two
// can't wait for each other in a circle; checks its rules once more; and says:
//   - identity.ApprovalTaken, after calling approve and making its change;
//   - identity.ApprovalRuledOut, with the rule that denies, after releasing what
//     it held. What it wrote is kept, and the request ends as refused;
//   - identity.ApprovalNotTaken, with the rule that can't be checked and why.
//     What it wrote is rolled back, and the request stays open.
//
// An error rolls back everything, and the request stays open too. So do a panic
// and not returning in its time (ApprovalRules.TakerTimeout), whatever it does
// or says afterwards. So does its transaction, whatever it says, when the passkey that
// signed is gone, or the session, as it commits: neither waits for the taker. It heeds ctx. In no case
// but the first is the signature kept or ever accepted again, and the audit log
// says that it was spent.
//
// A kind that authorizes orders must have a taker, and says so
// (ApprovalRules.RecheckAtApproval): without one the approval waits to be used,
// and no rule is checked at the moment the owner gives it.
type ApprovalTaker interface {
	TakeApproval(ctx context.Context, request *identity.ApprovalRequest, approve Approve) (identity.ApprovalVerdict, error)
}

// takingKey is the context key of the approval being taken, a *taking.
type takingKey struct{}

// taking is one call of a taker: over when it returned.
type taking struct{ over bool }

// takeApart stores what storeSigned does with the kind's taker, in a transaction
// that a goroutine owns from its start to its end, and returns what it came to.
// It waits for the taker no longer than it may take. After that the approval is
// not taken: the database ends the transaction, which gives back what the taker
// locked, and what the taker still says is rolled back.
func (a *Auth) takeApart(ctx context.Context, s *identity.Session, stored *identity.Approval, from *signedApproval) (*signedApproval, error) {
	kind, signed := stored.Request.Item.Kind, *from // the goroutine's own
	t, ok := a.callbacks.start(ctx, stored.Request.ID, kind, min(a.kinds.takerTimeout(kind), ownerPatience))
	if !ok {
		return nil, fmt.Errorf("%w: earlier calls haven't returned", ErrTakerTimeout)
	}
	asked := make(chan struct{})
	go func() {
		err := ErrTakerPanicked
		defer func() {
			if recover() != nil { // what it says may quote a record (GR-12)
				err = ErrTakerPanicked
			}
			a.callbacks.returned(t)
			t.done <- err
		}()
		err = storeSigned(ctx, a.contexts, &signed, func(ctx context.Context) (identity.Approval, error) {
			if err := a.store.LimitTransaction(ctx, a.kinds.takerTimeout(kind)+tryGrace); err != nil {
				return identity.Approval{}, fmt.Errorf("limiting the transaction: %w", err)
			}
			close(asked)
			return a.takeApproval(ctx, t, s, stored, &signed)
		})
	}()
	select { // until then it waits for a connection
	case err := <-t.done:
		return &signed, err
	case <-asked:
	}
	if ok, err := a.callbacks.await(ctx, t, a.kinds.takerTimeout(kind)); ok {
		return &signed, err
	}
	return nil, ErrTakerTimeout // signed is still the goroutine's
}

// take has the taker of request's kind act in its time, and fails when it panics
// or returns later than that, whatever it says then.
func (k ApprovalKinds) take(ctx context.Context, request *identity.ApprovalRequest, approve Approve) (identity.ApprovalVerdict, error) {
	kind := request.Item.Kind
	ctx, cancel := context.WithTimeout(ctx, k.takerTimeout(kind))
	defer cancel()
	verdict, err := identity.ApprovalVerdict{}, ErrTakerPanicked
	func() {
		defer func() {
			if recover() != nil { // what it says may quote a record (GR-12)
				err = ErrTakerPanicked
			}
		}()
		verdict, err = k[kind].Taker.TakeApproval(ctx, request, approve)
	}()
	switch {
	case ctx.Err() != nil:
		return identity.ApprovalVerdict{}, errors.Join(ErrTakerTimeout, err)
	case err != nil:
		return identity.ApprovalVerdict{}, fmt.Errorf("the taker: %w", err)
	}
	return verdict, nil
}

// takeApproval has the taker of stored's kind act, as t, on signed, a verified approval of stored in the
// session s, inside the transaction ctx carries, and returns the approval as it
// is then.
func (a *Auth) takeApproval(ctx context.Context, t *try, s *identity.Session, stored *identity.Approval, signed *signedApproval) (identity.Approval, error) {
	id := stored.Request.ID
	verdict, err := a.askTaker(ctx, t, s, stored, signed)
	switch {
	case errors.Is(err, errVerdictNotTaken):
		signed.notTaken = &verdict
		if recordErr := a.recordNotTaken(ctx, s, id, signed); recordErr != nil {
			return identity.Approval{}, recordErr
		}
		return a.approval(ctx, id)
	case err != nil:
		return identity.Approval{}, err
	case verdict.Outcome == identity.ApprovalRuledOut:
		return a.refuseByRule(ctx, s, stored, signed, verdict.Rule)
	}
	return a.takenApproval(ctx, id)
}

// askTaker returns the verdict of the taker of stored's kind, called as t, with what it wrote kept or, on an error,
// which errVerdictNotTaken is, rolled back.
func (a *Auth) askTaker(ctx context.Context, t *try, s *identity.Session, stored *identity.Approval, signed *signedApproval) (identity.ApprovalVerdict, error) {
	id := stored.Request.ID
	var verdict identity.ApprovalVerdict
	err := within(ctx, a.store, func(ctx context.Context) error {
		called, this := false, &taking{}
		var err error
		verdict, err = a.kinds.take(context.WithValue(ctx, takingKey{}, this), &stored.Request, func(ctx context.Context, item *identity.ApprovalItem) error {
			if in, ok := ctx.Value(takingKey{}).(*taking); !ok || in != this || this.over {
				return fmt.Errorf("%w: approve was called outside the approval's transaction", ErrApprovalTaker)
			}
			called = true
			return a.approveAndUse(ctx, s, stored, signed, item)
		})
		this.over = true
		if err != nil {
			return fmt.Errorf("taking approval %s: %w", id, err)
		}
		if !a.callbacks.settle(t) {
			return fmt.Errorf("taking approval %s: %w", id, ErrTakerTimeout)
		}
		return checkVerdict(id, verdict, called)
	})
	return verdict, err
}

// checkVerdict returns nil when verdict, the answer about the approval id, is
// one that keeps what the taker wrote and says what it did: called tells
// whether it called approve.
func checkVerdict(id identity.ApprovalID, verdict identity.ApprovalVerdict, called bool) error {
	if err := verdict.Validate(); err != nil {
		return fmt.Errorf("%w: approval %s: %w", ErrApprovalTaker, id, err)
	}
	if verdict.Outcome == identity.ApprovalNotTaken {
		return errVerdictNotTaken
	}
	if called != (verdict.Outcome == identity.ApprovalTaken) {
		return fmt.Errorf("%w: approval %s: it is taken when, and only when, approve was called", ErrApprovalTaker, id)
	}
	return nil
}

// approveAndUse stores signed's approval of stored and its use for item.
func (a *Auth) approveAndUse(ctx context.Context, s *identity.Session, stored *identity.Approval, signed *signedApproval, item *identity.ApprovalItem) error {
	// The wait for whoever holds the request comes before the clock is read: it
	// may expire meanwhile.
	if _, err := a.store.HoldApproval(ctx, stored.Request.ID); err != nil {
		return fmt.Errorf("holding approval %s: %w", stored.Request.ID, err)
	}
	used, err := signed.approval.Use(a.now().UTC(), item)
	if err != nil {
		return fmt.Errorf("approval %s: %w", stored.Request.ID, err)
	}
	if err := a.decide(ctx, ownerActor(s), stored.State, &signed.approval, identity.Ref{Kind: identity.RefPasskey, ID: signed.by.used.ID()}); err != nil {
		return err
	}
	return a.endApproval(ctx, identity.ApprovalApproved, &used)
}

// refuseByRule ends the open request stored, which rule denies, and enters that
// the owner's signature was spent on it. Like an approval, it fails when the passkey
// that signed is gone or the session s ended, which it has wait only until the
// transaction commits, right after.
func (a *Auth) refuseByRule(ctx context.Context, s *identity.Session, stored *identity.Approval, signed *signedApproval, rule string) (identity.Approval, error) {
	refused, err := stored.Refuse(a.now().UTC(), rule)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	if err := a.recordNotTaken(ctx, s, stored.Request.ID, signed); err != nil {
		return identity.Approval{}, err
	}
	if err := a.endApproval(ctx, stored.State, &refused); err != nil {
		return identity.Approval{}, err
	}
	if err := a.store.HoldPasskey(ctx, signed.by.used.CredentialID); err != nil {
		return identity.Approval{}, fmt.Errorf("holding the passkey that signed: %w", err)
	}
	if err := a.holdSession(ctx, s); err != nil {
		return identity.Approval{}, err
	}
	return refused, nil
}

// endApproval stores next, the end of an approval in the state was, with its
// audit entry, as the core's.
func (a *Auth) endApproval(ctx context.Context, was identity.ApprovalState, next *identity.Approval) error {
	if err := a.store.MoveApproval(ctx, was, next); err != nil {
		return fmt.Errorf("ending an approval: %w", err)
	}
	action, err := identity.ApprovalAction(next.State)
	if err != nil {
		return fmt.Errorf("ending an approval: %w", err)
	}
	return a.record(ctx, systemActor(), action, identity.OutcomeOK, approvalRef(next.Request.ID))
}

// takenApproval returns the approval id, which its taker said it used. It is
// read back, so a taker that rolled back its own part, and approve with it,
// can't pass for one that acted.
func (a *Auth) takenApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	taken, err := a.approval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	if taken.State != identity.ApprovalUsed {
		return identity.Approval{}, fmt.Errorf("%w: approval %s was not used", ErrApprovalTaker, id)
	}
	return taken, nil
}
