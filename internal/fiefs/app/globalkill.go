package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

var (
	// ErrGlobalKill reports a change that would give a fief authority, an
	// activation, a reservation or an order, while a global kill stands (D-245).
	ErrGlobalKill = errors.New("a global kill stands")
	// ErrFiefActive reports a global kill that can't be cleared yet, since a fief
	// is still active: the kill didn't reach it, and is to be repeated.
	ErrFiefActive = errors.New("a fief is still active under the global kill")
)

// GlobalKill is a change of the global kill: it stands, or the owner cleared it
// on Approval.
type GlobalKill struct {
	Stands   bool
	Approval fiefs.Approval
	At       time.Time
}

// GlobalKills keeps whether a global kill stands. It is what a fief activated
// while everything is killed can't escape: the change reads it under a lock the
// kill has to wait for, so either the kill finds the fief active or the fief
// finds the kill.
type GlobalKills interface {
	// GlobalKillStands says whether a global kill stands, and holds the answer
	// until the transaction ends. Many hold it at once. It is asked after a
	// sleeve's lock and before any fief's.
	GlobalKillStands(ctx context.Context) (bool, error)
	// SetGlobalKill stores a change of the global kill once nobody holds the
	// answer any more, and says whether it changed: false when it is as g says
	// already. Clearing fails with ErrFiefActive while a fief is active.
	SetGlobalKill(ctx context.Context, g *GlobalKill) (bool, error)
}

// CheckActivation returns ErrGlobalKill when next is active, was wasn't, and a
// global kill stands.
func CheckActivation(stands bool, was, next *fiefs.Fief) error {
	if stands && next.State == fiefs.StateActive && was.State != fiefs.StateActive {
		return fmt.Errorf("activating the fief: %w", ErrGlobalKill)
	}
	return nil
}
