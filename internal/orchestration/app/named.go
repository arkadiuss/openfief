package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// Named returns the wake that the agent of the fief calls by the name. It fails with
// ErrUnknownWake alike for a name that no wake has and for the wake of another fief, so that
// the answer tells an agent nothing of the others.
func (s *Wakes) Named(ctx context.Context, fief fiefs.ID, name WakeName) (Wake, error) {
	w, err := s.Store.NamedWake(ctx, fief, name)
	if err != nil {
		return Wake{}, fmt.Errorf("the wake an agent names: %w", err)
	}
	return w, nil
}
