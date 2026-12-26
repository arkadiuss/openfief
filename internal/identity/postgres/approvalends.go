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

// EndingSubjects returns the subjects of the approvals of kind that ended after since and whose
// end is owed, or whose expiry has come after since and by at with nothing noted of it.
func (t approvalTable) EndingSubjects(ctx context.Context, kind identity.ApprovalKind, since, at time.Time) ([]string, error) {
	rows, err := t.on(ctx).Query(ctx, `SELECT subject FROM identity.approvals WHERE state IN ('open', 'approved') AND expires_at <= $2 AND expires_at > $3 AND kind = $1
		UNION SELECT subject FROM identity.approval_ends_owed JOIN identity.approvals ON id = approval_id WHERE kind = $1 AND owed_since > $3`, string(kind), at, since)
	if err != nil {
		return nil, fmt.Errorf("listing the subjects of approvals that ended: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("listing the subjects of approvals that ended: %w", err)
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
// that long. From version 17 on it also ends the session limit from now, whatever
// it does. It holds until the transaction ends. A limit that is set already, by the
// connection or by an earlier call, and that ends it sooner, stays.
func (t approvalTable) LimitTransaction(ctx context.Context, limit time.Duration) error {
	ms := strconv.FormatInt(limit.Milliseconds(), 10)
	if _, err := t.on(ctx).Exec(ctx, `SELECT set_config(name, $1, true) FROM pg_settings
		WHERE CASE WHEN name IN ('idle_in_transaction_session_timeout', 'statement_timeout')
			THEN setting::bigint = 0 OR setting::bigint > $1::text::bigint ELSE false END`, ms); err != nil {
		return fmt.Errorf("limiting a transaction: %w", err)
	}
	if _, err := t.on(ctx).Exec(ctx, endTransactionSQL, ms); err != nil {
		return fmt.Errorf("limiting how long a transaction goes on: %w", err)
	}
	return nil
}

// endTransactionSQL has the server end the transaction $1 milliseconds from now,
// unless it ends it sooner already; before PostgreSQL 17 it changes nothing. The
// server's timer runs from when it is first set, and a new value doesn't move it:
// only 0 stops it, after which the new value starts it anew. So the time the
// transaction ends is kept in a setting of our own, for the next call to compare.
// Without one the timer is the connection's, which runs from the transaction's start.
//
// Rolling back to a savepoint restores both settings and leaves the timer: a limit set
// after the savepoint still ends the transaction, sooner than the settings then say.
// That errs on the safe side. A consumer that set either itself would mislead this, and
// its contract forbids that (identityapp.Approvals.Use).
const endTransactionSQL = `SELECT set_config('openfief.transaction_ends', (at + $1::text::bigint)::text, true),
		set_config('transaction_timeout', CASE WHEN set_config('transaction_timeout', '0', true) = '0' THEN $1 END, true)
	FROM (SELECT setting::bigint AS timeout, (extract(epoch FROM clock_timestamp()) * 1000)::bigint AS at,
			(extract(epoch FROM transaction_timestamp()) * 1000)::bigint AS began,
			nullif(current_setting('openfief.transaction_ends', true), '')::bigint AS ends
		FROM pg_settings WHERE name = 'transaction_timeout') AS s
	WHERE timeout = 0 OR at + $1::text::bigint < coalesce(ends, began + timeout)`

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
