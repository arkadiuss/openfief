package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.NeedsOwner = (*Store)(nil)

// listed reads the rows of sql with scan, saying what they are when it fails.
func listed[T any](ctx context.Context, s *Store, what, sql string, scan pgx.RowToFunc[T], args ...any) ([]T, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", what, err)
	}
	out, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", what, err)
	}
	return out, nil
}

// texts returns the accounts as the database takes them.
func texts(accounts []ledger.AccountID) []string {
	out := make([]string, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, string(a))
	}
	return out
}

// complete selects the last completed comparison, c, of each account a in $1.
const complete = `unnest($1::text[]) AS a (account_id) CROSS JOIN LATERAL (
	SELECT reconciliation_id, started_at FROM execution.reconciliation r
	WHERE r.account_id = a.account_id AND r.failed = '' ORDER BY r.reconciliation_id DESC LIMIT 1) c`

// DirectTrades reads the fills outside any fief by the broker's order, and the direct
// orders that a comparison found. The owner's answer to a kept fill books it in the same
// transaction, at the same time, which tells such a one from a direct trade.
func (s *Store) DirectTrades(ctx context.Context) ([]app.Trade, error) {
	return listed(ctx, s, "the direct trades", `
		WITH traded AS (
			SELECT o.account_id, COALESCE(NULLIF(o.broker_order_id, ''), 'fill ' || o.execution_id) AS name,
				(array_agg(o.side ORDER BY o.filled_at, o.execution_id))[1] AS side, (array_agg(o.symbol ORDER BY o.filled_at, o.execution_id))[1] AS symbol,
				count(*) AS fills, min(o.filled_at) AS first
			FROM execution.outside_fill o
			WHERE NOT EXISTS (SELECT FROM execution.kept_fill_answer w
				WHERE w.account_id = o.account_id AND w.execution_id = o.execution_id AND w.answered_at = o.booked_at)
			GROUP BY 1, 2
		), placed AS (
			SELECT r.account_id, d.broker_order_id AS name, min(d.symbol) AS symbol, min(d.since) AS first
			FROM execution.difference d JOIN execution.reconciliation r USING (reconciliation_id) WHERE d.kind = 'direct_order' GROUP BY 1, 2
		)
		SELECT account_id, name, COALESCE(t.side, ''), COALESCE(t.symbol, p.symbol, ''), COALESCE(t.fills, 0), COALESCE(t.first, p.first)
		FROM traded t FULL JOIN placed p USING (account_id, name) ORDER BY account_id, name`, scanTrade)
}

// OutsideFills reads the fills of fiefs that were over, by their intent.
func (s *Store) OutsideFills(ctx context.Context) ([]app.Trade, error) {
	return listed(ctx, s, "the fills of fiefs that are over", `
		SELECT account_id, intent_id, COALESCE(min(side), ''), COALESCE(min(symbol), ''), count(*), min(filled_at)
		FROM execution.unbooked_fill WHERE why = 'outside_fief' GROUP BY account_id, intent_id ORDER BY account_id, intent_id`, scanTrade)
}

// scanTrade reads one trade.
func scanTrade(row pgx.CollectableRow) (app.Trade, error) {
	t, err := pgx.RowToStructByPos[app.Trade](row)
	t.First = t.First.UTC()
	return t, err
}

// UnaccountedOrders reads the placements that were never answered, and what the last
// completed comparisons found of orders that the owner hasn't settled since. The first
// reason of an order stands.
func (s *Store) UnaccountedOrders(ctx context.Context, accounts []ledger.AccountID) ([]app.UnaccountedOrder, error) {
	return listed(ctx, s, "the orders nobody can account for", `
		SELECT DISTINCT ON (account_id, intent_id) account_id, intent_id, fief_id, why FROM (
			SELECT account_id, intent_id, fief_id, 'no_answer' AS why, 1 AS place FROM execution.placement WHERE state = 'unknown'
			UNION ALL
			SELECT a.account_id, d.intent_id, i.fief_id, CASE d.kind WHEN 'missing_fill' THEN 'missing_fills' ELSE 'forgotten' END, 2
			FROM `+complete+` JOIN execution.difference d USING (reconciliation_id) JOIN execution.intent i USING (intent_id)
			WHERE d.confirmed AND d.kind IN ('missing_fill', 'unknown_order') AND i.state = 'routed' -- one that is settled isn't any more
		) u ORDER BY account_id, intent_id, place, why`, pgx.RowToStructByPos[app.UnaccountedOrder], texts(accounts))
}

// HeldFills reads what Unresolved finds of every fief that a kept fill names, by itself or
// by the order it names. A fill is damaged when every report of it that holds a fief back
// waits for a repair.
func (s *Store) HeldFills(ctx context.Context) ([]app.HeldFill, error) {
	return listed(ctx, s, "the kept fills", `
		SELECT h.account_id, h.execution_id, bool_and(NOT EXISTS (SELECT FROM execution.unbooked_fill r
			WHERE r.account_id = h.account_id AND r.execution_id = h.execution_id AND r.intent_id = h.intent_id AND r.why NOT IN ('unreadable', 'outside_fief')))
		FROM (
			SELECT fief_id FROM execution.unbooked_fill WHERE why <> 'outside_fief' AND fief_id IS NOT NULL
			UNION
			SELECT n.fief_id FROM execution.unbooked_fill k JOIN execution.broker_order b USING (broker_order_id)
				JOIN execution.intent n ON n.intent_id = b.intent_id WHERE k.broker_order_id <> '' AND k.why <> 'outside_fief'
		) held CROSS JOIN LATERAL (`+unresolvedOf("held.fief_id")+`) h
		GROUP BY h.account_id, h.execution_id ORDER BY h.account_id, h.execution_id`, pgx.RowToStructByPos[app.HeldFill])
}

// LostReports reads the events that can't be read by the order they named, or each by itself
// when it named none, and each kept
// fill of an unknown intent that names no order of ours and isn't booked since.
func (s *Store) LostReports(ctx context.Context) ([]app.LostReport, error) {
	return listed(ctx, s, "the reports that can't be booked", `
		SELECT account_id, 'event ' || COALESCE(NULLIF(client_ref, ''), event_hash), count(*), min(received_at) FROM execution.unreadable_event GROUP BY 1, 2
		UNION ALL
		SELECT u.account_id, 'fill ' || u.execution_id, count(*), min(u.kept_at) FROM execution.unbooked_fill u
		WHERE u.why = 'unknown_intent'
			AND NOT EXISTS (SELECT FROM execution.broker_order o
				WHERE o.broker_order_id = u.broker_order_id AND o.broker_order_id <> '' AND u.account_id IN ('', o.account_id))
			AND NOT EXISTS (SELECT FROM execution.fill f WHERE f.account_id = u.account_id AND f.execution_id = u.execution_id)
			AND NOT EXISTS (SELECT FROM execution.outside_fill x WHERE x.account_id = u.account_id AND x.execution_id = u.execution_id)
		GROUP BY 1, 2 ORDER BY 1, 2`, func(row pgx.CollectableRow) (app.LostReport, error) {
		r, err := pgx.RowToStructByPos[app.LostReport](row)
		r.First = r.First.UTC()
		return r, err
	})
}

// OpenOrdersByAccount reads the orders by their own state, whatever their intents say. One the
// owner placed by hand is the owner's to watch.
func (s *Store) OpenOrdersByAccount(ctx context.Context) ([]app.OpenAt, error) {
	return listed(ctx, s, "the accounts with open orders", `
		SELECT open.account_id, count(*) FROM (
			SELECT account_id, intent_id FROM execution.broker_order WHERE state IN ('working', 'partially_filled')
			UNION
			SELECT account_id, intent_id FROM execution.placement p WHERE state IN ('sending', 'unknown')
				AND EXISTS (SELECT FROM execution.intent i WHERE i.intent_id = p.intent_id AND i.state = 'routed')
				AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = p.intent_id)
		) open JOIN execution.intent i USING (intent_id) WHERE i.route <> 'by_hand'
		GROUP BY account_id ORDER BY account_id`, pgx.RowToStructByPos[app.OpenAt])
}

// LastCompared reads the times and the outcomes of the comparisons alone.
func (s *Store) LastCompared(ctx context.Context, accounts []ledger.AccountID) ([]app.Compared, error) {
	return listed(ctx, s, "the comparisons", `
		SELECT a.account_id, (SELECT c.started_at FROM execution.reconciliation c
				WHERE c.account_id = a.account_id AND c.failed = '' ORDER BY c.reconciliation_id DESC LIMIT 1),
			COALESCE((SELECT l.failed FROM execution.reconciliation l WHERE l.account_id = a.account_id ORDER BY l.reconciliation_id DESC LIMIT 1), '')
		FROM unnest($1::text[]) AS a (account_id) ORDER BY a.account_id`, func(row pgx.CollectableRow) (app.Compared, error) {
		var (
			c  app.Compared
			at *time.Time
		)
		err := row.Scan(&c.Account, &at, &c.Failed)
		if at != nil {
			c.Complete = at.UTC()
		}
		return c, err //nolint:wrapcheck // listed says what failed
	}, texts(accounts))
}

// StandingDifferences reads the confirmed differences that are neither a direct order
// (DirectTrades) nor of an order nobody can account for (UnaccountedOrders).
func (s *Store) StandingDifferences(ctx context.Context, accounts []ledger.AccountID) ([]app.StandingDifference, error) {
	return listed(ctx, s, "the differences", `
		SELECT a.account_id, d.kind, d.client_ref, COALESCE(d.isin, ''), COALESCE(d.symbol, ''), COALESCE(d.currency, '')
		FROM `+complete+` JOIN execution.difference d USING (reconciliation_id)
		WHERE d.confirmed AND d.kind NOT IN ('direct_order', 'missing_fill', 'unknown_order')
		ORDER BY a.account_id, d.seq`, pgx.RowToStructByPos[app.StandingDifference], texts(accounts))
}

// UnsoldSales reads the sales that are over by their rows: one with an order by what the order
// filled, as its cancel confirmed it or its fills came, and one with none as released.
func (s *Store) UnsoldSales(ctx context.Context) ([]app.UnsoldSale, error) {
	return listed(ctx, s, "the sales with units unsold", `
		SELECT i.intent_id, i.fief_id, i.symbol FROM execution.intent i LEFT JOIN execution.broker_order o USING (intent_id)
		WHERE i.origin = $1 AND COALESCE(o.changed_at, i.changed_at) >= i.expires_at
			AND CASE WHEN o.intent_id IS NULL THEN i.state = 'released' ELSE o.state IN ('cancelled', 'committed', 'reconciled') END
			AND i.units > GREATEST(COALESCE(o.confirmed_filled, 0), (SELECT COALESCE(sum(f.units), 0) FROM execution.fill f WHERE f.intent_id = i.intent_id))
			AND NOT EXISTS (SELECT FROM execution.placement p JOIN execution.cancel_request c USING (account_id, client_ref)
				WHERE p.intent_id = i.intent_id AND c.event = 'cancel')
		ORDER BY i.intent_id`, pgx.RowToStructByPos[app.UnsoldSale], string(execution.OriginSellAll))
}
