package ui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/attention/v1/attentionv1connect"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1/ledgerv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/portfolio/v1/portfoliov1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1/thesisv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/valuation/v1/valuationv1connect"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// Synthetic credentials and record for the fakes; nothing here is real.
const (
	pluginToken  = "plugin-token-1"
	ownerSession = "session-owner"
	readSession  = "session-read"
	demoSession  = "session-demo"
	// viewerSession is a viewer's read session (D-65); grantedAccount is the one account they were granted.
	viewerSession  = "session-viewer"
	grantedAccount = "acc-granted-1"
	// emptyViewerSession is a viewer's session who was granted nothing yet.
	emptyViewerSession = "session-viewer-empty"
	newSession         = "session-new"
	accountID          = "acc-synthetic-1"
	testHost           = "ui.example.com"
	testOrigin         = "https://" + testHost
	localOrigin        = "http://localhost:8080"
)

// codeErr is a Connect error with code, as the fake core returns it.
func codeErr(code connect.Code, err error) error {
	return fmt.Errorf("fake core: %w", connect.NewError(code, err))
}

// errLastPasskey is the fake core's reason for refusing to remove the last
// passkey.
var errLastPasskey = errors.New("the last passkey can't be removed")

// fakeAuth is an in-memory AuthService. It accepts only the plugin's token
// in Authorization and the sessions it knows, and records what it was asked.
type fakeAuth struct {
	identityv1connect.UnimplementedAuthServiceHandler

	mu            sync.Mutex
	demo          bool
	demoLoading   bool
	noPasskey     bool
	down          bool
	origins       []string
	bearers       []string
	enrollCode    string
	registrations int
	credentials   []string
	removed       []string
	revoked       []string
	loggedOut     []string
	tokenTTL      time.Duration
	lastPasskey   bool
	// stale makes the actions D-183 protects fail for want of a passkey
	// check until a check finishes (checked).
	stale   bool
	checked bool
	// checks are the credentials passkey checks finished with.
	checks []string
	// everywhere are the sessions that signed out everywhere.
	everywhere []string
	// tookBack says for each of them whether it took the approvals back.
	tookBack []string
	// ownPasskey makes RemovePasskey say the caller's own session was
	// signed out with it.
	ownPasskey bool
	// granted are the grants CreateGrant made, as "holder-kind/id -> target".
	granted []string
	// tokenReq is the last CreateScriptToken request, and createErr makes it
	// fail as the core does.
	tokenReq  *identityv1.CreateScriptTokenRequest
	createErr error
	// updates are the UpdateGrants calls, as "holder-kind/id +added -removed",
	// and updateErr makes them fail as the core does.
	updates   []string
	updateErr error
	// pluginsDown makes ListViewPlugins say the core can't read its cluster.
	pluginsDown bool
	// enforced is the grants_enforced the lists answer.
	enforced bool
	// linkReq is the last BeginEnrollmentLink request, and linkErr makes it
	// fail as the core does.
	linkReq *identityv1.BeginEnrollmentLinkRequest
	linkErr error
	// signed are the signatures that finished a passkey's enrollment or a
	// link, newKey the enrolled passkey's name, and signErr makes them fail as
	// the core does.
	signed  []string
	newKey  string
	signErr error
	// revokedPeople are the viewers RevokePerson revoked, and revokePersonErr
	// makes it fail as the core does.
	revokedPeople   []string
	revokePersonErr error
	// links are the unused enrollment links, and noLinks makes the core one from
	// before their list.
	links   []*identityv1.PendingLink
	noLinks bool
	// cancelledInvites are the invitations CancelInvite cancelled, and
	// cancelInviteErr makes it fail as the core does.
	cancelledInvites []string
	cancelInviteErr  error
	// auditReqs are the ListAuditEntries requests, and auditErr makes it fail as
	// the core does.
	auditReqs []*identityv1.ListAuditEntriesRequest
	auditErr  error
	// auditCap, when set, is the most entries a page of ListAuditEntries holds,
	// as a smaller page than the page size asks for.
	auditCap int
	// codeRefused makes BeginRegistration refuse an enrollment code, as the
	// core does one that expired, was cancelled or was used; its message here
	// is one the page must never show.
	codeRefused bool
}

// errCodeRefused is the fake core's refusal of an enrollment code, with words
// no page may repeat.
var errCodeRefused = errors.New("forbidden: the household's invite expired")

// pendingInvite is the fake core's one pending invitation, for Dana, with a
// sleeve and one account, until 2026-03-02 12:30 UTC.
const pendingInvite = "00aa11bb22cc33dd"

func (f *fakeAuth) ListInvites(_ context.Context, r *connect.Request[identityv1.ListInvitesRequest]) (*connect.Response[identityv1.ListInvitesResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.ListInvitesResponse{Invites: invitesLeft(f)}), nil
}

func (f *fakeAuth) CancelInvite(_ context.Context, r *connect.Request[identityv1.CancelInviteRequest]) (*connect.Response[identityv1.CancelInviteResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancelInviteErr != nil {
		return nil, f.cancelInviteErr
	}
	f.cancelledInvites = append(f.cancelledInvites, r.Msg.GetInviteId())
	return connect.NewResponse(&identityv1.CancelInviteResponse{}), nil
}

func (f *fakeAuth) GetLoginMethods(_ context.Context, r *connect.Request[identityv1.GetLoginMethodsRequest]) (*connect.Response[identityv1.GetLoginMethodsResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.GetLoginMethodsResponse{PasskeyRegistered: !f.flag(&f.noPasskey), DemoSessions: f.flag(&f.demo), DemoLoading: f.flag(&f.demoLoading)}), nil
}

func (f *fakeAuth) BeginLogin(_ context.Context, r *connect.Request[identityv1.BeginLoginRequest]) (*connect.Response[identityv1.BeginLoginResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.BeginLoginResponse{CeremonyId: "c-login", OptionsJson: `{"challenge":"AAAA"}`}), nil
}

func (f *fakeAuth) FinishLogin(_ context.Context, r *connect.Request[identityv1.FinishLoginRequest]) (*connect.Response[identityv1.FinishLoginResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if r.Msg.GetCeremonyId() != "c-login" {
		return nil, codeErr(connect.CodeInvalidArgument, nil)
	}
	f.mu.Lock()
	f.credentials = append(f.credentials, r.Msg.GetCredentialJson())
	f.mu.Unlock()
	return connect.NewResponse(&identityv1.FinishLoginResponse{SessionToken: newSession, Session: issued(identityv1.SessionScope_SESSION_SCOPE_OWNER)}), nil
}

func (f *fakeAuth) CreateDemoSession(_ context.Context, r *connect.Request[identityv1.CreateDemoSessionRequest]) (*connect.Response[identityv1.CreateDemoSessionResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if !f.flag(&f.demo) {
		return nil, codeErr(connect.CodePermissionDenied, nil)
	}
	return connect.NewResponse(&identityv1.CreateDemoSessionResponse{SessionToken: demoSession, Session: issued(identityv1.SessionScope_SESSION_SCOPE_READ)}), nil
}

func (f *fakeAuth) BeginRegistration(_ context.Context, r *connect.Request[identityv1.BeginRegistrationRequest]) (*connect.Response[identityv1.BeginRegistrationResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.enrollCode = r.Msg.GetEnrollmentCode()
	f.registrations++
	refused := f.codeRefused
	f.mu.Unlock()
	if refused {
		return nil, codeErr(connect.CodePermissionDenied, errCodeRefused)
	}
	if r.Msg.GetEnrollmentCode() == "" {
		return nil, codeErr(connect.CodeFailedPrecondition, nil)
	}
	return connect.NewResponse(&identityv1.BeginRegistrationResponse{CeremonyId: "c-reg", OptionsJson: `{"challenge":"BBBB"}`}), nil
}

func (f *fakeAuth) FinishRegistration(_ context.Context, r *connect.Request[identityv1.FinishRegistrationRequest]) (*connect.Response[identityv1.FinishRegistrationResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	resp := &identityv1.FinishRegistrationResponse{Passkey: &identityv1.Passkey{Id: "pk2", Name: r.Msg.GetName()}}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.credentials = append(f.credentials, r.Msg.GetCredentialJson())
	resp.SessionToken, resp.Session = newSession, issued(identityv1.SessionScope_SESSION_SCOPE_OWNER)
	return connect.NewResponse(resp), nil
}

func (f *fakeAuth) Logout(_ context.Context, r *connect.Request[identityv1.LogoutRequest]) (*connect.Response[identityv1.LogoutResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.loggedOut = append(f.loggedOut, r.Msg.GetSessionToken())
	f.mu.Unlock()
	return connect.NewResponse(&identityv1.LogoutResponse{}), nil
}

func (f *fakeAuth) WhoAmI(_ context.Context, r *connect.Request[identityv1.WhoAmIRequest]) (*connect.Response[identityv1.WhoAmIResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	scope, err := scopeOf(r.Msg.GetSessionToken())
	if err != nil {
		return nil, err
	}
	out := &identityv1.WhoAmIResponse{Owner: &identityv1.Owner{}, Session: issued(scope)}
	out.Session.Id = "s-" + r.Msg.GetSessionToken() // each session has its own, as the pass is tied to one
	if r.Msg.GetSessionToken() == viewerSession {
		out.Person = &identityv1.Person{Id: "0123456789abcdef", Kind: identityv1.PersonKind_PERSON_KIND_VIEWER, Name: "Alice"}
	}
	if r.Msg.GetSessionToken() == emptyViewerSession {
		out.Person = &identityv1.Person{Id: "fedcba9876543210", Kind: identityv1.PersonKind_PERSON_KIND_VIEWER, Name: "Bob"}
	}
	return connect.NewResponse(out), nil
}

// The fake core's people: the owner, Alice with a sleeve and one account, Bob
// with nothing granted yet, and Carol, revoked.
const (
	alicePerson = "0123456789abcdef"
	bobPerson   = "fedcba9876543210"
	carolPerson = "00112233445566ff"
)

func (f *fakeAuth) ListPeople(_ context.Context, r *connect.Request[identityv1.ListPeopleRequest]) (*connect.Response[identityv1.ListPeopleResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	created := timestamppb.New(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	person := func(id, name string, kind identityv1.PersonKind) *identityv1.Person {
		return &identityv1.Person{Id: id, Kind: kind, Name: name, CreatedAt: created}
	}
	grant := func(kind identityv1.GrantTargetKind, id string) *identityv1.Grant {
		return &identityv1.Grant{HolderKind: identityv1.GrantHolderKind_GRANT_HOLDER_KIND_PERSON, HolderId: alicePerson, TargetKind: kind, TargetId: id}
	}
	carol := person(carolPerson, "Carol", identityv1.PersonKind_PERSON_KIND_VIEWER)
	carol.RevokedAt = created
	return connect.NewResponse(&identityv1.ListPeopleResponse{GrantsEnforced: f.flag(&f.enforced), People: []*identityv1.PersonAccess{
		{Person: person("owner", "Owner", identityv1.PersonKind_PERSON_KIND_OWNER), Passkeys: 2, ActiveSessions: 3},
		{
			Person: person(alicePerson, "Alice", identityv1.PersonKind_PERSON_KIND_VIEWER), Passkeys: 1, ActiveSessions: 2,
			Grants: []*identityv1.Grant{grant(identityv1.GrantTargetKind_GRANT_TARGET_KIND_SLEEVE, "core"), grant(identityv1.GrantTargetKind_GRANT_TARGET_KIND_ACCOUNT, accountID)},
		},
		{Person: person(bobPerson, "Bob", identityv1.PersonKind_PERSON_KIND_VIEWER), Passkeys: 1, ActiveSessions: 1},
		{Person: carol},
	}}), nil
}

func (f *fakeAuth) RevokePerson(_ context.Context, r *connect.Request[identityv1.RevokePersonRequest]) (*connect.Response[identityv1.RevokePersonResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revokePersonErr != nil {
		return nil, f.revokePersonErr
	}
	f.revokedPeople = append(f.revokedPeople, r.Msg.GetPersonId())
	return connect.NewResponse(&identityv1.RevokePersonResponse{SessionsEnded: 2, PasskeysDisabled: 1, GrantsEnded: 2}), nil
}

func (f *fakeAuth) ListPasskeys(_ context.Context, r *connect.Request[identityv1.ListPasskeysRequest]) (*connect.Response[identityv1.ListPasskeysResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	created := timestamppb.New(time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC))
	return connect.NewResponse(&identityv1.ListPasskeysResponse{Passkeys: []*identityv1.Passkey{
		{Id: "pk1", Name: "laptop", RpId: testHost, CreatedAt: created},
	}}), nil
}

func (f *fakeAuth) RemovePasskey(_ context.Context, r *connect.Request[identityv1.RemovePasskeyRequest]) (*connect.Response[identityv1.RemovePasskeyResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.needsCheck(); err != nil {
		return nil, err
	}
	if f.flag(&f.lastPasskey) {
		return nil, codeErr(connect.CodeFailedPrecondition, errLastPasskey)
	}
	f.mu.Lock()
	f.removed = append(f.removed, r.Msg.GetPasskeyId())
	f.mu.Unlock()
	return connect.NewResponse(&identityv1.RemovePasskeyResponse{SignedOut: f.flag(&f.ownPasskey)}), nil
}

func (f *fakeAuth) CreateScriptToken(_ context.Context, r *connect.Request[identityv1.CreateScriptTokenRequest]) (*connect.Response[identityv1.CreateScriptTokenResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.needsCheck(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return nil, f.createErr
	}
	f.tokenTTL = r.Msg.GetTtl().AsDuration()
	f.tokenReq = r.Msg
	return connect.NewResponse(&identityv1.CreateScriptTokenResponse{
		Token:  &identityv1.ScriptToken{Id: "0123456789abcdef", Name: r.Msg.GetName()},
		Secret: "ofs_0123456789abcdef_synthetic-secret",
	}), nil
}

// errNoSuchPlugin is the fake core's refusal of a grant to a plugin that
// isn't installed.
var errNoSuchPlugin = errors.New("no such view plugin")

func (f *fakeAuth) CreateGrant(_ context.Context, r *connect.Request[identityv1.CreateGrantRequest]) (*connect.Response[identityv1.CreateGrantResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if r.Msg.GetHolderId() == "gone" {
		return nil, codeErr(connect.CodeNotFound, errNoSuchPlugin)
	}
	f.mu.Lock()
	f.granted = append(f.granted, r.Msg.GetHolderKind().String()+"/"+r.Msg.GetHolderId()+" -> "+r.Msg.GetTargetKind().String()+"/"+r.Msg.GetTargetId())
	f.mu.Unlock()
	return connect.NewResponse(&identityv1.CreateGrantResponse{}), nil
}

func (f *fakeAuth) ListScriptTokens(_ context.Context, r *connect.Request[identityv1.ListScriptTokensRequest]) (*connect.Response[identityv1.ListScriptTokensResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	ts := timestamppb.New(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	return connect.NewResponse(&identityv1.ListScriptTokensResponse{GrantsEnforced: f.flag(&f.enforced), Tokens: []*identityv1.ScriptToken{
		{
			Id: "fedcba9876543210", Name: "backup-script", Status: identityv1.ScriptTokenStatus_SCRIPT_TOKEN_STATUS_ACTIVE, CreatedAt: ts, ExpiresAt: ts,
			McpAllowed: true, Grants: []*identityv1.Grant{
				{HolderKind: identityv1.GrantHolderKind_GRANT_HOLDER_KIND_SCRIPT_TOKEN, HolderId: "fedcba9876543210", TargetKind: identityv1.GrantTargetKind_GRANT_TARGET_KIND_SLEEVE, TargetId: "core"},
			},
		},
		{Id: "0011223344556677", Name: "old-script", Status: identityv1.ScriptTokenStatus_SCRIPT_TOKEN_STATUS_REVOKED, CreatedAt: ts, ExpiresAt: ts},
	}}), nil
}

func (f *fakeAuth) ListViewPlugins(_ context.Context, r *connect.Request[identityv1.ListViewPluginsRequest]) (*connect.Response[identityv1.ListViewPluginsResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if f.flag(&f.pluginsDown) {
		return nil, codeErr(connect.CodeUnavailable, nil)
	}
	return connect.NewResponse(&identityv1.ListViewPluginsResponse{GrantsEnforced: f.flag(&f.enforced), Plugins: []*identityv1.ViewPlugin{
		{Instance: "ghostfolio", Grants: []*identityv1.Grant{
			{HolderKind: identityv1.GrantHolderKind_GRANT_HOLDER_KIND_VIEW_PLUGIN, HolderId: "ghostfolio", TargetKind: identityv1.GrantTargetKind_GRANT_TARGET_KIND_ACCOUNT, TargetId: accountID},
		}},
		{Instance: "sheets"},
	}}), nil
}

func (f *fakeAuth) UpdateGrants(_ context.Context, r *connect.Request[identityv1.UpdateGrantsRequest]) (*connect.Response[identityv1.UpdateGrantsResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	words := []string{r.Msg.GetHolderKind().String() + "/" + r.Msg.GetHolderId()}
	for _, t := range r.Msg.GetAdd() {
		words = append(words, "+"+t.GetKind().String()+"/"+t.GetId())
	}
	for _, t := range r.Msg.GetRemove() {
		words = append(words, "-"+t.GetKind().String()+"/"+t.GetId())
	}
	f.updates = append(f.updates, strings.Join(words, " "))
	return connect.NewResponse(&identityv1.UpdateGrantsResponse{}), nil
}

func (f *fakeAuth) RevokeScriptToken(_ context.Context, r *connect.Request[identityv1.RevokeScriptTokenRequest]) (*connect.Response[identityv1.RevokeScriptTokenResponse], error) {
	if err := f.record(r.Header(), r.Msg.GetOrigin()); err != nil {
		return nil, err
	}
	if err := owner(r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.revoked = append(f.revoked, r.Msg.GetTokenId())
	f.mu.Unlock()
	return connect.NewResponse(&identityv1.RevokeScriptTokenResponse{}), nil
}

// locked runs fn with the fake's lock held: tests set its switches and read
// what it recorded through it, since the fake runs on the server's
// goroutines.
func (f *fakeAuth) locked(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// flag reads one of the fake's switches under its lock.
func (f *fakeAuth) flag(p *bool) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return *p
}

// record notes a call's origin and bearer token and checks the bearer.
func (f *fakeAuth) record(h http.Header, origin string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.origins = append(f.origins, origin)
	f.bearers = append(f.bearers, h.Get("Authorization"))
	if f.down {
		return codeErr(connect.CodeUnavailable, nil)
	}
	if h.Get("Authorization") != "Bearer "+pluginToken {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	return nil
}

// scopeOf returns the scope of a known session token.
func scopeOf(token string) (identityv1.SessionScope, error) {
	switch token {
	case ownerSession, newSession:
		return identityv1.SessionScope_SESSION_SCOPE_OWNER, nil
	case readSession, demoSession, viewerSession, emptyViewerSession:
		return identityv1.SessionScope_SESSION_SCOPE_READ, nil
	}
	return identityv1.SessionScope_SESSION_SCOPE_UNSPECIFIED, codeErr(connect.CodeUnauthenticated, nil)
}

// owner checks that token is a known owner-scoped session.
func owner(token string) error {
	scope, err := scopeOf(token)
	if err != nil {
		return err
	}
	if scope != identityv1.SessionScope_SESSION_SCOPE_OWNER {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	return nil
}

// issued is a session the fake hands out, expiring on a fixed date.
func issued(scope identityv1.SessionScope) *identityv1.Session {
	return &identityv1.Session{Id: "s1", Scope: scope, ExpiresAt: timestamppb.New(time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC))}
}

// fakeRead is an in-memory read API over a small synthetic record. It
// accepts only known session tokens as bearer tokens and records what it
// was asked.
type fakeRead struct {
	viewsv1connect.UnimplementedReadServiceHandler

	mu         sync.Mutex
	bearers    []string
	dimensions []viewsv1.AllocationDimension
	pageTokens []string
	dates      []string
	// transfers holds the owner's decisions ListTransfers answers from.
	transfers *fakeTransfers
	// attention holds the items ListAttentionItems answers from.
	attention *fakeAttention
	// modelOn turns the model portfolio on; off, GetModelPortfolio is
	// not found, as the core answers (D-52).
	modelOn bool
	// institution is the account's institution; empty is a synthetic
	// broker.
	institution string
	// ike makes ListAccounts' account an IKE whose owner entered 30 000 PLN
	// of earlier payments (D-149).
	ike bool
	// pluginsUnavailable makes ListPlugins answer UNAVAILABLE, as a core
	// that can't read its cluster does.
	pluginsUnavailable bool
	// pluginsFail makes ListPlugins answer INTERNAL.
	pluginsFail bool
	// pricesOf answers ListInstrumentPrices for an ISIN; nil answers with the synthetic
	// instrument's.
	pricesOf func(isin string) ([]*viewsv1.InstrumentPrice, error)
	// noMarketData leaves the market-data connectors out of ListPlugins.
	noMarketData bool
	// missing are the inputs the account's holdings lack after the day it
	// is valued through.
	missing []*viewsv1.MissingInput
	// moreAccounts are listed after the synthetic one, and withData is the one
	// that has a transaction although empty is set.
	moreAccounts []*viewsv1.Account
	withData     string
	// unbound leaves the account without a connector.
	unbound bool
	// alsoBound are more connector instances bound to the account.
	alsoBound []string
	// plugins, when set, are the installed plugins in place of its own.
	plugins []*viewsv1.Plugin
	// asked are the accounts whose transactions were read.
	asked []string
	// empty has the account hold nothing and be never valued.
	empty bool
	// settled is the day the account is valued through with no revaluation to
	// come; empty is 2026-03-31 with one pending.
	settled string
	// lots are open lots ListLots lists besides its own.
	lots []*viewsv1.Lot
	// lotDates records the date of every ListLots call.
	lotDates []string
	// noAccounts makes ListAccounts list none, as on a fresh install.
	noAccounts bool
	// syncs are statuses ListSyncStatuses lists besides its own.
	syncs []*viewsv1.SyncStatus
	// syncsUnavailable makes ListSyncStatuses fail, as a core that can't
	// read its database does.
	syncsUnavailable bool
	// format is the number format GetSettings answers, the owner's choice
	// through the fake SettingsService; nil is the Polish default.
	format *viewsv1.NumberFormat
	// values are the value kinds GetAllocation was asked for.
	values []viewsv1.ValueKind
	// performance are the GetPerformance requests, model the
	// GetModelPortfolio ones.
	performance []*viewsv1.GetPerformanceRequest
	model       []*viewsv1.GetModelPortfolioRequest
	// periods are the GetPeriodChange requests; periodErr is what it fails
	// with, and periodMissing leaves the liquidation value out of its answer.
	periods       []*viewsv1.GetPeriodChangeRequest
	periodErr     error
	periodMissing bool
	// noPerformanceStart leaves the charts' default start out of
	// GetPerformance's answer, as for a portfolio with nothing recorded.
	noPerformanceStart bool
	// chartStarts are the charts' starts the owner saved through the fake
	// SettingsService (D-167), by account, the portfolio's under "".
	chartStarts map[string]string
	// quotes is what GetMarketQuote answers (D-226); nil leaves market quotes
	// unavailable, as GetSettings says, and quoted holds the requests.
	quotes *viewsv1.GetMarketQuoteResponse
	quoted []*viewsv1.GetMarketQuoteRequest
}

func (f *fakeRead) GetSettings(_ context.Context, r *connect.Request[viewsv1.GetSettingsRequest]) (*connect.Response[viewsv1.GetSettingsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	resp := &viewsv1.GetSettingsResponse{
		ReportingCurrency: "PLN", NumberFormatDefault: true, TaxWrappers: []string{"taxable", "ike", "ikze", "oki"},
		NumberFormat: &viewsv1.NumberFormat{Key: "space-comma", GroupSeparator: " ", DecimalSeparator: ","},
		WrapperTerms: []*viewsv1.WrapperTerms{
			{TaxWrapper: "taxable"},
			{TaxWrapper: "ike", EarlierPayments: true},
			{TaxWrapper: "ikze"},
			{TaxWrapper: "oki", AccountForms: []string{"bank-account", "treasury-bond-account", "brokerage-account", "fund-register"}},
		},
	}
	f.locked(func() {
		if f.format != nil {
			resp.NumberFormat, resp.NumberFormatDefault = f.format, false
		}
		resp.MarketQuotes = f.quotes != nil
	})
	return connect.NewResponse(resp), nil
}

// GetMarketQuote answers the fake market-data connector's quote, as the core
// does for a caller with a token (D-226).
func (f *fakeRead) GetMarketQuote(_ context.Context, r *connect.Request[viewsv1.GetMarketQuoteRequest]) (*connect.Response[viewsv1.GetMarketQuoteResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	var resp *viewsv1.GetMarketQuoteResponse
	f.locked(func() {
		f.quoted = append(f.quoted, r.Msg)
		resp = f.quotes
	})
	if resp == nil {
		return nil, fmt.Errorf("the fake core: %w", connect.NewError(connect.CodeFailedPrecondition, nil))
	}
	return connect.NewResponse(resp), nil
}

func pln(amount string) *viewsv1.Money { return &viewsv1.Money{Amount: amount, Currency: "PLN"} }

func syntheticInstrument() *viewsv1.Instrument {
	return &viewsv1.Instrument{Isin: "XX0000000001", Symbol: "SYN", Name: "Synthetic Fund"}
}

func (f *fakeRead) ListAccounts(_ context.Context, r *connect.Request[viewsv1.ListAccountsRequest]) (*connect.Response[viewsv1.ListAccountsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	if r.Header().Get("Authorization") == "Bearer "+emptyViewerSession {
		// A viewer granted nothing is listed no account.
		return connect.NewResponse(&viewsv1.ListAccountsResponse{}), nil
	}
	if r.Header().Get("Authorization") == "Bearer "+viewerSession {
		// The core lists a viewer the accounts they were granted, and no other.
		return connect.NewResponse(&viewsv1.ListAccountsResponse{Accounts: []*viewsv1.Account{{Id: grantedAccount, Institution: "synthetic-broker", Name: "Granted brokerage"}}}), nil
	}
	f.mu.Lock()
	none, institution, ike, more := f.noAccounts, f.institution, f.ike, f.moreAccounts
	f.mu.Unlock()
	if none {
		return connect.NewResponse(&viewsv1.ListAccountsResponse{}), nil
	}
	acc := &viewsv1.Account{Id: accountID, Institution: cmp.Or(institution, "synthetic-broker"), Name: "Synthetic brokerage", Sleeve: "core"}
	if ike {
		acc.TaxWrapper, acc.EarlierPayments = "ike", pln("30000")
	}
	return connect.NewResponse(&viewsv1.ListAccountsResponse{Accounts: append([]*viewsv1.Account{acc}, more...)}), nil
}

func (f *fakeRead) GetAccount(_ context.Context, r *connect.Request[viewsv1.GetAccountRequest]) (*connect.Response[viewsv1.GetAccountResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	if r.Msg.GetAccountId() != accountID {
		return nil, codeErr(connect.CodeNotFound, nil)
	}
	var institution string
	f.locked(func() { institution = f.institution })
	return connect.NewResponse(&viewsv1.GetAccountResponse{Account: &viewsv1.Account{
		Id: accountID, Institution: cmp.Or(institution, "synthetic-broker"), Name: "Synthetic brokerage", Sleeve: "core",
	}}), nil
}

func (f *fakeRead) ListValuationStatuses(_ context.Context, r *connect.Request[viewsv1.ListValuationStatusesRequest]) (*connect.Response[viewsv1.ListValuationStatusesResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListValuationStatusesResponse{Statuses: []*viewsv1.ValuationStatus{f.status()}}), nil
}

func (f *fakeRead) GetValuationStatus(_ context.Context, r *connect.Request[viewsv1.GetValuationStatusRequest]) (*connect.Response[viewsv1.GetValuationStatusResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.GetValuationStatusResponse{Status: f.status()}), nil
}

func (f *fakeRead) GetAllocation(_ context.Context, r *connect.Request[viewsv1.GetAllocationRequest]) (*connect.Response[viewsv1.GetAllocationResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.dimensions = append(f.dimensions, r.Msg.GetBy())
	f.values = append(f.values, r.Msg.GetValue())
	f.dates = append(f.dates, r.Msg.GetDate())
	f.mu.Unlock()
	return connect.NewResponse(&viewsv1.GetAllocationResponse{
		Date: r.Msg.GetDate(), By: r.Msg.GetBy(), Value: cmp.Or(r.Msg.GetValue(), viewsv1.ValueKind_VALUE_KIND_GROSS), TotalReporting: pln("1500.00"),
		Groups: []*viewsv1.AllocationGroup{
			{Key: "listed", ValueReporting: pln("1000.00")},
			{Key: "cash", ValueReporting: pln("500.00")},
		},
	}), nil
}

// GetPeriodChange answers a period with figures of a rise in value with
// deposits and a fall in return, the way the core computes them, the day
// before from as its opening day.
func (f *fakeRead) GetPeriodChange(_ context.Context, r *connect.Request[viewsv1.GetPeriodChangeRequest]) (*connect.Response[viewsv1.GetPeriodChangeResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	var fail error
	var missing bool
	f.locked(func() {
		f.periods = append(f.periods, r.Msg)
		fail, missing = f.periodErr, f.periodMissing
	})
	if fail != nil {
		return nil, fail
	}
	from, err := kernel.ParseDate(r.Msg.GetFrom())
	if err != nil {
		return nil, codeErr(connect.CodeInvalidArgument, err)
	}
	resp := &viewsv1.GetPeriodChangeResponse{
		From: r.Msg.GetFrom(), To: r.Msg.GetTo(), Opening: from.AddDays(-1).String(), ReportingCurrency: "PLN", RevaluationPending: true,
		Gross: &viewsv1.ValueChange{
			StartReporting: pln("56719.52"), EndReporting: pln("58686.37"), ChangeReporting: pln("1966.85"), ChangePercent: "3.47",
		},
		Net: &viewsv1.ValueChange{
			StartReporting: pln("55000"), EndReporting: pln("56925.78"), ChangeReporting: pln("1925.78"), ChangePercent: "3.5",
		},
		Liquidation: &viewsv1.ValueChange{
			StartReporting: pln("56500"), EndReporting: pln("58392.94"), ChangeReporting: pln("1892.94"), ChangePercent: "3.35",
		},
		ReturnPercent: "-1.2", DepositsReporting: pln("2000"), WithdrawalsReporting: pln("0"), NetDepositsReporting: pln("2000"),
	}
	if missing {
		resp.Liquidation = nil
	}
	return connect.NewResponse(resp), nil
}

func (f *fakeRead) ListValuationTotals(_ context.Context, r *connect.Request[viewsv1.ListValuationTotalsRequest]) (*connect.Response[viewsv1.ListValuationTotalsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListValuationTotalsResponse{
		From: r.Msg.GetFrom(), To: r.Msg.GetTo(), ReportingCurrency: "PLN",
		Totals: []*viewsv1.DateTotal{
			{Date: "2026-03-30", ValueReporting: pln("990.00"), NetReporting: pln("950.00")},
			{Date: "2026-03-31", ValueReporting: pln("1500.00"), NetReporting: pln("1400.00"), CashReporting: pln("500.00"), NetOffsetReporting: pln("25.00")},
		},
	}), nil
}

func (f *fakeRead) ListAccountValuations(_ context.Context, r *connect.Request[viewsv1.ListAccountValuationsRequest]) (*connect.Response[viewsv1.ListAccountValuationsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	vals := []*viewsv1.Valuation{{
		Date: r.Msg.GetTo(), Instrument: syntheticInstrument(), Basis: viewsv1.ValuationBasis_VALUATION_BASIS_MARKET,
		Value: &viewsv1.Money{Amount: "250.00", Currency: "EUR"}, ValueReporting: pln("1000.00"),
		NetReporting: pln("950.00"), LiquidationMissing: "marginal_rate",
	}}
	if f.bonds() {
		vals = append(vals, &viewsv1.Valuation{
			Date: r.Msg.GetTo(), Instrument: pendingBondInstrument(), Basis: viewsv1.ValuationBasis_VALUATION_BASIS_GROSS_ACCRUED,
			Value: pln("2010.00"), ValueReporting: pln("2010.00"), NetReporting: pln("2008.10"), LiquidationReporting: pln("2000.00"),
		})
	}
	return connect.NewResponse(&viewsv1.ListAccountValuationsResponse{
		AccountId: accountID, From: r.Msg.GetFrom(), To: r.Msg.GetTo(), ReportingCurrency: "PLN", Valuations: vals,
		Totals: []*viewsv1.DateTotal{{Date: r.Msg.GetTo(), ValueReporting: pln("1000.00"), NetReporting: pln("950.00"), CashReporting: pln("0"), NetOffsetReporting: pln("10.00")}},
	}), nil
}

func (f *fakeRead) ListAssertionChecks(_ context.Context, r *connect.Request[viewsv1.ListAssertionChecksRequest]) (*connect.Response[viewsv1.ListAssertionChecksResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	checks := []*viewsv1.AssertionCheck{{
		Date: "2026-03-15", Book: &viewsv1.Book{Kind: viewsv1.BookKind_BOOK_KIND_CASH, Currency: "EUR"},
		Reported: "100.00", Derived: "90.00", Status: viewsv1.AssertionStatus_ASSERTION_STATUS_FLAGGED,
	}}
	if r.Msg.GetStatus() == viewsv1.AssertionStatus_ASSERTION_STATUS_UNSPECIFIED {
		// The account page lists every check: the owner's cash checkpoints
		// too (D-158), one that differs and one that matches.
		checks = append(checks, &viewsv1.AssertionCheck{
			Date: "2026-03-31", Book: &viewsv1.Book{Kind: viewsv1.BookKind_BOOK_KIND_CASH, Currency: "EUR"},
			Reported: "120.50", Derived: "100.00", Status: viewsv1.AssertionStatus_ASSERTION_STATUS_FLAGGED, Entered: true,
		}, &viewsv1.AssertionCheck{
			Date: "2026-02-28", Book: &viewsv1.Book{Kind: viewsv1.BookKind_BOOK_KIND_CASH, Currency: "EUR"},
			Reported: "50", Derived: "50", Status: viewsv1.AssertionStatus_ASSERTION_STATUS_MATCHED, Entered: true,
		})
	}
	return connect.NewResponse(&viewsv1.ListAssertionChecksResponse{AccountId: accountID, Checks: checks}), nil
}

func (f *fakeRead) ListHoldings(_ context.Context, r *connect.Request[viewsv1.ListHoldingsRequest]) (*connect.Response[viewsv1.ListHoldingsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	holdings := []*viewsv1.Holding{
		{Instrument: syntheticInstrument(), Quantity: "10", NoLongerUpdated: true, RemovedInstances: []string{"ibkr-old"}},
	}
	if f.bonds() {
		holdings = append(holdings, &viewsv1.Holding{Instrument: pendingBondInstrument(), Quantity: "20"})
	}
	return connect.NewResponse(&viewsv1.ListHoldingsResponse{AccountId: accountID, Date: r.Msg.GetDate(), Holdings: holdings}), nil
}

func (f *fakeRead) ListLots(_ context.Context, r *connect.Request[viewsv1.ListLotsRequest]) (*connect.Response[viewsv1.ListLotsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	f.locked(func() { f.lotDates = append(f.lotDates, r.Msg.GetDate()) })
	lots := []*viewsv1.Lot{
		{Instrument: syntheticInstrument(), Opened: "2026-01-02", Quantity: "10", Cost: &viewsv1.Money{Amount: "2000.00", Currency: "EUR"}, Opening: true},
	}
	if f.bonds() {
		lots = append(lots, &viewsv1.Lot{Instrument: pendingBondInstrument(), Opened: "2026-03-02", Quantity: "20", Cost: pln("2000.00")})
	}
	f.locked(func() { lots = append(lots, f.lots...) })
	return connect.NewResponse(&viewsv1.ListLotsResponse{AccountId: accountID, Date: r.Msg.GetDate(), Lots: lots}), nil
}

// pendingBondInstrument is series COI1130 under its provisional ISIN, as
// the read API marks it (D-214).
func pendingBondInstrument() *viewsv1.Instrument {
	return &viewsv1.Instrument{Isin: pendingBond, Symbol: "COI1130", IsinProvisional: true}
}

func (f *fakeRead) ListCash(_ context.Context, r *connect.Request[viewsv1.ListCashRequest]) (*connect.Response[viewsv1.ListCashResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&viewsv1.ListCashResponse{AccountId: accountID, Date: r.Msg.GetDate(), Balances: []*viewsv1.Money{
		{Amount: "12345.67", Currency: "EUR"},
	}}), nil
}

func (f *fakeRead) ListTransactions(_ context.Context, r *connect.Request[viewsv1.ListTransactionsRequest]) (*connect.Response[viewsv1.ListTransactionsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.pageTokens = append(f.pageTokens, r.Msg.GetPageToken())
	f.asked = append(f.asked, r.Msg.GetAccountId())
	empty := f.empty && f.withData != r.Msg.GetAccountId()
	f.mu.Unlock()
	if empty {
		return connect.NewResponse(&viewsv1.ListTransactionsResponse{}), nil
	}
	resp := &viewsv1.ListTransactionsResponse{Transactions: []*viewsv1.Transaction{{
		Source: "synthetic", ExternalId: "t1", Kind: viewsv1.TransactionKind_TRANSACTION_KIND_DEPOSIT, Date: "2026-01-02",
		Description: "Synthetic deposit",
		Postings: []*viewsv1.Posting{{
			Book: &viewsv1.Book{Kind: viewsv1.BookKind_BOOK_KIND_CASH, Currency: "EUR"}, Amount: &viewsv1.Money{Amount: "100.00", Currency: "EUR"},
		}},
	}, {
		Source: "plugin:ibkr-old:ibkr", ExternalId: "t2", Kind: viewsv1.TransactionKind_TRANSACTION_KIND_DEPOSIT, Date: "2026-01-03",
		Description: "Synthetic deposit from a removed instance", ConnectorInstance: "ibkr-old", ConnectorInstanceRemoved: true,
		Postings: []*viewsv1.Posting{{
			Book: &viewsv1.Book{Kind: viewsv1.BookKind_BOOK_KIND_CASH, Currency: "EUR"}, Amount: &viewsv1.Money{Amount: "50.00", Currency: "EUR"},
		}},
	}}}
	if r.Msg.GetPageToken() == "" {
		resp.NextPageToken = "page-2"
	}
	return connect.NewResponse(resp), nil
}

// errPluginsUnavailable is the core's answer while it can't read its
// cluster.
var errPluginsUnavailable = errors.New("the installed plugins can't be read now")

// ListPlugins lists three synthetic plugins: ibkr-main, signed by
// OpenFief's CI and running, ui-local, signed by the owner's own signer,
// and prices-main, a market-data connector (D-123); or it answers
// UNAVAILABLE when pluginsUnavailable is set.
func (f *fakeRead) ListPlugins(_ context.Context, r *connect.Request[viewsv1.ListPluginsRequest]) (*connect.Response[viewsv1.ListPluginsResponse], error) {
	if err := f.check(r.Header()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	unavailable, fails, noMarketData, installed := f.pluginsUnavailable, f.pluginsFail, f.noMarketData, f.plugins
	f.mu.Unlock()
	if unavailable {
		return nil, codeErr(connect.CodeUnavailable, errPluginsUnavailable)
	}
	if fails {
		return nil, codeErr(connect.CodeInternal, errPluginsUnavailable)
	}
	if installed != nil {
		return connect.NewResponse(&viewsv1.ListPluginsResponse{Plugins: installed}), nil
	}
	plugins := []*viewsv1.Plugin{
		{
			Instance: "ibkr-main", Image: "registry.example.com/openfief/ibkr-flex@sha256:a1a1", ImageDigest: "sha256:a1a1", ApprovedInstitutions: []string{"ibkr"},
			Capabilities: []string{"connector"}, RequestedCapabilities: []string{"connector"},
			Trust: viewsv1.SignatureTrust_SIGNATURE_TRUST_OPENFIEF_CI, Signer: "openfief-ci", TrustReason: "SignedByTrustedSigner",
			Phase: "Running", Ready: true,
		},
		{
			Instance: "ui-local", Image: "registry.example.com/owner/ui@sha256:b2b2", ImageDigest: "sha256:b2b2",
			RequestedCapabilities: []string{"view"},
			Trust:                 viewsv1.SignatureTrust_SIGNATURE_TRUST_REFUSED, TrustReason: "UntrustedSigner",
			UntrustedSigners: []string{"https://example.com/stranger/.github/workflows/sign.yml@refs/heads/main (issuer https://token.actions.githubusercontent.com)"},
			Phase:            "SignatureNotVerified",
		},
		{
			Instance: "prices-main", Image: "registry.example.com/openfief/eodhd@sha256:c3c3", ImageDigest: "sha256:c3c3",
			Capabilities: []string{"connector"}, RequestedCapabilities: []string{"connector"},
			Trust: viewsv1.SignatureTrust_SIGNATURE_TRUST_OPENFIEF_CI, Signer: "openfief-ci", TrustReason: "SignedByTrustedSigner",
			Phase: "Running", Ready: true, MarketData: true, RequestedMarketData: true, Institutions: []string{"eodhd", "eodhd-eu"}, ApprovedInstitutions: []string{"eodhd"},
			IndexLevels: true, RequestedIndexLevels: true, RequestedBondTerms: true, RequestedIndexReadings: true,
		},
	}
	if noMarketData {
		plugins = slices.DeleteFunc(plugins, (*viewsv1.Plugin).GetMarketData)
	}
	return connect.NewResponse(&viewsv1.ListPluginsResponse{Plugins: plugins}), nil
}

// locked runs fn with the fake's lock held, for reading what it recorded.
func (f *fakeRead) locked(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// bonds reports whether the fake account is at the treasury bond registry,
// where it also holds 20 bonds of series COI1130 under its provisional ISIN
// (D-214).
func (f *fakeRead) bonds() bool {
	var institution string
	f.locked(func() { institution = f.institution })
	return institution == bondInstitution
}

// check notes a call's bearer token and refuses unknown sessions.
func (f *fakeRead) check(h http.Header) error {
	f.mu.Lock()
	f.bearers = append(f.bearers, h.Get("Authorization"))
	f.mu.Unlock()
	for _, s := range []string{ownerSession, readSession, demoSession, newSession, viewerSession, emptyViewerSession} {
		if h.Get("Authorization") == "Bearer "+s {
			return nil
		}
	}
	return codeErr(connect.CodeUnauthenticated, nil)
}

func (f *fakeRead) status() *viewsv1.ValuationStatus {
	if f.empty {
		return &viewsv1.ValuationStatus{AccountId: accountID}
	}
	if f.settled != "" {
		return &viewsv1.ValuationStatus{AccountId: accountID, ValuedThrough: f.settled, MissingInputs: f.missing}
	}
	return &viewsv1.ValuationStatus{AccountId: accountID, ValuedThrough: "2026-03-31", Pending: true, MissingInputs: f.missing}
}

// harness is the UI under test with its fakes behind real Connect
// servers, and the plugin token file the AuthService,
// ModelPortfolioService, BondLotService and StatementService clients read.
type harness struct {
	auth       *fakeAuth
	model      *fakeModel
	bondLots   *fakeBondLots
	statements *fakeStatements
	sleeves    *fakeSleeves
	accounts   *fakeAccounts
	marketData *fakeMarketData
	checks     *fakePriceChecks
	settings   *fakeSettings
	transfers  *fakeTransfers
	attention  *fakeAttention
	tickers    *fakeTickers
	syncs      *fakeSyncs
	names      *fakeInstruments
	// checkpoints is the CashCheckpointService (D-158).
	checkpoints *fakeCheckpoints
	read        *fakeRead
	// askModel is the core's router for the Ask box (D-203), off until a
	// test turns it on.
	askModel *fakeAskModel
	// maintainer is the core's model-portfolio maintainer (D-204), with a
	// note and nothing proposed until a test says.
	maintainer *fakeMaintainer
	// modelSettings is the core's agents-and-models settings (D-212), with
	// two providers and a broken route entry.
	modelSettings *fakeModelSettings
	// theses is the core's draft theses (D-229).
	theses *fakeTheses
	// approvals is the core's ApprovalService (D-244), which serves no kind until
	// a test says.
	approvals *fakeApprovals
	// fiefs is the core's FiefService (D-239), without a fief until a test says.
	fiefs     *fakeFiefs
	kills     *fakeKills
	changes   *fakeChanges
	sales     *fakeSales
	handler   http.Handler
	tokenFile string
}

// newHarness starts both fakes and the UI. The UI's AuthService client is
// the SDK's CoreHTTPClient over a token file, as the plugin wires it.
func newHarness(t *testing.T) *harness {
	t.Helper()
	return newHarnessLogging(t, nil)
}

// newHarnessLogging is newHarness with the UI logging to log; nil
// discards.
func newHarnessLogging(t *testing.T, log *slog.Logger) *harness {
	t.Helper()
	return newHarnessWith(t, log, nil)
}

// newHarnessWith is newHarnessLogging with the UI's config changed by mod before
// the UI is made; nil changes nothing.
func newHarnessWith(t *testing.T, log *slog.Logger, mod func(*Config)) *harness {
	t.Helper()
	h := &harness{
		auth: &fakeAuth{}, model: newFakeModel(), bondLots: &fakeBondLots{}, statements: &fakeStatements{}, read: &fakeRead{},
		sleeves: &fakeSleeves{}, accounts: &fakeAccounts{}, marketData: newFakeMarketData(), checks: &fakePriceChecks{},
	}
	h.settings = &fakeSettings{read: h.read}
	h.transfers = &fakeTransfers{}
	h.checkpoints = &fakeCheckpoints{}
	h.attention = newFakeAttention()
	h.read.attention = h.attention
	h.tickers = &fakeTickers{}
	h.syncs = &fakeSyncs{}
	h.names = &fakeInstruments{}
	h.read.transfers = h.transfers
	h.askModel = &fakeAskModel{}
	h.maintainer = newFakeMaintainer()
	h.modelSettings = newFakeModelSettings()
	h.theses = newFakeTheses()
	h.approvals = &fakeApprovals{}
	h.fiefs = &fakeFiefs{}
	h.kills = &fakeKills{fiefs: h.fiefs}
	h.changes = &fakeChanges{fiefs: h.fiefs}
	h.sales = &fakeSales{}
	mux := http.NewServeMux()
	mux.Handle(thesisv1connect.NewThesisServiceHandler(h.theses))
	mux.Handle(identityv1connect.NewApprovalServiceHandler(h.approvals))
	mux.Handle(viewsv1connect.NewFiefServiceHandler(h.fiefs))
	mux.Handle(viewsv1connect.NewKillServiceHandler(h.kills))
	mux.Handle(viewsv1connect.NewFiefChangeServiceHandler(h.changes))
	mux.Handle(viewsv1connect.NewSaleServiceHandler(h.sales))
	mux.Handle(modelsv1connect.NewModelSettingsServiceHandler(h.modelSettings))
	mux.Handle(portfoliov1connect.NewMaintainerServiceHandler(h.maintainer))
	mux.Handle(identityv1connect.NewAuthServiceHandler(h.auth))
	mux.Handle(portfoliov1connect.NewModelPortfolioServiceHandler(h.model))
	mux.Handle(ingestv1connect.NewBondLotServiceHandler(h.bondLots))
	mux.Handle(ingestv1connect.NewStatementServiceHandler(h.statements))
	mux.Handle(portfoliov1connect.NewSleeveServiceHandler(h.sleeves))
	mux.Handle(ingestv1connect.NewAccountServiceHandler(h.accounts))
	mux.Handle(valuationv1connect.NewMarketDataServiceHandler(h.marketData))
	mux.Handle(valuationv1connect.NewPriceCheckServiceHandler(h.checks))
	mux.Handle(valuationv1connect.NewSettingsServiceHandler(h.settings))
	mux.Handle(ledgerv1connect.NewTransferServiceHandler(h.transfers))
	mux.Handle(ledgerv1connect.NewCashCheckpointServiceHandler(h.checkpoints))
	mux.Handle(attentionv1connect.NewAttentionServiceHandler(h.attention))
	mux.Handle(ingestv1connect.NewTickerServiceHandler(h.tickers))
	mux.Handle(ingestv1connect.NewSyncServiceHandler(h.syncs))
	mux.Handle(ledgerv1connect.NewInstrumentServiceHandler(h.names))
	mux.Handle(viewsv1connect.NewReadServiceHandler(h.read))
	core := httptest.NewServer(mux)
	t.Cleanup(core.Close)
	mux.Handle(h.askModel.mount(t, viewsv1connect.NewReadServiceClient(core.Client(), core.URL), log))
	h.tokenFile = filepath.Join(t.TempDir(), "token")
	h.writeToken(t, pluginToken)
	cfg := &Config{
		Auth:            identityv1connect.NewAuthServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Model:           portfoliov1connect.NewModelPortfolioServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		BondLots:        ingestv1connect.NewBondLotServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Statements:      ingestv1connect.NewStatementServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Sleeves:         portfoliov1connect.NewSleeveServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Accounts:        ingestv1connect.NewAccountServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		MarketData:      valuationv1connect.NewMarketDataServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		PriceChecks:     valuationv1connect.NewPriceCheckServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		AskModel:        modelsv1connect.NewAskModelServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Maintainer:      portfoliov1connect.NewMaintainerServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		ModelSettings:   modelsv1connect.NewModelSettingsServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Theses:          thesisv1connect.NewThesisServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Approvals:       identityv1connect.NewApprovalServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Fiefs:           viewsv1connect.NewFiefServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Kills:           viewsv1connect.NewKillServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		FiefChanges:     viewsv1connect.NewFiefChangeServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Sales:           viewsv1connect.NewSaleServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Read:            viewsv1connect.NewReadServiceClient(core.Client(), core.URL),
		Today:           func() kernel.Date { return mustDate(t, "2026-04-01") },
		Settings:        valuationv1connect.NewSettingsServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Transfers:       ledgerv1connect.NewTransferServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Tickers:         ingestv1connect.NewTickerServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Attention:       attentionv1connect.NewAttentionServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Syncs:           ingestv1connect.NewSyncServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Instruments:     ledgerv1connect.NewInstrumentServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		CashCheckpoints: ledgerv1connect.NewCashCheckpointServiceClient(openfief.CoreHTTPClient(openfief.TokenFile{Path: h.tokenFile}), core.URL),
		Log:             log,
	}
	if mod != nil {
		mod(cfg)
	}
	handler, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h.handler = handler
	return h
}

// writeToken replaces the plugin's token file, as the kubelet does when it
// rotates the projected token.
func (h *harness) writeToken(t *testing.T, token string) {
	t.Helper()
	if err := os.WriteFile(h.tokenFile, []byte(token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// mustDate parses a YYYY-MM-DD date.
func mustDate(t *testing.T, s string) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// invitesLeft is the fake core's pending invitation, unless it was cancelled.
func invitesLeft(f *fakeAuth) []*identityv1.Invite {
	f.mu.Lock()
	defer f.mu.Unlock()
	if slices.Contains(f.cancelledInvites, pendingInvite) {
		return nil
	}
	return []*identityv1.Invite{{
		Id: pendingInvite, Name: "Dana",
		Grants: []*identityv1.GrantTarget{
			{Kind: identityv1.GrantTargetKind_GRANT_TARGET_KIND_SLEEVE, Id: "core"},
			{Kind: identityv1.GrantTargetKind_GRANT_TARGET_KIND_ACCOUNT, Id: accountID},
			{Kind: identityv1.GrantTargetKind_GRANT_TARGET_KIND_ACCOUNT, Id: "acc-deleted-1"},
		},
		CreatedAt: timestamppb.New(time.Date(2026, 3, 2, 11, 30, 0, 0, time.UTC)),
		ExpiresAt: timestamppb.New(time.Date(2026, 3, 2, 12, 30, 0, 0, time.UTC)),
	}}
}
