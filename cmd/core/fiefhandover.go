package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// handOverEvery is how long the hand-over waits after each round.
const handOverEvery = 5 * time.Second

// revokedFiefs lists the revoked fiefs that still hold what they held.
type revokedFiefs interface {
	Revoked(ctx context.Context) ([]fiefs.ID, error)
}

var _ revokedFiefs = (*fiefspg.Store)(nil)

// handsOver passes a revoked fief's holdings to the owner once its orders are done.
type handsOver interface {
	HandOver(ctx context.Context, fief fiefs.ID) (fiefs.Holdings, error)
}

var _ handsOver = (*executionapp.BudgetLedger)(nil)

// fiefHandOver passes what the revoked fiefs hold to the owner, outside any fief, as soon as the
// broker has confirmed all their orders done (D-239). Until then it asks again at every round.
type fiefHandOver struct {
	revoked revokedFiefs
	ledger  handsOver
	log     *quietFailures
}

// run makes a round at once and then every handOverEvery, until ctx ends.
func (h *fiefHandOver) run(ctx context.Context) { roundsOf(ctx, handOverEvery, h.round) }

// round goes over the revoked fiefs once, so one that can't be handed over keeps no other.
func (h *fiefHandOver) round(ctx context.Context) {
	waiting, err := h.revoked.Revoked(ctx)
	if err != nil {
		if ctx.Err() == nil {
			h.log.failed(ctx, "the revoked fiefs couldn't be listed", err)
		}
		return
	}
	for _, id := range waiting {
		h.handOver(ctx, id)
	}
}

// handOver hands the fief's holdings over, or says why not. An order that isn't done yet, or a
// kept fill, is no failure: the owner sees either on the fief's page.
func (h *fiefHandOver) handOver(ctx context.Context, id fiefs.ID) {
	_, err := h.ledger.HandOver(ctx, id)
	switch {
	case err == nil:
		h.log.log.LogAttrs(ctx, slog.LevelInfo, "a revoked fief handed over what it held", slog.String("fief", string(id)))
	case ctx.Err() != nil, errors.Is(err, fiefs.ErrNotSettled), errors.Is(err, fiefsapp.ErrFillKept):
	default:
		why := kernel.LogSafe(err, fiefsapp.ErrCorrupt, fiefsapp.ErrBusy, context.DeadlineExceeded)
		h.log.say(ctx, "a revoked fief couldn't hand over what it holds; it is tried again", string(id)+"/"+why, slog.String("fief", string(id)), slog.String("why", why))
	}
}
