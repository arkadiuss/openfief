package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// What one fief's page shows the owner of its orders beside the orders themselves. It is read
// from what the last run over the account's import noted (app.HandOrders.Match).

// HeldTransactions returns the transactions held for the fief's intents that the owner hasn't
// answered for, as HeldByHand finds them for one.
func (s *Store) HeldTransactions(ctx context.Context, fief fiefs.ID) ([]app.HeldTransaction, error) {
	return listed(ctx, s, "the transactions held for the fief", `
		SELECT t.intent_id, t.trade_id, t.says FROM (
			SELECT DISTINCT ON (h.intent_id, h.trade_id) h.account_id, h.intent_id, h.trade_id, h.says, h.told_at
			FROM execution.hand_told h JOIN execution.intent i USING (intent_id)
			WHERE i.fief_id = $1 AND h.kind = 'by_hand.held' ORDER BY h.intent_id, h.trade_id, h.seq DESC) t
		WHERE t.says <> '' AND NOT EXISTS (
			SELECT FROM execution.hand_answer a
			WHERE a.account_id = t.account_id AND a.trade_id = t.trade_id AND a.intent_id = t.intent_id
				AND (NOT a.lost OR (t.says IN ('lost', 'merged') AND (a.is_the_order OR a.answered_at >= t.told_at))))
		ORDER BY t.intent_id, t.trade_id`, func(row pgx.CollectableRow) (app.HeldTransaction, error) {
		var h app.HeldTransaction
		err := row.Scan(&h.Intent, &h.Trade, &h.Why)
		return h, err //nolint:wrapcheck // listed says what failed
	}, string(fief))
}

// MissingTransactions returns the fief's orders placed by hand of which the owner was told that
// units have no transaction. One that was filled, matched further or cancelled since has none
// missing, and neither has one whose day the owner corrected, until a run looks at it anew.
func (s *Store) MissingTransactions(ctx context.Context, fief fiefs.ID) ([]app.MissingTransaction, error) {
	return listed(ctx, s, "the fief's orders without a transaction", `
		SELECT p.intent_id, d.placed_on::text, d.units::text
		FROM execution.placed_by_hand p JOIN execution.intent i USING (intent_id) CROSS JOIN LATERAL (
			SELECT COALESCE((SELECT y.placed_on FROM execution.placed_day y WHERE y.intent_id = p.intent_id ORDER BY y.seq DESC LIMIT 1), p.placed_on) AS placed_on,
				trim_scale(i.units - COALESCE((SELECT sum(f.units) FROM execution.hand_fill f WHERE f.intent_id = p.intent_id), 0)) AS units) d
		WHERE i.fief_id = $1 AND i.state = 'routed'
			AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = p.intent_id AND o.state NOT IN ('working', 'partially_filled'))
			AND EXISTS (SELECT FROM execution.hand_told h WHERE h.intent_id = p.intent_id AND h.kind = 'by_hand.missing' AND h.says = d.placed_on::text || ', ' || d.units::text || ' left')
		ORDER BY p.intent_id`, func(row pgx.CollectableRow) (app.MissingTransaction, error) {
		var (
			m        app.MissingTransaction
			on, left string
		)
		if err := row.Scan(&m.Intent, &on, &left); err != nil {
			return m, err //nolint:wrapcheck // listed says what failed
		}
		var bad, worse error
		m.Placed, bad = kernel.ParseDate(on)
		m.Left, worse = kernel.ParseQuantity(left)
		return m, errors.Join(bad, worse)
	}, string(fief))
}

// BookedByHand returns the transactions matched to the fief's orders whose fill is booked to the
// fief, as the import had them then.
func (s *Store) BookedByHand(ctx context.Context, fief fiefs.ID) ([]app.HandFill, error) {
	return listed(ctx, s, "the fief's matches", `
		SELECT h.intent_id, h.trade_id, h.side, h.isin, h.symbol, h.units::text, h.total::text, h.currency, h.fee::text, h.fee_currency, h.dated::text
		FROM execution.hand_fill h JOIN execution.intent i USING (intent_id)
		WHERE i.fief_id = $1 AND EXISTS (SELECT FROM execution.fill f WHERE f.intent_id = h.intent_id AND f.execution_id = h.trade_id)
		ORDER BY h.matched_at, h.trade_id`, scanHandFill, string(fief))
}

// AtBroker returns the fief's orders that may be open at a broker, by the states that
// OpenOrdersByAccount counts them by. One the owner placed by hand is theirs to watch.
func (s *Store) AtBroker(ctx context.Context, fief fiefs.ID) ([]app.OpenOrder, error) {
	return listed(ctx, s, "the fief's open orders", `
		SELECT i.intent_id, COALESCE(o.broker_order_id, ''), COALESCE(o.account_id, p.account_id)
		FROM execution.intent i LEFT JOIN execution.broker_order o USING (intent_id) LEFT JOIN execution.placement p USING (intent_id)
		WHERE i.fief_id = $1 AND i.route <> 'by_hand'
			AND (o.state IN ('working', 'partially_filled') OR (o.intent_id IS NULL AND i.state = 'routed' AND p.state IN ('sending', 'unknown')))
		ORDER BY i.intent_id`, pgx.RowToStructByPos[app.OpenOrder], string(fief))
}

// SettledByOwner returns when the owner last settled each of the fief's orders on their word
// (KeepSettled), whether an approval named it since or not.
func (s *Store) SettledByOwner(ctx context.Context, fief fiefs.ID) (map[execution.IntentID]time.Time, error) {
	rows, err := s.db.Query(ctx, "SELECT intent_id, max(settled_at) FROM execution.settled_by_owner WHERE fief_id = $1 GROUP BY intent_id", string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the orders the owner settled: %w", err)
	}
	var (
		out = map[execution.IntentID]time.Time{}
		id  execution.IntentID
		at  time.Time
	)
	_, err = pgx.ForEachRow(rows, []any{&id, &at}, func() error {
		out[id] = at.UTC()
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the orders the owner settled: %w", err)
	}
	return out, nil
}
