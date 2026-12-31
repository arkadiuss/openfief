package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation/app"
)

// ErrInvalidConfig reports revaluation settings that cannot be used.
var ErrInvalidConfig = errors.New("invalid revaluation settings")

// maxRounds is how many times one RevalueAccount job revalues before it
// gives way: each round picks up changes that arrived during the last one.
// After that, the job is snoozed and runs again at once, without using up an
// attempt.
const maxRounds = 5

const (
	hoursPerDay    = 24
	minutesPerHour = 60
)

// Config is what D-36 makes configurable. What triggers a revaluation is
// not.
type Config struct {
	// Concurrency is how many revaluations run at once: the MaxWorkers of
	// Queue in this process.
	Concurrency int
	// EndOfDay is when the end-of-day revaluation of every account runs.
	EndOfDay DailyAt
	// Pack is the jurisdiction pack that computes each holding's three
	// values (D-70, D-77). Record its rules version with
	// app.InputRecorder.ApplyRules at start-up, which revalues everything
	// when it changed.
	Pack jurisdiction.Pack
	// Today returns the date revaluations value through.
	Today func() kernel.Date
	// Logger receives River's logs; nil is slog's default.
	Logger *slog.Logger
	// Attention raises and clears the attention items revaluations find,
	// such as a gap in a series' market data (D-94); nil raises none.
	Attention app.AttentionRaiser
	// CatchUps tells which sources are still delivering their history, whose
	// gaps' items say that data is still loading; nil says it of none.
	CatchUps app.CatchUps
	// Plugins are River plugins the client installs, such as the core's
	// job tracing; none by default.
	Plugins []rivertype.Plugin
	// Jobs are other contexts' jobs that run on this client. River elects one
	// leader among the clients of a schema, and only it enqueues periodic
	// jobs, so a job that is periodic joins the client that runs the
	// end-of-day one instead of starting a client of its own.
	Jobs []Job
}

// Job is a job of another context that runs on the revaluation client: its
// workers, its own queue so it never waits behind a revaluation, and its
// periodic schedule, if any.
type Job struct {
	// Queue names the job's queue, which must differ from Queue and from
	// every other job's.
	Queue string
	// MaxWorkers is how many of its jobs run at once.
	MaxWorkers int
	// Register adds the job's workers.
	Register func(*river.Workers) error
	// Periodic are the job's periodic inserts.
	Periodic []*river.PeriodicJob
	// Waits says that none of the queue's jobs may do anything now. One that comes up
	// meanwhile ends without a word, so whatever asked for it has to ask again. Nil
	// never waits.
	Waits func(ctx context.Context) (bool, error)
}

// waiting ends the jobs of the queues that wait (Job.Waits) before their workers see them.
func waiting(jobs []Job) river.WorkerMiddlewareFunc {
	waits := map[string]func(ctx context.Context) (bool, error){}
	for i := range jobs {
		if jobs[i].Waits != nil {
			waits[jobs[i].Queue] = jobs[i].Waits
		}
	}
	return func(ctx context.Context, job *rivertype.JobRow, work func(context.Context) error) error {
		if ask := waits[job.Queue]; ask != nil {
			if waits, err := ask(ctx); waits || err != nil {
				return err
			}
		}
		return work(ctx)
	}
}

// DailyAt is a River schedule that fires once a day at Hour:Minute in
// Location.
type DailyAt struct {
	Hour, Minute int
	Location     *time.Location
}

// Next returns the first time after current at Hour:Minute in Location.
func (d DailyAt) Next(current time.Time) time.Time {
	t := current.In(d.Location)
	next := time.Date(t.Year(), t.Month(), t.Day(), d.Hour, d.Minute, 0, 0, d.Location)
	if !next.After(t) {
		next = time.Date(t.Year(), t.Month(), t.Day()+1, d.Hour, d.Minute, 0, 0, d.Location)
	}
	return next
}

// validate checks c.
func (c *Config) validate() error {
	switch {
	case c.Concurrency < 1:
		return fmt.Errorf("%w: concurrency %d, want at least 1", ErrInvalidConfig, c.Concurrency)
	case c.EndOfDay.Location == nil:
		return fmt.Errorf("%w: end-of-day schedule without a time zone", ErrInvalidConfig)
	case c.EndOfDay.Hour < 0 || c.EndOfDay.Hour >= hoursPerDay || c.EndOfDay.Minute < 0 || c.EndOfDay.Minute >= minutesPerHour:
		return fmt.Errorf("%w: end of day at %d:%02d", ErrInvalidConfig, c.EndOfDay.Hour, c.EndOfDay.Minute)
	case c.Today == nil:
		return fmt.Errorf("%w: no date source", ErrInvalidConfig)
	case c.Pack == nil:
		return fmt.Errorf("%w: no jurisdiction pack", ErrInvalidConfig)
	}
	return nil
}

// TodayIn returns the current date in loc, read from now.
func TodayIn(loc *time.Location, now func() time.Time) func() kernel.Date {
	return func() kernel.Date {
		t := now().In(loc)
		d, err := kernel.NewDate(t.Year(), t.Month(), t.Day())
		if err != nil {
			return kernel.Date{}
		}
		return d
	}
}

// Ledger is what the workers read from the ledger context: its accounts and
// their logs. ledger/app.Ledger and the ledger's store provide them.
type Ledger interface {
	app.AccountLister
	app.TransactionLog
}

// NewClient returns a River client that works revaluations on Queue with
// cfg.Concurrency workers and inserts the end-of-day job on cfg.EndOfDay.
// Start it to run them; enqueueing needs only the Store.
func NewClient(pool *pgxpool.Pool, store *Store, l Ledger, cfg *Config) (*river.Client[pgx.Tx], error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	revaluer := app.NewRevaluer(l, store, cfg.Pack, cfg.Today)
	if cfg.Attention != nil {
		revaluer.WithAttention(cfg.Attention)
	}
	if cfg.CatchUps != nil {
		revaluer.WithCatchUps(cfg.CatchUps)
	}
	workers := river.NewWorkers()
	eod := &EndOfDayWorker{store: store, recorder: app.NewInputRecorder(app.NewPlanner(l, l), store, cfg.Pack)}
	if err := errors.Join(
		river.AddWorkerSafely(workers, &RevalueWorker{store: store, revaluer: revaluer, accounts: l}),
		river.AddWorkerSafely(workers, eod),
	); err != nil {
		return nil, fmt.Errorf("revaluation client: %w", err)
	}
	queues := map[string]river.QueueConfig{Queue: {MaxWorkers: cfg.Concurrency}}
	periodic := []*river.PeriodicJob{river.NewPeriodicJob(cfg.EndOfDay,
		func() (river.JobArgs, *river.InsertOpts) { return EndOfDay{}, nil },
		&river.PeriodicJobOpts{ID: EndOfDay{}.Kind()})}
	more, err := addJobs(cfg.Jobs, workers, queues)
	if err != nil {
		return nil, err
	}
	periodic = slices.Concat(periodic, more)
	c, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema:       RiverSchema,
		Logger:       cfg.Logger,
		Queues:       queues,
		Workers:      workers,
		Plugins:      cfg.Plugins,
		Middleware:   []rivertype.Middleware{waiting(cfg.Jobs)},
		PeriodicJobs: periodic,
	})
	if err != nil {
		return nil, fmt.Errorf("revaluation client: %w", err)
	}
	return c, nil
}

// addJobs registers the workers of jobs and adds each one's queue to queues,
// and returns their periodic inserts. A job without a queue of its own, with
// no workers or with nothing to register is an error wrapping
// ErrInvalidConfig.
func addJobs(jobs []Job, workers *river.Workers, queues map[string]river.QueueConfig) ([]*river.PeriodicJob, error) {
	var periodic []*river.PeriodicJob
	for i := range jobs {
		j := &jobs[i]
		if _, taken := queues[j.Queue]; taken || j.Queue == "" || j.MaxWorkers < 1 || j.Register == nil {
			return nil, fmt.Errorf("revaluation client: a job on queue %q: %w", j.Queue, ErrInvalidConfig)
		}
		if err := j.Register(workers); err != nil {
			return nil, fmt.Errorf("revaluation client: registering the workers of queue %s: %w", j.Queue, err)
		}
		queues[j.Queue] = river.QueueConfig{MaxWorkers: j.MaxWorkers}
		periodic = append(periodic, j.Periodic...)
	}
	return periodic, nil
}

// RevalueWorker works RevalueAccount jobs: it revalues the account from its
// pending from-date until no change is left, then completes the job in the
// same transaction that clears the pending date, so that no change is ever
// left without a job.
type RevalueWorker struct {
	river.WorkerDefaults[RevalueAccount]

	store    *Store
	revaluer *app.Revaluer
	accounts app.AccountLister
}

// Work revalues job's account. A failure reaches River as a *JobError,
// without the values it carried (GR-12).
func (w *RevalueWorker) Work(ctx context.Context, job *river.Job[RevalueAccount]) error {
	return jobError("revaluation job", w.revalue(ctx, job))
}

// revalue revalues job's account, round by round, until no change is left.
func (w *RevalueWorker) revalue(ctx context.Context, job *river.Job[RevalueAccount]) error {
	account := ledger.AccountID(job.Args.Account)
	for range maxRounds {
		from, ok, err := w.store.claim(ctx, account)
		if err != nil {
			return err
		}
		if ok {
			if _, revalueErr := w.revaluer.Revalue(ctx, account, from); revalueErr != nil {
				return fmt.Errorf("revaluation job: %w", revalueErr)
			}
		}
		if forgetErr := w.forgetDeleted(ctx, account); forgetErr != nil {
			return forgetErr
		}
		done, err := w.store.finish(ctx, account, job)
		if err != nil || done {
			return err
		}
	}
	return fmt.Errorf("revaluation job: changes kept arriving: %w", river.JobSnooze(0))
}

// forgetDeleted removes what a round stored of an account that was deleted
// while it ran (D-120). The ledger deletes an account before Store.ForgetAccount
// runs, so either the account is gone here and this removes the round's rows, or
// ForgetAccount is still to come and does.
func (w *RevalueWorker) forgetDeleted(ctx context.Context, account ledger.AccountID) error {
	all, err := w.accounts.Accounts(ctx)
	if err != nil {
		return fmt.Errorf("revaluation job: checking for a deleted account: %w", err)
	}
	if slices.ContainsFunc(all, func(a ledger.Account) bool { return a.ID == account }) {
		return nil
	}
	return w.store.ForgetAccount(ctx, account)
}

// claim takes account's pending from-date for a revaluation: the earlier of
// the date not yet picked up and the date of an earlier claim that did not
// finish. It reports false when nothing is pending.
func (s *Store) claim(ctx context.Context, account ledger.AccountID) (kernel.Date, bool, error) {
	var from string
	err := s.pool.QueryRow(ctx, `
		UPDATE valuation.dirty SET claimed_from = LEAST(claimed_from, from_date), from_date = NULL
		WHERE account_id = $1 RETURNING claimed_from::text`, string(account)).Scan(&from)
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.Date{}, false, nil
	}
	if err != nil {
		return kernel.Date{}, false, fmt.Errorf("claiming the revaluation of %s: %w", account, err)
	}
	d, err := kernel.ParseDate(from)
	if err != nil {
		return kernel.Date{}, false, fmt.Errorf("%w: pending date of %s: %w", ErrCorrupt, account, err)
	}
	return d, true, nil
}

// finish ends a round of job: under account's revaluation lock, it clears
// the pending row and completes job, in one transaction, unless a change
// arrived since the claim; then it reports false and the caller goes again.
func (s *Store) finish(ctx context.Context, account ledger.AccountID, job *river.Job[RevalueAccount]) (bool, error) {
	done := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockAccount(ctx, tx, account); err != nil {
			return err
		}
		var changed bool
		err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT FROM valuation.dirty WHERE account_id = $1 AND from_date IS NOT NULL)`,
			string(account)).Scan(&changed)
		if err != nil {
			return fmt.Errorf("checking for new changes: %w", err)
		}
		if changed {
			return nil
		}
		if _, err := tx.Exec(ctx, `DELETE FROM valuation.dirty WHERE account_id = $1`, string(account)); err != nil {
			return fmt.Errorf("clearing the pending revaluation: %w", err)
		}
		if _, err := river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, job); err != nil {
			return fmt.Errorf("completing the job: %w", err)
		}
		done = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("finishing the revaluation of %s: %w", account, err)
	}
	return done, nil
}

// EndOfDay is the periodic job that revalues every account from its
// valued-through date.
type EndOfDay struct{}

// Kind names the job kind.
func (EndOfDay) Kind() string { return "valuation.end_of_day" }

// InsertOpts puts the job on Queue.
func (EndOfDay) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue} }

// EndOfDayWorker works EndOfDay jobs: it enqueues the revaluation of every
// account (app.InputRecorder.EndOfDay).
type EndOfDayWorker struct {
	river.WorkerDefaults[EndOfDay]

	store    *Store
	recorder *app.InputRecorder
}

// Work enqueues the end-of-day revaluations. A failure reaches River as a
// *JobError, without the values it carried (GR-12).
func (w *EndOfDayWorker) Work(ctx context.Context, _ *river.Job[EndOfDay]) error {
	return jobError("end-of-day job", w.recorder.EndOfDay(ctx, w.store))
}
