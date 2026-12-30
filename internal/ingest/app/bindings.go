package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// BindingStore keeps connector bindings: binding an instance to an account
// it is already bound to changes nothing.
type BindingStore interface {
	ConnectorBindings
	Bind(ctx context.Context, instance string, account ledger.AccountID, at time.Time) error
}

// AccountHolder keeps a stored account from being deleted while a change
// writes about it; *ledger/app.Ledger implements it.
type AccountHolder interface {
	// HoldAccount holds account id until the transaction ctx carries ends,
	// and fails with an error wrapping ledger/app.ErrUnknownAccount for one
	// that is not stored.
	HoldAccount(ctx context.Context, id ledger.AccountID) error
}

// Bind gives the connector instance a connector binding to account, so its
// deliveries may write to it, after checking the instance's name and that
// the account is stored, which it stays until the transaction ctx carries
// ends.
func Bind(ctx context.Context, accounts AccountHolder, store BindingStore, instance string, account ledger.AccountID, at time.Time) error {
	if err := ingest.ValidateInstanceName(instance); err != nil {
		return fmt.Errorf("binding: %w", err)
	}
	if err := accounts.HoldAccount(ctx, account); err != nil {
		return fmt.Errorf("binding %s to %s: %w", instance, account, err)
	}
	if err := store.Bind(ctx, instance, account, at); err != nil {
		return fmt.Errorf("binding %s to %s: %w", instance, account, err)
	}
	return nil
}
