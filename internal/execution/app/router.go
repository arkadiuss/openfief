package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// How long an intent that couldn't be routed waits before it is tried again: firstPause,
// then twice as long each time, up to longestPause.
const (
	firstPause   = 10 * time.Second
	longestPause = 5 * time.Minute
)

// Router brings the intents that need no approval to the gateway: it routes each at once
// when it is submitted (Submit), and tries again those left reserved because the process
// died or the rules couldn't be read (RouteWaiting). Several replicas may do both: the
// fief's lock lets one route an intent.
type Router struct {
	ledger *BudgetLedger
	// failed is told the fief of an intent that was submitted and not routed. It isn't told the
	// intent's ID, which the agent chose: what is logged of it could be anything.
	failed func(ctx context.Context, fief fiefs.ID, err error)

	mu sync.Mutex
	// pauses are those of the intents a round couldn't route.
	pauses map[execution.IntentID]pause
}

// pause is how long an intent waits after its last try, and until when.
type pause struct {
	long  time.Duration
	until time.Time
}

// NewRouter returns a router of l's intents. failed is told why an intent wasn't routed when
// it was submitted; it stays reserved and RouteWaiting tries it again.
func NewRouter(l *BudgetLedger, failed func(ctx context.Context, fief fiefs.ID, err error)) *Router {
	return &Router{ledger: l, failed: failed, pauses: map[execution.IntentID]pause{}}
}

// Submit is BudgetLedger.Submit, and routes the intent at once if it is reserved. It returns
// the intent as it is after that. That it couldn't be routed is no error, since the intent
// is taken by then and an agent that sent it again would only be told so.
func (r *Router) Submit(ctx context.Context, s *Submission) (execution.Intent, error) {
	i, err := r.ledger.Submit(ctx, s)
	if err != nil || i.State != execution.StateReserved {
		return i, err
	}
	now, err := r.settle(ctx, i.ID, r.ledger.Route)
	if err != nil {
		r.failed(ctx, s.Request.Fief, err)
		return i, nil
	}
	return now, nil
}

// RouteWaiting goes once over the intents that hold a reservation and are no order yet,
// oldest first. It routes those reserved, and ends those past their own expiry or their
// fief's scope's, and those of an agent that is gone or another one by now, also when they await
// the owner. One that fails is left as it is, waits longer each time before a round
// tries it again, and holds up no other, but a fief that is busy is left for the next round.
// The error has every failure of the round. An intent past its end that only the owner's answer
// ends (ErrHeldForOwner) is none.
func (r *Router) RouteWaiting(ctx context.Context) error {
	waiting, err := r.ledger.Waiting(ctx)
	if err != nil {
		return err
	}
	at, err := r.ledger.now(ctx)
	if err != nil {
		return err
	}
	var (
		failures []error
		busy     = map[fiefs.ID]bool{}
	)
	due := r.due(waiting, at)
	gone := r.ledger.goneSenders(ctx, due)
	for _, w := range due {
		do := r.step(w, at, gone)
		if do == nil || busy[w.Fief] {
			continue
		}
		_, err := r.settle(ctx, w.Intent, do)
		if ctx.Err() != nil {
			return fmt.Errorf("routing the waiting intents: %w", ctx.Err())
		}
		busy[w.Fief] = errors.Is(err, fiefsapp.ErrBusy)
		r.tried(w.Intent, at, err)
		if err != nil && !errors.Is(err, ErrHeldForOwner) {
			failures = append(failures, fmt.Errorf("intent %s: %w", w.Intent, err))
		}
	}
	return errors.Join(failures...)
}

// intentStep moves one intent on: BudgetLedger.Route, BudgetLedger.Expire or
// BudgetLedger.EndReplaced.
type intentStep func(ctx context.Context, id execution.IntentID) (Outcome, error)

// step returns what is to be done with w at the time at, nil for nothing. gone are the installs of
// agents that are gone (goneSenders), which sent no sale of the owner's.
func (r *Router) step(w *Waiting, at time.Time, gone map[sender]bool) intentStep {
	switch {
	case gone[sender{fief: w.Fief, install: w.Install}]:
		return r.ledger.EndReplaced
	case over(w.ExpiresAt, at), over(w.ScopeEndsAt, at):
		return r.ledger.Expire
	case w.State == execution.StateReserved:
		return r.ledger.Route
	}
	return nil
}

// over reports whether the end has passed at the time at. The zero time is no end.
func over(end, at time.Time) bool { return !end.IsZero() && !at.Before(end) }

// settle does the step and returns the intent as it is then. A step that fails since the
// intent has moved on, as when another replica did it first, is no error.
func (r *Router) settle(ctx context.Context, id execution.IntentID, do intentStep) (execution.Intent, error) {
	_, failed := do(ctx, id)
	p, err := r.ledger.store.Intent(ctx, id)
	if err != nil {
		return execution.Intent{}, errors.Join(failed, fmt.Errorf("reading the intent: %w", err))
	}
	if s := p.Intent.State; failed != nil && (s == execution.StateReserved || s == execution.StateAwaitingApproval) {
		return execution.Intent{}, failed
	}
	return p.Intent, nil
}

// due returns those of waiting whose pause is over, and forgets the pauses of intents that
// wait no more.
func (r *Router) due(waiting []Waiting, at time.Time) []*Waiting {
	r.mu.Lock()
	defer r.mu.Unlock()
	still := make(map[execution.IntentID]pause, len(r.pauses))
	var out []*Waiting
	for i := range waiting {
		w := &waiting[i]
		p, paused := r.pauses[w.Intent]
		if paused {
			still[w.Intent] = p
		}
		if !paused || !at.Before(p.until) {
			out = append(out, w)
		}
	}
	r.pauses = still
	return out
}

// tried sets the pause of an intent that a round tried at the time at.
func (r *Router) tried(id execution.IntentID, at time.Time, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		delete(r.pauses, id)
		return
	}
	before := r.pauses[id].long
	long := min(max(before+before, firstPause), longestPause)
	r.pauses[id] = pause{long: long, until: at.Add(long)}
}
