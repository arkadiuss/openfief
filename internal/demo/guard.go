package demo

import (
	"errors"
	"fmt"
)

// ErrNotDemoDatabase reports a database that holds data but no demo marker:
// it may be a real portfolio, so the demo loader must not touch it.
var ErrNotDemoDatabase = errors.New("refusing to load the demo dataset: the database holds data and is not marked as a demo database")

// DatabaseState is what the demo loader finds in a database before it
// writes anything.
type DatabaseState struct {
	// Marked reports the demo marker: a row demo = true in the demo schema,
	// which only the demo loader writes.
	Marked bool
	// Rows counts the rows of ledger and valuation data: sleeves, accounts,
	// transactions and valuation inputs.
	Rows int64
	// Version is the Version a marked database was loaded with, as the marker
	// records it; empty when the marker doesn't say.
	Version string
	// Incomplete reports that the marker says a load of the dataset began and
	// didn't end. A marker that says nothing of it, as one from before it
	// recorded that, is of a complete load.
	Incomplete bool
	// HistoryComplete reports that the marker says the agent's history was
	// played to its end.
	HistoryComplete bool
}

// LoadAction is what the demo loader does with a database.
type LoadAction int

// The load actions. The zero action is not an action.
const (
	// LoadFresh marks an empty database as a demo database and loads the
	// dataset into it.
	LoadFresh LoadAction = iota + 1
	// LoadAgain loads the dataset into a demo database as it is: every
	// import is idempotent, so loading the same day's dataset again changes
	// nothing, and the ledger refuses one that would re-seed an account.
	LoadAgain
	// ResetAndLoad empties a demo database and loads the dataset.
	ResetAndLoad
)

// String returns the action's name, such as "load-fresh".
func (a LoadAction) String() string {
	switch a {
	case LoadFresh:
		return "load-fresh"
	case LoadAgain:
		return "load-again"
	case ResetAndLoad:
		return "reset-and-load"
	}
	return fmt.Sprintf("LoadAction(%d)", int(a))
}

// LoadRequest is what the demo loader was started to do.
type LoadRequest struct {
	// Reset empties a demo database first, whatever it holds.
	Reset bool
	// Version is the loader's Version.
	Version string
	// History says that the agent's history is played after the load.
	History bool
}

// DecideLoad decides what the demo loader may do for r with a database in
// state st. It is the guard that keeps the loader away from real data: a
// database with ledger or valuation data and no demo marker is refused,
// with or without reset. Only a marked demo database is ever reset: when
// asked to, when it holds another version's data, which is loaded again
// rather than migrated (D-161), when an earlier load of it broke off, or when a
// history is to follow that isn't complete: that starts from a fresh load alone
// (D-300). An empty database is loaded fresh.
func DecideLoad(st DatabaseState, r LoadRequest) (LoadAction, error) {
	switch {
	case st.Marked && (r.Reset || st.Version != r.Version || st.Incomplete || (r.History && !st.HistoryComplete)):
		return ResetAndLoad, nil
	case st.Marked:
		return LoadAgain, nil
	case st.Rows == 0:
		return LoadFresh, nil
	}
	return 0, fmt.Errorf("%w (%d rows of ledger and valuation data)", ErrNotDemoDatabase, st.Rows)
}
