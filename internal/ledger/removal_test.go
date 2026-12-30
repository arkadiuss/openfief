package ledger_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestDecideRemoval checks what deleting an account does (D-120): one with a
// current transaction stays, one with history is hidden, and one the log
// never named is erased.
func TestDecideRemoval(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		current int
		history bool
		want    ledger.Removal
		wantErr bool
	}{
		{name: "never used", want: ledger.RemovalErase},
		{name: "everything in it deleted", history: true, want: ledger.RemovalHide},
		{name: "a current transaction", current: 3, history: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ledger.DecideRemoval("acc-a", tt.current, tt.history)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Fatalf("DecideRemoval = %d, %v; want %d, error %t", got, err, tt.want, tt.wantErr)
			}
			if !tt.wantErr {
				return
			}
			inUse, ok := errors.AsType[*ledger.AccountInUseError](err)
			if !ok || !errors.Is(err, ledger.ErrAccountHasTransactions) || inUse.Account != "acc-a" || inUse.Transactions != tt.current {
				t.Errorf("error = %v, want an AccountInUseError of acc-a with %d transactions", err, tt.current)
			}
		})
	}
}

// TestNewAccountID checks that an account created again never gets the ID of
// a removed one, and that Named finds the name's ID again.
func TestNewAccountID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		removed []ledger.AccountID
		want    ledger.AccountID
	}{
		{name: "the first of its name", removed: []ledger.AccountID{"cash", "bonds-2"}, want: "bonds"},
		{name: "after one removal", removed: []ledger.AccountID{"bonds"}, want: "bonds_2"},
		{name: "after two", removed: []ledger.AccountID{"bonds", "bonds_2"}, want: "bonds_3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ledger.NewAccountID("bonds", tt.removed)
			if got != tt.want || got.Named() != "bonds" {
				t.Errorf("NewAccountID = %s, named %s; want %s, named bonds", got, got.Named(), tt.want)
			}
		})
	}
	for _, id := range []ledger.AccountID{"bonds", "bonds-2", "bonds_1", "bonds_x", "a_b_2"} {
		if got := id.Named(); got != id {
			t.Errorf("%s.Named() = %s, want itself: no account is numbered so", id, got)
		}
	}
}

// TestLogCheckSetApart checks that the removed accounts' part of the log is
// counted apart and not listed, while a version of one that doesn't balance
// stays named.
func TestLogCheckSetApart(t *testing.T) {
	t.Parallel()
	deposit := []string{"cash 100 PLN", "equity -100 PLN"}
	check := ledger.CheckLog([]ledger.VersionedTransaction{
		versionOf(t, storedVersion{account: "acc-a", id: "dep-1", version: 1, postings: deposit}),
		versionOf(t, storedVersion{account: "acc-gone", id: "dep-2", version: 1, postings: []string{"cash 100 PLN", "equity -99 PLN"}}),
		versionOf(t, storedVersion{account: "acc-gone", id: "dep-2", version: 2}),
	})
	check.SetApart([]ledger.AccountID{"acc-gone"})
	if len(check.Accounts) != 1 || check.Accounts[0].Account != "acc-a" || len(check.Logged) != 1 || check.Logged[0].Account != "acc-a" {
		t.Errorf("listed %+v and %+v, want acc-a's alone", check.Accounts, check.Logged)
	}
	if diff := cmp.Diff(ledger.RemovedLogCount{Accounts: 1, Transactions: 1, Versions: 2, Superseded: 1}, check.Removed); diff != "" {
		t.Errorf("Removed (-want +got):\n%s", diff)
	}
	if check.Versions != 3 || check.Balanced() || len(check.Unbalanced) != 1 || check.Unbalanced[0].Account != "acc-gone" {
		t.Errorf("check = %+v, want three versions and acc-gone's unbalanced one named", check)
	}
}
