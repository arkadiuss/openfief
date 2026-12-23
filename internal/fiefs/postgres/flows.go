package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// UnvaluedFlows lists the flows that moved money and have no row in flow_value.
func (s *Store) UnvaluedFlows(ctx context.Context, fief fiefs.ID) ([]app.StoredFlow, error) {
	rows, err := s.db.Query(ctx, `
		SELECT c.flow_id, c.fief_id, c.kind, c.amount::text, f.currency, COALESCE(c.execution_id, ''), c.at
		FROM fiefs.cash_flow c JOIN fiefs.fief f USING (fief_id)
		WHERE c.moves_value AND ($1 = '' OR c.fief_id = $1) AND NOT EXISTS (SELECT FROM fiefs.flow_value v WHERE v.flow_id = c.flow_id)
		ORDER BY c.flow_id`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the flows: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanFlow)
	if err != nil {
		return nil, fmt.Errorf("listing the flows: %w", err)
	}
	return out, nil
}

// scanFlow reads one flow.
func scanFlow(row pgx.CollectableRow) (app.StoredFlow, error) {
	var (
		f                app.StoredFlow
		amount, currency string
	)
	if err := row.Scan(&f.ID, &f.Fief, &f.Kind, &amount, &currency, &f.Fill, &f.At); err != nil {
		return app.StoredFlow{}, fmt.Errorf("reading a flow: %w", err)
	}
	d := &decoder{}
	d.currency = decode(d, currency, kernel.ParseCurrency)
	f.Amount, f.At = d.money(amount), f.At.UTC()
	if d.err != nil {
		return app.StoredFlow{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return f, nil
}

// SaveFlowValue adds the flow's one row of flow_value.
func (s *Store) SaveFlowValue(ctx context.Context, id app.FlowID, v *app.FlowValue, at time.Time) error {
	n, err := nums(v.Before.Amount(), v.After.Amount(), v.Peak.Amount())
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, "INSERT INTO fiefs.flow_value (flow_id, value_before, value_after, peak_after, valued_at) VALUES ($1, $2, $3, $4, $5)",
		int64(id), n[0], n[1], n[2], at)
	if err != nil {
		return fmt.Errorf("writing a flow's value: %w", err)
	}
	return nil
}
