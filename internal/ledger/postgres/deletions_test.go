package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/ledger/app"
	"github.com/arkadiuss/openfief/internal/ledger/postgres"
)

// TestDeleteRegistered checks D-120 in PostgreSQL: an account goes only
// while nothing refers to it, and nothing of the transaction
// log goes with it (D-18).
func TestDeleteRegistered(t *testing.T) {
	t.Parallel()
	store, pool := seededStore(t)
	ctx := t.Context()
	deposit := must(t)(ledger.NewDeposit(header(t, acc1, "d-1", "2026-03-02"), money(t, "100", "PLN")))
	appendAll(t, store, []ledger.VersionedTransaction{versioned(&deposit, 1)})
	steps := []struct {
		name    string
		del     func() error
		wantErr error
	}{
		{"an account with a transaction", func() error { return store.DeleteAccount(ctx, acc1) }, ledger.ErrAccountHasTransactions},
		{"an account with none", func() error { return store.DeleteAccount(ctx, acc2) }, nil},
		{"an account deleted already", func() error { return store.DeleteAccount(ctx, acc2) }, nil},
	}
	for _, s := range steps {
		if err := s.del(); !errors.Is(err, s.wantErr) {
			t.Errorf("deleting %s = %v, want %v", s.name, err, s.wantErr)
		}
	}
	accounts, err := store.Accounts(ctx)
	checkResult(t, "Accounts", []ledger.Account{{ID: acc1, Institution: "test-broker", Name: string(acc1)}}, accounts, err)
	var versions int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM ledger.transaction_versions").Scan(&versions); err != nil || versions != 1 {
		t.Errorf("transaction versions = %d, %v; want the deposit kept", versions, err)
	}
	// The account with a transaction stays on a second try too.
	if err := store.DeleteAccount(ctx, acc1); !errors.Is(err, ledger.ErrAccountHasTransactions) {
		t.Fatalf("DeleteAccount = %v", err)
	}
	for _, tt := range []struct {
		prefix string
		want   bool
	}{{"", true}, {"te", true}, {"plugin:ibkr-main:", false}} {
		got, err := store.HasTransactionsFrom(ctx, acc1, tt.prefix)
		if err != nil || got != tt.want {
			t.Errorf("HasTransactionsFrom(%q) = %v, %v; want %v", tt.prefix, got, err, tt.want)
		}
	}
}

// deletionOf returns the version after 1 that deletes tx.
func deletionOf(t *testing.T, tx *ledger.Transaction) ledger.VersionedTransaction {
	t.Helper()
	d := must(t)(ledger.NewDeletion(ledger.TransactionHeader{Key: tx.Key, Account: tx.Account, Date: tx.Date}))
	return versioned(&d, 2)
}

// removedFixture returns a store whose acc-1 was deleted after its one
// deposit, corrected by a deletion, and with a balance assertion's check.
func removedFixture(t *testing.T) (*postgres.Store, *pgxpool.Pool, ledger.Transaction) {
	t.Helper()
	store, pool := seededStore(t)
	deposit := must(t)(ledger.NewDeposit(header(t, acc1, "d-1", "2026-03-02"), money(t, "100", "PLN")))
	appendAll(t, store, []ledger.VersionedTransaction{versioned(&deposit, 1), deletionOf(t, &deposit)})
	if err := store.SaveAssertionCheck(t.Context(), checkIn(t, acc1)); err != nil {
		t.Fatalf("SaveAssertionCheck: %v", err)
	}
	if err := store.DeleteAccount(t.Context(), acc1); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	return store, pool, deposit
}

// checkIn is a flagged check of 100 PLN of cash in account.
func checkIn(t *testing.T, account ledger.AccountID) *app.AssertionCheck {
	t.Helper()
	pln := money(t, "100", "PLN")
	return &app.AssertionCheck{
		Assertion: ledger.BalanceAssertion{Account: account, Date: date(t, "2026-03-02"), Book: ledger.CashBook(pln.Currency()), Balance: pln.Amount()},
		Status:    app.AssertionFlagged,
	}
}

// TestRemovedAccountKeepsTheLog checks that deleting an account whose
// transactions are all deleted takes it out of every list, that the log and
// the checks keep all they held (D-18), and that nothing is written into it
// any more.
func TestRemovedAccountKeepsTheLog(t *testing.T) {
	t.Parallel()
	store, pool, deposit := removedFixture(t)
	ctx := t.Context()
	checkUnlisted(t, store)
	if changes := recordedChanges(t, store); len(changes) != 0 {
		t.Errorf("RecordedChanges = %+v, want none of the removed account's", changes)
	}
	removed, err := store.RemovedAccounts(ctx)
	if diff := cmp.Diff([]ledger.AccountID{acc1}, removed); diff != "" || err != nil {
		t.Errorf("RemovedAccounts (-want +got), %v:\n%s", err, diff)
	}
	var versions, checks int
	err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM ledger.transaction_versions WHERE account_id = 'acc-1'),
		(SELECT count(*) FROM ledger.assertion_checks WHERE account_id = 'acc-1')`).Scan(&versions, &checks)
	if err != nil || versions != 2 || checks != 1 {
		t.Errorf("kept %d versions and %d checks, %v; want 2 and 1", versions, checks, err)
	}

	again := versioned(&deposit, 3)
	other := must(t)(ledger.NewDeposit(header(t, acc1, "d-2", "2026-03-02"), money(t, "5", "PLN")))
	first := versioned(&other, 1)
	for name, write := range map[string]func() error{
		"the next version of its transaction": func() error { return store.Append(ctx, &again) },
		"a new transaction":                   func() error { return store.Append(ctx, &first) },
		"a balance assertion's check":         func() error { return store.SaveAssertionCheck(ctx, checkIn(t, acc1)) },
		"the account itself":                  func() error { return store.SaveAccount(ctx, ledger.Account{ID: acc1, Institution: "x", Name: "x"}) },
	} {
		if err := write(); !errors.Is(err, app.ErrUnknownAccount) {
			t.Errorf("writing %s = %v, want ErrUnknownAccount", name, err)
		}
	}
	if err := store.DeleteAccount(ctx, acc1); err != nil {
		t.Errorf("deleting it again = %v, want nothing to do", err)
	}
}

// checkUnlisted fails t if the store still lists, finds or holds acc-1.
func checkUnlisted(t *testing.T, store *postgres.Store) {
	t.Helper()
	accounts, err := store.Accounts(t.Context())
	checkResult(t, "Accounts", []ledger.Account{{ID: acc2, Institution: "test-broker", Name: string(acc2)}}, accounts, err)
	if _, err := store.Account(t.Context(), acc1); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Account = %v, want ErrNotFound", err)
	}
	if err := store.HoldAccount(t.Context(), acc1); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("HoldAccount = %v, want ErrNotFound", err)
	}
}

// TestDeleteAccountWithChecksOnly checks that a balance assertion doesn't
// keep an account, and that its check stays as history.
func TestDeleteAccountWithChecksOnly(t *testing.T) {
	t.Parallel()
	store, pool := seededStore(t)
	ctx := t.Context()
	if err := store.SaveAssertionCheck(ctx, checkIn(t, acc1)); err != nil {
		t.Fatalf("SaveAssertionCheck: %v", err)
	}
	if err := store.DeleteAccount(ctx, acc1); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	var checks int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM ledger.assertion_checks").Scan(&checks); err != nil || checks != 1 {
		t.Errorf("checks = %d, %v; want it kept", checks, err)
	}
}

// waitForLock returns once a statement on pool's database waits for a lock.
func waitForLock(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for waiting := false; !waiting; {
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waiting)
		if err != nil {
			t.Fatalf("waiting for a lock: %v", err)
		}
	}
}

// TestDeleteAccountRaces runs a booking into an account and its deletion at
// once, each first in turn, the second waiting for the first's commit: the
// transaction either keeps the account or is refused, never booked into a
// removed one.
func TestDeleteAccountRaces(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// history has acc-1 hold a deleted transaction already, so it is
		// hidden, not erased.
		history     bool
		deleteFirst bool
		wantErr     error
	}{
		{name: "a booking first, into an unused account", wantErr: ledger.ErrAccountHasTransactions},
		{name: "a booking first, into one with history", history: true, wantErr: ledger.ErrAccountHasTransactions},
		{name: "the deletion of an unused account first", deleteFirst: true, wantErr: app.ErrUnknownAccount},
		{name: "the deletion of one with history first", history: true, deleteFirst: true, wantErr: app.ErrUnknownAccount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store, pool := seededStore(t)
			ctx := t.Context()
			if tt.history {
				old := must(t)(ledger.NewDeposit(header(t, acc1, "old", "2026-03-02"), money(t, "1", "PLN")))
				appendAll(t, store, []ledger.VersionedTransaction{versioned(&old, 1), deletionOf(t, &old)})
			}
			deposit := must(t)(ledger.NewDeposit(header(t, acc1, "d-1", "2026-03-02"), money(t, "100", "PLN")))
			v := versioned(&deposit, 1)
			book := func(s app.Store) error { return s.Append(ctx, &v) }
			remove := func(s app.Store) error { return s.DeleteAccount(ctx, acc1) }
			first, second := book, remove
			if tt.deleteFirst {
				first, second = remove, book
			}
			if err := oneWaits(t, store, pool, first, second); !errors.Is(err, tt.wantErr) {
				t.Errorf("the second change = %v, want %v", err, tt.wantErr)
			}
			checkBooked(t, store, &deposit, !tt.deleteFirst)
		})
	}
}

// oneWaits makes the first change in a transaction, starts the second beside
// it and commits once the second waits for a lock. It returns the second's
// error.
func oneWaits(t *testing.T, store *postgres.Store, pool *pgxpool.Pool, first, second func(app.Store) error) error {
	t.Helper()
	done := make(chan error, 1)
	err := store.InTx(t.Context(), func(tx app.Store) error {
		if err := first(tx); err != nil {
			return err
		}
		go func() { done <- second(store) }()
		waitForLock(t.Context(), t, pool)
		return nil
	})
	if err != nil {
		t.Fatalf("the first change: %v", err)
	}
	return <-done
}

// checkBooked fails t unless tx is stored and its account listed, or, when
// want is false, neither is.
func checkBooked(t *testing.T, store *postgres.Store, tx *ledger.Transaction, want bool) {
	t.Helper()
	versions, err := store.Versions(t.Context(), tx.Key)
	if err != nil || (len(versions) == 1) != want {
		t.Errorf("Versions = %+v, %v; booked %t expected", versions, err, want)
	}
	if _, err := store.Account(t.Context(), tx.Account); (err == nil) != want {
		t.Errorf("Account = %v; listed %t expected", err, want)
	}
}
