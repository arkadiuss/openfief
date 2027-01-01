package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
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
	const kind = identity.ApprovalKind("test.change")
	kinds := identityapp.ApprovalKinds{kind: {Lifetime: time.Hour}}
	dsn := emptyDatabase(t)
	code := enrollCode(t, enrollCmd(t, dsn))
	_, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.ApprovalKinds = kinds })
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	dev := passkeyEnroll(t, ac, code)
	session := passkeyLogin(t, ac, dev)

	approvals, err := newApprovals(pool, kinds, nil, time.Now)
	if err != nil {
		t.Fatalf("newApprovals: %v", err)
	}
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

// TestOwnerSideHasItsOwnConnections checks that the owner signs in, and is checked,
// while something holds every connection of the core's pool.
func TestOwnerSideHasItsOwnConnections(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	code := enrollCode(t, enrollCmd(t, dsn))
	_, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) {
		if n := cfg.Auth.Pool.Config().MaxConns; n != ownerConns {
			t.Errorf("the owner's side has %d connections, want %d", n, ownerConns)
		}
	})
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	dev := passkeyEnroll(t, ac, code)
	for range pool.Config().MaxConns {
		conn, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatalf("Acquire: %v", err)
		}
		t.Cleanup(conn.Release)
	}
	session := passkeyLogin(t, ac, dev)
	if _, err := ac.WhoAmI(t.Context(), connect.NewRequest(&identityv1.WhoAmIRequest{Origin: localUI, SessionToken: session})); err != nil {
		t.Errorf("WhoAmI with the core's pool used up: %v", err)
	}
}

// letGo is an ender that notes that it was told, in a transaction of the
// core's.
type letGo struct{ told chan identity.ApprovalState }

func (l letGo) ApprovalEnded(ctx context.Context, ended *identity.Approval) error {
	if _, ok := txOf(ctx); !ok {
		return ErrNoChangeTx
	}
	l.told <- ended.State
	return nil
}

// wantTold waits for the context to be told of an end, which must be want.
func (l letGo) wantTold(t *testing.T, want identity.ApprovalState) {
	t.Helper()
	select {
	case got := <-l.told:
		if got != want {
			t.Errorf("the context was told %q, want %q", got, want)
		}
	case <-time.After(time.Minute):
		t.Fatalf("the context was not told of the %s request", want)
	}
}

// TestEndsReachTheContextOnARealCore checks that the owner's denial and a
// running core's own job have the context that asked let go in a transaction of
// the core's.
func TestEndsReachTheContextOnARealCore(t *testing.T) {
	t.Parallel()
	const kind = identity.ApprovalKind("test.change")
	ender := letGo{told: make(chan identity.ApprovalState, 4)}
	kinds := identityapp.ApprovalKinds{kind: {Lifetime: time.Hour, Ender: ender}}
	dsn := emptyDatabase(t)
	code := enrollCode(t, enrollCmd(t, dsn))
	c, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.ApprovalKinds = kinds })
	request := func(now func() time.Time) identity.ApprovalID {
		approvals, err := newApprovals(pool, kinds, nil, now)
		if err != nil {
			t.Fatalf("newApprovals: %v", err)
		}
		asked, err := approvals.Request(t.Context(), &identity.ApprovalItem{
			Kind: kind, Subject: "subject-1", Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte("b")},
		}, time.Time{})
		if err != nil {
			t.Fatalf("Request: %v", err)
		}
		return asked.ID
	}

	ac := authClient(srv.URL, srv.Client(), uiCaller)
	session := passkeyLogin(t, ac, passkeyEnroll(t, ac, code))
	ui := identityv1connect.NewApprovalServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(viewBearer(uiCaller)))
	if _, err := ui.DenyApproval(t.Context(), connect.NewRequest(&identityv1.DenyApprovalRequest{
		Origin: localUI, SessionToken: session, ApprovalId: string(request(coreNow)),
	})); err != nil {
		t.Fatalf("DenyApproval: %v", err)
	}
	ender.wantTold(t, identity.ApprovalDenied)

	// The core's job ran by itself as the core started; its next run is a minute
	// away, so the test asks for one.
	awaitJobDone(t, pool, expireApprovals{}.Kind())
	request(func() time.Time { return coreNow().Add(-2 * time.Hour) })
	if _, err := c.river.Insert(t.Context(), expireApprovals{}, nil); err != nil {
		t.Fatalf("asking for a run of the job: %v", err)
	}
	ender.wantTold(t, identity.ApprovalExpired)
}

// awaitJobDone waits until a job of kind has completed.
func awaitJobDone(t *testing.T, pool *pgxpool.Pool, kind string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	for done := false; !done; {
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM river.river_job WHERE kind = $1 AND state = 'completed') FROM pg_sleep(0.02)`, kind).Scan(&done)
		if err != nil {
			t.Fatalf("no %s job completed: %v", kind, err)
		}
	}
}

// errReservation is a consumer's failure that quotes its record.
var errReservation = errors.New("reservation of 63.10 USD")

// failingExpirer is an expirer whose consumer failed with a text of its own.
type failingExpirer struct{ expire, withdraw error }

func (f failingExpirer) ExpireDue(context.Context) ([]identity.ApprovalID, error) {
	return nil, f.expire
}

func (f failingExpirer) WithdrawVoid(context.Context) ([]identity.ApprovalID, error) {
	return nil, f.withdraw
}

func (failingExpirer) SettleEnds(context.Context) ([]identityapp.FailedEnd, error) { return nil, nil }

// owingExpirer is an expirer whose contexts did not let go of owed.
type owingExpirer struct{ owed []identityapp.FailedEnd }

func (owingExpirer) WithdrawVoid(context.Context) ([]identity.ApprovalID, error) { return nil, nil }

func (owingExpirer) ExpireDue(context.Context) ([]identity.ApprovalID, error) { return nil, nil }

func (o owingExpirer) SettleEnds(context.Context) ([]identityapp.FailedEnd, error) {
	return o.owed, nil
}

// TestOwedEndIsReported checks that each context that did not let go is logged by
// the approval's ID, without its text (GR-12), as an error once that lasts, and
// fails no run.
func TestOwedEndIsReported(t *testing.T) {
	t.Parallel()
	var lines bytes.Buffer
	owed := func(id identity.ApprovalID, since time.Duration, err error) identityapp.FailedEnd {
		return identityapp.FailedEnd{OwedEnd: identity.OwedEnd{ID: id, Since: coreNow().Add(-since), Attempts: 1}, Err: err}
	}
	w := &approvalsWorker{now: coreNow, log: slog.New(slog.NewTextHandler(&lines, nil)), approvals: owingExpirer{[]identityapp.FailedEnd{
		owed("00112233445566aa", time.Minute, errReservation), owed("00112233445566bb", time.Hour, identityapp.ErrEnderTimeout),
	}}}
	if err := w.Work(t.Context(), nil); err != nil {
		t.Errorf("Work: %v", err)
	}
	got := strings.Split(strings.TrimSpace(lines.String()), "\n")
	if len(got) != 2 || strings.Contains(lines.String(), "63.10") {
		t.Fatalf("logged %q", got)
	}
	for i, want := range [][]string{{"level=WARN", "approval=00112233445566aa", "attempts=2"}, {"level=ERROR", "approval=00112233445566bb", "owed_for=1h0m0s"}} {
		for _, part := range want {
			if !strings.Contains(got[i], part) {
				t.Errorf("line %d is %q, want %s in it", i+1, got[i], part)
			}
		}
	}
}

// TestExpiryFailureIsReportedWithoutItsText checks that the job fails when an
// expired approval did not end, or one that can't be used any more was not
// withdrawn, and says so without the consumer's text, which may quote a record
// (GR-12).
func TestExpiryFailureIsReportedWithoutItsText(t *testing.T) {
	t.Parallel()
	for said, fails := range map[string]failingExpirer{"did not end": {expire: errReservation}, "were not withdrawn": {withdraw: errReservation}} {
		var lines bytes.Buffer
		w := &approvalsWorker{approvals: fails, log: slog.New(slog.NewTextHandler(&lines, nil))}
		err := w.Work(t.Context(), nil)
		if !errors.Is(err, errApprovalsLeft) || strings.Contains(err.Error()+lines.String(), "63.10") || !strings.Contains(lines.String(), said) {
			t.Errorf("Work = %v, logging %q, want %q", err, lines.String(), said)
		}
	}
}

// TestServeAsksForNoApprovals checks that serve configures no kind of approval:
// no context asks for one yet
// (docs/concepts/identity.md, "Approvals").
func TestServeAsksForNoApprovals(t *testing.T) {
	t.Parallel()
	cmd, err := parseArgs([]string{"serve", "--authz=policy"}, func(name string) string {
		if name == "OPENFIEF_DSN" {
			return testDSN
		}
		return ""
	})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if kinds := cmd.Serve.Auth.ApprovalKinds; len(kinds) != 0 {
		t.Errorf("serve configures %d kinds of approval, want none", len(kinds))
	}
}

// shownOnPage is the digest a page makes of the approval it shows and rendered
// as format, written from what approval.proto says of it and not with the core's
// own function.
func shownOnPage(a *identityv1.GetApprovalResponse, format string) [sha256.Size]byte {
	r, content := a.GetApproval(), sha256.Sum256(a.GetContent())
	var b strings.Builder
	for _, part := range []string{
		"openfief.approval.shown.v1", r.GetId(), r.GetKind(), r.GetSubject(), format, string(content[:]),
		strconv.FormatInt(r.GetExpiresAt().GetSeconds()*1_000_000+int64(r.GetExpiresAt().GetNanos())/1_000, 10),
	} {
		fmt.Fprintf(&b, "%d:%s", len(part), part)
	}
	return sha256.Sum256([]byte(b.String()))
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
	full, err := ui.GetApproval(t.Context(), connect.NewRequest(&identityv1.GetApprovalRequest{Origin: localUI, SessionToken: session, ApprovalId: id}))
	if err != nil {
		t.Fatalf("GetApproval: %v", err)
	}
	shown := shownOnPage(full.Msg, "test.change.v1")
	begun, err := ui.BeginApproval(t.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{
		Origin: localUI, SessionToken: session, ApprovalId: id, ShownSha256: shown[:],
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
	srv := httptest.NewServer(withApprovalService(http.NotFoundHandler(), authServing(t, identityapp.ApprovalKinds{"test.change": {Lifetime: time.Hour}}), refuse, quiet()))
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
		"WithdrawApproval": func() error {
			return outcome(c.WithdrawApproval(t.Context(), connect.NewRequest(&identityv1.WithdrawApprovalRequest{})))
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

// authServing is the owner's side of approvals of kinds, over nothing.
func authServing(t *testing.T, kinds identityapp.ApprovalKinds) *identityapp.Auth {
	t.Helper()
	origins, err := identity.NewOrigins([]string{localUI})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	auth, err := identityapp.NewAuth(nil, nil, nil, nil, identityapp.AuthConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy()},
		time.Now, nil, identityapp.WithApprovalKinds(kinds, nil))
	if err != nil {
		t.Fatalf("NewAuth: %v", err)
	}
	return auth
}

// TestNoApprovalServiceWithoutAKind checks that a core that asks for no approval
// answers the UI as one that has no such service, so the UI shows nothing of
// approvals.
func TestNoApprovalServiceWithoutAKind(t *testing.T) {
	t.Parallel()
	_, srv, _ := startCoreForUI(t, emptyDatabase(t), func(*serveConfig) {})
	c := identityv1connect.NewApprovalServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(viewBearer(uiCaller)))
	_, err := c.ListApprovals(t.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{}))
	if connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Errorf("ListApprovals = %v, want %s", err, connect.CodeUnimplemented)
	}
}

// refuseAll is the callers' port of a door that is not the caller's.
type refuseAll struct{}

func (refuseAll) VerifyCaller(context.Context, string) (string, error) {
	return "", identityconnect.ErrCallerRefused
}

// TestFullCallbacksAreAnError checks that a kind whose calls hang until it has no
// room is an error in the core's log, which names the kind.
func TestFullCallbacksAreAnError(t *testing.T) {
	t.Parallel()
	var lines bytes.Buffer
	logFull(slog.New(slog.NewTextHandler(&lines, nil)))(identityapp.FullCallbacks{Kind: "test.change", Hung: 2, Limit: 3})
	for _, want := range []string{"level=ERROR", "kind=test.change", "hung=2", "limit=3"} {
		if !strings.Contains(lines.String(), want) {
			t.Errorf("the log %q has no %s", lines.String(), want)
		}
	}
}

// TestApprovalsNeedANewDatabase checks that a kind of approval is refused below
// PostgreSQL 17, and nothing is when none is configured.
func TestApprovalsNeedANewDatabase(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		version, kinds int
		want           error
	}{
		{160015, 0, nil}, {160015, 1, errOldDatabase}, {169999, 2, errOldDatabase}, {170000, 1, nil}, {180007, 3, nil},
	} {
		if err := approvalsOn(tt.version, tt.kinds); !errors.Is(err, tt.want) {
			t.Errorf("%d kinds on %d = %v, want %v", tt.kinds, tt.version, err, tt.want)
		}
	}
}

// TestServeRefusesApprovalsOnAnOldDatabase checks that what serve asks for asks the
// real server, which is 16 or 18 in CI.
func TestServeRefusesApprovalsOnAnOldDatabase(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	pool, closePools, err := openPools(t.Context(), dsn, &authConfig{})
	if err != nil {
		t.Fatalf("openPools: %v", err)
	}
	t.Cleanup(closePools)
	if none := checkApprovalsDatabase(t.Context(), pool, 0); none != nil {
		t.Errorf("with no kind of approval: %v", none)
	}
	var modern bool
	if scanErr := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM pg_settings WHERE name = 'transaction_timeout')`).Scan(&modern); scanErr != nil {
		t.Fatalf("asking for transaction_timeout: %v", scanErr)
	}
	err = checkApprovalsDatabase(t.Context(), pool, 1)
	if refused := errors.Is(err, errOldDatabase); refused == modern || (err != nil && !refused) {
		t.Errorf("with a kind of approval = %v, on a server that limits transactions: %t", err, modern)
	}
}

// TestServeWaitsForItsDatabase checks that a core whose database isn't there yet asks again,
// whether it serves approvals or not, that one too old ends the start at once, and that the
// pools open without a database.
func TestServeWaitsForItsDatabase(t *testing.T) {
	t.Parallel()
	_, closePools, err := openPools(t.Context(), "postgres://nobody@127.0.0.1:1/none", &authConfig{
		ApprovalKinds: identityapp.ApprovalKinds{"test.change": {Lifetime: time.Hour}},
	})
	if err != nil {
		t.Fatalf("openPools without a database: %v", err)
	}
	closePools()
	synctest.Test(t, func(t *testing.T) {
		answers := []error{errSourceDown, errSourceDown, nil}
		asked := 0
		began := time.Now()
		if err := untilReady(t.Context(), quiet(), func(context.Context) error { asked++; return answers[asked-1] }); err != nil || asked != 3 || time.Since(began) != 2*retryEvery {
			t.Errorf("a database that comes late: %v after %d tries and %s", err, asked, time.Since(began))
		}
		if err := untilReady(t.Context(), quiet(), func(context.Context) error { return errOldDatabase }); !errors.Is(err, errOldDatabase) {
			t.Errorf("a database that is too old: %v, want errOldDatabase", err)
		}
	})
}

// TestDatabaseManifestsPinTheMajor checks that every database cluster we ship or
// test pins the same major version, one that approvals run on, and that the one the
// release ships pins its image by digest, with the tag kept for a reader and Renovate.
func TestDatabaseManifestsPinTheMajor(t *testing.T) {
	t.Parallel()
	pin := regexp.MustCompile(`(?m)^  imageName: ghcr\.io/cloudnative-pg/postgresql:(\d+)-system-trixie(@sha256:[0-9a-f]{64})?$`)
	for _, path := range []string{"deploy/database/openfief-db.yaml", "deploy/demo/database/cluster.yaml", "test/e2e/testdata/ghostfolio.yaml"} {
		manifest, err := fs.ReadFile(os.DirFS("../.."), path)
		if err != nil {
			t.Fatalf("reading: %v", err)
		}
		if m := pin.FindAllStringSubmatch(string(manifest), -1); len(m) != 1 || m[0][1] != "18" {
			t.Errorf("%s pins %v, want one cluster on 18", path, m)
		} else if path == "deploy/database/openfief-db.yaml" && m[0][2] == "" {
			t.Errorf("%s names its image by tag alone, want it pinned by digest", path)
		}
	}
}

// TestDatabaseManifestsLogNoRow checks that every database cluster we ship logs no
// failed statement, with the row it failed on, and still logs what the server says of
// itself, which "fatal" would leave out (D-309).
func TestDatabaseManifestsLogNoRow(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"deploy/database/openfief-db.yaml", "deploy/demo/database/cluster.yaml"} {
		manifest, err := fs.ReadFile(os.DirFS("../.."), path)
		if err != nil {
			t.Fatalf("reading: %v", err)
		}
		for _, setting := range []string{"log_min_messages: log", "log_min_error_statement: panic"} {
			if !strings.Contains(string(manifest), "\n      "+setting+"\n") {
				t.Errorf("%s doesn't set %s", path, setting)
			}
		}
	}
}

// TestCorePoolGrowsWithTheKinds checks that however many kinds of approval are
// configured, each has a call of its own, and that they leave the rest of the core
// connections. No database is asked.
func TestCorePoolGrowsWithTheKinds(t *testing.T) {
	t.Parallel()
	const dsn = "host=127.0.0.1 port=1 user=openfief dbname=openfief sslmode=disable pool_max_conns=4"
	for kinds := range 12 {
		pool, err := newCorePool(t.Context(), dsn, kinds)
		if err != nil {
			t.Fatalf("newCorePool for %d kinds: %v", kinds, err)
		}
		conns := int(pool.Config().MaxConns)
		pool.Close()
		calls, err := identityapp.CallbacksOf(conns, kinds, nil)
		if err != nil {
			t.Fatalf("CallbacksOf for %d kinds: %v", kinds, err)
		}
		if calls.Limit() < kinds || conns-calls.Limit() < 2 {
			t.Errorf("%d kinds have %d calls over %d connections, want one each and 2 connections left", kinds, calls.Limit(), conns)
		}
	}
}
