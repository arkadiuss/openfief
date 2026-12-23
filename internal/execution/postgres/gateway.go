package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.GatewayStore = (*Store)(nil)

const readPlacements = "SELECT intent_id, fief_id, account_id, client_ref, state, attempt, deadline FROM execution.placement"

// scanPlacement reads one row of readPlacements.
func scanPlacement(row pgx.CollectableRow) (app.Placement, error) {
	var p app.Placement
	if err := row.Scan(&p.Intent, &p.Fief, &p.Account, &p.Ref, &p.State, &p.Attempt, &p.Deadline); err != nil {
		return app.Placement{}, fmt.Errorf("scanning a placement: %w", err)
	}
	return p, nil
}

// placements runs a query of readPlacements.
func (s *Store) placements(ctx context.Context, sql string, args ...any) ([]app.Placement, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("reading placements: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanPlacement)
	if err != nil {
		return nil, fmt.Errorf("reading placements: %w", err)
	}
	return out, nil
}

// placement returns the one placement of a query of readPlacements.
func (s *Store) placement(ctx context.Context, sql string, args ...any) (app.Placement, error) {
	found, err := s.placements(ctx, sql, args...)
	if err != nil {
		return app.Placement{}, err
	}
	if len(found) == 0 {
		return app.Placement{}, app.ErrNoPlacement
	}
	return found[0], nil
}

// changed runs a statement, and says whether it changed a row.
func (s *Store) changed(ctx context.Context, doing, sql string, args ...any) (bool, error) {
	tag, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("%s: %w", doing, err)
	}
	return tag.RowsAffected() > 0, nil
}

// Begin stores the first placement of an intent, unless there is one.
func (s *Store) Begin(ctx context.Context, p *app.Placement, at time.Time) (bool, error) {
	return s.changed(ctx, "adding the placement", `
		INSERT INTO execution.placement (intent_id, fief_id, account_id, client_ref, state, attempt, deadline, created_at, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8) ON CONFLICT (intent_id) DO NOTHING`,
		string(p.Intent), string(p.Fief), string(p.Account), string(p.Ref), string(p.State), p.Attempt, p.Deadline, at)
}

// Placement returns the intent's placement.
func (s *Store) Placement(ctx context.Context, id execution.IntentID) (app.Placement, error) {
	return s.placement(ctx, readPlacements+" WHERE intent_id = $1", string(id))
}

// PlacementOf returns the placement of the reference.
func (s *Store) PlacementOf(ctx context.Context, ref execution.ClientRef) (app.Placement, error) {
	return s.placement(ctx, readPlacements+" WHERE client_ref = $1", string(ref))
}

// Retry makes a sending placement at p's attempt its next one.
func (s *Store) Retry(ctx context.Context, p *app.Placement, deadline, at time.Time) (bool, error) {
	return s.changed(ctx, "taking the placement over", `
		UPDATE execution.placement SET attempt = attempt + 1, deadline = $3, changed_at = $4
		WHERE intent_id = $1 AND attempt = $2 AND state = 'sending'`, string(p.Intent), p.Attempt, deadline, at)
}

// End gives a sending placement at p's attempt its final state.
func (s *Store) End(ctx context.Context, p *app.Placement, state app.PlacementState, at time.Time) (bool, error) {
	return s.changed(ctx, "ending the placement", `
		UPDATE execution.placement SET state = $3, changed_at = $4 WHERE intent_id = $1 AND attempt = $2 AND state = 'sending'`,
		string(p.Intent), p.Attempt, string(state), at)
}

// intentIDs runs a query of intents' IDs.
func (s *Store) intentIDs(ctx context.Context, sql string, args ...any) ([]execution.IntentID, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("listing intents: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[execution.IntentID])
	if err != nil {
		return nil, fmt.Errorf("listing intents: %w", err)
	}
	return out, nil
}

// Unplaced returns the intents whose orders are to be placed or looked up.
func (s *Store) Unplaced(ctx context.Context) ([]execution.IntentID, error) {
	return s.intentIDs(ctx, `
		SELECT intent_id FROM (
			SELECT i.intent_id, i.submitted_at AS since FROM execution.intent i
			WHERE i.state = 'routed' AND i.route = 'broker'
				AND NOT EXISTS (SELECT FROM execution.placement p WHERE p.intent_id = i.intent_id)
				AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id)
			UNION ALL SELECT p.intent_id, p.created_at FROM execution.placement p WHERE p.state = 'sending') u
		ORDER BY since, intent_id`)
}

// Unmatched returns the account's placements still to compare.
func (s *Store) Unmatched(ctx context.Context, account ledger.AccountID) ([]app.Placement, error) {
	return s.placements(ctx, readPlacements+" WHERE account_id = $1 AND matched_at IS NULL ORDER BY created_at, intent_id", string(account))
}

// Match ends the comparing of the intent's order, unless an event of it came
// since.
func (s *Store) Match(ctx context.Context, id execution.IntentID, since, at time.Time) error {
	_, err := s.changed(ctx, "matching the placement", `
		UPDATE execution.placement p SET matched_at = $3 WHERE p.intent_id = $1 AND NOT EXISTS (
			SELECT FROM execution.broker_event e
			WHERE e.account_id = p.account_id AND e.client_ref = p.client_ref AND (e.received_at >= $2 OR e.outcome = ''))`, string(id), since, at)
	return err
}

// Working returns the fief's intents whose orders are open or on their way. It
// reads names and states only, as OpenOrders does.
func (s *Store) Working(ctx context.Context, fief fiefs.ID, all bool) ([]execution.IntentID, error) {
	return s.intentIDs(ctx, `
		SELECT i.intent_id FROM execution.intent i LEFT JOIN execution.broker_order o USING (intent_id)
		WHERE i.fief_id = $1 AND i.route = 'broker' AND ($2 OR i.origin = 'agent')
			AND CASE WHEN o.intent_id IS NULL THEN i.state = 'routed' ELSE o.state IN ('working', 'partially_filled') END
		ORDER BY i.submitted_at, i.intent_id`, string(fief), all)
}

// Cursor returns how far the account's events were read.
func (s *Store) Cursor(ctx context.Context, account ledger.AccountID) (string, error) {
	var cursor string
	err := s.db.QueryRow(ctx, "SELECT cursor FROM execution.broker_cursor WHERE account_id = $1", string(account)).Scan(&cursor)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("reading the cursor: %w", err)
	}
	return cursor, nil
}

// Receive stores the events the account hasn't. The orders' placements are
// locked first and the account's cursor then, always in this order, and the
// cursor's lock is what numbers an order's events one at a time.
func (s *Store) Receive(ctx context.Context, account ledger.AccountID, events []app.BrokerEvent, after, next string, at time.Time) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := touchPlacements(ctx, tx, events, at); err != nil {
			return err
		}
		var cursor string
		err := tx.QueryRow(ctx, `
			INSERT INTO execution.broker_cursor (account_id, cursor) VALUES ($1, '')
			ON CONFLICT (account_id) DO UPDATE SET cursor = broker_cursor.cursor RETURNING cursor`, string(account)).Scan(&cursor)
		if err != nil {
			return fmt.Errorf("locking the cursor: %w", err)
		}
		for i := range events {
			if err := insertEvent(ctx, tx, account, &events[i], at); err != nil {
				return err
			}
		}
		if next == "" || cursor != after {
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE execution.broker_cursor SET cursor = $2 WHERE account_id = $1", string(account), next); err != nil {
			return fmt.Errorf("moving the cursor: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("receiving events: %w", err)
	}
	return nil
}

// touchPlacements ends the sending placements of the events' orders, since the
// broker has told of them, and has the orders compared again.
func touchPlacements(ctx context.Context, tx pgx.Tx, events []app.BrokerEvent, at time.Time) error {
	var had, rejected []string
	for i := range events {
		switch e := &events[i]; e.Kind {
		case app.EventAccepted, app.EventFill, app.EventCancelled:
			had = append(had, string(e.Ref))
		case app.EventRejected:
			rejected = append(rejected, string(e.Ref))
		default: // Our own: whoever withdrew the placement ended it.
		}
	}
	_, err := tx.Exec(ctx, `
		WITH held AS (SELECT intent_id FROM execution.placement WHERE client_ref = ANY ($1) ORDER BY intent_id FOR UPDATE)
		UPDATE execution.placement p SET matched_at = NULL, changed_at = $3,
			state = CASE WHEN p.state <> 'sending' THEN p.state WHEN p.client_ref = ANY ($2) THEN 'placed' ELSE 'rejected' END
		FROM held WHERE p.intent_id = held.intent_id`, slices.Concat(had, rejected), had, at)
	if err != nil {
		return fmt.Errorf("ending the placements: %w", err)
	}
	return nil
}

// insertEvent stores e as the next of its order's, unless it is there.
func insertEvent(ctx context.Context, tx pgx.Tx, account ledger.AccountID, e *app.BrokerEvent, at time.Time) error {
	n, err := nums(e.Quantity.Decimal(), e.Limit.Amount(), e.Fill.Quantity.Decimal(), e.Fill.Price.Amount(), e.Fill.Fee.Amount(), e.Filled.Decimal())
	if err != nil {
		return err
	}
	var (
		execID, units, price, fee, filled, reference *string
		brokerAt                                     *time.Time
	)
	if e.Kind == app.EventFill {
		id := string(e.Fill.ID)
		execID, units, price, fee, brokerAt = &id, &n[2], &n[3], &n[4], &e.Fill.At
	} else if e.Reference != "" {
		filled, reference = &n[5], &e.Reference
		if !e.At.IsZero() {
			brokerAt = &e.At
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO execution.broker_event (
			account_id, client_ref, received, event_key, kind, intent_id, broker_order_id, order_units, order_limit, currency,
			execution_id, units, price, fee, filled, reference, broker_at, received_at)
		SELECT $1, $2, COALESCE((SELECT max(received) FROM execution.broker_event WHERE account_id = $1 AND client_ref = $2), 0) + 1, $3, $4,
			(SELECT intent_id FROM execution.placement WHERE account_id = $1 AND client_ref = $2), $5, $6::numeric, $7::numeric, $8,
			$9, $10::numeric, $11::numeric, $12::numeric, $13::numeric, $14, $15::timestamptz, $16::timestamptz
		ON CONFLICT (account_id, client_ref, event_key) DO NOTHING`,
		string(account), string(e.Ref), e.Key(), string(e.Kind), string(e.BrokerID), n[0], n[1], e.Limit.Currency().String(),
		execID, units, price, fee, filled, reference, brokerAt, at)
	if err != nil {
		return fmt.Errorf("adding an event: %w", err)
	}
	return nil
}

// Waiting returns the events not booked yet.
func (s *Store) Waiting(ctx context.Context) ([]app.Received, error) {
	rows, err := s.db.Query(ctx, `
		SELECT account_id, client_ref, received, kind, COALESCE(intent_id, ''), broker_order_id, order_units::text, order_limit::text, currency,
			COALESCE(execution_id, ''), COALESCE(units::text, '0'), COALESCE(price::text, '0'), COALESCE(fee::text, '0'),
			COALESCE(filled::text, '0'), COALESCE(reference, ''), broker_at
		FROM execution.broker_event WHERE outcome = '' ORDER BY received_at, client_ref, received`)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting events: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanReceived)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting events: %w", err)
	}
	return out, nil
}

// scanReceived reads one row of Waiting.
func scanReceived(row pgx.CollectableRow) (app.Received, error) {
	var (
		r                              app.Received
		units, limit, currency, filled string
		f                              fillRow
		brokerAt                       *time.Time
	)
	err := row.Scan(&r.Account, &r.Ref, &r.Received, &r.Kind, &r.Intent, &r.BrokerID, &units, &limit, &currency,
		&f.ID, &f.Units, &f.Price, &f.Fee, &filled, &r.Reference, &brokerAt)
	if err != nil {
		return app.Received{}, fmt.Errorf("scanning an event: %w", err)
	}
	d := &decoder{}
	d.currency = decode(d, currency, kernel.ParseCurrency)
	r.Quantity, r.Limit, r.Filled = decode(d, units, kernel.ParseQuantity), d.money(limit), decode(d, filled, kernel.ParseQuantity)
	if brokerAt != nil {
		r.At = brokerAt.UTC()
	}
	if r.Kind == app.EventFill {
		f.At = r.At
		r.Fill, r.At = f.fill(d), time.Time{}
	}
	if d.err != nil {
		return app.Received{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return r, nil
}

// Booked records what became of an event, once.
func (s *Store) Booked(ctx context.Context, r *app.Received, outcome app.EventOutcome, at time.Time) (bool, error) {
	return s.changed(ctx, "recording the event's outcome", `
		UPDATE execution.broker_event SET outcome = $4, booked_at = $5
		WHERE account_id = $1 AND client_ref = $2 AND received = $3 AND outcome = ''`,
		string(r.Account), string(r.Ref), r.Received, string(outcome), at)
}

// Request stores that the order is to be cancelled, unless it is there.
func (s *Store) Request(ctx context.Context, o app.OrderKey, event execution.Event, at time.Time) error {
	_, err := s.changed(ctx, "asking for the cancel", `
		INSERT INTO execution.cancel_request (account_id, client_ref, event, requested_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		string(o.Account), string(o.Ref), string(event), at)
	return err
}

// Requested returns the event the order's cancel was asked on.
func (s *Store) Requested(ctx context.Context, o app.OrderKey) (execution.Event, error) {
	var event execution.Event
	err := s.db.QueryRow(ctx, "SELECT event FROM execution.cancel_request WHERE account_id = $1 AND client_ref = $2",
		string(o.Account), string(o.Ref)).Scan(&event)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("reading the cancel request: %w", err)
	}
	return event, nil
}

// Asked returns the orders still to be cancelled.
func (s *Store) Asked(ctx context.Context) ([]app.OrderKey, error) {
	rows, err := s.db.Query(ctx, "SELECT account_id, client_ref FROM execution.cancel_request WHERE done_at IS NULL ORDER BY requested_at, client_ref")
	if err != nil {
		return nil, fmt.Errorf("listing the cancel requests: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.OrderKey])
	if err != nil {
		return nil, fmt.Errorf("listing the cancel requests: %w", err)
	}
	return out, nil
}

// Finish ends the order's request.
func (s *Store) Finish(ctx context.Context, o app.OrderKey, at time.Time) error {
	_, err := s.changed(ctx, "finishing the cancel request", `
		UPDATE execution.cancel_request SET done_at = $3 WHERE account_id = $1 AND client_ref = $2 AND done_at IS NULL`,
		string(o.Account), string(o.Ref), at)
	return err
}
