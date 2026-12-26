package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// KeepSale stores the owner's approval by, which the sale intent id was made on.
func (s *Store) KeepSale(ctx context.Context, id execution.IntentID, fief fiefs.ID, by fiefs.Approval) error {
	_, err := s.db.Exec(ctx, "INSERT INTO execution.owner_sale (intent_id, fief_id, approval_id) VALUES ($1, $2, $3)", string(id), string(fief), string(by))
	if err != nil {
		return fmt.Errorf("storing the sale's approval: %w", err)
	}
	return nil
}

// SalesOf returns the fief's sale intents that were made on the approval by, in ID order.
func (s *Store) SalesOf(ctx context.Context, fief fiefs.ID, by fiefs.Approval) ([]execution.IntentID, error) {
	rows, err := s.db.Query(ctx, "SELECT intent_id FROM execution.owner_sale WHERE approval_id = $1 AND fief_id = $2 ORDER BY intent_id", string(by), string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the approval's sales: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[execution.IntentID])
	if err != nil {
		return nil, fmt.Errorf("listing the approval's sales: %w", err)
	}
	return out, nil
}
