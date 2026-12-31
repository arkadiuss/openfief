package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/demo"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
	modelspg "github.com/arkadiuss/openfief/internal/modelrouter/postgres"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// coreSchema is a schema that the core fills and the loader doesn't, but for the model
// settings: a database may not have it yet.
type coreSchema struct {
	name    string
	migrate func(ctx context.Context, pool *pgxpool.Pool) error
}

// coreSchemas are the schemas a reset empties besides the dataset's own, in the order the
// core migrates them: a fief, an order or an open item that outlived the ledger it was made on
// would name holdings that are gone, and the audit log holds the new demo's history alone.
func coreSchemas() []coreSchema {
	return []coreSchema{
		{name: "identity", migrate: migrateIdentity},
		{name: "ingest", migrate: ingestpg.Migrate},
		{name: "attention", migrate: attentionpg.Migrate},
		{name: "modelrouter", migrate: modelspg.Migrate},
		{name: "thesis", migrate: thesispg.Migrate},
		{name: "fiefs", migrate: fiefspg.Migrate},
		{name: "execution", migrate: executionpg.Migrate},
		{name: "simbroker", migrate: simbrokerpg.Migrate},
		{name: "orchestration", migrate: orchestrationpg.Migrate},
	}
}

// migrateIdentity creates identity's tables again and notes that the grants' cutover is done
// (D-209). The core gives every script token and view plugin without a grant the household's once,
// at its first start: after a reset under a running core, its next start would take the new demo for
// one from before the grants, and give it to a token that was issued without any. An emptied demo has
// no token that it is owed to.
func migrateIdentity(ctx context.Context, pool *pgxpool.Pool) error {
	if err := identitypg.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("identity: %w", err)
	}
	if _, err := identitypg.New(pool).MarkGrantCutover(ctx, time.Now().UTC()); err != nil {
		return fmt.Errorf("identity: %w", err)
	}
	return nil
}

// coreSchemasToMigrate returns those the loader creates the tables of: for a reset, which
// drops them, all the database has, and otherwise those that are bare, as a reset leaves
// them that ended before it migrated them (dropAll). For a reset it locks the marker first, so
// a schema that whoever had the marker creates until then is among them.
func coreSchemasToMigrate(ctx context.Context, tx pgx.Tx, action demo.LoadAction) ([]coreSchema, error) {
	if action == demo.ResetAndLoad {
		if err := lockMarker(ctx, tx); err != nil {
			return nil, err
		}
	}
	var out []coreSchema
	for _, s := range coreSchemas() {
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

// lockMarker locks the marker for a reset. The simulated broker of a running core locks the
// marker's row before its own tables, so the reset locks the marker first too: the other way round,
// each could wait for the other. It takes the whole table, since writing the marker may change that.
func lockMarker(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "LOCK TABLE demo.marker IN ACCESS EXCLUSIVE MODE"); err != nil {
		return fmt.Errorf("locking the demo marker: %w", err)
	}
	return nil
}

// dropAll drops the demo's data (resetSQL), with the marker locked (lockMarker), and leaves the core's schemas
// that the database had bare: whatever becomes of this loader, the next one then knows
// that a core uses them.
func dropAll(ctx context.Context, tx pgx.Tx, had []coreSchema) error {
	if _, err := tx.Exec(ctx, resetSQL); err != nil {
		return fmt.Errorf("resetting the demo database: %w", err)
	}
	for _, s := range had {
		// The name comes from coreSchemas, never from input.
		if _, err := tx.Exec(ctx, "CREATE SCHEMA "+s.name); err != nil {
			return fmt.Errorf("leaving the schema %s: %w", s.name, err)
		}
	}
	return nil
}

// migrateCore creates the tables of the bare schemas again, empty, for the core that runs while the
// demo is reset under it and migrates only when it starts.
func migrateCore(ctx context.Context, pool *pgxpool.Pool, bare []coreSchema) error {
	errs := make([]error, 0, len(bare))
	for _, s := range bare {
		errs = append(errs, s.migrate(ctx, pool))
	}
	return errors.Join(errs...)
}
