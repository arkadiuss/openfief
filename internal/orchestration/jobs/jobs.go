// Package jobs runs the orchestration context's River jobs: looking every minute for
// agents to wake, looking at one fief at once when something happened to it, running the
// wakes, stopping them, and forgetting the old ones once a day (docs/DESIGN.md D-260). They ride on the one River client the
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
	"github.com/riverqueue/river/rivertype"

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
	// StopQueue is the queue the stops run on, apart from both: one that hangs keeps no
	// fief from being looked at, and an agent is stopped while all the places for awake
	// ones are taken.
	StopQueue = "wake_stops"
	// Every is how often every fief is looked at.
	Every = time.Minute
	// ForgetEvery is how often old events and wakes are deleted.
	ForgetEvery = 24 * time.Hour
	// lookTimeout bounds a look, which only reads and stores.
	lookTimeout = 5 * time.Minute
	// storing is what a wake's jobs get beside the wake's own limits, to read and store.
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

// Forget is the job that deletes the old events and wakes.
type Forget struct{}

// Kind names the job kind.
func (Forget) Kind() string { return "orchestration.forget" }

// InsertOpts puts the job on Queue. It isn't tried again: the next one follows.
func (Forget) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue, MaxAttempts: 1} }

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

// Stop is the job that stops one wake.
type Stop struct {
	Wake app.WakeID `json:"wake"`
}

// Kind names the job kind.
func (Stop) Kind() string { return "orchestration.stop_wake" }

// InsertOpts puts the job on StopQueue. It isn't tried again: the next look asks again.
func (Stop) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: StopQueue, MaxAttempts: 1}
}

// Wakes is what the jobs call: *app.Wakes.
type Wakes interface {
	Tick(ctx context.Context) error
	Consider(ctx context.Context, fief fiefs.ID) error
	PriceMoves(ctx context.Context, fief fiefs.ID) error
	Run(ctx context.Context, id app.WakeID) (app.Wake, error)
	Stop(ctx context.Context, id app.WakeID) error
	Forget(ctx context.Context) error
}

// Register adds the workers of the five jobs over wakes, which end within limits.
func Register(workers *river.Workers, wakes Wakes, limits orchestration.Limits, log *slog.Logger) error {
	if wakes == nil || log == nil {
		return fmt.Errorf("%w: what it calls and a logger", ErrInvalidJob)
	}
	if err := limits.Check(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidJob, err)
	}
	err := errors.Join(
		river.AddWorkerSafely(workers, &tickWorker{wakes: wakes, log: log}),
		river.AddWorkerSafely(workers, &forgetWorker{wakes: wakes, log: log}),
		river.AddWorkerSafely(workers, &considerWorker{wakes: wakes, log: log}),
		river.AddWorkerSafely(workers, &runWorker{wakes: wakes, limits: limits, log: log}),
		river.AddWorkerSafely(workers, &stopWorker{wakes: wakes, limits: limits, log: log}),
	)
	if err != nil {
		return fmt.Errorf("registering the orchestration jobs: %w", err)
	}
	return nil
}

// Periodic returns the periodic inserts of Tick and Forget, also at the start.
func Periodic() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(Every), func() (river.JobArgs, *river.InsertOpts) { return Tick{}, nil },
			&river.PeriodicJobOpts{ID: Tick{}.Kind(), RunOnStart: true}),
		river.NewPeriodicJob(river.PeriodicInterval(ForgetEvery), func() (river.JobArgs, *river.InsertOpts) { return Forget{}, nil },
			&river.PeriodicJobOpts{ID: Forget{}.Kind(), RunOnStart: true}),
	}
}

type tickWorker struct {
	river.WorkerDefaults[Tick]

	wakes Wakes
	log   *slog.Logger
}

// Timeout bounds asking for a look at every fief.
func (*tickWorker) Timeout(*river.Job[Tick]) time.Duration { return lookTimeout }

// Work asks for a look at every fief.
func (w *tickWorker) Work(ctx context.Context, _ *river.Job[Tick]) error {
	return failed(ctx, w.log, "looking for agents to wake", w.wakes.Tick(ctx))
}

type forgetWorker struct {
	river.WorkerDefaults[Forget]

	wakes Wakes
	log   *slog.Logger
}

// Timeout bounds deleting the old events and wakes: the rest goes the next day.
func (*forgetWorker) Timeout(*river.Job[Forget]) time.Duration { return lookTimeout }

// Work deletes the old events and wakes.
func (w *forgetWorker) Work(ctx context.Context, _ *river.Job[Forget]) error {
	return failed(ctx, w.log, "forgetting old events and wakes", w.wakes.Forget(ctx))
}

type considerWorker struct {
	river.WorkerDefaults[Consider]

	wakes Wakes
	log   *slog.Logger
}

// Timeout bounds a look at one fief.
func (*considerWorker) Timeout(*river.Job[Consider]) time.Duration { return lookTimeout }

// Work takes in the price moves of the job's fief, and looks at it. Moves that can't be told
// keep nothing else from waking the agent.
func (w *considerWorker) Work(ctx context.Context, job *river.Job[Consider]) error {
	moves := w.wakes.PriceMoves(ctx, job.Args.Fief)
	return failed(ctx, w.log, "looking at a fief", errors.Join(moves, w.wakes.Consider(ctx, job.Args.Fief)))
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

type stopWorker struct {
	river.WorkerDefaults[Stop]

	wakes  Wakes
	limits orchestration.Limits
	log    *slog.Logger
}

// Timeout is longer than the time to stop a wake, so that it is that which ends it.
func (w *stopWorker) Timeout(*river.Job[Stop]) time.Duration { return w.limits.Stop + storing }

// Work stops the job's wake.
func (w *stopWorker) Work(ctx context.Context, job *river.Job[Stop]) error {
	return failed(ctx, w.log, "stopping a wake", w.wakes.Stop(ctx, job.Args.Wake))
}

// failed logs err and returns it as River may keep it, without any value it carries
// (GR-12). Nil stays nil.
func failed(ctx context.Context, log *slog.Logger, doing string, err error) error {
	if err == nil {
		return nil
	}
	safe := kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, app.ErrNotKnown, app.ErrNoCalendar, app.ErrUnknownWake, orchestration.ErrCalendar,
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

// Consider asks for a look at the fief, unless one waits that this transaction can see: a
// thousand denied intents are one look. River's own unique jobs would have to count the
// running ones too, so that a look cut off by a crash kept the fief from any other until
// River gave it up, and would have senders wait for one another. As it is, two senders at
// once may ask for two looks, and an event whose look was just taken up waits for the next
// Tick.
func (q Queued) Consider(ctx context.Context, fief fiefs.ID) error {
	tx, ok := q.Tx(ctx)
	if !ok {
		return ErrNoTx
	}
	waiting := river.NewJobListParams().Kinds(Consider{}.Kind()).States(rivertype.JobStateAvailable).
		Where("args ->> 'fief' = @fief", river.NamedArgs{"fief": string(fief)}).First(1)
	found, err := q.Client.JobListTx(ctx, tx, waiting)
	if err != nil {
		return fmt.Errorf("looking for an orchestration job: %w", err)
	}
	if len(found.Jobs) > 0 {
		return nil
	}
	return q.insert(ctx, Consider{Fief: fief})
}

// Stop asks for the wake to be stopped.
func (q Queued) Stop(ctx context.Context, id app.WakeID) error {
	return q.insert(ctx, Stop{Wake: id})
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
