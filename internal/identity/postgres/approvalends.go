package postgres

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// OweEnd notes that the end of the approval id, which came at at, is owed.
func (t approvalTable) OweEnd(ctx context.Context, id identity.ApprovalID, at time.Time) error {
	if _, err := t.on(ctx).Exec(ctx, `INSERT INTO identity.approval_ends_owed (approval_id, owed_since, try_at) VALUES ($1, $2, $2)`, string(id), at); err != nil {
		return fmt.Errorf("storing the owed end of approval %s: %w", id, err)
	}
	return nil
}

// OwedEnds returns up to limit owed ends whose next try has come by at, those
// tried least first.
func (t approvalTable) OwedEnds(ctx context.Context, at time.Time, limit int) ([]identity.OwedEnd, error) {
	rows, err := t.on(ctx).Query(ctx, `SELECT approval_id, owed_since, attempts FROM identity.approval_ends_owed
		WHERE try_at <= $1 ORDER BY attempts, try_at, approval_id LIMIT $2`, at, limit)
	if err != nil {
		return nil, fmt.Errorf("listing owed ends: %w", err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (identity.OwedEnd, error) {
		var o identity.OwedEnd
		if scanErr := row.Scan(&o.ID, &o.Since, &o.Attempts); scanErr != nil {
			return identity.OwedEnd{}, fmt.Errorf("scanning an owed end: %w", scanErr)
		}
		o.Since = o.Since.UTC()
		return o, nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing owed ends: %w", err)
	}
	return found, nil
}

// OwedEndsOf returns the approvals of kind for subject whose end is owed.
func (t approvalTable) OwedEndsOf(ctx context.Context, kind identity.ApprovalKind, subject string) ([]identity.ApprovalID, error) {
	rows, err := t.on(ctx).Query(ctx, `SELECT approval_id FROM identity.approval_ends_owed JOIN identity.approvals ON id = approval_id
		WHERE kind = $1 AND subject = $2 ORDER BY owed_since, approval_id`, string(kind), subject)
	if err != nil {
		return nil, fmt.Errorf("listing the owed ends of a subject: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[identity.ApprovalID])
	if err != nil {
		return nil, fmt.Errorf("listing the owed ends of a subject: %w", err)
	}
	return found, nil
}

// ClaimEnd counts one more try of owed, unless it was tried or settled since it
// was read, and sets the next one.
func (t approvalTable) ClaimEnd(ctx context.Context, owed *identity.OwedEnd, next time.Time) (bool, error) {
	tag, err := t.on(ctx).Exec(ctx, `UPDATE identity.approval_ends_owed SET attempts = attempts + 1, try_at = $3 WHERE approval_id = $1 AND attempts = $2`,
		string(owed.ID), owed.Attempts, next)
	if err != nil {
		return false, fmt.Errorf("claiming the owed end of approval %s: %w", owed.ID, err)
	}
	return tag.RowsAffected() == 1, nil
}

// LimitTransaction has PostgreSQL end the session, and with it the transaction
// ctx carries, once it sat idle in it for limit, and end a statement that runs
// that long. From version 17 on it also ends the session once limit is over,
// whatever it does. It holds until the transaction ends. A shorter limit that is set
// already, by the connection or by an earlier call, stays.
func (t approvalTable) LimitTransaction(ctx context.Context, limit time.Duration) error {
	if _, err := t.on(ctx).Exec(ctx, `SELECT set_config(name, $1, true) FROM pg_settings
		WHERE CASE WHEN name IN ('idle_in_transaction_session_timeout', 'statement_timeout', 'transaction_timeout')
			THEN setting::bigint = 0 OR setting::bigint > $1::text::bigint ELSE false END`,
		strconv.FormatInt(limit.Milliseconds(), 10)); err != nil {
		return fmt.Errorf("limiting a transaction: %w", err)
	}
	return nil
}

// SettleEnd notes that the end of the approval id is no longer owed, or fails
// with an error wrapping app.ErrEndSettled.
func (t approvalTable) SettleEnd(ctx context.Context, id identity.ApprovalID) error {
	tag, err := t.on(ctx).Exec(ctx, `DELETE FROM identity.approval_ends_owed WHERE approval_id = $1`, string(id))
	if err != nil {
		return fmt.Errorf("settling the owed end of approval %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", app.ErrEndSettled, id)
	}
	return nil
}
