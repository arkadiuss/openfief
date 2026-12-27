package app

import (
	"context"
	"fmt"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// Named returns the wake that the agent calls by the name. It fails with
// ErrUnknownWake alike for a name that no wake has and for the wake of another agent, so that
// the answer tells an agent nothing of the others.
func (s *Wakes) Named(ctx context.Context, agent fiefsapp.AgentID, name WakeName) (Wake, error) {
	w, err := s.Store.NamedWake(ctx, agent, name)
	if err != nil {
		return Wake{}, fmt.Errorf("the wake an agent names: %w", err)
	}
	return w, nil
}
