//go:build demohistory

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/demo"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// closesAsked is how many days of closes the agent asks for, as the scripted agent's image does.
const closesAsked = 60

// playedAgent is the demo's scripted agent, run in the seed run's own process: it plays the same
// scripts as the agent's image and calls the core through the contract the image calls it through.
type playedAgent struct {
	core agentv1connect.AgentToolsServiceClient
	// day is the trading day whose close it wakes for.
	day     int
	install playedInstall
	log     *slog.Logger
}

var _ orchestrationapp.Runner = (*playedAgent)(nil)

// playedInstall is the agent's install, the one caller there is.
type playedInstall agenttools.Caller

func (p playedInstall) VerifyAgent(context.Context, string) (agenttools.Caller, error) {
	return agenttools.Caller(p), nil
}

// withoutNetwork is an http.RoundTripper that has the handler answer without a network.
type withoutNetwork struct{ core http.Handler }

func (t withoutNetwork) RoundTrip(req *http.Request) (*http.Response, error) {
	w := &keptAnswer{header: http.Header{}, code: http.StatusOK}
	t.core.ServeHTTP(w, req)
	return &http.Response{
		StatusCode: w.code, Header: w.header, Body: io.NopCloser(bytes.NewReader(w.body)), ContentLength: int64(len(w.body)),
		Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Request: req,
	}, nil
}

// keptAnswer is a handler's answer.
type keptAnswer struct {
	header http.Header
	code   int
	body   []byte
}

func (w *keptAnswer) Header() http.Header         { return w.header }
func (w *keptAnswer) WriteHeader(code int)        { w.code = code }
func (w *keptAnswer) Write(p []byte) (int, error) { w.body = append(w.body, p...); return len(p), nil }

// newPlayedAgent returns the agent as install of the core that t trades in.
func newPlayedAgent(t *trading, install playedInstall, log *slog.Logger) *playedAgent {
	h := withAgentTools(http.NotFoundHandler(), t, install, slog.New(slog.DiscardHandler))
	core := agentv1connect.NewAgentToolsServiceClient(&http.Client{Transport: withoutNetwork{core: h}}, "http://core.invalid", connect.WithInterceptors(connect.UnaryInterceptorFunc(
		func(next connect.UnaryFunc) connect.UnaryFunc {
			return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
				req.Header().Set("Authorization", "Bearer "+string(install.Agent))
				answer, err := next(ctx, req)
				if why, refused := openfief.CallRefusal(err); refused {
					return nil, fmt.Errorf("%w (%s)", err, why)
				}
				return answer, err
			}
		})))
	return &playedAgent{core: core, install: install, log: log}
}

// Stop succeeds: a wake runs within the call that runs it.
func (*playedAgent) Stop(context.Context, *orchestrationapp.Wake) error { return nil }

// Run plays the script of the day in the wake.
func (a *playedAgent) Run(ctx context.Context, w *orchestrationapp.Wake, awake func()) error {
	awake()
	cfg := &script.Config{Script: script.Trade}
	if demo.HistoryPlaysRefusals(a.day) {
		in, limit, err := demo.HistoryUnlisted()
		if err != nil {
			return fmt.Errorf("what the agent may not buy: %w", err)
		}
		cfg = &script.Config{Script: script.Refusals, Unlisted: &script.Unlisted{
			Instrument: &agentv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}, LimitPrice: limit.Amount().String(),
		}}
	}
	got, err := a.core.GetWake(ctx, connect.NewRequest(&agentv1.GetWakeRequest{WakeId: string(w.Name)}))
	if err != nil {
		return fmt.Errorf("the agent's wake: %w", err)
	}
	view, err := a.look(ctx, got.Msg.GetWake())
	if err != nil {
		return err
	}
	var answers []*agentv1.Intent
	if got.Msg.GetWake().GetCause() != agentv1.WakeCause_WAKE_CAUSE_EVENTS || cfg.Script.WakesOnEvents() {
		if answers, err = a.plays(ctx, cfg, view); err != nil {
			return err
		}
	}
	return a.reviews(ctx, cfg.Script, view, &script.Done{Events: got.Msg.GetWake().GetEvents(), Last: got.Msg.GetLastReview(), Answers: answers})
}

// plays sends what the script decides on and returns the intents the core answered with.
func (a *playedAgent) plays(ctx context.Context, cfg *script.Config, view *script.View) ([]*agentv1.Intent, error) {
	plan, err := script.Decide(cfg, view)
	if err != nil {
		return nil, fmt.Errorf("the agent's script: %w", err)
	}
	var answers []*agentv1.Intent
	for _, in := range plan.Intents {
		got, err := a.sends(ctx, view.WakeID, in)
		if err != nil {
			return nil, err
		}
		if got != nil {
			answers = append(answers, got)
		}
	}
	return answers, nil
}

// reviews ends the wake with its review, as the agent's image does.
func (a *playedAgent) reviews(ctx context.Context, name script.Name, view *script.View, done *script.Done) error {
	open, err := a.core.ListIntents(ctx, connect.NewRequest(&agentv1.ListIntentsRequest{WakeId: view.WakeID, OpenOnly: true}))
	if err != nil {
		return fmt.Errorf("the agent's open intents: %w", err)
	}
	done.Open = open.Msg.GetIntents()
	review := script.Review(name, view, done)
	if _, err := a.core.WriteReview(ctx, connect.NewRequest(&agentv1.WriteReviewRequest{WakeId: view.WakeID, Review: review})); err != nil {
		return fmt.Errorf("the agent's review: %w", err)
	}
	return nil
}

// look reads what a script goes by.
func (a *playedAgent) look(ctx context.Context, w *agentv1.Wake) (*script.View, error) {
	at := w.GetEndsAt()
	if w.GetDueAt() != nil {
		at = w.GetDueAt()
	}
	fief, err := a.core.GetFief(ctx, connect.NewRequest(&agentv1.GetFiefRequest{WakeId: w.GetId()}))
	if err != nil {
		return nil, fmt.Errorf("the agent's fief: %w", err)
	}
	thesis, err := a.core.GetThesis(ctx, connect.NewRequest(&agentv1.GetThesisRequest{WakeId: w.GetId()}))
	if err != nil {
		return nil, fmt.Errorf("the agent's thesis: %w", err)
	}
	open, err := a.core.ListIntents(ctx, connect.NewRequest(&agentv1.ListIntentsRequest{WakeId: w.GetId(), OpenOnly: true}))
	if err != nil {
		return nil, fmt.Errorf("the agent's open intents: %w", err)
	}
	v := &script.View{
		WakeID: w.GetId(), At: at.AsTime(), Due: w.GetDueAt() != nil, Fief: fief.Msg.GetFief(),
		ThesisVersion: thesis.Msg.GetThesis().GetVersion(), Open: open.Msg.GetIntents(),
	}
	from, to := v.At.AddDate(0, 0, -closesAsked).Format(time.DateOnly), v.At.Format(time.DateOnly)
	for _, in := range v.Fief.GetInstruments() {
		closes, err := a.core.ListPrices(ctx, connect.NewRequest(&agentv1.ListPricesRequest{WakeId: w.GetId(), Instrument: in, From: from, To: to}))
		if err != nil {
			return nil, fmt.Errorf("the agent's prices: %w", err)
		}
		v.Series = append(v.Series, script.Series{Instrument: in, Closes: closes.Msg.GetPrices()})
	}
	return v, nil
}

// errNotTaken reports an intent that the core neither took nor has any rule against.
var errNotTaken = errors.New("the core didn't take an intent of the agent's")

// sends gives the core one intent and returns it as taken, nil for one sent before. What the
// rules deny is taken all the same.
func (a *playedAgent) sends(ctx context.Context, wake string, in *openfief.NewIntent) (*agentv1.Intent, error) {
	got, err := a.core.SubmitIntent(ctx, connect.NewRequest(&agentv1.SubmitIntentRequest{
		WakeId: wake, IntentId: in.ID, Instrument: in.Instrument, Side: in.Side, Quantity: in.Quantity, LimitPrice: in.LimitPrice, ThesisVersion: in.ThesisVersion,
	}))
	if err != nil {
		return nil, fmt.Errorf("an intent of the agent's: %w", err)
	}
	// The script sends what it sent before on the day, such as one that ended since.
	if got.Msg.GetIntent() == nil && got.Msg.GetRefusal() != agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN {
		return nil, fmt.Errorf("%w: %s", errNotTaken, got.Msg.GetRefusal())
	}
	return got.Msg.GetIntent(), nil
}
