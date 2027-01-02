package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors about which account a fief names, and about its cash (D-285).
var (
	// ErrAccountNeeded reports a fief that several accounts can take and that names
	// none of them, or an approval that names none: the owner has to pick one.
	ErrAccountNeeded = errors.New("the owner has to pick the fief's account")
	// ErrNoAccount reports a fief that no account of its sleeve can take.
	ErrNoAccount = errors.New("no account of the sleeve can take the fief")
	// ErrAccountSleeve reports an account that isn't one of the fief's sleeve.
	ErrAccountSleeve = errors.New("the account is not in the fief's sleeve")
	// ErrAccountFixed reports another account for a fief that names one already: a
	// thesis moves by closing its fief and proposing a new one.
	ErrAccountFixed = errors.New("a fief's account never changes")
	// ErrAccountCash reports a new fief or a raised lease with which the account's
	// fiefs would have more left to spend than the account has in cash.
	ErrAccountCash = errors.New("the account's fiefs would have more left to spend than its cash")
)

// SleeveRole is what a sleeve is for, as the portfolio names it.
type SleeveRole string

// SleeveOffensive is the role of the sleeve that fiefs are leased from.
const SleeveOffensive SleeveRole = "offensive"

// BacksLeases says whether fiefs are leased from a sleeve of the role: from an offensive one
// alone (GR-6).
func (r SleeveRole) BacksLeases() bool { return r == SleeveOffensive }

// SleeveCash returns what the leases of a sleeve may add up to in c (D-238): the cash of its
// accounts, with spent, what their fiefs spent on the holdings they have, since a lease stays
// whole while it is spent. What they lost is in neither. All are in c.
func SleeveCash(c kernel.Currency, accounts []kernel.Money, spent kernel.Money) kernel.Money {
	total := kernel.Decimal{}
	for _, cash := range accounts {
		total = total.Add(cash.Amount())
	}
	return kernel.NewMoney(total.Add(spent.Amount()), c)
}

// SleeveAccount is an account of an offensive sleeve, with whether it has a trading
// connection now.
type SleeveAccount struct {
	ID         ledger.AccountID
	Connection Connection
}

// ChooseAccount returns the account a fief of mode names, of those of its sleeve
// (D-285). An account can take the fief when its trading connection allows the mode
// (Mode.AllowedOn), and any can while the mode isn't known yet, which is empty.
//
// With named empty it is the only one that can, and it fails with ErrAccountNeeded
// when several can and with ErrNoAccount when none can. A named one fails with
// ErrAccountSleeve when it isn't of the sleeve, and with ErrModeConnection when it
// doesn't allow the mode. An account whose connection isn't known fails it with
// ErrUnknownConnection, since it may be another that can.
func ChooseAccount(of []SleeveAccount, named ledger.AccountID, mode Mode) (SleeveAccount, error) {
	if named != "" {
		i := slices.IndexFunc(of, func(a SleeveAccount) bool { return a.ID == named })
		if i < 0 {
			return SleeveAccount{}, ErrAccountSleeve
		}
		if err := of[i].allows(mode); err != nil {
			return SleeveAccount{}, err
		}
		return of[i], nil
	}
	var can []SleeveAccount
	for _, a := range of {
		switch err := a.allows(mode); {
		case err == nil:
			can = append(can, a)
		case !errors.Is(err, ErrModeConnection):
			return SleeveAccount{}, err
		}
	}
	switch len(can) {
	case 0:
		return SleeveAccount{}, ErrNoAccount
	case 1:
		return can[0], nil
	}
	return SleeveAccount{}, ErrAccountNeeded
}

// allows fails unless a fief of the mode can be on the account, or the mode is empty.
func (a SleeveAccount) allows(mode Mode) error {
	if mode == "" {
		return nil
	}
	return mode.AllowedOn(a.Connection)
}

// LeftToSpend returns what the fief still has to spend of its lease, which its
// account's cash has to cover (D-285): the lease less what its holdings cost and what
// it lost. What its open reservations and its exit-fee reserve hold isn't spent yet,
// so it counts. It is never less than none, also for a fief a fill took past its lease.
func (b *Budget) LeftToSpend() kernel.Money {
	u, lease := b.Usage(), b.Lease().Amount()
	left := lease.Amount().Sub(u.Cost.Amount()).Sub(u.Shortfall.Amount())
	if left.Sign() < 0 {
		left = kernel.Decimal{}
	}
	return kernel.NewMoney(left, lease.Currency())
}

// CheckAccountCash fails with ErrAccountCash unless the account's cash covers what its
// other fiefs have left to spend and what the fief approved, or whose lease is raised,
// has then, all in the lease's currency (D-285).
func CheckAccountCash(others, fief, cash kernel.Money) error {
	total, err := others.Add(fief)
	if err != nil {
		return fmt.Errorf("adding up what the account's fiefs have left to spend: %w", err)
	}
	over, err := total.Cmp(cash)
	if err != nil {
		return fmt.Errorf("comparing with the account's cash: %w", err)
	}
	if over > 0 {
		return ErrAccountCash
	}
	return nil
}
