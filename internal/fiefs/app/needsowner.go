package app

import (
	"context"
	"fmt"
	"slices"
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
	// NotStarted returns the fiefs that were approved at or before the time and aren't active
	// yet, and those that were closed because they never were, in the order of their IDs.
	NotStarted(ctx context.Context, before time.Time) ([]NotStarted, error)
	// FeesPastReserved returns the orders, of fiefs that are over too, with a fill that took
	// more than its reservation held by its fee alone (fiefs.BreachFeePastReservation), in the
	// order of when the first did.
	FeesPastReserved(ctx context.Context) ([]FeesPastReserved, error)
	// FeesPastRule returns such orders whose fee the owner's rule for the account doesn't explain
	// (fiefs.BreachPastFeeRule, D-291).
	FeesPastRule(ctx context.Context) ([]FeesPastReserved, error)
	// AnyIn reports whether a fief is in one of the states.
	AnyIn(ctx context.Context, states ...fiefs.State) (bool, error)
}

// FeesPastReserved is an order of a fief whose fees came to more than was reserved for it, or
// than the owner's fee rule explains: its reservation, whether it is a sale, and the instrument's symbol.
type FeesPastReserved struct {
	Account     ledger.AccountID
	Fief        fiefs.ID
	Reservation fiefs.ReservationID
	Sold        bool
	Symbol      string
}

// UnvaluedFief is a fief with a flow that moved money and has no value yet, so its peak isn't
// known (Record.Unvalued): since when, by the first of them.
type UnvaluedFief struct {
	Account ledger.AccountID
	Fief    fiefs.ID
	Since   time.Time
}

// NotStarted is a fief that the owner approved, last at that time, and that never became active
// on it. Lapsed says that it is closed for that (D-239).
type NotStarted struct {
	Account  ledger.AccountID
	Fief     fiefs.ID
	Approved time.Time
	Lapsed   bool
}

// Until returns the time from which the fief can't become active any more on that approval.
func (n *NotStarted) Until() time.Time { return n.Approved.Add(approvedLasts) }

// Reaches says whether a kill of the scope is one over the fief.
func (s Scope) Reaches(o *Owned) bool {
	return (s.Agent == "" || s.Agent == o.Agent) && (s.Sleeve == "" || s.Sleeve == o.Sleeve)
}

// Suspensions are the records of what is suspended and of the kills.
type Suspensions interface {
	SuspendedFiefs(ctx context.Context) ([]SuspendedFief, error)
	StandingKills(ctx context.Context) ([]StandingKill, error)
}

// SuspendedForOwner returns the suspended fiefs the owner has something to do for. One that a
// kill suspended is left out while a kill over it stands: until the owner clears that, there is
// nothing to do for the fief.
func SuspendedForOwner(ctx context.Context, records Suspensions) ([]SuspendedFief, error) {
	// The fiefs first, so that the kill that suspended one is among those read after it.
	found, err := records.SuspendedFiefs(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the suspended fiefs: %w", err)
	}
	kills, err := records.StandingKills(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	return slices.DeleteFunc(found, func(s SuspendedFief) bool {
		return s.Why == fiefs.SuspensionKill && slices.ContainsFunc(kills, func(k StandingKill) bool { return k.Scope.Reaches(&s.Owned) })
	}), nil
}

// KillPerScope returns one kill for each scope of the standing ones, however often the owner
// asked for it: the first, finished once all of the scope's are.
func KillPerScope(kills []StandingKill) []StandingKill {
	var (
		out []StandingKill
		at  = map[Scope]int{}
	)
	for i := range kills {
		k := &kills[i]
		if n, again := at[k.Scope]; again {
			out[n].Finished = out[n].Finished && k.Finished
			continue
		}
		at[k.Scope] = len(out)
		out = append(out, *k)
	}
	return out
}
