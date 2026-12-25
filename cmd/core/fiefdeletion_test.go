package main

import (
	"context"
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
)

// TestAnAccountAnApprovedFiefNamedStays checks, as the core wires the owner's account
// entries, that an account goes while a fief that names it is only proposed, and stays
// once one was approved, also when the approval was voided and the fief is over.
func TestAnAccountAnApprovedFiefNamedStays(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	deletions := newAccounts(&connectorDeps{pool: f.pool, ledger: ledgerapp.New(ledgerpg.New(joined(f.pool)))}, nil, accountTerms{}).Deletions
	remove := func(id ledger.AccountID) error {
		return f.store.InTx(t.Context(), func(ctx context.Context) error { return deletions.DeleteAccount(ctx, id) })
	}
	stays := func(step string) {
		t.Helper()
		if err := remove("account-1"); !errors.Is(err, ingestapp.ErrAccountHadFief) {
			t.Errorf("%s: deleting its account = %v, want ErrAccountHadFief", step, err)
		}
	}
	f.proposeOnAccount(t)
	noErr(t, "deleting the account of a proposal", remove("account-1"))
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)))
	stays("approved")
	_, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"f1"})
	noErr(t, "voiding", err)
	stays("proposed again")
	noErr(t, "rejecting", f.fiefs.Reject(t.Context(), "f1", ownerSessionID))
	stays("over")
	noErr(t, "deleting another account", remove("account-2"))
	broken, stop := context.WithCancel(t.Context())
	stop()
	if err := deletions.DeleteAccount(broken, "account-2"); err == nil || errors.Is(err, ingestapp.ErrAccountHadFief) {
		t.Errorf("deleting with the fiefs unreadable = %v, want that error", err)
	}
}

// TestNoFiefIsApprovedOnAnAccountBeingDeleted checks that an approval on an account waits
// for the change that deletes it.
func TestNoFiefIsApprovedOnAnAccountBeingDeleted(t *testing.T) {
	t.Parallel()
	f := newPlacedFixture(t)
	f.proposeOnAccount(t)
	deletions := newAccounts(&connectorDeps{pool: f.pool, ledger: ledgerapp.New(ledgerpg.New(joined(f.pool)))}, nil, accountTerms{}).Deletions
	approve := func() error { return f.fiefs.Approve(t.Context(), "f1", terms(fiefs.ModeApproveEach)) }
	noErr(t, "deleting", f.store.InTx(t.Context(), func(ctx context.Context) error {
		noErr(t, "deleting", deletions.DeleteAccount(ctx, "account-1"))
		if err := approve(); !errors.Is(err, fiefsapp.ErrBusy) {
			t.Errorf("approving meanwhile = %v, want ErrBusy", err)
		}
		return nil
	}))
}
