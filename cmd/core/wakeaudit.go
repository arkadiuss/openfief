package main

import (
	"cmp"
	"context"
	"fmt"
	"strconv"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

var _ orchestrationapp.Auditor = (*tradingAudit)(nil)

// RecordChange queues the entry of a wake's new state, of a review that was written, or of what the owner set of a fief's
// wakes, in the transaction ctx carries, and fails when it can't be: the change is then rolled
// back (D-211).
func (t *tradingAudit) RecordChange(ctx context.Context, c *orchestrationapp.Change) error {
	did, err := auditedChange(c)
	if err != nil {
		return err
	}
	e := &fiefsapp.Event{Fief: c.Fief, At: c.At, Session: fiefsapp.OwnerSessionID(c.Session)}
	if c.Kind == orchestrationapp.ChangeReview {
		e.By = fiefsapp.PartyAgent
	}
	names, err := t.named(ctx, e)
	if err != nil {
		return fmt.Errorf("the audit entry of a wake: %w", err)
	}
	// A review's entry names the version its record has.
	e.ThesisVersion = cmp.Or(c.ThesisVersion, e.ThesisVersion)
	refs := tradingRefs(e, &names, did)
	if c.Wake > 0 {
		refs = append(refs, identity.Ref{Kind: identity.RefWake, ID: strconv.FormatInt(int64(c.Wake), 10)})
	}
	entry, err := identity.NewAuditEntry(c.At, tradingActor(e, &names), did.action, identity.OutcomeOK, refs...)
	if err != nil {
		return fmt.Errorf("the audit entry of a wake: %w", err)
	}
	if err := t.queue.Enqueue(ctx, &entry); err != nil {
		return fmt.Errorf("the audit entry of a wake: %w", err)
	}
	return nil
}

// auditedChange says what the change is in the audit log: a wake's entry says why it was
// recorded, or what it failed for.
func auditedChange(c *orchestrationapp.Change) (audited, error) {
	switch c.Kind {
	case orchestrationapp.ChangeWake:
		why := cmp.Or(string(c.Block), string(c.Failure))
		if c.State == orchestration.WakeRecorded {
			why = string(c.Cause)
		}
		return audited{action: identity.ActionWakeChanged, change: string(c.State), cause: why}, nil
	case orchestrationapp.ChangeReview:
		return audited{action: identity.ActionReviewWritten}, nil
	case orchestrationapp.ChangeSchedule, orchestrationapp.ChangeEventWakes, orchestrationapp.ChangePriceMove:
		return audited{action: identity.ActionFiefChanged, change: "change_" + string(c.Kind)}, nil
	}
	return audited{}, errUnaudited
}
