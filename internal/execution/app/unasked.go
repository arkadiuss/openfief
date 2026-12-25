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

// MaxAsked is how many orders of one fief the owner is asked to approve at once: the oldest
// that wait. It is well below what the approvals keep of all fiefs' orders together, so one
// agent that sends many leaves room for the others', and more than an owner decides on in
// one go.
const MaxAsked = 10

// askingTime is how long an order may wait before the owner is told that it wasn't put before
// them: until then the core may just not have come to it.
const askingTime = 2 * time.Minute

// ErrTooManyAsked reports an order that isn't put before the owner yet, since they are asked
// to approve MaxAsked older ones of its fief.
var ErrTooManyAsked = errors.New("the owner is asked about as many orders of the fief as they are at once")

// checkRoom fails with ErrTooManyAsked unless the intent id is among the first MaxAsked of
// those of its fief that wait for an approval. open are the fief's open intents, oldest first.
// Whatever else waits is asked for as the ones before it are decided.
func checkRoom(open []Placed, id execution.IntentID) error {
	if at := slices.Index(asked(open), id); at < 0 || at >= MaxAsked {
		return ErrTooManyAsked
	}
	return nil
}

// NotAsked returns the fiefs with an order that waits for the owner's approval and that the
// owner isn't asked about, though it was sent a while ago: whatever kept it from them, they
// have to hear of it. That is a fief with more orders than MaxAsked, or one whose orders the
// approvals had no room for, whose market's close nobody knew, or for which the asking failed.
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
	open, err := a.requests.OrdersAsked(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the orders the owner is asked about: %w", err)
	}
	var out []fiefs.ID
	for i := range all {
		w := &all[i]
		if !w.overdue(at) || open(w.Intent) || slices.Contains(out, w.Fief) {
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
