// Package jobs runs what the execution context does again and again, such as checking the
// fiefs against their drawdown limits (docs/DESIGN.md D-246). A round's findings it keeps for
// those who ask; what is made of them is decided in package app.
package jobs

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// WatchEvery is how long the drawdown watch waits after each round. A round asks for no
// price but the stored ones, so it follows every reason to check a limit, a fill, a close and
// an acknowledged price, within a minute and needs to be told of none.
const WatchEvery = time.Minute

// WatchedFiefs are the fiefs a watch looks at.
type WatchedFiefs interface {
	// Followable returns the fiefs that are active or suspended.
	Followable(ctx context.Context) ([]fiefs.ID, error)
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// LimitCheck checks one fief against its drawdown limit: *app.Drawdowns.
type LimitCheck interface {
	Check(ctx context.Context, fief fiefs.ID) (app.Drawdown, error)
}

// DrawdownWatch checks every open fief against its drawdown limit, again and again, which
// suspends one at its limit and gives each flow of cash its value (D-246, D-272). It keeps
// what the last check of each found for the attention checks: that a fief is suspended, or
// has a flow without a value, they read from what is stored. Every core has a watch of its
// own, and two that check the same fief change nothing twice.
type DrawdownWatch struct {
	fiefs  WatchedFiefs
	limits LimitCheck
	now    func() time.Time
	log    *slog.Logger

	mu sync.Mutex
	// seen are the open fiefs of the last round, nil before one was listed.
	seen map[fiefs.ID]*app.Watched
}

// NewDrawdownWatch returns the watch of the fiefs' limits.
func NewDrawdownWatch(of WatchedFiefs, limits LimitCheck, now func() time.Time, log *slog.Logger) *DrawdownWatch {
	return &DrawdownWatch{fiefs: of, limits: limits, now: now, log: log}
}

// Run makes a round at once and then every WatchEvery, until ctx ends.
func (w *DrawdownWatch) Run(ctx context.Context) {
	tick := time.NewTicker(WatchEvery)
	defer tick.Stop()
	for ctx.Err() == nil {
		w.Round(ctx)
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
}

// Round checks every open fief once. One that can't be checked keeps no other from it.
func (w *DrawdownWatch) Round(ctx context.Context) {
	open, err := w.fiefs.Followable(ctx)
	if err != nil {
		w.warn(ctx, "the fiefs whose drawdown limit is to be checked couldn't be listed", "", err)
		return
	}
	once := fiefsapp.ReadingClosesOnce(ctx)
	next := make(map[fiefs.ID]*app.Watched, len(open))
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

// Unwatched returns the fiefs that the watch last saw unwatched (app.Unwatched).
func (w *DrawdownWatch) Unwatched() ([]app.UnwatchedFief, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return app.Unwatched(w.seen, w.now()) //nolint:wrapcheck // the caller tells what it can't say
}

// Unjudged returns the days that the watch last saw unjudged (app.Unjudged).
func (w *DrawdownWatch) Unjudged() ([]app.UnjudgedDays, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return app.Unjudged(w.seen, w.now()) //nolint:wrapcheck // as above
}

// look checks one fief.
func (w *DrawdownWatch) look(ctx context.Context, id fiefs.ID) *app.Watched {
	w.mu.Lock()
	out := app.Watched{}
	if before := w.seen[id]; before != nil {
		out = *before
	}
	w.mu.Unlock()
	account, _, err := w.fiefs.Account(ctx, id)
	var found app.Drawdown
	if err == nil {
		out.Account = account
		found, err = w.limits.Check(ctx, id)
	}
	if err != nil {
		w.warn(ctx, "a fief's drawdown limit couldn't be checked; it is tried again", id, err)
		out = out.Failed(w.now())
		return &out
	}
	out = out.Checked(&found)
	return &out
}

// warn logs a failure by its kind only: its text may name an instrument or an amount (GR-12).
func (w *DrawdownWatch) warn(ctx context.Context, what string, id fiefs.ID, err error) {
	if ctx.Err() != nil {
		return
	}
	w.log.LogAttrs(ctx, slog.LevelWarn, what, slog.String("fief", string(id)),
		slog.String("why", kernel.LogSafe(err, app.ErrUnavailable, fiefsapp.ErrBusy, context.DeadlineExceeded)))
}
