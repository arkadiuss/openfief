package main

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// fiefCalls are every call of the FiefService, for a session.
func fiefCalls(t *testing.T, c viewsv1connect.FiefServiceClient, session string) map[string]func() error {
	t.Helper()
	ctx := t.Context()
	return map[string]func() error{
		"HasFiefs": func() error {
			return outcome(c.HasFiefs(ctx, connect.NewRequest(&viewsv1.HasFiefsRequest{Origin: localUI, SessionToken: session})))
		},
		"ListFiefs": func() error {
			return outcome(c.ListFiefs(ctx, connect.NewRequest(&viewsv1.ListFiefsRequest{Origin: localUI, SessionToken: session})))
		},
		"GetFief": func() error {
			return outcome(c.GetFief(ctx, connect.NewRequest(&viewsv1.GetFiefRequest{Origin: localUI, SessionToken: session, FiefId: "fief-1"})))
		},
		"ListFiefOrders": func() error {
			return outcome(c.ListFiefOrders(ctx, connect.NewRequest(&viewsv1.ListFiefOrdersRequest{Origin: localUI, SessionToken: session, FiefId: "fief-1"})))
		},
		"GetFiefWaiting": func() error {
			return outcome(c.GetFiefWaiting(ctx, connect.NewRequest(&viewsv1.GetFiefWaitingRequest{Origin: localUI, SessionToken: session, FiefId: "fief-1"})))
		},
		"ListFiefHistory": func() error {
			return outcome(c.ListFiefHistory(ctx, connect.NewRequest(&viewsv1.ListFiefHistoryRequest{Origin: localUI, SessionToken: session, FiefId: "fief-1"})))
		},
	}
}

// TestFiefsAreTheOwnersAlone runs the FiefService through the real core: the owner's
// session reads a fief by every call; a viewer's session, a demo session, a script
// token as the session or as the caller, and a caller that is no view plugin are
// refused every one, and the read API serves nothing about a fief.
func TestFiefsAreTheOwnersAlone(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	link, _, _ := strings.Cut(enrollCmd(t, dsn), "\n")
	code, ok := strings.CutPrefix(link, localUI+"/enroll#code=")
	if !ok {
		t.Fatalf("enroll-link printed %q", link)
	}
	_, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.DemoSessions = true })
	loadDemo(t, pool)
	if _, err := pool.Exec(t.Context(), `CREATE SCHEMA demo;
		CREATE TABLE demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL);
		INSERT INTO demo.marker VALUES (true, '1', '2026-10-28')`); err != nil {
		t.Fatalf("writing the demo marker: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO fiefs.fief (fief_id, agent_id, sleeve_id, thesis_id, version, state, mode, suspension, drawdown_limit, currency,
			lease, gains, reserved, cost, exit_reserve, shortfall, created_at, changed_at)
		VALUES ('fief-1', 'agent-1', 'satellite', 'thesis-1', 1, 'proposed', '', '', 0, 'PLN', 5000, '', 0, 0, 0, 0, now(), now())`); err != nil {
		t.Fatalf("proposing a fief: %v", err)
	}
	auth := authClient(srv.URL, srv.Client(), uiCaller)
	ownerKey := passkeyEnroll(t, auth, code)
	owner := passkeyLogin(t, auth, ownerKey)
	_, reg := viewerEnroll(t, auth, inviteAlice(t, auth, ownerKey, owner))
	demoSession, err := auth.CreateDemoSession(t.Context(), connect.NewRequest(&identityv1.CreateDemoSessionRequest{Origin: localUI}))
	if err != nil {
		t.Fatalf("CreateDemoSession: %v", err)
	}
	token, err := auth.CreateScriptToken(t.Context(), connect.NewRequest(&identityv1.CreateScriptTokenRequest{Origin: localUI, SessionToken: owner, Name: "nightly"}))
	if err != nil {
		t.Fatalf("CreateScriptToken: %v", err)
	}
	client := func(caller string) viewsv1connect.FiefServiceClient {
		return viewsv1connect.NewFiefServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(callerToken(caller)))
	}
	checkFiefCalls(t, client(uiCaller), owner, "the owner", 0)
	checkOwnersFief(t, client(uiCaller), owner)
	for _, tt := range []struct {
		name, caller, session string
		want                  connect.Code
	}{
		{"a viewer's session", uiCaller, reg.GetSessionToken(), connect.CodePermissionDenied},
		{"a demo session", uiCaller, demoSession.Msg.GetSessionToken(), connect.CodePermissionDenied},
		{"a script token as the session", uiCaller, token.Msg.GetSecret(), connect.CodeUnauthenticated},
		{"a script token as the caller", token.Msg.GetSecret(), owner, connect.CodePermissionDenied},
		{"a caller that is no view plugin", "wrong", owner, connect.CodePermissionDenied},
		{"no session", uiCaller, "", connect.CodeUnauthenticated},
	} {
		checkFiefCalls(t, client(tt.caller), tt.session, tt.name, tt.want)
	}
	checkReadAPIHasNoFief(t)
}

// checkOwnersFief checks what the owner reads of the proposed fief.
func checkOwnersFief(t *testing.T, c viewsv1connect.FiefServiceClient, session string) {
	t.Helper()
	got, err := c.GetFief(t.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{Origin: localUI, SessionToken: session, FiefId: "fief-1"}))
	if err != nil || got.Msg.GetFief().GetState() != viewsv1.FiefState_FIEF_STATE_PROPOSED || got.Msg.GetFief().GetSleeveName() != "Satellite" ||
		got.Msg.GetFief().GetLease().GetAmount() != "5000" {
		t.Errorf("GetFief = %v, %v, want the proposed fief", got, err)
	}
}

// checkFiefCalls checks that every call of the FiefService with session answers want,
// or succeeds when it is 0.
func checkFiefCalls(t *testing.T, c viewsv1connect.FiefServiceClient, session, by string, want connect.Code) {
	t.Helper()
	for name, call := range fiefCalls(t, c, session) {
		err := call()
		if (want == 0 && err != nil) || (want != 0 && connect.CodeOf(err) != want) {
			t.Errorf("%s by %s = %v, want %s", name, by, err, want)
		}
	}
}

// checkReadAPIHasNoFief checks that no method of the read API is about a fief: its
// callers include script tokens, demo sessions, the MCP server and the Ask box.
func checkReadAPIHasNoFief(t *testing.T) {
	t.Helper()
	methods := viewsv1.File_openfief_views_v1_read_service_proto.Services().Get(0).Methods()
	for i := range methods.Len() {
		if name := string(methods.Get(i).Name()); strings.Contains(strings.ToLower(name), "fief") {
			t.Errorf("the read API serves %s: a fief's records are the owner's alone", name)
		}
	}
}
