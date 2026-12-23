package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/identity"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// The audit chain's head leaves the database once a day (proposal P-83):
// whoever can rewrite the audit log can make every hash of its chain again
// (D-250), but not a line that left with the core's log. The owner checks
// such a line later with core audit verify --expect-head.

const (
	// auditHeadQueue is the River queue of the daily job, apart from the
	// audit entries so it never waits behind them.
	auditHeadQueue = "audit_head"
	// auditHeadMinute is the minute after midnight, UTC, at which it is due.
	auditHeadMinute = 10
	// auditHeadPeriod is the period in which it runs once: a UTC day.
	auditHeadPeriod = 24 * time.Hour
	// auditHeadAttempts is how often a day's job is tried.
	auditHeadAttempts = 5
)

// auditHeads reads the audit chain's head, zero for an empty log;
// *identity/postgres.Store implements it.
type auditHeads interface {
	AuditHead(ctx context.Context) (identity.AuditHead, error)
}

// auditHeadArgs is the daily job that writes the audit chain's head to the
// core's log.
type auditHeadArgs struct{}

// Kind names the job kind.
func (auditHeadArgs) Kind() string { return "identity.audit_head" }

// InsertOpts lets the job in once a UTC day, whichever replica enqueues it and
// however often the core starts that day.
func (auditHeadArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: auditHeadQueue, MaxAttempts: auditHeadAttempts,
		UniqueOpts: river.UniqueOpts{ByPeriod: auditHeadPeriod},
	}
}

// auditHeadWorker writes the head to log.
type auditHeadWorker struct {
	river.WorkerDefaults[auditHeadArgs]

	heads auditHeads
	log   *slog.Logger
}

// Work writes one line with the head as --expect-head takes it: the newest
// entry's ID and hash, nothing of the entry. An empty log is said to be empty,
// since a log that was emptied is what an earlier line then shows.
func (w *auditHeadWorker) Work(ctx context.Context, _ *river.Job[auditHeadArgs]) error {
	h, err := w.heads.AuditHead(ctx)
	if err != nil {
		return fmt.Errorf("the audit chain's head: %w", err)
	}
	if h == (identity.AuditHead{}) {
		w.log.InfoContext(ctx, "audit head: the audit log is empty")
		return nil
	}
	w.log.InfoContext(ctx, "audit head", "head", h.String())
	return nil
}

// auditHeadJob is the daily job, to run on the core's River client, whose one
// leader among the replicas enqueues it: due shortly after midnight UTC, and
// when a core starts, so a day whose time the core was down for is not missed.
func auditHeadJob(heads auditHeads, log *slog.Logger) valuationpg.Job {
	return valuationpg.Job{
		Queue: auditHeadQueue, MaxWorkers: 1,
		Register: func(w *river.Workers) error {
			return river.AddWorkerSafely(w, &auditHeadWorker{heads: heads, log: log})
		},
		Periodic: []*river.PeriodicJob{river.NewPeriodicJob(
			valuationpg.DailyAt{Minute: auditHeadMinute, Location: time.UTC},
			func() (river.JobArgs, *river.InsertOpts) { return auditHeadArgs{}, nil },
			&river.PeriodicJobOpts{ID: auditHeadArgs{}.Kind(), RunOnStart: true},
		)},
	}
}
