package postgres

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation/app"
)

// statusSQL lists, per account with a valued-through date, pending work or
// a live RevalueAccount job: the date, whether a change is not yet picked up,
// whether pending work exists at all, and whether a job is waiting or
// running.
const statusSQL = `
WITH jobs AS (
    SELECT args->>'account' AS account_id,
           bool_or(state = 'running') AS running,
           bool_or(state IN ('available', 'pending', 'scheduled', 'retryable')) AS waiting
    FROM river.river_job
    WHERE kind = $1 AND state IN ('available', 'pending', 'scheduled', 'retryable', 'running')
    GROUP BY 1
), accounts AS (
    SELECT account_id FROM valuation.account_status
    UNION SELECT account_id FROM valuation.dirty
    UNION SELECT account_id FROM jobs
)
SELECT a.account_id,
       coalesce(s.valued_through::text, ''),
       coalesce(d.from_date IS NOT NULL, false),
       d.account_id IS NOT NULL,
       coalesce(j.waiting, false),
       coalesce(j.running, false)
FROM accounts a
LEFT JOIN valuation.account_status s USING (account_id)
LEFT JOIN valuation.dirty d USING (account_id)
LEFT JOIN jobs j USING (account_id)`

// Statuses returns the valuation status of every account that was ever
// revalued or has a revaluation pending or running, in account order
// (D-36): its valued-through date, zero if never valued; Pending when a
// change is not yet picked up, a job is waiting, or pending work has no
// running job (such as a failed one); Running when a job runs now.
func (s *Store) Statuses(ctx context.Context) ([]app.ValuationStatus, error) {
	rows, err := s.pool.Query(ctx, statusSQL, RevalueAccount{}.Kind())
	if err != nil {
		return nil, fmt.Errorf("loading valuation statuses: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanStatus)
	if err != nil {
		return nil, fmt.Errorf("loading valuation statuses: %w", err)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Account < out[j].Account })
	return out, nil
}

// Status returns account's valuation status, as Statuses does; an account
// never revalued and with nothing pending has a zero date and neither flag.
func (s *Store) Status(ctx context.Context, account ledger.AccountID) (app.ValuationStatus, error) {
	all, err := s.Statuses(ctx)
	if err != nil {
		return app.ValuationStatus{}, err
	}
	for _, st := range all {
		if st.Account == account {
			return st, nil
		}
	}
	return app.ValuationStatus{Account: account}, nil
}

// scanStatus reads one row of statusSQL.
func scanStatus(row pgx.CollectableRow) (app.ValuationStatus, error) {
	var account, through string
	var changed, dirty, waiting, running bool
	if err := row.Scan(&account, &through, &changed, &dirty, &waiting, &running); err != nil {
		return app.ValuationStatus{}, fmt.Errorf("reading a valuation status: %w", err)
	}
	var d kernel.Date
	if through != "" {
		var err error
		if d, err = kernel.ParseDate(through); err != nil {
			return app.ValuationStatus{}, fmt.Errorf("%w: valued-through date of %s: %w", ErrCorrupt, account, err)
		}
	}
	return app.ValuationStatus{
		Account: ledger.AccountID(account), ValuedThrough: d,
		Pending: changed || waiting || (dirty && !running), Running: running,
	}, nil
}

// jobsFailedSQL counts the jobs of a kind that have not finished and have
// already failed at least $2 attempts: River keeps the error of each failed
// attempt in river_job.errors.
const jobsFailedSQL = `
SELECT count(*) FROM river.river_job
WHERE kind = $1 AND state IN ('available', 'pending', 'scheduled', 'retryable', 'running')
  AND coalesce(array_length(errors, 1), 0) >= $2`

// JobsFailedAtLeast returns how many jobs of kind are still waiting to run
// again after failing at least failures attempts: a job that River keeps
// retrying and that has not got through. It reads the job queue valuation owns
// (D-36) for the audit outbox's check (D-211); a finished job, completed,
// cancelled or discarded, counts for none.
func (s *Store) JobsFailedAtLeast(ctx context.Context, kind string, failures int) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, jobsFailedSQL, kind, failures).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting the jobs of kind %s that failed %d times: %w", kind, failures, err)
	}
	return n, nil
}

// OldestJob returns when the oldest job of kind that isn't finished was enqueued, and
// whether there is one. It reads the job queue for whether the audit outbox is written at
// all (D-248).
func (s *Store) OldestJob(ctx context.Context, kind string) (time.Time, bool, error) {
	var at *time.Time
	err := s.pool.QueryRow(ctx, `
SELECT min(created_at) FROM river.river_job
WHERE kind = $1 AND state IN ('available', 'pending', 'scheduled', 'retryable', 'running')`, kind).Scan(&at)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("finding the oldest job of kind %s: %w", kind, err)
	}
	if at == nil {
		return time.Time{}, false, nil
	}
	return at.UTC(), true, nil
}
