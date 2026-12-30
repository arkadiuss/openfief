package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ProposeNew proposes the fief p for the owner and asks for its approval on the terms, in one
// transaction: with a rule that refuses the terms, neither the fief nor the request is kept. A
// proposal sent twice, with the same ID, makes one fief and fails with ErrFiefExists.
func (a *Asking) ProposeNew(ctx context.Context, owner OwnerSessionID, p *Proposal, terms *FiefTerms) (RequestID, error) {
	if _, err := owner.Actor(); err != nil {
		return "", fmt.Errorf("proposing a fief: %w", err)
	}
	by := *p
	by.Session = owner
	var out RequestID
	err := a.fiefs.store.InTx(ctx, func(ctx context.Context) error {
		if err := a.fiefs.Propose(ctx, &by); err != nil {
			return err
		}
		var err error
		out, err = a.AskNewFief(ctx, owner, by.ID, terms)
		return err
	})
	if err != nil {
		return "", err //nolint:wrapcheck // each says what failed
	}
	return out, nil
}

// Reject is Fiefs.Reject that also ends every request about the fief that waits: nobody can approve
// it any more.
func (a *Asking) Reject(ctx context.Context, owner OwnerSessionID, id fiefs.ID) error {
	return a.end(ctx, id, func(ctx context.Context) error { return a.fiefs.Reject(ctx, id, owner) })
}

// Close is Fiefs.Close that also ends every request about the fief that waits.
func (a *Asking) Close(ctx context.Context, owner OwnerSessionID, id fiefs.ID) error {
	return a.end(ctx, id, func(ctx context.Context) error { return a.fiefs.Close(ctx, id, owner) })
}

// end ends the fief id and then the requests about it. The fief comes first, as in every change that
// uses an approval.
func (a *Asking) end(ctx context.Context, id fiefs.ID, end func(context.Context) error) error {
	return a.fiefs.store.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // each says what failed
		if err := end(ctx); err != nil {
			return err
		}
		if err := a.requests.VoidRequests(ctx, id); err != nil {
			return fmt.Errorf("ending what waits about the fief: %w", err)
		}
		return nil
	})
}

// TakeBack takes the owner's approval of the fief id back, in their session ownerSession: a fief
// approved and not yet active is proposed again (D-239). An approval already acted on stands, so any
// other fief fails with fiefs.ErrTransition.
func (s *Fiefs) TakeBack(ctx context.Context, id fiefs.ID, ownerSession OwnerSessionID) error {
	if _, err := ownerSession.Actor(); err != nil {
		return fmt.Errorf("taking the approval of a fief back: %w", err)
	}
	return s.voidApproval(ctx, id, fiefs.VoidingTakenBack, ownerSession)
}
