package app

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ErrApprovalNotOpen reports an approval request the owner can't decide on any
// more: it expired, was decided, superseded or withdrawn. Read the list again.
var ErrApprovalNotOpen = errors.New("the approval request is not open")

// OpenApprovals returns the requests that wait for the owner, the one that
// expires first first, for an owner session (D-244).
func (a *Auth) OpenApprovals(ctx context.Context, origin, token string) ([]identity.Approval, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return nil, err
	}
	open, err := a.store.OpenApprovals(ctx, a.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("listing the open approvals: %w", err)
	}
	return open, nil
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
// decide on, of a kind the core serves.
func (a *Auth) openApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	stored, err := a.approval(ctx, id)
	if err != nil {
		return identity.Approval{}, err
	}
	if err := stored.CheckOpen(a.now().UTC()); err != nil {
		return identity.Approval{}, fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	if err := a.kinds.check(stored.Request.Item.Kind); err != nil {
		return identity.Approval{}, fmt.Errorf("approval %s: %w", id, err)
	}
	return stored, nil
}

// BeginApproval starts signing the open request id in the owner session of
// token on the allowed origin text: the challenge in the options is the
// request's own (identity.ApprovalRequest.Challenge), with a new nonce, for the
// owner's passkeys on the origin's host. shown is the SHA-256 of the content
// the page shows the owner; when it is not the request's it is refused, so a
// page that shows an older or a wrong content finds out before the owner signs.
func (a *Auth) BeginApproval(ctx context.Context, origin, token string, id identity.ApprovalID, shown []byte) (Started, error) {
	o, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return Started{}, err
	}
	stored, err := a.openApproval(ctx, id)
	if err != nil {
		return Started{}, err
	}
	if content := stored.Request.Item.Content.Hash(); subtle.ConstantTimeCompare(content[:], shown) != 1 {
		return Started{}, fmt.Errorf("%w: the content shown is not the request's", ErrInvalidRequest)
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
	stored, err := a.openApproval(ctx, c.Approval)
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

// storeApproval approves stored with signed in the session s, in one
// transaction, and has the kind's taker act on it, if it has one. It takes the
// passkey, then the session, the order removing a passkey takes them in, then
// the taker's records and last the approval, the order a kill takes those in,
// so none waits for another in a circle. The passkey's use is kept even when
// the approval is not taken: its counter moved.
func (a *Auth) storeApproval(ctx context.Context, s *identity.Session, stored *identity.Approval, signed *signedApproval) error {
	next, err := stored.Approve(a.now().UTC(), s.ID, &signed.signature)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrApprovalNotOpen, err)
	}
	signed.approval = next
	err = within(ctx, a.store, func(ctx context.Context) error {
		if useErr := a.store.UsePasskey(ctx, &signed.was, &signed.used); useErr != nil {
			return fmt.Errorf("recording the passkey's use: %w", useErr)
		}
		if holdErr := a.holdSession(ctx, s); holdErr != nil {
			return holdErr
		}
		taker := a.kinds[stored.Request.Item.Kind].Taker
		if taker == nil {
			return a.decide(ctx, s, stored.State, &next, identity.Ref{Kind: identity.RefPasskey, ID: signed.used.ID()})
		}
		var takeErr error
		next, takeErr = a.takeApproval(ctx, taker, s, stored, signed)
		return takeErr
	})
	if errors.Is(err, ErrUnknownPasskey) {
		return fmt.Errorf("%w: %w", ErrAuthenticationFailed, err)
	}
	if err != nil {
		return approvalNotStored(err)
	}
	signed.approval = next
	return nil
}

// decide stores next, the owner's decision in the session s on an approval in
// the state was, with its audit entry, which names refs too. The caller
// holds the session (holdSession) in the same transaction.
func (a *Auth) decide(ctx context.Context, s *identity.Session, was identity.ApprovalState, next *identity.Approval, refs ...identity.Ref) error {
	if err := a.store.MoveApproval(ctx, was, next); err != nil {
		return fmt.Errorf("deciding on an approval: %w", err)
	}
	action, err := identity.ApprovalAction(next.State)
	if err != nil {
		return fmt.Errorf("deciding on an approval: %w", err)
	}
	return a.record(ctx, ownerActor(s), action, identity.OutcomeOK, append([]identity.Ref{approvalRef(next.Request.ID)}, refs...)...)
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
// allowed origin text, and has the context that asked let go of what it held
// for it in the same transaction (ApprovalEnder). It needs no passkey: a denial
// only keeps things as they are.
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
		if endErr := a.kinds.ended(ctx, &next); endErr != nil {
			return endErr
		}
		return a.decide(ctx, &s, stored.State, &next)
	}); err != nil {
		return identity.Approval{}, approvalNotStored(err)
	}
	return next, nil
}
