// Package jobs runs the orchestration context's River jobs: looking every minute for
// agents to wake, looking at one fief at once when something happened to it, and
// running the wakes (docs/DESIGN.md D-260). They ride on the one River client the
// revaluation workers use (internal/valuation/postgres, D-36), whose leader inserts
// every periodic job once for all replicas.
//
// River may lose or repeat a job. Neither matters: a repeated one finds the wake
// started or the event taken, and a lost one is made up for by the next minute's look.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

const (
	// Queue is the River queue of the looks, apart from the wakes, which run long.
	Queue = "orchestration"
	// WakeQueue is the queue the wakes run on. Its workers are how many agents are
	// awake at once.
	WakeQueue = "wakes"
	// Every is how often every fief is looked at.
	Every = time.Minute
	// lookTimeout bounds a look, which only reads and stores.
	lookTimeout = 5 * time.Minute
	// storing is what a wake's job gets beside the wake's own limits, to read and store.
	storing = time.Minute
)

// ErrInvalidJob reports jobs built without what they need.
var ErrInvalidJob = errors.New("invalid orchestration job")

// Tick is the job that looks at every fief.
type Tick struct{}

// Kind names the job kind.
func (Tick) Kind() string { return "orchestration.tick" }

// InsertOpts puts the job on Queue. It isn't tried again: the next one follows.
func (Tick) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue, MaxAttempts: 1} }

// Consider is the job that looks at one fief.
type Consider struct {
	Fief fiefs.ID `json:"fief"`
}

// Kind names the job kind.
func (Consider) Kind() string { return "orchestration.consider" }

// InsertOpts puts the job on Queue. It isn't tried again: the next Tick looks at the fief.
func (Consider) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue, MaxAttempts: 1} }

// Run is the job that runs one wake.
type Run struct {
	Wake app.WakeID `json:"wake"`
}

// Kind names the job kind.
func (Run) Kind() string { return "orchestration.run_wake" }

// InsertOpts puts the job on WakeQueue. It isn't tried again: a wake that didn't start is
// asked for again once it is overdue.
func (Run) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: WakeQueue, MaxAttempts: 1}
}

// Wakes is what the jobs call: *app.Wakes.
type Wakes interface {
	Tick(ctx context.Context) error
	Consider(ctx context.Context, fief fiefs.ID) error
	Run(ctx context.Context, id app.WakeID) (app.Wake, error)
}

// Register adds the workers of the three jobs over wakes, which end within limits.
func Register(workers *river.Workers, wakes Wakes, limits orchestration.Limits, log *slog.Logger) error {
	if wakes == nil || log == nil {
		return fmt.Errorf("%w: what it calls and a logger", ErrInvalidJob)
	}
	if err := limits.Check(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidJob, err)
	}
	err := errors.Join(
		river.AddWorkerSafely(workers, &tickWorker{wakes: wakes, log: log}),
		river.AddWorkerSafely(workers, &considerWorker{wakes: wakes, log: log}),
		river.AddWorkerSafely(workers, &runWorker{wakes: wakes, limits: limits, log: log}),
	)
	if err != nil {
		return fmt.Errorf("registering the orchestration jobs: %w", err)
	}
	return nil
}

// Periodic returns the periodic insert of Tick, also at the start.
func Periodic() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(Every), func() (river.JobArgs, *river.InsertOpts) { return Tick{}, nil },
		&river.PeriodicJobOpts{ID: Tick{}.Kind(), RunOnStart: true})
}

type tickWorker struct {
	river.WorkerDefaults[Tick]

	wakes Wakes
	log   *slog.Logger
}

// Timeout bounds a look at every fief.
func (*tickWorker) Timeout(*river.Job[Tick]) time.Duration { return lookTimeout }

// Work looks at every fief.
func (w *tickWorker) Work(ctx context.Context, _ *river.Job[Tick]) error {
	return failed(ctx, w.log, "looking for agents to wake", w.wakes.Tick(ctx))
}

type considerWorker struct {
	river.WorkerDefaults[Consider]

	wakes Wakes
	log   *slog.Logger
}

// Timeout bounds a look at one fief.
func (*considerWorker) Timeout(*river.Job[Consider]) time.Duration { return lookTimeout }

// Work looks at the job's fief.
func (w *considerWorker) Work(ctx context.Context, job *river.Job[Consider]) error {
	return failed(ctx, w.log, "looking at a fief", w.wakes.Consider(ctx, job.Args.Fief))
}

type runWorker struct {
	river.WorkerDefaults[Run]

	wakes  Wakes
	limits orchestration.Limits
	log    *slog.Logger
}

// Timeout is longer than the wake's own limits, so that those end it.
func (w *runWorker) Timeout(*river.Job[Run]) time.Duration {
	return w.limits.Run + w.limits.Stop + storing
}

// Work runs the job's wake. One that ended is done with, however it ended: the wake says
// so.
func (w *runWorker) Work(ctx context.Context, job *river.Job[Run]) error {
	wake, err := w.wakes.Run(ctx, job.Args.Wake)
	jobErr := failed(ctx, w.log, "running a wake", err)
	if wake.State.Ended() {
		return nil
	}
	return jobErr
}

// failed logs err and returns it as River may keep it, without any value it carries
// (GR-12). Nil stays nil.
func failed(ctx context.Context, log *slog.Logger, doing string, err error) error {
	if err == nil {
		return nil
	}
	safe := kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, app.ErrNotKnown, app.ErrUnknownWake, orchestration.ErrCalendar,
		orchestration.ErrInvalidSchedule, orchestration.ErrWakeTransition)
	log.LogAttrs(ctx, slog.LevelError, "orchestration job failed", slog.String("doing", doing), slog.String("error", safe))
	return &JobError{Doing: doing, Safe: safe}
}

// JobError is what the workers hand River for a failed job.
type JobError struct {
	Doing, Safe string
}

// Error names the job and the failure by its kind only.
func (e *JobError) Error() string { return e.Doing + ": " + e.Safe }

// Queued asks for the jobs over a River client: it is the app.Queue port.
type Queued struct {
	Client *river.Client[pgx.Tx]
	// Tx returns the transaction the context carries, false for none.
	Tx func(ctx context.Context) (pgx.Tx, bool)
}

var _ app.Queue = Queued{}

// ErrNoTx reports a job asked for outside a transaction, which could be lost or run
// for what isn't stored.
var ErrNoTx = errors.New("an orchestration job is asked for in the transaction that stores what it is about")

// Consider asks for a look at the fief.
func (q Queued) Consider(ctx context.Context, fief fiefs.ID) error {
	return q.insert(ctx, Consider{Fief: fief})
}

// Run asks for the wake to be run.
func (q Queued) Run(ctx context.Context, id app.WakeID) error {
	return q.insert(ctx, Run{Wake: id})
}

func (q Queued) insert(ctx context.Context, args river.JobArgs) error {
	tx, ok := q.Tx(ctx)
	if !ok {
		return ErrNoTx
	}
	if _, err := q.Client.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("inserting an orchestration job: %w", err)
	}
	return nil
}
