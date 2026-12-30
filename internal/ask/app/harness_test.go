package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ask"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// secretAsk is in every question, answer and tool result of these tests; it
// may reach the model and the page, and never a log line or an error (GR-12).
const secretAsk = "SECRET-ASK-TEXT"

// askToday is the day every question of these tests is asked.
const askToday = "2026-03-31"

// askerToken is the asking person's own session token.
const askerToken = "asker-token"

const (
	tierT0           = modelrouter.DataTierT0
	tierTF           = modelrouter.DataTierTF
	tierT1           = modelrouter.DataTierT1
	tierT2           = modelrouter.DataTierT2
	tierInstructions = modelrouter.DataTierInstructions
)

// errSecret is an error whose text is the secret.
var errSecret = errors.New(secretAsk)

// testModel is the model that answers.
func testModel() modelrouter.Ref { return modelrouter.Ref{Instance: "p", Model: "m"} }

// finalInstruction is what the final round tells a model that replied in plain
// text.
func finalInstruction() string { return ask.FinalInstruction("a reply") }

// today is the day of a test's question.
func today(t *testing.T) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate(askToday)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// scriptedPort is a Router that answers from a script and keeps what it was
// sent. Its model may receive the tiers in allowed. It keeps the token limit of
// each call and says each call spent `used` tokens.
type scriptedPort struct {
	mu          sync.Mutex
	unavailable error
	noModel     bool
	admission   modelsapp.Admission
	admitErr    error
	allowed     tierList
	replies     []modelrouter.Result
	generateErr error
	// hangs makes each call last until its context ends.
	hangs     bool
	permitErr error
	requests  [][]modelrouter.Message
	tiers     []modelrouter.DataTierSet
	offered   []int
	answers   []bool
	maxTokens []int64
	used      int64
	refused   int
	permitted []modelrouter.DataTierSet
	// flips makes the route stop allowing anything after its first check.
	flips bool
	// admitted are the browser addresses of the questions admitted.
	admitted []string
	// tokens are the session tokens of every call.
	tokens []string
	// opinionsAre and opinionsErr are what Opinions answers; schemas are the
	// response schema of each call ("" for none).
	opinionsAre modelrouter.OpinionsStatus
	opinionsErr error
	schemas     []string
}

var _ Router = (*scriptedPort)(nil)

func (p *scriptedPort) Available(_ context.Context, _, token string) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	return !p.noModel && p.unavailable == nil, p.unavailable
}

// Admit lets every question go, as a core with no budget and no limit does,
// unless the test says otherwise.
func (p *scriptedPort) Admit(_ context.Context, _, token, address string) (modelsapp.Admission, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	p.admitted = append(p.admitted, address)
	if p.admission.Decision == "" {
		return modelsapp.Admission{Decision: modelsapp.AdmitAllowed}, p.admitErr
	}
	return p.admission, p.admitErr
}

func (p *scriptedPort) Permits(_ context.Context, _, token string, tiers modelrouter.DataTierSet) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	p.permitted = append(p.permitted, slices.Clone(tiers))
	if p.permitErr != nil {
		return false, p.permitErr
	}
	if p.flips && len(p.permitted) > 1 {
		return false, nil
	}
	return p.allowed.receives(tiers), nil
}

// Opinions answers the state the test set: off, as a core with opinions off.
func (p *scriptedPort) Opinions(_ context.Context, _, token string) (modelrouter.OpinionsStatus, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	return p.opinionsAre, p.opinionsErr
}

func (p *scriptedPort) Generate(ctx context.Context, _, token string, tiers modelrouter.DataTierSet, req *modelrouter.Request) (modelrouter.Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	p.requests = append(p.requests, slices.Clone(req.Messages))
	p.tiers = append(p.tiers, tiers)
	p.offered = append(p.offered, len(req.Tools))
	p.answers = append(p.answers, req.ResponseSchemaJSON != "")
	p.schemas = append(p.schemas, req.ResponseSchemaJSON)
	p.maxTokens = append(p.maxTokens, req.MaxOutputTokens)
	// The router refuses a conversation with a tier no model of the route may
	// receive before it sends anything.
	if !p.allowed.receives(tiers) {
		p.refused++
		return modelrouter.Result{}, modelrouter.ErrDataTierDenied
	}
	if p.hangs {
		<-ctx.Done()
		return modelrouter.Result{}, fmt.Errorf("the call ended: %w", ctx.Err())
	}
	if p.generateErr != nil {
		return modelrouter.Result{}, p.generateErr
	}
	next := say("done")
	if len(p.replies) > 0 {
		next, p.replies = p.replies[0], p.replies[1:]
	}
	next.Usage.OutputTokens = p.used
	return next, nil
}

// settingsReader is a read API that answers the settings alone: the loop's
// tests make their cards themselves (loopFixture.run).
type settingsReader struct {
	viewsv1connect.UnimplementedReadServiceHandler

	mu      sync.Mutex
	quotes  bool
	err     error
	bearers []string
}

func (r *settingsReader) GetSettings(_ context.Context, req *connect.Request[viewsv1.GetSettingsRequest]) (*connect.Response[viewsv1.GetSettingsResponse], error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bearers = append(r.bearers, req.Header().Get("Authorization"))
	if r.err != nil {
		return nil, r.err
	}
	return connect.NewResponse(&viewsv1.GetSettingsResponse{MarketQuotes: r.quotes}), nil
}

// answerJSON is the structured answer a model writes, as JSON text. A model may
// still write suggestions, which the box ignores (D-194).
func answerJSON(kind ask.Kind, text string, cards, suggestions, candidates []string) string {
	list := func(in []string) []string { return append([]string{}, in...) }
	return asJSON(map[string]any{"kind": kind, "text": text, "cards": list(cards), "suggestions": list(suggestions), "candidates": list(candidates)})
}

// opinionsJSON is the structured answer a model writes with opinions on.
func opinionsJSON(kind ask.Kind, text string, cards []string, t *ask.Thesis) string {
	return asJSON(map[string]any{"kind": kind, "text": text, "cards": append([]string{}, cards...), "candidates": []string{}, "thesis": t})
}

func asJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// goodThesis is a thesis the box accepts when a card names EXMP.
func goodThesis() *ask.Thesis {
	return &ask.Thesis{
		Statement: "Services revenue keeps growing faster than hardware.", Instruments: []string{"EXMP"}, Horizon: ask.HorizonLongTerm,
		Invalidation: []string{"Services growth falls below hardware growth for two quarters."},
		Sources:      []string{"The holdings card, Example Corp.", "The market price card for EXMP."},
	}
}

// answerText is the structured answer of kind answer that rests on the cards.
func answerText(text string, cards ...string) string {
	return answerJSON(ask.KindAnswer, text, cards, nil, nil)
}

// say is a model reply that ends the question with an answer resting on the cards.
func say(text string, cards ...string) modelrouter.Result {
	return modelrouter.Result{Content: answerText(text, cards...), Model: testModel()}
}

// sayKind is a model reply that ends the question with a structured answer of
// any kind, naming no card.
func sayKind(kind ask.Kind, text string, suggestions, candidates []string) modelrouter.Result {
	return modelrouter.Result{Content: answerJSON(kind, text, nil, suggestions, candidates), Model: testModel()}
}

// calling is a model reply that asks for tools.
func calling(calls ...modelrouter.ToolCall) modelrouter.Result {
	return modelrouter.Result{ToolCalls: calls, Model: testModel()}
}

// formErrorOf returns why content is not an answer when no card was read.
func formErrorOf(t *testing.T, content string) error {
	t.Helper()
	_, err := ask.ParseReply(content, nil, false)
	if err == nil {
		t.Fatalf("%q is an answer", content)
	}
	return err //nolint:wrapcheck // the test compares the text of the loop's own error
}

// loopFixture is an Asker over a scripted router, with a tool table whose
// sync_status card is one fief's (TF), so a route that may receive T0 and T2
// but not TF is refused that card and gets the others, and a runner that makes
// a card per command and keeps what it ran.
type loopFixture struct {
	port *scriptedPort
	read *settingsReader
	a    *Asker
	logs *strings.Builder
	mu   sync.Mutex
	ran  []answer.Command
	who  []answer.Caller
	fail map[answer.Command]error
	// made are the cards the runner made, as the tools' results are written.
	made []answer.Card
}

func newLoopFixture(t *testing.T, allowed ...modelrouter.DataTier) *loopFixture {
	t.Helper()
	f := &loopFixture{
		port: &scriptedPort{allowed: tierList{}}, read: &settingsReader{}, logs: &strings.Builder{},
		fail: map[answer.Command]error{},
	}
	for _, tier := range allowed {
		f.port.allowed[tier] = true
	}
	a, err := New(&Config{Router: f.port, Read: f.read, Today: func() kernel.Date { return today(t) }, Log: slog.New(slog.NewTextHandler(f.logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.tools {
		if a.tools[i].Name == "sync_status" {
			a.tools[i].Tier = string(tierTF)
		}
	}
	a.run = f.runTool
	f.a = a
	return f
}

// runTool makes the card of a command.
func (f *loopFixture) runTool(_ context.Context, who answer.Caller, q *answer.Query) (answer.Card, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran, f.who = append(f.ran, q.Command), append(f.who, who)
	if err := f.fail[q.Command]; err != nil {
		return answer.Card{}, err
	}
	card := answer.Card{
		Title: fmt.Sprintf("Card %d", q.Command), Text: secretAsk, Rows: []answer.Row{{Label: "row", Figure: "1 000,00 PLN"}},
		Link: &answer.Link{Href: answer.PageRefs{}.Inbox(), Text: "Open it"},
	}
	f.made = append(f.made, card)
	return card, nil
}

// question is q as the asker sends it.
func question(q string, earlier ...answer.Turn) *Question {
	return &Question{Origin: "o", SessionToken: askerToken, Text: q, Earlier: earlier}
}

func (f *loopFixture) ask(q string) (ask.Answer, error) {
	return f.a.Ask(context.Background(), question(q))
}

// askConv asks q and returns the answer with the run, whose trace of the loop
// the tests read.
func (f *loopFixture) askConv(q string) (ask.Answer, *Run, error) {
	run, err := f.a.Run(context.Background(), question(q))
	return run.Answer, &run, err
}

// askQuotes asks for a price on an install that has a market-data connector, or
// not (the read API's settings, D-226).
func (f *loopFixture) askQuotes(connector bool) (ask.Answer, error) {
	f.read.quotes = connector
	return f.ask("what's NVDA trading at?")
}

// toolsTold returns how many tools the model's first call was told.
func (f *loopFixture) toolsTold() int {
	f.port.mu.Lock()
	defer f.port.mu.Unlock()
	if len(f.port.offered) == 0 {
		return -1
	}
	return f.port.offered[0]
}

// toldWithoutPrices is how many tools a person on an install with no market-data
// connector is told: the table but its market tool (D-226).
func (f *loopFixture) toldWithoutPrices() int { return len(f.a.tools) - 1 }

// showing makes every card the fixture's tools produce also list names as rows,
// so a clarifying answer can choose among them.
func (f *loopFixture) showing(names ...string) {
	run := f.a.run
	f.a.run = func(ctx context.Context, who answer.Caller, q *answer.Query) (answer.Card, error) {
		card, err := run(ctx, who, q)
		for _, n := range names {
			card.Rows = append(card.Rows, answer.Row{Label: n})
		}
		return card, err
	}
}

func titles(cards []ask.Card) []string {
	out := make([]string, 0, len(cards))
	for i := range cards {
		out = append(out, cards[i].Title)
	}
	return out
}

// roleTiers writes each message as its role and tier.
func roleTiers(msgs []modelrouter.Message) []string {
	out := make([]string, 0, len(msgs))
	for i := range msgs {
		out = append(out, string(msgs[i].Role)+":"+string(msgs[i].DataTier))
	}
	return out
}

func toolMessages(msgs []modelrouter.Message) []modelrouter.Message {
	return slices.DeleteFunc(slices.Clone(msgs), func(m modelrouter.Message) bool { return m.Role != modelrouter.MessageTool })
}

// isRefusalWithoutData reports whether m says a card was withheld, holds
// none of its data and is tagged as the box's own text.
func isRefusalWithoutData(m *modelrouter.Message) bool {
	return strings.Contains(m.Content, "withheld") && !strings.Contains(m.Content, secretAsk) && !strings.Contains(m.Content, "1 000,00") && m.DataTier == tierInstructions
}

// tierList is the tiers a scripted port's model may receive.
type tierList map[modelrouter.DataTier]bool

func (l tierList) receives(tiers modelrouter.DataTierSet) bool {
	return !slices.ContainsFunc(tiers, func(t modelrouter.DataTier) bool { return !l[t] })
}
