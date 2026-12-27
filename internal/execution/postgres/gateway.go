package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.GatewayStore = (*Store)(nil)

const readPlacements = "SELECT intent_id, fief_id, account_id, client_ref, state, attempt, started_at, deadline, changed_at FROM execution.placement"

// scanPlacement reads one row of readPlacements.
func scanPlacement(row pgx.CollectableRow) (app.Placement, error) {
	var p app.Placement
	if err := row.Scan(&p.Intent, &p.Fief, &p.Account, &p.Ref, &p.State, &p.Attempt, &p.Began, &p.Deadline, &p.Changed); err != nil {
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
	added, err := s.changed(ctx, "adding the placement", `
		INSERT INTO execution.placement (intent_id, fief_id, account_id, client_ref, state, attempt, started_at, deadline, created_at, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9) ON CONFLICT (intent_id) DO NOTHING`,
		string(p.Intent), string(p.Fief), string(p.Account), string(p.Ref), string(p.State), p.Attempt, p.Began, p.Deadline, at)
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.ConstraintName == "placement_client_ref_key" {
		return false, app.ErrReferenceTaken
	}
	return added, err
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
		UPDATE execution.placement SET attempt = attempt + 1, deadline = $3, started_at = $4, changed_at = $4
		WHERE intent_id = $1 AND attempt = $2 AND state = 'sending'`, string(p.Intent), p.Attempt, deadline, at)
}

// End gives a placement at p's attempt another state while it has no answer.
func (s *Store) End(ctx context.Context, p *app.Placement, state app.PlacementState, at time.Time) (bool, error) {
	return s.changed(ctx, "ending the placement", `
		UPDATE execution.placement SET state = $3, changed_at = $4
		WHERE intent_id = $1 AND attempt = $2 AND state IN ('sending', 'unknown') AND state <> $3`,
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
func (s *Store) Unplaced(ctx context.Context) ([]app.Routed, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, fief_id, expires_at, tried FROM (
			SELECT i.intent_id, i.fief_id, i.expires_at, false AS tried, i.submitted_at AS since FROM execution.intent i
			WHERE i.state = 'routed' AND i.route = 'broker'
				AND NOT EXISTS (SELECT FROM execution.placement p WHERE p.intent_id = i.intent_id)
				AND NOT EXISTS (SELECT FROM execution.broker_order o WHERE o.intent_id = i.intent_id)
			UNION ALL SELECT p.intent_id, p.fief_id, i.expires_at, true, p.created_at
			FROM execution.placement p JOIN execution.intent i USING (intent_id) WHERE p.state = 'sending') u
		ORDER BY since, intent_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the orders to place: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.Routed])
	if err != nil {
		return nil, fmt.Errorf("listing the orders to place: %w", err)
	}
	return out, nil
}

// Unmatched returns the account's placements still to compare.
func (s *Store) Unmatched(ctx context.Context, account ledger.AccountID) ([]app.Placement, error) {
	return s.placements(ctx, readPlacements+" WHERE account_id = $1 AND matched_at IS NULL ORDER BY created_at, intent_id", string(account))
}

// Match ends the comparing of the intent's order, unless an event of it came
// since or a fill of it is kept that isn't booked. An event of it is booked or
// kept before its outcome is stored, so one statement misses none.
func (s *Store) Match(ctx context.Context, id execution.IntentID, since, at time.Time) error {
	_, err := s.changed(ctx, "matching the placement", `
		UPDATE execution.placement p SET matched_at = $3 WHERE p.intent_id = $1 AND NOT EXISTS (
			SELECT FROM execution.broker_event e
			WHERE e.account_id = p.account_id AND e.client_ref = p.client_ref AND (e.received_at >= $2 OR e.outcome = ''))
			AND NOT EXISTS (SELECT FROM (`+unresolvedOf("p.fief_id")+`) k LEFT JOIN execution.broker_order b ON b.intent_id = p.intent_id
				WHERE k.intent_id = p.intent_id OR (k.broker_order_id <> '' AND k.broker_order_id = b.broker_order_id AND k.account_id IN ('', b.account_id)))`, string(id), since, at)
	return err
}

// Working returns the intents of the fief's agent whose orders are open or on their
// way. It reads names and states only, as OpenOrders does.
func (s *Store) Working(ctx context.Context, fief fiefs.ID) ([]execution.IntentID, error) {
	return s.intentIDs(ctx, `
		SELECT i.intent_id FROM execution.intent i LEFT JOIN execution.broker_order o USING (intent_id)
		WHERE i.fief_id = $1 AND i.route = 'broker' AND i.origin = $2
			AND CASE WHEN o.intent_id IS NULL THEN i.state = 'routed' ELSE o.state IN ('working', 'partially_filled') END
		ORDER BY i.submitted_at, i.intent_id`, string(fief), string(execution.OriginAgent))
}

// Reached returns how far the account's events were read.
func (s *Store) Reached(ctx context.Context, account ledger.AccountID) (app.Reached, error) {
	var (
		out  app.Reached
		read *time.Time
	)
	err := s.db.QueryRow(ctx, "SELECT cursor, read_at FROM execution.broker_cursor WHERE account_id = $1", string(account)).Scan(&out.Cursor, &read)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return app.Reached{}, fmt.Errorf("reading the cursor: %w", err)
	}
	if read != nil {
		out.Read = read.UTC()
	}
	return out, nil
}

// Receive stores the events the account hasn't. The orders' placements are
// locked first and the account's cursor then, always in this order, and the
// cursor's lock is what numbers an order's events one at a time.
func (s *Store) Receive(ctx context.Context, account ledger.AccountID, r *app.Reading, at time.Time) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := touchPlacements(ctx, tx, account, r.Events, at); err != nil {
			return err
		}
		cursor, err := lockCursor(ctx, tx, account)
		if err != nil {
			return err
		}
		for i := range r.Events {
			if bad := insertEvent(ctx, tx, account, &r.Events[i], at); bad != nil {
				return bad
			}
		}
		return moveCursor(ctx, tx, account, r, cursor)
	})
	if err != nil {
		return fmt.Errorf("receiving events: %w", err)
	}
	return nil
}

// lockCursor returns the account's cursor, locked.
func lockCursor(ctx context.Context, tx pgx.Tx, account ledger.AccountID) (string, error) {
	var cursor string
	err := tx.QueryRow(ctx, `
		INSERT INTO execution.broker_cursor (account_id, cursor) VALUES ($1, '')
		ON CONFLICT (account_id) DO UPDATE SET cursor = broker_cursor.cursor RETURNING cursor`, string(account)).Scan(&cursor)
	if err != nil {
		return "", fmt.Errorf("locking the cursor: %w", err)
	}
	return cursor, nil
}

// moveCursor moves the account's cursor, which is at at, to where the reading got,
// unless another moved it since the reading began, and notes when that was.
func moveCursor(ctx context.Context, tx pgx.Tx, account ledger.AccountID, r *app.Reading, at string) error {
	if r.Began.IsZero() {
		return nil
	}
	next := at
	if r.Next != "" && r.After == at {
		next = r.Next
	}
	_, err := tx.Exec(ctx, "UPDATE execution.broker_cursor SET cursor = $2, read_at = GREATEST(read_at, $3) WHERE account_id = $1",
		string(account), next, r.Began)
	if err != nil {
		return fmt.Errorf("moving the cursor: %w", err)
	}
	return nil
}

// touchPlacements ends the placements without an answer of the orders of the
// events the account doesn't have yet, since the broker has told of them, and has
// the orders compared again. A rejection of the broker's ends only a first
// attempt.
func touchPlacements(ctx context.Context, tx pgx.Tx, account ledger.AccountID, events []app.BrokerEvent, at time.Time) error {
	refs, keys, states := make([]string, 0, len(events)), make([]string, 0, len(events)), make([]string, 0, len(events))
	for i := range events {
		state := app.PlacementPlaced
		switch e := &events[i]; {
		case e.Kind == app.EventRejected && e.Attempt == 0:
			state = app.PlacementRejected
		case e.Kind == app.EventAccepted, e.Kind == app.EventFill, e.Kind == app.EventCancelled:
		default: // Our own: whoever stored it gave the placement its state.
			state = ""
		}
		refs, keys, states = append(refs, string(events[i].Ref)), append(keys, events[i].Key()), append(states, string(state))
	}
	_, err := tx.Exec(ctx, `
		WITH said AS (
			SELECT client_ref, bool_or(state = 'placed') AS placed, bool_or(state = 'rejected') AS rejected
			FROM unnest($1::text[], $2::text[], $3::text[]) AS e (client_ref, event_key, state)
			WHERE NOT EXISTS (SELECT FROM execution.broker_event b WHERE b.account_id = $4 AND b.client_ref = e.client_ref AND b.event_key = e.event_key)
			GROUP BY client_ref),
		held AS (SELECT intent_id FROM execution.placement WHERE client_ref IN (SELECT client_ref FROM said) ORDER BY intent_id FOR UPDATE)
		UPDATE execution.placement p SET matched_at = NULL, changed_at = $5,
			state = CASE WHEN p.state NOT IN ('sending', 'unknown') THEN p.state WHEN said.placed THEN 'placed'
				WHEN said.rejected AND p.attempt = 1 THEN 'rejected' ELSE p.state END
		FROM held, said WHERE p.intent_id = held.intent_id AND p.client_ref = said.client_ref`, refs, keys, states, string(account), at)
	if err != nil {
		return fmt.Errorf("ending the placements: %w", err)
	}
	return nil
}

// KeepUnreadable stores an event that can't be booked, once.
func (s *Store) KeepUnreadable(ctx context.Context, account ledger.AccountID, u *app.Unreadable, at time.Time) (bool, error) {
	return s.changed(ctx, "keeping an unreadable event", `
		INSERT INTO execution.unreadable_event (account_id, event_hash, client_ref, kind, says, received_at)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`, string(account), u.Hash, u.Ref, u.Kind, u.Says, at)
}

// insertEvent stores e as the next of its order's, unless it is there.
func insertEvent(ctx context.Context, tx pgx.Tx, account ledger.AccountID, e *app.BrokerEvent, at time.Time) error {
	n, err := nums(e.Quantity.Decimal(), e.Limit.Amount(), e.Fill.Quantity.Decimal(), e.Fill.Price.Amount(), e.Fill.Fee.Amount(), e.Filled.Decimal())
	if err != nil {
		return err
	}
	var (
		execID, units, price, fee, feeIn, paidIn, filled, reference *string
		trade                                                       [3]*string
		brokerAt                                                    *time.Time
	)
	if e.Kind == app.EventFill {
		trade = said(e.Side, e.Instrument)
		id, currency, feeCurrency := string(e.Fill.ID), e.Fill.Price.Currency().String(), e.Fill.Fee.Currency().String()
		execID, units, price, fee, feeIn, paidIn = &id, &n[2], &n[3], &n[4], &feeCurrency, &currency
		brokerAt = storable(e.Fill.At)
	} else if e.Reference != "" {
		filled, reference = &n[5], &e.Reference
		brokerAt = storable(e.At)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO execution.broker_event (
			account_id, client_ref, received, event_key, kind, intent_id, broker_order_id, order_units, order_limit, currency,
			execution_id, units, price, fee, fill_currency, filled, reference, broker_at, received_at, fee_currency,
			said_side, said_isin, said_symbol)
		SELECT $1, $2, COALESCE((SELECT max(received) FROM execution.broker_event WHERE account_id = $1 AND client_ref = $2), 0) + 1, $3, $4,
			(SELECT intent_id FROM execution.placement WHERE account_id = $1 AND client_ref = $2), $5, $6::numeric, $7::numeric, $8,
			$9, $10::numeric, $11::numeric, $12::numeric, $13, $14::numeric, $15, $16::timestamptz, $17::timestamptz, $18, $19, $20, $21
		ON CONFLICT (account_id, client_ref, event_key) DO NOTHING`,
		string(account), string(e.Ref), e.Key(), string(e.Kind), string(e.BrokerID), n[0], n[1], e.Limit.Currency().String(),
		execID, units, price, fee, paidIn, filled, reference, brokerAt, at, feeIn,
		trade[0], trade[1], trade[2])
	if err != nil {
		return fmt.Errorf("adding an event: %w", err)
	}
	return nil
}

// ToBook returns the events not booked yet.
func (s *Store) ToBook(ctx context.Context) ([]app.Received, error) {
	rows, err := s.db.Query(ctx, `
		SELECT account_id, client_ref, received, kind, COALESCE(intent_id, ''), broker_order_id, order_units::text, order_limit::text, currency,
			COALESCE(execution_id, ''), COALESCE(units::text, '0'), COALESCE(price::text, '0'), COALESCE(fee::text, '0'), COALESCE(fill_currency, ''),
			COALESCE(filled::text, '0'), COALESCE(reference, ''), broker_at, COALESCE(fee_currency, ''),
			COALESCE(said_side, ''), COALESCE(said_isin, ''), COALESCE(said_symbol, '')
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

// scanReceived reads one row of ToBook.
func scanReceived(row pgx.CollectableRow) (app.Received, error) {
	var (
		r                                             app.Received
		units, limit, currency, paidIn, feeIn, filled string
		isin, symbol                                  string
		f                                             fillRow
		brokerAt                                      *time.Time
	)
	err := row.Scan(&r.Account, &r.Ref, &r.Received, &r.Kind, &r.Intent, &r.BrokerID, &units, &limit, &currency,
		&f.ID, &f.Units, &f.Price, &f.Fee, &paidIn, &filled, &r.Reference, &brokerAt, &feeIn, &r.Side, &isin, &symbol)
	if err != nil {
		return app.Received{}, fmt.Errorf("scanning an event: %w", err)
	}
	d := &decoder{}
	if currency != "" {
		d.currency = decode(d, currency, kernel.ParseCurrency)
		r.Limit = d.money(limit)
	}
	r.Quantity, r.Filled = decode(d, units, kernel.ParseQuantity), decode(d, filled, kernel.ParseQuantity)
	if brokerAt != nil {
		r.At = brokerAt.UTC()
	}
	if r.Kind == app.EventFill {
		f.At = r.At
		d.currency = decode(d, paidIn, kernel.ParseCurrency)
		r.Fill, r.At = f.fill(d), time.Time{}
		r.Fill.Fee, r.Instrument = d.moneyIn(f.Fee, feeIn), d.instrument(isin, symbol)
	}
	if d.err != nil {
		return app.Received{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return r, nil
}

// instrument is the instrument a report names, which is none when the row has none.
func (d *decoder) instrument(isin, symbol string) ledger.Instrument {
	if isin == "" {
		return ledger.Instrument{}
	}
	return ledger.Instrument{ISIN: decode(d, isin, ledger.ParseISIN), Symbol: symbol}
}

// moneyIn is money in the currency, which is none when the row names none.
func (d *decoder) moneyIn(s, currency string) kernel.Money {
	var in kernel.Currency
	if currency != "" {
		in = decode(d, currency, kernel.ParseCurrency)
	}
	return kernel.NewMoney(decode(d, s, kernel.ParseDecimal), in)
}

// Booked records what became of an event, once.
func (s *Store) Booked(ctx context.Context, r *app.Received, outcome app.EventOutcome, at time.Time) (bool, error) {
	return s.changed(ctx, "recording the event's outcome", `
		UPDATE execution.broker_event SET outcome = $4, booked_at = $5
		WHERE account_id = $1 AND client_ref = $2 AND received = $3 AND outcome = ''`,
		string(r.Account), string(r.Ref), r.Received, string(outcome), at)
}

// Request stores that the order is to be cancelled, unless it is there.
func (s *Store) Request(ctx context.Context, o app.OrderKey, event execution.Event, at time.Time) (bool, error) {
	return s.changed(ctx, "asking for the cancel", `
		INSERT INTO execution.cancel_request (account_id, client_ref, event, requested_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		string(o.Account), string(o.Ref), string(event), at)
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

// Late reads names, states and times only, as Working does. One that is still being sent is
// Unplaced's.
func (s *Store) Late(ctx context.Context, at time.Time) ([]app.Routed, error) {
	rows, err := s.db.Query(ctx, `
		SELECT i.intent_id, i.fief_id, i.expires_at, true
		FROM execution.intent i JOIN execution.placement p USING (intent_id) LEFT JOIN execution.broker_order o USING (intent_id)
		WHERE i.route = 'broker' AND i.expires_at <= $1 AND p.state IN ('placed', 'unknown')
			AND CASE WHEN o.intent_id IS NULL THEN i.state = 'routed' ELSE o.state IN ('working', 'partially_filled') END
			AND NOT EXISTS (SELECT FROM execution.cancel_request c WHERE c.account_id = p.account_id AND c.client_ref = p.client_ref)
		ORDER BY i.expires_at, i.intent_id`, at)
	if err != nil {
		return nil, fmt.Errorf("listing the expired orders: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.Routed])
	if err != nil {
		return nil, fmt.Errorf("listing the expired orders: %w", err)
	}
	return out, nil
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
