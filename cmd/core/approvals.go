package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/kernel"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

const (
	// approvalsQueue is the River queue of the end of approvals.
	approvalsQueue = "approvals"
	// expireEvery is how often expired approvals are ended, and the contexts that
	// asked are had to let go of what they hold for ended ones. It bounds only how
	// long what a context holds for one stays held: none can be approved or used
	// from its expiry on.
	expireEvery = time.Minute
	// expireTimeout bounds one run.
	expireTimeout = 5 * time.Minute
)

// approvalsVersion is the oldest PostgreSQL that approvals run on, as its
// server_version_num: the first that ends a transaction which goes on too long
// (transaction_timeout), however busy the code that holds it is.
const approvalsVersion = 170000

// errOldDatabase reports a PostgreSQL too old for approvals.
var errOldDatabase = errors.New("approvals need PostgreSQL 17 or newer")

// errApprovalsLeft reports a run that did not get through; the next one tries
// again.
var errApprovalsLeft = errors.New("expired approvals or owed ends are left")

// checkApprovalsDatabase returns an error wrapping errOldDatabase when any kind of
// approval is configured and pool's server is older than approvalsVersion. With no
// kind it doesn't ask.
func checkApprovalsDatabase(ctx context.Context, pool *pgxpool.Pool, kinds int) error {
	if kinds == 0 {
		return nil
	}
	var version int
	if err := pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&version); err != nil {
		return fmt.Errorf("asking PostgreSQL's version for approvals: %w", err)
	}
	return approvalsOn(version, kinds)
}

// approvalsOn returns an error wrapping errOldDatabase when so many kinds of
// approval can't run on the PostgreSQL whose server_version_num is version.
func approvalsOn(version, kinds int) error {
	if kinds > 0 && version < approvalsVersion {
		return fmt.Errorf("%w: %d kinds are configured, and the server's version number is %d", errOldDatabase, kinds, version)
	}
	return nil
}

// newApprovals returns the consumers' side of approvals (D-244) in the core's
// transactions, for kinds, whose calls callbacks bounds, with its audit entries in
// the core's outbox.
func newApprovals(pool *pgxpool.Pool, kinds identityapp.ApprovalKinds, callbacks *identityapp.Callbacks, now func() time.Time) (*identityapp.Approvals, error) {
	queue, err := newOutbox(pool, now)
	if err != nil {
		return nil, err
	}
	return identityapp.NewApprovals(identitypg.NewApprovals(joined(pool)), webauthn.New(rpName), queue, kinds, callbacks, now, nil), nil
}

// expireApprovals is the River job that ends the approvals whose expiry came, and
// those whose passkey is gone or that the owner took back while something held them,
// and has the contexts that asked let go of what they hold for ended ones.
type expireApprovals struct{}

// Kind names the job kind.
func (expireApprovals) Kind() string { return "identity.expire_approvals" }

// InsertOpts puts the job on its queue, once at a time over every replica: one
// that waits or runs stands for the next. It isn't retried, since the next is
// at most expireEvery away.
func (expireApprovals) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: approvalsQueue, MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}}}
}

// expirer is what the job calls: *identityapp.Approvals.
type expirer interface {
	ExpireDue(ctx context.Context) ([]identity.ApprovalID, error)
	WithdrawVoid(ctx context.Context) ([]identity.ApprovalID, error)
	SettleEnds(ctx context.Context) ([]identityapp.FailedEnd, error)
}

// approvalsWorker works expireApprovals jobs.
type approvalsWorker struct {
	river.WorkerDefaults[expireApprovals]

	approvals expirer
	now       func() time.Time
	log       *slog.Logger
}

// Timeout bounds a run.
func (*approvalsWorker) Timeout(*river.Job[expireApprovals]) time.Duration { return expireTimeout }

// Work ends what expired and what no longer stands, then has the contexts that asked let go of what they
// hold for the approvals that ended, whoever ended them. A failure is logged,
// and handed to River, without what the context that failed said, which may quote
// its record (GR-12).
func (w *approvalsWorker) Work(ctx context.Context, _ *river.Job[expireApprovals]) error {
	ended, err := w.approvals.ExpireDue(ctx)
	if len(ended) > 0 {
		w.log.LogAttrs(ctx, slog.LevelInfo, "ended expired approvals", slog.Int("approvals", len(ended)))
	}
	if err != nil {
		w.log.LogAttrs(ctx, slog.LevelError, "expired approvals did not end, and are tried again", slog.String("error", safeEnd(err)))
	}
	withdrawn, voidErr := w.approvals.WithdrawVoid(ctx)
	if len(withdrawn) > 0 {
		w.log.LogAttrs(ctx, slog.LevelInfo, "withdrew approvals whose passkey is gone or that were taken back", slog.Int("approvals", len(withdrawn)))
	}
	if voidErr != nil {
		w.log.LogAttrs(ctx, slog.LevelError, "approvals that can't be used any more were not withdrawn, and are tried again", slog.String("error", safeEnd(voidErr)))
	}
	failed, settleErr := w.approvals.SettleEnds(ctx)
	for i := range failed {
		w.logOwed(ctx, &failed[i])
	}
	if settleErr != nil {
		w.log.LogAttrs(ctx, slog.LevelError, "what is held for approvals that ended was not let go, and is tried again", slog.String("error", safeEnd(settleErr)))
	}
	if left := cmp.Or(err, voidErr, settleErr); left != nil {
		return fmt.Errorf("%w: %s", errApprovalsLeft, safeEnd(left))
	}
	return nil
}

// logOwed says that the context that asked for an approval that ended still
// holds what it held for it: an error once that lasts, since then it takes a
// person.
func (w *approvalsWorker) logOwed(ctx context.Context, failed *identityapp.FailedEnd) {
	level, waited := slog.LevelWarn, w.now().Sub(failed.Since)
	if failed.Overdue(w.now()) {
		level = slog.LevelError
	}
	w.log.LogAttrs(ctx, level, "an approval ended, but what is held for it was not let go; it is tried again",
		slog.String("approval", string(failed.ID)), slog.Int("attempts", failed.Attempts+1), slog.Duration("owed_for", waited.Truncate(time.Second)),
		slog.String("error", safeEnd(failed.Err)))
}

// safeEnd returns what a log may say of err.
func safeEnd(err error) string {
	return kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, identity.ErrUnknownApprovalKind, identityapp.ErrEnderPanicked, identityapp.ErrEnderTimeout)
}

// approvalsJob is the job that ends expired approvals of auth's kinds, to run on the
// core's River client: at the start and every expireEvery, and never while a demo's past is
// played, whose approvals expired long ago by now.
func approvalsJob(pool *pgxpool.Pool, auth *authConfig, now func() time.Time, log *slog.Logger) (valuationpg.Job, error) {
	approvals, err := newApprovals(pool, auth.ApprovalKinds, auth.ApprovalCallbacks, now)
	if err != nil {
		return valuationpg.Job{}, fmt.Errorf("the job of expired approvals: %w", err)
	}
	return valuationpg.Job{
		Queue: approvalsQueue, MaxWorkers: 1, Waits: untilComplete(demoHistory(pool, auth)),
		Register: func(w *river.Workers) error {
			return river.AddWorkerSafely(w, &approvalsWorker{approvals: approvals, now: now, log: log})
		},
		Periodic: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(expireEvery), func() (river.JobArgs, *river.InsertOpts) {
			return expireApprovals{}, nil
		}, &river.PeriodicJobOpts{ID: expireApprovals{}.Kind(), RunOnStart: true})},
	}, nil
}
