package app

import (
	"context"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// SuspendedFief is a fief that is suspended now, by its state alone: what else of its
// rows can't be read doesn't matter.
type SuspendedFief struct {
	Owned

	Account ledger.AccountID
	Why     fiefs.Suspension
	// Reapproved is when the owner last made it active again, zero for never. A fief
	// suspended again for the same cause differs in it.
	Reapproved time.Time
}

// AccountInUse is an account that fiefs name, also those that are over: what was left open or
// differs there outlives them. Trades says that one of them is active in a mode that sends
// orders to the broker.
type AccountInUse struct {
	Account ledger.AccountID
	Trades  bool
}

// NeedsOwner lists what of the fiefs stopped, for the owner to be told.
type NeedsOwner interface {
	// SuspendedFiefs returns every suspended fief, in the order of their IDs.
	SuspendedFiefs(ctx context.Context) ([]SuspendedFief, error)
	// AccountsInUse returns the accounts, in the order of their IDs.
	AccountsInUse(ctx context.Context) ([]AccountInUse, error)
	// UnvaluedFiefs returns the fiefs that aren't over and had a flow at or before the time
	// that still has no value (FlowStore.UnvaluedFlows), in the order of their IDs.
	UnvaluedFiefs(ctx context.Context, before time.Time) ([]UnvaluedFief, error)
	// AnyIn reports whether a fief is in one of the states.
	AnyIn(ctx context.Context, states ...fiefs.State) (bool, error)
}

// UnvaluedFief is a fief with a flow that moved money and has no value yet, so its peak isn't
// known (Record.Unvalued): since when, by the first of them.
type UnvaluedFief struct {
	Account ledger.AccountID
	Fief    fiefs.ID
	Since   time.Time
}

// Reaches says whether a kill of the scope is one over the fief.
func (s Scope) Reaches(o *Owned) bool {
	return (s.Agent == "" || s.Agent == o.Agent) && (s.Sleeve == "" || s.Sleeve == o.Sleeve)
}
