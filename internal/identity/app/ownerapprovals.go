package app

import (
	"bytes"
	"cmp"
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrApprovalNotOpen reports an approval request the owner can't decide on any
// more: it expired, was decided, superseded or withdrawn, or, to withdraw, was
// not approved or was used. Read the list again.
var ErrApprovalNotOpen = errors.New("the approval request is not open")

const (
	// defaultApprovalPage and maxApprovalPage are how many approvals a page of
	// ListApprovals has, when the caller doesn't say and at most.
	defaultApprovalPage = 50
	maxApprovalPage     = 200
)

// ApprovalPage is one page of the approvals the owner can still do something
// about, the one that expires first first.
type ApprovalPage struct {
	Approvals []identity.ApprovalSummary
	// Next is the cursor for the page after this one; zero when this is the
	// last.
	Next identity.ApprovalCursor
}

// ListApprovals returns the page of up to size approvals after the cursor after
// that the owner can still do something about, for an owner session (D-244): the
// open ones, to decide on, and those approved and not used yet, to withdraw. It
// leaves the content to Approval. A zero size is defaultApprovalPage.
func (a *Auth) ListApprovals(ctx context.Context, origin, token string, after identity.ApprovalCursor, size int) (ApprovalPage, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return ApprovalPage{}, err
	}
	if size < 0 || size > maxApprovalPage {
		return ApprovalPage{}, fmt.Errorf("%w: a page has 1 to %d approvals", ErrInvalidRequest, maxApprovalPage)
	}
	size = cmp.Or(size, defaultApprovalPage)
	found, err := a.store.PendingApprovals(ctx, a.now().UTC(), after, size+1)
	if err != nil {
		return ApprovalPage{}, fmt.Errorf("listing the approvals: %w", err)
	}
	if len(found) <= size {
		return ApprovalPage{Approvals: found}, nil
	}
	return ApprovalPage{Approvals: found[:size], Next: found[size-1].Cursor()}, nil
}

// Approval returns the approval id, whatever became of it, for an owner
// session. Its content is the one a signature is over: BeginApproval makes the
// challenge from the same record.
func (a *Auth) Approval(ctx context.Context, origin, token string, id identity.ApprovalID) (identity.Approval, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return identity.Approval{}, err
	}
	return a.approval(ctx, id)
}

// approval loads the approval id, failing with ErrNotFound when there is none.
func (a *Auth) approval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	stored, err := a.store.Approval(ctx, id)
	if errors.Is(err, ErrUnknownApproval) {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	if err != nil {
		return identity.Approval{}, fmt.Errorf("reading an approval: %w", err)
	}
	return stored, nil
}

// openApproval loads the approval id, which the owner must still be able to
// decide on, whether the core serves its kind or not.
func (a *Auth) openApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	stored, err := a.approval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	if err := stored.CheckOpen(a.now().UTC()); err != nil {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	return stored, nil
}

// approvable is openApproval for a kind the core serves: only such a one can be
// approved.
func (a *Auth) approvable(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	stored, err := a.openApproval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	if err := a.kinds.check(stored.Request.Item.Kind); err != nil {
		return identity.Approval{}, fmt.Errorf("approval %s: %w", id, err)
	}
	return stored, nil
}

// BeginApproval starts signing the open request id in the owner session of
// token on the allowed origin text: the challenge in the options is the
// request's own (identity.ApprovalRequest.Challenge), with a new nonce, for the
// owner's passkeys on the origin's host. shown is the digest the page
// made of the request it shows the owner (identity.ApprovalRequest.ShownDigest);
// when it is not the request's it is refused, so a page that shows another
// request, a wrong content or expiry, or one rendered as another format finds
// out before the owner signs.
func (a *Auth) BeginApproval(ctx context.Context, origin, token string, id identity.ApprovalID, shown []byte) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	stored, err := a.approvable(ctx, id)
	if err != nil {
		return Started{}, err
	}
	if want := stored.Request.ShownDigest(); subtle.ConstantTimeCompare(want[:], shown) != 1 {
		return Started{}, fmt.Errorf("%w: what is shown is not the request", ErrInvalidRequest)
	}
	keys, err := a.ownerHostPasskeys(ctx, o)
	if err != nil {
		return Started{}, err
	}
	nonce := make([]byte, identity.ApprovalNonceBytes)
	if _, readErr := io.ReadFull(a.random, nonce); readErr != nil {
		return Started{}, fmt.Errorf("beginning an approval: random nonce: %w", readErr)
	}
	options, err := a.ceremonies.BeginApproval(o, keys, &stored.Request, nonce)
	if errors.Is(err, ErrCredentialRefused) {
		return Started{}, fmt.Errorf("%w: %w", ErrForbidden, err)
	}
	if err != nil {
		return Started{}, fmt.Errorf("beginning an approval: %w", err)
	}
	ceremony, err := a.randomHex(identity.CeremonyIDBytes)
	if err != nil {
		return Started{}, fmt.Errorf("beginning an approval: %w", err)
	}
	c := identity.NewCeremony(ceremony, identity.CeremonyApproval, o, nonce, a.now().UTC())
	c.Session, c.Approval = s.ID, id
	if err := a.store.SaveCeremony(ctx, &c); err != nil {
		return Started{}, fmt.Errorf("beginning an approval: %w", err)
	}
	return Started{CeremonyID: c.ID, Options: options, ExpiresAt: c.ExpiresAt}, nil
}

// ownerHostPasskeys returns the owner's passkeys that work on o's host; a
// viewer's approve nothing.
func (a *Auth) ownerHostPasskeys(ctx context.Context, o identity.Origin) ([]identity.Passkey, error) {
	keys, err := a.hostPasskeys(ctx, o)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(keys, func(k identity.Passkey) bool { return k.Person() != identity.OwnerPersonID }), nil
}

// FinishApproval approves the request the ceremony ceremonyID signs, with the
// assertion credential, in the owner session of token that began it. The
// signature must be of this request and this ceremony's nonce, by a passkey of
// the owner that still works on the origin's host, with the owner verified and
// a counter that did not go back. The approval, the passkey's use and the audit
// entry commit together, and only while the request is open and not expired, the
// session is not revoked and the passkey is as it was read. An assertion that
// is refused is entered in the log as such, and changes nothing.
//
// When the kind has an ApprovalTaker, it acts in the same transaction, and may
// find that a rule denies the request, which ends it, or that it can't take the
// approval just now, which leaves it open (FinishedApproval). However it ends,
// the ceremony is over and its signature is never accepted again; an open
// request is approved from BeginApproval on.
func (a *Auth) FinishApproval(ctx context.Context, origin, token, ceremonyID string, credential []byte) (FinishedApproval, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return FinishedApproval{}, err
	}
	c, err := a.takeCeremony(ctx, ceremonyID, identity.CeremonyApproval, o)
	if err != nil {
		return FinishedApproval{}, err
	}
	if c.Session != s.ID {
		return FinishedApproval{}, fmt.Errorf("%w: another session began it", ErrCeremony)
	}
	stored, err := a.approvable(ctx, c.Approval)
	if err != nil {
		return FinishedApproval{}, err
	}
	signed, err := a.signedApproval(ctx, o, &stored, c.State, credential)
	if err == nil {
		err = a.storeApproval(ctx, &s, &stored, signed)
	}
	switch {
	case errors.Is(err, ErrAuthenticationFailed):
		return FinishedApproval{}, a.approvalRefused(ctx, &s, c.Approval, err)
	case err != nil && signed != nil:
		return FinishedApproval{}, a.approvalSpent(ctx, &s, c.Approval, signed, err)
	case err != nil:
		return FinishedApproval{}, err
	}
	return FinishedApproval{Approval: signed.approval, NotTaken: signed.notTaken}, nil
}

// FinishedApproval is what a good signature led to: the request approved, used
// at once by its taker, refused by a rule, or still open.
type FinishedApproval struct {
	Approval identity.Approval
	// NotTaken says why the request is still open; nil otherwise.
	NotTaken *identity.ApprovalVerdict
}

// signedApproval is what a verified assertion makes: the evidence, the passkey
// before and after its use, and, once storeApproval stored it, the approval and
// why it wasn't taken, if it wasn't.
type signedApproval struct {
	signature identity.ApprovalSignature
	was, used identity.Passkey
	approval  identity.Approval
	notTaken  *identity.ApprovalVerdict
}

// signedApproval verifies credential as a signature of stored's request with
// nonce by one of the owner's passkeys on o's host. Every refusal wraps
// ErrAuthenticationFailed.
func (a *Auth) signedApproval(ctx context.Context, o identity.Origin, stored *identity.Approval, nonce, credential []byte) (*signedApproval, error) {
	owner, err := a.loginOwner(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := a.ownerHostPasskeys(ctx, o)
	if err != nil {
		return nil, err
	}
	person := identity.OwnerPerson(&owner)
	got, sig, err := a.ceremonies.FinishApproval(o, &person, keys, &stored.Request, nonce, credential)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAuthenticationFailed, err)
	}
	used, err := usedPasskey(keys, o, &got, a.nowSecond())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(keys, func(k identity.Passkey) bool { return k.SameCredential(&used) })
	return &signedApproval{signature: sig, was: keys[i], used: used}, nil
}

// storeApproval approves stored with signed in the session s, and has the kind's
// taker act on it, if it has one. signed then says what came of it.
func (a *Auth) storeApproval(ctx context.Context, s *identity.Session, stored *identity.Approval, signed *signedApproval) error {
	next, err := stored.Approve(a.now().UTC(), s.ID, &signed.signature)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	signed.approval = next
	if a.kinds[stored.Request.Item.Kind].Taker == nil {
		err = a.storeSigned(ctx, s, signed, func(ctx context.Context) (identity.Approval, error) {
			decideErr := a.decide(ctx, ownerActor(s), stored.State, &next, identity.Ref{Kind: identity.RefPasskey, ID: signed.used.ID()})
			return next, decideErr
		})
	} else {
		var taken *signedApproval
		if taken, err = a.takeApart(ctx, s, stored, signed); err == nil {
			*signed = *taken
		}
	}
	if errors.Is(err, ErrUnknownPasskey) {
		return fmt.Errorf("%w: %w", ErrAuthenticationFailed, err)
	}
	if err != nil {
		return approvalNotStored(err)
	}
	return nil
}

// storeSigned stores the passkey's use and what store does with the approval of
// signed, which becomes what store returns, in one transaction. It takes the
// passkey, then the session, the order removing a passkey takes them in, then
// the taker's records and last the approval, the order a kill takes those in,
// so none waits for another in a circle. The passkey's use is kept even when
// the approval is not taken: its counter moved.
func (a *Auth) storeSigned(ctx context.Context, s *identity.Session, signed *signedApproval, store func(ctx context.Context) (identity.Approval, error)) error {
	return within(ctx, a.store, func(ctx context.Context) error {
		if err := a.store.UsePasskey(ctx, &signed.was, &signed.used); err != nil {
			return fmt.Errorf("recording the passkey's use: %w", err)
		}
		if err := a.holdSession(ctx, s); err != nil {
			return err
		}
		next, err := store(ctx)
		if err != nil {
			return err
		}
		signed.approval = next
		return nil
	})
}

// decide stores next, the decision of by on an approval in the state was, with
// its audit entry, which names refs too. When by is a session, the caller holds
// it (holdSession), or revoked it, in the same transaction.
func (a *Auth) decide(ctx context.Context, by identity.Actor, was identity.ApprovalState, next *identity.Approval, refs ...identity.Ref) error {
	if err := a.store.MoveApproval(ctx, was, next); err != nil {
		return fmt.Errorf("deciding on an approval: %w", err)
	}
	action, err := identity.ApprovalAction(next.State)
	if err != nil {
		return fmt.Errorf("deciding on an approval: %w", err)
	}
	return a.record(ctx, by, action, identity.OutcomeOK, append([]identity.Ref{approvalRef(next.Request.ID)}, refs...)...)
}

// holdSession has a revocation of the session s wait for the transaction ctx
// carries, or fails when it came first.
func (a *Auth) holdSession(ctx context.Context, s *identity.Session) error {
	if err := a.store.HoldSession(ctx, s.ID); err != nil {
		return fmt.Errorf("holding the session: %w", err)
	}
	return nil
}

// approvalNotStored classes an error of a decision that was not stored.
func approvalNotStored(err error) error {
	switch {
	case errors.Is(err, ErrApprovalMoved), errors.Is(err, identity.ErrApprovalExpired):
		return fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	case errors.Is(err, ErrUnknownSession):
		return fmt.Errorf("%w: revoked meanwhile: %w", ErrInvalidSession, err)
	}
	return fmt.Errorf("storing the decision on an approval: %w", err)
}

// approvalRefused returns err, after entering the assertion it refuses in the
// audit log. As with a refused sign-in (refused), a failed write is joined to
// the refusal and never turns it into an approval.
func (a *Auth) approvalRefused(ctx context.Context, s *identity.Session, id identity.ApprovalID, err error) error {
	if auditErr := a.record(ctx, ownerActor(s), identity.ActionApprovalApproved, identity.OutcomeRefused, approvalRef(id)); auditErr != nil {
		return fmt.Errorf("%w (the refusal could not be audited: %w)", err, auditErr)
	}
	return err
}

// approvalSpent returns err, for which the good signature signed of the approval
// id was dropped, after entering in the audit log that it was spent and changed
// nothing. The entry is written even when the owner's browser gave up.
func (a *Auth) approvalSpent(ctx context.Context, s *identity.Session, id identity.ApprovalID, signed *signedApproval, err error) error {
	auditErr := a.record(context.WithoutCancel(ctx), ownerActor(s), identity.ActionApprovalNotTaken, identity.OutcomeRefused,
		approvalRef(id), identity.Ref{Kind: identity.RefPasskey, ID: signed.used.ID()})
	if auditErr != nil {
		return fmt.Errorf("%w (the spent signature could not be audited: %w)", err, auditErr)
	}
	return err
}

// DenyApproval denies the open request id in the owner session of token on the
// allowed origin text, and then has the context that asked let go of what it
// held for it. The denial stands whether it does or not (ApprovalEnder), also for
// a kind the core doesn't serve. It needs no passkey: a denial only keeps things
// as they are.
func (a *Auth) DenyApproval(ctx context.Context, origin, token string, id identity.ApprovalID) (identity.Approval, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return identity.Approval{}, err
	}
	stored, err := a.openApproval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	next, err := stored.Deny(a.now().UTC(), s.ID)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	if err := within(ctx, a.store, func(ctx context.Context) error {
		if holdErr := a.holdSession(ctx, &s); holdErr != nil {
			return holdErr
		}
		return a.endOwing(ctx, ownerActor(&s), stored.State, &next, next.DecidedAt)
	}); err != nil {
		return identity.Approval{}, approvalNotStored(err)
	}
	a.letGoSoon(ctx, id)
	return next, nil
}

// WithdrawApproval takes back the owner's approval id, given and not used yet,
// in the owner session of token on the allowed origin text, and then has the
// context that asked let go of what it held for it. Like a denial it stands
// whether that context does or not, and needs no passkey. An open request is denied instead (DenyApproval), and what
// was made with an approval stands.
func (a *Auth) WithdrawApproval(ctx context.Context, origin, token string, id identity.ApprovalID) (identity.Approval, error) {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return identity.Approval{}, err
	}
	stored, err := a.approval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	now := a.now().UTC()
	if stored.State != identity.ApprovalApproved || stored.Request.ExpiredAt(now) {
		return identity.Approval{}, fmt.Errorf("%w: there is no approval to withdraw", ErrApprovalNotOpen)
	}
	var next identity.Approval
	if err := within(ctx, a.store, func(ctx context.Context) error {
		if holdErr := a.holdSession(ctx, &s); holdErr != nil {
			return holdErr
		}
		var dropErr error
		next, dropErr = a.withdraw(ctx, ownerActor(&s), &stored, now)
		return dropErr
	}); err != nil {
		return identity.Approval{}, approvalNotStored(err)
	}
	a.letGoSoon(ctx, id)
	return next, nil
}

// endOwing stores next, an approval that by ends at now without its change, with
// its audit entry and the note that the context that asked is still to let go.
// That context is not asked here, so nothing it does can keep the approval in
// force.
func (a *Auth) endOwing(ctx context.Context, by identity.Actor, was identity.ApprovalState, next *identity.Approval, now time.Time) error {
	if err := a.decide(ctx, by, was, next); err != nil {
		return err
	}
	return oweEnd(ctx, a.store, a.kinds, next, now)
}

// withdraw has by take back the approval stored at now, in the transaction ctx
// carries.
func (a *Auth) withdraw(ctx context.Context, by identity.Actor, stored *identity.Approval, now time.Time) (identity.Approval, error) {
	next, err := stored.Drop(identity.ApprovalWithdrawn, now)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("approval %s: %w", stored.Request.ID, err)
	}
	if err := a.endOwing(ctx, by, stored.State, &next, now); err != nil {
		return identity.Approval{}, err
	}
	return next, nil
}

// withdrawApproved has by take back every approval given and not used yet that
// which picks, and returns them, for letGoSoon once the caller committed. The
// caller first did, in the transaction ctx carries, what stops another approval
// from being finished. One that was used or ended meanwhile is left as it is.
func (a *Auth) withdrawApproved(ctx context.Context, by identity.Actor, which func(*identity.Approval) bool) ([]identity.ApprovalID, error) {
	now := a.now().UTC()
	approved, err := a.store.ApprovedApprovals(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("listing the approvals to withdraw: %w", err)
	}
	var withdrawn []identity.ApprovalID
	for i := range approved {
		stored := &approved[i]
		if !which(stored) {
			continue
		}
		_, err := a.withdraw(ctx, by, stored, now)
		switch {
		case errors.Is(err, ErrApprovalMoved): // nothing was written
		case err != nil:
			return nil, fmt.Errorf("withdrawing approval %s: %w", stored.Request.ID, err)
		default:
			withdrawn = append(withdrawn, stored.Request.ID)
		}
	}
	return withdrawn, nil
}

// withdrawSignedWith has by take back every approval not used yet that the
// passkey with credential ID id signed (D-276), and returns them as
// withdrawApproved does. Whatever ends a passkey calls it, in the same
// transaction and after the passkey stopped working: an approval that was being
// finished with it is then either stored, and taken back here, or refused
// (UsePasskey). One that was used stands, and its evidence still verifies.
func (a *Auth) withdrawSignedWith(ctx context.Context, by identity.Actor, id []byte) ([]identity.ApprovalID, error) {
	return a.withdrawApproved(ctx, by, func(approved *identity.Approval) bool {
		return approved.Signature != nil && bytes.Equal(approved.Signature.CredentialID, id)
	})
}
