package main

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// watchEvery is how long the drawdown watch waits after each round. A round asks for no
// price but the stored ones, so it follows every reason to check a limit, a fill, a close and
// an acknowledged price, within a minute and needs to be told of none.
const watchEvery = time.Minute

// uncheckedAfter is for how long a fief may fail to be checked before the owner is told: the
// database may be back at once.
const uncheckedAfter = 15 * time.Minute

// watchedFiefs are the fiefs a watch looks at: *fiefspg.Store.
type watchedFiefs interface {
	// Followable returns the fiefs that are active or suspended.
	Followable(ctx context.Context) ([]fiefs.ID, error)
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// limitCheck checks one fief against its drawdown limit: *executionapp.Drawdowns.
type limitCheck interface {
	Check(ctx context.Context, fief fiefs.ID) (executionapp.Drawdown, error)
}

// drawdownWatch checks every open fief against its drawdown limit, again and again, which
// suspends one at its limit and gives each flow of cash its value (D-246, D-272). It keeps
// what the last check of each found for the attention checks: that a fief is suspended, or
// has a flow without a value, they read from what is stored. Every core has a watch of its
// own, and two that check the same fief change nothing twice.
type drawdownWatch struct {
	fiefs  watchedFiefs
	limits limitCheck
	now    func() time.Time
	log    *slog.Logger

	mu sync.Mutex
	// seen are the open fiefs of the last round, nil before one was listed.
	seen map[fiefs.ID]*watched
}

// watched is what the checks of a fief came to.
type watched struct {
	account ledger.AccountID
	// found is what the last check that worked found, if any did.
	found *executionapp.Drawdown
	// failing is since when no check works, zero while they do.
	failing time.Time
}

// run makes a round at once and then every watchEvery, until ctx ends.
func (w *drawdownWatch) run(ctx context.Context) {
	tick := time.NewTicker(watchEvery)
	defer tick.Stop()
	for ctx.Err() == nil {
		w.round(ctx)
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
}

// round checks every open fief once. One that can't be checked keeps no other from it.
func (w *drawdownWatch) round(ctx context.Context) {
	open, err := w.fiefs.Followable(ctx)
	if err != nil {
		w.warn(ctx, "the fiefs whose drawdown limit is to be checked couldn't be listed", "", err)
		return
	}
	once := fiefsapp.ReadingClosesOnce(ctx)
	next := make(map[fiefs.ID]*watched, len(open))
	for _, id := range open {
		next[id] = w.look(once, id)
	}
	if ctx.Err() != nil {
		return // what failed did so because the core stops
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.seen = next
}

// look checks one fief.
func (w *drawdownWatch) look(ctx context.Context, id fiefs.ID) *watched {
	w.mu.Lock()
	out := &watched{}
	if before := w.seen[id]; before != nil {
		*out = *before
	}
	w.mu.Unlock()
	account, _, err := w.fiefs.Account(ctx, id)
	var found executionapp.Drawdown
	if err == nil {
		out.account = account
		found, err = w.limits.Check(ctx, id)
	}
	if err != nil {
		w.warn(ctx, "a fief's drawdown limit couldn't be checked; it is tried again", id, err)
		if out.failing.IsZero() {
			out.failing = w.now()
		}
		return out
	}
	out.found, out.failing = &found, time.Time{}
	return out
}

// warn logs a failure by its kind only: its text may name an instrument or an amount (GR-12).
func (w *drawdownWatch) warn(ctx context.Context, what string, id fiefs.ID, err error) {
	if ctx.Err() != nil {
		return
	}
	w.log.LogAttrs(ctx, slog.LevelWarn, what, slog.String("fief", string(id)),
		slog.String("why", kernel.LogSafe(err, executionapp.ErrUnavailable, fiefsapp.ErrBusy, context.DeadlineExceeded)))
}

// errNotWatched reports a watch that hasn't been round yet, or isn't there, so that nothing is taken for well.
var errNotWatched = fmt.Errorf("%w: the fiefs' drawdown limits weren't looked at yet", attentionapp.ErrUndecided)

// each calls say with every open fief as it was last seen. It fails while there is one that
// no check worked for since the core started and that isn't failing for long: what an earlier
// core found of it still stands.
func (w *drawdownWatch) each(say func(id fiefs.ID, s *watched)) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.seen == nil {
		return errNotWatched
	}
	for id, s := range w.seen {
		if s.found == nil && !w.unchecked(s) {
			return fmt.Errorf("%w: %s", errNotWatched, id)
		}
	}
	for id, s := range w.seen {
		say(id, s)
	}
	return nil
}

// unchecked says whether the fief's checks have failed for longer than uncheckedAfter.
func (w *drawdownWatch) unchecked(s *watched) bool {
	return !s.failing.IsZero() && w.now().Sub(s.failing) >= uncheckedAfter
}

// unwatched returns the fiefs that trade with their limit checked against nothing. One whose
// swept gain has no value is left out: that has an item of its own (UnvaluedFiefs).
func (w *drawdownWatch) unwatched() ([]attentionapp.UnwatchedFief, error) {
	var out []attentionapp.UnwatchedFief
	err := w.each(func(id fiefs.ID, s *watched) {
		switch {
		case w.unchecked(s):
			out = append(out, attentionapp.UnwatchedFief{Account: s.account, Fief: string(id)})
		case s.found.Unwatched() && s.found.Unvalued == nil:
			out = append(out, attentionapp.UnwatchedFief{
				Account: s.account, Fief: string(id), Why: string(s.found.Unknown.Why), Symbol: s.found.Unknown.Instrument.Symbol,
			})
		}
	})
	return out, err
}

// unjudged returns the gaps in the days that the fiefs' limits were judged on, one for the
// days that follow each other: an outage of a week is one thing to tell the owner of.
func (w *drawdownWatch) unjudged() ([]attentionapp.UnjudgedDays, error) {
	var out []attentionapp.UnjudgedDays
	err := w.each(func(id fiefs.ID, s *watched) {
		if s.found == nil {
			return
		}
		var last kernel.Date
		for i, m := range s.found.Unjudged() {
			if i == 0 || m.Day != last.AddDays(1) {
				out = append(out, attentionapp.UnjudgedDays{
					Account: s.account, Fief: string(id), From: m.Day, Why: string(m.Why.Why), Symbol: m.Why.Instrument.Symbol,
				})
			}
			last = m.Day
		}
	})
	return out, err
}
