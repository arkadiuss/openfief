package app

import (
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrManualNotServed reports the mode manual in a core where nobody can mark an order as placed and
// no import brings its fill (D-291): the agent's orders would hold the fief's lease and end unfilled.
var ErrManualNotServed error = &kernel.RefusalError{
	Text: "this core doesn't serve manual mode",
	Public: "This version of OpenFief can't run a fief in manual mode yet, in which you place the orders yourself. " +
		"Choose draft-only instead.",
}

// WithManualOrders returns s allowing manual mode, for a core that serves the orders the owner places
// by hand (internal/execution/app.HandOrders). Without it no fief gets that mode.
func (s *Fiefs) WithManualOrders() *Fiefs {
	out := *s
	out.manual = true
	return &out
}

// ServesMode fails with ErrManualNotServed for manual in a core that doesn't serve it. Whoever offers
// the owner modes asks it first, and it is asked again whenever a fief gets a mode. A fief that has
// the mode already keeps it, and can leave it.
func (s *Fiefs) ServesMode(mode fiefs.Mode) error {
	if mode == fiefs.ModeManual && !s.manual {
		return ErrManualNotServed
	}
	return nil
}
