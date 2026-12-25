package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

const (
	// auditBatch is how many entries go to the log in one transaction, for which every
	// other writer of the log waits.
	auditBatch = 100
	// auditSweepEvery is how often the outbox is looked through without a job that asks
	// for it: how soon the entries go on once the log is back, and what a core that died
	// was at is written.
	auditSweepEvery = 5 * time.Second
	// auditRefusedAgain is how soon an entry the log refuses is tried again.
	auditRefusedAgain = time.Minute
	// auditWriteWithin is how long one batch may take. A connection that hangs or a table that
	// stays locked would hold the writer for good otherwise, since only one writes at a time.
	auditWriteWithin = 30 * time.Second
)

// auditLog is what the entries are written to: *identitypg.Store.
type auditLog interface {
	AppendAuditOnce(ctx context.Context, key int64, e *identity.AuditEntry) (bool, error)
	AppendAuditBatch(ctx context.Context, entries []identitypg.OutboxEntry) error
}

var _ auditLog = (*identitypg.Store)(nil)

// waitingEntries are the jobs that carry the entries not written yet: *valuationpg.Store,
// which owns River's tables.
type waitingEntries interface {
	WaitingJobs(ctx context.Context, kind string, without []int64, limit int) ([]valuationpg.WaitingJob, error)
	FinishJobs(ctx context.Context, ids []int64) error
	MarkRefused(ctx context.Context, ids []int64) error
}

// auditWriter writes the entries that wait in the outbox to the log (D-211), whichever job
// carries them and whatever River made of that job: the oldest first, so that none overtakes
// another (drain). River's job of an entry only wakes it. River's own retries wait longer
// each time, and it leaves a job that a dead core was at alone for an hour, so run looks
// through the outbox every few seconds besides.
type auditWriter struct {
	log  auditLog
	jobs waitingEntries
	// turn is held by the one that writes.
	turn chan struct{}
	// refused are the entries the log refuses for what they say, by their job, and forget is
	// when they are tried again. Both are read and changed in turn alone.
	refused map[int64]error
	forget  time.Time
	// told are the refused entries whose reason was logged. A writer that starts tells them anew.
	told map[int64]bool
	// within is auditWriteWithin, and shorter in tests.
	within time.Duration
	logger *slog.Logger
}

func newAuditWriter(log auditLog, jobs waitingEntries, logger *slog.Logger) *auditWriter {
	return &auditWriter{
		log: log, jobs: jobs, turn: make(chan struct{}, 1), refused: map[int64]error{},
		told: map[int64]bool{}, within: auditWriteWithin, logger: logger,
	}
}

// drain writes every entry that waits, and fails with the reason when job's own isn't
// written; job is 0 for a drain that is for none.
//
// The entries go in the order of their jobs' IDs, a batch at a time, and each batch is what
// is oldest then. It stops at the first that can't be written now, so nothing passes that
// one. Of two changes of the same record the second waits for the first to commit before it
// enqueues its entry, so the first has the lower ID and is there whenever the second is: the
// log has them in the order they were made. Two changes that share no record may commit the
// other way round from their IDs, and then the log may have them so. Their job's ID, which
// the entry keeps, orders any two.
//
// An entry the log refuses for what it says would be refused again: the others go past it.
// It stays in the outbox, marked as refused so that the owner is told that it is no outage
// (auditBacklog), counts as waiting for all who ask, and is tried again now and then.
//
// Each batch has auditWriteWithin. A longer one fails, and the next drain begins it again.
func (w *auditWriter) drain(ctx context.Context, job int64) error {
	select {
	case w.turn <- struct{}{}:
		defer func() { <-w.turn }()
	case <-ctx.Done():
		return fmt.Errorf("waiting to write the audit entries: %w", ctx.Err())
	}
	if now := time.Now(); now.After(w.forget) {
		w.refused, w.forget = map[int64]error{}, now.Add(auditRefusedAgain)
	}
	for {
		if more, err := w.batch(ctx); err != nil {
			return err
		} else if !more {
			return w.refused[job]
		}
	}
}

// batch writes the oldest entries that wait, and says whether there were any.
func (w *auditWriter) batch(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, w.within)
	defer cancel()
	waiting, err := w.jobs.WaitingJobs(ctx, auditEntryArgs{}.Kind(), slices.Collect(maps.Keys(w.refused)), auditBatch)
	if err != nil {
		return false, fmt.Errorf("reading the audit entries that wait: %w", err)
	}
	if len(waiting) == 0 {
		return false, nil
	}
	return true, w.write(ctx, waiting)
}

// refuse keeps that the log refuses the entry of job for good, and logs why the first time,
// as the attention item tells the owner: by the database's code and the name of the
// constraint, or the rule of OpenFief's own, and nothing of the entry (GR-12).
func (w *auditWriter) refuse(ctx context.Context, job int64, why error) {
	w.refused[job] = why
	if w.told[job] {
		return
	}
	w.told[job] = true
	attrs := []any{"job", job}
	if pgErr, ok := errors.AsType[*pgconn.PgError](why); ok {
		attrs = append(attrs, "sqlstate", pgErr.Code, "constraint", pgErr.ConstraintName)
	} else {
		attrs = append(attrs, "error", kernel.LogSafe(why, identity.ErrInvalidAuditEntry))
	}
	w.logger.ErrorContext(ctx, "the audit log refuses an entry for what it says", attrs...)
}

// write writes the entries of jobs and finishes the jobs: all in one transaction, or, when
// that fails, one by one up to the first that can't be written now.
func (w *auditWriter) write(ctx context.Context, jobs []valuationpg.WaitingJob) error {
	entries, ids := make([]identitypg.OutboxEntry, 0, len(jobs)), make([]int64, 0, len(jobs))
	var refused []int64
	for i := range jobs {
		e, err := waitingEntry(&jobs[i])
		if err != nil {
			w.refuse(ctx, jobs[i].ID, err)
			refused = append(refused, jobs[i].ID)
			continue
		}
		entries, ids = append(entries, identitypg.OutboxEntry{Job: jobs[i].ID, Entry: e}), append(ids, jobs[i].ID)
	}
	if err := w.log.AppendAuditBatch(ctx, entries); err == nil {
		return w.finish(ctx, ids, refused)
	}
	written := ids[:0]
	for i := range entries {
		e := &entries[i]
		_, err := w.log.AppendAuditOnce(ctx, e.Job, &e.Entry)
		if err != nil {
			err = fmt.Errorf("writing the audit entry of job %d: %w", e.Job, err)
			if !refusedForGood(err) {
				return errors.Join(err, w.finish(ctx, written, refused))
			}
			w.refuse(ctx, e.Job, err)
			refused = append(refused, e.Job)
			continue
		}
		written = append(written, e.Job)
		delete(w.told, e.Job)
	}
	return w.finish(ctx, written, refused)
}

// finish has River do the jobs of the entries written no more, and marks those of the refused
// ones. An entry whose job isn't finished is written once all the same (AppendAuditOnce).
func (w *auditWriter) finish(ctx context.Context, written, refused []int64) error {
	if err := w.jobs.FinishJobs(ctx, written); err != nil {
		return fmt.Errorf("finishing the jobs of the audit entries written: %w", err)
	}
	if err := w.jobs.MarkRefused(ctx, refused); err != nil {
		return fmt.Errorf("marking the jobs of the audit entries refused: %w", err)
	}
	return nil
}

// waitingEntry returns the entry the job carries.
func waitingEntry(j *valuationpg.WaitingJob) (identity.AuditEntry, error) {
	var args auditEntryArgs
	if err := json.Unmarshal(j.Args, &args); err != nil {
		return identity.AuditEntry{}, fmt.Errorf("decoding the audit entry of job %d: %w", j.ID, err)
	}
	e, err := entryOf(&args)
	if err != nil {
		return identity.AuditEntry{}, fmt.Errorf("job %d: %w", j.ID, err)
	}
	return e, nil
}

// refusedForGood says whether the log refused an entry for what it says, as a CHECK does, so
// that it would refuse it again. Anything else may pass: a log that is gone or locked, a
// database that is down, another writer.
func refusedForGood(err error) bool {
	const badData, checkViolation, notNull = "22", "23514", "23502"
	if errors.Is(err, identity.ErrInvalidAuditEntry) {
		return true
	}
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (strings.HasPrefix(pgErr.Code, badData) || pgErr.Code == checkViolation || pgErr.Code == notNull)
}

// run drains the outbox at once and then every auditSweepEvery until ctx ends. It logs a
// failure once, and again only after a drain that worked: River logs each job's.
func (w *auditWriter) run(ctx context.Context) {
	tick := time.NewTicker(auditSweepEvery)
	defer tick.Stop()
	failing := false
	for {
		err := w.drain(ctx, 0)
		if err != nil && !failing && ctx.Err() == nil {
			w.logger.ErrorContext(ctx, "audit entries wait to be written", "error",
				kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, identity.ErrInvalidAuditEntry))
		}
		failing = err != nil
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// auditWorker is River's worker of the audit entries' jobs.
type auditWorker struct {
	river.WorkerDefaults[auditEntryArgs]

	writer *auditWriter
}

// Work writes the entry of job and all that wait before and after it, each once: a job that
// runs again, after a crash or a commit that was not acknowledged, writes nothing. When the
// entry isn't written it returns why, so River keeps the job and tries again, with its
// default backoff, which never comes to the end of its attempts: the worker never drops an
// entry.
func (w *auditWorker) Work(ctx context.Context, job *river.Job[auditEntryArgs]) error {
	return w.writer.drain(ctx, job.ID)
}

// auditJob is the River job of the audit entries, to run on the core's River client: the
// queue and the worker that has writer write them.
func auditJob(writer *auditWriter) valuationpg.Job {
	return valuationpg.Job{
		Queue: auditQueue, MaxWorkers: 1,
		Register: func(w *river.Workers) error { return river.AddWorkerSafely(w, &auditWorker{writer: writer}) },
	}
}
