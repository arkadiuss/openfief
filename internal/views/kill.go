package views

import (
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// KillScopeKind is a kind of what a kill stops (D-245), as the fiefs context names it.
type KillScopeKind string

// The kinds, a closed set.
const (
	KillGlobal KillScopeKind = "global"
	KillSleeve KillScopeKind = "sleeve"
	KillAgent  KillScopeKind = "agent"
)

// ErrInvalidKillScope reports a scope of none of the kinds, or one that doesn't name just what its
// kind has.
var ErrInvalidKillScope error = &kernel.RefusalError{
	Text:   "a kill is of one agent, of one sleeve or of everything",
	Public: "This names nothing that can be killed, so nothing was done. A kill is of one agent, of one sleeve or of everything.",
}

// KillScope is what a kill stops: one agent, the agents of one sleeve, or with no ID all of them.
type KillScope struct {
	Kind KillScopeKind
	ID   string
}

// Validate returns nil, or ErrInvalidKillScope.
func (s KillScope) Validate() error {
	switch s.Kind {
	case KillGlobal:
		if s.ID == "" {
			return nil
		}
	case KillSleeve, KillAgent:
		// No store keeps a name with a NUL.
		if s.ID != "" && !strings.ContainsRune(s.ID, 0) {
			return nil
		}
	}
	return ErrInvalidKillScope
}

// StandingKill is a kill the owner hasn't cleared (D-275). SleeveName is empty for a sleeve that is
// gone. Until it is Finished the core goes on with it.
type StandingKill struct {
	ID         int64
	Scope      KillScope
	SleeveName string
	At         time.Time
	Finished   bool
}

// KillOrders are how many of a fief's orders may still be filled: Open its agent's and OwnSales the
// owner's, which a kill leaves. Unknown says that they can't all be read.
type KillOrders struct {
	Open, OwnSales int
	Unknown        bool
}

// KillFief is a fief as a kill would find it. Connected says that its account has a trading
// connection, so that the kill cancels at the broker.
type KillFief struct {
	ID, Agent, Sleeve, SleeveName, State string

	Orders    KillOrders
	Connected bool
}

// KillPreview is what a kill would stop now. Trading says whether the core trades.
type KillPreview struct {
	Fiefs      []KillFief
	SleeveName string
	Trading    bool
}

// KillOutcome is what came of a kill.
type KillOutcome string

// The outcomes, a closed set.
const (
	// KillDone stands, with everything stopped.
	KillDone KillOutcome = "done"
	// KillUnfinished stands, and the core goes on with what isn't stopped yet.
	KillUnfinished KillOutcome = "unfinished"
	// KillNotRecorded doesn't stand: the owner has to kill again.
	KillNotRecorded KillOutcome = "not_recorded"
)

// KilledFief is what a kill did to one fief: State is what it is in now, empty when it couldn't be
// stopped yet.
type KilledFief struct {
	ID, State string

	Orders KillOrders
}

// KillResult is what a kill did.
type KillResult struct {
	Outcome KillOutcome
	Scope   KillScope
	// ID is the newest kill that stands in the scope, 0 when that isn't known.
	ID    int64
	Fiefs []KilledFief
	// OtherOwnSales are the owner's sales only the broker listed, of fiefs nobody knows.
	OtherOwnSales int
	Trading       bool
}
