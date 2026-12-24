package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/orchestration"
)

// ErrCallRefused is what an agent gets for a call it may not make any more.
var ErrCallRefused = errors.New("the agent's call is refused")

// Call makes a call for the agent that runs in the wake, to a model, to a tool or with an
// intent: whatever serves an agent's calls makes each one through it. It refuses the call
// with ErrCallRefused once the wake is over, its time is up or it is being stopped, and
// from the moment a kill stands over the agent (D-275) or agents are switched off (D-212),
// however long stopping the agent takes. That is asked before the call and again after, so
// one that was on its way when the kill came gives the agent nothing. What the call did
// outside by then is done; an intent that was stored is released by the kill itself.
//
// While that isn't known the call fails with ErrNotKnown. A suspended fief's agent may
// call: the gateway refuses its intents.
func (s *Wakes) Call(ctx context.Context, id WakeID, call func(ctx context.Context) error) error {
	if err := s.mayCall(ctx, id); err != nil {
		return err
	}
	callErr := call(ctx)
	if err := s.mayCall(ctx, id); err != nil {
		return err
	}
	return callErr
}

// mayCall fails unless the agent of the wake may make a call now.
func (s *Wakes) mayCall(ctx context.Context, id WakeID) error {
	w, err := s.Store.Wake(ctx, id)
	if err != nil {
		return fmt.Errorf("an agent's call: %w", err)
	}
	if w.State != orchestration.WakeRunning || !w.StopSince.IsZero() || !s.Now().Before(w.Started.Add(s.Limits.Run)) {
		return fmt.Errorf("%w: its wake is over", ErrCallRefused)
	}
	_, authority, unknown := s.authority(ctx, w.Fief)
	block := authority.Readiness()
	if block == orchestration.BlockUnknown {
		return fmt.Errorf("an agent's call: %w", errors.Join(ErrNotKnown, unknown))
	}
	if block.StopsRunning() {
		return fmt.Errorf("%w: %s", ErrCallRefused, block)
	}
	return nil
}
