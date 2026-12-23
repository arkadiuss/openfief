package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
)

// TestApprovalOnARealCore checks the whole path (D-244) through the core's own
// doors: a context asks in the core's transactions, the built-in UI shows the
// content and has the owner sign it, and the context makes its change with it
// once, with the audit entries in the core's outbox.
func TestApprovalOnARealCore(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	code := enrollCode(t, enrollCmd(t, dsn))
	_, srv, pool := startCoreForUI(t, dsn, func(*serveConfig) {})
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	dev := passkeyEnroll(t, ac, code)
	session := passkeyLogin(t, ac, dev)

	queue, err := newOutbox(pool, time.Now)
	if err != nil {
		t.Fatalf("newOutbox: %v", err)
	}
	const kind = identity.ApprovalKind("test.change")
	approvals := identityapp.NewApprovals(identitypg.NewApprovals(joined(pool)), webauthn.New("OpenFief"), queue,
		identity.ApprovalLifetimes{kind: time.Hour}, time.Now, nil)
	item := &identity.ApprovalItem{
		Kind: kind, Subject: "subject-1",
		Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(`{"to":"b"}`)},
	}
	asked, err := approvals.Request(t.Context(), item, time.Time{})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}

	approveInUI(t, srv, dev, session, string(asked.ID))

	changes := 0
	change := func(context.Context) error { changes++; return nil }
	for n, want := range []error{nil, identity.ErrNotApproved} {
		if useErr := approvals.Use(t.Context(), asked.ID, item, change); !errors.Is(useErr, want) || changes != 1 {
			t.Errorf("Use %d: %v, with %d changes made; want %v and 1", n+1, useErr, changes, want)
		}
	}
	rows, err := pool.Query(t.Context(), `SELECT args->>'action' FROM river.river_job
		WHERE kind = $1 AND args->'refs'->0->>'id' = $2 ORDER BY id`, auditEntryArgs{}.Kind(), string(asked.ID))
	if err != nil {
		t.Fatalf("reading the outbox: %v", err)
	}
	queued, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || !slices.Equal(queued, []string{"approval_requested", "approval_used"}) {
		t.Errorf("the outbox holds %q, %v", queued, err)
	}
}

// approveInUI approves the one open request, id, as the built-in UI does for
// the owner of session, whose passkey is dev's.
func approveInUI(t *testing.T, srv *httptest.Server, dev *virtual.Authenticator, session, id string) {
	t.Helper()
	ui := identityv1connect.NewApprovalServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(viewBearer(uiCaller)))
	open, err := ui.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{Origin: localUI, SessionToken: session}))
	if err != nil || len(open.Msg.GetApprovals()) != 1 || open.Msg.GetApprovals()[0].GetId() != id {
		t.Fatalf("ListApprovals = %v, %v", open, err)
	}
	shown := sha256.Sum256(open.Msg.GetApprovals()[0].GetContent())
	begun, err := ui.BeginApproval(t.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{
		Origin: localUI, SessionToken: session, ApprovalId: id, ContentSha256: shown[:],
	}))
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	cred, err := dev.Get([]byte(begun.Msg.GetOptionsJson()), localUI)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	done, err := ui.FinishApproval(t.Context(), connect.NewRequest(&identityv1.FinishApprovalRequest{
		Origin: localUI, SessionToken: session, CeremonyId: begun.Msg.GetCeremonyId(), CredentialJson: string(cred),
	}))
	if err != nil || done.Msg.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_APPROVED {
		t.Fatalf("FinishApproval = %v, %v", done, err)
	}
}

// TestApprovalServiceIsTheBuiltInUIsAlone checks that the ApprovalService
// answers no plugin but the one that serves browsers, whatever session it
// brings, and lets nothing store its answers.
func TestApprovalServiceIsTheBuiltInUIsAlone(t *testing.T) {
	t.Parallel()
	refuse := refuseAll{}
	srv := httptest.NewServer(withApprovalService(http.NotFoundHandler(), nil, refuse, quiet()))
	t.Cleanup(srv.Close)
	c := identityv1connect.NewApprovalServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(viewBearer(uiCaller)))
	calls := map[string]func() error{
		"ListApprovals": func() error {
			return outcome(c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{})))
		},
		"GetApproval": func() error {
			return outcome(c.GetApproval(t.Context(), connect.NewRequest(&identityv1.GetApprovalRequest{})))
		},
		"BeginApproval": func() error {
			return outcome(c.BeginApproval(t.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{})))
		},
		"FinishApproval": func() error {
			return outcome(c.FinishApproval(t.Context(), connect.NewRequest(&identityv1.FinishApprovalRequest{})))
		},
		"DenyApproval": func() error {
			return outcome(c.DenyApproval(t.Context(), connect.NewRequest(&identityv1.DenyApprovalRequest{})))
		},
	}
	for name, call := range calls {
		if err := call(); connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Errorf("%s of a plugin that serves no browser = %v, want %s", name, err, connect.CodePermissionDenied)
		}
	}
}

// refuseAll is the callers' port of a door that is not the caller's.
type refuseAll struct{}

func (refuseAll) VerifyCaller(context.Context, string) (string, error) {
	return "", identityconnect.ErrCallerRefused
}
