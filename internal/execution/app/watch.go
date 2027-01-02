package app

import (
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// UncheckedAfter is for how long a fief may fail to be looked at before the owner is told: the
// database may be back at once.
const UncheckedAfter = 15 * time.Minute

// Watched is what the checks of a fief against its drawdown limit came to, from one round of a
// watch to the next.
type Watched struct {
	Account ledger.AccountID
	// Found is what the last check that worked found, nil if none did.
	Found *Drawdown
	// Failing is since when no check works, zero while they do.
	Failing time.Time
}

// Checked returns w once a check found d.
func (w Watched) Checked(d *Drawdown) Watched {
	w.Found, w.Failing = d, time.Time{}
	return w
}

// Failed returns w once a check failed at the time: what was found before stands, and the fief
// fails since the first check that did.
func (w Watched) Failed(at time.Time) Watched {
	if w.Failing.IsZero() {
		w.Failing = at
	}
	return w
}

// unchecked says whether the fief's checks have failed for UncheckedAfter or longer.
func (w Watched) unchecked(now time.Time) bool {
	return !w.Failing.IsZero() && now.Sub(w.Failing) >= UncheckedAfter
}

// NotWatchedError reports that a watch can't say yet how the limits are: it hasn't been round,
// when Fief is empty, or no check of the fief worked and it isn't failing for long, so that what
// an earlier core found of it still stands.
type NotWatchedError struct{ Fief fiefs.ID }

func (e *NotWatchedError) Error() string {
	return fmt.Sprintf("the drawdown limit of fief %q wasn't looked at yet", string(e.Fief))
}

// UnwatchedFief is a fief that trades with its limit checked against nothing. Why is empty, and
// so is Symbol, when the check itself fails.
type UnwatchedFief struct {
	Account ledger.AccountID
	Fief    fiefs.ID
	Why     fiefs.UnknownWhy
	Symbol  string
}

// UnjudgedDays are days that follow each other on which a fief's limit was judged on nothing,
// from the first, with why that one was.
type UnjudgedDays struct {
	Account ledger.AccountID
	Fief    fiefs.ID
	From    kernel.Date
	Why     fiefs.UnknownWhy
	Symbol  string
}

// unseen fails while seen, nil before a first round, can't say how every fief is.
func unseen(seen map[fiefs.ID]*Watched, now time.Time) error {
	if seen == nil {
		return &NotWatchedError{}
	}
	for id, w := range seen {
		if w.Found == nil && !w.unchecked(now) {
			return &NotWatchedError{Fief: id}
		}
	}
	return nil
}

// Unwatched returns the fiefs that a watch last saw trading with their limit checked against
// nothing. One whose swept gain has no value is left out: that has an item of its own
// (NeedsOwner.UnvaluedFiefs). It fails with a NotWatchedError while the watch can't say.
func Unwatched(seen map[fiefs.ID]*Watched, now time.Time) ([]UnwatchedFief, error) {
	if err := unseen(seen, now); err != nil {
		return nil, err
	}
	var out []UnwatchedFief
	for id, w := range seen {
		switch {
		case w.unchecked(now):
			out = append(out, UnwatchedFief{Account: w.Account, Fief: id})
		case w.Found.Unwatched() && w.Found.Unvalued == nil:
			out = append(out, UnwatchedFief{Account: w.Account, Fief: id, Why: w.Found.Unknown.Why, Symbol: w.Found.Unknown.Instrument.Symbol})
		}
	}
	return out, nil
}

// Unjudged returns the gaps in the days that the limits of the fiefs a watch saw were judged
// on, one for the days that follow each other: an outage of a week is one thing to tell the
// owner of. It fails as Unwatched does.
func Unjudged(seen map[fiefs.ID]*Watched, now time.Time) ([]UnjudgedDays, error) {
	if err := unseen(seen, now); err != nil {
		return nil, err
	}
	var out []UnjudgedDays
	for id, w := range seen {
		if w.Found == nil {
			continue
		}
		var last kernel.Date
		for i, m := range w.Found.Unjudged() {
			if i == 0 || m.Day != last.AddDays(1) {
				out = append(out, UnjudgedDays{Account: w.Account, Fief: id, From: m.Day, Why: m.Why.Why, Symbol: m.Why.Instrument.Symbol})
			}
			last = m.Day
		}
	}
	return out, nil
}
