package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/ledger/app"
)

// DeleteAccount deletes account id unless it has a current transaction
// (D-120, ledger.DecideRemoval), which fails with a
// *ledger.AccountInUseError. An account the log never named is erased; one
// with history is marked removed, and then ledger.accounts no longer holds
// it. Nothing of the transaction log, nor a balance assertion's check, is
// changed (D-18).
//
// The account's row is locked first, FOR UPDATE, which waits for every
// transaction that writes into the account, and the next statement sees
// what they committed; a later write waits for this one, and is refused.
func (s *Store) DeleteAccount(ctx context.Context, id ledger.AccountID) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			SELECT 1 FROM ledger.account_records WHERE id = $1 AND removed_at IS NULL FOR UPDATE`, string(id))
		if err != nil {
			return fmt.Errorf("locking it: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return removeLocked(ctx, tx, id)
	})
	if err != nil {
		return fmt.Errorf("deleting account %s: %w", id, err)
	}
	return nil
}

// removeLocked deletes the account id, whose row tx has locked.
func removeLocked(ctx context.Context, tx pgx.Tx, id ledger.AccountID) error {
	var current int
	var history bool
	err := tx.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM ledger.transaction_versions v
				WHERE v.account_id = $1 AND v.kind <> 'deletion' AND NOT EXISTS (
					SELECT 1 FROM ledger.transaction_versions later
					WHERE later.source = v.source AND later.external_id = v.external_id AND later.version > v.version)),
			EXISTS (SELECT 1 FROM ledger.transaction_versions WHERE account_id = $1)
				OR EXISTS (SELECT 1 FROM ledger.assertion_checks WHERE account_id = $1)`,
		string(id)).Scan(&current, &history)
	if err != nil {
		return fmt.Errorf("counting its transactions: %w", err)
	}
	how, err := ledger.DecideRemoval(id, current, history)
	if err != nil {
		return fmt.Errorf("deciding: %w", err)
	}
	remove := `DELETE FROM ledger.account_records WHERE id = $1`
	if how == ledger.RemovalHide {
		remove = `UPDATE ledger.account_records SET removed_at = now() WHERE id = $1`
	}
	if _, err := tx.Exec(ctx, remove, string(id)); err != nil {
		return fmt.Errorf("removing it: %w", err)
	}
	return nil
}

// RemovedAccounts returns the IDs of the removed accounts, whose history
// the log keeps, in ID order.
func (s *Store) RemovedAccounts(ctx context.Context) ([]ledger.AccountID, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id FROM ledger.account_records WHERE removed_at IS NOT NULL ORDER BY id COLLATE "C"`)
	if err != nil {
		return nil, fmt.Errorf("loading the removed accounts: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[ledger.AccountID])
	if err != nil {
		return nil, fmt.Errorf("loading the removed accounts: %w", err)
	}
	return ids, nil
}

// HoldAccount keeps the account from being deleted until the transaction
// ends, while others go on writing into it. For an account that is not
// stored it fails with an error wrapping app.ErrNotFound.
func (s *Store) HoldAccount(ctx context.Context, id ledger.AccountID) error {
	tag, err := s.db.Exec(ctx, `SELECT 1 FROM ledger.accounts WHERE id = $1 FOR KEY SHARE`, string(id))
	if err != nil {
		return fmt.Errorf("holding account %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("account %s: %w", id, app.ErrNotFound)
	}
	return nil
}

// Codes of a write into an account that is gone: PostgreSQL's SQLSTATE for
// a foreign key, of an account that was erased, and the ledger's own, of a
// removed one (migration 0014).
const (
	foreignKeyViolation = "23503"
	accountRemoved      = "OFA03"
)

// accountGone reports whether err is the refusal of a write into an account
// that was deleted meanwhile.
func accountGone(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (pgErr.Code == accountRemoved ||
		pgErr.Code == foreignKeyViolation && strings.HasSuffix(pgErr.ConstraintName, "_account_id_fkey"))
}

// HasTransactionsFrom reports whether a version of a transaction in account
// has a key source starting with prefix.
func (s *Store) HasTransactionsFrom(ctx context.Context, account ledger.AccountID, prefix string) (bool, error) {
	var has bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM ledger.transaction_versions
			WHERE account_id = $1 AND left(source, length($2)) = $2)`, string(account), prefix).Scan(&has)
	if err != nil {
		return false, fmt.Errorf("transactions of %s: %w", account, err)
	}
	return has, nil
}
