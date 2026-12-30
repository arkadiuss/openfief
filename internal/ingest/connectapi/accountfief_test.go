package connectapi_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
)

// hadFief refuses every deletion for a fief of the account's.
type hadFief struct{ app.AccountDeletions }

func (hadFief) DeleteAccount(context.Context, ledger.AccountID) error { return app.ErrAccountHadFief }

// TestTheOwnerReadsWhyAFiefsAccountStays checks that the refusal to delete an account an
// approved fief named reaches the owner as a precondition with its reason, and not as a
// failure of the core.
func TestTheOwnerReadsWhyAFiefsAccountStays(t *testing.T) {
	t.Parallel()
	_, handler := connectapi.NewAccounts(&app.Accounts{Owners: owners{}, Deletions: hadFief{}}, viewOnly(), slog.New(slog.DiscardHandler))
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := ingestv1connect.NewAccountServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(bearer(viewCaller)))
	_, err := c.DeleteAccount(t.Context(), connect.NewRequest(&ingestv1.DeleteAccountRequest{Origin: local, SessionToken: ownerSession, AccountId: bondsAccount}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), "A fief was approved for this account, so it can't be deleted.") {
		t.Errorf("DeleteAccount = %v, want FailedPrecondition with the reason", err)
	}
}

// heldAccount fails every deletion with err.
type heldAccount struct {
	app.AccountDeletions

	err error
}

func (h heldAccount) DeleteAccount(context.Context, ledger.AccountID) error { return h.err }

// TestDeleteAccountSaysWhyWithoutTheChain checks what the owner reads of an
// account that stays: how many transactions keep it and what to do, with
// nothing of the errors wrapped around that; and of a failure nobody wrote a
// text for, the general one.
func TestDeleteAccountSaysWhyWithoutTheChain(t *testing.T) {
	t.Parallel()
	inUse := fmt.Errorf("in one transaction with its audit entry: %w", &ledger.AccountInUseError{Account: bondsAccount, Transactions: 3})
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"transactions keep it", inUse, "failed_precondition: This account still has 3 transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first."},
		{"the store fails", fmt.Errorf("deleting account %s: %w", bondsAccount, errDown), "internal: " + kernel.TextFailed.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, handler := connectapi.NewAccounts(&app.Accounts{Owners: owners{}, Deletions: heldAccount{err: tt.err}}, viewOnly(), slog.New(slog.DiscardHandler))
			srv := httptest.NewServer(handler)
			t.Cleanup(srv.Close)
			c := ingestv1connect.NewAccountServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(bearer(viewCaller)))
			_, err := c.DeleteAccount(t.Context(), connect.NewRequest(&ingestv1.DeleteAccountRequest{Origin: local, SessionToken: ownerSession, AccountId: bondsAccount}))
			if err == nil || err.Error() != tt.want {
				t.Errorf("DeleteAccount = %v, want %q", err, tt.want)
			}
		})
	}
}

// TestAViewerLearnsNothingOfWhatExists checks that a session that isn't the
// owner's reads one and the same refusal for an account and a connector that
// exist, that don't, and that it may not change. The use cases hold no store,
// so a call that looked anything up before it refused would fail the test.
func TestAViewerLearnsNothingOfWhatExists(t *testing.T) {
	t.Parallel()
	_, handler := connectapi.NewAccounts(&app.Accounts{Owners: owners{}}, viewOnly(), slog.New(slog.DiscardHandler))
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := ingestv1connect.NewAccountServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(bearer(viewCaller)))
	for _, account := range []string{bondsAccount, deniedAccount, "acc-none", ""} {
		_, deleted := c.DeleteAccount(t.Context(), connect.NewRequest(&ingestv1.DeleteAccountRequest{Origin: local, SessionToken: readSession, AccountId: account}))
		_, mapped := c.RemapBrokerAccount(t.Context(), connect.NewRequest(&ingestv1.RemapBrokerAccountRequest{
			Origin: local, SessionToken: readSession, ConnectorInstance: "flex-main", BrokerAccount: "U0000001", AccountId: account,
		}))
		for name, err := range map[string]error{"DeleteAccount": deleted, "RemapBrokerAccount": mapped} {
			if want := "permission_denied: " + kernel.TextNotOwner.Error(); err == nil || err.Error() != want {
				t.Errorf("%s of %q = %v, want %q", name, account, err, want)
			}
		}
	}
}
