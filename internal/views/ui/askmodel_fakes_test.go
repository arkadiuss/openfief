package ui

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ask"
	askapp "github.com/arkadiuss/openfief/internal/ask/app"
	askconnect "github.com/arkadiuss/openfief/internal/ask/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// scriptedReply is what the fake model says next: a text, or tool calls.
type scriptedReply struct {
	text  string
	calls []modelrouter.ToolCall
}

// fakeAskModel is the model router's door for the Ask box, with a scripted
// model behind it. The harness serves the core's real conversation loop over it
// (mount), so a page test drives what ships, down to what the model is told; the
// loop reads the harness's fake read API with the asking person's session. It is
// off until a test turns it on, as the core is with nothing saved.
type fakeAskModel struct {
	mu sync.Mutex
	// on makes the Ask box have a model (the switch, the toggle and a route).
	on bool
	// allowed are the data tiers the model may receive; the zero value
	// allows none.
	allowed map[string]bool
	// script is what the model says, in order; past its end it says "done".
	script []scriptedReply
	// reply, when set, answers every call instead of the script, from the
	// conversation so far.
	reply func(msgs []modelrouter.Message) scriptedReply
	// model, when set, is the "provider/model" reference that answers; "p/m"
	// otherwise. served is where its provider instance says it was served; the
	// zero value says nothing of it.
	model  string
	served modelrouter.Served
	// failWith, when set, is the error Generate returns.
	failWith error
	// askErr, when set, is the error of the call to the core that asks a question,
	// as a core that is down, or too old to have the call, gives.
	askErr error
	// availableErr, when set, is the error Available returns.
	availableErr error
	// requests are the messages of each call of the model, tiers included.
	requests [][]modelrouter.Message
	// toolDefs are the tools each call offered, and schemas the response
	// schema each carried ("" for none).
	toolDefs [][]modelrouter.Tool
	schemas  []string
	// sessions are the session tokens the plugin's calls carried, and bearers
	// their Authorization.
	sessions []string
	bearers  []string
	checks   [][]string
	// denyChecks are tiers Permits refuses though Generate took them: a tool
	// above what the route allows, as a fief's own data (TF) would be for a
	// route that may receive T0.
	denyChecks map[string]bool
	// opinions is what Opinions says for the owner's own session (D-225): off
	// unless set.
	opinions modelrouter.OpinionsStatus
	// admission is the decision on every question (the zero value allows),
	// resetsAt the time it names, admitErr the error Admit returns instead, and
	// admitted the client addresses of the questions it was asked about, in
	// order.
	admission modelsapp.AdmitDecision
	resetsAt  time.Time
	admitErr  error
	admitted  []string
}

// errRouterFailed is an error of the router of no known kind.
var errRouterFailed = errors.New("the router failed")

var _ askapp.Router = (*fakeAskModel)(nil)

// Admit implements askapp.Router: it lets every question go unless the test
// says otherwise.
func (f *fakeAskModel) Admit(_ context.Context, _, token, address string) (modelsapp.Admission, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.session(token); err != nil {
		return modelsapp.Admission{}, err
	}
	f.admitted = append(f.admitted, address)
	if f.admitErr != nil {
		return modelsapp.Admission{}, f.admitErr
	}
	if f.admission != "" {
		return modelsapp.Admission{Decision: f.admission, ResetsAt: f.resetsAt}, nil
	}
	return modelsapp.Admission{Decision: modelsapp.AdmitAllowed}, nil
}

// Available implements askapp.Router.
func (f *fakeAskModel) Available(_ context.Context, _, token string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.session(token); err != nil {
		return false, err
	}
	return f.on, f.availableErr
}

// Opinions implements askapp.Router. As the core decides: opinions are the
// owner's own session's alone (D-225).
func (f *fakeAskModel) Opinions(_ context.Context, _, token string) (modelrouter.OpinionsStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if token != ownerSession || f.opinions == "" {
		return modelrouter.OpinionsOff, nil
	}
	return f.opinions, nil
}

// Permits implements askapp.Router.
func (f *fakeAskModel) Permits(_ context.Context, _, token string, tiers modelrouter.DataTierSet) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.session(token); err != nil {
		return false, err
	}
	asked := make([]string, 0, len(tiers))
	allowed := f.on && f.mayReceive(tiers)
	for _, t := range tiers {
		asked = append(asked, string(t))
		allowed = allowed && !f.denyChecks[string(t)]
	}
	f.checks = append(f.checks, asked)
	return allowed, nil
}

// Generate implements askapp.Router.
func (f *fakeAskModel) Generate(_ context.Context, _, token string, tiers modelrouter.DataTierSet, req *modelrouter.Request) (modelrouter.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch err := f.session(token); {
	case err != nil:
		return modelrouter.Result{}, err
	case f.failWith != nil:
		return modelrouter.Result{}, f.failWith
	case !f.on:
		return modelrouter.Result{}, modelrouter.ErrSwitchOff
	case !f.mayReceive(tiers):
		return modelrouter.Result{}, modelrouter.ErrDataTierDenied
	}
	f.requests = append(f.requests, slices.Clone(req.Messages))
	f.toolDefs = append(f.toolDefs, req.Tools)
	f.schemas = append(f.schemas, req.ResponseSchemaJSON)
	next := scriptedReply{text: answerText("done")}
	switch {
	case f.reply != nil:
		next = f.reply(req.Messages)
	case len(f.script) > 0:
		next, f.script = f.script[0], f.script[1:]
	}
	ref := modelrouter.Ref{Instance: "p", Model: "m"}
	if f.model != "" {
		ref.Instance, ref.Model, _ = strings.Cut(f.model, "/")
	}
	return modelrouter.Result{Model: ref, Served: f.served, Content: next.text, ToolCalls: next.calls}, nil
}

// mount returns the AskModelService over the core's own loop with f as the
// router, read as the read API and log as its log; it admits only the plugin's token, as the
// core does.
func (f *fakeAskModel) mount(t *testing.T, read viewsv1connect.ReadServiceClient, log *slog.Logger) (string, http.Handler) {
	t.Helper()
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	loop, err := askapp.New(&askapp.Config{Router: f, Read: read, Log: log, Today: func() kernel.Date { return mustDate(t, "2026-04-01") }})
	if err != nil {
		t.Fatal(err)
	}
	callers := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, r connect.AnyRequest) (connect.AnyResponse, error) {
			f.mu.Lock()
			f.bearers = append(f.bearers, r.Header().Get("Authorization"))
			if m, ok := r.Any().(interface{ GetSessionToken() string }); ok {
				f.sessions = append(f.sessions, m.GetSessionToken())
			}
			f.mu.Unlock()
			if f.askErr != nil && r.Spec().Procedure == modelsv1connect.AskModelServiceAskQuestionProcedure {
				return nil, f.askErr
			}
			if r.Header().Get("Authorization") != "Bearer "+pluginToken {
				return nil, codeErr(connect.CodePermissionDenied, nil)
			}
			return next(ctx, r)
		}
	})
	return askconnect.New(loop, callers, log)
}

// session refuses a session the core does not know.
func (*fakeAskModel) session(token string) error {
	if _, err := scopeOf(token); err != nil {
		return modelsapp.ErrNoSession
	}
	return nil
}

// answerJSON is the structured answer a model writes, as JSON text.
func answerJSON(kind, text string, cards, candidates []string) string {
	return replyJSON(&ask.Reply{Kind: ask.Kind(kind), Text: text, Cards: cards, Candidates: candidates})
}

// answerText is the structured answer of kind answer that rests on the cards.
func answerText(text string, cards ...string) string {
	return answerJSON(answerKindAnswer, text, cards, nil)
}

// replyJSON is a structured answer as JSON text, its lists never null.
func replyJSON(r *ask.Reply) string {
	r.Cards, r.Candidates = append([]string{}, r.Cards...), append([]string{}, r.Candidates...)
	b, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// toolsSeen returns the names of the tools the n-th call offered.
func (f *fakeAskModel) toolsSeen(n int) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.toolDefs[n]))
	for i := range f.toolDefs[n] {
		out = append(out, f.toolDefs[n][i].Name)
	}
	return out
}

func (f *fakeAskModel) turnOn(tiers ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.on, f.allowed = true, map[string]bool{}
	for _, t := range tiers {
		f.allowed[t] = true
	}
}

func (f *fakeAskModel) say(rs ...scriptedReply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.script = append(f.script, rs...)
}

// generated is how many times the model was asked.
func (f *fakeAskModel) generated() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeAskModel) mayReceive(tiers modelrouter.DataTierSet) bool {
	return !slices.ContainsFunc(tiers, func(t modelrouter.DataTier) bool { return !f.allowed[string(t)] })
}

// browserSetUpAskModel makes the fake model what the browser checks ask
// about (D-203): it takes the tiers listed in tiers, comma separated, and is
// gone for "off" or none. A conversation with no tool result gets a call of
// the allocation tool; one with a result, or a refusal, gets the text a model
// would write from it.
func browserSetUpAskModel(f *fakeAskModel, tiers string, opinions bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.on, f.allowed = false, map[string]bool{}
	f.reply = nil
	f.opinions = modelrouter.OpinionsOff
	if opinions {
		// With opinions on (D-225), the owner's own session gets them; a question about a thesis is answered with one.
		f.opinions = modelrouter.OpinionsOn
	}
	if tiers == "" || tiers == "off" {
		return
	}
	f.on = true
	for t := range strings.SplitSeq(tiers, ",") {
		f.allowed[t] = true
	}
	f.reply = browserReply
}

// browserReply is the fake model's answer to a conversation of the browser checks:
// one that asks for a change is refused, with commands to ask instead; one that
// asks for a thesis gets one; one that names the fund is asked about, with the
// choices; any other reads the allocation.
func browserReply(msgs []modelrouter.Message) scriptedReply {
	switch question := firstUser(msgs); {
	case strings.Contains(question, "sell"):
		return scriptedReply{text: answerJSON(answerKindRefuse, "I can only read, so I can't sell anything.", nil, nil)}
	case strings.Contains(question, "thesis"):
		return thesisFundReply(msgs)
	case strings.Contains(question, "fund"):
		return fundReply(msgs)
	}
	for _, m := range msgs {
		if m.Role != modelrouter.MessageTool {
			continue
		}
		if strings.Contains(m.Content, "withheld") {
			return scriptedReply{text: answerText("I may not read your allocation, so I can't say.")}
		}
		return scriptedReply{text: answerText("Most of it is listed.\nThe rest is cash.", "c1")}
	}
	return scriptedReply{calls: []modelrouter.ToolCall{toolCall("allocation", `{"by":"asset_class"}`)}}
}

// fundReply is the fake model's answer to a question that names the fund: it
// reads the show card, then offers the names the card holds.
func fundReply(msgs []modelrouter.Message) scriptedReply {
	if !hasToolResult(msgs) {
		return scriptedReply{calls: []modelrouter.ToolCall{toolCall("show", `{"name":"Synthetic"}`)}}
	}
	return scriptedReply{text: answerJSON(answerKindClarify, "Which one do you mean?", nil, []string{"Synthetic brokerage", "Synthetic Fund"})}
}

// thesisFundReply is the fake model's answer to a question that asks for a thesis
// (D-229): it reads the show card of the fund, then suggests a thesis on it.
func thesisFundReply(msgs []modelrouter.Message) scriptedReply {
	if !hasToolResult(msgs) {
		return scriptedReply{calls: []modelrouter.ToolCall{toolCall("show", `{"name":"Synthetic Fund","kind":"instrument"}`)}}
	}
	th := &ask.Thesis{
		Statement: "Synthetic Fund keeps compounding at the pace its holders have seen.", Instruments: []string{"Synthetic Fund"}, Horizon: horizonLongTerm,
		Invalidation: []string{"Its fees double.", "It stops being listed."}, Sources: []string{"The show card for Synthetic Fund."},
	}
	return scriptedReply{text: replyJSON(&ask.Reply{Kind: ask.KindThesis, Text: "Here is a thesis on the fund, from its card.", Cards: []string{"c1"}, Thesis: th})}
}

// hasToolResult reports whether the conversation holds a tool's result.
func hasToolResult(msgs []modelrouter.Message) bool {
	for _, m := range msgs {
		if m.Role == modelrouter.MessageTool {
			return true
		}
	}
	return false
}

// firstUser is the first user message of a conversation: the question.
func firstUser(msgs []modelrouter.Message) string {
	for _, m := range msgs {
		if m.Role == modelrouter.MessageUser {
			return m.Content
		}
	}
	return ""
}

// toolCall is a scripted call of a tool.
func toolCall(name, args string) modelrouter.ToolCall {
	return modelrouter.ToolCall{ID: "c1", Name: name, ArgumentsJSON: args}
}
