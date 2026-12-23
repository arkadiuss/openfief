package execution

import (
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ChangeMode changes the fief f's mode to to, with the owner's passkey approval
// by where a raise needs one and on an account with the trading connection
// account (fiefs.Fief.ChangeMode, which says when it is refused), and applies the change to its agent's intents not yet routed. It
// returns the fief, with the reservations it released, and the intents that
// moved, in intents' order, which the caller stores in the same transaction.
//
// Lowering takes effect at once. To approve_each or manual, a reserved intent
// moves to awaiting the owner; to draft_only, a reserved or awaiting intent is
// released with its reservation. A submitted intent reserves nothing and
// doesn't move: Reserve reads the new mode, and in draft_only refuses it, so
// it can only be rejected. Raising moves nothing: an intent already awaiting
// stays there until the owner decides or it expires.
//
// Moving out of manual, up or down, fails with ErrIntentWaits while any intent
// awaits the owner, a sell-all's included: only the owner knows which of them
// they placed by hand at the institution, so they mark or deny each one first
// (D-269).
//
// An intent already routed, and its order, is never touched, nor is a
// sell-all's, which the mode doesn't apply to. intents are all of the fief's
// intents that may hold a reservation, routed ones included: when the mode is
// lowered or moves out of manual, an open reservation none of them names fails with
// ErrIntentMissing, so none is left behind to be routed once the mode is
// raised again (D-268). An intent of another fief fails with ErrWrongFief. A refused
// change changes nothing.
func ChangeMode(f *fiefs.Fief, to fiefs.Mode, account fiefs.Connection, by fiefs.Approval, intents []Intent) (fiefs.Fief, []Intent, error) {
	next, effect, err := f.ChangeMode(to, account, by)
	if err != nil {
		return fiefs.Fief{}, nil, fmt.Errorf("changing the mode: %w", err)
	}
	if slices.ContainsFunc(intents, func(i Intent) bool { return i.Fief != f.ID }) {
		return fiefs.Fief{}, nil, ErrWrongFief
	}
	leaves := f.Mode == fiefs.ModeManual && to != fiefs.ModeManual
	if effect == fiefs.PendingUnchanged && !leaves {
		return next, nil, nil
	}
	if err := checkEveryIntent(f, intents); err != nil {
		return fiefs.Fief{}, nil, err
	}
	if leaves && slices.ContainsFunc(intents, func(i Intent) bool { return i.State == StateAwaitingApproval }) {
		return fiefs.Fief{}, nil, ErrIntentWaits
	}
	return moveUnrouted(&next, effect, intents)
}

// moveUnrouted applies effect to the intents not yet routed of the fief f,
// whose mode is lowered already, and returns f with the reservations it
// released and the intents that moved.
func moveUnrouted(f *fiefs.Fief, effect fiefs.PendingEffect, intents []Intent) (fiefs.Fief, []Intent, error) {
	next := *f
	var moved []Intent
	for n := range intents {
		event, ok := intents[n].lowered(effect)
		if !ok {
			continue
		}
		after, err := intents[n].move(f.Mode, event)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		if after.State == StateReleased {
			if next, _, err = next.Release(after.Decision.Reservation); err != nil {
				return fiefs.Fief{}, nil, fmt.Errorf("releasing a reservation: %w", err)
			}
		}
		moved = append(moved, after)
	}
	return next, moved, nil
}

// lowered returns the event a lowered mode with effect applies to the intent,
// and false when it leaves the intent as it is.
func (i *Intent) lowered(effect fiefs.PendingEffect) (Event, bool) {
	switch {
	case i.Origin == OriginSellAll:
		return "", false
	case effect == fiefs.PendingAwaits:
		return EventAwaitApproval, i.State == StateReserved
	case effect == fiefs.PendingReleased:
		return EventDraftOnly, i.State == StateReserved || i.State == StateAwaitingApproval
	}
	return "", false
}

// checkEveryIntent fails with ErrIntentMissing unless every open reservation
// of f is named by one of intents.
func checkEveryIntent(f *fiefs.Fief, intents []Intent) error {
	named := make(map[fiefs.ReservationID]bool, len(intents))
	for n := range intents {
		named[intents[n].Decision.Reservation] = true
	}
	if slices.ContainsFunc(f.Budget.Reservations(), func(r fiefs.Reservation) bool { return !named[r.ID] }) {
		return ErrIntentMissing
	}
	return nil
}
