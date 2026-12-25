package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
)

// tradingSchema is a schema of the agents' trading: only the core fills it, and a
// database may not have it yet.
type tradingSchema struct {
	// table is there once the schema is.
	table   string
	migrate func(ctx context.Context, pool *pgxpool.Pool) error
}

// tradingSchemas are the schemas a reset empties besides the dataset's own: a fief, an
// order or a simulated account that outlived the ledger it was made on would name
// holdings that are gone.
func tradingSchemas() []tradingSchema {
	return []tradingSchema{
		{table: "fiefs.schema_migrations", migrate: fiefspg.Migrate},
		{table: "execution.schema_migrations", migrate: executionpg.Migrate},
		{table: "simbroker.schema_migrations", migrate: simbrokerpg.Migrate},
	}
}

// tradingSchemasThere returns those the database has.
func tradingSchemasThere(ctx context.Context, tx pgx.Tx) ([]tradingSchema, error) {
	var out []tradingSchema
	for _, s := range tradingSchemas() {
		exists, err := tableExists(ctx, tx, s.table)
		if err != nil {
			return nil, err
		}
		if exists {
			out = append(out, s)
		}
	}
	return out, nil
}

// migrateTrading creates the schemas again, empty, for the core that runs while the
// demo is reset under it and migrates only when it starts.
func migrateTrading(ctx context.Context, pool *pgxpool.Pool, had []tradingSchema) error {
	errs := make([]error, 0, len(had))
	for _, s := range had {
		errs = append(errs, s.migrate(ctx, pool))
	}
	return errors.Join(errs...)
}
