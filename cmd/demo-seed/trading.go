package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// tradingSchema is a schema of the agents' trading: only the core fills it, and a
// database may not have it yet.
type tradingSchema struct {
	name    string
	migrate func(ctx context.Context, pool *pgxpool.Pool) error
}

// tradingSchemas are the schemas a reset empties besides the dataset's own: a fief, an
// order, a simulated account or an agent's wake that outlived the ledger it was made on
// would name holdings that are gone.
func tradingSchemas() []tradingSchema {
	return []tradingSchema{
		{name: "fiefs", migrate: fiefspg.Migrate},
		{name: "execution", migrate: executionpg.Migrate},
		{name: "simbroker", migrate: simbrokerpg.Migrate},
		{name: "orchestration", migrate: orchestrationpg.Migrate},
	}
}

// tradingSchemasToMigrate returns those the loader creates the tables of: for a reset, which
// drops them, all the database has, and otherwise those that are bare, as a reset leaves
// them that ended before it migrated them (dropAll).
func tradingSchemasToMigrate(ctx context.Context, tx pgx.Tx, action demo.LoadAction) ([]tradingSchema, error) {
	var out []tradingSchema
	for _, s := range tradingSchemas() {
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT to_regnamespace($1) IS NOT NULL", s.name).Scan(&exists); err != nil {
			return nil, fmt.Errorf("looking for the schema %s: %w", s.name, err)
		}
		migrated, err := tableExists(ctx, tx, s.name+".schema_migrations")
		if err != nil {
			return nil, err
		}
		if exists && (action == demo.ResetAndLoad || !migrated) {
			out = append(out, s)
		}
	}
	return out, nil
}

// dropAll drops the demo's data (resetSQL), and leaves the schemas of the agents' trading
// that the database had bare: whatever becomes of this loader, the next one then knows
// that a core uses them.
func dropAll(ctx context.Context, tx pgx.Tx, had []tradingSchema) error {
	// The simulated broker of a running core locks the marker's row before its own tables, so
	// the reset locks the marker first too: the other way round, each could wait for the other.
	// It takes the whole table, since writing the marker may change that.
	if _, err := tx.Exec(ctx, "LOCK TABLE demo.marker IN ACCESS EXCLUSIVE MODE"); err != nil {
		return fmt.Errorf("locking the demo marker: %w", err)
	}
	if _, err := tx.Exec(ctx, resetSQL); err != nil {
		return fmt.Errorf("resetting the demo database: %w", err)
	}
	for _, s := range had {
		// The name comes from tradingSchemas, never from input.
		if _, err := tx.Exec(ctx, "CREATE SCHEMA "+s.name); err != nil {
			return fmt.Errorf("leaving the schema %s: %w", s.name, err)
		}
	}
	return nil
}

// migrateTrading creates the tables of the bare schemas again, empty, for the core that runs while the
// demo is reset under it and migrates only when it starts.
func migrateTrading(ctx context.Context, pool *pgxpool.Pool, bare []tradingSchema) error {
	errs := make([]error, 0, len(bare))
	for _, s := range bare {
		errs = append(errs, s.migrate(ctx, pool))
	}
	return errors.Join(errs...)
}
