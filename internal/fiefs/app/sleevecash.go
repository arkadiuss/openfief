package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// LeaseAccounts are the Accounts of a sleeve: which of them may back leases, by the sleeve's
// role, and what is in them.
type LeaseAccounts struct {
	AccountMoney

	sleeves Sleeves
}

var _ Accounts = (*LeaseAccounts)(nil)

// NewLeaseAccounts returns the accounts of the sleeves, with the cash in them told by money.
func NewLeaseAccounts(sleeves Sleeves, money AccountMoney) *LeaseAccounts {
	return &LeaseAccounts{AccountMoney: money, sleeves: sleeves}
}

// SleeveAccounts returns the accounts of the sleeve, in ID order, when its role backs leases
// (fiefs.SleeveRole.BacksLeases), and none otherwise.
func (a *LeaseAccounts) SleeveAccounts(ctx context.Context, sleeve SleeveID) ([]fiefs.SleeveAccount, error) {
	role, err := a.sleeves.SleeveRole(ctx, sleeve)
	if err != nil || !role.BacksLeases() {
		return nil, err //nolint:wrapcheck // the port says what it read
	}
	out, err := a.sleeves.InSleeve(ctx, sleeve)
	if err != nil {
		return nil, err //nolint:wrapcheck // the port says what it read
	}
	slices.SortFunc(out, func(x, y fiefs.SleeveAccount) int { return cmp.Compare(x.ID, y.ID) })
	return out, nil
}

// SleeveCash works out what the leases of a sleeve may add up to (D-238, fiefs.SleeveCash).
type SleeveCash struct {
	accounts Accounts
	spent    HoldingCost
}

// NewSleeveCash returns the cash of sleeves whose accounts and their cash accounts tells,
// with what their fiefs spent told by spent.
func NewSleeveCash(accounts Accounts, spent HoldingCost) *SleeveCash {
	return &SleeveCash{accounts: accounts, spent: spent}
}

// SleeveCash returns the sleeve's cash in c. It is asked inside the approval's transaction,
// so it makes no network call, and an error refuses the approval. It reads the accounts, then
// the cash of each in ID order and then what was spent. That these and the leases are of one
// moment is the caller's to see to (oneMoment).
func (s *SleeveCash) SleeveCash(ctx context.Context, sleeve SleeveID, c kernel.Currency) (kernel.Money, error) {
	accounts, err := s.accounts.SleeveAccounts(ctx, sleeve)
	if err != nil {
		return kernel.Money{}, err //nolint:wrapcheck // it says what it read
	}
	ids := make([]ledger.AccountID, len(accounts))
	cash := make([]kernel.Money, len(accounts))
	for i, a := range accounts {
		if cash[i], err = s.accounts.AccountCash(ctx, a.ID, c); err != nil {
			return kernel.Money{}, fmt.Errorf("the cash of account %s: %w", a.ID, err)
		}
		ids[i] = a.ID
	}
	spent, err := s.spent.Cost(ctx, sleeve, ids, c)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("what the fiefs spent: %w", err)
	}
	return fiefs.SleeveCash(c, cash, spent), nil
}
