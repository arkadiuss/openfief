package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/identity"
)

// EnrollmentLinks returns the owner's own enrollment links that can still be
// used, for an owner session, oldest first: those a session issued, for a passkey
// of the owner's on this or another host. Viewers' invitations are Invites', and
// the command line's links are listed nowhere: whoever can issue one is outside
// any session. No key is there: only its hash is kept.
func (a *Auth) EnrollmentLinks(ctx context.Context, origin, token string) ([]identity.EnrollmentCode, error) {
	if _, _, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner); err != nil {
		return nil, err
	}
	return a.pendingCodes(ctx, (*identity.EnrollmentCode).OwnersOwn)
}

// CancelEnrollmentLink cancels the unused enrollment link id, one EnrollmentLinks
// lists, for an owner session, as CancelInvite does an invitation.
func (a *Auth) CancelEnrollmentLink(ctx context.Context, origin, token, id string) error {
	_, s, err := a.sessionOn(ctx, origin, token, identity.SessionScopeOwner)
	if err != nil {
		return err
	}
	return a.cancelPending(ctx, &s, identity.EnrollmentCodeID(id), (*identity.EnrollmentCode).OwnersOwn)
}

// pendingCodes returns the pending codes that which picks, oldest first.
func (a *Auth) pendingCodes(ctx context.Context, which func(*identity.EnrollmentCode) bool) ([]identity.EnrollmentCode, error) {
	codes, err := a.store.PendingCodes(ctx, a.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("listing unused enrollment links: %w", err)
	}
	return slices.DeleteFunc(codes, func(c identity.EnrollmentCode) bool { return !which(&c) }), nil
}

// cancelPending cancels the pending code id for the owner session s, if which
// picks it, with its audit entry; any other fails with ErrNotFound.
func (a *Auth) cancelPending(ctx context.Context, s *identity.Session, id identity.EnrollmentCodeID, which func(*identity.EnrollmentCode) bool) error {
	err := within(ctx, a.store, func(ctx context.Context) error {
		code, _, err := a.store.EnrollmentCode(ctx, id)
		if err != nil {
			return fmt.Errorf("reading an enrollment link: %w", err)
		}
		if !which(&code) {
			return ErrUnknownEnrollmentCode
		}
		return a.cancelCode(ctx, s, id)
	})
	if errors.Is(err, ErrUnknownEnrollmentCode) {
		return fmt.Errorf("%w: no such unused link", ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("cancelling an enrollment link: %w", err)
	}
	return nil
}

// cancelCode cancels the pending code id for the owner session s, in the
// transaction ctx carries, with its audit entry.
func (a *Auth) cancelCode(ctx context.Context, s *identity.Session, id identity.EnrollmentCodeID) error {
	if err := a.store.CancelEnrollmentCode(ctx, id, a.now().UTC()); err != nil {
		return fmt.Errorf("marking an enrollment link cancelled: %w", err)
	}
	return a.record(ctx, ownerActor(s), identity.ActionEnrollmentLinkCancelled, identity.OutcomeOK, identity.Ref{Kind: identity.RefEnrollmentCode, ID: string(id)})
}

// endLinks cancels every unused link that ends when the owner session s removes
// the passkey signer or, with a nil signer, signs out everywhere
// (identity.EnrollmentCode.EndsWith). The caller first removed the passkey, or
// revoked the sessions, in the transaction ctx carries: a link that is being
// issued with it at that moment is then either stored, and cancelled here, or
// refused (useSigner). One that is being used is waited for, and is spent.
func (a *Auth) endLinks(ctx context.Context, s *identity.Session, signer []byte) error {
	codes, err := a.pendingCodes(ctx, func(c *identity.EnrollmentCode) bool { return c.EndsWith(signer) })
	if err != nil {
		return err
	}
	for i := range codes {
		if err := a.cancelCode(ctx, s, codes[i].ID); err != nil && !errors.Is(err, ErrUnknownEnrollmentCode) {
			return err
		}
	}
	return nil
}
