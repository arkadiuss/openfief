package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
	attentionv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/attention/v1"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// addPasskey adds a passkey called name in the owner session, signed by the
// owner's on dev, and returns the new one's authenticator.
func addPasskey(t *testing.T, c authAPI, dev *virtual.Authenticator, session, name string) *virtual.Authenticator {
	t.Helper()
	ctx := t.Context()
	added, err := virtual.New(nil)
	if err != nil {
		t.Fatalf("virtual.New: %v", err)
	}
	begun, err := c.BeginPasskeyEnrollment(ctx, connect.NewRequest(&identityv1.BeginPasskeyEnrollmentRequest{Origin: localUI, SessionToken: session}))
	if err != nil {
		t.Fatalf("BeginPasskeyEnrollment: %v", err)
	}
	cred, err := added.Create([]byte(begun.Msg.GetOptionsJson()), localUI)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	pending, err := c.SignPasskeyEnrollment(ctx, connect.NewRequest(&identityv1.SignPasskeyEnrollmentRequest{
		Origin: localUI, SessionToken: session, CeremonyId: begun.Msg.GetCeremonyId(), CredentialJson: string(cred), Name: name,
	}))
	if err != nil || pending.Msg.GetName() != name || pending.Msg.GetRpId() != "localhost" {
		t.Fatalf("SignPasskeyEnrollment = %v, %v; want %s on localhost to sign", pending, err, name)
	}
	assertion, err := dev.Get([]byte(pending.Msg.GetOptionsJson()), localUI)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	done, err := c.FinishPasskeyEnrollment(ctx, connect.NewRequest(&identityv1.FinishPasskeyEnrollmentRequest{
		Origin: localUI, SessionToken: session, CeremonyId: pending.Msg.GetCeremonyId(), CredentialJson: string(assertion),
	}))
	if err != nil || done.Msg.GetPasskey().GetName() != name {
		t.Fatalf("FinishPasskeyEnrollment = %v, %v; want %s", done, err, name)
	}
	return added
}

// readNotices are the items a caller reads, and how many open items it is told
// of.
type readNotices struct {
	items []*viewsv1.AttentionItem
	open  int32
}

// passkeyNotices reads the attention items with token.
func passkeyNotices(t *testing.T, srv *httptest.Server, token string) readNotices {
	t.Helper()
	var got viewsv1.ListAttentionItemsResponse
	getJSON(t, srv, "/v1/attention-items", token, &got)
	read := readNotices{open: got.GetOpen()}
	for _, it := range got.GetItems() {
		if it.GetKind() == "passkey-added" {
			read.items = append(read.items, it)
		}
	}
	return read
}

// wantNotice returns the ID of the one notice that says every one of words, and
// fails unless its item is in state.
func wantNotice(t *testing.T, notices []*viewsv1.AttentionItem, state viewsv1.AttentionItemState, words ...string) int64 {
	t.Helper()
	for _, it := range notices {
		found := true
		for _, w := range words {
			found = found && strings.Contains(it.GetDetail(), w)
		}
		if !found {
			continue
		}
		if it.GetState() != state {
			t.Errorf("the notice %q is %s, want %s", it.GetDetail(), it.GetState(), state)
		}
		return it.GetId()
	}
	t.Fatalf("no notice says %q in %v", words, notices)
	return 0
}

// TestNewPasskeysAreAnnounced runs D-183's notices through the real core: the
// command line's passkey and one added in a session each raise an item that
// says name, host and how; only the owner's own session reads them; the new
// passkey's session can neither resolve nor acknowledge its notice; the older
// one's can, and then it stays away; and one the owner left stays although its
// passkey is removed.
func TestNewPasskeysAreAnnounced(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	link, _, _ := strings.Cut(enrollCmd(t, dsn), "\n")
	_, code, _ := strings.Cut(link, "#code=")
	core, srv, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.DemoSessions = true })
	if _, err := pool.Exec(t.Context(), `CREATE SCHEMA demo;
		CREATE TABLE demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL);
		INSERT INTO demo.marker VALUES (true, '1', '2026-10-28')`); err != nil {
		t.Fatalf("writing the demo marker: %v", err)
	}
	c := authClient(srv.URL, srv.Client(), uiCaller)
	first := passkeyEnroll(t, c, code)
	// Whether a passkey is older is known to the second.
	if _, err := pool.Exec(t.Context(), `UPDATE identity.passkeys SET created_at = created_at - interval '1 hour'`); err != nil {
		t.Fatalf("aging the first passkey: %v", err)
	}
	owner := passkeyLogin(t, c, first)
	phone := addPasskey(t, c, first, owner, "phone")
	addPasskey(t, c, first, owner, "tablet")
	core.attention.tick(t.Context(), quiet())

	open, done := viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN, viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_RESOLVED
	notices := passkeyNotices(t, srv, owner).items
	if len(notices) != 3 {
		t.Fatalf("notices = %v, want one per passkey", notices)
	}
	wantNotice(t, notices, open, `"laptop"`, "localhost", "with a link from the command line")
	id := wantNotice(t, notices, open, `"phone"`, "localhost", "in a signed-in session")
	checkNoticesAreTheOwners(t, srv, c, owner)

	settle := attentionClient(srv, uiCaller)
	byPhone := passkeyLogin(t, c, phone)
	_, err := settle.ResolveAttentionItem(t.Context(), connect.NewRequest(&attentionv1.ResolveAttentionItemRequest{Origin: localUI, SessionToken: byPhone, ItemId: id}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("the new passkey resolving its notice = %v, want failed_precondition", err)
	}
	_, err = settle.AcknowledgeAttentionItem(t.Context(), connect.NewRequest(&attentionv1.AcknowledgeAttentionItemRequest{Origin: localUI, SessionToken: byPhone, ItemId: id}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("the new passkey acknowledging its notice = %v, want failed_precondition", err)
	}
	if _, err := settle.ResolveAttentionItem(t.Context(), connect.NewRequest(&attentionv1.ResolveAttentionItemRequest{Origin: localUI, SessionToken: owner, ItemId: id})); err != nil {
		t.Errorf("the older passkey resolving the notice: %v", err)
	}
	removePasskeyNamed(t, c, owner, "tablet")
	core.attention.tick(t.Context(), quiet())
	notices = passkeyNotices(t, srv, owner).items
	wantNotice(t, notices, done, `"phone"`)
	wantNotice(t, notices, open, `"tablet"`)
}

// checkNoticesAreTheOwners checks that a demo session and a script token read no
// notice of a passkey and are not told that there is one.
func checkNoticesAreTheOwners(t *testing.T, srv *httptest.Server, c authAPI, owner string) {
	t.Helper()
	demoSession, err := c.CreateDemoSession(t.Context(), connect.NewRequest(&identityv1.CreateDemoSessionRequest{Origin: localUI}))
	if err != nil {
		t.Fatalf("CreateDemoSession: %v", err)
	}
	token, err := c.CreateScriptToken(t.Context(), connect.NewRequest(&identityv1.CreateScriptTokenRequest{Origin: localUI, SessionToken: owner, Name: "nightly"}))
	if err != nil {
		t.Fatalf("CreateScriptToken: %v", err)
	}
	for who, secret := range map[string]string{"a demo session": demoSession.Msg.GetSessionToken(), "a script token": token.Msg.GetSecret()} {
		if read := passkeyNotices(t, srv, secret); len(read.items) != 0 || read.open != 0 {
			t.Errorf("%s reads %v and %d open items, want none", who, read.items, read.open)
		}
	}
}

// besidesOwnPasskey returns what got lists and counts open besides the notice of
// the one passkey a test enrolled to sign in with (D-183). It fails unless that
// notice is there once, open and raised once: a tick after the sign-in always
// raises it, whatever the core's own checks in the background did before or do
// meanwhile, so a test that ticks needs no luck with their timing.
func besidesOwnPasskey(t *testing.T, got *viewsv1.ListAttentionItemsResponse) readNotices {
	t.Helper()
	out := readNotices{open: got.GetOpen() - 1}
	var own []*viewsv1.AttentionItem
	for _, it := range got.GetItems() {
		if it.GetKind() == "passkey-added" {
			own = append(own, it)
		} else {
			out.items = append(out.items, it)
		}
	}
	if len(own) != 1 || own[0].GetState() != viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN || len(own[0].GetHistory()) != 1 {
		t.Fatalf("notices of new passkeys = %v, want the sign-in passkey's alone, open and raised once", own)
	}
	return out
}

// removePasskeyNamed removes the owner's passkey called name.
func removePasskeyNamed(t *testing.T, c authAPI, session, name string) {
	t.Helper()
	keys, err := c.ListPasskeys(t.Context(), connect.NewRequest(&identityv1.ListPasskeysRequest{Origin: localUI, SessionToken: session}))
	if err != nil {
		t.Fatalf("ListPasskeys: %v", err)
	}
	for _, k := range keys.Msg.GetPasskeys() {
		if k.GetName() != name {
			continue
		}
		if _, err := c.RemovePasskey(t.Context(), connect.NewRequest(&identityv1.RemovePasskeyRequest{Origin: localUI, SessionToken: session, PasskeyId: k.GetId()})); err != nil {
			t.Fatalf("RemovePasskey: %v", err)
		}
		return
	}
	t.Fatalf("no passkey called %s", name)
}
