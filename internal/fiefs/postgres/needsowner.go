package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

var _ app.NeedsOwner = (*Store)(nil)

// SuspendedFiefs reads the suspended fiefs with their owner's last re-approval.
func (s *Store) SuspendedFiefs(ctx context.Context) ([]app.SuspendedFief, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.fief_id, f.agent_id, f.sleeve_id, f.account_id, f.suspension,
			(SELECT max(d.decided_at) FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event = 'reapprove')
		FROM fiefs.fief f WHERE f.state = 'suspended' ORDER BY f.fief_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the suspended fiefs: %w", err)
	}
	var (
		out []app.SuspendedFief
		f   app.SuspendedFief
		at  *time.Time
	)
	_, err = pgx.ForEachRow(rows, []any{&f.Fief, &f.Agent, &f.Sleeve, &f.Account, &f.Why, &at}, func() error {
		f.Reapproved = time.Time{}
		if at != nil {
			f.Reapproved = at.UTC()
		}
		out = append(out, f)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the suspended fiefs: %w", err)
	}
	return out, nil
}

// AccountsInUse reads the accounts by the fiefs' states and modes.
func (s *Store) AccountsInUse(ctx context.Context) ([]app.AccountInUse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT account_id, bool_or(state = 'active' AND mode IN ('approve_each', 'autotrade'))
		FROM fiefs.fief WHERE account_id <> '' AND `+leaseIsOut+` GROUP BY account_id ORDER BY account_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs' accounts: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.AccountInUse])
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs' accounts: %w", err)
	}
	return out, nil
}
