package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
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

// KeepDay adds another day of the order.
func (s *Store) KeepDay(ctx context.Context, p *app.PlacedByHand, at time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO execution.placed_day (intent_id, seq, placed_on, session_id, said_at)
		SELECT $1, count(*) + 1, $2::date, $3, $4 FROM execution.placed_day WHERE intent_id = $1`,
		string(p.Intent), p.On.String(), string(p.Session), at)
	if err != nil {
		return fmt.Errorf("writing the day the order was placed on: %w", err)
	}
	return nil
}

// PlacedOn reads the account's marked orders.
func (s *Store) PlacedOn(ctx context.Context, account ledger.AccountID) ([]app.PlacedByHand, error) {
	rows, err := s.db.Query(ctx, `
		SELECT p.intent_id, p.fief_id, p.session_id, p.marked_at, i.submitted_at,
			COALESCE((SELECT d.placed_on FROM execution.placed_day d WHERE d.intent_id = p.intent_id ORDER BY d.seq DESC LIMIT 1), p.placed_on)::text
		FROM execution.placed_by_hand p JOIN execution.intent i USING (intent_id) WHERE p.account_id = $1 ORDER BY p.marked_at, p.intent_id`,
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
	_, err = pgx.ForEachRow(rows, []any{&p.Intent, &p.Fief, &p.Session, &p.Marked, &p.Sent, &on}, func() error {
		p.On, p.Marked, p.Sent = decode(d, on, kernel.ParseDate), p.Marked.UTC(), p.Sent.UTC()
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
	t := &f.Import
	n, err := nums(t.Quantity.Decimal(), t.Total.Amount(), t.Fee.Amount())
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO execution.hand_fill (
			account_id, trade_id, intent_id, side, isin, symbol, units, total, currency, fee, fee_currency, dated, matched_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::numeric, $8::numeric, $9, $10::numeric, $11, $12::date, $13)`,
		string(account), string(f.Trade), string(f.Intent), string(t.Side), t.Instrument.ISIN.String(), t.Instrument.Symbol,
		n[0], n[1], t.Total.Currency().String(), n[2], t.Fee.Currency().String(), t.Date.String(), at)
	if err != nil {
		return fmt.Errorf("writing the match: %w", err)
	}
	return nil
}

// HandFills reads the account's matches.
func (s *Store) HandFills(ctx context.Context, account ledger.AccountID) ([]app.HandFill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, trade_id, side, isin, symbol, units::text, total::text, currency, fee::text, fee_currency, dated::text
		FROM execution.hand_fill WHERE account_id = $1 ORDER BY matched_at, trade_id`, string(account))
	if err != nil {
		return nil, fmt.Errorf("listing the matches: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanHandFill)
	if err != nil {
		return nil, fmt.Errorf("reading the matches: %w", err)
	}
	return out, nil
}

// scanHandFill reads one match.
func scanHandFill(row pgx.CollectableRow) (app.HandFill, error) {
	var (
		f                                                       app.HandFill
		isin, symbol, units, total, currency, fee, feeIn, dated string
	)
	if err := row.Scan(&f.Intent, &f.Trade, &f.Import.Side, &isin, &symbol, &units, &total, &currency, &fee, &feeIn, &dated); err != nil {
		return app.HandFill{}, fmt.Errorf("scanning a match: %w", err)
	}
	d := &decoder{}
	f.Import.ID, f.Import.Instrument = f.Trade, d.instrument(isin, symbol)
	f.Import.Quantity, f.Import.Date = decode(d, units, kernel.ParseQuantity), decode(d, dated, kernel.ParseDate)
	f.Import.Total = kernel.NewMoney(decode(d, total, kernel.ParseDecimal), decode(d, currency, kernel.ParseCurrency))
	f.Import.Fee = kernel.NewMoney(decode(d, fee, kernel.ParseDecimal), decode(d, feeIn, kernel.ParseCurrency))
	if d.err != nil {
		return app.HandFill{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return f, nil
}

// KeepHandAnswer adds the owner's answer.
func (s *Store) KeepHandAnswer(ctx context.Context, a *app.HandAnswer) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO execution.hand_answer (account_id, trade_id, intent_id, is_the_order, session_id, answered_at, instead_of, lost)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7::text[], '{}'), $8)`,
		string(a.Account), string(a.Trade), string(a.Intent), a.Is, string(a.Session), a.At, names(a.InsteadOf), a.Lost)
	if err != nil {
		return fmt.Errorf("writing the answer: %w", err)
	}
	return nil
}

// HandAnswers reads the owner's answers.
func (s *Store) HandAnswers(ctx context.Context, account ledger.AccountID) ([]app.HandAnswer, error) {
	rows, err := s.db.Query(ctx, `
		SELECT intent_id, trade_id, is_the_order, session_id, answered_at, COALESCE(instead_of, '{}'), lost FROM execution.hand_answer WHERE account_id = $1 ORDER BY seq`,
		string(account))
	if err != nil {
		return nil, fmt.Errorf("listing the answers: %w", err)
	}
	var (
		out []app.HandAnswer
		a   = app.HandAnswer{Account: account}
		of  []string
	)
	_, err = pgx.ForEachRow(rows, []any{&a.Intent, &a.Trade, &a.Is, &a.Session, &a.At, &of, &a.Lost}, func() error {
		a.At, a.InsteadOf = a.At.UTC(), nil
		for _, id := range of {
			a.InsteadOf = append(a.InsteadOf, fiefs.FillID(id))
		}
		out = append(out, a)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the answers: %w", err)
	}
	return out, nil
}

// KeepNote adds what was noted.
func (s *Store) KeepNote(ctx context.Context, account ledger.AccountID, n *app.HandNote, at time.Time) error {
	_, err := s.db.Exec(ctx, "INSERT INTO execution.hand_told (account_id, kind, intent_id, trade_id, says, told_at) VALUES ($1, $2, $3, $4, $5, $6)",
		string(account), n.Kind, string(n.Intent), string(n.Trade), n.Says, at)
	if err != nil {
		return fmt.Errorf("writing what was noted: %w", err)
	}
	return nil
}

// HandNotes reads the last note of each kind and pair.
func (s *Store) HandNotes(ctx context.Context, account ledger.AccountID) ([]app.HandNote, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT ON (kind, intent_id, trade_id) kind, intent_id, trade_id, says
		FROM execution.hand_told WHERE account_id = $1 ORDER BY kind, intent_id, trade_id, seq DESC`, string(account))
	if err != nil {
		return nil, fmt.Errorf("listing what was noted: %w", err)
	}
	var (
		out []app.HandNote
		n   app.HandNote
	)
	_, err = pgx.ForEachRow(rows, []any{&n.Kind, &n.Intent, &n.Trade, &n.Says}, func() error {
		out = append(out, n)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading what was noted: %w", err)
	}
	return out, nil
}

// HeldByHand reads the last note of each transaction held for the intent.
func (s *Store) HeldByHand(ctx context.Context, id execution.IntentID) (bool, error) {
	var held bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM (
				SELECT DISTINCT ON (trade_id) account_id, trade_id, says, told_at FROM execution.hand_told
				WHERE intent_id = $1 AND kind = 'by_hand.held' ORDER BY trade_id, seq DESC) t
			WHERE t.says <> '' AND NOT EXISTS (
				SELECT FROM execution.hand_answer a WHERE a.account_id = t.account_id AND a.trade_id = t.trade_id AND a.intent_id = $1
					AND (NOT a.lost OR (t.says IN ('lost', 'merged') AND (a.is_the_order OR a.answered_at >= t.told_at)))))`,
		string(id)).Scan(&held)
	if err != nil {
		return false, fmt.Errorf("looking for a transaction held for the intent: %w", err)
	}
	return held, nil
}
