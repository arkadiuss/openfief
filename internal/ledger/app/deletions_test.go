package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/ledger/app"
)

// DeleteAccount deletes an account as the Postgres store does
// (ledger.DecideRemoval).
func (s *memStore) DeleteAccount(_ context.Context, id ledger.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[id]; !ok {
		return nil
	}
	current, history := 0, s.holdsLocked(id, "")
	for _, vs := range s.versions {
		if last := &vs[len(vs)-1].Transaction; last.Account == id && last.Kind != ledger.KindDeletion {
			current++
		}
	}
	for k := range s.checks {
		history = history || k.account == id
	}
	how, err := ledger.DecideRemoval(id, current, history)
	if err != nil {
		return fmt.Errorf("deleting account %s: %w", id, err)
	}
	if how == ledger.RemovalHide {
		s.removed = append(s.removed, id)
	}
	delete(s.accounts, id)
	return nil
}

func (s *memStore) RemovedAccounts(context.Context) ([]ledger.AccountID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(slices.Values(s.removed)), nil
}

func (s *memStore) HoldAccount(ctx context.Context, id ledger.AccountID) error {
	_, err := s.Account(ctx, id)
	return err
}

func (s *memStore) HasTransactionsFrom(_ context.Context, account ledger.AccountID, prefix string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.holdsLocked(account, prefix), nil
}

// holdsLocked reports whether account holds a version keyed from a source
// starting with prefix; s.mu is held.
func (s *memStore) holdsLocked(account ledger.AccountID, prefix string) bool {
	for key, vs := range s.versions {
		for i := range vs {
			if vs[i].Transaction.Account == account && strings.HasPrefix(key.Source, prefix) {
				return true
			}
		}
	}
	return false
}

func TestDeleteRegistered(t *testing.T) {
	t.Parallel()
	l, store := seeded(t)
	ctx := t.Context()
	deposit := must(t)(ledger.NewDeposit(header(t, acc1, "d-1", "2026-03-02"), money(t, "100", "PLN")))
	if _, err := l.Import(ctx, []ledger.Transaction{deposit}, nil); err != nil {
		t.Fatalf("Import: %v", err)
	}
	// D-120: an account with transactions stays.
	steps := []struct {
		name    string
		del     func() error
		wantErr error
	}{
		{"an account with a transaction", func() error { return l.DeleteAccount(ctx, acc1) }, ledger.ErrAccountHasTransactions},
		{"an account with none", func() error { return l.DeleteAccount(ctx, acc2) }, nil},
		{"an account deleted already", func() error { return l.DeleteAccount(ctx, acc2) }, nil},
	}
	for _, s := range steps {
		if err := s.del(); !errors.Is(err, s.wantErr) {
			t.Errorf("deleting %s = %v, want %v", s.name, err, s.wantErr)
		}
	}
	if _, ok := store.accounts[acc1]; !ok {
		t.Error("the account with a transaction is gone")
	}
	if _, ok := store.accounts[acc2]; ok {
		t.Error("the account with no transactions is still stored")
	}
	for _, tt := range []struct {
		prefix string
		want   bool
	}{{"", true}, {"te", true}, {"plugin:ibkr-main:", false}} {
		got, err := l.HasTransactionsFrom(ctx, acc1, tt.prefix)
		if err != nil || got != tt.want {
			t.Errorf("HasTransactionsFrom(%q) = %v, %v; want %v", tt.prefix, got, err, tt.want)
		}
	}
}

// deleted returns the deletion that supersedes tx.
func deleted(t *testing.T, tx *ledger.Transaction) ledger.Transaction {
	t.Helper()
	return must(t)(ledger.NewDeletion(ledger.TransactionHeader{Key: tx.Key, Account: tx.Account, Date: tx.Date}))
}

// TestRemovedAccount checks an account whose one transaction was deleted
// (D-120): it goes, the log keeps its history and still checks it, and a new
// account of its name gets another ID.
func TestRemovedAccount(t *testing.T) {
	t.Parallel()
	l, store := seeded(t)
	ctx := t.Context()
	deposit := must(t)(ledger.NewDeposit(header(t, acc1, "d-1", "2026-03-02"), money(t, "100", "PLN")))
	_, bookErr := l.Import(ctx, []ledger.Transaction{deposit}, nil)
	_, undoErr := l.Import(ctx, []ledger.Transaction{deleted(t, &deposit)}, nil)
	if err := errors.Join(bookErr, undoErr, l.DeleteAccount(ctx, acc1)); err != nil {
		t.Fatalf("booking, undoing and deleting the account: %v", err)
	}
	_, readErr := l.Account(ctx, acc1)
	_, importErr := l.Import(ctx, []ledger.Transaction{deposit}, nil)
	for name, err := range map[string]error{"Account": readErr, "Import": importErr, "HoldAccount": l.HoldAccount(ctx, acc1)} {
		if !errors.Is(err, app.ErrUnknownAccount) {
			t.Errorf("%s of the removed account = %v, want ErrUnknownAccount", name, err)
		}
	}
	if n := len(store.versions[deposit.Key]); n != 2 {
		t.Errorf("the log keeps %d versions, want both", n)
	}
	check, err := l.CheckLog(ctx)
	if err != nil || check.Versions != 2 || check.Removed.Accounts != 1 || len(check.Accounts) != 0 {
		t.Errorf("CheckLog = %+v, %v; want the removed account's two versions counted apart", check, err)
	}
	checkNewIDs(t, l)
}

// checkNewIDs fails t unless an account named like the removed acc-1 gets an
// ID of its own, and any other the one its name makes.
func checkNewIDs(t *testing.T, l *app.Ledger) {
	t.Helper()
	for named, want := range map[ledger.AccountID]ledger.AccountID{acc1: acc1 + "_2", "acc-3": "acc-3"} {
		if got, err := l.NewAccountID(t.Context(), named); err != nil || got != want {
			t.Errorf("NewAccountID(%s) = %s, %v; want %s", named, got, err, want)
		}
	}
}
