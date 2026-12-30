package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// lotOwner is an owner who adds bond lots over a running core.
type lotOwner struct {
	srv      *httptest.Server
	session  string
	accounts ingestv1connect.AccountServiceClient
	lots     bondLotAPI
}

// create creates the account named Mistyped bonds, fed by bonds-main, and
// returns its ID.
func (o *lotOwner) create(t *testing.T) string {
	t.Helper()
	got, err := o.accounts.CreateAccount(t.Context(), connect.NewRequest(&ingestv1.CreateAccountRequest{
		Origin: localUI, SessionToken: o.session, Name: "Mistyped bonds", Sleeve: "bonds", Institution: "treasury-bonds", ConnectorInstance: "bonds-main",
	}))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	return got.Msg.GetAccount().GetId()
}

// addLot adds the synthetic lot to account and fails t unless its deposit
// and its buy are both new.
func (o *lotOwner) addLot(t *testing.T, account string) {
	t.Helper()
	got, err := o.lots.AddBondLot(t.Context(), edoRequest(o.session, account))
	if err != nil || got.Msg.GetNew() != 2 {
		t.Fatalf("AddBondLot = %v, %v; want a new deposit and buy", got, err)
	}
}

// deleteAccount asks the core to delete account.
func (o *lotOwner) deleteAccount(t *testing.T, account string) error {
	t.Helper()
	_, err := o.accounts.DeleteAccount(t.Context(), connect.NewRequest(&ingestv1.DeleteAccountRequest{Origin: localUI, SessionToken: o.session, AccountId: account}))
	if err != nil {
		return fmt.Errorf("owner service: %w", err)
	}
	return nil
}

// named returns the IDs of the accounts named Mistyped bonds that the read
// API lists.
func (o *lotOwner) named(t *testing.T) []string {
	t.Helper()
	var got viewsv1.ListAccountsResponse
	getJSON(t, o.srv, "/v1/accounts", o.session, &got)
	var ids []string
	for _, a := range got.GetAccounts() {
		if a.GetName() == "Mistyped bonds" {
			ids = append(ids, a.GetId())
		}
	}
	return ids
}

// TestMistypedLotAccount runs the story of a mistyped bond lot (D-120)
// through the real core: the owner creates an account, adds a lot, deletes
// it, deletes the account, which no longer shows, creates it again with the
// same name and adds the same lot, and sees only the new account's. The log
// keeps the first one's history (D-18).
func TestMistypedLotAccount(t *testing.T) {
	t.Parallel()
	o, pool := newLotOwner(t)
	old := o.create(t)
	o.deleteMistyped(t, old)

	again := o.create(t)
	o.addLot(t, again)
	if diff := cmp.Diff([]string{again}, o.named(t)); diff != "" || again == old {
		t.Errorf("accounts of the name (-want +got):\n%s\nthe new one's ID is %s, the old one's %s", diff, again, old)
	}
	var txs viewsv1.ListTransactionsResponse
	getJSON(t, o.srv, "/v1/accounts/"+again+"/transactions", o.session, &txs)
	if n := len(txs.GetTransactions()); n != 2 {
		t.Errorf("the new account has %d transactions, want its deposit and buy", n)
	}
	var kept int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM ledger.transaction_versions WHERE account_id = $1", old).Scan(&kept); err != nil || kept != 4 {
		t.Errorf("the log keeps %d versions of the deleted account, %v; want the deposit, the buy and their deletions", kept, err)
	}
}

// newLotOwner starts the core with the demo registry and a bonds connector,
// and returns the owner's session against it and the core's database.
func newLotOwner(t *testing.T) (*lotOwner, *pgxpool.Pool) {
	t.Helper()
	dsn := emptyDatabase(t)
	out := enrollCmd(t, dsn)
	c, srv, pool := startCoreForUI(t, dsn, func(*serveConfig) {})
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	saveDemoRegistry(t, dsn)
	port := serveConnector(t, bondsConnector{})
	c.deps.entries.set(connectrpc.NewClient(connectrpc.H2CClient(), func(string) (string, error) {
		return fmt.Sprintf("http://127.0.0.1:%d", port), nil
	}, staticTokens{}))
	c.deps.entries.setDiscovery(bondsDiscovery{})
	return &lotOwner{
		srv: srv, session: passkeyLogin(t, ac, passkeyEnroll(t, ac, enrollCode(t, out))), lots: bondLotClient(srv, uiCaller),
		accounts: ingestv1connect.NewAccountServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(viewBearer(uiCaller))),
	}, pool
}

// deleteMistyped adds a lot to the account old, which keeps it from being
// deleted, deletes the lot and the account, and checks that it is gone.
func (o *lotOwner) deleteMistyped(t *testing.T, old string) {
	t.Helper()
	o.addLot(t, old)
	const inUse = "This account still has 2 transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first."
	if err := o.deleteAccount(t, old); connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.HasSuffix(err.Error(), "failed_precondition: "+inUse) {
		t.Errorf("deleting the account with its lot = %v, want FailedPrecondition with %q alone", err, inUse)
	}
	if _, err := o.lots.DeleteBondLot(t.Context(), connect.NewRequest(&ingestv1.DeleteBondLotRequest{
		Origin: localUI, SessionToken: o.session, AccountId: old, Series: "EDO0536", PurchaseDate: "2026-05-04",
	})); err != nil {
		t.Fatalf("DeleteBondLot: %v", err)
	}
	if err := o.deleteAccount(t, old); err != nil {
		t.Fatalf("deleting the account without its lot: %v", err)
	}
	if ids := o.named(t); len(ids) != 0 {
		t.Errorf("the read API still lists %v", ids)
	}
	if r := get(t, o.srv, "/v1/accounts/"+old+"/transactions", o.session); r.status != http.StatusNotFound {
		t.Errorf("the deleted account's transactions = %d, want 404", r.status)
	}
	if _, err := o.lots.AddBondLot(t.Context(), edoRequest(o.session, old)); err == nil {
		t.Error("a lot was added to the deleted account")
	}
}
