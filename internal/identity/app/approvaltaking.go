package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrApprovalTaker reports an ApprovalTaker that broke its contract, such as
// saying an approval was taken without having called approve. Nothing it did is
// kept.
var ErrApprovalTaker = errors.New("the approval's taker broke its contract")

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
// (WithApprovalTaker). It runs in the transaction of the approval, which ctx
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
// An error rolls back everything, and the request stays open too. In no case
// but the first is the signature kept or ever accepted again, and the audit log
// says that it was spent.
//
// A kind that authorizes orders must have a taker: without one the approval
// waits to be used, and no rule is checked at the moment the owner gives it.
type ApprovalTaker interface {
	TakeApproval(ctx context.Context, request *identity.ApprovalRequest, approve Approve) (identity.ApprovalVerdict, error)
}

// WithApprovalTaker has taker act on the owner's approvals of kind in the
// transaction that approves them. An approval of a kind without one waits,
// approved, for the context that asked to use it (Approvals.Use).
func WithApprovalTaker(kind identity.ApprovalKind, taker ApprovalTaker) AuthOption {
	return func(a *Auth) {
		if a.takers == nil {
			a.takers = map[identity.ApprovalKind]ApprovalTaker{}
		}
		a.takers[kind] = taker
	}
}

// takingKey is the context key of the approval being taken, a *taking.
type takingKey struct{}

// taking is one call of a taker: over when it returned.
type taking struct{ over bool }

// takeApproval has taker act on signed, a verified approval of stored in the
// session s, inside the transaction ctx carries, and returns the approval as it
// is then.
func (a *Auth) takeApproval(ctx context.Context, taker ApprovalTaker, s *identity.Session, stored *identity.Approval, signed *signedApproval) (identity.Approval, error) {
	id := stored.Request.ID
	verdict, err := a.askTaker(ctx, taker, s, stored, signed)
	switch {
	case errors.Is(err, errVerdictNotTaken):
		signed.notTaken = &verdict
		if recordErr := a.record(ctx, ownerActor(s), identity.ActionApprovalNotTaken, identity.OutcomeRefused,
			approvalRef(id), identity.Ref{Kind: identity.RefPasskey, ID: signed.used.ID()}); recordErr != nil {
			return identity.Approval{}, recordErr
		}
		return a.approval(ctx, id)
	case err != nil:
		return identity.Approval{}, err
	case verdict.Outcome == identity.ApprovalRuledOut:
		return a.refuseByRule(ctx, stored, verdict.Rule)
	}
	return a.takenApproval(ctx, id)
}

// askTaker returns taker's verdict, with what it wrote kept or, on an error,
// which errVerdictNotTaken is, rolled back.
func (a *Auth) askTaker(ctx context.Context, taker ApprovalTaker, s *identity.Session, stored *identity.Approval, signed *signedApproval) (identity.ApprovalVerdict, error) {
	id := stored.Request.ID
	var verdict identity.ApprovalVerdict
	err := within(ctx, a.store, func(ctx context.Context) error {
		called, this := false, &taking{}
		var err error
		verdict, err = taker.TakeApproval(context.WithValue(ctx, takingKey{}, this), &stored.Request, func(ctx context.Context, item *identity.ApprovalItem) error {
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
	used, err := signed.approval.Use(a.now().UTC(), item)
	if err != nil {
		return fmt.Errorf("approval %s: %w", stored.Request.ID, err)
	}
	if err := a.decide(ctx, s, stored.State, &signed.approval, identity.Ref{Kind: identity.RefPasskey, ID: signed.used.ID()}); err != nil {
		return err
	}
	return a.endApproval(ctx, identity.ApprovalApproved, &used)
}

// refuseByRule ends the open request stored, which rule denies.
func (a *Auth) refuseByRule(ctx context.Context, stored *identity.Approval, rule string) (identity.Approval, error) {
	refused, err := stored.Refuse(a.now().UTC(), rule)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	if err := a.endApproval(ctx, stored.State, &refused); err != nil {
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
