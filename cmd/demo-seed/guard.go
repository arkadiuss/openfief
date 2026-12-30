package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// errBadMarker reports a demo marker whose seed or day doesn't parse.
var errBadMarker = errors.New("malformed demo marker")

// guardLock is the advisory lock key that serializes demo loaders, and the run
// that plays the agent's history, on one database: "demo" in ASCII.
const guardLock int64 = 0x64656d6f

// dataTables are the tables whose rows count as ledger, valuation or sleeve data:
// a database with any of them is not empty.
func dataTables() []string {
	return []string{
		"portfolio.sleeves", "ledger.accounts", "ledger.transaction_versions",
		"valuation.prices", "valuation.fx_rates", "valuation.index_readings",
		"valuation.bond_terms", "valuation.tax_wrappers",
	}
}

// markerSQL creates the demo schema and its marker table. The table holds
// at most one row, demo = true, and only this loader writes it, but for
// history_complete, which the run that plays the agent's history sets to true.
// That column is false from a load that a history follows, and null from one
// that none does. load_complete is false from the start of a load until the
// whole dataset is in, and null in a marker from before it was recorded, whose
// load is taken as complete. The column loader holds demo.Version; before the versions it
// held the build of the loader.
const markerSQL = `
CREATE SCHEMA IF NOT EXISTS demo;
CREATE TABLE IF NOT EXISTS demo.marker (
    demo      boolean PRIMARY KEY CHECK (demo),
    seed      text NOT NULL,
    loaded_on date NOT NULL,
    loaded_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE demo.marker ADD COLUMN IF NOT EXISTS loader text NOT NULL DEFAULT '';
ALTER TABLE demo.marker ADD COLUMN IF NOT EXISTS history_complete boolean;
ALTER TABLE demo.marker ADD COLUMN IF NOT EXISTS load_complete boolean;`

// resetSQL drops everything a demo holds: the ledger, valuation and portfolio
// schemas, and all of the core's own (coreSchemas), the owner's passkey, the
// settings and the audit log with them, so a demo starts from an empty database
// (D-300). migrate creates them again. It also deletes the jobs still queued,
// revaluations and agents' wakes. River's own schema stays, so a core running
// on the database keeps its workers while the demo is reseeded under it (D-161);
// the loads that follow enqueue the revaluations again.
const resetSQL = `DROP SCHEMA IF EXISTS ledger, valuation, portfolio, identity, ingest, attention, modelrouter, thesis, fiefs, execution, simbroker, orchestration CASCADE;
DO $$ BEGIN
    IF to_regclass('river.river_job') IS NOT NULL THEN
        DELETE FROM river.river_job WHERE state::text IN ('available', 'scheduled', 'retryable');
    END IF;
END $$;`

// alone runs do while no other loader, and no run that plays the agent's
// history, works on the database: it holds the guard lock on a connection of its
// own until do returns, and waits for whoever has it.
func alone(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, do func(ctx context.Context) error) error {
	conn, err := pgx.ConnectConfig(ctx, pool.Config().ConnConfig)
	if err != nil {
		return fmt.Errorf("connecting for the demo lock: %w", err)
	}
	// Closing the connection gives the lock back.
	defer func() {
		if closeErr := conn.Close(context.WithoutCancel(ctx)); closeErr != nil {
			log.Warn("closing the connection with the demo lock", "error", kernel.LogSafe(closeErr, context.Canceled, context.DeadlineExceeded))
		}
	}()
	var free bool
	if err = conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", guardLock).Scan(&free); err == nil && !free {
		log.Info("another run loads this demo or plays its history; waiting until it ends")
		_, err = conn.Exec(ctx, "SELECT pg_advisory_lock($1)", guardLock)
	}
	if err != nil {
		return fmt.Errorf("taking the demo lock: %w", err)
	}
	return do(ctx)
}

// prepare decides, before anything is written,
// what to do with the database (demo.DecideLoad), and does its part: it
// marks an empty database as a demo database, or empties a marked one for
// a reset. A refused database is left untouched. It also returns the schemas of the
// core that are bare then, whose tables migrate has to create. It is called with
// the guard lock held (alone).
func prepare(ctx context.Context, pool *pgxpool.Pool, cfg *config) (demo.LoadAction, []coreSchema, error) {
	var (
		action demo.LoadAction
		bare   []coreSchema
	)
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		st, err := inspect(ctx, tx)
		if err != nil {
			return err
		}
		if action, err = demo.DecideLoad(st, demo.LoadRequest{Reset: cfg.Reset, Version: cfg.Version, History: cfg.History}); err != nil {
			return fmt.Errorf("demo guard: %w", err)
		}
		if bare, err = coreSchemasToMigrate(ctx, tx, action); err != nil {
			return err
		}
		return mark(ctx, tx, action, bare, cfg)
	})
	if err != nil {
		return 0, nil, fmt.Errorf("checking the database: %w", err)
	}
	return action, bare, nil
}

// inspect reads what prepare decides on: the demo marker and the rows of
// ledger and valuation data.
func inspect(ctx context.Context, tx pgx.Tx) (demo.DatabaseState, error) {
	var st demo.DatabaseState
	exists, err := tableExists(ctx, tx, "demo.marker")
	if err != nil {
		return st, err
	}
	if exists {
		// to_jsonb reads a marker written before it had these columns too.
		err := tx.QueryRow(ctx, `SELECT count(*) > 0, coalesce(max(to_jsonb(m) ->> 'loader'), ''),
				coalesce(bool_and((to_jsonb(m) ->> 'history_complete')::boolean), false),
				coalesce(bool_or(NOT (to_jsonb(m) ->> 'load_complete')::boolean), false)
			FROM demo.marker m WHERE demo`).Scan(&st.Marked, &st.Version, &st.HistoryComplete, &st.Incomplete)
		if err != nil {
			return st, fmt.Errorf("reading the demo marker: %w", err)
		}
	}
	for _, table := range dataTables() {
		exists, err := tableExists(ctx, tx, table)
		if err != nil {
			return st, err
		}
		if !exists {
			continue
		}
		var n int64
		// table comes from dataTables, never from input.
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			return st, fmt.Errorf("counting %s: %w", table, err)
		}
		st.Rows += n
	}
	return st, nil
}

// tableExists reports whether the schema-qualified table exists.
func tableExists(ctx context.Context, tx pgx.Tx, table string) (bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
		return false, fmt.Errorf("looking for %s: %w", table, err)
	}
	return exists, nil
}

// mark does action's part in tx: it writes the demo marker for a fresh
// load, and for a reset also drops the demo's data, leaving the schemas had bare.
// The marker says that the load isn't complete, until completes says that it is.
func mark(ctx context.Context, tx pgx.Tx, action demo.LoadAction, had []coreSchema, cfg *config) error {
	switch action {
	case demo.LoadAgain:
		return nil
	case demo.ResetAndLoad:
		if err := dropAll(ctx, tx, had); err != nil {
			return err
		}
	case demo.LoadFresh:
	}
	if _, err := tx.Exec(ctx, markerSQL); err != nil {
		return fmt.Errorf("creating the demo marker: %w", err)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO demo.marker (demo, seed, loaded_on, loader, history_complete, load_complete) VALUES (true, $1, $2, $3, CASE WHEN $4 THEN false END, false)
		ON CONFLICT (demo) DO UPDATE SET seed = EXCLUDED.seed, loaded_on = EXCLUDED.loaded_on, loader = EXCLUDED.loader,
		    history_complete = EXCLUDED.history_complete, load_complete = false, loaded_at = now()`,
		strconv.FormatUint(cfg.Seed, 10), cfg.Today.String(), cfg.Version, cfg.History)
	if err != nil {
		return fmt.Errorf("writing the demo marker: %w", err)
	}
	return nil
}

// completes notes in the marker that the whole dataset is in. Without it the next
// run of the loader empties the demo and loads it again.
func completes(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, "UPDATE demo.marker SET load_complete = true WHERE demo"); err != nil {
		return fmt.Errorf("noting that the demo is loaded: %w", err)
	}
	return nil
}

// marker is what the demo marker says of the dataset a database holds: its
// seed, the day it was loaded for and the version it was loaded with, empty
// when it doesn't say.
type marker struct {
	seed    uint64
	day     kernel.Date
	version string
}

// continuedBy reports whether cfg's load is a later day of the dataset m names,
// of the same version: that day has the same prices up to m's, so a load adds
// what is new. Another seed or version or an earlier day is another
// dataset.
func (m *marker) continuedBy(cfg *config) bool {
	return m.seed == cfg.Seed && m.version == cfg.Version && m.day.Before(cfg.Today)
}

// loadedDataset returns what the marker of a marked database says.
func loadedDataset(ctx context.Context, pool *pgxpool.Pool) (marker, error) {
	var m marker
	var seed, day string
	// to_jsonb reads a marker written before it recorded its version too.
	if err := pool.QueryRow(ctx, `SELECT seed, loaded_on::text, coalesce(to_jsonb(m) ->> 'loader', '')
		FROM demo.marker m WHERE demo`).Scan(&seed, &day, &m.version); err != nil {
		return marker{}, fmt.Errorf("reading the demo marker: %w", err)
	}
	var err1, err2 error
	m.seed, err1 = strconv.ParseUint(seed, 10, 64)
	m.day, err2 = kernel.ParseDate(day)
	if err := errors.Join(err1, err2); err != nil {
		return marker{}, fmt.Errorf("%w: %w", errBadMarker, err)
	}
	return m, nil
}
