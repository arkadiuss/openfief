package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/prototext"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	thesisv1connect "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1/thesisv1connect"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// fiefCalls are every call of the FiefService, for a session and the fief id.
func fiefCalls(t *testing.T, c viewsv1connect.FiefServiceClient, session string, id fiefs.ID) map[string]func() error {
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
			return outcome(c.GetFief(ctx, connect.NewRequest(&viewsv1.GetFiefRequest{Origin: localUI, SessionToken: session, FiefId: string(id)})))
		},
		"ListFiefOrders": func() error {
			return outcome(c.ListFiefOrders(ctx, connect.NewRequest(&viewsv1.ListFiefOrdersRequest{Origin: localUI, SessionToken: session, FiefId: string(id)})))
		},
		"GetFiefWaiting": func() error {
			return outcome(c.GetFiefWaiting(ctx, connect.NewRequest(&viewsv1.GetFiefWaitingRequest{Origin: localUI, SessionToken: session, FiefId: string(id)})))
		},
		"ListFiefWakes": func() error {
			return outcome(c.ListFiefWakes(ctx, connect.NewRequest(&viewsv1.ListFiefWakesRequest{Origin: localUI, SessionToken: session, FiefId: string(id)})))
		},
		"ListFiefHistory": func() error {
			return outcome(c.ListFiefHistory(ctx, connect.NewRequest(&viewsv1.ListFiefHistoryRequest{Origin: localUI, SessionToken: session, FiefId: string(id)})))
		},
	}
}

// readersFixture is a real core over fiefs on two accounts of the demo: shared, on the one that
// Alice may view, with orders and a thesis; other, on another; and asked, only proposed.
type readersFixture struct {
	*ledgerFixture

	client        func(caller string) viewsv1connect.FiefServiceClient
	theses        thesisv1connect.ThesisServiceClient
	auth          authAPI
	owner, viewer string
}

const (
	sharedFief fiefs.ID = "shared"
	otherFief  fiefs.ID = "other"
	askedFief  fiefs.ID = "asked"
	// readersThesis is what the thesis of the fiefs says, and what the agent named its order
	// after: nobody without the thesis grant may be told either.
	readersThesis = "Demand outlasts the drought."
	telltaleOrder = "drought-buy"
)

func newReadersFixture(t *testing.T) *readersFixture {
	t.Helper()
	f := newLedgerFixture(t)
	f.byHand = true // the core started below takes the fixture's jobs
	for id, account := range map[fiefs.ID]ledger.AccountID{sharedFief: demo.BondsAccount, otherFief: demo.AgentsAccount} {
		f.on[id] = account
		f.sources.accounts = append(f.sources.accounts, fiefs.SleeveAccount{ID: account, Connection: fiefs.ConnectionTrading})
		f.sources.accountCash[account] = zloty(t, "1000000")
	}
	dsn := f.pool.Config().ConnString()
	code, ok := strings.CutPrefix(strings.SplitN(enrollCmd(t, dsn), "\n", 2)[0], localUI+"/enroll#code=")
	if !ok {
		t.Fatal("enroll-link printed no link")
	}
	_, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.DemoSessions = true })
	loadDemo(t, pool)
	f.exec(t, `CREATE SCHEMA demo`, `CREATE TABLE demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL)`,
		`INSERT INTO demo.marker VALUES (true, '1', '2026-10-28')`)
	text := draftSaying(t, readersThesis)
	noErr(t, "saving the thesis", thesispg.New(joined(pool)).Save(t.Context(), fiefThesis, 0, f.at, text, func(context.Context) error { return nil }))
	f.later()
	for _, id := range []fiefs.ID{askedFief, otherFief, sharedFief} {
		f.propose(t, id, "5000")
	}
	f.later()
	for id, account := range f.on {
		on := terms(fiefs.ModeApproveEach)
		on.Account, on.Thesis.SHA256 = account, text.SHA256()
		noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), id, on, f.rules(t, func(*fiefs.RuleSpec) {})))
		noErr(t, "activating", f.fiefs.Activate(t.Context(), id))
	}
	for _, id := range []string{telltaleOrder, telltaleOrder + "-2", telltaleOrder + "-3"} {
		f.later()
		f.submit(t, sharedFief, id, execution.SideBuy, 1)
	}
	auth := authClient(srv.URL, srv.Client(), uiCaller)
	key := passkeyEnroll(t, auth, code)
	owner := passkeyLogin(t, auth, key)
	_, reg := viewerEnroll(t, auth, inviteAlice(t, auth, key, owner))
	theses := thesisv1connect.NewThesisServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(callerToken(uiCaller)))
	return &readersFixture{ledgerFixture: f, auth: auth, owner: owner, viewer: reg.GetSessionToken(), theses: theses, client: func(caller string) viewsv1connect.FiefServiceClient {
		return viewsv1connect.NewFiefServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(callerToken(caller)))
	}}
}

// demoVisitor returns the token of a new demo session.
func (f *readersFixture) demoVisitor(t *testing.T) string {
	t.Helper()
	got, err := f.auth.CreateDemoSession(t.Context(), connect.NewRequest(&identityv1.CreateDemoSessionRequest{Origin: localUI}))
	noErr(t, "opening a demo session", err)
	return got.Msg.GetSessionToken()
}

// The thesis grants of the account the shared fief is on, for Alice and for a demo's visitors.
const (
	thesesToAlice = `INSERT INTO identity.thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at)
		SELECT DISTINCT holder_kind, holder_id, 'account', 'demo-bonds-ike', now() FROM identity.grants WHERE holder_kind = 'person'`
	thesesToVisitors = `INSERT INTO identity.thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at)
		VALUES ('demo_session', '*', 'account', 'demo-bonds-ike', now())`
	noTheses  = "UPDATE identity.thesis_grants SET revoked_at = now() WHERE revoked_at IS NULL"
	noAccount = "UPDATE identity.grants SET revoked_at = now() WHERE holder_kind = 'person' AND revoked_at IS NULL"
)

// TestWhoReadsTheFiefs runs the FiefService through the real core (D-297): a viewer reads the
// fief on the account they may view and a demo's visitor those on every account, their thesis
// only with its grant and never what waits for the owner; to them any other fief is one there
// isn't. A script token, as the session or as the caller, and a caller that is no view plugin
// get nothing. A grant that ends is gone from the next call on.
func TestWhoReadsTheFiefs(t *testing.T) {
	t.Parallel()
	f := newReadersFixture(t)
	ui, visitor := f.client(uiCaller), f.demoVisitor(t)
	f.wantFiefs(t, "the owner", f.owner, true, askedFief, otherFief, sharedFief)
	f.wantFiefs(t, "a viewer", f.viewer, false, sharedFief)
	f.wantFiefs(t, "a demo's visitor", visitor, false, otherFief, sharedFief)
	f.exec(t, thesesToAlice)
	f.wantFiefs(t, "a viewer with the thesis grant", f.viewer, true, sharedFief)
	f.wantFiefs(t, "a demo's visitor without it", visitor, false, otherFief, sharedFief)
	f.exec(t, noTheses, thesesToVisitors)
	f.wantFiefs(t, "a viewer whose thesis grant ended", f.viewer, false, sharedFief)
	f.wantFiefs(t, "a demo's visitor with it", visitor, true, otherFief, sharedFief)
	f.exec(t, noAccount)
	f.wantFiefs(t, "a viewer whose grant ended", f.viewer, false)

	token, err := f.auth.CreateScriptToken(t.Context(), connect.NewRequest(&identityv1.CreateScriptTokenRequest{Origin: localUI, SessionToken: f.owner, Name: "nightly"}))
	noErr(t, "making a script token", err)
	for _, tt := range []struct {
		name    string
		c       viewsv1connect.FiefServiceClient
		session string
		want    connect.Code
	}{
		{"a script token as the session", ui, token.Msg.GetSecret(), connect.CodeUnauthenticated},
		{"a script token as the caller", f.client(token.Msg.GetSecret()), f.owner, connect.CodePermissionDenied},
		{"a caller that is no view plugin", f.client("wrong"), f.owner, connect.CodePermissionDenied},
		{"a caller that is no view plugin, for a reader", f.client("wrong"), visitor, connect.CodePermissionDenied},
		{"no session", ui, "", connect.CodeUnauthenticated},
	} {
		for name, call := range fiefCalls(t, tt.c, tt.session, sharedFief) {
			if err := call(); connect.CodeOf(err) != tt.want {
				t.Errorf("%s by %s = %v, want %s", name, tt.name, err, tt.want)
			}
		}
	}
	checkReadAPIHasNoFief(t)
}

// wantFiefs checks that session reads exactly the fiefs want, by every call, a row at a time, and
// the shared one's thesis only with theses.
func (f *readersFixture) wantFiefs(t *testing.T, who, session string, theses bool, want ...fiefs.ID) {
	t.Helper()
	f.checkFiefList(t, who, session, theses, want)
	if session == f.owner {
		return
	}
	c := f.client(uiCaller)
	for _, id := range []fiefs.ID{askedFief, otherFief, sharedFief, "none"} {
		for name, call := range fiefCalls(t, c, session, id) {
			code, callErr := codeFor(name, slices.Contains(want, id)), call()
			if (code == 0 && callErr != nil) || (code != 0 && connect.CodeOf(callErr) != code) {
				t.Errorf("%s: %s of %s = %v, want %s", who, name, id, callErr, code)
			}
		}
	}
	if slices.Contains(want, sharedFief) {
		f.checkShared(t, who, session, theses)
	}
}

// checkFiefList checks who's list for wantFiefs.
func (f *readersFixture) checkFiefList(t *testing.T, who, session string, theses bool, want []fiefs.ID) {
	t.Helper()
	c, ctx, owner := f.client(uiCaller), t.Context(), session == f.owner
	found, err := c.HasFiefs(ctx, connect.NewRequest(&viewsv1.HasFiefsRequest{Origin: localUI, SessionToken: session}))
	if err != nil || found.Msg.GetAny() != (len(want) > 0) {
		t.Errorf("%s: HasFiefs = %v, %v, want %v", who, found, err, len(want) > 0)
	}
	got := make([]fiefs.ID, 0, len(want))
	for _, l := range everyPage(t, func(token string) ([]*viewsv1.Fief, string, error) {
		page, listErr := c.ListFiefs(ctx, connect.NewRequest(&viewsv1.ListFiefsRequest{Origin: localUI, SessionToken: session, PageSize: 1, PageToken: token}))
		if listErr != nil {
			return nil, "", listErr //nolint:wrapcheck // the test reads the call's own error
		}
		return page.Msg.GetFiefs(), page.Msg.GetNextPageToken(), nil
	}) {
		got = append(got, fiefs.ID(l.GetId()))
		checkThesis(t, who+"'s list", l, owner || (theses && l.GetId() == string(sharedFief)))
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("%s: the list has %v, want %v", who, got, want)
	}
}

// codeFor is how a call of a reader's ends, for a fief they may see or not: 0 for well.
func codeFor(call string, seen bool) connect.Code {
	switch {
	case call == "GetFiefWaiting":
		return connect.CodePermissionDenied
	case seen, call == "HasFiefs", call == "ListFiefs":
		return 0
	}
	return connect.CodeNotFound
}

// everyPage reads every page of a list.
func everyPage[T any](t *testing.T, read func(token string) ([]T, string, error)) []T {
	t.Helper()
	var all []T
	for token := ""; ; {
		got, next, err := read(token)
		noErr(t, "reading a page", err)
		if all = append(all, got...); next == "" {
			return all
		}
		token = next
	}
}

// checkThesis checks that a fief has its thesis or says that it is withheld, and names it nowhere.
func checkThesis(t *testing.T, where string, f *viewsv1.Fief, has bool) {
	t.Helper()
	text := prototext.Format(f)
	if has != strings.Contains(text, readersThesis) || has == f.GetThesisWithheld() || (!has && (strings.Contains(text, fiefThesis) || strings.Contains(text, "drought"))) {
		t.Errorf("%s, with the thesis %v: %s", where, has, text)
	}
}

// checkShared checks what a reader is told of the shared fief: its numbers, every order under a
// name that isn't the agent's, and its history from the owner's first approval on.
func (f *readersFixture) checkShared(t *testing.T, who, session string, theses bool) {
	t.Helper()
	c, ctx := f.client(uiCaller), t.Context()
	one, err := c.GetFief(ctx, connect.NewRequest(&viewsv1.GetFiefRequest{Origin: localUI, SessionToken: session, FiefId: string(sharedFief)}))
	noErr(t, who+" reading the fief", err)
	got := one.Msg.GetFief()
	checkThesis(t, who+"'s fief", got, theses)
	if got.GetLease().GetAmount() != "5000" || got.GetState() != viewsv1.FiefState_FIEF_STATE_ACTIVE || got.GetUsage() == nil || got.OpenOrders != nil {
		t.Errorf("%s: the fief is %v", who, got)
	}
	orders := map[string]bool{}
	for _, o := range everyPage(t, func(token string) ([]*viewsv1.FiefOrder, string, error) {
		page, listErr := c.ListFiefOrders(ctx, connect.NewRequest(&viewsv1.ListFiefOrdersRequest{Origin: localUI, SessionToken: session, FiefId: string(sharedFief), PageSize: 1, PageToken: token}))
		if listErr != nil {
			return nil, "", listErr //nolint:wrapcheck // the test reads the call's own error
		}
		return page.Msg.GetOrders(), page.Msg.GetNextPageToken(), nil
	}) {
		orders[o.GetId()] = true
		if strings.Contains(prototext.Format(o), "drought") || o.GetDecision() == nil {
			t.Errorf("%s: an order: %v", who, o)
		}
	}
	if len(orders) != 3 {
		t.Errorf("%s: %d orders, want the 3 there are", who, len(orders))
	}
	f.checkSharedHistory(t, who, session)
}

// checkSharedHistory checks a reader's history of the shared fief, and that they aren't told what waits.
func (f *readersFixture) checkSharedHistory(t *testing.T, who, session string) {
	t.Helper()
	c, ctx := f.client(uiCaller), t.Context()
	awaiting, err := c.ListFiefOrders(ctx, connect.NewRequest(&viewsv1.ListFiefOrdersRequest{Origin: localUI, SessionToken: session, FiefId: string(sharedFief), AwaitingOwner: true}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("%s: what waits for the owner = %v, %v, want it refused", who, awaiting, err)
	}
	history, err := c.ListFiefHistory(ctx, connect.NewRequest(&viewsv1.ListFiefHistoryRequest{Origin: localUI, SessionToken: session, FiefId: string(sharedFief)}))
	noErr(t, who+" reading the history", err)
	entries := history.Msg.GetEntries()
	if len(entries) != 3 || entries[0].GetTransition().GetTo() != viewsv1.FiefState_FIEF_STATE_ACTIVE {
		t.Errorf("%s: the history is %v, want the decision, the approval and the start", who, entries)
	}
	for _, e := range entries {
		if e.GetTransition().GetTo() == viewsv1.FiefState_FIEF_STATE_PROPOSED {
			t.Errorf("%s: the history has the proposal: %v", who, e)
		}
	}
}

// TestAReaderIsToldNothingWhileNobodyCanSay has an authorizer that doesn't answer: every call of a
// reader fails as unavailable, and none says that there is a fief or none.
func TestAReaderIsToldNothingWhileNobodyCanSay(t *testing.T) {
	t.Parallel()
	f := newReadersFixture(t)
	f.exec(t, "ALTER TABLE identity.grants RENAME TO grants_gone")
	for name, call := range fiefCalls(t, f.client(uiCaller), f.viewer, sharedFief) {
		if name == "GetFiefWaiting" {
			continue
		}
		if err := call(); err == nil || connect.CodeOf(err) == connect.CodeNotFound || strings.Contains(err.Error(), "grants") {
			t.Errorf("%s = %v, want a failure that says nothing", name, err)
		}
	}
	for name, call := range fiefCalls(t, f.client(uiCaller), f.owner, sharedFief) {
		noErr(t, "the owner's "+name, call())
	}
}

// checkReadAPIHasNoFief checks that no method of the read API is about a fief: its
// callers include script tokens, the MCP server and the Ask box.
func checkReadAPIHasNoFief(t *testing.T) {
	t.Helper()
	methods := viewsv1.File_openfief_views_v1_read_service_proto.Services().Get(0).Methods()
	for i := range methods.Len() {
		if name := string(methods.Get(i).Name()); strings.Contains(strings.ToLower(name), "fief") {
			t.Errorf("the read API serves %s: the FiefService says who reads a fief", name)
		}
	}
}
