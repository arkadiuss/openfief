package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
)

var _ app.AskTicketStore = (*Store)(nil)

// IssueAskTicket implements app.AskTicketStore: it stores t under id, the
// SHA-256 of the ticket, and forgets the tickets that expired before t was
// issued.
func (s *Store) IssueAskTicket(ctx context.Context, id string, t *modelrouter.AskTicket) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM modelrouter.ask_tickets WHERE expires_at < $1", t.Issued); err != nil {
			return fmt.Errorf("forgetting expired tickets: %w", err)
		}
		_, err := tx.Exec(ctx, `INSERT INTO modelrouter.ask_tickets
			(id, session_id, opinions, issued_at, expires_at, cap_model_calls, cap_tool_rounds, cap_tool_calls, cap_output_tokens)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			id, t.Session, t.Opinions, t.Issued, t.Expires, t.Caps.ModelCalls, t.Caps.ToolRounds, t.Caps.ToolCalls, t.Caps.OutputTokens)
		if err != nil {
			return fmt.Errorf("storing the ticket: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("issuing a question's ticket: %w", err)
	}
	return nil
}

// UpdateAskTicket implements app.AskTicketStore: the ticket's row is locked
// for change, so a second update of it waits until this one has committed.
func (s *Store) UpdateAskTicket(ctx context.Context, id string, change func(modelrouter.AskTicket) (modelrouter.AskTicket, error)) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var t modelrouter.AskTicket
		err := tx.QueryRow(ctx, `SELECT session_id, opinions, issued_at, expires_at, cap_model_calls, cap_tool_rounds, cap_tool_calls,
			cap_output_tokens, model_calls, tool_rounds, tool_calls, output_tokens, handed_calls, conversation, conversation_messages
			FROM modelrouter.ask_tickets WHERE id = $1 FOR UPDATE`, id).Scan(
			&t.Session, &t.Opinions, &t.Issued, &t.Expires, &t.Caps.ModelCalls, &t.Caps.ToolRounds, &t.Caps.ToolCalls,
			&t.Caps.OutputTokens, &t.ModelCalls, &t.ToolRounds, &t.ToolCalls, &t.OutputTokens, &t.HandedCalls, &t.Conversation, &t.Messages,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return modelrouter.ErrNoAskTicket
		}
		if err != nil {
			return fmt.Errorf("reading the ticket: %w", err)
		}
		next, err := change(t)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE modelrouter.ask_tickets
			SET model_calls = $2, tool_rounds = $3, tool_calls = $4, output_tokens = $5, handed_calls = $6,
				conversation = $7, conversation_messages = $8 WHERE id = $1`,
			id, next.ModelCalls, next.ToolRounds, next.ToolCalls, max(next.OutputTokens, 0), handedCalls(next.HandedCalls),
			next.Conversation, next.Messages)
		if err != nil {
			return fmt.Errorf("counting against the ticket: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("updating a question's ticket: %w", err)
	}
	return nil
}

// handedCalls is calls as the handed_calls column stores them: an object,
// empty for none.
func handedCalls(calls map[string]string) map[string]string {
	if calls == nil {
		return map[string]string{}
	}
	return calls
}

// ForgetExpiredAskTickets deletes the tickets that have expired by now, with
// the tool-call IDs each holds, and returns how many it deleted. IssueAskTicket
// forgets them too, but only when a new question is admitted; the core also
// runs this on its own schedule, so a quiet install keeps no expired ticket
// for long. An expired ticket is refused anyway (modelrouter.AskTicket.Take).
func (s *Store) ForgetExpiredAskTickets(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM modelrouter.ask_tickets WHERE expires_at <= $1", now)
	if err != nil {
		return 0, fmt.Errorf("forgetting expired tickets: %w", err)
	}
	return tag.RowsAffected(), nil
}
