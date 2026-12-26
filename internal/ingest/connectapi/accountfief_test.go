package connectapi_test

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectapi"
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
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), "a fief was approved for this account") {
		t.Errorf("DeleteAccount = %v, want FailedPrecondition with the reason", err)
	}
}
