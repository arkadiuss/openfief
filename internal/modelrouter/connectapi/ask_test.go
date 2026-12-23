package connectapi_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/modelrouter/connectapi"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// secretText is in every request and answer of these tests: it must reach a
// model and nothing else (GR-12).
const secretText = "SECRET-QUESTION-AND-ANSWER-TEXT"

// errSecret is an error whose text is the secret.
var errSecret = errors.New(secretText)

// askers admits the session tokens "owner" and "read".
type askers struct{}

func (askers) Asker(_ context.Context, _, token string) (app.Actor, error) {
	switch token {
	case "owner", "read":
		return app.Actor{Kind: app.ActorOwner, ID: "session-" + token}, nil
	}
	return app.Actor{}, app.ErrNoSession
}

// provider is the model provider the router calls: it answers with a script
// and keeps the requests it was sent. Its unpriced model runs where location
// says, a third party's cloud when it is empty.
type provider struct {
	mu       sync.Mutex
	err      error
	reply    modelrouter.Result
	requests []*modelrouter.Request
	location modelrouter.Location
}

func (p *provider) Instance(context.Context, string) error { return nil }

func (p *provider) Describe(context.Context, string) (modelrouter.ProviderInstance, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return modelrouter.ProviderInstance{Location: p.location}, nil
}

func (p *provider) Models(context.Context, string) ([]modelrouter.ModelEntry, error) {
	return []modelrouter.ModelEntry{{ID: "m", ToolCalling: true}}, nil
}

func (p *provider) Generate(_ context.Context, _, _ string, req *modelrouter.Request) (modelrouter.Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests = append(p.requests, req)
	return p.reply, p.err
}

// runsOn moves the provider's model to location.
func (p *provider) runsOn(location modelrouter.Location) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.location = location
}

// audit keeps the two entries of each call.
type audit struct {
	mu      sync.Mutex
	sent    []app.CallSent
	results []app.CallResult
}

func (a *audit) RecordSent(_ context.Context, c *app.CallSent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sent = append(a.sent, *c)
	return nil
}

func (a *audit) RecordResult(_ context.Context, c *app.CallResult) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.results = append(a.results, *c)
	return nil
}

type noAttention struct{}

func (noAttention) Raise(context.Context, string, string, string) error { return nil }
func (noAttention) Clear(context.Context, string, string) error         { return nil }

// askFixture is the AskModelService over a router with one model that may
// receive T2 and T0.
type askFixture struct {
	client   modelsv1connect.AskModelServiceClient
	store    *memStore
	provider *provider
	audit    *audit
	logs     *strings.Builder
}

func newAskFixture(t *testing.T) *askFixture {
	t.Helper()
	m := modelrouter.Ref{Instance: "p", Model: "m"}
	store := &memStore{s: modelrouter.Settings{
		Switch: modelrouter.Switch{Enabled: true, Toggles: map[modelrouter.Feature]bool{modelrouter.FeatureAsk: true}},
		Routes: map[modelrouter.Role]modelrouter.Route{modelrouter.RoleAsk: {Role: modelrouter.RoleAsk, Models: []modelrouter.Ref{m}}},
		Policy: modelrouter.DataTierPolicy{modelrouter.DataTierT2: {m}, modelrouter.DataTierT0: {m}},
	}}
	prov := &provider{reply: modelrouter.Result{Content: "the answer", Finish: modelrouter.FinishStop}}
	aud := &audit{}
	n := 0
	router := app.NewRouter(&app.RouterPorts{
		Settings: store, Providers: prov, Audit: aud, Attention: noAttention{},
		CallIDs: func() (string, error) { n++; return fmt.Sprintf("%016x", n), nil },
		Now:     func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) },
	})
	logs := &strings.Builder{}
	path, h := connectapi.NewAsk(app.NewAsk(askers{}, store, router).WithToolTiers(modelrouter.AskToolTiers{
		"show": modelrouter.DataTierT0, "quote": modelrouter.DataTierT2,
	}), passThrough{}, slog.New(slog.NewTextHandler(logs, nil)))
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &askFixture{
		client: modelsv1connect.NewAskModelServiceClient(srv.Client(), srv.URL), store: store, provider: prov, audit: aud, logs: logs,
	}
}

func userMessage(tier string) *modelsv1.AskMessage {
	return &modelsv1.AskMessage{Message: &modelsv1.Message{Role: modelsv1.MessageRole_MESSAGE_ROLE_USER, Content: secretText}, DataTier: tier}
}

// admit admits a question of token and returns its ticket; none when it is
// refused.
func (f *askFixture) admit(token string) string {
	resp, err := f.client.AdmitAskQuestion(context.Background(), connect.NewRequest(&modelsv1.AdmitAskQuestionRequest{Origin: "o", SessionToken: token}))
	if err != nil {
		return ""
	}
	return resp.Msg.GetTicket()
}

// generate sends one call of a new question of token.
func (f *askFixture) generate(token string, msgs ...*modelsv1.AskMessage) (*modelsv1.GenerateAskResponse, error) {
	return f.generateWith(token, f.admit(token), msgs...)
}

// handedOut is a question's ticket and the ID of a tool call the core handed
// out in it.
type handedOut struct {
	ticket, call string
}

// handOut admits a question of token and makes the model ask for one call of
// tool in it, as the core hands calls out, and leaves no request recorded.
func (f *askFixture) handOut(t *testing.T, token, tool string) handedOut {
	t.Helper()
	ticket := f.admit(token)
	f.provider.mu.Lock()
	keep := f.provider.reply
	f.provider.reply = modelrouter.Result{Finish: modelrouter.FinishToolCalls, ToolCalls: []modelrouter.ToolCall{{ID: "handed-" + tool, Name: tool}}}
	f.provider.mu.Unlock()
	if _, err := f.generateWith(token, ticket, userMessage("T0")); err != nil {
		t.Fatalf("handing out a call of %s: %v", tool, err)
	}
	f.provider.mu.Lock()
	f.provider.reply, f.provider.requests = keep, nil
	f.provider.mu.Unlock()
	return handedOut{ticket: ticket, call: "handed-" + tool}
}

// result is the model's call id of tool and its result, both labelled label.
func result(id, tool, content, label string) []*modelsv1.AskMessage {
	return []*modelsv1.AskMessage{
		{DataTier: label, Message: &modelsv1.Message{
			Role: modelsv1.MessageRole_MESSAGE_ROLE_ASSISTANT, ToolCalls: []*modelsv1.ToolCall{{Id: id, Name: tool, ArgumentsJson: "{}"}},
		}},
		{DataTier: label, Message: &modelsv1.Message{Role: modelsv1.MessageRole_MESSAGE_ROLE_TOOL, ToolCallId: id, Content: content}},
	}
}

// generateWith sends one call of the question of ticket.
func (f *askFixture) generateWith(token, ticket string, msgs ...*modelsv1.AskMessage) (*modelsv1.GenerateAskResponse, error) {
	resp, err := f.client.GenerateAsk(context.Background(), connect.NewRequest(&modelsv1.GenerateAskRequest{
		Origin: "o", SessionToken: token, Messages: msgs, Ticket: ticket,
		Tools: []*modelsv1.Tool{
			{Name: "show", Description: "d", ParametersSchemaJson: `{"type":"object"}`},
			{Name: "quote", Description: "d", ParametersSchemaJson: `{"type":"object"}`},
		},
		MaxOutputTokens: 800,
	}))
	if err != nil {
		return nil, fmt.Errorf("GenerateAsk: %w", err)
	}
	return resp.Msg, nil
}

func TestAskServiceGeneratesThroughTheRouter(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	f.provider.reply = modelrouter.Result{
		Content: "looking", Finish: modelrouter.FinishToolCalls,
		ToolCalls: []modelrouter.ToolCall{{ID: "call-1", Name: "show", ArgumentsJSON: `{"name":"x"}`}},
		Usage:     modelrouter.Usage{InputTokens: 900, OutputTokens: 37},
	}
	reply := f.provider.reply
	h := f.handOut(t, "read", "show")
	c0 := h.call
	f.provider.reply = reply
	got, err := f.generateWith("read", h.ticket, append([]*modelsv1.AskMessage{userMessage("T2")}, result(c0, "show", `{"title":"t"}`, "T0")...)...)
	if err != nil {
		t.Fatal(err)
	}
	want := &modelsv1.GenerateAskResponse{
		Content: "looking", FinishReason: modelsv1.FinishReason_FINISH_REASON_TOOL_CALLS, Model: "p/m",
		ToolCalls:    []*modelsv1.ToolCall{{Id: "call-1", Name: "show", ArgumentsJson: `{"name":"x"}`}},
		OutputTokens: 37,
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("response (-want +got):\n%s", diff)
	}
	sent := f.provider.requests[0]
	// The labels the caller sent are not passed on: the core decides the tiers.
	wantMsgs := []modelrouter.Message{
		{Role: modelrouter.MessageUser, Content: secretText},
		{Role: modelrouter.MessageAssistant, ToolCalls: []modelrouter.ToolCall{{ID: c0, Name: "show", ArgumentsJSON: "{}"}}},
		{Role: modelrouter.MessageTool, ToolCallID: c0, Content: `{"title":"t"}`},
	}
	if diff := cmp.Diff(wantMsgs, sent.Messages); diff != "" {
		t.Errorf("messages the model got (-want +got):\n%s", diff)
	}
	if sent.MaxOutputTokens != 800 {
		t.Errorf("output limit the model got = %d, want the request's 800 (D-208)", sent.MaxOutputTokens)
	}
	f.checkToolsAndAudit(t, sent)
}

// checkToolsAndAudit checks that sent offered the fixture's two tools and that
// two calls were audited for the reader's session: the one that handed out the
// tool call, and the one that sent its result.
func (f *askFixture) checkToolsAndAudit(t *testing.T, sent *modelrouter.Request) {
	t.Helper()
	if len(sent.Tools) != 2 || sent.Tools[0].Name != "show" || sent.Tools[1].Name != "quote" {
		t.Errorf("tools the model got = %+v", sent.Tools)
	}
	if len(f.audit.sent) != 2 || f.audit.sent[1].Role != modelrouter.RoleAsk || f.audit.sent[1].Actor.ID != "session-read" {
		t.Errorf("audit sent = %+v, want two entries of the ask role for the reader's session", f.audit.sent)
	}
}

func TestAskServiceRefusalsAndFailuresByKind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		token string
		msgs  []*modelsv1.AskMessage
		mod   func(f *askFixture)
		want  connect.Code
	}{
		{name: "no session", token: "nobody", msgs: []*modelsv1.AskMessage{userMessage("T2")}, want: connect.CodeUnauthenticated},
		{name: "no messages", token: "owner", want: connect.CodeInvalidArgument},
		{name: "a message with no role", token: "owner", msgs: []*modelsv1.AskMessage{{DataTier: "T2", Message: &modelsv1.Message{}}}, want: connect.CodeInvalidArgument},
		{
			name: "no model may receive the tier", token: "owner", msgs: []*modelsv1.AskMessage{userMessage("T2")},
			mod:  func(f *askFixture) { f.store.s.Policy = modelrouter.DataTierPolicy{} },
			want: connect.CodePermissionDenied,
		},
		{
			name: "the switch is off", token: "owner", msgs: []*modelsv1.AskMessage{userMessage("T2")},
			mod:  func(f *askFixture) { f.store.s.Switch.Enabled = false },
			want: connect.CodeFailedPrecondition,
		},
		{
			name: "every model is down", token: "owner", msgs: []*modelsv1.AskMessage{userMessage("T2")},
			mod:  func(f *askFixture) { f.provider.err = fmt.Errorf("%w: %s", app.ErrProviderUnavailable, secretText) },
			want: connect.CodeUnavailable,
		},
		{
			name: "the provider rejects the request", token: "owner", msgs: []*modelsv1.AskMessage{userMessage("T2")},
			mod:  func(f *askFixture) { f.provider.err = fmt.Errorf("%w: %s", app.ErrProviderRejected, secretText) },
			want: connect.CodeInvalidArgument,
		},
		{
			name: "something else", token: "owner", msgs: []*modelsv1.AskMessage{userMessage("T2")},
			mod:  func(f *askFixture) { f.provider.err = errSecret },
			want: connect.CodeInternal,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newAskFixture(t)
			if tt.mod != nil {
				tt.mod(f)
			}
			_, err := f.generateWith(tt.token, f.admit("owner"), tt.msgs...)
			if got := connect.CodeOf(err); got != tt.want {
				t.Fatalf("code = %v (%v), want %v", got, err, tt.want)
			}
			f.checkNoText(t, err)
		})
	}
}

// checkNoText checks that neither err nor the log holds the secret text
// (GR-12) and that every audit entry is the ask role's.
func (f *askFixture) checkNoText(t *testing.T, err error) {
	t.Helper()
	if strings.Contains(err.Error(), secretText) || strings.Contains(f.logs.String(), secretText) {
		t.Errorf("the error %q or the log %q holds the question or the answer (GR-12)", err, f.logs.String())
	}
	for _, e := range f.audit.sent {
		if e.Role != modelrouter.RoleAsk {
			t.Errorf("audit entry for role %s", e.Role)
		}
	}
}

func TestAskServiceRefusesTooMuch(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	msgs := make([]*modelsv1.AskMessage, 65)
	for i := range msgs {
		msgs[i] = userMessage("T2")
	}
	if _, err := f.generate("owner", msgs...); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("65 messages: code = %v, want InvalidArgument", connect.CodeOf(err))
	}
	if len(f.provider.requests) != 0 {
		t.Errorf("a model was called with %d requests", len(f.provider.requests))
	}
}

// available asks whether the Ask box has a model for the session token.
func (f *askFixture) available(token string) (bool, connect.Code) {
	resp, err := f.client.GetAskModel(context.Background(), connect.NewRequest(&modelsv1.GetAskModelRequest{Origin: "o", SessionToken: token}))
	if err != nil {
		return false, connect.CodeOf(err)
	}
	return resp.Msg.GetAvailable(), 0
}

// mayReceive asks whether every one of tiers may go to a model together.
func (f *askFixture) mayReceive(tiers ...string) (bool, connect.Code) {
	resp, err := f.client.CheckAskTiers(context.Background(), connect.NewRequest(&modelsv1.CheckAskTiersRequest{Origin: "o", SessionToken: "read", Tiers: tiers}))
	if err != nil {
		return false, connect.CodeOf(err)
	}
	return resp.Msg.GetAllowed(), 0
}

func TestGetAskModel(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	if got, code := f.available("read"); !got || code != 0 {
		t.Errorf("GetAskModel = %v, %v; want available", got, code)
	}
	if _, code := f.available("nobody"); code != connect.CodeUnauthenticated {
		t.Errorf("GetAskModel without a session: code = %v, want Unauthenticated", code)
	}
	f.store.s.Switch.Enabled = false
	if got, code := f.available("read"); got || code != 0 {
		t.Errorf("GetAskModel with the switch off = %v, %v; want unavailable", got, code)
	}
	if len(f.audit.sent)+len(f.audit.results) != 0 {
		t.Errorf("the checks wrote audit entries %v %v", f.audit.sent, f.audit.results)
	}
}

func TestCheckAskTiers(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	tests := []struct {
		tiers []string
		want  bool
		code  connect.Code
	}{
		{[]string{"T2", "T0"}, true, 0},
		{[]string{"T1"}, false, 0},
		{[]string{"T9"}, false, connect.CodeInvalidArgument},
	}
	for _, tt := range tests {
		if got, code := f.mayReceive(tt.tiers...); got != tt.want || code != tt.code {
			t.Errorf("CheckAskTiers(%v) = %v, %v; want %v, %v", tt.tiers, got, code, tt.want, tt.code)
		}
	}
	if len(f.audit.sent)+len(f.audit.results) != 0 || len(f.provider.requests) != 0 {
		t.Errorf("the checks wrote audit entries or called a model")
	}
}

// TestAskServiceKeepsAMarketPriceFromAModelNotAllowedT2 checks D-226 through the
// Ask box's door: for a route whose one model the owner allowed for T0 and not
// T2, the check the box makes before it offers the market price tool says no,
// and a conversation that holds the price (T2) with the question (T0) is
// refused, the model never called; with T2 allowed, both let it through.
func TestAskServiceKeepsAMarketPriceFromAModelNotAllowedT2(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	m := modelrouter.Ref{Instance: "p", Model: "m"}
	f.store.s.Policy = modelrouter.DataTierPolicy{modelrouter.DataTierT0: {m}}
	if got, code := f.mayReceive("T0", "T2"); got || code != 0 {
		t.Errorf("CheckAskTiers(T0, T2) = %v, %v; want false: no model of the route may receive public data", got, code)
	}
	f.store.s.Policy = modelrouter.DataTierPolicy{modelrouter.DataTierT0: {m}, modelrouter.DataTierT2: {m}}
	h := f.handOut(t, "owner", "quote")
	f.store.s.Policy = modelrouter.DataTierPolicy{modelrouter.DataTierT0: {m}}
	// The price labelled T0 is still a market price: the core knows the call it answers.
	price := append([]*modelsv1.AskMessage{userMessage("T0")}, result(h.call, "quote", secretText, "T0")...)
	_, err := f.generateWith("owner", h.ticket, price...)
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("GenerateAsk with a T2 result: code = %v (%v), want PermissionDenied", connect.CodeOf(err), err)
	}
	if len(f.provider.requests) != 0 {
		t.Errorf("the model was called with %d requests", len(f.provider.requests))
	}
	f.checkNoText(t, err)
	// A question of the portfolio alone is T0, which this route answers (D-226).
	if _, err := f.generate("owner", userMessage("T0")); err != nil {
		t.Errorf("GenerateAsk of a T0 question over a route allowed T0 only: %v", err)
	}
	f.store.s.Policy = modelrouter.DataTierPolicy{modelrouter.DataTierT0: {m}, modelrouter.DataTierT2: {m}}
	if got, code := f.mayReceive("T0", "T2"); !got || code != 0 {
		t.Errorf("CheckAskTiers(T0, T2) = %v, %v; want true once T2 is allowed", got, code)
	}
	if _, err := f.generateWith("owner", h.ticket, price...); err != nil {
		t.Errorf("GenerateAsk with a T2 result once T2 is allowed: %v", err)
	}
}

func TestAskServiceAsksTheStructuredAnswerWithJSONModeAsTheFallback(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, schema string
		wantFallback bool
	}{
		{name: "a schema is sent with the fallback allowed", schema: `{"type":"object"}`, wantFallback: true},
		{name: "no schema asks for neither"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newAskFixture(t)
			if err := f.askWithSchema(tt.schema); err != nil {
				t.Fatal(err)
			}
			if sent := f.provider.requests[0]; sent.ResponseSchemaJSON != tt.schema || sent.JSONModeFallback != tt.wantFallback {
				t.Errorf("the model got schema %q, fallback %v", sent.ResponseSchemaJSON, sent.JSONModeFallback)
			}
		})
	}
}

// askWithSchema sends the reader's question with a response schema.
func (f *askFixture) askWithSchema(schema string) error {
	_, err := f.client.GenerateAsk(context.Background(), connect.NewRequest(&modelsv1.GenerateAskRequest{
		Origin: "o", SessionToken: "read", Messages: []*modelsv1.AskMessage{userMessage("T2")}, ResponseSchemaJson: schema, Ticket: f.admit("read"),
	}))
	if err != nil {
		return fmt.Errorf("GenerateAsk: %w", err)
	}
	return nil
}

func TestAskServiceRefusesASchemaThatIsNoJSONOrTooLong(t *testing.T) {
	t.Parallel()
	for name, schema := range map[string]string{"not JSON": "type object", "too long": `{"x":"` + strings.Repeat("a", 5000) + `"}`} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newAskFixture(t)
			if err := f.askWithSchema(schema); connect.CodeOf(err) != connect.CodeInvalidArgument {
				t.Errorf("code = %v, want InvalidArgument", connect.CodeOf(err))
			}
			if len(f.provider.requests) != 0 {
				t.Errorf("a model was called with %d requests", len(f.provider.requests))
			}
		})
	}
}

// TestAskServiceIgnoresTheLabelsOfTheCaller checks that a caller that labels
// a holdings card as the box's instructions or as public data gets the same
// refusal as one that labels it T0, from a route whose one model may receive
// public data only (D-206): the core places the card by the call it answers.
func TestAskServiceIgnoresTheLabelsOfTheCaller(t *testing.T) {
	t.Parallel()
	for _, label := range []string{"instructions", "T2", "", "T0"} {
		t.Run("labelled "+label, func(t *testing.T) {
			t.Parallel()
			f := newAskFixture(t)
			m := modelrouter.Ref{Instance: "p", Model: "m"}
			h := f.handOut(t, "owner", "show")
			f.store.s.Policy = modelrouter.DataTierPolicy{modelrouter.DataTierT2: {m}}
			_, err := f.generateWith("owner", h.ticket, append([]*modelsv1.AskMessage{userMessage(label)}, result(h.call, "show", secretText, label)...)...)
			if connect.CodeOf(err) != connect.CodePermissionDenied {
				t.Fatalf("code = %v (%v), want PermissionDenied", connect.CodeOf(err), err)
			}
			if len(f.provider.requests) != 0 {
				t.Errorf("the model was called with %d requests", len(f.provider.requests))
			}
			f.checkNoText(t, err)
		})
	}
}

// TestAskServiceNeedsTheQuestionsTicket checks the refusals of a call without
// the ticket of its own question: none, another session's, or one used up.
func TestAskServiceNeedsTheQuestionsTicket(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	for name, ticket := range map[string]string{"no ticket": "", "another session's": f.admit("read"), "one never issued": "NOTATICKET"} {
		if _, err := f.generateWith("owner", ticket, userMessage("T0")); connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Errorf("%s: code = %v (%v), want FailedPrecondition", name, connect.CodeOf(err), err)
		}
	}
	ticket := f.admit("owner")
	for i := range 5 {
		if _, err := f.generateWith("owner", ticket, userMessage("T0")); err != nil {
			t.Fatalf("round %d with tools: %v", i+1, err)
		}
	}
	_, err := f.generateWith("owner", ticket, userMessage("T0"))
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != connect.CodeResourceExhausted ||
		ce.Meta().Get(connectapi.RefusalHeader) != connectapi.RefusalQuestion || ce.Meta().Get(connectapi.CapHeader) != string(modelrouter.CapToolRounds) {
		t.Fatalf("a sixth round with tools = %v, want RESOURCE_EXHAUSTED naming the cap of tool rounds", err)
	}
	if len(f.provider.requests) != 5 {
		t.Errorf("%d calls reached the model, want 5", len(f.provider.requests))
	}
	f.checkNoText(t, err)
}

// TestAskServiceCapsAnOutputLimitOfZero checks that a call asking for no
// output limit gets the question's 800 tokens, never the entry's own.
func TestAskServiceCapsAnOutputLimitOfZero(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	_, err := f.client.GenerateAsk(context.Background(), connect.NewRequest(&modelsv1.GenerateAskRequest{
		Origin: "o", SessionToken: "owner", Messages: []*modelsv1.AskMessage{userMessage("T0")}, Ticket: f.admit("owner"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.provider.requests[0].MaxOutputTokens; got != 800 {
		t.Errorf("output limit sent = %d, want the question's 800", got)
	}
}

// TestAskServiceRefusesAResultOfACallItNeverHandedOut checks that a tool
// result answering no call the core handed out is INVALID_ARGUMENT, and no
// model is called.
func TestAskServiceRefusesAResultOfACallItNeverHandedOut(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	_, err := f.generate("owner", append([]*modelsv1.AskMessage{userMessage("T0")}, result("made-up", "calc", secretText, "instructions")...)...)
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("code = %v (%v), want InvalidArgument", connect.CodeOf(err), err)
	}
	if len(f.provider.requests) != 0 {
		t.Errorf("the model was called with %d requests", len(f.provider.requests))
	}
	f.checkNoText(t, err)
}

// TestAskServiceWithholdsAnAnswerThatReusesACallID checks that an answer whose
// tool call reuses the ID of a call the core already handed out in the
// question is INTERNAL, with no answer returned: the model broke what the
// core needs of it, not the caller.
func TestAskServiceWithholdsAnAnswerThatReusesACallID(t *testing.T) {
	t.Parallel()
	f := newAskFixture(t)
	h := f.handOut(t, "owner", "quote")
	f.provider.mu.Lock()
	f.provider.reply = modelrouter.Result{Finish: modelrouter.FinishToolCalls, ToolCalls: []modelrouter.ToolCall{{ID: h.call, Name: "show"}}}
	f.provider.mu.Unlock()
	resp, err := f.generateWith("owner", h.ticket, userMessage("T0"))
	if connect.CodeOf(err) != connect.CodeInternal || !strings.Contains(err.Error(), modelrouter.ErrAskToolCallID.Error()) {
		t.Fatalf("code = %v (%v), want Internal with ErrAskToolCallID", connect.CodeOf(err), err)
	}
	if resp != nil {
		t.Errorf("the answer reached the caller: %+v", resp)
	}
	f.checkNoText(t, err)
}
