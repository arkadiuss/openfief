package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrBrokerAccountHasTransactions reports a broker account whose account
// holds transactions from its connector instance, so it can't be remapped
// (D-120).
var ErrBrokerAccountHasTransactions error = &kernel.RefusalError{
	Text:   "the account holds transactions from the broker account",
	Public: "The account already has transactions from this broker account, so it can't be moved. They would stay behind in the old account.",
}

// ErrAccountHadFief reports an account an approved fief named, which stays: what is
// recorded of the fief, its thesis among it, would show under an account made later with
// the same ID, to those who may see that one.
var ErrAccountHadFief error = &kernel.RefusalError{
	Text:   "a fief was approved for this account, so it can't be deleted: the fief's orders and its thesis stay on record under the account",
	Public: "A fief was approved for this account, so it can't be deleted. The fief's orders and its thesis stay on record under the account.",
}

// AccountDeletions deletes an account that has no current transactions and tells
// where an account's transactions come from (D-120); ledger/app.Ledger
// implements it.
type AccountDeletions interface {
	// DeleteAccount deletes account id unless it has current transactions, which
	// fails with a *ledger.AccountInUseError, or was named by an
	// approved fief, which fails with one wrapping ErrAccountHadFief.
	DeleteAccount(ctx context.Context, id ledger.AccountID) error
	// HasTransactionsFrom reports whether account holds a transaction whose
	// key source starts with prefix.
	HasTransactionsFrom(ctx context.Context, account ledger.AccountID, prefix string) (bool, error)
}

// AccountConnections is what the ingest schema holds of accounts' broker
// accounts and bindings beyond what BrokerAccountStore does;
// ingest/postgres.Store implements it.
type AccountConnections interface {
	// AllBrokerAccounts returns every instance's broker accounts, in
	// instance then ID order.
	AllBrokerAccounts(ctx context.Context) ([]ingest.BrokerAccount, error)
	// ForgetAccount removes a deleted account's bindings and payout
	// setting, and leaves the broker accounts mapped to it unmapped.
	ForgetAccount(ctx context.Context, account ledger.AccountID) error
	// RemapBrokerAccount maps instance's broker account id to account, or
	// leaves it unmapped when account is empty, whatever it was mapped to.
	RemapBrokerAccount(ctx context.Context, instance string, id ingest.BrokerAccountID, account ledger.AccountID, at time.Time) error
}

// TermsForgetter removes a deleted account's tax wrapper, fee rule and
// stored valuations; valuation/postgres.Store implements it.
type TermsForgetter interface {
	ForgetAccount(ctx context.Context, account ledger.AccountID) error
}

// BrokerAccounts returns the broker accounts connector instances reported
// (D-72), in instance then ID order, only the unmapped ones with unmapped,
// for the owner only: broker account numbers are listed nowhere else
// (D-121).
func (a *Accounts) BrokerAccounts(ctx context.Context, origin, sessionToken string, unmapped bool) ([]ingest.BrokerAccount, error) {
	if err := a.Owners.CheckOwner(ctx, origin, sessionToken); err != nil {
		return nil, fmt.Errorf("listing broker accounts: %w", err)
	}
	all, err := a.Connections.AllBrokerAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing broker accounts: %w", err)
	}
	if unmapped {
		all = slices.DeleteFunc(all, func(b ingest.BrokerAccount) bool { return b.Mapped() })
	}
	return all, nil
}

// Delete deletes the account id when it has no current transactions
// (D-120), such as one whose lots the owner deleted: the ledger deletes it
// first, refusing one that has any with a *ledger.AccountInUseError, then its bindings, broker
// account mappings and payout setting go, then its terms and stored
// valuations, and then the portfolio takes it out of its sleeve. The
// ledger's log keeps its history (D-18), shown nowhere. Deleting an account not stored, as a
// retry after a failure between the steps does, finishes the clean-up and
// succeeds.
func (a *Accounts) Delete(ctx context.Context, origin, sessionToken string, id ledger.AccountID) error {
	if err := mayChange(ctx, a.Owners, origin, sessionToken, id); err != nil {
		return fmt.Errorf("deleting an account: %w", err)
	}
	if id == "" {
		return fmt.Errorf("deleting an account: %w", ErrNoAccount)
	}
	err := audited(ctx, a.Audit, origin, sessionToken, auditAccountDeleted, []string{accountRef(id)}, func(ctx context.Context) error {
		if err := a.Deletions.DeleteAccount(ctx, id); err != nil {
			return fmt.Errorf("deleting it: %w", err)
		}
		if err := a.Connections.ForgetAccount(ctx, id); err != nil {
			return fmt.Errorf("forgetting its connections: %w", err)
		}
		if err := a.Forget.ForgetAccount(ctx, id); err != nil {
			return fmt.Errorf("forgetting its terms: %w", err)
		}
		return a.Sleeves.RemoveAccount(ctx, id)
	})
	if err != nil {
		return fmt.Errorf("deleting account %s: %w", id, err)
	}
	return nil
}

// Remap maps instance's broker account broker to the stored account, or
// leaves it unmapped when account is empty, while the account it is mapped
// to holds no transactions from instance (D-120): their keys are scoped to
// it (ingest.ConnectorKeySource), so none starts with its prefix. One that
// does fails with ErrBrokerAccountHasTransactions and changes nothing. The
// instance is bound to the new account.
func (a *Accounts) Remap(ctx context.Context, origin, sessionToken, instance string, broker ingest.BrokerAccountID, account ledger.AccountID) error {
	old, err := a.authorizeRemap(ctx, origin, sessionToken, instance, broker, account)
	if err != nil {
		return err
	}
	if checkErr := a.checkRemappable(ctx, instance, old, account); checkErr != nil {
		return checkErr
	}
	if account != "" {
		if _, storedErr := a.stored(ctx, account); storedErr != nil {
			return storedErr
		}
	}
	refs := []string{instanceRef(instance)}
	if account != "" {
		refs = append([]string{accountRef(account)}, refs...)
	}
	return audited(ctx, a.Audit, origin, sessionToken, auditBrokerAccountRemapped, refs, func(ctx context.Context) error {
		return a.applyRemap(ctx, instance, broker, account)
	})
}

// applyRemap maps instance's broker account to account, which it holds, and
// binds the instance to it, or leaves the broker account unmapped when
// account is empty.
func (a *Accounts) applyRemap(ctx context.Context, instance string, broker ingest.BrokerAccountID, account ledger.AccountID) error {
	if account != "" {
		if err := a.hold(ctx, account); err != nil {
			return err
		}
	}
	if err := a.Connections.RemapBrokerAccount(ctx, instance, broker, account, a.Now()); err != nil {
		return fmt.Errorf("remapping a broker account of %s: %w", instance, err)
	}
	if account == "" {
		return nil
	}
	if err := a.Bindings.Bind(ctx, instance, account, a.Now()); err != nil {
		return fmt.Errorf("binding %s: %w", instance, err)
	}
	return nil
}

// authorizeRemap checks that the owner may change account, unless it is
// empty, and then that instance's broker account broker exists and the
// owner may change the account it is mapped to, which it returns (D-163).
func (a *Accounts) authorizeRemap(ctx context.Context, origin, sessionToken, instance string, broker ingest.BrokerAccountID, account ledger.AccountID) (ledger.AccountID, error) {
	var changed []ledger.AccountID
	if account != "" {
		changed = append(changed, account)
	}
	if err := mayChange(ctx, a.Owners, origin, sessionToken, changed...); err != nil {
		return "", fmt.Errorf("remapping a broker account: %w", err)
	}
	if err := ingest.ValidateInstanceName(instance); err != nil {
		return "", fmt.Errorf("remapping a broker account: connector instance: %w", err)
	}
	old, err := a.mappedTo(ctx, instance, broker)
	if err != nil {
		return "", err
	}
	if old != "" && old != account {
		if err := mayChange(ctx, a.Owners, origin, sessionToken, old); err != nil {
			return "", fmt.Errorf("remapping a broker account: %w", err)
		}
	}
	return old, nil
}

// mappedTo returns the account instance's broker account broker is mapped
// to, empty when none, or an error wrapping ErrUnknownBrokerAccount when
// instance never reported it.
func (a *Accounts) mappedTo(ctx context.Context, instance string, broker ingest.BrokerAccountID) (ledger.AccountID, error) {
	known, err := a.Brokers.BrokerAccounts(ctx, instance)
	if err != nil {
		return "", fmt.Errorf("loading the broker accounts of %s: %w", instance, err)
	}
	i := slices.IndexFunc(known, func(b ingest.BrokerAccount) bool { return b.ID == broker })
	if i < 0 {
		return "", fmt.Errorf("connector instance %s: %w", instance, ErrUnknownBrokerAccount)
	}
	return known[i].Account, nil
}

// checkRemappable checks that old, the account a broker account of
// instance is mapped to, unless that is account, holds no transaction from
// instance.
func (a *Accounts) checkRemappable(ctx context.Context, instance string, old, account ledger.AccountID) error {
	if old == "" || old == account {
		return nil
	}
	has, err := a.Deletions.HasTransactionsFrom(ctx, old, ingest.ConnectorKeySource(instance, ""))
	if err != nil {
		return fmt.Errorf("remapping a broker account of %s: %w", instance, err)
	}
	if has {
		return fmt.Errorf("account %s: %w", old, ErrBrokerAccountHasTransactions)
	}
	return nil
}
