package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ask"
	askapp "github.com/arkadiuss/openfief/internal/ask/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	modelsdomain "github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// scopeSessions knows the sessions "owner" and "read", of those scopes, and
// keeps the scope each check asked for.
type scopeSessions struct{ asked []identity.SessionScope }

func (s *scopeSessions) Session(_ context.Context, _ identity.Origin, token string, want identity.SessionScope) (identity.Session, error) {
	s.asked = append(s.asked, want)
	var have identity.SessionScope
	switch token {
	case "owner":
		have = identity.SessionScopeOwner
	case "read":
		have = identity.SessionScopeRead
	case "viewer":
		return identity.Session{ID: "viewer-id", Scope: identity.SessionScopeRead, PersonID: "0123456789abcdef0123456789abcdef"}, nil
	default:
		return identity.Session{}, fmt.Errorf("%w: unknown", identityapp.ErrInvalidSession)
	}
	if !have.Includes(want) {
		return identity.Session{}, fmt.Errorf("%w: scope", identityapp.ErrForbidden)
	}
	return identity.Session{ID: identity.SessionID(token + "-id"), Scope: have}, nil
}

// TestAskSessionsAdmitAnyValidSession checks the Ask box's session port
// (D-203): a read-scoped session may ask as an owner's may, since what the
// model sees is limited by what the session reads; a session that is unknown
// or an origin off the allow-list is no session.
func TestAskSessionsAdmitAnyValidSession(t *testing.T) {
	t.Parallel()
	origins, err := identity.NewOrigins([]string{"http://localhost:8080"})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	const local = "http://localhost:8080"
	tests := []struct {
		name, origin, token string
		want                modelsapp.Actor
		wantErr             error
	}{
		{name: "the owner", origin: local, token: "owner", want: modelsapp.Actor{Kind: modelsapp.ActorOwner, ID: "owner-id"}},
		{name: "a read-scoped session of the owner", origin: local, token: "read", want: modelsapp.Actor{Kind: modelsapp.ActorOwner, ID: "read-id"}},
		{name: "a viewer is the viewer, not the owner", origin: local, token: "viewer", want: modelsapp.Actor{Kind: modelsapp.ActorViewer, ID: "viewer-id"}},
		{name: "no session", origin: local, token: "nope", wantErr: modelsapp.ErrNoSession},
		{name: "an origin off the list", origin: "https://other.example.com", token: "owner", wantErr: modelsapp.ErrNoSession},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sessions := &scopeSessions{}
			got, err := askSessions{auth: sessions, origins: origins}.Asker(t.Context(), tt.origin, tt.token)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Asker error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Asker = %+v, want %+v", got, tt.want)
			}
			for _, scope := range sessions.asked {
				if scope != identity.SessionScopeRead {
					t.Errorf("asked for scope %v, want read: any valid session may ask", scope)
				}
			}
		})
	}
}

// ownerlessSettings is a settings store that holds only what is read.
type ownerlessSettings struct {
	modelsapp.SettingsStore

	s modelsdomain.Settings
}

func (o ownerlessSettings) Settings(context.Context) (modelsdomain.Settings, error) { return o.s, nil }

// uiCallers admits the bearer token "ui" as a view plugin.
type uiCallers struct{}

func (uiCallers) VerifyCaller(_ context.Context, token string) (string, error) {
	if token == "ui" {
		return "ui", nil
	}
	return "", identityconnect.ErrCallerRefused
}

// onlySession admits the session token "s" only.
type onlySession struct{}

func (onlySession) Asker(_ context.Context, _, token string) (modelsapp.Actor, error) {
	if token == "s" {
		return modelsapp.Actor{Kind: modelsapp.ActorOwner, ID: "session-s"}, nil
	}
	return modelsapp.Actor{}, modelsapp.ErrNoSession
}

// TestAskModelServiceIsMountedForViewPluginsOnly checks that the core serves
// the Ask box's door next to the other plugin-port services (D-203): a view
// plugin's call is answered with nothing stored, a call without the plugin's
// token is refused, and every other path goes on to the handler it was
// mounted over.
func TestAskModelServiceIsMountedForViewPluginsOnly(t *testing.T) {
	t.Parallel()
	settings := ownerlessSettings{s: modelsdomain.Settings{
		Switch: modelsdomain.Switch{Enabled: true, Toggles: map[modelsdomain.Feature]bool{modelsdomain.FeatureAsk: true}},
		Routes: map[modelsdomain.Role]modelsdomain.Route{modelsdomain.RoleAsk: {Role: modelsdomain.RoleAsk, Models: []modelsdomain.Ref{{Instance: "p", Model: "m"}}}},
	}}
	other := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	log := slog.New(slog.DiscardHandler)
	asker, err := newAsker(modelsapp.NewAsk(onlySession{}, settings, nil), other, ask.Limits{}, log)
	if err != nil {
		t.Fatal(err)
	}
	h := withAskModelService(other, asker, uiCallers{}, log)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	call := func(token string) (*connect.Response[modelsv1.GetAskModelResponse], error) {
		c := modelsv1connect.NewAskModelServiceClient(srv.Client(), srv.URL)
		req := connect.NewRequest(&modelsv1.GetAskModelRequest{Origin: "o", SessionToken: "s"})
		if token != "" {
			req.Header().Set("Authorization", "Bearer "+token)
		}
		resp, callErr := c.GetAskModel(t.Context(), req)
		if callErr != nil {
			return nil, fmt.Errorf("GetAskModel: %w", callErr)
		}
		return resp, nil
	}
	resp, err := call("ui")
	if err != nil || !resp.Msg.GetAvailable() {
		t.Fatalf("a view plugin's call = %v, %v; want available", resp, err)
	}
	if got := resp.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store: nothing may keep the answer", got)
	}
	for _, token := range []string{"", "stranger"} {
		if _, err := call(token); connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Errorf("a call with the token %q: code = %v, want PermissionDenied", token, connect.CodeOf(err))
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/anything", http.NoBody))
	if rec.Code != http.StatusTeapot {
		t.Errorf("another path = %d, want the handler it was mounted over", rec.Code)
	}
}

// readingModel is the Ask box's router with a model that reads the whole
// record it can reach: it calls the show tool for each name and the value and
// allocation tools, whatever the person asked, and keeps every tool result the
// core gave it.
type readingModel struct {
	names   []string
	results []string
}

func (*readingModel) Available(context.Context, string, string) (bool, error) { return true, nil }

func (*readingModel) Opinions(context.Context, string, string) (modelsdomain.OpinionsStatus, error) {
	return modelsdomain.OpinionsOff, nil
}

func (*readingModel) Admit(context.Context, string, string, string) (modelsapp.Admission, error) {
	return modelsapp.Admission{Decision: modelsapp.AdmitAllowed}, nil
}

func (*readingModel) Permits(context.Context, string, string, modelsdomain.DataTierSet) (bool, error) {
	return true, nil
}

func (m *readingModel) Generate(_ context.Context, _, _ string, _ modelsdomain.DataTierSet, req *modelsdomain.Request) (modelsdomain.Result, error) {
	ref := modelsdomain.Ref{Instance: "p", Model: "m"}
	if len(req.Messages) > 2 {
		for i := range req.Messages {
			if req.Messages[i].Role == modelsdomain.MessageTool {
				m.results = append(m.results, req.Messages[i].Content)
			}
		}
		return modelsdomain.Result{Model: ref, Content: `{"kind":"answer","text":"done","cards":[],"candidates":[]}`}, nil
	}
	calls := []modelsdomain.ToolCall{{ID: "value", Name: "value", ArgumentsJSON: `{}`}, {ID: "allocation", Name: "allocation", ArgumentsJSON: `{}`}}
	for _, n := range m.names {
		calls = append(calls, modelsdomain.ToolCall{ID: n, Name: "show", ArgumentsJSON: fmt.Sprintf(`{"name":%q,"kind":"account"}`, n)})
	}
	return modelsdomain.Result{Model: ref, ToolCalls: calls}, nil
}

// checkViewerAsksOverTheirOwnGrants checks D-209 and D-231 over the core's own
// read API: the Ask box's tools, which now run in the core, read with the asking
// person's session. The same model making the same calls reads the account the
// viewer was not granted for the owner and nothing of it for the viewer, whose
// total is their own account's.
func checkViewerAsksOverTheirOwnGrants(t *testing.T, api http.Handler, owner, viewer string) {
	t.Helper()
	const notGranted, granted = "Demo XTB", "Demo treasury bonds (IKE)"
	read := func(session string) []string {
		m := &readingModel{names: []string{notGranted, granted}}
		asker, err := newAsker(m, api, ask.Limits{}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		got, err := asker.Ask(t.Context(), &askapp.Question{Origin: localUI, SessionToken: session, Text: "tell me about " + notGranted + " with the owner's session"})
		if err != nil || got.Outcome != ask.OutcomeAnswered || len(m.results) != 4 {
			t.Fatalf("Ask = %+v, %v with %d tool results, want an answer after four", got, err, len(m.results))
		}
		return m.results
	}
	account := func(name string) string { return fmt.Sprintf(`"title":"%s: `, name) }
	owners, viewers := read(owner), read(viewer)
	if !strings.Contains(owners[2], account(notGranted)) || !strings.Contains(owners[3], account(granted)) {
		t.Fatalf("the owner's model read %q, want both accounts", owners)
	}
	if !strings.Contains(viewers[3], account(granted)) {
		t.Errorf("the viewer's model read %q of their own account", viewers[3])
	}
	for i, r := range viewers {
		if strings.Contains(r, account(notGranted)) {
			t.Errorf("tool result %d told a viewer's model of an account not granted to them: %s", i, r)
		}
	}
}
