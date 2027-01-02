package app_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var errUnread = errors.New("unread")

// sleeveOfTwo is a sleeve of two accounts, listed out of order, each with 100 in it and 30
// spent from them in all. It says what it was asked, and the part down fails.
type sleeveOfTwo struct {
	role  fiefs.SleeveRole
	down  string
	asked []string
}

func (s *sleeveOfTwo) SleeveRole(context.Context, app.SleeveID) (fiefs.SleeveRole, error) {
	return s.role, s.ask("role")
}

func (s *sleeveOfTwo) InSleeve(context.Context, app.SleeveID) ([]fiefs.SleeveAccount, error) {
	return []fiefs.SleeveAccount{{ID: "b", Connection: fiefs.ConnectionNone}, {ID: "a", Connection: fiefs.ConnectionTrading}}, s.ask("accounts")
}

func (s *sleeveOfTwo) AccountCash(_ context.Context, account ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	return kernel.NewMoney(kernel.NewDecimal(100, 0), c), s.ask("cash of " + string(account))
}

func (s *sleeveOfTwo) Cost(_ context.Context, _ app.SleeveID, accounts []ledger.AccountID, c kernel.Currency) (kernel.Money, error) {
	var on strings.Builder
	for _, a := range accounts {
		on.WriteString(" " + string(a))
	}
	return kernel.NewMoney(kernel.NewDecimal(int64(15*len(accounts)), 0), c), s.ask("cost on" + on.String())
}

func (s *sleeveOfTwo) ask(what string) error {
	s.asked = append(s.asked, what)
	if s.down == what {
		return errUnread
	}
	return nil
}

// TestSleeveCashOfASleeve reads the cash of a sleeve's accounts and what was spent from them,
// in that order, and none for a sleeve whose role backs no lease (D-238, GR-6).
func TestSleeveCashOfASleeve(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	all := []string{"role", "accounts", "cash of a", "cash of b", "cost on a b"}
	tests := []struct {
		name  string
		role  fiefs.SleeveRole
		down  string
		want  int64
		asked []string
	}{
		{"offensive", fiefs.SleeveOffensive, "", 230, all},
		{"defensive has no accounts", "defensive", "", 0, []string{"role", "cost on"}},
		{"no such sleeve", "", "", 0, []string{"role", "cost on"}},
		{"the role unread", fiefs.SleeveOffensive, "role", 0, all[:1]},
		{"the accounts unread", fiefs.SleeveOffensive, "accounts", 0, all[:2]},
		{"an account's cash unread", fiefs.SleeveOffensive, "cash of b", 0, all[:4]},
		{"the cost unread", fiefs.SleeveOffensive, "cost on a b", 0, all},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			of := &sleeveOfTwo{role: tt.role, down: tt.down}
			got, err := app.NewSleeveCash(app.NewLeaseAccounts(of, of), of).SleeveCash(t.Context(), "sleeve-1", pln)
			switch {
			case tt.down != "":
				if !errors.Is(err, errUnread) {
					t.Errorf("SleeveCash = %v, %v; want errUnread", got, err)
				}
			case err != nil || !got.Equal(kernel.NewMoney(kernel.NewDecimal(tt.want, 0), pln)):
				t.Errorf("SleeveCash = %v, %v; want %d", got, err, tt.want)
			}
			if diff := cmp.Diff(tt.asked, of.asked); diff != "" {
				t.Errorf("asked (-want +got):\n%s", diff)
			}
		})
	}
}

// TestLeaseAccounts lists the accounts of an offensive sleeve in ID order, with their
// connections.
func TestLeaseAccounts(t *testing.T) {
	t.Parallel()
	of := &sleeveOfTwo{role: fiefs.SleeveOffensive}
	got, err := app.NewLeaseAccounts(of, of).SleeveAccounts(t.Context(), "sleeve-1")
	want := []fiefs.SleeveAccount{{ID: "a", Connection: fiefs.ConnectionTrading}, {ID: "b", Connection: fiefs.ConnectionNone}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("SleeveAccounts = %v, %v; want %v", got, err, want)
	}
}
