package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrBatchNotOpen reports a batch outcome for a batch that is not the
// instance's open one.
var ErrBatchNotOpen = errors.New("import batch is not open")

// ErrUnknownMode reports a stored mode that is not an ingest mode.
var ErrUnknownMode = errors.New("unknown ingest mode")

// Store is app.SyncStore, app.BindingStore, app.AccountBindings,
// app.BatchRecorder and app.BrokerAccountStore in PostgreSQL, in the ingest schema that Migrate
// creates.
type Store struct {
	pool DB
}

// DB is what Store runs its statements on: a *pgxpool.Pool, or anything that
// answers as one, such as the core's pool that joins the transaction a context
// carries.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var (
	_ app.SyncStore       = (*Store)(nil)
	_ app.BindingStore    = (*Store)(nil)
	_ app.BatchRecorder   = (*Store)(nil)
	_ app.AccountBindings = (*Store)(nil)
)

// New returns the store over pool. Run Migrate first.
func New(pool DB) *Store {
	return &Store{pool: pool}
}

// ClaimSync claims instance until until, unless an unexpired claim holds
// it at now, and returns its state; a new instance starts with none.
func (s *Store) ClaimSync(ctx context.Context, instance string, now, until time.Time) (app.SyncClaim, error) {
	rows, err := s.pool.Query(ctx, `
		INSERT INTO ingest.connector_instances AS i (instance, lease_until) VALUES ($1, $3)
		ON CONFLICT (instance) DO UPDATE SET lease_until = EXCLUDED.lease_until
			WHERE i.lease_until IS NULL OR i.lease_until <= $2
		RETURNING watermark, watermark_repository, watermark_signer, watermark_market_data, watermark_fief_instruments,
			failures, open_batch,
			(SELECT b.mode FROM ingest.import_batches b WHERE b.id = i.open_batch)`,
		instance, now, until)
	if err != nil {
		return app.SyncClaim{}, fmt.Errorf("claiming %s: %w", instance, err)
	}
	claim, err := pgx.CollectExactlyOneRow(rows, scanClaim)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SyncClaim{}, fmt.Errorf("%w: %s", app.ErrSyncRunning, instance)
	}
	if err != nil {
		return app.SyncClaim{}, fmt.Errorf("claiming %s: %w", instance, err)
	}
	return claim, nil
}

// ReleaseSync releases the claim on instance that holds it until until; a
// claim that lapsed and was taken since is left alone.
func (s *Store) ReleaseSync(ctx context.Context, instance string, until time.Time) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE ingest.connector_instances SET lease_until = NULL WHERE instance = $1 AND lease_until = $2`,
		instance, until); err != nil {
		return fmt.Errorf("releasing %s: %w", instance, err)
	}
	return nil
}

// KeepWatermark stores origin as instance's, and empties its watermark unless
// keep; what it then loads from the beginning counts as loading anew.
func (s *Store) KeepWatermark(ctx context.Context, instance string, origin ingest.WatermarkOrigin, keep bool) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE ingest.connector_instances SET watermark = CASE WHEN $6 THEN watermark ELSE '' END,
			catching_up_since = CASE WHEN $6 THEN catching_up_since END, watermark_repository = $2,
			watermark_signer = $3, watermark_market_data = $4, watermark_fief_instruments = $5
		WHERE instance = $1`,
		instance, origin.Repository, origin.Signer, origin.MarketData, origin.FiefInstruments, keep); err != nil {
		return fmt.Errorf("storing the origin of %s's watermark: %w", instance, err)
	}
	return nil
}

// scanClaim reads one row of ClaimSync's RETURNING.
func scanClaim(row pgx.CollectableRow) (app.SyncClaim, error) {
	var (
		c          app.SyncClaim
		open, mode *string
	)
	if err := row.Scan(&c.Watermark, &c.Origin.Repository, &c.Origin.Signer, &c.Origin.MarketData, &c.Origin.FiefInstruments, &c.Failures, &open, &mode); err != nil {
		return app.SyncClaim{}, fmt.Errorf("scanning: %w", err)
	}
	if open != nil && mode != nil {
		m, err := parseMode(*mode)
		if err != nil {
			return app.SyncClaim{}, err
		}
		c.Open = &app.OpenBatch{ID: ingest.BatchID(*open), Mode: m}
	}
	return c, nil
}

// parseMode parses a mode as ingest.Mode.String writes it.
func parseMode(s string) (ingest.Mode, error) {
	for _, m := range []ingest.Mode{ingest.ModeOpening, ingest.ModeTransactions} {
		if m.String() == s {
			return m, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownMode, s)
}

// StartBatch records b as instance's open sync batch, abandoning the open
// batch it replaces, in one database transaction.
func (s *Store) StartBatch(ctx context.Context, instance string, b app.OpenBatch, at time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE ingest.import_batches SET state = 'abandoned'
			WHERE state = 'open' AND id = (SELECT open_batch FROM ingest.connector_instances WHERE instance = $1)`,
			instance); err != nil {
			return fmt.Errorf("abandoning the open batch: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO ingest.import_batches (id, instance, source, mode, started_at) VALUES ($1, $2, $3, $4, $5)`,
			string(b.ID), instance, app.SourceSync, b.Mode.String(), at); err != nil {
			return fmt.Errorf("inserting: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE ingest.connector_instances SET open_batch = $2 WHERE instance = $1`,
			instance, string(b.ID)); err != nil {
			return fmt.Errorf("opening: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("starting batch %s of %s: %w", b.ID, instance, err)
	}
	return nil
}

// CompleteSync records b as completed when a ended, with the missing prices it
// tells of, stores the instance's
// watermark, next sync, since when it is catching up, anew after a sync that came long overdue, and released claim, or with a non-zero hold its
// claim renewed until hold (D-154), and appends a to its sync history, in
// one database transaction.
func (s *Store) CompleteSync(ctx context.Context, b *ingest.Batch, watermark string, a *ingest.SyncAttempt, hold time.Time) error {
	instance, next, at := a.Instance, a.NextSync, a.Ended
	var lease *time.Time
	if !hold.IsZero() {
		lease = &hold
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE ingest.import_batches SET state = 'completed', attempts = attempts + 1, last_attempt_at = $3,
				finished_at = $3, institution = $4, transactions = $5, assertions = $6, new = $7, new_versions = $8,
				unchanged = $9, failed_assertions = $10, problems = $11, unsupported = $12, accounts = $13,
				account_counts = $14, prices = $15
			WHERE id = $1 AND instance = $2 AND state = 'open'`,
			string(b.ID), instance, at, string(b.Institution), b.Transactions, b.Assertions, b.Imported.New,
			b.Imported.NewVersions, b.Imported.Unchanged, b.Imported.FailedAssertions, len(b.Problems),
			ingest.CountUnsupported(b.Problems), batchAccounts(b), accountCounts(b.PerAccount), b.Prices)
		if err != nil {
			return fmt.Errorf("completing: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrBatchNotOpen
		}
		if err := appendMissingPrices(ctx, tx, b); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE ingest.connector_instances SET watermark = $2, failures = 0,
				next_sync_at = $3, lease_until = $4, open_batch = NULL,
				catching_up_since = CASE WHEN $5 THEN coalesce(CASE WHEN next_sync_at > $7 THEN catching_up_since END, $6) END
			WHERE instance = $1`,
			instance, watermark, next, lease, a.CatchingUp, at, at.Add(-overdue)); err != nil {
			return fmt.Errorf("storing the watermark: %w", err)
		}
		return appendAttempt(ctx, tx, a)
	})
	if err != nil {
		return fmt.Errorf("completing batch %s of %s: %w", b.ID, instance, err)
	}
	return nil
}

// FailSync counts a, a failed attempt of the open batch a.Batch, stores the
// instance's failures, next sync and released claim, and appends a to its
// sync history, in one database transaction; the batch stays open.
func (s *Store) FailSync(ctx context.Context, a *ingest.SyncAttempt) error {
	instance, id, failures, next, at := a.Instance, a.Batch, a.Failures, a.NextSync, a.Ended
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE ingest.import_batches SET attempts = attempts + 1, last_attempt_at = $3
			WHERE id = $1 AND instance = $2 AND state = 'open'`,
			string(id), instance, at)
		if err != nil {
			return fmt.Errorf("counting the attempt: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrBatchNotOpen
		}
		if _, err := tx.Exec(ctx, `
			UPDATE ingest.connector_instances SET failures = $2, next_sync_at = $3, lease_until = NULL
			WHERE instance = $1`,
			instance, failures, next); err != nil {
			return fmt.Errorf("scheduling the retry: %w", err)
		}
		return appendAttempt(ctx, tx, a)
	})
	if err != nil {
		return fmt.Errorf("failing batch %s of %s: %w", id, instance, err)
	}
	return nil
}

// RecordBatch records b, a completed batch of instance that is not a sync,
// such as an upload or a manual entry, in the batch history: started and
// finished now, after one attempt, with its counts. Its source must be one
// the history knows (sync, file, upload, entry), and recording an ID again
// is an error.
func (s *Store) RecordBatch(ctx context.Context, instance string, b *ingest.Batch) error {
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO ingest.import_batches (id, instance, source, mode, started_at, state, attempts, last_attempt_at,
			institution, transactions, assertions, new, new_versions, unchanged, failed_assertions, problems, unsupported,
			finished_at, accounts, account_counts)
		VALUES ($1, $2, $3, $4, now(), 'completed', 1, now(), $5, $6, $7, $8, $9, $10, $11, $12, $13, now(), $14, $15)`,
		string(b.ID), instance, b.Source, b.Mode.String(), string(b.Institution), b.Transactions, b.Assertions,
		b.Imported.New, b.Imported.NewVersions, b.Imported.Unchanged, b.Imported.FailedAssertions, len(b.Problems),
		ingest.CountUnsupported(b.Problems), batchAccounts(b), accountCounts(b.PerAccount)); err != nil {
		return fmt.Errorf("recording batch %s of %s: %w", b.ID, instance, err)
	}
	return nil
}

// accountCount is one account's counts as the account_counts column keeps
// them (D-199).
type accountCount struct {
	Account          string `json:"account"`
	Transactions     int    `json:"transactions"`
	New              int    `json:"new"`
	NewVersions      int    `json:"newVersions"`
	Unchanged        int    `json:"unchanged"`
	FailedAssertions int    `json:"failedAssertions"`
}

// accountCounts returns counts as the account_counts column keeps them: a
// JSON array, never NULL for a batch that completes.
func accountCounts(counts []ingest.AccountCounts) []accountCount {
	out := make([]accountCount, 0, len(counts))
	for _, c := range counts {
		out = append(out, accountCount{
			Account: string(c.Account), Transactions: c.Transactions, New: c.New, NewVersions: c.NewVersions,
			Unchanged: c.Unchanged, FailedAssertions: c.FailedAssertions,
		})
	}
	return out
}

// batchAccounts returns the IDs of the accounts b booked into, as the
// accounts column keeps them: never NULL for a batch that completes, so an
// empty array tells "booked into none" from a batch completed before the
// column existed (D-109, D-140).
func batchAccounts(b *ingest.Batch) []string {
	out := make([]string, 0, len(b.Accounts))
	for _, a := range b.Accounts {
		out = append(out, string(a))
	}
	return out
}

// UnsupportedBatches returns each completed batch with rows OpenFief could
// not book yet (ingest.CountUnsupported), in instance then batch order.
func (s *Store) UnsupportedBatches(ctx context.Context) ([]ingest.BatchProblems, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, instance, unsupported FROM ingest.import_batches
		WHERE state = 'completed' AND unsupported > 0 ORDER BY instance, id`)
	if err != nil {
		return nil, fmt.Errorf("loading batches with unsupported rows: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ingest.BatchProblems, error) {
		var (
			b  ingest.BatchProblems
			id string
		)
		if scanErr := row.Scan(&id, &b.Instance, &b.Unsupported); scanErr != nil {
			return ingest.BatchProblems{}, fmt.Errorf("scanning: %w", scanErr)
		}
		b.Batch = ingest.BatchID(id)
		return b, nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading batches with unsupported rows: %w", err)
	}
	return out, nil
}

// overdue is how long after its next sync was due an instance still counts
// as catching up: long enough for a sync that waits for a worker or runs, and
// short enough that an instance no longer installed, which is never synced
// again, doesn't count for long.
const overdue = time.Hour

// longestCatchUp is how long an instance counts as catching up at most: one
// that says for a day that it has more to deliver may never end, and what its
// source stopped delivering must show as missing.
const longestCatchUp = 24 * time.Hour

// CatchingUp reports whether instance is still delivering what its source
// already holds, at now: its last sync left more for the next one, or its
// first one runs, which hasn't said yet. An instance whose syncs failed
// ingest.KeepsFailingAttempts times in a row, that is long overdue or that has caught up for a day, isn't
// catching up any more: what it lacks is missing.
func (s *Store) CatchingUp(ctx context.Context, instance string, now time.Time) (bool, error) {
	var catching bool
	err := s.pool.QueryRow(ctx, `
		SELECT coalesce(bool_or(CASE
			WHEN i.failures >= $3 THEN false
			WHEN i.catching_up_since IS NOT NULL THEN i.next_sync_at > $4 AND i.catching_up_since > $5
			ELSE i.lease_until > $2 AND NOT EXISTS (
				SELECT 1 FROM ingest.sync_attempts a WHERE a.instance = i.instance AND a.error_class IS NULL)
			END), false)
		FROM ingest.connector_instances i WHERE i.instance = $1`,
		instance, now, ingest.KeepsFailingAttempts, now.Add(-overdue), now.Add(-longestCatchUp)).Scan(&catching)
	if err != nil {
		return false, fmt.Errorf("loading whether %s is catching up: %w", instance, err)
	}
	return catching, nil
}

// SyncStates returns every instance's next sync, the zero time for one
// whose first attempt has not ended.
func (s *Store) SyncStates(ctx context.Context) ([]app.SyncState, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT instance, next_sync_at FROM ingest.connector_instances ORDER BY instance`)
	if err != nil {
		return nil, fmt.Errorf("loading sync states: %w", err)
	}
	states, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.SyncState, error) {
		var (
			st   app.SyncState
			next *time.Time
		)
		if scanErr := row.Scan(&st.Instance, &next); scanErr != nil {
			return app.SyncState{}, fmt.Errorf("scanning: %w", scanErr)
		}
		if next != nil {
			st.NextSync = *next
		}
		return st, nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading sync states: %w", err)
	}
	return states, nil
}

// Bind stores a connector binding of instance to account; an existing one
// keeps its time.
func (s *Store) Bind(ctx context.Context, instance string, account ledger.AccountID, at time.Time) error {
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO ingest.connector_bindings (instance, account_id, bound_at) VALUES ($1, $2, $3)
		ON CONFLICT (instance, account_id) DO NOTHING`, instance, string(account), at); err != nil {
		return fmt.Errorf("binding %s to %s: %w", instance, account, err)
	}
	return nil
}

// BoundAccounts returns the accounts instance is bound to, in ID order.
func (s *Store) BoundAccounts(ctx context.Context, instance string) ([]ledger.AccountID, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT account_id FROM ingest.connector_bindings WHERE instance = $1 ORDER BY account_id`, instance)
	if err != nil {
		return nil, fmt.Errorf("loading the bindings of %s: %w", instance, err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[ledger.AccountID])
	if err != nil {
		return nil, fmt.Errorf("loading the bindings of %s: %w", instance, err)
	}
	return ids, nil
}

// Bindings returns every connector binding, in instance then account
// order.
func (s *Store) Bindings(ctx context.Context) ([]ingest.Binding, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT instance, account_id FROM ingest.connector_bindings ORDER BY instance COLLATE "C", account_id COLLATE "C"`)
	if err != nil {
		return nil, fmt.Errorf("loading the connector bindings: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ingest.Binding, error) {
		var b ingest.Binding
		var account string
		if scanErr := row.Scan(&b.Instance, &account); scanErr != nil {
			return ingest.Binding{}, fmt.Errorf("scanning: %w", scanErr)
		}
		b.Account = ledger.AccountID(account)
		return b, nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading the connector bindings: %w", err)
	}
	return out, nil
}

// BoundInstances returns the connector instances bound to account, in name
// order.
func (s *Store) BoundInstances(ctx context.Context, account ledger.AccountID) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT instance FROM ingest.connector_bindings WHERE account_id = $1 ORDER BY instance`, string(account))
	if err != nil {
		return nil, fmt.Errorf("loading the bindings of account %s: %w", account, err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("loading the bindings of account %s: %w", account, err)
	}
	return names, nil
}

// LockLotEntries waits for every other transaction that holds the lock of the
// bond lot entries, and holds it until the one ctx's statements run in ends. One
// lock is enough: the owner is one person, and a series' terms are not an
// account's.
func (s *Store) LockLotEntries(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('ingest bond lot entries', 0))`); err != nil {
		return fmt.Errorf("locking the bond lot entries: %w", err)
	}
	return nil
}
