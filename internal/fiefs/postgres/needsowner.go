package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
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
		FROM fiefs.fief WHERE account_id <> '' GROUP BY account_id ORDER BY account_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs' accounts: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.AccountInUse])
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs' accounts: %w", err)
	}
	return out, nil
}

// UnvaluedFiefs reads the fiefs with a flow that UnvaluedFlows returns.
func (s *Store) UnvaluedFiefs(ctx context.Context, before time.Time) ([]app.UnvaluedFief, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.account_id, f.fief_id, min(c.at) FROM fiefs.cash_flow c JOIN fiefs.fief f USING (fief_id)
		WHERE c.moves_value AND c.at <= $1 AND f.state IN ('active', 'suspended')
			AND NOT EXISTS (SELECT FROM fiefs.flow_value v WHERE v.flow_id = c.flow_id)
		GROUP BY f.account_id, f.fief_id ORDER BY f.fief_id`, before)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs with no value: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.UnvaluedFief, error) {
		f, scanErr := pgx.RowToStructByPos[app.UnvaluedFief](row)
		f.Since = f.Since.UTC()
		return f, scanErr
	})
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs with no value: %w", err)
	}
	return out, nil
}

// NotStarted reads the fiefs that are approved, and those that went from approved to closed,
// which only an approval that lapsed does.
func (s *Store) NotStarted(ctx context.Context, before time.Time) ([]app.NotStarted, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.account_id, f.fief_id, a.at, f.state = 'closed'
		FROM fiefs.fief f CROSS JOIN LATERAL (
			SELECT max(d.decided_at) AS at FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event = 'approve') a
		WHERE a.at <= $1 AND (f.state = 'approved' OR f.state = 'closed' AND EXISTS (
			SELECT FROM fiefs.transition t WHERE t.fief_id = f.fief_id AND t.from_state = 'approved' AND t.to_state = 'closed'))
		ORDER BY f.fief_id`, before)
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs that didn't start: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.NotStarted, error) {
		n, scanErr := pgx.RowToStructByPos[app.NotStarted](row)
		n.Approved = n.Approved.UTC()
		return n, scanErr
	})
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs that didn't start: %w", err)
	}
	return out, nil
}

// FeesPastReserved reads the orders with a fill whose fee took it past its reservation.
func (s *Store) FeesPastReserved(ctx context.Context) ([]app.FeesPastReserved, error) {
	return s.ordersWith(ctx, fiefs.BreachFeePastReservation)
}

// FeesPastRule reads the orders with a fill whose fee the owner's rule doesn't explain.
func (s *Store) FeesPastRule(ctx context.Context) ([]app.FeesPastReserved, error) {
	return s.ordersWith(ctx, fiefs.BreachPastFeeRule)
}

// ordersWith reads the orders by the breaches of their fills. A fief books an execution
// ID once, so a breach has one booking.
func (s *Store) ordersWith(ctx context.Context, kind fiefs.Breach) ([]app.FeesPastReserved, error) {
	rows, err := s.db.Query(ctx, `
		SELECT k.account_id, k.fief_id, r.reservation_id, r.side = 'sell', r.symbol
		FROM fiefs.breach b JOIN fiefs.booking k USING (fief_id, execution_id) JOIN fiefs.reservation r USING (reservation_id)
		WHERE b.kind = $1
		GROUP BY k.account_id, k.fief_id, r.reservation_id ORDER BY min(b.raised_at), r.reservation_id`, kind)
	if err != nil {
		return nil, fmt.Errorf("listing the orders with a breach: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.FeesPastReserved])
	if err != nil {
		return nil, fmt.Errorf("listing the orders with a breach: %w", err)
	}
	return out, nil
}

// AnyIn reads the fiefs' states alone.
func (s *Store) AnyIn(ctx context.Context, states ...fiefs.State) (bool, error) {
	var found bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM fiefs.fief WHERE state = ANY ($1))", states).Scan(&found); err != nil {
		return false, fmt.Errorf("looking for fiefs by their state: %w", err)
	}
	return found, nil
}
