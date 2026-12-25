package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// unnamedIntents takes intents and warns, in the core's own log, of one for an instrument on
// its fief's list that isn't taken because the owner's market data has another symbol for its
// ISIN, or none (execution.Request.CheckInstrument). Such an intent leaves no row, so nothing
// else says why the fief buys nothing. The line has the fief's ID and which of the two it is:
// no ISIN, which no log line may have (GR-12), and nothing the agent wrote. Nothing in serve
// makes one yet (docs/concepts/fiefs.md, "Not built yet").
type unnamedIntents struct {
	next intentTaker
	log  *slog.Logger
}

var _ intentTaker = (*unnamedIntents)(nil)

// Submit takes the intent, and warns when it isn't taken for its instrument's name.
func (u *unnamedIntents) Submit(ctx context.Context, s *executionapp.Submission) (execution.Intent, error) {
	i, err := u.next.Submit(ctx, s)
	if errors.Is(err, execution.ErrOtherSymbol) || errors.Is(err, execution.ErrNoSymbol) {
		u.log.LogAttrs(ctx, slog.LevelWarn, "an intent for a listed instrument was refused, since the market data doesn't have its symbol",
			slog.String("fief", string(s.Request.Fief)), slog.String("why", kernel.LogSafe(err, execution.ErrOtherSymbol, execution.ErrNoSymbol)))
	}
	return i, err //nolint:wrapcheck // it only warns
}
