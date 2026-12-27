package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/orchestration"
)

// ErrCallRefused is what an agent gets for a call it may not make any more.
var ErrCallRefused = errors.New("the agent's call is refused")

// CallRefusedError is an ErrCallRefused that says why.
type CallRefusedError struct {
	// Block is what is in the way of the agent, or what its wake was stopped for, and BlockNone
	// when the wake is just over.
	Block orchestration.Block
}

func (e *CallRefusedError) Error() string {
	if e.Block == orchestration.BlockNone {
		return ErrCallRefused.Error() + ": its wake is over"
	}
	return ErrCallRefused.Error() + ": " + string(e.Block)
}

// Unwrap returns ErrCallRefused.
func (*CallRefusedError) Unwrap() error { return ErrCallRefused }

// Call makes a call for the agent that runs in the wake, to a model, to a tool or with an
// intent: whatever serves an agent's calls makes each one through it. It refuses the call
// with ErrCallRefused, which says why (CallRefusedError), once the wake is over, its time is up or it is being stopped, and
// from the moment a kill stands over the agent (D-275), agents are switched off (D-212) or
// the fief isn't active any more (D-239), however long stopping the agent takes. That is asked before the call and again after, so
// one that was on its way when the kill came gives the agent nothing. What the call did
// outside by then is done, and a kill the owner has cleared since still refuses it; an intent that was stored is released by the kill itself.
//
// While that isn't known the call fails with ErrNotKnown. A suspension stops no
// agent that runs, but refuses each of its calls, a read too.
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
		return &CallRefusedError{Block: cmp.Or(w.StopFor.Block, w.Block)}
	}
	_, authority, unknown := s.authority(ctx, w.Fief)
	block := authority.Readiness()
	if block == orchestration.BlockUnknown {
		return fmt.Errorf("an agent's call: %w", errors.Join(ErrNotKnown, unknown))
	}
	if block != orchestration.BlockNone {
		return &CallRefusedError{Block: block}
	}
	return s.killedSince(ctx, &w)
}

// killedSince fails with ErrCallRefused when a kill came after the wake started, though it
// may stand no more: its event waits until a look has the wake stopped for it.
func (s *Wakes) killedSince(ctx context.Context, w *Wake) error {
	events, err := s.Store.Untaken(ctx, w.Fief)
	if err != nil {
		return fmt.Errorf("an agent's call: %w", err)
	}
	if slices.ContainsFunc(events, waitingKill) {
		return &CallRefusedError{Block: orchestration.BlockKill}
	}
	return nil
}

// waitingKill says whether the event is a kill that no look has dealt with.
func waitingKill(e StoredEvent) bool { return e.Event.Kind == orchestration.EventKill && !e.Held }
