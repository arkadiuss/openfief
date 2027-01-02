package app

import (
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// StuckFief is a fief whose agent's waiting intents nothing can route or end, and how many
// they are.
type StuckFief struct {
	Account ledger.AccountID
	Fief    fiefs.ID
	Intents int
}

// SeenStuck is a stuck fief, since the first round of a driver that saw it so.
type SeenStuck struct {
	StuckFief

	Since time.Time
}

// Unendable counts by fief the agents' waiting intents that nothing can end: those with no
// time their scope ends at, which only a fief whose rules can't be read leaves (Waiting).
func Unendable(waiting []Waiting) map[fiefs.ID]int {
	out := map[fiefs.ID]int{}
	for i := range waiting {
		if w := &waiting[i]; w.Origin == execution.OriginAgent && w.ScopeEndsAt.IsZero() {
			out[w.Fief]++
		}
	}
	return out
}

// KeepStuck returns what a driver keeps of a round at the time now that found these: each since
// the round that first saw it stuck, and none of those of before that aren't any more.
func KeepStuck(before map[fiefs.ID]SeenStuck, found []StuckFief, now time.Time) map[fiefs.ID]SeenStuck {
	next := make(map[fiefs.ID]SeenStuck, len(found))
	for _, s := range found {
		since := now
		if was, there := before[s.Fief]; there {
			since = was.Since
		}
		next[s.Fief] = SeenStuck{StuckFief: s, Since: since}
	}
	return next
}

// NotDrivenError reports that a driver can't say yet which fiefs are stuck: it hasn't been round,
// when Fief is empty, or one is stuck for less than UncheckedAfter, so that what an earlier core
// found of it still stands.
type NotDrivenError struct{ Fief fiefs.ID }

func (e *NotDrivenError) Error() string {
	return fmt.Sprintf("the intents of fief %q weren't looked at for long enough yet", string(e.Fief))
}

// StuckLong returns the fiefs that a driver saw stuck, once each is for UncheckedAfter or
// longer: rules that can't be read for a moment are nothing to tell the owner of. It fails with a
// NotDrivenError before that, and while seen is nil, as before a first round.
func StuckLong(seen map[fiefs.ID]SeenStuck, now time.Time) ([]StuckFief, error) {
	if seen == nil {
		return nil, &NotDrivenError{}
	}
	out := make([]StuckFief, 0, len(seen))
	for _, s := range seen {
		if now.Sub(s.Since) < UncheckedAfter {
			return nil, &NotDrivenError{Fief: s.Fief}
		}
		out = append(out, s.StuckFief)
	}
	return out, nil
}

// OrdersLeftOpen counts the orders that may be open at their brokers.
func OrdersLeftOpen(open []OpenAt) int {
	n := 0
	for _, o := range open {
		n += o.Orders
	}
	return n
}
