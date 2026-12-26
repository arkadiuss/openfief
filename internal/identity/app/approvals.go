package app

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// Approvals is the side of approvals (D-244) for the contexts of the core that
// need one: each asks for the owner's approval of a content of its own, and
// makes the change with it. The owner's side is Auth's (ListApprovals,
// BeginApproval, FinishApproval, DenyApproval, WithdrawApproval). No plugin, agent or token
// reaches either.
type Approvals struct {
	store    ApprovalStore
	verifier ApprovalVerifier
	audit    EntryQueue
	kinds    ApprovalKinds
	calls    *Callbacks
	now      func() time.Time
	random   io.Reader
}

// NewApprovals returns the use cases over store, for the kinds the core serves,
// with the process's one bound of their calls (Callbacks), reading the time from now and IDs from random; a nil random is
// crypto/rand.Reader. Each step's audit entry is enqueued in audit in the
// step's transaction.
func NewApprovals(store ApprovalStore, verifier ApprovalVerifier, audit EntryQueue, kinds ApprovalKinds, callbacks *Callbacks, now func() time.Time, random io.Reader) *Approvals {
	if random == nil {
		random = rand.Reader
	}
	return &Approvals{store: store, verifier: verifier, audit: audit, kinds: maps.Clone(kinds), calls: cmp.Or(callbacks, NewCallbacks(0, len(kinds), nil)), now: now, random: random}
}

// Request asks the owner to approve item, until its kind's lifetime ends or
// until, when that is given and earlier. A pending approval of the same kind for
// the same subject, open or approved and not used, is superseded: only the
// latest request can be approved and used. Inside the caller's transaction it
// is part of it, and the caller locked its own records first. What the context
// still holds for an earlier request for the subject is let go of first, and
// when that fails, so does this (ApprovalEnder).
//
// Asking again for exactly what is open stores nothing and returns that request,
// with its ID, unless it would live longer than this one: so its ExpiresAt may be
// earlier than asked for. Asking again for what was approved and not used is a new
// request like any other: the owner's yes is for the one they saw.
//
// A content that its kind may not have is refused with identity.ErrInvalidApproval
// (ApprovalRules.Text, MaxContent). When the kind has as many pending as it may
// (ApprovalRules.MaxPending), or the subject had as many requests in the last hour
// as it may (ApprovalRules.MaxPerHour), it fails with an error wrapping
// ErrTooManyApprovals, and a request that would have been superseded stays.
// Requests made at the same moment don't see each other, so there may be a few more
// than that.
func (a *Approvals) Request(ctx context.Context, item *identity.ApprovalItem, until time.Time) (identity.ApprovalRequest, error) {
	return a.requestBy(ctx, systemActor(), item, until)
}

// RequestFor is Request for something the owner asked for themself, in session: the audit
// entry of the request names it, by its ID as every entry does and never by its token.
// The caller authenticated the session as the owner's, since nothing here can tell.
func (a *Approvals) RequestFor(ctx context.Context, session identity.SessionID, item *identity.ApprovalItem, until time.Time) (identity.ApprovalRequest, error) {
	return a.requestBy(ctx, ownerOf(session), item, until)
}

// Use makes change, which item describes, with the owner's approval id, and
// uses the approval up, all in one transaction: the caller's when ctx carries
// one. item is what the caller is about to apply, encoded anew, never what the
// request holds: it must be exactly what the owner signed.
//
// It verifies the stored signature again, finds the entry of the owner's
// approval in the audit log, so a row that some other way than FinishApproval
// put there makes no change, marks the approval used in one conditional write,
// and runs change. So of two callers with one approval only
// one makes its change, and when change fails, or the transaction rolls back,
// the approval is still there to use. Without the owner's approval in force it
// fails with an error wrapping identity.ErrNotApproved,
// identity.ErrApprovalExpired or identity.ErrApprovalMismatch, and change is
// not run.
//
// So it does once the passkey that signed is gone, or the owner signed out
// everywhere and took the approvals back. Neither waits for change: when it
// comes while change runs, the transaction fails as it commits, with
// identity.ErrNotApproved when it is Use's own, and otherwise with the violation of
// approvals_in_force that the caller's own commit returns. So nothing outside the
// transaction may be done before it committed.
//
// From Use on, the database ends the transaction, the caller's own too, once it
// sat for ApprovalRules.UseTimeout, so a context that hangs keeps nothing locked for
// long.
//
// No context may run SET CONSTRAINTS ALL in a transaction that uses an approval, nor
// name approvals_in_force. It would have that check run right there instead of at
// the commit. The approval is no less safe for it, but the check locks the passkey
// and the round, so from then on a removal of the passkey and signing out
// everywhere wait for the context, for as long as that limit.
//
// Nor may a context set transaction_timeout, or any setting of openfief.*, in such a
// transaction: the core counts from them when the database is to end it.
//
// A database restored from a backup brings back approvals as they were then:
// one that was used, withdrawn or voided since is approved and unused again.
// Nothing here can tell, so whoever restores withdraws every unused approval
// before the core acts on any.
func (a *Approvals) Use(ctx context.Context, id identity.ApprovalID, item *identity.ApprovalItem, change func(ctx context.Context) error) error {
	err := within(ctx, a.store, func(ctx context.Context) error {
		stored, err := a.holdForUse(ctx, id, item.Kind)
		if err != nil {
			return err
		}
		now := a.now().UTC() // after the wait for whoever held it: it may have expired meanwhile
		used, err := stored.Use(now, item)
		if err != nil {
			return fmt.Errorf("approval %s: %w", id, err)
		}
		if err := a.checkEvidence(ctx, &stored); err != nil {
			return err
		}
		if err := a.checkStands(ctx, id); err != nil {
			return err
		}
		if err := a.move(ctx, stored.State, &used, now); err != nil {
			if errors.Is(err, ErrApprovalMoved) {
				return fmt.Errorf("%w: %w", identity.ErrNotApproved, err)
			}
			return err
		}
		return change(ctx)
	})
	if err != nil {
		return fmt.Errorf("using an approval: %w", err)
	}
	return nil
}

// Withdraw ends the pending approval id, because what it asks for no longer
// stands, such as the intent of a fief a kill suspended. An approval being
// finished at that moment is waited for and withdrawn too. So when it fails with
// an error wrapping identity.ErrApprovalDecided, there was nothing left to end,
// and nothing that may still be used. As for Void, the caller locked its own
// records first.
func (a *Approvals) Withdraw(ctx context.Context, id identity.ApprovalID) error {
	err := within(ctx, a.store, func(ctx context.Context) error {
		stored, err := a.store.HoldApproval(ctx, id)
		if err != nil {
			return fmt.Errorf("reading approval %s: %w", id, err)
		}
		return a.drop(ctx, &stored, identity.ApprovalWithdrawn, a.now().UTC())
	})
	if err != nil {
		return fmt.Errorf("withdrawing an approval: %w", err)
	}
	return nil
}

// Void ends every pending approval of subjects, open, or approved and not used,
// because what they are about no longer stands, such as the waiting intents and
// changes of a fief a kill suspends (D-245). It returns those it ended, and a
// subject without one is passed over. The caller runs it in its own transaction,
// after it locked its own records and wrote what stops new requests: an
// approval that is being finished at that moment is then either finished first,
// and voided here unless it was used, or finds its request ended.
//
// That needs the transaction to be READ COMMITTED, PostgreSQL's default: a
// statement that waited for the other transaction then sees what it left. At a
// stricter level this fails with a serialization error instead, and the caller
// would have to start its kill over.
func (a *Approvals) Void(ctx context.Context, subjects ...identity.ApprovalSubject) ([]identity.ApprovalID, error) {
	// One order for every caller, so two that void at once don't wait for each
	// other in a circle.
	ordered := slices.Clone(subjects)
	slices.SortFunc(ordered, identity.ApprovalSubject.Compare)
	var voided []identity.ApprovalID
	err := within(ctx, a.store, func(ctx context.Context) error {
		for _, s := range slices.Compact(ordered) {
			pending, err := a.store.PendingApproval(ctx, s.Kind, s.ID)
			if errors.Is(err, ErrUnknownApproval) {
				continue
			}
			if err != nil {
				return fmt.Errorf("looking for a pending request: %w", err)
			}
			if err := a.drop(ctx, &pending, identity.ApprovalWithdrawn, a.now().UTC()); err != nil {
				return err
			}
			voided = append(voided, pending.Request.ID)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("voiding approvals: %w", err)
	}
	return voided, nil
}

// PendingSubjects returns what the owner can still do something about a request of kind for:
// one that is open, or approved and not used.
func (a *Approvals) PendingSubjects(ctx context.Context, kind identity.ApprovalKind) (map[string]bool, error) {
	var (
		now   = a.now().UTC()
		after identity.ApprovalCursor
		out   = map[string]bool{}
	)
	for {
		page, err := a.store.PendingApprovals(ctx, now, after, pendingPage)
		if err != nil {
			return nil, fmt.Errorf("listing the pending approvals: %w", err)
		}
		for i := range page {
			if page[i].Kind == kind {
				out[page[i].Subject] = true
			}
		}
		if len(page) < pendingPage {
			return out, nil
		}
		after = page[len(page)-1].Cursor()
	}
}

// EndingSubjects returns what a request of kind ended about after since whose context hasn't
// let go of what it holds for it: one that ran out, whether that was noted yet or not, was denied or
// ended otherwise (SettleEnds).
func (a *Approvals) EndingSubjects(ctx context.Context, kind identity.ApprovalKind, since time.Time) (map[string]bool, error) {
	found, err := a.store.EndingSubjects(ctx, kind, since, a.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("listing the approvals that ended: %w", err)
	}
	out := make(map[string]bool, len(found))
	for _, subject := range found {
		out[subject] = true
	}
	return out, nil
}

// Approval returns the approval id with its evidence, or an error wrapping
// ErrUnknownApproval. It says nothing of whether the approval may be used: only
// Use does.
func (a *Approvals) Approval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	stored, err := a.store.Approval(ctx, id)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("reading approval %s: %w", id, err)
	}
	return stored, nil
}

// expirePage is how many expired approvals ExpireDue reads at a time, and pendingPage how
// many pending ones PendingSubjects does.
const (
	expirePage  = 100
	pendingPage = 100
)

// ExpireDue ends every pending approval whose expiry has come as expired, one by
// one, each in a transaction of its own with its audit entry and the note that
// the context that asked is still to let go (SettleEnds), and returns those it
// ended. No refusal waits for it: an approval past its expiry can't be approved
// or used whatever its state says.
//
// One that fails stays as it was for the next run, and the others are ended
// all the same: the error says how many failed, and the first one's. Several
// replicas may run it at once: one that something else ended meanwhile, another
// run or an approval that came just before the expiry, is left as that left it.
func (a *Approvals) ExpireDue(ctx context.Context) ([]identity.ApprovalID, error) {
	var (
		now    = a.now().UTC()
		after  identity.ApprovalCursor
		ended  []identity.ApprovalID
		failed int
		first  error
	)
	for {
		due, err := a.store.DueApprovals(ctx, now, after, expirePage)
		if err != nil {
			return ended, fmt.Errorf("listing the approvals that expired: %w", err)
		}
		for i := range due {
			done, err := a.expire(ctx, &due[i], now)
			switch {
			case done:
				ended = append(ended, due[i].Request.ID)
			case err != nil:
				failed++
				first = cmp.Or(first, err)
			}
		}
		if len(due) < expirePage {
			break
		}
		after = due[len(due)-1].Request.Cursor()
	}
	if first != nil {
		return ended, fmt.Errorf("%d expired approvals did not end, the first: %w", failed, first)
	}
	return ended, nil
}

// WithdrawVoid ends as withdrawn every approval not used that can't be any more,
// since its passkey is gone or the owner took it back by signing out everywhere,
// and returns those it ended. The owner's call does so itself, and leaves here
// only what something else held at that moment.
func (a *Approvals) WithdrawVoid(ctx context.Context) ([]identity.ApprovalID, error) {
	return withdrawVoid(ctx, a.store, a.now().UTC(), a.endOwing)
}

// checkEvidence returns nil when stored is of a kind the core serves, its
// signature verifies and the audit log holds the owner's approval.
func (a *Approvals) checkEvidence(ctx context.Context, stored *identity.Approval) error {
	if err := a.kinds.check(stored.Request.Item.Kind); err != nil {
		return err
	}
	if err := a.verifier.VerifyApproval(&stored.Request, stored.Signature); err != nil {
		return fmt.Errorf("%w: the signature kept with approval %s does not verify: %w", identity.ErrNotApproved, stored.Request.ID, err)
	}
	entered, err := a.store.ApprovalEntered(ctx, stored)
	if err != nil {
		return fmt.Errorf("looking for the audit entry of approval %s: %w", stored.Request.ID, err)
	}
	if !entered {
		return fmt.Errorf("%w: the audit log has no entry of the owner approving %s", identity.ErrNotApproved, stored.Request.ID)
	}
	return nil
}

// checkStands returns nil when the passkey that signed the approval id still
// works, and the owner has not taken every approval back since.
func (a *Approvals) checkStands(ctx context.Context, id identity.ApprovalID) error {
	stands, err := a.store.ApprovalStands(ctx, id)
	if err != nil {
		return fmt.Errorf("approval %s: %w", id, err)
	}
	if !stands {
		return fmt.Errorf("%w: the passkey of %s is gone, or the owner took it back", identity.ErrNotApproved, id)
	}
	return nil
}

// withdrawVoid ends, with end, every approval that no longer stands at now
// (ApprovalLists.VoidApprovals), in one transaction, and returns them.
func withdrawVoid(ctx context.Context, store ApprovalStore, now time.Time,
	end func(ctx context.Context, was identity.ApprovalState, next *identity.Approval, now time.Time) error,
) ([]identity.ApprovalID, error) {
	var withdrawn []identity.ApprovalID
	err := within(ctx, store, func(ctx context.Context) error {
		void, err := store.VoidApprovals(ctx)
		if err != nil {
			return fmt.Errorf("listing the approvals to withdraw: %w", err)
		}
		for i := range void {
			next, err := void[i].Drop(identity.ApprovalWithdrawn, now)
			if err != nil {
				return fmt.Errorf("approval %s: %w", void[i].Request.ID, err)
			}
			if err := end(ctx, void[i].State, &next, now); err != nil {
				return err
			}
			withdrawn = append(withdrawn, next.Request.ID)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("withdrawing the approvals that no longer stand: %w", err)
	}
	return withdrawn, nil
}

// expire ends stored, whose expiry has come by now, in a transaction of its own,
// and reports whether it did: not when something else ended it first.
func (a *Approvals) expire(ctx context.Context, stored *identity.Approval, now time.Time) (bool, error) {
	id := stored.Request.ID
	expired, err := stored.Expire(now)
	if err != nil {
		return false, fmt.Errorf("expiring approval %s: %w", id, err)
	}
	err = within(ctx, a.store, func(ctx context.Context) error { return a.endOwing(ctx, stored.State, &expired, now) })
	if errors.Is(err, ErrApprovalMoved) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("expiring approval %s: %w", id, err)
	}
	return true, nil
}

// requestBy is Request, asked by by.
func (a *Approvals) requestBy(ctx context.Context, by identity.Actor, item *identity.ApprovalItem, until time.Time) (identity.ApprovalRequest, error) {
	now := a.now().UTC()
	r, err := a.newRequest(item, now, until)
	if err != nil {
		return identity.ApprovalRequest{}, fmt.Errorf("requesting an approval: %w", err)
	}
	err = within(ctx, a.store, func(ctx context.Context) error {
		same, dropErr := a.supersede(ctx, &r, now)
		if dropErr != nil {
			return dropErr
		}
		if same != nil {
			r = *same
			return nil
		}
		if owedErr := a.settleSubject(ctx, item); owedErr != nil {
			return owedErr
		}
		if fullErr := a.checkRoom(ctx, item.Kind, now); fullErr != nil {
			return fullErr
		}
		open := identity.OpenApproval(&r)
		if addErr := a.store.AddApproval(ctx, &open); addErr != nil {
			return fmt.Errorf("storing the request: %w", addErr)
		}
		return a.record(ctx, by, &open, now)
	})
	if err != nil {
		return identity.ApprovalRequest{}, fmt.Errorf("requesting an approval: %w", err)
	}
	return r, nil
}

// newRequest returns the request for item, made at now, that expires when its
// kind's lifetime ends or at until.
func (a *Approvals) newRequest(item *identity.ApprovalItem, now, until time.Time) (identity.ApprovalRequest, error) {
	expires, err := a.kinds.lifetimes().Expiry(item.Kind, now, until)
	if err != nil {
		return identity.ApprovalRequest{}, fmt.Errorf("its expiry: %w", err)
	}
	if textErr := a.kinds.checkContent(item); textErr != nil {
		return identity.ApprovalRequest{}, textErr
	}
	id := make([]byte, identity.IDBytes)
	if _, readErr := io.ReadFull(a.random, id); readErr != nil {
		return identity.ApprovalRequest{}, fmt.Errorf("random ID: %w", readErr)
	}
	r, err := identity.NewApprovalRequest(identity.ApprovalID(hex.EncodeToString(id)), item, now, expires)
	if err != nil {
		return identity.ApprovalRequest{}, fmt.Errorf("the request: %w", err)
	}
	return r, nil
}

// supersede ends the pending approval of r's kind for its subject, if there is
// one, for r, a new request made at now. When that one is open and asks for the same
// it stays, and is returned. When the subject had too many requests lately, it
// stays too, and r is refused.
func (a *Approvals) supersede(ctx context.Context, r *identity.ApprovalRequest, now time.Time) (*identity.ApprovalRequest, error) {
	pending, err := a.store.PendingApproval(ctx, r.Item.Kind, r.Item.Subject)
	none := errors.Is(err, ErrUnknownApproval)
	if err != nil && !none {
		return nil, fmt.Errorf("looking for a pending request: %w", err)
	}
	if !none && pending.State == identity.ApprovalOpen && pending.Request.Covers(r) {
		return &pending.Request, nil
	}
	if err := a.checkRate(ctx, &r.Item, now); err != nil || none {
		return nil, err
	}
	return nil, a.drop(ctx, &pending, identity.ApprovalSuperseded, now)
}

// checkRate returns nil when the subject of item had fewer requests in the hour
// before now than it may.
func (a *Approvals) checkRate(ctx context.Context, item *identity.ApprovalItem, now time.Time) error {
	n, err := a.store.CountApprovalRequests(ctx, item.Kind, item.Subject, now.Add(-time.Hour))
	if err != nil {
		return fmt.Errorf("counting the subject's requests: %w", err)
	}
	if n >= cmp.Or(a.kinds[item.Kind].MaxPerHour, DefaultMaxPerHour) {
		return fmt.Errorf("%w: %d of kind %s for this subject within an hour", ErrTooManyApprovals, n, item.Kind)
	}
	return nil
}

// checkRoom returns nil when one more request of kind may be pending at now.
func (a *Approvals) checkRoom(ctx context.Context, kind identity.ApprovalKind, now time.Time) error {
	n, err := a.store.CountPendingApprovals(ctx, kind, now)
	if err != nil {
		return fmt.Errorf("counting the pending requests: %w", err)
	}
	if n >= a.kinds.maxPending(kind) {
		return fmt.Errorf("%w: %d of kind %s", ErrTooManyApprovals, n, kind)
	}
	return nil
}

// drop ends the pending approval stored at now as to, or as expired.
func (a *Approvals) drop(ctx context.Context, stored *identity.Approval, to identity.ApprovalState, now time.Time) error {
	next, err := stored.Drop(to, now)
	if err != nil {
		return fmt.Errorf("approval %s: %w", stored.Request.ID, err)
	}
	return a.end(ctx, stored.State, &next, now)
}

// end has the context that asked let go of next, which ends without its change,
// and stores it with its audit entry. It is that context's own call, so when it
// can't let go, the call fails with it. For a kind the core doesn't serve the
// end is owed instead: nobody could be asked, and a kill must not wait for it.
func (a *Approvals) end(ctx context.Context, was identity.ApprovalState, next *identity.Approval, now time.Time) error {
	if a.kinds.check(next.Request.Item.Kind) != nil {
		return a.endOwing(ctx, was, next, now)
	}
	if err := a.kinds.ended(ctx, next); err != nil {
		return err
	}
	return a.move(ctx, was, next, now)
}

// endOwing stores next, which ends without its change, with its audit entry and
// the note that the context that asked is still to let go.
func (a *Approvals) endOwing(ctx context.Context, was identity.ApprovalState, next *identity.Approval, now time.Time) error {
	if err := a.move(ctx, was, next, now); err != nil {
		return err
	}
	return oweEnd(ctx, a.store, a.kinds, next, now)
}

// move stores next, the step at now from the state was, with its audit entry.
func (a *Approvals) move(ctx context.Context, was identity.ApprovalState, next *identity.Approval, now time.Time) error {
	if err := a.store.MoveApproval(ctx, was, next); err != nil {
		return fmt.Errorf("approval %s: %w", next.Request.ID, err)
	}
	return a.record(ctx, systemActor(), next, now)
}

// record enqueues the audit entry of the state the approval came to at now, by: the
// system, or the owner who asked for it. The change it is for has the owner's.
func (a *Approvals) record(ctx context.Context, by identity.Actor, approval *identity.Approval, now time.Time) error {
	action, err := identity.ApprovalAction(approval.State)
	if err != nil {
		return fmt.Errorf("the audit entry of an approval: %w", err)
	}
	e, err := identity.NewAuditEntry(now, by, action, identity.OutcomeOK, approvalRef(approval.Request.ID))
	if err != nil {
		return fmt.Errorf("the audit entry of an approval: %w", err)
	}
	if err := a.audit.Enqueue(ctx, &e); err != nil {
		return fmt.Errorf("the audit entry of an approval: %w", err)
	}
	return nil
}

// approvalRef names the approval id in an audit entry.
func approvalRef(id identity.ApprovalID) identity.Ref {
	return identity.Ref{Kind: identity.RefApproval, ID: string(id)}
}

// holdForUse returns the approval id, held until the transaction ctx carries ends,
// which it limits to what kind may take.
func (a *Approvals) holdForUse(ctx context.Context, id identity.ApprovalID, kind identity.ApprovalKind) (identity.Approval, error) {
	if err := a.store.LimitTransaction(ctx, a.kinds.useTimeout(kind)); err != nil {
		return identity.Approval{}, fmt.Errorf("limiting the transaction: %w", err)
	}
	stored, err := a.store.HoldApproval(ctx, id)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("reading approval %s: %w", id, err)
	}
	return stored, nil
}
