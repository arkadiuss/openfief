package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.HandStore = (*Store)(nil)

// handLock is the class of the advisory locks that let one change of an account's orders placed
// by hand go on at a time.
const handLock int32 = 0x68616e64

// LockByHand takes the account's lock until the transaction ends.
func (s *Store) LockByHand(ctx context.Context, account ledger.AccountID) error {
	if _, err := s.db.Exec(ctx, "SELECT pg_advisory_xact_lock($1, hashtext($2))", handLock, string(account)); err != nil {
		return fmt.Errorf("locking the account: %w", err)
	}
	return nil
}

// KeepPlaced adds the owner's word.
func (s *Store) KeepPlaced(ctx context.Context, p *app.PlacedByHand) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO execution.placed_by_hand (intent_id, fief_id, account_id, placed_on, session_id, marked_at) VALUES ($1, $2, $3, $4::date, $5, $6)`,
		string(p.Intent), string(p.Fief), string(p.Account), p.On.String(), string(p.Session), p.Marked)
	if err != nil {
		return fmt.Errorf("writing that the order is placed: %w", err)
	}
	return nil
}

// PlacedOn reads the account's marked orders.
func (s *Store) PlacedOn(ctx context.Context, account ledger.AccountID) ([]app.PlacedByHand, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, fief_id, placed_on::text, session_id, marked_at FROM execution.placed_by_hand WHERE account_id = $1 ORDER BY marked_at, intent_id`,
		string(account))
	if err != nil {
		return nil, fmt.Errorf("listing the orders placed by hand: %w", err)
	}
	var (
		out []app.PlacedByHand
		p   = app.PlacedByHand{Account: account}
		d   = &decoder{}
		on  string
	)
	_, err = pgx.ForEachRow(rows, []any{&p.Intent, &p.Fief, &on, &p.Session, &p.Marked}, func() error {
		p.On, p.Marked = decode(d, on, kernel.ParseDate), p.Marked.UTC()
		out = append(out, p)
		return d.err
	})
	if err != nil {
		return nil, fmt.Errorf("reading the orders placed by hand: %w", err)
	}
	return out, nil
}

// KeepHandFill adds the match.
func (s *Store) KeepHandFill(ctx context.Context, account ledger.AccountID, f *app.HandFill, at time.Time) error {
	_, err := s.db.Exec(ctx, "INSERT INTO execution.hand_fill (account_id, trade_id, intent_id, says, matched_at) VALUES ($1, $2, $3, $4, $5)",
		string(account), string(f.Trade), string(f.Intent), f.Says, at)
	if err != nil {
		return fmt.Errorf("writing the match: %w", err)
	}
	return nil
}

// HandFills reads the account's matches.
func (s *Store) HandFills(ctx context.Context, account ledger.AccountID) ([]app.HandFill, error) {
	rows, err := s.db.Query(ctx, "SELECT intent_id, trade_id, says FROM execution.hand_fill WHERE account_id = $1 ORDER BY matched_at, trade_id", string(account))
	if err != nil {
		return nil, fmt.Errorf("listing the matches: %w", err)
	}
	var (
		out []app.HandFill
		f   app.HandFill
	)
	_, err = pgx.ForEachRow(rows, []any{&f.Intent, &f.Trade, &f.Says}, func() error {
		out = append(out, f)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the matches: %w", err)
	}
	return out, nil
}

// KeepHandAnswer adds the owner's answer.
func (s *Store) KeepHandAnswer(ctx context.Context, a *app.HandAnswer) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO execution.hand_answer (account_id, trade_id, intent_id, is_the_order, session_id, answered_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		string(a.Account), string(a.Trade), string(a.Intent), a.Is, string(a.Session), a.At)
	if err != nil {
		return fmt.Errorf("writing the answer: %w", err)
	}
	return nil
}

// Denied reads the pairs the owner said don't belong together.
func (s *Store) Denied(ctx context.Context, account ledger.AccountID) ([]execution.HandMatch, error) {
	rows, err := s.db.Query(ctx, "SELECT intent_id, trade_id FROM execution.hand_answer WHERE account_id = $1 AND NOT is_the_order", string(account))
	if err != nil {
		return nil, fmt.Errorf("listing the answers: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[execution.HandMatch])
	if err != nil {
		return nil, fmt.Errorf("reading the answers: %w", err)
	}
	return out, nil
}

// TellOnce adds what the owner is told, unless it is there.
func (s *Store) TellOnce(ctx context.Context, account ledger.AccountID, kind string, m *execution.HandMatch, says string, at time.Time) (bool, error) {
	return s.changed(ctx, "noting what the owner is told", `
		INSERT INTO execution.hand_told (account_id, kind, intent_id, trade_id, says, told_at) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`,
		string(account), kind, string(m.Intent), string(m.Trade), says, at)
}
