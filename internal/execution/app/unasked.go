package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// MaxAsked is how many orders of one fief the owner is asked to approve at once. It is well
// below what the approvals keep of all fiefs' orders together, so one agent that sends many
// leaves room for the others', and more than an owner decides on in one go. The open requests
// are counted under the fief's lock, which each new one of the fief takes too.
const MaxAsked = 10

// askingTime is how long an order may wait before the owner is told that it wasn't put before
// them, and one whose request ended before they are told that it still waits: until then the
// core may just not have come to it.
const askingTime = 2 * time.Minute

// ErrTooManyAsked reports an order that isn't put before the owner yet, since they are asked
// to approve MaxAsked others of its fief.
var ErrTooManyAsked = errors.New("the owner is asked about as many orders of the fief as they are at once")

// checkRoom fails with ErrTooManyAsked when the owner is asked to approve MaxAsked orders of the
// intent id's fief already and its own isn't among them. open are the fief's open intents, and
// isAsked says of which the owner is asked. One nobody can be asked about takes no place.
func checkRoom(open []Placed, id execution.IntentID, isAsked func(execution.IntentID) bool) error {
	var others int
	for _, o := range awaiting(open) {
		if o != id && isAsked(o) {
			others++
		}
	}
	if others >= MaxAsked && !isAsked(id) {
		return ErrTooManyAsked
	}
	return nil
}

// NotAsked returns the fiefs with an order that waits for the owner's approval and that the
// owner isn't asked about, though it was sent a while ago: whatever kept it from them, they
// have to hear of it. That is a fief with more orders than MaxAsked, or one whose orders the
// approvals had no room for, whose market's close nobody knew, or for which the asking failed.
// An order whose request ended is one of them once that is askingTime ago: its intent is
// released as the end is settled, so by then something keeps it from that.
// A fief that can't be read is among them. Each is named once, the one that waits longest first.
func (a *OrderAsking) NotAsked(ctx context.Context) ([]fiefs.ID, error) {
	at, err := a.ledger.now(ctx)
	if err != nil {
		return nil, err
	}
	all, err := a.ledger.Waiting(ctx)
	if err != nil {
		return nil, err
	}
	// Read after the intents: a request made in between is one of these.
	requested, err := a.requested(ctx, at.Add(-askingTime))
	if err != nil {
		return nil, err
	}
	var out []fiefs.ID
	for i := range all {
		w := &all[i]
		if !w.overdue(at) || requested(w.Intent) || slices.Contains(out, w.Fief) {
			continue
		}
		asks, err := a.asks(ctx, w)
		if err != nil {
			return nil, err
		}
		if asks {
			out = append(out, w.Fief)
		}
	}
	return out, nil
}

// requested tells of an intent whether there is a request about its order: one the owner is
// asked, or one that ended after since and isn't settled.
func (a *OrderAsking) requested(ctx context.Context, since time.Time) (func(execution.IntentID) bool, error) {
	open, err := a.requests.OrdersAsked(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the orders the owner is asked about: %w", err)
	}
	ending, err := a.requests.OrdersEnding(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("listing the orders whose request ended: %w", err)
	}
	return func(id execution.IntentID) bool { return open(id) || ending(id) }, nil
}

// overdue says whether w waits for the owner at at, and has for longer than the asking takes.
func (w *Waiting) overdue(at time.Time) bool {
	return w.State == execution.StateAwaitingApproval && at.Sub(w.SubmittedAt) >= askingTime &&
		(w.ExpiresAt.IsZero() || at.Before(w.ExpiresAt))
}

// asks says whether the owner is to be asked about w: not in a fief whose orders they place by
// hand, nor about one that was decided meanwhile.
func (a *OrderAsking) asks(ctx context.Context, w *Waiting) (bool, error) {
	rec, err := a.ledger.fiefs.Read(ctx, w.Fief)
	if err == nil {
		_, err = a.waiting(ctx, &rec, w.Intent)
	}
	switch {
	case errors.Is(err, ErrNotAsked):
		return false, nil
	case err != nil && !unreadable(err):
		return false, fmt.Errorf("reading an order the owner isn't asked about: %w", err)
	}
	return true, nil
}
