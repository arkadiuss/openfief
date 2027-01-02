package jobs_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
)

type noWakes struct{}

func (noWakes) Tick(context.Context) error                        { return nil }
func (noWakes) Consider(context.Context, fiefs.ID) error          { return nil }
func (noWakes) PriceMoves(context.Context, fiefs.ID) error        { return nil }
func (noWakes) Run(context.Context, app.WakeID) (app.Wake, error) { return app.Wake{}, nil }

func (noWakes) Stop(context.Context, app.WakeID) error { return nil }
func (noWakes) Forget(context.Context) error           { return nil }

func limits() orchestration.Limits {
	return orchestration.Limits{Start: time.Minute, Run: time.Hour, Stop: time.Minute, Prices: time.Hour, Failures: 1, KeepEvents: time.Hour, KeepWakes: time.Hour}
}

func TestRegisterNeedsEverything(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.DiscardHandler)
	for name, err := range map[string]error{
		"nothing to call": jobs.Register(river.NewWorkers(), nil, limits(), log),
		"no logger":       jobs.Register(river.NewWorkers(), noWakes{}, limits(), nil),
		"no limits":       jobs.Register(river.NewWorkers(), noWakes{}, orchestration.Limits{}, log),
	} {
		if !errors.Is(err, jobs.ErrInvalidJob) {
			t.Errorf("%s: %v, want ErrInvalidJob", name, err)
		}
	}
	workers := river.NewWorkers()
	if err := jobs.Register(workers, noWakes{}, limits(), log); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Register(workers, noWakes{}, limits(), log); err == nil {
		t.Error("registering twice went through")
	}
}

func TestJobIsAskedForInATransactionOnly(t *testing.T) {
	t.Parallel()
	q := jobs.Queued{Tx: func(context.Context) (pgx.Tx, bool) { return nil, false }}
	if err := errors.Join(q.Consider(t.Context(), "fief-1"), q.Run(t.Context(), 1), q.Stop(t.Context(), 1)); !errors.Is(err, jobs.ErrNoTx) || strings.Count(err.Error(), jobs.ErrNoTx.Error()) != 3 {
		t.Errorf("outside a transaction: %v, want each ErrNoTx", err)
	}
}
