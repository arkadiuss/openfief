package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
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
// running job (such as a failed one); Running when a job runs now; and
// Missing what its holdings lack on the day after its valued-through date.
func (s *Store) Statuses(ctx context.Context) ([]app.ValuationStatus, error) {
	rows, err := s.pool.Query(ctx, statusSQL, RevalueAccount{}.Kind())
	if err != nil {
		return nil, fmt.Errorf("loading valuation statuses: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanStatus)
	if err != nil {
		return nil, fmt.Errorf("loading valuation statuses: %w", err)
	}
	missing, err := s.missingInputs(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Missing = missing[out[i].Account]
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Account < out[j].Account })
	return out, nil
}

// missingInputs returns, by account, what its holdings lack on the day after
// its valued-through date, in instrument order.
func (s *Store) missingInputs(ctx context.Context) (map[ledger.AccountID][]app.MissingInput, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT v.account_id, v.isin, v.symbol, v.date::text, v.missing, coalesce(v.missing_index, ''), coalesce(v.missing_month::text, ''),
			coalesce(ss.source, '')
		FROM valuation.account_status s
		JOIN valuation.holding_valuations v ON v.account_id = s.account_id AND v.date = s.valued_through + 1
		LEFT JOIN valuation.series_sources ss ON ss.kind = 'index_readings' AND ss.key = v.missing_index
		WHERE v.missing IS NOT NULL
		ORDER BY v.account_id, v.isin, v.symbol COLLATE "C", v.basis`)
	if err != nil {
		return nil, fmt.Errorf("loading missing inputs: %w", err)
	}
	out := map[ledger.AccountID][]app.MissingInput{}
	var account, isin, symbol, day, reason, index, month, source string
	_, err = pgx.ForEachRow(rows, []any{&account, &isin, &symbol, &day, &reason, &index, &month, &source}, func() error {
		m, decodeErr := decodeMissing(isin, symbol, day, reason, index, month)
		if decodeErr != nil {
			return fmt.Errorf("%w: missing input of %s: %w", ErrCorrupt, account, decodeErr)
		}
		m.Source = source
		out[ledger.AccountID(account)] = append(out[ledger.AccountID(account)], m)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading missing inputs: %w", err)
	}
	return out, nil
}

// decodeMissing decodes the columns of a stored valuation that lacks an
// input.
func decodeMissing(isin, symbol, day, reason, index, month string) (app.MissingInput, error) {
	i, err1 := ledger.ParseISIN(isin)
	d, err2 := kernel.ParseDate(day)
	r, err3 := valuation.ParseMissingReason(reason)
	m, err4 := parseReading(index, month)
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return app.MissingInput{}, err
	}
	return app.MissingInput{Instrument: ledger.Instrument{ISIN: i, Symbol: symbol}, Date: d, Reason: r, Reading: m}, nil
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

// unfinishedSQL is of a job that isn't finished: neither completed, cancelled nor discarded.
const unfinishedSQL = "state IN ('available', 'pending', 'scheduled', 'retryable', 'running')"

// StuckJobs are the jobs of a kind that still wait after too much: how many, and how many of
// them MarkRefused marked.
type StuckJobs struct{ Waiting, Refused int }

// JobsStuck returns how many jobs of kind still wait to be done after failing at
// least failures attempts, or for longer than waited: jobs that River keeps
// retrying and that have not got through. River keeps the error of each failed
// attempt in river_job.errors. It reads the job queue valuation owns (D-36) for
// the audit outbox's check (D-211).
func (s *Store) JobsStuck(ctx context.Context, kind string, failures int, waited time.Duration) (StuckJobs, error) {
	var n StuckJobs
	if err := s.pool.QueryRow(ctx, `
SELECT count(*), count(*) FILTER (WHERE metadata ? '`+refusedKey+`') FROM river.river_job
WHERE kind = $1 AND `+unfinishedSQL+`
  AND (coalesce(array_length(errors, 1), 0) >= $2 OR created_at < now() - $3 * interval '1 millisecond')`,
		kind, failures, waited.Milliseconds()).Scan(&n.Waiting, &n.Refused); err != nil {
		return StuckJobs{}, fmt.Errorf("counting the jobs of kind %s that are stuck: %w", kind, err)
	}
	return n, nil
}

// OldestJob returns for how long the oldest job of kind that isn't finished has waited, by
// the database's clock, and 0 when there is none. It reads the job queue for whether the
// audit outbox is written at all (D-248).
func (s *Store) OldestJob(ctx context.Context, kind string) (time.Duration, error) {
	var ms int64
	if err := s.pool.QueryRow(ctx, `
SELECT coalesce(floor(extract(epoch FROM now() - min(created_at)) * 1000), 0)::bigint FROM river.river_job
WHERE kind = $1 AND `+unfinishedSQL, kind).Scan(&ms); err != nil {
		return 0, fmt.Errorf("finding the oldest job of kind %s: %w", kind, err)
	}
	return max(0, time.Duration(ms)*time.Millisecond), nil
}

// WaitingJob is a job that isn't finished, with its arguments in JSON.
type WaitingJob struct {
	ID   int64
	Args []byte
}

// WaitingJobs returns up to limit jobs of kind that aren't finished, in the order of their
// IDs from the lowest, without those named. It returns one that runs too: the core that runs
// it may be dead. It reads the job queue for the audit outbox's writer (D-211).
func (s *Store) WaitingJobs(ctx context.Context, kind string, without []int64, limit int) ([]WaitingJob, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, args FROM river.river_job
WHERE kind = $1 AND `+unfinishedSQL+` AND id <> ALL(coalesce($2::bigint[], '{}')) ORDER BY id LIMIT $3`, kind, without, limit)
	if err != nil {
		return nil, fmt.Errorf("reading the jobs of kind %s that wait: %w", kind, err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[WaitingJob])
	if err != nil {
		return nil, fmt.Errorf("reading the jobs of kind %s that wait: %w", kind, err)
	}
	return out, nil
}

// refusedKey marks a job, in its metadata, whose work is refused for what the job says.
const refusedKey = "openfief:refused"

// MarkRefused marks the jobs as refused for what they say, so that trying them again won't
// do. They stay unfinished, and JobsStuck tells them from those that wait for an outage.
func (s *Store) MarkRefused(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `
UPDATE river.river_job SET metadata = metadata || '{"`+refusedKey+`": true}'
WHERE id = ANY($1) AND NOT metadata ? '`+refusedKey+`' AND `+unfinishedSQL, ids); err != nil {
		return fmt.Errorf("marking jobs as refused: %w", err)
	}
	return nil
}

// FinishJobs marks the jobs completed, whatever River makes of them: what they are for is
// done. A worker that is at one of them changes nothing of that when it ends, whether it
// failed or not.
func (s *Store) FinishJobs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `
UPDATE river.river_job SET state = 'completed', finalized_at = now() WHERE id = ANY($1) AND `+unfinishedSQL, ids); err != nil {
		return fmt.Errorf("finishing jobs: %w", err)
	}
	return nil
}
