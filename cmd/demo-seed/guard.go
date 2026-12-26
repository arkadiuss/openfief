package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// errBadMarker reports a demo marker whose seed or day doesn't parse.
var errBadMarker = errors.New("malformed demo marker")

// guardLock is the advisory lock key that serializes demo loaders on one
// database: "demo" in ASCII.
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
// at most one row, demo = true, and only this loader writes it.
const markerSQL = `
CREATE SCHEMA IF NOT EXISTS demo;
CREATE TABLE IF NOT EXISTS demo.marker (
    demo      boolean PRIMARY KEY CHECK (demo),
    seed      text NOT NULL,
    loaded_on date NOT NULL,
    loaded_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE demo.marker ADD COLUMN IF NOT EXISTS loader text NOT NULL DEFAULT '';`

// resetSQL drops everything the demo loaded, the ledger, valuation and portfolio
// schemas, and what agents traded on it (tradingSchemas), all of which migrate creates
// again, and the jobs still queued for it, revaluations and agents' wakes. River's own
// schema stays, so a core running on the database keeps its workers while the demo is
// reseeded under it (D-161); the loads that follow enqueue the revaluations again.
const resetSQL = `DROP SCHEMA IF EXISTS ledger, valuation, portfolio, fiefs, execution, simbroker, orchestration CASCADE;
DO $$ BEGIN
    IF to_regclass('river.river_job') IS NOT NULL THEN
        DELETE FROM river.river_job WHERE state::text IN ('available', 'scheduled', 'retryable');
    END IF;
END $$;`

// prepare decides, under the guard lock and before anything is written,
// what to do with the database (demo.DecideLoad), and does its part: it
// marks an empty database as a demo database, or empties a marked one for
// a reset. A refused database is left untouched. It also returns the schemas of the
// agents' trading that are bare then, whose tables migrate has to create.
func prepare(ctx context.Context, pool *pgxpool.Pool, cfg *config) (demo.LoadAction, []tradingSchema, error) {
	var (
		action demo.LoadAction
		bare   []tradingSchema
	)
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", guardLock); err != nil {
			return fmt.Errorf("taking the demo lock: %w", err)
		}
		st, err := inspect(ctx, tx)
		if err != nil {
			return err
		}
		if action, err = demo.DecideLoad(st, cfg.Reset, cfg.Loader); err != nil {
			return fmt.Errorf("demo guard: %w", err)
		}
		if bare, err = tradingSchemasToMigrate(ctx, tx, action); err != nil {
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
		// to_jsonb reads a marker written before it recorded its loader too.
		err := tx.QueryRow(ctx, `SELECT count(*) > 0, coalesce(max(to_jsonb(m) ->> 'loader'), '')
			FROM demo.marker m WHERE demo`).Scan(&st.Marked, &st.Loader)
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
func mark(ctx context.Context, tx pgx.Tx, action demo.LoadAction, had []tradingSchema, cfg *config) error {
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
		INSERT INTO demo.marker (demo, seed, loaded_on, loader) VALUES (true, $1, $2, $3)
		ON CONFLICT (demo) DO UPDATE SET seed = EXCLUDED.seed, loaded_on = EXCLUDED.loaded_on, loader = EXCLUDED.loader,
		    loaded_at = now()`,
		strconv.FormatUint(cfg.Seed, 10), cfg.Today.String(), cfg.Loader)
	if err != nil {
		return fmt.Errorf("writing the demo marker: %w", err)
	}
	return nil
}

// marker is what the demo marker says of the dataset a database holds: its
// seed, the day it was loaded for and the build of the loader that did, empty
// when that wasn't known.
type marker struct {
	seed   uint64
	day    kernel.Date
	loader string
}

// continuedBy reports whether cfg's load is a later day of the dataset m names,
// by the same build of the loader: that day has the same prices up to m's, so a
// load adds what is new. Another seed, build or an earlier day is another
// dataset.
func (m *marker) continuedBy(cfg *config) bool {
	return m.seed == cfg.Seed && m.loader == cfg.Loader && m.day.Before(cfg.Today)
}

// loadedDataset returns what the marker of a marked database says.
func loadedDataset(ctx context.Context, pool *pgxpool.Pool) (marker, error) {
	var m marker
	var seed, day string
	// to_jsonb reads a marker written before it recorded its loader too.
	if err := pool.QueryRow(ctx, `SELECT seed, loaded_on::text, coalesce(to_jsonb(m) ->> 'loader', '')
		FROM demo.marker m WHERE demo`).Scan(&seed, &day, &m.loader); err != nil {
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
